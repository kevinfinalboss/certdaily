package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// events unions everything that earns XP: finished lessons, passed labs and review shifts.
const events = `WITH events AS (
	SELECT user_id, lesson AS item, 'lesson' AS kind, COALESCE(xp_awarded, 0) AS xp, completed_at
	FROM lesson_attempts WHERE completed_at IS NOT NULL
	UNION ALL
	SELECT user_id, lab AS item, 'lab' AS kind, xp, completed_at FROM lab_completions
	UNION ALL
	SELECT user_id, 'oncall' AS item, 'review' AS kind, COALESCE(xp_awarded, 0) AS xp, completed_at
	FROM review_shifts WHERE completed_at IS NOT NULL
)
`

// DayXP is the XP earned on one calendar day.
type DayXP struct {
	Day time.Time
	XP  int
}

// XPByDay sums XP per local calendar day from since onwards.
func (s *Store) XPByDay(ctx context.Context, userID string, since time.Time, loc *time.Location) ([]DayXP, error) {
	rows, err := s.pool.Query(ctx, events+`
		SELECT (completed_at AT TIME ZONE $3)::date AS day, SUM(xp)::int
		FROM events WHERE user_id = $1 AND completed_at >= $2
		GROUP BY day ORDER BY day`, userID, since, loc.String())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (DayXP, error) {
		var d DayXP
		return d, r.Scan(&d.Day, &d.XP)
	})
}

// CompletedLesson is a finished lesson or passed lab, newest first.
type CompletedLesson struct {
	Lesson      string
	Kind        string
	XP          int
	CompletedAt time.Time
}

func (s *Store) RecentCompletions(ctx context.Context, userID string, limit int) ([]CompletedLesson, error) {
	rows, err := s.pool.Query(ctx, events+`
		SELECT item, kind, xp, completed_at FROM events
		WHERE user_id = $1 ORDER BY completed_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (CompletedLesson, error) {
		var c CompletedLesson
		return c, r.Scan(&c.Lesson, &c.Kind, &c.XP, &c.CompletedAt)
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

// LabsCompletedSince counts labs passed from since onwards.
func (s *Store) LabsCompletedSince(ctx context.Context, userID string, since time.Time) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM lab_completions WHERE user_id = $1 AND completed_at >= $2`, userID, since).Scan(&n)
	return n, err
}

type LeaderboardEntry struct {
	UserID string
	XP     int
}

// Leaderboard ranks users by XP earned from since onwards.
func (s *Store) Leaderboard(ctx context.Context, since time.Time, limit int) ([]LeaderboardEntry, error) {
	rows, err := s.pool.Query(ctx, events+`
		SELECT user_id, SUM(xp)::int AS total FROM events
		WHERE completed_at >= $1
		GROUP BY user_id ORDER BY total DESC, user_id LIMIT $2`, since, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (LeaderboardEntry, error) {
		var e LeaderboardEntry
		return e, r.Scan(&e.UserID, &e.XP)
	})
}
