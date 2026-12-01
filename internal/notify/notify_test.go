package notify

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/doublekt-corporate/certdaily/internal/mailer"
	"github.com/doublekt-corporate/certdaily/internal/store"
	"github.com/doublekt-corporate/certdaily/internal/store/storetest"
)

type fakeMailer struct {
	mu   sync.Mutex
	sent []mailer.Message
	fail bool
}

func (m *fakeMailer) Send(_ context.Context, msg mailer.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return errors.New("smtp down")
	}
	m.sent = append(m.sent, msg)
	return nil
}

type env struct {
	n    *Notifier
	db   *pgx.Conn
	mail *fakeMailer
	now  time.Time
}

// newEnv starts at 19:00 in São Paulo on Tuesday 2026-11-03.
func newEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	url := storetest.URL(t)
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	db, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(context.Background()) }) //nolint:errcheck
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	e := &env{db: db, mail: &fakeMailer{}, now: time.Date(2026, 11, 3, 19, 0, 0, 0, loc)}
	e.n = &Notifier{
		Store: st, SiteURL: "https://certdaily.test", Location: loc,
		Now: func() time.Time { return e.now }, Mailer: e.mail,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	return e
}

// user creates a user. lastActive is a date such as 2026-11-02, or "" for never.
func (e *env) user(t *testing.T, id string, account bool, streak int, lastActive string) {
	t.Helper()
	var email any
	if account {
		email = id + "@example.com"
	}
	var last any
	if lastActive != "" {
		last = lastActive
	}
	if _, err := e.db.Exec(context.Background(),
		`INSERT INTO users (id, name, email, streak, longest_streak, last_active_date, locale)
		VALUES ($1, $1, $2, $3, $3 + 5, $4::date, 'pt-br')`, id, email, streak, last); err != nil {
		t.Fatal(err)
	}
}

func (e *env) queued(t *testing.T) map[string]string {
	t.Helper()
	rows, err := e.db.Query(context.Background(), `SELECT user_id, kind FROM email_outbox ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for rows.Next() {
		var u, k string
		if err := rows.Scan(&u, &k); err != nil {
			t.Fatal(err)
		}
		out[u] = k
	}
	return out
}

func run(t *testing.T, e *env, job Job) {
	t.Helper()
	if _, err := e.n.Run(context.Background(), job); err != nil {
		t.Fatalf("%s: %v", job, err)
	}
}

func TestStreakAtRiskPicksWhoPracticedYesterdayOnly(t *testing.T) {
	e := newEnv(t)
	e.user(t, "risk", true, 4, "2026-11-02")
	e.user(t, "today", true, 5, "2026-11-03")  // already practiced today
	e.user(t, "short", true, 1, "2026-11-02")  // a one-day streak is not worth a reminder
	e.user(t, "lost", true, 6, "2026-10-30")   // already lost
	e.user(t, "guest", false, 4, "2026-11-02") // no email
	e.user(t, "off", true, 4, "2026-11-02")
	if err := e.n.Store.SetEmailPrefs(context.Background(), "off", store.EmailPrefs{StreakLost: true, Weekly: true, ReviewDue: true}); err != nil {
		t.Fatal(err)
	}

	run(t, e, JobStreakRisk)
	run(t, e, JobStreakRisk) // a second run queues nothing new
	got := e.queued(t)
	if len(got) != 1 || got["risk"] != "streak_risk" {
		t.Fatalf("queued %v, want only risk", got)
	}

	// Sending: the email is in Portuguese, with one-click unsubscribe headers.
	if n, err := e.n.SendOnce(context.Background(), 10); err != nil || n != 1 {
		t.Fatalf("SendOnce: %d %v", n, err)
	}
	m := e.mail.sent[0]
	if m.To != "risk@example.com" || !strings.Contains(m.Subject, "4 dias") ||
		!strings.HasPrefix(m.Headers["List-Unsubscribe"], "<https://certdaily.test/api/v1/emails/unsubscribe?") ||
		m.Headers["List-Unsubscribe-Post"] != "List-Unsubscribe=One-Click" {
		t.Fatalf("sent %+v", m)
	}
	if n, _ := e.n.SendOnce(context.Background(), 10); n != 0 {
		t.Fatalf("sent again: %d", n)
	}
}

func TestOneEngagementEmailADay(t *testing.T) {
	e := newEnv(t)
	e.user(t, "ana", true, 4, "2026-11-02")
	// 5 questions due today, so the review reminder would pick ana too.
	for i := range 5 {
		if _, err := e.db.Exec(context.Background(),
			`INSERT INTO review_items (user_id, lesson, exercise_id, interval_days, due_date) VALUES ('ana', 'l', $1, 1, '2026-11-01')`,
			string(rune('a'+i))); err != nil {
			t.Fatal(err)
		}
	}
	e.now = e.now.Add(-7 * time.Hour) // noon
	run(t, e, JobReviewDue)
	e.now = e.now.Add(7 * time.Hour) // 19:00
	run(t, e, JobStreakRisk)
	if got := e.queued(t); len(got) != 1 || got["ana"] != "review_due" {
		t.Fatalf("queued %v, want one review_due", got)
	}
}

func TestStreakLostAndWeekly(t *testing.T) {
	e := newEnv(t)
	e.user(t, "lost", true, 6, "2026-11-01")  // missed yesterday
	e.user(t, "short", true, 2, "2026-11-01") // too short to mourn
	run(t, e, JobStreakLost)
	if got := e.queued(t); len(got) != 1 || got["lost"] != "streak_lost" {
		t.Fatalf("lost: %v", got)
	}

	// The weekly report goes to who earned XP in the last four weeks.
	e2 := newEnv(t)
	e2.now = time.Date(2026, 11, 9, 9, 0, 0, 0, e2.n.Location) // Monday
	e2.user(t, "active", true, 3, "2026-11-08")
	e2.user(t, "gone", true, 0, "2026-09-01")
	if _, err := e2.db.Exec(context.Background(), `
		INSERT INTO lesson_attempts (user_id, lesson, started_at, completed_at, xp_awarded) VALUES
		('active', 'l1', '2026-11-04 12:00-03', '2026-11-04 12:05-03', 30),
		('active', 'l2', '2026-11-06 12:00-03', '2026-11-06 12:05-03', 45),
		('gone', 'l1', '2026-09-01 12:00-03', '2026-09-01 12:05-03', 30)`); err != nil {
		t.Fatal(err)
	}
	run(t, e2, JobWeekly)
	if got := e2.queued(t); len(got) != 1 || got["active"] != "weekly" {
		t.Fatalf("weekly: %v", got)
	}
	var text string
	if err := e2.db.QueryRow(context.Background(), `SELECT text_body FROM email_outbox`).Scan(&text); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"75 XP", "qua ▇▇▇ 30 xp", "sex ▇▇▇▇ 45 xp", "#1"} {
		if !strings.Contains(text, want) {
			t.Fatalf("weekly text misses %q:\n%s", want, text)
		}
	}
}

func TestUnsubscribeAndWelcome(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.user(t, "ana", true, 4, "2026-11-02")
	if err := e.n.Welcome(ctx, "ana"); err != nil {
		t.Fatal(err)
	}
	token, err := e.n.Store.UnsubscribeToken(ctx, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := e.n.Store.UnsubscribeToken(ctx, "ana"); again != token {
		t.Fatal("token changed")
	}
	if err := e.n.Store.Unsubscribe(ctx, token, store.EmailStreakRisk); err != nil {
		t.Fatal(err)
	}
	if err := e.n.Store.Unsubscribe(ctx, "wrong", ""); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("wrong token: %v", err)
	}
	p, _ := e.n.Store.EmailPrefs(ctx, "ana")
	if p.StreakRisk || !p.Weekly {
		t.Fatalf("prefs %+v", p)
	}
	run(t, e, JobStreakRisk)
	if got := e.queued(t); len(got) != 1 || got["ana"] != "welcome" {
		t.Fatalf("queued %v, want only the welcome", got)
	}
}

func TestFailedSendsAreRetried(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.user(t, "ana", true, 4, "2026-11-02")
	if err := e.n.Welcome(ctx, "ana"); err != nil {
		t.Fatal(err)
	}
	e.mail.fail = true
	if n, err := e.n.SendOnce(ctx, 10); err != nil || n != 1 {
		t.Fatalf("SendOnce: %d %v", n, err)
	}
	var status string
	var attempts int
	if err := e.db.QueryRow(ctx, `SELECT status, attempts FROM email_outbox`).Scan(&status, &attempts); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || attempts != 1 {
		t.Fatalf("after failure: %s %d", status, attempts)
	}
	// Not due again right away.
	if n, _ := e.n.SendOnce(ctx, 10); n != 0 {
		t.Fatalf("retried immediately: %d", n)
	}
	if _, err := e.db.Exec(ctx, `UPDATE email_outbox SET next_attempt_at = now()`); err != nil {
		t.Fatal(err)
	}
	e.mail.fail = false
	if n, _ := e.n.SendOnce(ctx, 10); n != 1 || len(e.mail.sent) != 1 {
		t.Fatalf("retry: %d sent=%d", n, len(e.mail.sent))
	}
}

func TestOldEmailsArePurged(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.user(t, "ana", true, 4, "2026-11-02")
	e.user(t, "bia", true, 4, "2026-11-02")
	for _, u := range []string{"ana", "bia"} {
		if err := e.n.Welcome(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.n.SendOnce(ctx, 10); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(ctx, `UPDATE email_outbox SET updated_at = now() - interval '91 days' WHERE user_id = 'ana'`); err != nil {
		t.Fatal(err)
	}
	if gone, err := e.n.Store.PurgeEmails(ctx); err != nil || gone != 1 {
		t.Fatalf("purged %d %v", gone, err)
	}
	if got := e.queued(t); len(got) != 1 || got["bia"] == "" {
		t.Fatalf("left %v", got)
	}
}
