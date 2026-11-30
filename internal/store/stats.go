package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// DayXP is the XP earned on one calendar day.
type DayXP struct {
	Day time.Time
	XP  int
}

// XPByDay sums XP per local calendar day from since onwards.
func (s *Store) XPByDay(ctx context.Context, userID string, since time.Time, loc *time.Location) ([]DayXP, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT (completed_at AT TIME ZONE $3)::date AS day, COALESCE(SUM(xp_awarded), 0)::int
		FROM lesson_attempts
		WHERE user_id = $1 AND completed_at IS NOT NULL AND completed_at >= $2
		GROUP BY day ORDER BY day`, userID, since, loc.String())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (DayXP, error) {
		var d DayXP
		return d, r.Scan(&d.Day, &d.XP)
	})
}

// Completion of a lesson attempt, newest first.
type CompletedLesson struct {
	Lesson      string
	XP          int
	CompletedAt time.Time
}

func (s *Store) RecentCompletions(ctx context.Context, userID string, limit int) ([]CompletedLesson, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT lesson, COALESCE(xp_awarded, 0), completed_at
		FROM lesson_attempts
		WHERE user_id = $1 AND completed_at IS NOT NULL
		ORDER BY completed_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (CompletedLesson, error) {
		var c CompletedLesson
		return c, r.Scan(&c.Lesson, &c.XP, &c.CompletedAt)
	})
}

// LessonsCompletedSince counts distinct lessons finished from since onwards.
func (s *Store) LessonsCompletedSince(ctx context.Context, userID string, since time.Time) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `
		SELECT COUNT(DISTINCT lesson) FROM lesson_attempts
		WHERE user_id = $1 AND completed_at >= $2`, userID, since).Scan(&n)
	return n, err
}

type LeaderboardEntry struct {
	UserID string
	XP     int
}

// Leaderboard ranks users by XP earned from since onwards.
func (s *Store) Leaderboard(ctx context.Context, since time.Time, limit int) ([]LeaderboardEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT user_id, SUM(xp_awarded)::int AS xp
		FROM lesson_attempts
		WHERE completed_at >= $1
		GROUP BY user_id ORDER BY xp DESC, user_id LIMIT $2`, since, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (LeaderboardEntry, error) {
		var e LeaderboardEntry
		return e, r.Scan(&e.UserID, &e.XP)
	})
}
