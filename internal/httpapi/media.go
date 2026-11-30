package httpapi

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/doublekt-corporate/certdaily/content"
)

// media serves images, GIFs and videos from content/media for the manual.
// Only known media types are served; everything else is a 404.
func (s *Server) media(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("path")
	ctype, ok := content.MediaTypes[strings.ToLower(path.Ext(name))]
	if !ok || s.Media == nil || !fs.ValidPath(name) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	info, err := fs.Stat(s.Media, name)
	if err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "public, max-age=3600")
	if ctype == "image/svg+xml" {
		// An SVG opened directly must not run scripts.
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	}
	http.ServeFileFS(w, r, s.Media, name)
}
