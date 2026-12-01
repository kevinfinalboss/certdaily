package terminal

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/session"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

type users map[string]store.User

func (u users) SessionUser(_ context.Context, token string) (store.User, error) {
	if user, ok := u[token]; ok {
		return user, nil
	}
	return store.User{}, store.ErrNotFound
}

// The gateway only opens a terminal for the signed-in owner of the lab.
func TestTerminalNeedsTheOwnersSession(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := labsv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	ls := &labsv1alpha1.LabSession{
		ObjectMeta: metav1.ObjectMeta{Name: "ls-1", Namespace: "labs"},
		Spec:       labsv1alpha1.LabSessionSpec{User: "ana"},
		Status:     labsv1alpha1.LabSessionStatus{Phase: labsv1alpha1.LabProvisioning},
	}
	g := &Gateway{
		Sessions:      fake.NewClientBuilder().WithScheme(scheme).WithObjects(ls).Build(),
		LabsNamespace: "labs",
		Users: users{
			"ana-token":   {ID: "ana", Email: "ana@example.com"},
			"bia-token":   {ID: "bia", Email: "bia@example.com"},
			"guest-token": {ID: "ana"}, // a guest is never let in, whatever the id
		},
		Cookies: session.Cookies{},
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	for token, want := range map[string]int{
		"":            http.StatusNotFound,
		"forged":      http.StatusNotFound,
		"bia-token":   http.StatusNotFound,
		"guest-token": http.StatusNotFound,
		// The owner gets past authentication; the lab is not ready yet.
		"ana-token": http.StatusConflict,
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/terminal/ls-1", nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: "cd_session", Value: token})
		}
		rec := httptest.NewRecorder()
		g.Handler().ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("token %q: status %d, want %d", token, rec.Code, want)
		}
	}
}
