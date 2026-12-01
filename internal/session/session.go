// Package session names and reads the cookie that carries a learner's session token.
//
// Over HTTPS the cookie uses the __Host- prefix: browsers then refuse it
// unless it is Secure, host-only and on path /, so a sibling subdomain (such
// as a lab preview) cannot set or overwrite it.
package session

import (
	"net/http"
	"time"
)

// TTL is how long a session lasts after sign-in.
const TTL = 30 * 24 * time.Hour

// Cookies builds and reads session cookies for one site.
type Cookies struct {
	// Secure is true when the site is served over HTTPS.
	Secure bool
}

func (c Cookies) Name() string {
	if c.Secure {
		return "__Host-cd_session"
	}
	return "cd_session"
}

// Token returns the session token sent with r, or "".
func (c Cookies) Token(r *http.Request) string {
	if ck, err := r.Cookie(c.Name()); err == nil {
		return ck.Value
	}
	return ""
}

// Set stores token in the browser for TTL.
func (c Cookies) Set(w http.ResponseWriter, token string) {
	http.SetCookie(w, c.cookie(token, int(TTL.Seconds())))
}

// Clear removes the session cookie from the browser.
func (c Cookies) Clear(w http.ResponseWriter) {
	http.SetCookie(w, c.cookie("", -1))
}

func (c Cookies) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     c.Name(),
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: http.SameSiteLaxMode,
	}
}
