package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html/template"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/oauth2"
	"golang.org/x/time/rate"

	"github.com/doublekt-corporate/certdaily/internal/mailer"
	"github.com/doublekt-corporate/certdaily/internal/session"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

const (
	loginLinkTTL = 15 * time.Minute
	// loginLinksPerHour caps the sign-in emails one address receives.
	loginLinksPerHour = 5
	oauthCookieTTL    = 10 * time.Minute
	maxNameLength     = 40
)

// Auth configures how learners sign in.
type Auth struct {
	// PublicURL is where the site is served, such as https://certdaily.io.
	// Sign-in links and OAuth redirects point to it.
	PublicURL *url.URL
	Cookies   session.Cookies
	// Providers are the OAuth providers that are configured, by name.
	Providers map[string]*OAuthProvider
	Mailer    mailer.Sender
	// TrustProxy takes the client address from the last X-Forwarded-For
	// entry, the one added by the gateway in front of the API.
	TrustProxy bool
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
func (s *Server) withUser(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, ok, err := s.sessionUser(r)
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

// clientIP is the address used to rate limit a request.
func (s *Server) clientIP(r *http.Request) string {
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

func (s *Server) providers(w http.ResponseWriter, _ *http.Request) {
	names := make([]string, 0, len(s.Auth.Providers)+1)
	for name := range s.Auth.Providers {
		names = append(names, name)
	}
	slices.Sort(names)
	names = append(names, store.EmailProvider)
	writeJSON(w, http.StatusOK, map[string][]string{"providers": names})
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

	msg, err := loginEmail(loc, store.NormalizeEmail(email), link.String())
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
		Token string `json:"token"`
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
	if err := s.signIn(w, r, store.Profile{Provider: store.EmailProvider, Subject: email, Email: email}); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) signIn(w http.ResponseWriter, r *http.Request, p store.Profile) error {
	guest, err := s.guestID(r)
	if err != nil {
		return err
	}
	id, err := s.Store.SignIn(r.Context(), p, guest)
	if err != nil {
		return err
	}
	s.Log.Info("Signed in user", "user", id, "provider", p.Provider, "fromGuest", guest == id)
	return s.startSession(w, r, id)
}

// oauthCookie holds the state, the PKCE verifier and where to go after sign-in.
func (s *Server) oauthCookieName() string {
	if s.Auth.Cookies.Secure {
		return "__Host-cd_oauth"
	}
	return "cd_oauth"
}

func (s *Server) setOAuthCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.oauthCookieName(),
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   s.Auth.Cookies.Secure,
		// Lax, so the cookie comes back on the redirect from the provider.
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) oauthStart(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Auth.Providers[r.PathValue("provider")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	state, verifier := store.NewToken(), oauth2.GenerateVerifier()
	next := base64.RawURLEncoding.EncodeToString([]byte(safeNext(r.URL.Query().Get("next"))))
	s.setOAuthCookie(w, state+"."+verifier+"."+next, int(oauthCookieTTL.Seconds()))
	http.Redirect(w, r, p.config(s.Auth.PublicURL).AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)), http.StatusFound)
}

func (s *Server) oauthCallback(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("provider")
	p, ok := s.Auth.Providers[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	fail := func(code string) { http.Redirect(w, r, "/login?error="+code, http.StatusFound) }

	ck, err := r.Cookie(s.oauthCookieName())
	s.setOAuthCookie(w, "", -1)
	if err != nil {
		fail("expired")
		return
	}
	state, rest, _ := strings.Cut(ck.Value, ".")
	verifier, rawNext, _ := strings.Cut(rest, ".")
	got := r.URL.Query().Get("state")
	if state == "" || verifier == "" || subtle.ConstantTimeCompare([]byte(state), []byte(got)) != 1 {
		fail("expired")
		return
	}
	if r.URL.Query().Get("error") != "" {
		fail("denied")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	ctx = context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: 10 * time.Second})
	cfg := p.config(s.Auth.PublicURL)
	tok, err := cfg.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(verifier))
	if err != nil {
		s.Log.Warn("Could not exchange OAuth code", "provider", name, "err", err)
		fail("provider")
		return
	}
	profile, err := p.Profile(ctx, cfg.Client(ctx, tok))
	if errors.Is(err, errNoVerifiedEmail) {
		fail("email")
		return
	}
	if err != nil {
		s.Log.Warn("Could not read OAuth profile", "provider", name, "err", err)
		fail("provider")
		return
	}
	if err := s.signIn(w, r, profile); err != nil {
		s.fail(w, r, err)
		return
	}
	next := "/learn"
	if b, err := base64.RawURLEncoding.DecodeString(rawNext); err == nil && safeNext(string(b)) != "" {
		next = string(b)
	}
	http.Redirect(w, r, next, http.StatusFound)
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

var loginTemplate = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="{{.Lang}}"><body style="margin:0;padding:32px 16px;background:#F3F5F9;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;color:#0F1526">
<div style="max-width:440px;margin:0 auto;background:#FFFFFF;border:1px solid #D8DDE8;border-radius:14px;padding:32px">
<p style="margin:0 0 24px;font-weight:800;font-size:20px;letter-spacing:-.02em">CertDaily</p>
<p style="margin:0 0 24px;font-size:16px;line-height:1.55">{{.Intro}}</p>
<p style="margin:0 0 24px"><a href="{{.Link}}" style="display:inline-block;background:#3554F5;color:#FFFFFF;text-decoration:none;font-weight:600;padding:12px 20px;border-radius:9px">{{.Button}}</a></p>
<p style="margin:0;font-size:13px;line-height:1.5;color:#5B6480">{{.Ignore}}</p>
</div></body></html>`))

type loginCopy struct {
	Lang, Subject, Intro, Button, Ignore string
	Link                                 string
}

var loginCopies = map[string]loginCopy{
	"en": {
		Lang:    "en",
		Subject: "Your CertDaily sign-in link",
		Intro:   "Use the button below to sign in to CertDaily. The link works once and expires in 15 minutes.",
		Button:  "Sign in to CertDaily",
		Ignore:  "If you did not ask to sign in, you can ignore this email.",
	},
	"pt-br": {
		Lang:    "pt-BR",
		Subject: "Seu link de acesso ao CertDaily",
		Intro:   "Use o botão abaixo para entrar no CertDaily. O link funciona uma vez e expira em 15 minutos.",
		Button:  "Entrar no CertDaily",
		Ignore:  "Se você não pediu para entrar, pode ignorar este e-mail.",
	},
}

func loginEmail(loc, to, link string) (mailer.Message, error) {
	c := loginCopies[loc]
	c.Link = link
	var html strings.Builder
	if err := loginTemplate.Execute(&html, c); err != nil {
		return mailer.Message{}, err
	}
	return mailer.Message{
		To:      to,
		Subject: c.Subject,
		Text:    c.Intro + "\n\n" + link + "\n\n" + c.Ignore + "\n",
		HTML:    html.String(),
	}, nil
}
