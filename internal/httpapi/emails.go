package httpapi

import (
	"errors"
	"net/http"

	"github.com/doublekt-corporate/certdaily/internal/store"
)

func (s *Server) emailPrefs(w http.ResponseWriter, r *http.Request) {
	p, err := s.Store.EmailPrefs(r.Context(), userID(r.Context()))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) setEmailPrefs(w http.ResponseWriter, r *http.Request) {
	var p store.EmailPrefs
	if !decodeBody(w, r, &p) {
		return
	}
	if err := s.Store.SetEmailPrefs(r.Context(), userID(r.Context()), p); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// unsubscribe turns off an optional email with the token from its links,
// without signing in. Mail providers call it for one-click unsubscribe
// (RFC 8058), and the unsubscribe page calls it when the learner confirms.
// Without a kind, every optional email is turned off.
func (s *Server) unsubscribe(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	kind := store.EmailKind(q.Get("kind"))
	if _, ok := store.OptionalEmails[kind]; kind != "" && !ok {
		writeJSON(w, http.StatusBadRequest, apiError("unknown email kind", "invalid_kind"))
		return
	}
	err := s.Store.Unsubscribe(r.Context(), q.Get("token"), kind)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, apiError("this unsubscribe link is invalid", "invalid_link"))
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
