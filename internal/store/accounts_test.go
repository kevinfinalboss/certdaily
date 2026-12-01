package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSessions(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	guest, err := s.CreateGuest(ctx)
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.CreateSession(ctx, guest, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	u, err := s.SessionUser(ctx, token)
	if err != nil || u.ID != guest || !u.Guest() {
		t.Fatalf("SessionUser: %+v %v", u, err)
	}
	for _, bad := range []string{"", "not-a-token", token + "x"} {
		if _, err := s.SessionUser(ctx, bad); !errors.Is(err, ErrNotFound) {
			t.Fatalf("SessionUser(%q): %v, want ErrNotFound", bad, err)
		}
	}
	if err := s.DeleteSession(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SessionUser(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted session: %v", err)
	}

	expired, err := s.CreateSession(ctx, guest, -time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SessionUser(ctx, expired); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired session: %v", err)
	}

	// Only the hash of the token is stored.
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE token_hash = $1`, []byte(expired)).Scan(&n); err != nil || n != 0 {
		t.Fatalf("raw token stored: %d %v", n, err)
	}
}

func TestLoginTokensWorkOnce(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	token, err := s.CreateLoginToken(ctx, " Ana@Example.com ", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	email, err := s.ConsumeLoginToken(ctx, token)
	if err != nil || email != "ana@example.com" {
		t.Fatalf("ConsumeLoginToken: %q %v", email, err)
	}
	if _, err := s.ConsumeLoginToken(ctx, token); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second use: %v, want ErrNotFound", err)
	}

	old, err := s.CreateLoginToken(ctx, "ana@example.com", -time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConsumeLoginToken(ctx, old); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired token: %v, want ErrNotFound", err)
	}
	n, err := s.LoginTokensSince(ctx, "ANA@example.com", time.Now().Add(-time.Hour))
	if err != nil || n != 2 {
		t.Fatalf("LoginTokensSince: %d %v", n, err)
	}
}

func TestSignIn(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	gh := Profile{Provider: "github", Subject: "42", Email: "Ana@Example.com", Name: "Ana", AvatarURL: "https://example.com/a.png"}

	ana, created, err := s.SignIn(ctx, gh, "")
	if err != nil || !created {
		t.Fatalf("new user: created=%v %v", created, err)
	}
	u, err := s.User(ctx, ana)
	if err != nil || u.Email != "ana@example.com" || u.Name != "Ana" || u.AvatarURL != gh.AvatarURL || u.Guest() {
		t.Fatalf("new user: %+v %v", u, err)
	}

	// The same identity signs in to the same user.
	if again, created, err := s.SignIn(ctx, gh, ""); err != nil || again != ana || created {
		t.Fatalf("same identity: %q %v, want %q", again, err, ana)
	}

	// Another provider with the same verified email is linked to the same user,
	// and does not replace the name the user already has.
	google := Profile{Provider: "google", Subject: "g-1", Email: "ana@example.com", Name: "Ana Google"}
	if linked, created, err := s.SignIn(ctx, google, ""); err != nil || linked != ana || created {
		t.Fatalf("same email: %q %v, want %q", linked, err, ana)
	}
	if u, _ := s.User(ctx, ana); u.Name != "Ana" {
		t.Fatalf("name replaced: %q", u.Name)
	}

	// A guest who creates an account keeps their progress.
	guest, err := s.CreateGuest(ctx)
	if err != nil {
		t.Fatal(err)
	}
	finish(t, s, guest, "l1", 30, day("2026-11-02"))
	bia, created, err := s.SignIn(ctx, Profile{Provider: EmailProvider, Subject: "bia@example.com", Email: "bia@example.com"}, guest)
	if err != nil || bia != guest || !created {
		t.Fatalf("guest sign-up: %q %v, want %q", bia, err, guest)
	}
	if u, _ := s.User(ctx, bia); u.XP != 30 || u.Guest() {
		t.Fatalf("guest progress lost: %+v", u)
	}

	// A guest who signs in to an existing account does not take it over.
	other, err := s.CreateGuest(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got, _, err := s.SignIn(ctx, Profile{Provider: EmailProvider, Subject: "ana@example.com", Email: "ana@example.com"}, other); err != nil || got != ana {
		t.Fatalf("existing account from guest: %q %v, want %q", got, err, ana)
	}
	if u, _ := s.User(ctx, other); !u.Guest() {
		t.Fatalf("guest got an email: %+v", u)
	}

	// An account passed as the guest is never overwritten.
	cara, _, err := s.SignIn(ctx, Profile{Provider: EmailProvider, Subject: "cara@example.com", Email: "cara@example.com"}, ana)
	if err != nil || cara == ana {
		t.Fatalf("claimed an account: %q %v", cara, err)
	}
	if u, _ := s.User(ctx, ana); u.Email != "ana@example.com" {
		t.Fatalf("account overwritten: %+v", u)
	}

	if _, _, err := s.SignIn(ctx, Profile{Provider: "github", Subject: "7"}, ""); err == nil {
		t.Fatal("sign-in without an email succeeded")
	}
}
