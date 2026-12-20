package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/doublekt-corporate/certdaily/content"
)

func TestMedia(t *testing.T) {
	s := &Server{Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Media: fstest.MapFS{
		"k8s/rollout.gif":  {Data: []byte("GIF89a")},
		"k8s/drawing.svg":  {Data: []byte("<svg/>")},
		"k8s/clip.mp4":     {Data: []byte("0123456789")},
		"k8s/rollout.cast": {Data: []byte("$ kubectl")},
	}}
	h := s.Handler()

	for _, tc := range []struct {
		path, ctype string
		status      int
	}{
		{"/api/v1/media/k8s/rollout.gif", "image/gif", http.StatusOK},
		{"/api/v1/media/k8s/drawing.svg", "image/svg+xml", http.StatusOK},
		{"/api/v1/media/k8s/clip.mp4", "video/mp4", http.StatusOK},
		{"/api/v1/media/k8s/rollout.cast", "", http.StatusNotFound}, // source files are not served
		{"/api/v1/media/k8s/missing.gif", "", http.StatusNotFound},
		{"/api/v1/media/k8s", "", http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.status {
			t.Errorf("%s: status %d, want %d", tc.path, rec.Code, tc.status)
			continue
		}
		if tc.status != http.StatusOK {
			continue
		}
		if got := rec.Header().Get("Content-Type"); got != tc.ctype {
			t.Errorf("%s: content type %q, want %q", tc.path, got, tc.ctype)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Cache-Control") == "" {
			t.Errorf("%s: missing headers %v", tc.path, rec.Header())
		}
	}

	// Paths that climb out of the media folder never serve a file.
	for _, p := range []string{"/api/v1/media/../go.mod", "/api/v1/media/k8s/%2e%2e/%2e%2e/go.mod"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code == http.StatusOK {
			t.Errorf("%s served a file", p)
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/media/k8s/drawing.svg", nil))
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("SVG served without a Content-Security-Policy")
	}

	// Videos must support range requests so browsers can seek and loop.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/media/k8s/clip.mp4", nil)
	req.Header.Set("Range", "bytes=2-4")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "234" {
		t.Errorf("range request: %d %q", rec.Code, rec.Body.String())
	}
}

func TestMediaOverlay(t *testing.T) {
	s := &Server{Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Media: content.Overlay(
		fstest.MapFS{"k8s/a.svg": {Data: []byte("<svg>public</svg>")}},
		fstest.MapFS{"azure/functions.svg": {Data: []byte("<svg>extra</svg>")}, "k8s/a.svg": {Data: []byte("<svg>override</svg>")}},
	)}
	h := s.Handler()
	for path, want := range map[string]string{
		"/api/v1/media/azure/functions.svg": "<svg>extra</svg>",
		"/api/v1/media/k8s/a.svg":           "<svg>public</svg>",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || rec.Body.String() != want {
			t.Errorf("%s: %d %q, want %q", path, rec.Code, rec.Body.String(), want)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/media/azure/missing.svg", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing file: %d", rec.Code)
	}
}
