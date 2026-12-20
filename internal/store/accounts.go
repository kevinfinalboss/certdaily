package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// EmailProvider is the identity provider of users who sign in with a link sent by email.
const EmailProvider = "email"

// Profile is what a provider tells us about the person signing in.
// The email must already be verified by the provider.
type Profile struct {
	Provider  string
	Subject   string
	Email     string
	Name      string
	AvatarURL string
}

// NewToken returns a random URL-safe token with 256 bits of entropy.
func NewToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand.Read never fails
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// NormalizeEmail lowercases and trims an email address, the form it is stored in.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// CreateGuest creates a user without an account.
func (s *Store) CreateGuest(ctx context.Context) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `INSERT INTO users (id) VALUES (gen_random_uuid()::text) RETURNING id`).Scan(&id)
	return id, err
}

// CreateSession starts a session for userID and returns its token.
// Expired sessions are removed on the way.
func (s *Store) CreateSession(ctx context.Context, userID string, ttl time.Duration) (string, error) {
	if _, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at < now()`); err != nil {
		return "", err
	}
	token := NewToken()
	_, err := s.pool.Exec(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, now() + make_interval(secs => $3))`,
		hashToken(token), userID, ttl.Seconds())
	return token, err
}

// SessionUser returns the user of a live session, or ErrNotFound.
func (s *Store) SessionUser(ctx context.Context, token string) (User, error) {
	var u User
	if token == "" {
		return u, ErrNotFound
	}
	args := append([]any{&u.ID}, u.scanArgs()...)
	err := s.pool.QueryRow(ctx,
		`SELECT id, `+userColumns+` FROM users
		WHERE id = (SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > now())`, hashToken(token)).Scan(args...)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

// DeleteSession ends a session. Unknown tokens are ignored.
func (s *Store) DeleteSession(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hashToken(token))
	return err
}

// CreateLoginToken stores a single-use sign-in token for email and returns it.
// Old tokens are removed on the way.
func (s *Store) CreateLoginToken(ctx context.Context, email string, ttl time.Duration) (string, error) {
	if _, err := s.pool.Exec(ctx, `DELETE FROM login_tokens WHERE expires_at < now() - interval '1 day'`); err != nil {
		return "", err
	}
	token := NewToken()
	_, err := s.pool.Exec(ctx,
		`INSERT INTO login_tokens (token_hash, email, expires_at) VALUES ($1, $2, now() + make_interval(secs => $3))`,
		hashToken(token), NormalizeEmail(email), ttl.Seconds())
	return token, err
}

// LoginTokensSince counts the sign-in links sent to email since a time, to limit them.
func (s *Store) LoginTokensSince(ctx context.Context, email string, since time.Time) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM login_tokens WHERE email = $1 AND created_at >= $2`, NormalizeEmail(email), since).Scan(&n)
	return n, err
}

// ConsumeLoginToken marks a sign-in token as used and returns its email.
// A token works once and only before it expires; otherwise it is ErrNotFound.
func (s *Store) ConsumeLoginToken(ctx context.Context, token string) (string, error) {
	var email string
	err := s.pool.QueryRow(ctx,
		`UPDATE login_tokens SET used_at = now()
		WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		RETURNING email`, hashToken(token)).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return email, err
}

// OwnerProvider is the identity of the owner of a single-user install.
const OwnerProvider = "owner"

// EnsureOwner returns the id of the owner of a single-user install, creating
// the user on first start. An account that already has email, from a time the
// install had sign-in, becomes the owner and keeps its progress. A later
// change of email moves the owner's address along.
func (s *Store) EnsureOwner(ctx context.Context, email string) (string, error) {
	email = NormalizeEmail(email)
	id, _, err := s.SignIn(ctx, Profile{Provider: OwnerProvider, Subject: OwnerProvider, Email: email}, "")
	if err != nil {
		return "", err
	}
	_, err = s.pool.Exec(ctx, `UPDATE users SET email = $2 WHERE id = $1 AND email <> $2`, id, email)
	return id, err
}

// SignIn finds or creates the user behind a verified profile and returns its
// id, and whether this sign-in created the account:
//   - a known identity signs in to its user;
//   - otherwise a user with the same email gets the identity linked;
//   - otherwise the guest, when there is one, becomes this account and keeps its progress;
//   - otherwise a new user is created.
func (s *Store) SignIn(ctx context.Context, p Profile, guestID string) (id string, created bool, err error) {
	p.Email = NormalizeEmail(p.Email)
	if p.Email == "" || p.Provider == "" || p.Subject == "" {
		return "", false, errors.New("profile needs a provider, a subject and a verified email")
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		created = false
		err := tx.QueryRow(ctx, `SELECT user_id FROM identities WHERE provider = $1 AND subject = $2`,
			p.Provider, p.Subject).Scan(&id)
		if err == nil {
			return fillProfile(ctx, tx, id, p)
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		err = tx.QueryRow(ctx, `SELECT id FROM users WHERE email = $1 FOR UPDATE`, p.Email).Scan(&id)
		switch {
		case err == nil:
			if err := fillProfile(ctx, tx, id, p); err != nil {
				return err
			}
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		default:
			id, created = "", true
			if guestID != "" {
				// Only a guest can be claimed: a row that already has an email belongs to someone.
				err := tx.QueryRow(ctx,
					`UPDATE users SET email = $2, name = nullif($3, ''), avatar_url = nullif($4, '')
					WHERE id = $1 AND email IS NULL RETURNING id`,
					guestID, p.Email, p.Name, p.AvatarURL).Scan(&id)
				if err != nil && !errors.Is(err, pgx.ErrNoRows) {
					return err
				}
			}
			if id == "" {
				if err := tx.QueryRow(ctx,
					`INSERT INTO users (id, email, name, avatar_url)
					VALUES (gen_random_uuid()::text, $1, nullif($2, ''), nullif($3, '')) RETURNING id`,
					p.Email, p.Name, p.AvatarURL).Scan(&id); err != nil {
					return err
				}
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO identities (provider, subject, user_id) VALUES ($1, $2, $3)`,
			p.Provider, p.Subject, id)
		return err
	})
	return id, created, err
}

// fillProfile sets the name and avatar from the provider when the user has none yet.
func fillProfile(ctx context.Context, tx pgx.Tx, id string, p Profile) error {
	_, err := tx.Exec(ctx,
		`UPDATE users SET name = coalesce(name, nullif($2, '')), avatar_url = coalesce(avatar_url, nullif($3, ''))
		WHERE id = $1`, id, p.Name, p.AvatarURL)
	return err
}

// SetName changes the name shown on the leaderboard.
func (s *Store) SetName(ctx context.Context, id, name string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET name = $2 WHERE id = $1`, id, name)
	return err
}
