package httpapi

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"
	"strings"

	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/learning"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

// A checkpoint closes a module (unit) of a certification track. It asks a
// sample of the module's exercises once each, with no second tries, and passes
// at learning.CheckpointPassPercent. Passing it unlocks the next module. Its
// exercises are identified as "<lesson>:<exercise>", as in review shifts.

func (s *Server) startCheckpoint(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, err := s.progress(ctx)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	loc := locale(r)
	m, err := s.Catalog.Module(ctx, r.PathValue("track"), r.PathValue("unit"), loc, p)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if m.Unit.Locked {
		writeJSON(w, http.StatusForbidden, apiError("an earlier module is not complete yet", "module_locked"))
		return
	}
	if m.Unit.Checkpoint == nil || !m.Unit.Checkpoint.Ready {
		writeJSON(w, http.StatusConflict, apiError("finish the module's lessons first", "lessons_pending"))
		return
	}
	pool := m.Pool
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	pool = pool[:min(len(pool), learning.CheckpointSize)]

	lesson := catalog.Lesson{
		Name: "checkpoint", Title: m.Unit.Title, Track: m.Track.Name, Unit: m.Unit.ID,
		Concepts: []catalog.Link{}, Exercises: []catalog.Exercise{},
	}
	items := make([]store.ShiftItem, 0, len(pool))
	for _, it := range pool {
		l, err := s.Catalog.RawLesson(ctx, it.Lesson)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		ex, ok := catalog.FindExercise(l, it.ExerciseID)
		if !ok {
			continue
		}
		pub := catalog.PublicExercise(ex, loc)
		pub.ID = store.ItemKey(it.Lesson, it.ExerciseID)
		pub.Source = l.Spec.Title.In(loc)
		lesson.Exercises = append(lesson.Exercises, pub)
		items = append(items, store.ShiftItem{Lesson: it.Lesson, ExerciseID: it.ExerciseID})
	}
	cp, err := s.Store.CreateCheckpoint(ctx, userID(ctx), m.Track.Name, m.Unit.ID, items)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, roundStart{AttemptID: cp.ID, Lesson: lesson, PassPercent: learning.CheckpointPassPercent})
}

// openCheckpoint loads a checkpoint of the current user that is still open.
func (s *Server) openCheckpoint(w http.ResponseWriter, r *http.Request) (store.Checkpoint, bool) {
	cp, err := s.Store.Checkpoint(r.Context(), r.PathValue("checkpoint"), userID(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return cp, false
	}
	if cp.CompletedAt != nil {
		writeError(w, http.StatusConflict, "checkpoint already completed")
		return cp, false
	}
	return cp, true
}

func (s *Server) answerCheckpoint(w http.ResponseWriter, r *http.Request) {
	var req answerRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	cp, ok := s.openCheckpoint(w, r)
	if !ok {
		return
	}
	lessonName, exerciseID, _ := strings.Cut(req.ExerciseID, ":")
	item := store.ShiftItem{Lesson: lessonName, ExerciseID: exerciseID}
	inCheckpoint := false
	for _, it := range cp.Items {
		inCheckpoint = inCheckpoint || it == item
	}
	if !inCheckpoint {
		writeError(w, http.StatusBadRequest, "exercise is not part of this checkpoint")
		return
	}
	l, err := s.Catalog.RawLesson(r.Context(), lessonName)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ex, found := catalog.FindExercise(l, exerciseID)
	if !found {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	correct, sol := catalog.Grade(ex, req.Submission, locale(r))
	err = s.Store.AnswerCheckpoint(r.Context(), cp.ID, cp.UserID, item, correct)
	if errors.Is(err, store.ErrAlreadyAnswered) {
		writeError(w, http.StatusConflict, "exercise already answered")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, answerResponse{Correct: correct, Solution: sol})
}

type checkpointResult struct {
	Correct         int        `json:"correct"`
	Total           int        `json:"total"`
	Passed          bool       `json:"passed"`
	PassPercent     int        `json:"passPercent"`
	XPAwarded       int        `json:"xpAwarded"`
	DurationSeconds int        `json:"durationSeconds"`
	StreakExtended  bool       `json:"streakExtended"`
	Me              meResponse `json:"me"`
}

func (s *Server) completeCheckpoint(w http.ResponseWriter, r *http.Request) {
	cp, ok := s.openCheckpoint(w, r)
	if !ok {
		return
	}
	res, err := s.Store.CompleteCheckpoint(r.Context(), cp.ID, cp.UserID,
		learning.CheckpointPassPercent, learning.CheckpointXP, s.day())
	if errors.Is(err, store.ErrUnanswered) {
		writeError(w, http.StatusConflict, "some exercises have no answer yet")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, checkpointResult{
		Correct:         res.Correct,
		Total:           res.Total,
		Passed:          res.Passed,
		PassPercent:     learning.CheckpointPassPercent,
		XPAwarded:       res.XP,
		DurationSeconds: int(s.Now().Sub(cp.StartedAt).Seconds()),
		StreakExtended:  res.StreakExtended,
		Me:              s.meFrom(res.User),
	})
}
