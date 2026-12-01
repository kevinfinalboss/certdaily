package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/learning"
	"github.com/doublekt-corporate/certdaily/internal/mailer"
	"github.com/doublekt-corporate/certdaily/internal/session"
	"github.com/doublekt-corporate/certdaily/internal/store"
	"github.com/doublekt-corporate/certdaily/internal/store/storetest"
)

const (
	contentNS = "content"
	labsNS    = "labs"
)

func ready() []metav1.Condition {
	var conds []metav1.Condition
	apimeta.SetStatusCondition(&conds, metav1.Condition{Type: "Ready", Status: metav1.ConditionTrue, Reason: "Ready"})
	return conds
}

// lesson has two exercises: a choice (answer 1) and a build.
func lesson() *contentv1alpha1.Lesson {
	return &contentv1alpha1.Lesson{
		ObjectMeta: metav1.ObjectMeta{Name: "first-commands", Namespace: contentNS},
		Spec: contentv1alpha1.LessonSpec{
			TrackRef: contentv1alpha1.TrackReference{Name: "docker"},
			Unit:     "basics",
			Title:    contentv1alpha1.LocalizedText{"en": "First commands", "pt-BR": "Primeiros comandos"},
			Concepts: []string{"container", "missing-concept"},
			Exercises: []contentv1alpha1.Exercise{
				{
					ID:          "ps",
					Type:        contentv1alpha1.ExerciseChoice,
					Prompt:      contentv1alpha1.LocalizedText{"en": "Which lists containers?", "pt-BR": "Qual lista containers?"},
					Options:     []contentv1alpha1.LocalizedText{{"en": "docker ls"}, {"en": "docker ps"}},
					Answer:      ptr.To[int32](1),
					Explanation: contentv1alpha1.LocalizedText{"en": "SECRET-EXPLANATION", "pt-BR": "EXPLICACAO-SECRETA"},
				},
				{
					ID:           "build",
					Type:         contentv1alpha1.ExerciseBuild,
					Prompt:       contentv1alpha1.LocalizedText{"en": "Build the image"},
					Tokens:       []string{".", "build", "docker"},
					AnswerTokens: []string{"docker", "build", "."},
				},
			},
		},
		Status: contentv1alpha1.LessonStatus{Conditions: ready()},
	}
}

func track() *contentv1alpha1.Track {
	return &contentv1alpha1.Track{
		ObjectMeta: metav1.ObjectMeta{Name: "docker", Namespace: contentNS},
		Spec: contentv1alpha1.TrackSpec{
			Title: contentv1alpha1.LocalizedText{"en": "Docker"},
			Units: []contentv1alpha1.Unit{{ID: "basics", Title: contentv1alpha1.LocalizedText{"en": "Basics", "pt-BR": "Fundamentos"}}},
		},
		Status: contentv1alpha1.TrackStatus{
			Syllabus:   []contentv1alpha1.SyllabusUnit{{ID: "basics", Lessons: []string{"first-commands"}}},
			Conditions: ready(),
		},
	}
}

func concept(name string, order int32, isReady bool, related ...string) *contentv1alpha1.Concept {
	c := &contentv1alpha1.Concept{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: contentNS},
		Spec: contentv1alpha1.ConceptSpec{
			TrackRef:       contentv1alpha1.TrackReference{Name: "docker"},
			Unit:           "basics",
			Order:          order,
			Title:          contentv1alpha1.LocalizedText{"en": "The " + name, "pt-BR": "O " + name},
			Summary:        contentv1alpha1.LocalizedText{"en": "About " + name},
			ReadingMinutes: 3,
			Body:           contentv1alpha1.LocalizedText{"en": "## " + name, "pt-BR": "## " + name + " em pt"},
			Related:        related,
		},
	}
	if isReady {
		c.Status.Conditions = ready()
	}
	return c
}

func labTemplate(name string, xp int32) *labsv1alpha1.LabTemplate {
	return &labsv1alpha1.LabTemplate{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: contentNS},
		Spec: labsv1alpha1.LabTemplateSpec{
			Title:        contentv1alpha1.LocalizedText{"en": "Lab " + name},
			Instructions: contentv1alpha1.LocalizedText{"en": "Do the thing"},
			XP:           xp,
			Setup:        "SECRET-SETUP",
			Solution:     "SECRET-SOLUTION",
			Checks: []labsv1alpha1.LabCheck{
				{ID: "replicas", Title: contentv1alpha1.LocalizedText{"en": "Three replicas"}, Script: "SECRET-CHECK"},
				{ID: "ready", Title: contentv1alpha1.LocalizedText{"en": "All ready"}, Script: "SECRET-CHECK"},
			},
		},
	}
}

type env struct {
	store  *store.Store
	dbURL  string
	k8s    client.Client
	loc    *time.Location
	mailer *fakeMailer
	// maxLabs is the MaxActiveLabs of servers built by as and server.
	maxLabs int
}

func newEnv(t *testing.T, objs ...client.Object) *env {
	t.Helper()
	ctx := context.Background()
	dbURL := storetest.URL(t)
	st, err := store.Open(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	scheme := runtime.NewScheme()
	utilruntime.Must(contentv1alpha1.AddToScheme(scheme))
	utilruntime.Must(labsv1alpha1.AddToScheme(scheme))
	objs = append(objs, lesson(), track(),
		concept("container", 2, true, "image", "draft"),
		concept("image", 1, true),
		concept("draft", 3, false))
	k8s := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objs...).
		WithStatusSubresource(&labsv1alpha1.LabSession{}).
		WithIndex(&labsv1alpha1.LabSession{}, LabSessionField, func(o client.Object) []string {
			return []string{o.(*labsv1alpha1.LabSession).Spec.User}
		}).
		Build()

	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	return &env{store: st, dbURL: dbURL, k8s: k8s, loc: loc, mailer: &fakeMailer{}}
}

// as returns the API handler acting as user, an account named user.
func (e *env) as(user string) http.Handler { return e.asAt(user, time.Now) }

// asAt returns the API handler acting as user with a different clock.
// The user is created with an account on first use and signed in with a real session.
func (e *env) asAt(user string, now func() time.Time) http.Handler {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, e.dbURL)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx) //nolint:errcheck
	if _, err := conn.Exec(ctx,
		`INSERT INTO users (id, name, email) VALUES ($1, $1, $1 || '@example.com') ON CONFLICT (id) DO NOTHING`, user); err != nil {
		panic(err)
	}
	token, err := e.store.CreateSession(ctx, user, time.Hour)
	if err != nil {
		panic(err)
	}
	return withCookie(e.serverAt(now).Handler(), (session.Cookies{}).Name(), token)
}

// server returns the API server with no one signed in.
func (e *env) server() *Server { return e.serverAt(time.Now) }

func (e *env) serverAt(now func() time.Time) *Server {
	return &Server{
		Catalog:       catalog.New(e.k8s, contentNS),
		Store:         e.store,
		Labs:          e.k8s,
		LabsNamespace: labsNS,
		MaxActiveLabs: e.maxLabs,
		Location:      e.loc,
		Auth: Auth{
			PublicURL: &url.URL{Scheme: "http", Host: "certdaily.test"},
			Providers: map[string]*OAuthProvider{},
			Mailer:    e.mailer,
		},
		Now: now,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

// withCookie sends a cookie with every request to h.
func withCookie(h http.Handler, name, value string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.AddCookie(&http.Cookie{Name: name, Value: value})
		h.ServeHTTP(w, r)
	})
}

type fakeMailer struct {
	mu   sync.Mutex
	sent []mailer.Message
}

func (m *fakeMailer) Send(_ context.Context, msg mailer.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, msg)
	return nil
}

func (m *fakeMailer) last() (mailer.Message, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sent) == 0 {
		return mailer.Message{}, 0
	}
	return m.sent[len(m.sent)-1], len(m.sent)
}

type response struct {
	status int
	body   []byte
}

func (r response) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
}

func call(t *testing.T, h http.Handler, method, path string, body any) response {
	t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, rd))
	return response{status: rec.Code, body: rec.Body.Bytes()}
}

func expect(t *testing.T, r response, status int) {
	t.Helper()
	if r.status != status {
		t.Fatalf("status %d, want %d: %s", r.status, status, r.body)
	}
}

type answerReply struct {
	Correct  bool             `json:"correct"`
	Solution catalog.Solution `json:"solution"`
}

func startAttempt(t *testing.T, h http.Handler) string {
	t.Helper()
	r := call(t, h, http.MethodPost, "/api/v1/lessons/first-commands/attempts", nil)
	expect(t, r, http.StatusCreated)
	var out struct {
		AttemptID string `json:"attemptId"`
	}
	r.decode(t, &out)
	if out.AttemptID == "" {
		t.Fatalf("no attempt id in %s", r.body)
	}
	return out.AttemptID
}

func answer(t *testing.T, h http.Handler, attempt string, body any) answerReply {
	t.Helper()
	r := call(t, h, http.MethodPost, "/api/v1/attempts/"+attempt+"/answers", body)
	expect(t, r, http.StatusOK)
	var out answerReply
	r.decode(t, &out)
	return out
}

func TestLessonFlow(t *testing.T) {
	e := newEnv(t)
	h := e.as("ana")

	r := call(t, h, http.MethodPost, "/api/v1/lessons/first-commands/attempts?locale=pt-BR", nil)
	expect(t, r, http.StatusCreated)
	for _, secret := range []string{"SECRET-EXPLANATION", "EXPLICACAO-SECRETA", "answer", "answerTokens"} {
		if bytes.Contains(r.body, []byte(secret)) {
			t.Fatalf("starting an attempt leaked %q: %s", secret, r.body)
		}
	}
	var started struct {
		AttemptID string         `json:"attemptId"`
		Lesson    catalog.Lesson `json:"lesson"`
	}
	r.decode(t, &started)
	if started.Lesson.Title != "Primeiros comandos" || started.Lesson.Exercises[0].Prompt != "Qual lista containers?" {
		t.Fatalf("lesson not in pt-BR: %+v", started.Lesson)
	}
	id := started.AttemptID

	// Wrong, then right, on the choice exercise. The solution is revealed after grading.
	got := answer(t, h, id, map[string]any{"exerciseId": "ps", "choice": 0})
	if got.Correct || got.Solution.Choice == nil || *got.Solution.Choice != 1 || got.Solution.Explanation != "SECRET-EXPLANATION" {
		t.Fatalf("wrong choice: %+v", got)
	}
	if !answer(t, h, id, map[string]any{"exerciseId": "ps", "choice": 1}).Correct {
		t.Fatal("right choice was graded wrong")
	}

	expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/complete", nil), http.StatusConflict)

	if answer(t, h, id, map[string]any{"exerciseId": "build", "tokens": []string{"build", "docker", "."}}).Correct {
		t.Fatal("tokens in the wrong order were graded right")
	}
	if !answer(t, h, id, map[string]any{"exerciseId": "build", "tokens": []string{"docker", "build", "."}}).Correct {
		t.Fatal("right tokens were graded wrong")
	}

	r = call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/complete", nil)
	expect(t, r, http.StatusOK)
	var done completeResponse
	r.decode(t, &done)
	// 2 exercises x 10 XP, no perfect bonus (2 mistakes), no combo (max 2 in a row).
	if done.Score.Total != 20 || done.Score.Mistakes != 2 || done.Score.Attempts != 4 {
		t.Fatalf("score: %+v", done.Score)
	}
	if !done.StreakExtended || done.Me.XP != 20 || done.Me.Streak != 1 || !done.Me.PracticedToday {
		t.Fatalf("completion: %+v", done)
	}

	// A closed attempt takes no more answers and cannot be completed twice.
	expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/complete", nil), http.StatusConflict)
	expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/answers", map[string]any{"exerciseId": "ps", "choice": 1}), http.StatusConflict)

	r = call(t, h, http.MethodGet, "/api/v1/me", nil)
	expect(t, r, http.StatusOK)
	var me meResponse
	r.decode(t, &me)
	if me.XP != 20 || me.Streak != 1 || me.Today == nil || me.Today.XP != 20 || me.Today.Lessons != 1 || me.Today.GoalXP != 30 {
		t.Fatalf("me: %+v (today %+v)", me, me.Today)
	}

	r = call(t, h, http.MethodGet, "/api/v1/tracks", nil)
	expect(t, r, http.StatusOK)
	var tracks struct {
		Tracks []catalog.Track `json:"tracks"`
	}
	r.decode(t, &tracks)
	if len(tracks.Tracks) != 1 || !tracks.Tracks[0].Units[0].Lessons[0].Completed {
		t.Fatalf("tracks do not mark the lesson completed: %+v", tracks)
	}

	r = call(t, h, http.MethodGet, "/api/v1/me/activity", nil)
	expect(t, r, http.StatusOK)
	var activity struct {
		Days   []activityDay   `json:"days"`
		Recent []activityEvent `json:"recent"`
	}
	r.decode(t, &activity)
	if len(activity.Days) != 1 || activity.Days[0].XP != 20 ||
		len(activity.Recent) != 1 || activity.Recent[0].Title != "First commands" || activity.Recent[0].Kind != "lesson" {
		t.Fatalf("activity: %+v", activity)
	}
}

func TestPerfectLessonEarnsBonuses(t *testing.T) {
	e := newEnv(t)
	h := e.as("ana")
	id := startAttempt(t, h)
	answer(t, h, id, map[string]any{"exerciseId": "ps", "choice": 1})
	answer(t, h, id, map[string]any{"exerciseId": "build", "tokens": []string{"docker", "build", "."}})

	r := call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/complete", nil)
	expect(t, r, http.StatusOK)
	var done completeResponse
	r.decode(t, &done)
	if done.Score.Total != 30 || done.Score.PerfectBonus != 10 || done.Score.Accuracy != 100 {
		t.Fatalf("score: %+v", done.Score)
	}
}

func TestAnswerRejectsBadInput(t *testing.T) {
	e := newEnv(t)
	h := e.as("ana")
	id := startAttempt(t, h)

	expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/answers", "{not json"), http.StatusBadRequest)
	expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/answers", map[string]any{"exerciseId": "nope", "choice": 0}), http.StatusBadRequest)
	expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/answers", strings.Repeat(" ", 17<<10)+"{}"), http.StatusBadRequest)

	// A choice exercise with no choice is wrong, not an error.
	if answer(t, h, id, map[string]any{"exerciseId": "ps"}).Correct {
		t.Fatal("a missing choice was graded right")
	}
}

func TestAttemptsArePrivate(t *testing.T) {
	e := newEnv(t)
	ana, bia := e.as("ana"), e.as("bia")
	id := startAttempt(t, ana)

	expect(t, call(t, bia, http.MethodPost, "/api/v1/attempts/"+id+"/answers", map[string]any{"exerciseId": "ps", "choice": 1}), http.StatusNotFound)
	expect(t, call(t, bia, http.MethodPost, "/api/v1/attempts/"+id+"/complete", nil), http.StatusNotFound)
	expect(t, call(t, ana, http.MethodPost, "/api/v1/attempts/not-a-uuid/complete", nil), http.StatusNotFound)
}

func TestUnknownOrUnreadyLesson(t *testing.T) {
	draft := lesson()
	draft.Name = "draft"
	draft.Status.Conditions = nil
	e := newEnv(t, draft)
	h := e.as("ana")

	expect(t, call(t, h, http.MethodPost, "/api/v1/lessons/missing/attempts", nil), http.StatusNotFound)
	expect(t, call(t, h, http.MethodPost, "/api/v1/lessons/draft/attempts", nil), http.StatusNotFound)
}

func TestLeaderboard(t *testing.T) {
	e := newEnv(t)
	for _, user := range []string{"ana", "bia"} {
		h := e.as(user)
		id := startAttempt(t, h)
		answer(t, h, id, map[string]any{"exerciseId": "ps", "choice": 1})
		if user == "bia" {
			answer(t, h, id, map[string]any{"exerciseId": "build", "tokens": []string{"wrong"}})
		}
		answer(t, h, id, map[string]any{"exerciseId": "build", "tokens": []string{"docker", "build", "."}})
		expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/complete", nil), http.StatusOK)
	}

	r := call(t, e.as("bia"), http.MethodGet, "/api/v1/leaderboard", nil)
	expect(t, r, http.StatusOK)
	var board struct {
		Entries         []leaderboardEntry `json:"entries"`
		ResetsAt        time.Time          `json:"resetsAt"`
		ResetsInSeconds int                `json:"resetsInSeconds"`
	}
	r.decode(t, &board)
	want := []leaderboardEntry{{1, "ana", 30, false}, {2, "bia", 20, true}}
	if len(board.Entries) != 2 || board.Entries[0] != want[0] || board.Entries[1] != want[1] {
		t.Fatalf("entries: %+v, want %+v", board.Entries, want)
	}
	if board.ResetsInSeconds <= 0 || board.ResetsInSeconds > 7*24*3600 || board.ResetsAt.In(e.loc).Weekday() != time.Monday {
		t.Fatalf("reset: %v in %ds", board.ResetsAt, board.ResetsInSeconds)
	}
}

func TestLocale(t *testing.T) {
	for _, tc := range []struct {
		query, header, want string
	}{
		{"", "", "en"},
		{"pt-BR", "en", "pt-BR"},
		{"", "pt-BR,pt;q=0.9,en;q=0.8", "pt-BR"},
		{"", "pt;q=0.9", "pt"},
		{"", "*", "en"},
		{"", " , en", "en"},
	} {
		r := httptest.NewRequest(http.MethodGet, "/?locale="+tc.query, nil)
		if tc.header != "" {
			r.Header.Set("Accept-Language", tc.header)
		}
		if got := locale(r); got != tc.want {
			t.Errorf("locale(query=%q, header=%q) = %q, want %q", tc.query, tc.header, got, tc.want)
		}
	}
}

func TestRepeatingALessonTheSameDayEarnsNoXP(t *testing.T) {
	e := newEnv(t)
	h := e.as("ana")
	run := func() completeResponse {
		id := startAttempt(t, h)
		answer(t, h, id, map[string]any{"exerciseId": "ps", "choice": 1})
		answer(t, h, id, map[string]any{"exerciseId": "build", "tokens": []string{"docker", "build", "."}})
		r := call(t, h, http.MethodPost, "/api/v1/attempts/"+id+"/complete", nil)
		expect(t, r, http.StatusOK)
		var c completeResponse
		r.decode(t, &c)
		return c
	}

	first := run()
	if first.XPAwarded != 30 || first.Reward != learning.RewardFirst || first.Me.XP != 30 {
		t.Fatalf("first run: %+v", first)
	}
	again := run()
	if again.Score.Total != 30 || again.XPAwarded != 0 || again.Reward != learning.RewardPractice || again.Me.XP != 30 {
		t.Fatalf("second run: %+v", again)
	}
}
