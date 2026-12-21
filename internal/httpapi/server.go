// Package httpapi exposes the learner-facing HTTP API under /api/v1.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/learning"
	"github.com/doublekt-corporate/certdaily/internal/notify"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

type Server struct {
	Catalog *catalog.Catalog
	Store   *store.Store
	// Labs reads and writes LabSessions without a cache, so status is always fresh.
	Labs          client.Client
	LabsNamespace string
	// MaxActiveLabs caps the lab sessions running at once across all learners,
	// so the cluster is not overloaded. Zero means no cap.
	MaxActiveLabs int
	Location      *time.Location
	Auth          Auth
	// Notifier queues emails such as the welcome email. Optional.
	Notifier *notify.Notifier
	// Media holds the files concepts show, served under /api/v1/media.
	Media fs.FS
	Now   func() time.Time
	Log   *slog.Logger

	limits *limiters
}

func (s *Server) Handler() http.Handler {
	s.limits = newLimiters()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /readyz", s.ready)

	mux.HandleFunc("GET /api/v1/media/{path...}", s.media)
	// A single-user install has no sign-in: withUser signs every browser in as the owner.
	if s.Auth.Mode != ModeSingle {
		mux.HandleFunc("POST /api/v1/auth/guest", s.startGuest)
		mux.HandleFunc("POST /api/v1/auth/email", s.requestEmailLink)
		mux.HandleFunc("POST /api/v1/auth/email/verify", s.verifyEmailLink)
		mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
	}
	mux.HandleFunc("GET /api/v1/me", s.withUser(s.me))
	mux.HandleFunc("PATCH /api/v1/me", s.withAccount(s.updateMe))
	mux.HandleFunc("GET /api/v1/me/emails", s.withAccount(s.emailPrefs))
	mux.HandleFunc("PUT /api/v1/me/emails", s.withAccount(s.setEmailPrefs))
	mux.HandleFunc("POST /api/v1/emails/unsubscribe", s.unsubscribe)
	mux.HandleFunc("GET /api/v1/me/activity", s.withUser(s.activity))
	mux.HandleFunc("GET /api/v1/leaderboard", s.withUser(s.leaderboard))
	mux.HandleFunc("GET /api/v1/labs", s.withUser(s.labs))
	mux.HandleFunc("POST /api/v1/labs/{lab}/sessions", s.withAccount(s.startLab))
	mux.HandleFunc("GET /api/v1/lab-sessions/{session}", s.withUser(s.getLabSession))
	mux.HandleFunc("POST /api/v1/lab-sessions/{session}/check", s.withUser(s.checkLabSession))
	mux.HandleFunc("DELETE /api/v1/lab-sessions/{session}", s.withUser(s.stopLabSession))
	mux.HandleFunc("GET /api/v1/tracks", s.withUser(s.tracks))
	mux.HandleFunc("GET /api/v1/concepts/{concept}", s.withUser(s.concept))
	mux.HandleFunc("POST /api/v1/concepts/{concept}/read", s.withUser(s.readConcept))
	mux.HandleFunc("POST /api/v1/lessons/{lesson}/attempts", s.withUser(s.startAttempt))
	mux.HandleFunc("POST /api/v1/attempts/{attempt}/answers", s.withUser(s.answer))
	mux.HandleFunc("POST /api/v1/attempts/{attempt}/complete", s.withUser(s.complete))
	mux.HandleFunc("POST /api/v1/tracks/{track}/units/{unit}/checkpoints", s.withUser(s.startCheckpoint))
	mux.HandleFunc("POST /api/v1/checkpoints/{checkpoint}/answers", s.withUser(s.answerCheckpoint))
	mux.HandleFunc("POST /api/v1/checkpoints/{checkpoint}/complete", s.withUser(s.completeCheckpoint))
	mux.HandleFunc("GET /api/v1/tracks/{track}/exams", s.withUser(s.exams))
	mux.HandleFunc("POST /api/v1/tracks/{track}/exams", s.withUser(s.startExam))
	mux.HandleFunc("GET /api/v1/exams/{exam}", s.withUser(s.getExam))
	mux.HandleFunc("PUT /api/v1/exams/{exam}/answers", s.withUser(s.answerExam))
	mux.HandleFunc("POST /api/v1/exams/{exam}/complete", s.withUser(s.completeExam))
	mux.HandleFunc("GET /api/v1/shift", s.withUser(s.shift))
	mux.HandleFunc("POST /api/v1/shifts", s.withUser(s.startShift))
	mux.HandleFunc("POST /api/v1/shifts/{shift}/answers", s.withUser(s.answerShift))
	mux.HandleFunc("POST /api/v1/shifts/{shift}/complete", s.withUser(s.completeShift))
	// Browsers must send state-changing requests from this origin: this stops
	// CSRF from other sites and from lab previews on sibling subdomains.
	return s.logRequests(http.NewCrossOriginProtection().Handler(mux))
}

// locale picks the language for learner-facing text: the locale query
// parameter first, then the first Accept-Language entry, then English.
func locale(r *http.Request) string {
	if l := r.URL.Query().Get("locale"); l != "" {
		return l
	}
	if h := r.Header.Get("Accept-Language"); h != "" {
		first, _, _ := strings.Cut(h, ",")
		first, _, _ = strings.Cut(first, ";")
		if first = strings.TrimSpace(first); first != "" && first != "*" {
			return first
		}
	}
	return contentv1alpha1.DefaultLocale
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.Ping(r.Context()); err != nil {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

type meResponse struct {
	ID string `json:"id"`
	// Mode tells the web app whether sign-in exists at all.
	Mode           Mode        `json:"mode"`
	Guest          bool        `json:"guest"`
	Name           string      `json:"name,omitempty"`
	Email          string      `json:"email,omitempty"`
	AvatarURL      string      `json:"avatarUrl,omitempty"`
	XP             int64       `json:"xp"`
	Streak         int         `json:"streak"`
	LongestStreak  int         `json:"longestStreak"`
	PracticedToday bool        `json:"practicedToday"`
	Today          *todayStats `json:"today,omitempty"`
}

type todayStats struct {
	XP      int `json:"xp"`
	GoalXP  int `json:"goalXp"`
	Lessons int `json:"lessons"`
	Labs    int `json:"labs"`
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u, err := s.Store.User(ctx, userID(ctx))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// Emails go out in the language of the site the learner last opened.
	if loc := urlLocale(locale(r)); loc != u.Locale {
		if err := s.Store.SetLocale(ctx, u.ID, loc); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	start := s.startOfToday()
	days, err := s.Store.XPByDay(ctx, u.ID, start, s.Location)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	lessons, err := s.Store.LessonsCompletedSince(ctx, u.ID, start)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	labs, err := s.Store.LabsCompletedSince(ctx, u.ID, start)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	resp := s.meFrom(u)
	resp.Today = &todayStats{GoalXP: learning.DailyGoalXP, Lessons: lessons, Labs: labs}
	for _, d := range days {
		resp.Today.XP += d.XP
	}
	writeJSON(w, http.StatusOK, resp)
}

type activityDay struct {
	Date string `json:"date"`
	XP   int    `json:"xp"`
}

type activityEvent struct {
	Kind        string    `json:"kind"`
	Lesson      string    `json:"lesson"`
	Title       string    `json:"title"`
	XP          int       `json:"xp"`
	CompletedAt time.Time `json:"completedAt"`
}

// activity returns XP per day for the last 14 weeks and the latest completed lessons.
func (s *Server) activity(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := userID(ctx)
	since := s.startOfToday().AddDate(0, 0, -97)
	days, err := s.Store.XPByDay(ctx, id, since, s.Location)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	recent, err := s.Store.RecentCompletions(ctx, id, 8)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := struct {
		Days   []activityDay   `json:"days"`
		Recent []activityEvent `json:"recent"`
	}{Days: []activityDay{}, Recent: []activityEvent{}}
	for _, d := range days {
		out.Days = append(out.Days, activityDay{Date: d.Day.Format(time.DateOnly), XP: d.XP})
	}
	loc := locale(r)
	for _, c := range recent {
		title := c.Lesson
		if c.Kind == "checkpoint" {
			track, unit, _ := strings.Cut(c.Lesson, "/")
			title = s.Catalog.UnitTitle(ctx, track, unit, loc)
		} else if c.Kind == "exam" {
			title = s.Catalog.TrackTitle(ctx, c.Lesson, loc)
		} else if c.Kind == "lab" {
			if l, err := s.Catalog.Lab(ctx, c.Lesson); err == nil {
				title = l.Spec.Title.In(loc)
			}
		} else if l, err := s.Catalog.RawLesson(ctx, c.Lesson); err == nil {
			title = l.Spec.Title.In(loc)
		}
		out.Recent = append(out.Recent, activityEvent{Kind: c.Kind, Lesson: c.Lesson, Title: title, XP: c.XP, CompletedAt: c.CompletedAt})
	}
	writeJSON(w, http.StatusOK, out)
}

type leaderboardEntry struct {
	Rank int    `json:"rank"`
	User string `json:"user"`
	XP   int    `json:"xp"`
	Me   bool   `json:"me"`
}

// leaderboard ranks learners by XP earned since Monday.
func (s *Server) leaderboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start := learning.WeekStart(s.Now(), s.Location)
	entries, err := s.Store.Leaderboard(ctx, start, 30)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	resets := start.AddDate(0, 0, 7)
	out := struct {
		Entries         []leaderboardEntry `json:"entries"`
		ResetsAt        time.Time          `json:"resetsAt"`
		ResetsInSeconds int                `json:"resetsInSeconds"`
	}{Entries: []leaderboardEntry{}, ResetsAt: resets, ResetsInSeconds: int(resets.Sub(s.Now()).Seconds())}
	for i, e := range entries {
		out.Entries = append(out.Entries, leaderboardEntry{Rank: i + 1, User: e.Name, XP: e.XP, Me: e.UserID == userID(ctx)})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) startOfToday() time.Time {
	y, m, d := s.Now().In(s.Location).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, s.Location)
}

func (s *Server) meFrom(u store.User) meResponse {
	today := s.today()
	return meResponse{
		ID:             u.ID,
		Mode:           s.Auth.mode(),
		Guest:          u.Guest(),
		Name:           u.Name,
		Email:          u.Email,
		AvatarURL:      u.AvatarURL,
		XP:             u.XP,
		Streak:         learning.CurrentStreak(u.Streak, u.LastActiveDate, today),
		LongestStreak:  u.LongestStreak,
		PracticedToday: u.LastActiveDate != nil && u.LastActiveDate.Equal(today),
	}
}

// progress loads what the current user has done, to mark it in listings.
func (s *Server) progress(ctx context.Context) (catalog.Progress, error) {
	var p catalog.Progress
	var err error
	id := userID(ctx)
	if p.CompletedLessons, err = s.Store.CompletedLessons(ctx, id); err != nil {
		return p, err
	}
	if p.PassedLabs, err = s.Store.PassedLabs(ctx, id); err != nil {
		return p, err
	}
	if p.ReadConcepts, err = s.Store.ReadConcepts(ctx, id); err != nil {
		return p, err
	}
	p.PassedCheckpoints, err = s.Store.PassedCheckpoints(ctx, id)
	return p, err
}

func (s *Server) tracks(w http.ResponseWriter, r *http.Request) {
	p, err := s.progress(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	tracks, err := s.Catalog.Tracks(r.Context(), locale(r), p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tracks": tracks})
}

func (s *Server) startAttempt(w http.ResponseWriter, r *http.Request) {
	lesson, err := s.Catalog.RawLesson(r.Context(), r.PathValue("lesson"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if lesson.Spec.Bank {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	p, err := s.progress(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if unit, ok, err := s.Catalog.LessonModule(r.Context(), lesson, locale(r), p); err != nil {
		s.fail(w, r, err)
		return
	} else if ok && unit.Locked {
		writeJSON(w, http.StatusForbidden, apiError("an earlier module is not complete yet", "module_locked"))
		return
	}
	a, err := s.Store.CreateAttempt(r.Context(), userID(r.Context()), lesson.Name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	pub := catalog.Public(lesson, locale(r))
	if pub.Concepts, err = s.Catalog.ConceptLinks(r.Context(), lesson.Spec.Concepts, locale(r)); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, roundStart{AttemptID: a.ID, Lesson: pub})
}

func (s *Server) concept(w http.ResponseWriter, r *http.Request) {
	p, err := s.progress(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	c, err := s.Catalog.Concept(r.Context(), r.PathValue("concept"), locale(r), p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// readConcept marks a concept as read. It earns no XP, so opening pages is not a way to farm it.
func (s *Server) readConcept(w http.ResponseWriter, r *http.Request) {
	links, err := s.Catalog.ConceptLinks(r.Context(), []string{r.PathValue("concept")}, locale(r))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if len(links) == 0 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err := s.Store.MarkConceptRead(r.Context(), userID(r.Context()), links[0].Name); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// roundStart opens a round of exercises: a lesson attempt, a review shift or a checkpoint.
type roundStart struct {
	AttemptID string         `json:"attemptId"`
	Lesson    catalog.Lesson `json:"lesson"`
	// PassPercent is the share of right answers a checkpoint needs.
	PassPercent int `json:"passPercent,omitempty"`
}

type answerRequest struct {
	ExerciseID string `json:"exerciseId"`
	catalog.Submission
}

type answerResponse struct {
	Correct  bool             `json:"correct"`
	Solution catalog.Solution `json:"solution"`
}

func (s *Server) answer(w http.ResponseWriter, r *http.Request) {
	var req answerRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	attempt, lesson, ok := s.openAttempt(w, r)
	if !ok {
		return
	}
	ex, found := catalog.FindExercise(lesson, req.ExerciseID)
	if !found {
		writeError(w, http.StatusBadRequest, "exercise is not part of this lesson")
		return
	}
	if !catalog.Answerable(ex, req.Submission) {
		writeError(w, http.StatusBadRequest, "a flashcard needs a recall rating: again, hard, good or easy")
		return
	}
	correct, sol := catalog.Grade(ex, req.Submission, locale(r))
	if err := s.Store.AddAnswer(r.Context(), attempt.ID, ex.ID, correct); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, answerResponse{Correct: correct, Solution: sol})
}

type completeResponse struct {
	Score learning.Score `json:"score"`
	// XPAwarded is what the learner got: score.total the first time, less on repeats.
	XPAwarded       int             `json:"xpAwarded"`
	Reward          learning.Reward `json:"reward"`
	DurationSeconds int             `json:"durationSeconds"`
	StreakExtended  bool            `json:"streakExtended"`
	Me              meResponse      `json:"me"`
}

func (s *Server) complete(w http.ResponseWriter, r *http.Request) {
	attempt, lesson, ok := s.openAttempt(w, r)
	if !ok {
		return
	}
	answers, err := s.Store.Answers(r.Context(), attempt.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !learning.Finished(catalog.ExerciseIDs(lesson), answers) {
		writeError(w, http.StatusConflict, "some exercises have no correct answer yet")
		return
	}
	score := learning.ScoreLesson(len(lesson.Spec.Exercises), answers)
	c, err := s.Store.CompleteAttempt(r.Context(), attempt.ID, attempt.UserID, score.Total, s.day())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, completeResponse{
		Score:           score,
		XPAwarded:       c.XP,
		Reward:          c.Reward,
		DurationSeconds: int(s.Now().Sub(attempt.StartedAt).Seconds()),
		StreakExtended:  c.StreakExtended,
		Me:              s.meFrom(c.User),
	})
}

// openAttempt loads an attempt of the current user that is still open, and its lesson.
func (s *Server) openAttempt(w http.ResponseWriter, r *http.Request) (store.Attempt, *contentv1alpha1.Lesson, bool) {
	a, err := s.Store.Attempt(r.Context(), r.PathValue("attempt"), userID(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return a, nil, false
	}
	if a.CompletedAt != nil {
		writeError(w, http.StatusConflict, "lesson attempt already completed")
		return a, nil, false
	}
	l, err := s.Catalog.RawLesson(r.Context(), a.Lesson)
	if err != nil {
		s.fail(w, r, err)
		return a, nil, false
	}
	return a, l, true
}

func (s *Server) today() time.Time { return learning.Day(s.Now(), s.Location) }

func (s *Server) day() store.Day { return store.Day{Date: s.today(), Start: s.startOfToday()} }

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, catalog.ErrNotFound), errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, store.ErrAlreadyCompleted):
		writeError(w, http.StatusConflict, "lesson attempt already completed")
	default:
		s.Log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{errorKey: msg})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			return
		}
		s.Log.Info("request", "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration", time.Since(start))
	})
}
