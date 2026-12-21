package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/learning"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

// A practice exam (simulado) is a timed round of questions from
// every module of a certification track, as the real exam: answers can change
// until the end, and nothing is graded or revealed before it. The server keeps
// the time. An exam left open is graded with what it has the first time it is
// loaded after its end. Questions are identified as "<lesson>:<exercise>".

type examSummary struct {
	ID          string    `json:"id"`
	Score       int       `json:"score"`
	Passed      bool      `json:"passed"`
	CompletedAt time.Time `json:"completedAt"`
}

type openExam struct {
	ID          string `json:"id"`
	SecondsLeft int    `json:"secondsLeft"`
}

type examsResponse struct {
	// Questions an exam asks, out of Pool.
	Questions int           `json:"questions"`
	Pool      int           `json:"pool"`
	Minutes   int           `json:"minutes"`
	PassScore int           `json:"passScore"`
	MaxScore  int           `json:"maxScore"`
	Open      *openExam     `json:"open,omitempty"`
	History   []examSummary `json:"history"`
}

// exams describes the practice exam of a track and lists the learner's past ones.
func (s *Server) exams(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pool, ok := s.examPool(w, r)
	if !ok {
		return
	}
	if _, err := s.closeOverdueExam(ctx, pool.Track.Name); err != nil {
		s.fail(w, r, err)
		return
	}
	list, err := s.Store.Exams(ctx, userID(ctx), pool.Track.Name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := examsResponse{
		Questions: min(pool.Format.Questions, pool.Size()), Pool: pool.Size(), Minutes: pool.Format.Minutes,
		PassScore: pool.Format.PassScore, MaxScore: learning.ExamMaxScore, History: []examSummary{},
	}
	for _, e := range list {
		if e.CompletedAt == nil {
			out.Open = &openExam{ID: e.ID, SecondsLeft: s.secondsLeft(e)}
			continue
		}
		out.History = append(out.History, examSummary{ID: e.ID, Score: e.Score, Passed: e.Passed, CompletedAt: *e.CompletedAt})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) examPool(w http.ResponseWriter, r *http.Request) (catalog.ExamPool, bool) {
	p, err := s.progress(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return catalog.ExamPool{}, false
	}
	pool, err := s.Catalog.ExamPool(r.Context(), r.PathValue("track"), locale(r), p)
	if err == nil && pool.Size() == 0 {
		err = catalog.ErrNotFound
	}
	if err != nil {
		s.fail(w, r, err)
		return pool, false
	}
	return pool, true
}

// startExam opens a practice exam, or resumes the one the learner has open.
func (s *Server) startExam(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pool, ok := s.examPool(w, r)
	if !ok {
		return
	}
	track := pool.Track.Name
	open, err := s.closeOverdueExam(ctx, track)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if open != "" {
		writeJSON(w, http.StatusOK, map[string]string{"id": open})
		return
	}
	asked, err := s.Store.ExamAsked(ctx, userID(ctx), track)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	drawn := pool.Draw(pool.Format.Questions, func(it catalog.PoolItem) int { return asked[store.ShiftItem(it)] })
	items := make([]store.ExamItem, len(drawn))
	for i, q := range drawn {
		items[i] = store.ExamItem{Unit: q.Unit, ShiftItem: store.ShiftItem(q.PoolItem)}
	}
	now := s.Now()
	id, created, err := s.Store.CreateExam(ctx, userID(ctx), track, now, now.Add(time.Duration(pool.Format.Minutes)*time.Minute), items)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]string{"id": id})
}

// closeOverdueExam grades the track's open exam when its time ran out. It
// returns the id of the exam that is still open, if any.
func (s *Server) closeOverdueExam(ctx context.Context, track string) (string, error) {
	list, err := s.Store.Exams(ctx, userID(ctx), track)
	if err != nil {
		return "", err
	}
	for _, e := range list {
		if e.CompletedAt != nil {
			continue
		}
		if !s.overdue(e) {
			return e.ID, nil
		}
		if err := s.gradeExam(ctx, e); err != nil && !errors.Is(err, store.ErrAlreadyCompleted) {
			return "", err
		}
	}
	return "", nil
}

func (s *Server) overdue(e store.Exam) bool {
	return s.Now().After(e.EndsAt.Add(learning.ExamGrace))
}

func (s *Server) secondsLeft(e store.Exam) int {
	return max(0, int(e.EndsAt.Sub(s.Now()).Seconds()))
}

// gradeExam scores the saved answers of an exam and closes it.
func (s *Server) gradeExam(ctx context.Context, e store.Exam) error {
	format, err := s.Catalog.ExamFormat(ctx, e.Track)
	if err != nil {
		return err
	}
	return s.Store.CompleteExam(ctx, e.ID, userID(ctx), learning.ExamXP, s.day(), s.Now(), learning.ExamGrace,
		func(items []store.ExamItem) (store.ExamGrade, error) {
			var g store.ExamGrade
			points, maxPoints := 0, 0
			for _, it := range items {
				l, err := s.Catalog.RawLesson(ctx, it.Lesson)
				if err != nil && !errors.Is(err, catalog.ErrNotFound) {
					return g, err
				}
				var p store.ItemPoints
				// A question removed since the exam started counts for nothing.
				if err == nil {
					if ex, ok := catalog.FindExercise(l, it.ExerciseID); ok {
						sub, err := submissionOf(it)
						if err != nil {
							return g, err
						}
						p.Points, p.Max, _ = catalog.Score(ex, sub, "")
						if format.AllOrNothing {
							p.Points, p.Max = p.Points/p.Max, 1
						}
					}
				}
				points += p.Points
				maxPoints += p.Max
				g.Points = append(g.Points, p)
			}
			g.Score = learning.ExamScore(points, maxPoints)
			g.Passed = g.Score >= format.PassScore
			return g, nil
		})
}

func submissionOf(it store.ExamItem) (catalog.Submission, error) {
	var sub catalog.Submission
	if it.Submission == nil {
		return sub, nil
	}
	return sub, json.Unmarshal(it.Submission, &sub)
}

type examQuestion struct {
	Unit       string           `json:"unit"`
	Exercise   catalog.Exercise `json:"exercise"`
	Submission json.RawMessage  `json:"submission,omitempty"`
	Flagged    bool             `json:"flagged"`
	// Set once the exam is over.
	Points    int               `json:"points"`
	MaxPoints int               `json:"maxPoints,omitempty"`
	Solution  *catalog.Solution `json:"solution,omitempty"`
}

type examUnitResult struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Points    int    `json:"points"`
	MaxPoints int    `json:"maxPoints"`
}

type examResult struct {
	Score           int              `json:"score"`
	Passed          bool             `json:"passed"`
	PassScore       int              `json:"passScore"`
	MaxScore        int              `json:"maxScore"`
	XPAwarded       int              `json:"xpAwarded"`
	DurationSeconds int              `json:"durationSeconds"`
	Units           []examUnitResult `json:"units"`
}

type examResponse struct {
	ID          string         `json:"id"`
	Track       string         `json:"track"`
	Title       string         `json:"title"`
	SecondsLeft int            `json:"secondsLeft"`
	Questions   []examQuestion `json:"questions"`
	// Result is set once the exam is over.
	Result *examResult `json:"result,omitempty"`
}

// getExam returns an open exam with the answers so far, or a finished one with
// its result and the solution of each question.
func (s *Server) getExam(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("exam")
	e, err := s.Store.Exam(ctx, id, userID(ctx))
	if err == nil && e.CompletedAt == nil && s.overdue(e) {
		if err = s.gradeExam(ctx, e); err == nil || errors.Is(err, store.ErrAlreadyCompleted) {
			e, err = s.Store.Exam(ctx, id, userID(ctx))
		}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeExam(w, r, e)
}

func (s *Server) writeExam(w http.ResponseWriter, r *http.Request, e store.Exam) {
	ctx, loc := r.Context(), locale(r)
	done := e.CompletedAt != nil
	out := examResponse{ID: e.ID, Track: e.Track, Title: s.Catalog.TrackTitle(ctx, e.Track, loc), Questions: []examQuestion{}}
	units := []examUnitResult{}
	unitAt := map[string]int{}
	for _, it := range e.Items {
		if _, ok := unitAt[it.Unit]; !ok {
			unitAt[it.Unit] = len(units)
			units = append(units, examUnitResult{ID: it.Unit, Title: s.Catalog.UnitTitle(ctx, e.Track, it.Unit, loc)})
		}
		u := &units[unitAt[it.Unit]]
		u.Points += it.Points
		u.MaxPoints += it.MaxPoints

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
		q := examQuestion{Unit: it.Unit, Exercise: catalog.PublicExercise(ex, loc), Submission: it.Submission, Flagged: it.Flagged}
		q.Exercise.ID = store.ItemKey(it.Lesson, it.ExerciseID)
		if done {
			sub, err := submissionOf(it)
			if err != nil {
				s.fail(w, r, err)
				return
			}
			_, sol := catalog.Grade(ex, sub, loc)
			q.Points, q.MaxPoints, q.Solution = it.Points, it.MaxPoints, &sol
		} else {
			// No manual during the exam.
			q.Exercise.Manual = ""
		}
		out.Questions = append(out.Questions, q)
	}
	if done {
		format, err := s.Catalog.ExamFormat(ctx, e.Track)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		order := s.Catalog.UnitOrder(ctx, e.Track)
		slices.SortStableFunc(units, func(a, b examUnitResult) int { return order[a.ID] - order[b.ID] })
		out.Result = &examResult{
			Score: e.Score, Passed: e.Passed, PassScore: format.PassScore, MaxScore: learning.ExamMaxScore,
			XPAwarded: e.XP, DurationSeconds: int(e.CompletedAt.Sub(e.StartedAt).Seconds()), Units: units,
		}
	} else {
		out.SecondsLeft = s.secondsLeft(e)
	}
	writeJSON(w, http.StatusOK, out)
}

type examAnswerRequest struct {
	ExerciseID string `json:"exerciseId"`
	// Submission is the answer; null clears it.
	Submission *catalog.Submission `json:"submission"`
	Flagged    bool                `json:"flagged"`
}

// answerExam saves an answer without saying whether it is right.
func (s *Server) answerExam(w http.ResponseWriter, r *http.Request) {
	var req examAnswerRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	var sub json.RawMessage
	if req.Submission != nil {
		var err error
		if sub, err = json.Marshal(req.Submission); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	lesson, exercise, _ := strings.Cut(req.ExerciseID, ":")
	err := s.Store.AnswerExam(r.Context(), r.PathValue("exam"), userID(r.Context()),
		store.ShiftItem{Lesson: lesson, ExerciseID: exercise}, sub, req.Flagged, s.Now(), learning.ExamGrace)
	if errors.Is(err, store.ErrExamOver) || errors.Is(err, store.ErrAlreadyCompleted) {
		writeJSON(w, http.StatusConflict, apiError("the exam is over", "exam_over"))
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// completeExam grades the exam and returns its result. Completing a finished
// exam returns the same result, so a retry after a lost response is safe.
func (s *Server) completeExam(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("exam")
	e, err := s.Store.Exam(ctx, id, userID(ctx))
	if err == nil && e.CompletedAt == nil {
		if err = s.gradeExam(ctx, e); err == nil || errors.Is(err, store.ErrAlreadyCompleted) {
			e, err = s.Store.Exam(ctx, id, userID(ctx))
		}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeExam(w, r, e)
}
