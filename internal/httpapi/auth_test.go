package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/oauth2"

	"github.com/doublekt-corporate/certdaily/internal/session"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

const cookieName = "cd_session"

// browser keeps cookies between requests, like a browser on one site.
type browser struct {
	t       *testing.T
	h       http.Handler
	cookies map[string]string
}

func newBrowser(t *testing.T, h http.Handler) *browser {
	return &browser{t: t, h: h, cookies: map[string]string{}}
}

func (b *browser) do(method, path string, body any, headers ...string) *httptest.ResponseRecorder {
	b.t.Helper()
	var rd *strings.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			b.t.Fatal(err)
		}
		rd = strings.NewReader(string(raw))
	} else {
		rd = strings.NewReader("")
	}
	req := httptest.NewRequest(method, "http://certdaily.test"+path, rd)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	for name, value := range b.cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	rec := httptest.NewRecorder()
	b.h.ServeHTTP(rec, req)
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c.Value
		}
	}
	return rec
}

func (b *browser) me() meResponse {
	b.t.Helper()
	rec := b.do(http.MethodGet, "/api/v1/me", nil)
	if rec.Code != http.StatusOK {
		b.t.Fatalf("GET /me: %d %s", rec.Code, rec.Body)
	}
	var me meResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		b.t.Fatal(err)
	}
	return me
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d, want %d: %s", rec.Code, status, rec.Body)
	}
	if code != "" && !strings.Contains(rec.Body.String(), `"code":"`+code+`"`) {
		t.Fatalf("body %s, want code %q", rec.Body, code)
	}
}

// linkToken returns the token of the last sign-in link sent.
func linkToken(t *testing.T, e *env) (string, *url.URL) {
	t.Helper()
	msg, n := e.mailer.last()
	if n == 0 {
		t.Fatal("no email sent")
	}
	start := strings.Index(msg.Text, "http://")
	if start < 0 {
		t.Fatalf("no link in %q", msg.Text)
	}
	link, err := url.Parse(strings.Fields(msg.Text[start:])[0])
	if err != nil {
		t.Fatal(err)
	}
	return link.Query().Get("token"), link
}

func TestRequiresASession(t *testing.T) {
	e := newEnv(t)
	b := newBrowser(t, e.server().Handler())
	wantStatus(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized, "unauthenticated")
	wantStatus(t, b.do(http.MethodPost, "/api/v1/lessons/first-commands/attempts", nil), http.StatusUnauthorized, "unauthenticated")

	// A cookie that is not a live session is the same as none.
	b.cookies[cookieName] = store.NewToken()
	wantStatus(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized, "unauthenticated")
}

func TestGuestThenEmailSignUpKeepsProgress(t *testing.T) {
	e := newEnv(t, labTemplate("scale", 50))
	b := newBrowser(t, e.server().Handler())

	wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/guest", nil), http.StatusNoContent, "")
	guest := b.me()
	if !guest.Guest || guest.Email != "" {
		t.Fatalf("guest: %+v", guest)
	}
	guestCookie := b.cookies[cookieName]
	// A second call keeps the same guest.
	wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/guest", nil), http.StatusNoContent, "")
	if b.me().ID != guest.ID {
		t.Fatal("guest replaced")
	}

	// Guests practice lessons, but labs and renaming need an account.
	wantStatus(t, b.do(http.MethodPost, "/api/v1/lessons/first-commands/attempts", nil), http.StatusCreated, "")
	wantStatus(t, b.do(http.MethodPost, "/api/v1/labs/scale/sessions", nil), http.StatusForbidden, "account_required")
	wantStatus(t, b.do(http.MethodPatch, "/api/v1/me", map[string]string{"name": "Ana"}), http.StatusForbidden, "account_required")

	wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/email",
		map[string]string{"email": "Ana@Example.com", "next": "/pt-br/labs", "locale": "pt-BR"}), http.StatusNoContent, "")
	msg, _ := e.mailer.last()
	if msg.To != "ana@example.com" || !strings.Contains(msg.Subject, "acesso") {
		t.Fatalf("email: %+v", msg)
	}
	token, link := linkToken(t, e)
	if link.Host != "certdaily.test" || link.Path != "/pt-br/login/verify" || link.Query().Get("next") != "/pt-br/labs" {
		t.Fatalf("link: %s", link)
	}

	wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/email/verify", map[string]string{"token": token}), http.StatusNoContent, "")
	if b.cookies[cookieName] == guestCookie {
		t.Fatal("session not rotated on sign-in")
	}
	me := b.me()
	if me.ID != guest.ID || me.Guest || me.Email != "ana@example.com" {
		t.Fatalf("after sign-up: %+v, want the guest %s with an account", me, guest.ID)
	}

	// The guest session ended with the sign-in.
	old := newBrowser(t, e.server().Handler())
	old.cookies[cookieName] = guestCookie
	wantStatus(t, old.do(http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized, "")

	// The link works once.
	wantStatus(t, newBrowser(t, e.server().Handler()).do(http.MethodPost, "/api/v1/auth/email/verify",
		map[string]string{"token": token}), http.StatusBadRequest, "invalid_link")

	wantStatus(t, b.do(http.MethodPost, "/api/v1/labs/scale/sessions", nil), http.StatusCreated, "")
}

func TestEmailLinkSignsInToTheExistingAccount(t *testing.T) {
	e := newEnv(t)
	e.as("ana") // ana@example.com

	b := newBrowser(t, e.server().Handler())
	wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/email", map[string]string{"email": "ana@example.com"}), http.StatusNoContent, "")
	token, link := linkToken(t, e)
	if link.Path != "/en/login/verify" || link.Query().Has("next") {
		t.Fatalf("link: %s", link)
	}
	wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/email/verify", map[string]string{"token": token}), http.StatusNoContent, "")
	if me := b.me(); me.ID != "ana" {
		t.Fatalf("signed in as %q, want ana", me.ID)
	}

	wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/logout", nil), http.StatusNoContent, "")
	wantStatus(t, b.do(http.MethodGet, "/api/v1/me", nil), http.StatusUnauthorized, "")
}

func TestEmailLinkRequests(t *testing.T) {
	e := newEnv(t)
	h := e.server().Handler()

	for _, bad := range []string{"", "ana", "ana@", "Ana <ana@example.com>", "ana@example.com\r\nBcc: x@example.com", strings.Repeat("a", 250) + "@x.io"} {
		wantStatus(t, newBrowser(t, h).do(http.MethodPost, "/api/v1/auth/email", map[string]string{"email": bad}), http.StatusBadRequest, "invalid_email")
	}
	if _, n := e.mailer.last(); n != 0 {
		t.Fatalf("sent %d emails to invalid addresses", n)
	}

	// An unsafe next is dropped from the link.
	wantStatus(t, newBrowser(t, h).do(http.MethodPost, "/api/v1/auth/email",
		map[string]string{"email": "bia@example.com", "next": "//evil.example/x"}), http.StatusNoContent, "")
	if _, link := linkToken(t, e); link.Query().Has("next") {
		t.Fatalf("unsafe next kept: %s", link)
	}

	// Five links an hour per address. Each request comes from a different
	// address, so this is the per-email limit and not the per-IP one.
	for i := range 5 {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/email", strings.NewReader(`{"email":"cara@example.com"}`))
		req.RemoteAddr = "10.0.0." + string(rune('1'+i)) + ":1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if i < 5 && rec.Code != http.StatusNoContent {
			t.Fatalf("request %d: %d %s", i, rec.Code, rec.Body)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/email", strings.NewReader(`{"email":"CARA@example.com"}`))
	req.RemoteAddr = "10.0.1.1:1234"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	wantStatus(t, rec, http.StatusTooManyRequests, "rate_limited")

	// And five quick requests per client address.
	b := newBrowser(t, e.server().Handler())
	for i := range 6 {
		rec := b.do(http.MethodPost, "/api/v1/auth/email", map[string]string{"email": "d" + string(rune('a'+i)) + "@example.com"})
		if i < 5 && rec.Code != http.StatusNoContent || i == 5 && rec.Code != http.StatusTooManyRequests {
			t.Fatalf("request %d: %d", i, rec.Code)
		}
	}
}

func TestCrossOriginRequestsAreRejected(t *testing.T) {
	e := newEnv(t)
	b := newBrowser(t, e.as("ana"))
	for _, h := range [][]string{
		{"Sec-Fetch-Site", "cross-site"},
		// A lab preview on a sibling subdomain is same-site, not same-origin.
		{"Sec-Fetch-Site", "same-site"},
		{"Origin", "http://evil.example"},
		{"Origin", "http://ls-abc.labs.certdaily.test"},
	} {
		wantStatus(t, b.do(http.MethodPost, "/api/v1/lessons/first-commands/attempts", nil, h...), http.StatusForbidden, "")
		wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/logout", nil, h...), http.StatusForbidden, "")
	}
	wantStatus(t, b.do(http.MethodPost, "/api/v1/lessons/first-commands/attempts", nil, "Sec-Fetch-Site", "same-origin"), http.StatusCreated, "")
	wantStatus(t, b.do(http.MethodPost, "/api/v1/lessons/first-commands/attempts", nil, "Origin", "http://certdaily.test"), http.StatusCreated, "")
	// Reads are not affected.
	wantStatus(t, b.do(http.MethodGet, "/api/v1/me", nil, "Sec-Fetch-Site", "cross-site"), http.StatusOK, "")
}

func TestUpdateName(t *testing.T) {
	e := newEnv(t)
	b := newBrowser(t, e.as("ana"))
	for _, bad := range []string{"", "   ", strings.Repeat("x", 41), "a\u0000b", "bad\u202ename"} {
		wantStatus(t, b.do(http.MethodPatch, "/api/v1/me", map[string]string{"name": bad}), http.StatusBadRequest, "invalid_name")
	}
	rec := b.do(http.MethodPatch, "/api/v1/me", map[string]string{"name": "  Ana   Souza "})
	wantStatus(t, rec, http.StatusOK, "")
	if me := b.me(); me.Name != "Ana Souza" {
		t.Fatalf("name %q", me.Name)
	}
}

func TestSafeNext(t *testing.T) {
	for in, want := range map[string]string{
		"/pt-br/learn":         "/pt-br/learn",
		"/en/lesson/x?a=1#b":   "/en/lesson/x?a=1#b",
		"":                     "",
		"learn":                "",
		"//evil.example":       "",
		"/\\evil.example":      "",
		"/\\\\evil":            "",
		"https://evil.example": "",
		"/a\nb":                "",
		"/a\\b":                "",
	} {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}

// fakeOAuth is an OAuth provider whose token endpoint is a test server.
func fakeOAuth(t *testing.T, profile store.Profile) *OAuthProvider {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.Form.Get("code") != "good-code" || r.Form.Get("code_verifier") == "" {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"at","token_type":"bearer"}`))
	}))
	t.Cleanup(srv.Close)
	return &OAuthProvider{
		Name:     "github",
		ClientID: "id", ClientSecret: "secret",
		Endpoint: oauth2.Endpoint{AuthURL: "https://provider.example/authorize", TokenURL: srv.URL + "/token"},
		Profile: func(context.Context, *http.Client) (store.Profile, error) {
			if profile.Email == "" {
				return profile, errNoVerifiedEmail
			}
			return profile, nil
		},
	}
}

func TestOAuthSignIn(t *testing.T) {
	e := newEnv(t)
	s := e.server()
	s.Auth.Providers["github"] = fakeOAuth(t, store.Profile{Provider: "github", Subject: "42", Email: "ana@example.com", Name: "Ana"})
	b := newBrowser(t, s.Handler())

	rec := b.do(http.MethodGet, "/api/v1/auth/github/start?next=/pt-br/labs", nil)
	wantStatus(t, rec, http.StatusFound, "")
	auth, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	q := auth.Query()
	if auth.Host != "provider.example" || q.Get("state") == "" || q.Get("code_challenge_method") != "S256" ||
		q.Get("redirect_uri") != "http://certdaily.test/api/v1/auth/github/callback" {
		t.Fatalf("authorize URL: %s", auth)
	}

	// A callback whose state does not match the cookie is refused.
	rec = b.do(http.MethodGet, "/api/v1/auth/github/callback?code=good-code&state=forged", nil)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/login?error=expired" {
		t.Fatalf("forged state: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if _, ok := b.cookies[cookieName]; ok {
		t.Fatal("signed in with a forged state")
	}

	// The state cookie is single use: start again.
	rec = b.do(http.MethodGet, "/api/v1/auth/github/start?next=/pt-br/labs", nil)
	state := must(url.Parse(rec.Header().Get("Location"))).Query().Get("state")
	rec = b.do(http.MethodGet, "/api/v1/auth/github/callback?code=good-code&state="+url.QueryEscape(state), nil)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/pt-br/labs" {
		t.Fatalf("callback: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	if me := b.me(); me.Guest || me.Email != "ana@example.com" || me.Name != "Ana" {
		t.Fatalf("me: %+v", me)
	}
	// Replaying the callback does nothing: the state cookie is gone.
	rec = b.do(http.MethodGet, "/api/v1/auth/github/callback?code=good-code&state="+url.QueryEscape(state), nil)
	if rec.Header().Get("Location") != "/login?error=expired" {
		t.Fatalf("replay: %s", rec.Header().Get("Location"))
	}

	wantStatus(t, b.do(http.MethodGet, "/api/v1/auth/gitlab/start", nil), http.StatusNotFound, "")
}

func TestOAuthWithoutVerifiedEmail(t *testing.T) {
	e := newEnv(t)
	s := e.server()
	s.Auth.Providers["github"] = fakeOAuth(t, store.Profile{})
	b := newBrowser(t, s.Handler())
	rec := b.do(http.MethodGet, "/api/v1/auth/github/start?next=https://evil.example", nil)
	state := must(url.Parse(rec.Header().Get("Location"))).Query().Get("state")
	rec = b.do(http.MethodGet, "/api/v1/auth/github/callback?code=good-code&state="+url.QueryEscape(state), nil)
	if rec.Header().Get("Location") != "/login?error=email" {
		t.Fatalf("callback: %s", rec.Header().Get("Location"))
	}
}

func TestSecureCookies(t *testing.T) {
	e := newEnv(t)
	s := e.server()
	s.Auth.Cookies = session.Cookies{Secure: true}
	rec := newBrowser(t, s.Handler()).do(http.MethodPost, "/api/v1/auth/guest", nil)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies: %v", cookies)
	}
	c := cookies[0]
	if c.Name != "__Host-cd_session" || !c.Secure || !c.HttpOnly || c.Path != "/" || c.Domain != "" || c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie: %+v", c)
	}
}

func TestLeaderboardLeavesGuestsOut(t *testing.T) {
	e := newEnv(t)
	b := newBrowser(t, e.server().Handler())
	wantStatus(t, b.do(http.MethodPost, "/api/v1/auth/guest", nil), http.StatusNoContent, "")
	h := withCookie(b.h, cookieName, b.cookies[cookieName])
	attempt := startAttempt(t, h)
	answer(t, h, attempt, map[string]any{"exerciseId": "ps", "choice": 1})
	answer(t, h, attempt, map[string]any{"exerciseId": "build", "tokens": []string{"docker", "build", "."}})
	expect(t, call(t, h, http.MethodPost, "/api/v1/attempts/"+attempt+"/complete", nil), http.StatusOK)
	if b.me().XP == 0 {
		t.Fatal("guest earned no XP")
	}
	rec := b.do(http.MethodGet, "/api/v1/leaderboard", nil)
	wantStatus(t, rec, http.StatusOK, "")
	if strings.Contains(rec.Body.String(), `"rank"`) {
		t.Fatalf("guest on the leaderboard: %s", rec.Body)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
