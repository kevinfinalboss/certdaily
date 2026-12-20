package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/learning"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

// A review shift is a short daily round of exercises from lessons the learner
// already passed, picked by spaced repetition. Its exercises are identified as
// "<lesson>:<exercise>" because they come from different lessons.

type shiftStatus struct {
	// Due is how many exercises are waiting today; Size is how many the next shift asks.
	Due       int    `json:"due"`
	Size      int    `json:"size"`
	DoneToday bool   `json:"doneToday"`
	NextDue   string `json:"nextDue,omitempty"`
}

func (s *Server) shift(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	due, next, err := s.Store.ReviewQueue(ctx, userID(ctx), s.today())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	done, err := s.Store.ShiftDoneToday(ctx, userID(ctx), s.startOfToday())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := shiftStatus{Due: due, Size: min(due, learning.ShiftSize), DoneToday: done}
	if next != nil {
		out.NextDue = next.Format(time.DateOnly)
	}
	writeJSON(w, http.StatusOK, out)
}

// startShift picks the most urgent due exercises that still exist in the
// catalog and opens a shift with them.
func (s *Server) startShift(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	due, err := s.Store.DueReviews(ctx, userID(ctx), s.today(), learning.ShiftSize*3)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	loc := locale(r)
	lesson := catalog.Lesson{Name: "oncall", Concepts: []catalog.Link{}, Exercises: []catalog.Exercise{}}
	var items []store.ShiftItem
	for _, it := range due {
		if len(items) == learning.ShiftSize {
			break
		}
		l, err := s.Catalog.RawLesson(ctx, it.Lesson)
		if errors.Is(err, catalog.ErrNotFound) {
			continue
		}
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
	if len(items) == 0 {
		writeError(w, http.StatusConflict, "nothing to review today")
		return
	}
	sh, err := s.Store.CreateShift(ctx, userID(ctx), items)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, roundStart{AttemptID: sh.ID, Lesson: lesson})
}

// openShift loads a shift of the current user that is still open.
func (s *Server) openShift(w http.ResponseWriter, r *http.Request) (store.Shift, bool) {
	sh, err := s.Store.Shift(r.Context(), r.PathValue("shift"), userID(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return sh, false
	}
	if sh.CompletedAt != nil {
		writeError(w, http.StatusConflict, "shift already completed")
		return sh, false
	}
	return sh, true
}

func (s *Server) answerShift(w http.ResponseWriter, r *http.Request) {
	var req answerRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	sh, ok := s.openShift(w, r)
	if !ok {
		return
	}
	lessonName, exerciseID, _ := strings.Cut(req.ExerciseID, ":")
	item := store.ShiftItem{Lesson: lessonName, ExerciseID: exerciseID}
	inShift := false
	for _, it := range sh.Items {
		inShift = inShift || it == item
	}
	if !inShift {
		writeError(w, http.StatusBadRequest, "exercise is not part of this shift")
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
	if !catalog.Answerable(ex, req.Submission) {
		writeError(w, http.StatusBadRequest, "a flashcard needs a recall rating: again, hard, good or easy")
		return
	}
	correct, sol := catalog.Grade(ex, req.Submission, locale(r))
	if err := s.Store.AnswerShift(r.Context(), sh.ID, sh.UserID, item, correct, req.Recall, s.today()); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, answerResponse{Correct: correct, Solution: sol})
}

func (s *Server) completeShift(w http.ResponseWriter, r *http.Request) {
	sh, ok := s.openShift(w, r)
	if !ok {
		return
	}
	answers, err := s.Store.ShiftAnswers(r.Context(), sh.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	keys := make([]string, len(sh.Items))
	for i, it := range sh.Items {
		keys[i] = store.ItemKey(it.Lesson, it.ExerciseID)
	}
	if !learning.Finished(keys, answers) {
		writeError(w, http.StatusConflict, "some exercises have no correct answer yet")
		return
	}
	score := learning.ScoreLesson(len(keys), answers)
	c, err := s.Store.CompleteShift(r.Context(), sh.ID, sh.UserID, score.Total, s.day())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, completeResponse{
		Score:           score,
		XPAwarded:       c.XP,
		Reward:          c.Reward,
		DurationSeconds: int(s.Now().Sub(sh.StartedAt).Seconds()),
		StreakExtended:  c.StreakExtended,
		Me:              s.meFrom(c.User),
	})
}
