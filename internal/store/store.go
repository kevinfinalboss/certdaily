// Package store keeps learner progress in Postgres.
package store

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/doublekt-corporate/certdaily/internal/learning"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrAlreadyCompleted = errors.New("attempt already completed")
	// ErrUnanswered is returned when completing a round with exercises left.
	ErrUnanswered = errors.New("some exercises have no answer yet")
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	pool *pgxpool.Pool
}

func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

// Migrate applies pending migrations in file name order, one transaction each.
func (s *Store) Migrate(ctx context.Context) error {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	const lockID = 7_428_311
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockID); err != nil {
		return err
	}
	defer conn.Exec(context.WithoutCancel(ctx), `SELECT pg_advisory_unlock($1)`, lockID) //nolint:errcheck

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}

	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	slices.Sort(files)
	for _, f := range files {
		var exists bool
		if err := conn.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, f).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sql, err := migrations.ReadFile(f)
		if err != nil {
			return err
		}
		err = pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, f)
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %s: %w", f, err)
		}
	}
	return nil
}

type User struct {
	ID             string
	XP             int64
	Streak         int
	LongestStreak  int
	LastActiveDate *time.Time
	// Name, Email and AvatarURL are empty for a guest.
	Name      string
	Email     string
	AvatarURL string
	// Locale is the site language the user last opened: en or pt-br.
	Locale string
}

// Guest reports whether the user has not signed in with an account yet.
func (u User) Guest() bool { return u.Email == "" }

const userColumns = `xp, streak, longest_streak, last_active_date,
	coalesce(name, ''), coalesce(email, ''), coalesce(avatar_url, ''), locale`

func (u *User) scanArgs() []any {
	return []any{&u.XP, &u.Streak, &u.LongestStreak, &u.LastActiveDate, &u.Name, &u.Email, &u.AvatarURL, &u.Locale}
}

func (s *Store) User(ctx context.Context, id string) (User, error) {
	u := User{ID: id}
	err := s.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id).
		Scan(u.scanArgs()...)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

func (s *Store) CompletedLessons(ctx context.Context, userID string) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT DISTINCT lesson FROM lesson_attempts WHERE user_id = $1 AND completed_at IS NOT NULL`, userID)
	if err != nil {
		return nil, err
	}
	lessons, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(lessons))
	for _, l := range lessons {
		out[l] = true
	}
	return out, nil
}

type Attempt struct {
	ID          string
	UserID      string
	Lesson      string
	StartedAt   time.Time
	CompletedAt *time.Time
}

func (s *Store) CreateAttempt(ctx context.Context, userID, lesson string) (Attempt, error) {
	a := Attempt{UserID: userID, Lesson: lesson}
	err := s.pool.QueryRow(ctx,
		`INSERT INTO lesson_attempts (user_id, lesson) VALUES ($1, $2) RETURNING id::text, started_at`,
		userID, lesson).Scan(&a.ID, &a.StartedAt)
	return a, err
}

// Attempt returns an attempt owned by userID.
func (s *Store) Attempt(ctx context.Context, id, userID string) (Attempt, error) {
	a := Attempt{ID: id, UserID: userID}
	err := s.pool.QueryRow(ctx,
		`SELECT lesson, started_at, completed_at FROM lesson_attempts WHERE id::text = $1 AND user_id = $2`,
		id, userID).Scan(&a.Lesson, &a.StartedAt, &a.CompletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

func (s *Store) AddAnswer(ctx context.Context, attemptID, exerciseID string, correct bool) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO attempt_answers (attempt_id, exercise_id, correct) VALUES ($1::uuid, $2, $3)`,
		attemptID, exerciseID, correct)
	return err
}

func (s *Store) Answers(ctx context.Context, attemptID string) ([]learning.Answer, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT exercise_id, correct FROM attempt_answers WHERE attempt_id = $1::uuid ORDER BY id`, attemptID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (learning.Answer, error) {
		var a learning.Answer
		return a, r.Scan(&a.ExerciseID, &a.Correct)
	})
}

type Completion struct {
	User           User
	StreakExtended bool
	// XP actually awarded, after the repeat rules.
	XP     int
	Reward learning.Reward
}

// Day is the learner's current calendar day: the date for streaks and the
// instant it started, to tell what was done today.
type Day struct {
	Date  time.Time
	Start time.Time
}

// lockUser serializes completions of one user, so two at once cannot both
// be paid as the first.
func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID)
	return err
}

// CompleteAttempt closes the attempt, pays fullXP under the repeat rules and
// updates the streak for today.
func (s *Store) CompleteAttempt(ctx context.Context, attemptID, userID string, fullXP int, day Day) (Completion, error) {
	var c Completion
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var completedAt *time.Time
		var lesson string
		err := tx.QueryRow(ctx,
			`SELECT completed_at, lesson FROM lesson_attempts WHERE id::text = $1 AND user_id = $2 FOR UPDATE`,
			attemptID, userID).Scan(&completedAt, &lesson)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if completedAt != nil {
			return ErrAlreadyCompleted
		}

		var h learning.History
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) > 0, COUNT(*) FILTER (WHERE completed_at >= $3) > 0
			FROM lesson_attempts WHERE user_id = $1 AND lesson = $2 AND completed_at IS NOT NULL`,
			userID, lesson, day.Start).Scan(&h.Before, &h.Today); err != nil {
			return err
		}
		c.Reward = learning.RewardFor(h)
		c.XP = learning.XPFor(fullXP, c.Reward)
		xp := c.XP

		u, extended, err := awardXP(ctx, tx, userID, xp, day.Date)
		if err != nil {
			return err
		}
		c.StreakExtended = extended
		if _, err := tx.Exec(ctx,
			`UPDATE lesson_attempts SET completed_at = now(), xp_awarded = $2 WHERE id = $1::uuid`,
			attemptID, xp); err != nil {
			return err
		}
		if err := seedReviews(ctx, tx, attemptID, userID, lesson, day.Date); err != nil {
			return err
		}
		c.User = u
		return nil
	})
	return c, err
}

// awardXP adds xp to the user and updates the streak for today, inside tx.
func awardXP(ctx context.Context, tx pgx.Tx, userID string, xp int, today time.Time) (User, bool, error) {
	u := User{ID: userID}
	if err := tx.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1 FOR UPDATE`, userID).
		Scan(u.scanArgs()...); err != nil {
		return u, false, err
	}
	var extended bool
	u.Streak, extended = learning.NextStreak(u.Streak, u.LastActiveDate, today)
	u.LongestStreak = max(u.LongestStreak, u.Streak)
	u.XP += int64(xp)
	u.LastActiveDate = &today
	_, err := tx.Exec(ctx,
		`UPDATE users SET xp = $2, streak = $3, longest_streak = $4, last_active_date = $5 WHERE id = $1`,
		userID, u.XP, u.Streak, u.LongestStreak, today)
	return u, extended, err
}

// CompleteLab records a passed lab session once and pays fullXP under the
// repeat rules. Recorded is false when the session was already recorded.
func (s *Store) CompleteLab(ctx context.Context, userID, session, lab string, fullXP int, day Day) (c Completion, recorded bool, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM lab_completions WHERE session = $1)`, session).Scan(&exists); err != nil || exists {
			return err
		}
		var h learning.History
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) > 0, COUNT(*) FILTER (WHERE completed_at >= $3) > 0
			FROM lab_completions WHERE user_id = $1 AND lab = $2`,
			userID, lab, day.Start).Scan(&h.Before, &h.Today); err != nil {
			return err
		}
		c.Reward = learning.RewardFor(h)
		c.XP = learning.XPFor(fullXP, c.Reward)
		if _, err := tx.Exec(ctx,
			`INSERT INTO lab_completions (session, user_id, lab, xp) VALUES ($1, $2, $3, $4)`,
			session, userID, lab, c.XP); err != nil {
			return err
		}
		u, extended, err := awardXP(ctx, tx, userID, c.XP, day.Date)
		if err != nil {
			return err
		}
		c.User, c.StreakExtended = u, extended
		recorded = true
		return nil
	})
	return c, recorded, err
}

// PassedLabs returns the labs a user has passed at least once.
func (s *Store) PassedLabs(ctx context.Context, userID string) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT lab FROM lab_completions WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	labs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(labs))
	for _, l := range labs {
		out[l] = true
	}
	return out, nil
}
