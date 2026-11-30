package httpapi

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/learning"
)

func later(d time.Duration) func() time.Time { return func() time.Time { return time.Now().Add(d) } }

type shiftStatusReply struct {
	Due       int    `json:"due"`
	Size      int    `json:"size"`
	DoneToday bool   `json:"doneToday"`
	NextDue   string `json:"nextDue"`
}

func status(t *testing.T, h http.Handler) shiftStatusReply {
	t.Helper()
	r := call(t, h, http.MethodGet, "/api/v1/shift", nil)
	expect(t, r, http.StatusOK)
	var s shiftStatusReply
	r.decode(t, &s)
	return s
}

func TestReviewShift(t *testing.T) {
	e := newEnv(t)
	ana := e.as("ana")

	// Pass the lesson: ps right the first time, build only on the second try.
	id := startAttempt(t, ana)
	answer(t, ana, id, map[string]any{"exerciseId": "ps", "choice": 1})
	answer(t, ana, id, map[string]any{"exerciseId": "build", "tokens": []string{"wrong"}})
	answer(t, ana, id, map[string]any{"exerciseId": "build", "tokens": []string{"docker", "build", "."}})
	expect(t, call(t, ana, http.MethodPost, "/api/v1/attempts/"+id+"/complete", nil), http.StatusOK)

	// Nothing is due the day a lesson is learned.
	st := status(t, ana)
	tomorrow := time.Now().In(e.loc).AddDate(0, 0, 1).Format(time.DateOnly)
	if st.Due != 0 || st.NextDue != tomorrow || st.DoneToday {
		t.Fatalf("status today: %+v, want next due %s", st, tomorrow)
	}
	expect(t, call(t, ana, http.MethodPost, "/api/v1/shifts", nil), http.StatusConflict)

	// Tomorrow, the exercise that took two tries is due.
	next := e.asAt("ana", later(24*time.Hour))
	if st := status(t, next); st.Due != 1 || st.Size != 1 {
		t.Fatalf("status tomorrow: %+v", st)
	}
	r := call(t, next, http.MethodPost, "/api/v1/shifts?locale=pt-BR", nil)
	expect(t, r, http.StatusCreated)
	if bytes.Contains(r.body, []byte("answerTokens")) || bytes.Contains(r.body, []byte("SECRET")) {
		t.Fatalf("shift leaked answers: %s", r.body)
	}
	var started struct {
		AttemptID string         `json:"attemptId"`
		Lesson    catalog.Lesson `json:"lesson"`
	}
	r.decode(t, &started)
	if len(started.Lesson.Exercises) != 1 || started.Lesson.Exercises[0].ID != "first-commands:build" || started.Lesson.Exercises[0].Source != "Primeiros comandos" {
		t.Fatalf("shift exercises: %+v", started.Lesson.Exercises)
	}
	sid := started.AttemptID
	base := "/api/v1/shifts/" + sid

	// Only the shift's own exercises, only for its owner.
	expect(t, call(t, next, http.MethodPost, base+"/answers", map[string]any{"exerciseId": "first-commands:ps", "choice": 1}), http.StatusBadRequest)
	bia := e.asAt("bia", later(24*time.Hour))
	expect(t, call(t, bia, http.MethodPost, base+"/answers", map[string]any{"exerciseId": "first-commands:build", "tokens": []string{"docker", "build", "."}}), http.StatusNotFound)
	expect(t, call(t, bia, http.MethodPost, base+"/complete", nil), http.StatusNotFound)

	reply := func(tokens ...string) answerReply {
		r := call(t, next, http.MethodPost, base+"/answers", map[string]any{"exerciseId": "first-commands:build", "tokens": tokens})
		expect(t, r, http.StatusOK)
		var a answerReply
		r.decode(t, &a)
		return a
	}
	if a := reply("build", "docker", "."); a.Correct || len(a.Solution.Tokens) != 3 {
		t.Fatalf("wrong answer: %+v", a)
	}
	expect(t, call(t, next, http.MethodPost, base+"/complete", nil), http.StatusConflict)
	if !reply("docker", "build", ".").Correct {
		t.Fatal("right answer graded wrong")
	}

	r = call(t, next, http.MethodPost, base+"/complete", nil)
	expect(t, r, http.StatusOK)
	var done completeResponse
	r.decode(t, &done)
	if done.XPAwarded != 10 || done.Reward != learning.RewardFirst || done.Score.Mistakes != 1 {
		t.Fatalf("completion: %+v", done)
	}
	expect(t, call(t, next, http.MethodPost, base+"/complete", nil), http.StatusConflict)
	expect(t, call(t, next, http.MethodPost, base+"/answers", map[string]any{"exerciseId": "first-commands:build", "tokens": []string{"docker", "build", "."}}), http.StatusConflict)

	// Missed once, so it comes back the next day. (Whether today's shift is
	// done is covered by the store tests: this server's clock runs a day ahead
	// of the database's now().)
	if st := status(t, next); st.Due != 0 || st.NextDue == "" {
		t.Fatalf("status after the shift: %+v", st)
	}

	// Three days in, both exercises are due again.
	if st := status(t, e.asAt("ana", later(72*time.Hour))); st.Due != 2 {
		t.Fatalf("status on day 3: %+v", st)
	}
}

func TestShiftSkipsExercisesThatNoLongerExist(t *testing.T) {
	e := newEnv(t)
	ana := e.as("ana")
	id := startAttempt(t, ana)
	answer(t, ana, id, map[string]any{"exerciseId": "ps", "choice": 1})
	answer(t, ana, id, map[string]any{"exerciseId": "build", "tokens": []string{"docker", "build", "."}})
	expect(t, call(t, ana, http.MethodPost, "/api/v1/attempts/"+id+"/complete", nil), http.StatusOK)

	// The lesson is unpublished: its exercises stay queued but cannot be asked.
	l := lesson()
	if err := e.k8s.Delete(t.Context(), l); err != nil {
		t.Fatal(err)
	}
	expect(t, call(t, e.asAt("ana", later(72*time.Hour)), http.MethodPost, "/api/v1/shifts", nil), http.StatusConflict)
}
