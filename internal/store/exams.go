package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrExamOver is returned when an exam is answered after its time ran out.
var ErrExamOver = errors.New("the exam's time is over")

// Exam is a practice exam of a certification track.
type Exam struct {
	ID          string
	UserID      string
	Track       string
	StartedAt   time.Time
	EndsAt      time.Time
	CompletedAt *time.Time
	// Score, Passed and XP are set once the exam is completed.
	Score  int
	Passed bool
	XP     int
	Items  []ExamItem
}

// ExamItem is a question of an exam and the learner's answer so far.
type ExamItem struct {
	Unit string
	ShiftItem
	// Submission is the answer as JSON, or nil without one.
	Submission json.RawMessage
	Flagged    bool
	// Points and MaxPoints are set once the exam is completed.
	Points    int
	MaxPoints int
}

// ExamGrade is what grading an exam gives: the points of each item, in order.
type ExamGrade struct {
	Points []ItemPoints
	Score  int
	Passed bool
}

type ItemPoints struct{ Points, Max int }

const examColumns = `id::text, user_id, track, started_at, ends_at, completed_at,
	COALESCE(score, 0), COALESCE(passed, false), COALESCE(xp_awarded, 0)`

func scanExam(r pgx.Row, e *Exam) error {
	return r.Scan(&e.ID, &e.UserID, &e.Track, &e.StartedAt, &e.EndsAt, &e.CompletedAt, &e.Score, &e.Passed, &e.XP)
}

// CreateExam opens an exam with the given questions, in order. When the
// learner already has an open exam for the track, that one stays and created
// is false.
func (s *Store) CreateExam(ctx context.Context, userID, track string, start, end time.Time, items []ExamItem) (id string, created bool, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx,
			`SELECT id::text FROM practice_exams WHERE user_id = $1 AND track = $2 AND completed_at IS NULL`,
			userID, track).Scan(&id)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		created = true
		if err := tx.QueryRow(ctx,
			`INSERT INTO practice_exams (user_id, track, started_at, ends_at) VALUES ($1, $2, $3, $4) RETURNING id::text`,
			userID, track, start, end).Scan(&id); err != nil {
			return err
		}
		for i, it := range items {
			if _, err := tx.Exec(ctx, `
				INSERT INTO practice_exam_items (exam_id, position, unit, lesson, exercise_id)
				VALUES ($1::uuid, $2, $3, $4, $5)`, id, i, it.Unit, it.Lesson, it.ExerciseID); err != nil {
				return err
			}
		}
		return nil
	})
	return id, created, err
}

// Exam returns an exam owned by userID with its questions.
func (s *Store) Exam(ctx context.Context, id, userID string) (Exam, error) {
	var e Exam
	err := scanExam(s.pool.QueryRow(ctx,
		`SELECT `+examColumns+` FROM practice_exams WHERE id::text = $1 AND user_id = $2`, id, userID), &e)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, ErrNotFound
	}
	if err != nil {
		return e, err
	}
	e.Items, err = examItems(ctx, s.pool, e.ID)
	return e, err
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func examItems(ctx context.Context, q querier, id string) ([]ExamItem, error) {
	rows, err := q.Query(ctx, `
		SELECT unit, lesson, exercise_id, submission, flagged, COALESCE(points, 0), COALESCE(max_points, 0)
		FROM practice_exam_items WHERE exam_id = $1::uuid ORDER BY position`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (ExamItem, error) {
		var it ExamItem
		return it, r.Scan(&it.Unit, &it.Lesson, &it.ExerciseID, &it.Submission, &it.Flagged, &it.Points, &it.MaxPoints)
	})
}

// Exams lists the learner's exams of a track without their questions, newest first.
func (s *Store) Exams(ctx context.Context, userID, track string) ([]Exam, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+examColumns+` FROM practice_exams WHERE user_id = $1 AND track = $2 ORDER BY started_at DESC`, userID, track)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Exam, error) {
		var e Exam
		return e, scanExam(r, &e)
	})
}

// ExamAsked counts how many of the learner's exams of a track asked each question.
func (s *Store) ExamAsked(ctx context.Context, userID, track string) (map[ShiftItem]int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT i.lesson, i.exercise_id, COUNT(*)::int
		FROM practice_exam_items i JOIN practice_exams e ON e.id = i.exam_id
		WHERE e.user_id = $1 AND e.track = $2 GROUP BY i.lesson, i.exercise_id`, userID, track)
	if err != nil {
		return nil, err
	}
	out := map[ShiftItem]int{}
	var it ShiftItem
	var n int
	_, err = pgx.ForEachRow(rows, []any{&it.Lesson, &it.ExerciseID, &n}, func() error {
		out[it] = n
		return nil
	})
	return out, err
}

// lockExam locks an open exam of userID for the transaction.
func lockExam(ctx context.Context, tx pgx.Tx, id, userID string) (Exam, error) {
	var e Exam
	err := scanExam(tx.QueryRow(ctx,
		`SELECT `+examColumns+` FROM practice_exams WHERE id::text = $1 AND user_id = $2 FOR UPDATE`, id, userID), &e)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, ErrNotFound
	}
	if err == nil && e.CompletedAt != nil {
		return e, ErrAlreadyCompleted
	}
	return e, err
}

// AnswerExam saves the answer to a question of an open exam, replacing the
// one before; a nil submission clears it. It returns ErrExamOver when now is
// past the exam's end and the grace.
func (s *Store) AnswerExam(ctx context.Context, id, userID string, item ShiftItem, submission json.RawMessage, flagged bool, now time.Time, grace time.Duration) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		e, err := lockExam(ctx, tx, id, userID)
		if err != nil {
			return err
		}
		if now.After(e.EndsAt.Add(grace)) {
			return ErrExamOver
		}
		tag, err := tx.Exec(ctx, `
			UPDATE practice_exam_items SET submission = $4, flagged = $5
			WHERE exam_id = $1::uuid AND lesson = $2 AND exercise_id = $3`, id, item.Lesson, item.ExerciseID, submission, flagged)
		if err == nil && tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return err
	})
}

// CompleteExam grades and closes an exam. Questions without an answer earn
// nothing. The first pass of a track pays xp. An exam the learner finished,
// with at least one answer, counts for the streak; one closed after its time
// ran out ends at that time and does not.
func (s *Store) CompleteExam(ctx context.Context, id, userID string, xp int, day Day, now time.Time, grace time.Duration, grade func([]ExamItem) (ExamGrade, error)) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		e, err := lockExam(ctx, tx, id, userID)
		if err != nil {
			return err
		}
		items, err := examItems(ctx, tx, id)
		if err != nil {
			return err
		}
		g, err := grade(items)
		if err != nil {
			return err
		}
		answered := false
		for i, it := range items {
			answered = answered || it.Submission != nil
			if _, err := tx.Exec(ctx,
				`UPDATE practice_exam_items SET points = $3, max_points = $4 WHERE exam_id = $1::uuid AND position = $2`,
				id, i, g.Points[i].Points, g.Points[i].Max); err != nil {
				return err
			}
		}
		var passedBefore bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM practice_exams WHERE user_id = $1 AND track = $2 AND passed)`,
			userID, e.Track).Scan(&passedBefore); err != nil {
			return err
		}
		if !g.Passed || passedBefore {
			xp = 0
		}
		if answered && !now.After(e.EndsAt.Add(grace)) {
			_, _, err = awardXP(ctx, tx, userID, xp, day.Date)
		} else {
			_, err = tx.Exec(ctx, `UPDATE users SET xp = xp + $2 WHERE id = $1`, userID, xp)
		}
		if err != nil {
			return err
		}
		completedAt := now
		if now.After(e.EndsAt) {
			completedAt = e.EndsAt
		}
		_, err = tx.Exec(ctx,
			`UPDATE practice_exams SET completed_at = $2, score = $3, passed = $4, xp_awarded = $5 WHERE id = $1::uuid`,
			id, completedAt, g.Score, g.Passed, xp)
		return err
	})
}
