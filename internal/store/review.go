package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/doublekt-corporate/certdaily/internal/learning"
)

// ReviewItem is one exercise of a completed lesson and when to review it.
type ReviewItem struct {
	Lesson       string
	ExerciseID   string
	IntervalDays int
	Lapses       int
	DueDate      time.Time
}

// ShiftItem is an exercise asked in a review shift.
type ShiftItem struct {
	Lesson     string
	ExerciseID string
}

// Shift is a daily review round.
type Shift struct {
	ID          string
	UserID      string
	StartedAt   time.Time
	CompletedAt *time.Time
	Items       []ShiftItem
}

// ItemKey identifies an exercise across lessons in answers and in the API.
func ItemKey(lesson, exerciseID string) string { return lesson + ":" + exerciseID }

// seedReviews schedules the exercises of a just-completed attempt, inside tx.
// Exercises answered right the first time come back later than the others.
// Exercises already scheduled keep their schedule.
func seedReviews(ctx context.Context, tx pgx.Tx, attemptID, userID, lesson string, today time.Time) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO review_items (user_id, lesson, exercise_id, interval_days, due_date)
		SELECT $2, $3, f.exercise_id, CASE WHEN f.correct THEN $5::int ELSE $6::int END,
		       $4::date + CASE WHEN f.correct THEN $5::int ELSE $6::int END
		FROM (SELECT DISTINCT ON (exercise_id) exercise_id, correct
		      FROM attempt_answers WHERE attempt_id = $1::uuid ORDER BY exercise_id, id) f
		ON CONFLICT DO NOTHING`,
		attemptID, userID, lesson, today, learning.FirstInterval(true), learning.FirstInterval(false))
	return err
}

// DueReviews returns exercises due on or before today, most overdue and most
// missed first.
func (s *Store) DueReviews(ctx context.Context, userID string, today time.Time, limit int) ([]ReviewItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT lesson, exercise_id, interval_days, lapses, due_date FROM review_items
		WHERE user_id = $1 AND due_date <= $2
		ORDER BY due_date, lapses DESC, lesson, exercise_id LIMIT $3`, userID, today, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (ReviewItem, error) {
		var it ReviewItem
		return it, r.Scan(&it.Lesson, &it.ExerciseID, &it.IntervalDays, &it.Lapses, &it.DueDate)
	})
}

// ReviewQueue summarizes what is waiting: how many exercises are due today and
// when the next one is due after that.
func (s *Store) ReviewQueue(ctx context.Context, userID string, today time.Time) (due int, next *time.Time, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE due_date <= $2), MIN(due_date) FILTER (WHERE due_date > $2)
		FROM review_items WHERE user_id = $1`, userID, today).Scan(&due, &next)
	return due, next, err
}

// ShiftDoneToday reports whether the user completed a shift since dayStart.
func (s *Store) ShiftDoneToday(ctx context.Context, userID string, dayStart time.Time) (bool, error) {
	var done bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM review_shifts WHERE user_id = $1 AND completed_at >= $2)`,
		userID, dayStart).Scan(&done)
	return done, err
}

// CreateShift opens a shift with the given exercises, in order.
func (s *Store) CreateShift(ctx context.Context, userID string, items []ShiftItem) (Shift, error) {
	sh := Shift{UserID: userID, Items: items}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO review_shifts (user_id) VALUES ($1) RETURNING id::text, started_at`, userID).
			Scan(&sh.ID, &sh.StartedAt); err != nil {
			return err
		}
		for i, it := range items {
			if _, err := tx.Exec(ctx,
				`INSERT INTO review_shift_items (shift_id, position, lesson, exercise_id) VALUES ($1::uuid, $2, $3, $4)`,
				sh.ID, i, it.Lesson, it.ExerciseID); err != nil {
				return err
			}
		}
		return nil
	})
	return sh, err
}

// Shift returns a shift owned by userID with its exercises.
func (s *Store) Shift(ctx context.Context, id, userID string) (Shift, error) {
	sh := Shift{ID: id, UserID: userID}
	err := s.pool.QueryRow(ctx,
		`SELECT started_at, completed_at FROM review_shifts WHERE id::text = $1 AND user_id = $2`, id, userID).
		Scan(&sh.StartedAt, &sh.CompletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return sh, ErrNotFound
	}
	if err != nil {
		return sh, err
	}
	rows, err := s.pool.Query(ctx,
		`SELECT lesson, exercise_id FROM review_shift_items WHERE shift_id = $1::uuid ORDER BY position`, id)
	if err != nil {
		return sh, err
	}
	sh.Items, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ShiftItem, error) {
		var it ShiftItem
		return it, r.Scan(&it.Lesson, &it.ExerciseID)
	})
	return sh, err
}

// AnswerShift records an answer in an open shift. The first answer to each
// exercise reschedules it: right moves it further out, wrong brings it back
// tomorrow. A flashcard passes its rating in recall, which sets how far out it
// moves; other exercises pass an empty recall. Later answers in the same shift
// only count for the score.
func (s *Store) AnswerShift(ctx context.Context, shiftID, userID string, item ShiftItem, correct bool, recall learning.Recall, today time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var completedAt *time.Time
		err := tx.QueryRow(ctx,
			`SELECT completed_at FROM review_shifts WHERE id::text = $1 AND user_id = $2 FOR UPDATE`,
			shiftID, userID).Scan(&completedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if completedAt != nil {
			return ErrAlreadyCompleted
		}
		var answered bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM review_answers WHERE shift_id = $1::uuid AND lesson = $2 AND exercise_id = $3)`,
			shiftID, item.Lesson, item.ExerciseID).Scan(&answered); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO review_answers (shift_id, lesson, exercise_id, correct) VALUES ($1::uuid, $2, $3, $4)`,
			shiftID, item.Lesson, item.ExerciseID, correct); err != nil {
			return err
		}
		if answered {
			return nil
		}
		var interval, lapses int
		err = tx.QueryRow(ctx, `
			SELECT interval_days, lapses FROM review_items
			WHERE user_id = $1 AND lesson = $2 AND exercise_id = $3 FOR UPDATE`,
			userID, item.Lesson, item.ExerciseID).Scan(&interval, &lapses)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // the exercise left the queue meanwhile; nothing to reschedule
		}
		if err != nil {
			return err
		}
		switch {
		case correct && recall.Valid():
			interval = learning.RecallInterval(interval, recall)
		case correct:
			interval = learning.NextInterval(interval)
		default:
			interval, lapses = 1, lapses+1
		}
		_, err = tx.Exec(ctx, `
			UPDATE review_items SET interval_days = $4, lapses = $5, due_date = $6::date + $4::int, reviewed_at = now()
			WHERE user_id = $1 AND lesson = $2 AND exercise_id = $3`,
			userID, item.Lesson, item.ExerciseID, interval, lapses, today)
		return err
	})
}

// ShiftAnswers returns the answers of a shift in order, keyed by ItemKey.
func (s *Store) ShiftAnswers(ctx context.Context, shiftID string) ([]learning.Answer, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT lesson, exercise_id, correct FROM review_answers WHERE shift_id = $1::uuid ORDER BY id`, shiftID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (learning.Answer, error) {
		var lesson, ex string
		var a learning.Answer
		err := r.Scan(&lesson, &ex, &a.Correct)
		a.ExerciseID = ItemKey(lesson, ex)
		return a, err
	})
}

// CompleteShift closes a shift. The first shift of the day pays fullXP; later
// ones pay nothing but still count for the streak.
func (s *Store) CompleteShift(ctx context.Context, shiftID, userID string, fullXP int, day Day) (Completion, error) {
	var c Completion
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var completedAt *time.Time
		err := tx.QueryRow(ctx,
			`SELECT completed_at FROM review_shifts WHERE id::text = $1 AND user_id = $2 FOR UPDATE`,
			shiftID, userID).Scan(&completedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if completedAt != nil {
			return ErrAlreadyCompleted
		}
		var doneToday bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM review_shifts WHERE user_id = $1 AND completed_at >= $2)`,
			userID, day.Start).Scan(&doneToday); err != nil {
			return err
		}
		c.Reward = learning.RewardFor(learning.History{Before: doneToday, Today: doneToday})
		c.XP = learning.XPFor(fullXP, c.Reward)
		u, extended, err := awardXP(ctx, tx, userID, c.XP, day.Date)
		if err != nil {
			return err
		}
		c.User, c.StreakExtended = u, extended
		_, err = tx.Exec(ctx,
			`UPDATE review_shifts SET completed_at = now(), xp_awarded = $2 WHERE id = $1::uuid`, shiftID, c.XP)
		return err
	})
	return c, err
}
