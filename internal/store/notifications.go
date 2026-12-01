package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// EmailKind names an email the notifier sends.
type EmailKind string

const (
	EmailWelcome    EmailKind = "welcome"
	EmailStreakRisk EmailKind = "streak_risk"
	EmailStreakLost EmailKind = "streak_lost"
	EmailWeekly     EmailKind = "weekly"
	EmailReviewDue  EmailKind = "review_due"
)

// OptionalEmails are the emails a learner can turn off, with their column in email_preferences.
var OptionalEmails = map[EmailKind]string{
	EmailStreakRisk: "streak_risk",
	EmailStreakLost: "streak_lost",
	EmailWeekly:     "weekly",
	EmailReviewDue:  "review_due",
}

// engagementKinds are capped at one per user per day.
var engagementKinds = []string{string(EmailStreakRisk), string(EmailStreakLost), string(EmailWeekly), string(EmailReviewDue)}

// EmailPrefs says which optional emails a user gets.
type EmailPrefs struct {
	StreakRisk bool `json:"streakRisk"`
	StreakLost bool `json:"streakLost"`
	Weekly     bool `json:"weekly"`
	ReviewDue  bool `json:"reviewDue"`
}

// AllEmails is the default: everything on.
var AllEmails = EmailPrefs{StreakRisk: true, StreakLost: true, Weekly: true, ReviewDue: true}

// prefsOn is an SQL condition, for a row of users u, that the user wants an email kind.
func prefsOn(kind EmailKind) string {
	return fmt.Sprintf(`coalesce((SELECT p.%s FROM email_preferences p WHERE p.user_id = u.id), true)`, OptionalEmails[kind])
}

func (s *Store) EmailPrefs(ctx context.Context, userID string) (EmailPrefs, error) {
	p := AllEmails
	err := s.pool.QueryRow(ctx,
		`SELECT streak_risk, streak_lost, weekly, review_due FROM email_preferences WHERE user_id = $1`, userID).
		Scan(&p.StreakRisk, &p.StreakLost, &p.Weekly, &p.ReviewDue)
	if errors.Is(err, pgx.ErrNoRows) {
		return AllEmails, nil
	}
	return p, err
}

func (s *Store) SetEmailPrefs(ctx context.Context, userID string, p EmailPrefs) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO email_preferences (user_id, streak_risk, streak_lost, weekly, review_due, token)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id) DO UPDATE SET streak_risk = $2, streak_lost = $3, weekly = $4, review_due = $5, updated_at = now()`,
		userID, p.StreakRisk, p.StreakLost, p.Weekly, p.ReviewDue, NewToken())
	return err
}

// UnsubscribeToken returns the secret for a user's unsubscribe links, creating it on first use.
func (s *Store) UnsubscribeToken(ctx context.Context, userID string) (string, error) {
	var token string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO email_preferences (user_id, token) VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE SET user_id = excluded.user_id
		RETURNING token`, userID, NewToken()).Scan(&token)
	return token, err
}

// Unsubscribe turns off one optional email, or all of them when kind is empty,
// for the user whose unsubscribe token this is.
func (s *Store) Unsubscribe(ctx context.Context, token string, kind EmailKind) error {
	set := "streak_risk = false, streak_lost = false, weekly = false, review_due = false"
	if kind != "" {
		col, ok := OptionalEmails[kind]
		if !ok {
			return fmt.Errorf("unknown email kind %q", kind)
		}
		set = col + " = false"
	}
	tag, err := s.pool.Exec(ctx, `UPDATE email_preferences SET `+set+`, updated_at = now() WHERE token = $1`, token)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

// SetLocale remembers the language of the site a user opened, for their emails.
func (s *Store) SetLocale(ctx context.Context, userID, locale string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET locale = $2 WHERE id = $1 AND locale <> $2`, userID, locale)
	return err
}

// Outgoing is an email ready to be queued.
type Outgoing struct {
	UserID    string
	Kind      EmailKind
	DedupeKey string
	To        string
	Subject   string
	Text      string
	HTML      string
	// UnsubscribeURL is sent in the List-Unsubscribe header, for one-click unsubscribe.
	UnsubscribeURL string
}

// Enqueue queues an email once per dedupe key. It reports whether the email was new.
func (s *Store) Enqueue(ctx context.Context, o Outgoing) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO email_outbox (user_id, kind, dedupe_key, to_email, subject, text_body, html_body, unsubscribe_url)
		VALUES (nullif($1, ''), $2, $3, $4, $5, $6, $7, nullif($8, ''))
		ON CONFLICT (dedupe_key) DO NOTHING`,
		o.UserID, string(o.Kind), o.DedupeKey, o.To, o.Subject, o.Text, o.HTML, o.UnsubscribeURL)
	return err == nil && tag.RowsAffected() == 1, err
}

// Queued is an email the notifier claimed for sending.
type Queued struct {
	ID       int64
	Attempts int
	Outgoing
}

// stuckAfter is how long a claimed email may stay unsent before another notifier retries it.
const stuckAfter = 10 * time.Minute

// ClaimEmails takes up to limit emails that are due, so that no other notifier sends them.
func (s *Store) ClaimEmails(ctx context.Context, limit int) ([]Queued, error) {
	rows, err := s.pool.Query(ctx, `
		UPDATE email_outbox SET status = 'sending', attempts = attempts + 1, updated_at = now()
		WHERE id IN (
			SELECT id FROM email_outbox
			WHERE (status = 'pending' AND next_attempt_at <= now())
			   OR (status = 'sending' AND updated_at < now() - make_interval(secs => $2))
			ORDER BY id LIMIT $1 FOR UPDATE SKIP LOCKED)
		RETURNING id, attempts, coalesce(user_id, ''), kind, dedupe_key, to_email, subject, text_body, html_body,
			coalesce(unsubscribe_url, '')`, limit, stuckAfter.Seconds())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Queued, error) {
		var q Queued
		var kind string
		err := r.Scan(&q.ID, &q.Attempts, &q.UserID, &kind, &q.DedupeKey, &q.To, &q.Subject, &q.Text, &q.HTML, &q.UnsubscribeURL)
		q.Kind = EmailKind(kind)
		return q, err
	})
}

func (s *Store) MarkSent(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE email_outbox SET status = 'sent', sent_at = now(), updated_at = now(), last_error = NULL WHERE id = $1`, id)
	return err
}

// MaxEmailAttempts is how many times an email is tried before it is given up.
const MaxEmailAttempts = 6

// MarkFailed records a failed attempt: the email is retried later with a
// growing delay, or given up after MaxEmailAttempts.
func (s *Store) MarkFailed(ctx context.Context, id int64, attempts int, cause error) error {
	status := "pending"
	if attempts >= MaxEmailAttempts {
		status = "failed"
	}
	delay := time.Duration(1<<min(attempts, 10)) * time.Minute
	_, err := s.pool.Exec(ctx, `
		UPDATE email_outbox SET status = $2, last_error = left($3, 500), updated_at = now(),
			next_attempt_at = now() + make_interval(secs => $4)
		WHERE id = $1`, id, status, cause.Error(), delay.Seconds())
	return err
}

// Recipient is a user who should get an email, with what the email needs.
type Recipient struct {
	UserID        string
	Email         string
	Name          string
	Locale        string
	Streak        int
	LongestStreak int
	Due           int
}

// noEngagementSince keeps out users who already got an engagement email from dayStart on.
const noEngagementSince = `NOT EXISTS (
	SELECT 1 FROM email_outbox o WHERE o.user_id = u.id AND o.kind = ANY($2) AND o.created_at >= $1)`

func (s *Store) recipients(ctx context.Context, query string, args ...any) ([]Recipient, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Recipient, error) {
		var rc Recipient
		return rc, r.Scan(&rc.UserID, &rc.Email, &rc.Name, &rc.Locale, &rc.Streak, &rc.LongestStreak, &rc.Due)
	})
}

const recipientColumns = `u.id, u.email, coalesce(u.name, ''), u.locale, u.streak, u.longest_streak`

// StreakAtRisk lists users with a streak of two days or more who practiced
// yesterday but not yet today.
func (s *Store) StreakAtRisk(ctx context.Context, today, dayStart time.Time) ([]Recipient, error) {
	return s.recipients(ctx, `SELECT `+recipientColumns+`, 0 FROM users u
		WHERE u.email IS NOT NULL AND u.streak >= 2 AND u.last_active_date = $3::date - 1
		AND `+prefsOn(EmailStreakRisk)+` AND `+noEngagementSince,
		dayStart, engagementKinds, today)
}

// StreakLost lists users whose streak of three days or more ended yesterday:
// they practiced the day before yesterday and not since.
func (s *Store) StreakLost(ctx context.Context, today, dayStart time.Time) ([]Recipient, error) {
	return s.recipients(ctx, `SELECT `+recipientColumns+`, 0 FROM users u
		WHERE u.email IS NOT NULL AND u.streak >= 3 AND u.last_active_date = $3::date - 2
		AND `+prefsOn(EmailStreakLost)+` AND `+noEngagementSince,
		dayStart, engagementKinds, today)
}

// ReviewsDue lists users with at least minDue questions due who have not
// practiced today and got no review email in the last three days.
func (s *Store) ReviewsDue(ctx context.Context, today, dayStart time.Time, minDue int) ([]Recipient, error) {
	return s.recipients(ctx, `SELECT `+recipientColumns+`, d.due FROM users u
		JOIN (SELECT user_id, count(*)::int AS due FROM review_items WHERE due_date <= $3 GROUP BY user_id) d
			ON d.user_id = u.id
		WHERE u.email IS NOT NULL AND d.due >= $4 AND u.last_active_date IS DISTINCT FROM $3::date
		AND `+prefsOn(EmailReviewDue)+` AND `+noEngagementSince+`
		AND NOT EXISTS (SELECT 1 FROM email_outbox o WHERE o.user_id = u.id AND o.kind = 'review_due'
			AND o.created_at >= $1 - interval '3 days')`,
		dayStart, engagementKinds, today, minDue)
}

// WeeklyRecipients lists users who earned XP in the four weeks before weekStart.
// Learners who stopped coming stop getting the report.
func (s *Store) WeeklyRecipients(ctx context.Context, weekStart time.Time) ([]Recipient, error) {
	return s.recipients(ctx, events+`SELECT `+recipientColumns+`, 0 FROM users u
		WHERE u.email IS NOT NULL AND `+prefsOn(EmailWeekly)+` AND `+noEngagementSince+`
		AND EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id
			AND e.completed_at >= $1 - interval '28 days' AND e.completed_at < $1)`,
		weekStart, engagementKinds)
}

// WeekStats is what a user did between two instants.
type WeekStats struct {
	XP      int
	Lessons int
	Labs    int
}

func (s *Store) StatsBetween(ctx context.Context, userID string, from, to time.Time) (WeekStats, error) {
	var w WeekStats
	err := s.pool.QueryRow(ctx, events+`
		SELECT coalesce(sum(xp), 0)::int,
			count(DISTINCT item) FILTER (WHERE kind = 'lesson')::int,
			count(*) FILTER (WHERE kind = 'lab')::int
		FROM events WHERE user_id = $1 AND completed_at >= $2 AND completed_at < $3`, userID, from, to).
		Scan(&w.XP, &w.Lessons, &w.Labs)
	return w, err
}

// RankBetween is a user's place on the leaderboard of XP earned between two
// instants, or 0 when they earned nothing. Guests are not ranked.
func (s *Store) RankBetween(ctx context.Context, userID string, from, to time.Time) (int, error) {
	var rank int
	err := s.pool.QueryRow(ctx, events+`, totals AS (
			SELECT e.user_id, sum(e.xp) AS xp FROM events e JOIN users u ON u.id = e.user_id
			WHERE u.email IS NOT NULL AND e.completed_at >= $2 AND e.completed_at < $3
			GROUP BY e.user_id)
		SELECT coalesce((SELECT 1 + count(*) FROM totals t
			WHERE t.xp > me.xp OR (t.xp = me.xp AND t.user_id < me.user_id)), 0)::int
		FROM (SELECT user_id, xp FROM totals WHERE user_id = $1) me`, userID, from, to).Scan(&rank)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return rank, err
}

// DueCount counts the review questions due for a user by today.
func (s *Store) DueCount(ctx context.Context, userID string, today time.Time) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM review_items WHERE user_id = $1 AND due_date <= $2`, userID, today).Scan(&n)
	return n, err
}

// DueByLesson counts the due review questions of a user per lesson, most first.
func (s *Store) DueByLesson(ctx context.Context, userID string, today time.Time, limit int) ([]LessonCount, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT lesson, count(*)::int AS n FROM review_items WHERE user_id = $1 AND due_date <= $2
		GROUP BY lesson ORDER BY n DESC, lesson LIMIT $3`, userID, today, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (LessonCount, error) {
		var c LessonCount
		return c, r.Scan(&c.Lesson, &c.Count)
	})
}

type LessonCount struct {
	Lesson string
	Count  int
}

// EmailRetention is how long sent and failed emails are kept, as the privacy policy says.
const EmailRetention = 90 * 24 * time.Hour

// PurgeEmails deletes sent and failed emails older than EmailRetention.
func (s *Store) PurgeEmails(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM email_outbox WHERE status IN ('sent', 'failed') AND updated_at < now() - make_interval(secs => $1)`,
		EmailRetention.Seconds())
	return tag.RowsAffected(), err
}
