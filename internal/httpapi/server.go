// Package httpapi exposes the learner-facing HTTP API under /api/v1.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/learning"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

type Server struct {
	Catalog  *catalog.Catalog
	Store    *store.Store
	Location *time.Location
	// DevUser is used while there is no authentication yet.
	DevUser string
	Now     func() time.Time
	Log     *slog.Logger
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /readyz", s.ready)

	mux.HandleFunc("GET /api/v1/me", s.withUser(s.me))
	mux.HandleFunc("GET /api/v1/tracks", s.withUser(s.tracks))
	mux.HandleFunc("POST /api/v1/lessons/{lesson}/attempts", s.withUser(s.startAttempt))
	mux.HandleFunc("POST /api/v1/attempts/{attempt}/answers", s.withUser(s.answer))
	mux.HandleFunc("POST /api/v1/attempts/{attempt}/complete", s.withUser(s.complete))
	return s.logRequests(mux)
}

type userKey struct{}

func userID(ctx context.Context) string { return ctx.Value(userKey{}).(string) }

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

func (s *Server) withUser(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := s.DevUser
		if err := s.Store.EnsureUser(r.Context(), id); err != nil {
			s.fail(w, r, err)
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), userKey{}, id)))
	}
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.Ping(r.Context()); err != nil {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

type meResponse struct {
	ID             string `json:"id"`
	XP             int64  `json:"xp"`
	Streak         int    `json:"streak"`
	LongestStreak  int    `json:"longestStreak"`
	PracticedToday bool   `json:"practicedToday"`
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u, err := s.Store.User(r.Context(), userID(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.meFrom(u))
}

func (s *Server) meFrom(u store.User) meResponse {
	today := s.today()
	return meResponse{
		ID:             u.ID,
		XP:             u.XP,
		Streak:         learning.CurrentStreak(u.Streak, u.LastActiveDate, today),
		LongestStreak:  u.LongestStreak,
		PracticedToday: u.LastActiveDate != nil && u.LastActiveDate.Equal(today),
	}
}

func (s *Server) tracks(w http.ResponseWriter, r *http.Request) {
	done, err := s.Store.CompletedLessons(r.Context(), userID(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	tracks, err := s.Catalog.Tracks(r.Context(), locale(r), done)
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
	a, err := s.Store.CreateAttempt(r.Context(), userID(r.Context()), lesson.Name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"attemptId": a.ID, "lesson": catalog.Public(lesson, locale(r))})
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
	correct, sol := catalog.Grade(ex, req.Submission, locale(r))
	if err := s.Store.AddAnswer(r.Context(), attempt.ID, ex.ID, correct); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, answerResponse{Correct: correct, Solution: sol})
}

type completeResponse struct {
	Score           learning.Score `json:"score"`
	DurationSeconds int            `json:"durationSeconds"`
	StreakExtended  bool           `json:"streakExtended"`
	Me              meResponse     `json:"me"`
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
	c, err := s.Store.CompleteAttempt(r.Context(), attempt.ID, attempt.UserID, score.Total, s.today())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, completeResponse{
		Score:           score,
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
	writeJSON(w, status, map[string]string{"error": msg})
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
