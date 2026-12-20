package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/time/rate"

	"github.com/doublekt-corporate/certdaily/internal/emails"
	"github.com/doublekt-corporate/certdaily/internal/mailer"
	"github.com/doublekt-corporate/certdaily/internal/session"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

const (
	loginLinkTTL = 15 * time.Minute
	// loginLinksPerHour caps the sign-in emails one address receives.
	loginLinksPerHour = 5
	maxNameLength     = 40
)

// Mode says who uses an install.
type Mode string

const (
	// ModeSingle is a personal install: there is no sign-in, and every
	// browser that reaches the site is the owner. The network is the lock.
	ModeSingle Mode = "single"
	// ModeMulti lets several people learn, as guests or with an account
	// they sign in to with a link by email.
	ModeMulti Mode = "multi"
)

// Auth configures how learners sign in.
type Auth struct {
	Mode Mode
	// OwnerID is the user every request acts as in ModeSingle.
	OwnerID string
	// PublicURL is where the site is served, such as https://certdaily.example.
	// Sign-in links point to it.
	PublicURL *url.URL
	Cookies   session.Cookies
	Mailer    mailer.Sender
	// TrustProxy takes the client address from the last X-Forwarded-For
	// entry, the one added by the gateway in front of the API.
	TrustProxy bool
	// ClientIPHeader, when set, names a header with the client address that
	// a trusted proxy in front of the gateway sets, such as CF-Connecting-IP.
	ClientIPHeader string
}

// mode is the install's Mode; an empty one is ModeMulti.
func (a Auth) mode() Mode {
	if a.Mode == ModeSingle {
		return ModeSingle
	}
	return ModeMulti
}

// limiters cap, per client address, the requests that create rows or send email.
type limiters struct {
	guest, email, verify *limiter
}

func newLimiters() *limiters {
	return &limiters{
		guest:  newLimiter(rate.Every(30*time.Second), 20),
		email:  newLimiter(rate.Every(time.Minute), 5),
		verify: newLimiter(rate.Every(10*time.Second), 10),
	}
}

type userKey struct{}

func currentUser(ctx context.Context) store.User { return ctx.Value(userKey{}).(store.User) }

func userID(ctx context.Context) string { return currentUser(ctx).ID }

// sessionUser returns the user of the session cookie sent with r, if it is live.
func (s *Server) sessionUser(r *http.Request) (store.User, bool, error) {
	u, err := s.Store.SessionUser(r.Context(), s.Auth.Cookies.Token(r))
	if errors.Is(err, store.ErrNotFound) {
		return u, false, nil
	}
	return u, err == nil, err
}

// withUser requires a session, of a guest or of an account.
// In ModeSingle a browser without the owner's session gets one.
func (s *Server) withUser(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok, err := s.sessionUser(r)
		if err == nil && s.Auth.Mode == ModeSingle && (!ok || u.ID != s.Auth.OwnerID) {
			u, ok, err = s.ownerSession(w, r)
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if !ok {
			writeJSON(w, http.StatusUnauthorized, apiError("sign in required", "unauthenticated"))
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	}
}

// withAccount requires a session of a user who signed in, not a guest.
func (s *Server) withAccount(h http.HandlerFunc) http.HandlerFunc {
	return s.withUser(func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r.Context()).Guest() {
			writeJSON(w, http.StatusForbidden, apiError("an account is required", "account_required"))
			return
		}
		h(w, r)
	})
}

// ownerSession signs the browser in as the owner of a single-user install.
// The terminal gateway checks the same cookie before it opens a shell.
func (s *Server) ownerSession(w http.ResponseWriter, r *http.Request) (store.User, bool, error) {
	if err := s.startSession(w, r, s.Auth.OwnerID); err != nil {
		return store.User{}, false, err
	}
	u, err := s.Store.User(r.Context(), s.Auth.OwnerID)
	return u, err == nil, err
}

// clientIP is the address used to rate limit a request.
func (s *Server) clientIP(r *http.Request) string {
	if s.Auth.ClientIPHeader != "" {
		if ip := strings.TrimSpace(r.Header.Get(s.Auth.ClientIPHeader)); ip != "" {
			return ip
		}
	}
	if s.Auth.TrustProxy {
		if xff := r.Header.Values("X-Forwarded-For"); len(xff) > 0 {
			parts := strings.Split(xff[len(xff)-1], ",")
			if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// apiError is an error body with a code the web app can act on.
func apiError(msg, code string) map[string]string {
	return map[string]string{errorKey: msg, "code": code}
}

// errorKey holds the message in every error body.
const errorKey = "error"

func tooMany(w http.ResponseWriter) {
	writeJSON(w, http.StatusTooManyRequests, apiError("too many requests, try again later", "rate_limited"))
}

// startSession signs the browser in as userID, ending the session it had.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID string) error {
	if old := s.Auth.Cookies.Token(r); old != "" {
		if err := s.Store.DeleteSession(r.Context(), old); err != nil {
			return err
		}
	}
	token, err := s.Store.CreateSession(r.Context(), userID, session.TTL)
	if err != nil {
		return err
	}
	s.Auth.Cookies.Set(w, token)
	return nil
}

// guestID is the id of the guest signed in on r, to keep their progress when they create an account.
func (s *Server) guestID(r *http.Request) (string, error) {
	u, ok, err := s.sessionUser(r)
	if err != nil || !ok || !u.Guest() {
		return "", err
	}
	return u.ID, nil
}

// startGuest gives a visitor a session without an account, so they can try a lesson first.
func (s *Server) startGuest(w http.ResponseWriter, r *http.Request) {
	if _, ok, err := s.sessionUser(r); err != nil || ok {
		if err != nil {
			s.fail(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if !s.limits.guest.allow(s.clientIP(r)) {
		tooMany(w)
		return
	}
	id, err := s.Store.CreateGuest(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.startSession(w, r, id); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if token := s.Auth.Cookies.Token(r); token != "" {
		if err := s.Store.DeleteSession(r.Context(), token); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	s.Auth.Cookies.Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError("invalid request body", "invalid_body"))
		return false
	}
	return true
}

// validEmail returns the address when in is exactly one plain email address.
func validEmail(in string) (string, bool) {
	in = strings.TrimSpace(in)
	if in == "" || len(in) > 254 || strings.ContainsAny(in, "\r\n<>") {
		return "", false
	}
	addr, err := mail.ParseAddress(in)
	if err != nil || addr.Address != in || !strings.Contains(in, "@") {
		return "", false
	}
	return in, true
}

// safeNext keeps a post-sign-in redirect on this site: a path, never another host.
func safeNext(next string) string {
	if next == "" || len(next) > 512 || !strings.HasPrefix(next, "/") ||
		strings.HasPrefix(next, "//") || strings.HasPrefix(next, "/\\") {
		return ""
	}
	if strings.ContainsFunc(next, func(r rune) bool { return unicode.IsControl(r) || r == '\\' }) {
		return ""
	}
	u, err := url.Parse(next)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil {
		return ""
	}
	return next
}

// urlLocale maps a language tag to the locale segment of the site's URLs.
func urlLocale(tag string) string {
	if strings.HasPrefix(strings.ToLower(tag), "pt") {
		return "pt-br"
	}
	return "en"
}

type emailLinkRequest struct {
	Email  string `json:"email"`
	Next   string `json:"next"`
	Locale string `json:"locale"`
}

// requestEmailLink sends a single-use sign-in link. It answers the same way
// whether or not the address has an account, so it cannot be used to find accounts.
func (s *Server) requestEmailLink(w http.ResponseWriter, r *http.Request) {
	var req emailLinkRequest
	if !decodeBody(w, r, &req) {
		return
	}
	email, ok := validEmail(req.Email)
	if !ok {
		writeJSON(w, http.StatusBadRequest, apiError("invalid email address", "invalid_email"))
		return
	}
	if !s.limits.email.allow(s.clientIP(r)) {
		tooMany(w)
		return
	}
	ctx := r.Context()
	sent, err := s.Store.LoginTokensSince(ctx, email, s.Now().Add(-time.Hour))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if sent >= loginLinksPerHour {
		tooMany(w)
		return
	}
	token, err := s.Store.CreateLoginToken(ctx, email, loginLinkTTL)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	loc := urlLocale(req.Locale)
	link := *s.Auth.PublicURL
	link.Path = "/" + loc + "/login/verify"
	q := url.Values{"token": {token}}
	if next := safeNext(req.Next); next != "" {
		q.Set("next", next)
	}
	link.RawQuery = q.Encode()

	msg, err := s.loginEmail(loc, store.NormalizeEmail(email), link.String())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	sendCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := s.Auth.Mailer.Send(sendCtx, msg); err != nil {
		s.Log.Error("Could not send sign-in email", "err", err)
		writeJSON(w, http.StatusServiceUnavailable, apiError("could not send the email", "email_failed"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// verifyEmailLink signs in with the token from a sign-in link. The link opens
// a page that posts the token, so mail scanners that follow links do not use it up.
func (s *Server) verifyEmailLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token  string `json:"token"`
		Locale string `json:"locale"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	if !s.limits.verify.allow(s.clientIP(r)) {
		tooMany(w)
		return
	}
	email, err := s.Store.ConsumeLoginToken(r.Context(), req.Token)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusBadRequest, apiError("this sign-in link is invalid or expired", "invalid_link"))
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	loc := urlLocale(req.Locale)
	if req.Locale == "" {
		loc = urlLocale(locale(r))
	}
	if err := s.signIn(w, r, store.Profile{Provider: store.EmailProvider, Subject: email, Email: email}, loc); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// signIn signs the browser in as the user behind p. loc is the site language
// the person is using; a new account gets the welcome email in it.
func (s *Server) signIn(w http.ResponseWriter, r *http.Request, p store.Profile, loc string) error {
	ctx := r.Context()
	guest, err := s.guestID(r)
	if err != nil {
		return err
	}
	id, created, err := s.Store.SignIn(ctx, p, guest)
	if err != nil {
		return err
	}
	s.Log.Info("Signed in user", "user", id, "provider", p.Provider, "fromGuest", guest == id, "created", created)
	if err := s.Store.SetLocale(ctx, id, loc); err != nil {
		return err
	}
	if created && s.Notifier != nil {
		// The account works without the email, so a failure is only logged.
		if err := s.Notifier.Welcome(ctx, id); err != nil {
			s.Log.Error("Could not queue the welcome email", "user", id, "err", err)
		}
	}
	return s.startSession(w, r, id)
}

// updateMe changes the name shown on the leaderboard.
func (s *Server) updateMe(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !decodeBody(w, r, &req) {
		return
	}
	name := strings.Join(strings.Fields(req.Name), " ")
	if name == "" || utf8.RuneCountInString(name) > maxNameLength ||
		strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
		writeJSON(w, http.StatusBadRequest, apiError("invalid name", "invalid_name"))
		return
	}
	ctx := r.Context()
	if err := s.Store.SetName(ctx, userID(ctx), name); err != nil {
		s.fail(w, r, err)
		return
	}
	s.me(w, r)
}

func (s *Server) loginEmail(loc, to, link string) (mailer.Message, error) {
	site := strings.TrimSuffix(s.Auth.PublicURL.String(), "/")
	e := emails.LoginLink(emails.Locale(loc), emails.Site{URL: site}, link)
	body, err := e.HTML()
	if err != nil {
		return mailer.Message{}, err
	}
	return mailer.Message{To: to, Subject: e.Subject, Text: e.Text(), HTML: body}, nil
}
