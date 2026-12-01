package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/doublekt-corporate/certdaily/internal/notify"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

func TestEmailPreferences(t *testing.T) {
	e := newEnv(t)
	b := newBrowser(t, e.as("ana"))

	rec := b.do(http.MethodGet, "/api/v1/me/emails", nil)
	wantStatus(t, rec, http.StatusOK, "")
	if rec.Body.String() != `{"streakRisk":true,"streakLost":true,"weekly":true,"reviewDue":true}`+"\n" {
		t.Fatalf("defaults: %s", rec.Body)
	}
	wantStatus(t, b.do(http.MethodPut, "/api/v1/me/emails",
		map[string]bool{"streakRisk": true, "streakLost": false, "weekly": true, "reviewDue": false}), http.StatusOK, "")
	if p, _ := e.store.EmailPrefs(context.Background(), "ana"); p.StreakLost || p.ReviewDue || !p.Weekly {
		t.Fatalf("saved %+v", p)
	}

	// Unsubscribing needs the token from the email, not a session.
	token, err := e.store.UnsubscribeToken(context.Background(), "ana")
	if err != nil {
		t.Fatal(err)
	}
	anon := newBrowser(t, e.server().Handler())
	wantStatus(t, anon.do(http.MethodPost, "/api/v1/emails/unsubscribe?kind=weekly&token=wrong", nil), http.StatusNotFound, "invalid_link")
	wantStatus(t, anon.do(http.MethodPost, "/api/v1/emails/unsubscribe?kind=bogus&token="+token, nil), http.StatusBadRequest, "invalid_kind")
	wantStatus(t, anon.do(http.MethodPost, "/api/v1/emails/unsubscribe?kind=weekly&token="+token, nil), http.StatusNoContent, "")
	if p, _ := e.store.EmailPrefs(context.Background(), "ana"); p.Weekly || !p.StreakRisk {
		t.Fatalf("after unsubscribe %+v", p)
	}
	wantStatus(t, anon.do(http.MethodPost, "/api/v1/emails/unsubscribe?token="+token, nil), http.StatusNoContent, "")
	if p, _ := e.store.EmailPrefs(context.Background(), "ana"); p != (store.EmailPrefs{}) {
		t.Fatalf("after unsubscribing from all %+v", p)
	}

	// Guests have no email preferences.
	g := newBrowser(t, e.server().Handler())
	wantStatus(t, g.do(http.MethodPost, "/api/v1/auth/guest", nil), http.StatusNoContent, "")
	wantStatus(t, g.do(http.MethodGet, "/api/v1/me/emails", nil), http.StatusForbidden, "account_required")
}

func TestSignUpQueuesTheWelcomeEmailInTheSiteLanguage(t *testing.T) {
	e := newEnv(t)
	s := e.server()
	s.Notifier = &notify.Notifier{Store: e.store, SiteURL: "http://certdaily.test", Location: e.loc, Now: s.Now,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	b := newBrowser(t, s.Handler())
	sign := func(email string) {
		wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/email", map[string]string{"email": email, "locale": "pt-BR"}), http.StatusNoContent, "")
		token, _ := linkToken(t, e)
		wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/email/verify", map[string]string{"token": token, "locale": "pt-BR"}), http.StatusNoContent, "")
	}
	sign("nova@example.com")
	sign("nova@example.com") // signing in again sends nothing

	conn, err := pgx.Connect(context.Background(), e.dbURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background()) //nolint:errcheck
	var n int
	var subject string
	if err := conn.QueryRow(context.Background(),
		`SELECT count(*), max(subject) FROM email_outbox WHERE kind = 'welcome' AND to_email = 'nova@example.com'`).Scan(&n, &subject); err != nil {
		t.Fatal(err)
	}
	if n != 1 || subject != "Boas-vindas ao CertDaily" {
		t.Fatalf("welcome emails: %d %q", n, subject)
	}
}
