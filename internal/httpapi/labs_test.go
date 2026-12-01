package httpapi

import (
	"bytes"
	"context"
	"net/http"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/catalog"
)

func startLab(t *testing.T, h http.Handler, lab string, status int) labSessionView {
	t.Helper()
	r := call(t, h, http.MethodPost, "/api/v1/labs/"+lab+"/sessions", nil)
	expect(t, r, status)
	for _, secret := range []string{"SECRET-SETUP", "SECRET-SOLUTION", "SECRET-CHECK"} {
		if bytes.Contains(r.body, []byte(secret)) {
			t.Fatalf("lab response leaked %q: %s", secret, r.body)
		}
	}
	var v labSessionView
	r.decode(t, &v)
	return v
}

func getSession(t *testing.T, h http.Handler, id string) labSessionView {
	t.Helper()
	r := call(t, h, http.MethodGet, "/api/v1/lab-sessions/"+id, nil)
	expect(t, r, http.StatusOK)
	var v labSessionView
	r.decode(t, &v)
	return v
}

// setStatus plays the operator: it changes the status of a session.
func (e *env) setStatus(t *testing.T, id string, mutate func(*labsv1alpha1.LabSessionStatus)) {
	t.Helper()
	ctx := context.Background()
	var ls labsv1alpha1.LabSession
	if err := e.k8s.Get(ctx, client.ObjectKey{Namespace: labsNS, Name: id}, &ls); err != nil {
		t.Fatal(err)
	}
	mutate(&ls.Status)
	if err := e.k8s.Status().Update(ctx, &ls); err != nil {
		t.Fatal(err)
	}
}

func TestLabSessionLifecycle(t *testing.T) {
	e := newEnv(t, labTemplate("scale", 50), labTemplate("debug", 40))
	h := e.as("ana")

	v := startLab(t, h, "scale", http.StatusCreated)
	if v.ID == "" || v.Lab != "scale" || v.Phase != "Pending" || v.Title != "Lab scale" || v.XP != 50 || len(v.Checks) != 2 || v.Checks[0].Passed != nil {
		t.Fatalf("new session: %+v", v)
	}
	var ls labsv1alpha1.LabSession
	if err := e.k8s.Get(context.Background(), client.ObjectKey{Namespace: labsNS, Name: v.ID}, &ls); err != nil {
		t.Fatal(err)
	}
	if ls.Spec.User != "ana" || ls.Spec.TemplateRef.Namespace != contentNS {
		t.Fatalf("created LabSession spec: %+v", ls.Spec)
	}

	// Starting the same lab returns the running session; another lab is refused.
	if again := startLab(t, h, "scale", http.StatusOK); again.ID != v.ID {
		t.Fatalf("restart created a new session %s, want %s", again.ID, v.ID)
	}
	r := call(t, h, http.MethodPost, "/api/v1/labs/debug/sessions", nil)
	expect(t, r, http.StatusConflict)
	var conflict struct {
		Active labSessionView `json:"active"`
	}
	r.decode(t, &conflict)
	if conflict.Active.ID != v.ID {
		t.Fatalf("conflict does not point to the running session: %s", r.body)
	}
	expect(t, call(t, h, http.MethodPost, "/api/v1/labs/missing/sessions", nil), http.StatusNotFound)

	// Checks wait for the environment.
	expect(t, call(t, h, http.MethodPost, "/api/v1/lab-sessions/"+v.ID+"/check", nil), http.StatusConflict)
	expires := time.Now().Add(20 * time.Minute)
	e.setStatus(t, v.ID, func(s *labsv1alpha1.LabSessionStatus) {
		s.Phase = labsv1alpha1.LabReady
		s.ExpiresAt = &metav1.Time{Time: expires}
	})
	r = call(t, h, http.MethodPost, "/api/v1/lab-sessions/"+v.ID+"/check", nil)
	expect(t, r, http.StatusAccepted)
	r.decode(t, &v)
	if !v.Checking || v.SecondsLeft <= 0 || v.SecondsLeft > 20*60 {
		t.Fatalf("after check request: %+v", v)
	}
	if err := e.k8s.Get(context.Background(), client.ObjectKey{Namespace: labsNS, Name: v.ID}, &ls); err != nil {
		t.Fatal(err)
	}
	if ls.Spec.CheckRequest != 1 {
		t.Fatalf("checkRequest = %d, want 1", ls.Spec.CheckRequest)
	}

	// One check fails: its message is shown.
	e.setStatus(t, v.ID, func(s *labsv1alpha1.LabSessionStatus) {
		s.ObservedCheckRequest = 1
		s.Checks = []labsv1alpha1.CheckResult{{ID: "replicas", Passed: true, Message: "ok"}, {ID: "ready", Passed: false, Message: "1/3 ready"}}
	})
	v = getSession(t, h, v.ID)
	if v.Checking || *v.Checks[0].Passed != true || v.Checks[0].Message != "" || *v.Checks[1].Passed != false || v.Checks[1].Message != "1/3 ready" {
		t.Fatalf("check results: %+v", v.Checks)
	}
	if v.XPAwarded != 0 {
		t.Fatalf("XP awarded before passing: %+v", v)
	}

	// A check request after a run asks for the next one.
	expect(t, call(t, h, http.MethodPost, "/api/v1/lab-sessions/"+v.ID+"/check", nil), http.StatusAccepted)
	if err := e.k8s.Get(context.Background(), client.ObjectKey{Namespace: labsNS, Name: v.ID}, &ls); err != nil {
		t.Fatal(err)
	}
	if ls.Spec.CheckRequest != 2 {
		t.Fatalf("checkRequest = %d, want 2", ls.Spec.CheckRequest)
	}

	// Passing awards XP the first time it is observed, and only then.
	e.setStatus(t, v.ID, func(s *labsv1alpha1.LabSessionStatus) {
		s.Phase = labsv1alpha1.LabPassed
		s.ObservedCheckRequest = 2
		s.PassedAt = &metav1.Time{Time: time.Now()}
		s.Checks = []labsv1alpha1.CheckResult{{ID: "replicas", Passed: true}, {ID: "ready", Passed: true}}
	})
	v = getSession(t, h, v.ID)
	if v.XPAwarded != 50 || v.Me == nil || v.Me.XP != 50 || v.Me.Streak != 1 {
		t.Fatalf("first view after passing: %+v (me %+v)", v, v.Me)
	}
	if again := getSession(t, h, v.ID); again.XPAwarded != 0 || again.Me != nil {
		t.Fatalf("XP awarded twice: %+v", again)
	}

	r = call(t, h, http.MethodGet, "/api/v1/labs", nil)
	expect(t, r, http.StatusOK)
	var list struct {
		Labs   []catalog.LabSummary `json:"labs"`
		Active *labSessionView      `json:"active"`
	}
	r.decode(t, &list)
	passed := map[string]bool{}
	for _, l := range list.Labs {
		passed[l.Name] = l.Passed
	}
	if len(list.Labs) != 2 || !passed["scale"] || passed["debug"] || list.Active == nil || list.Active.ID != v.ID {
		t.Fatalf("labs: %s", r.body)
	}

	var me meResponse
	r = call(t, h, http.MethodGet, "/api/v1/me", nil)
	expect(t, r, http.StatusOK)
	r.decode(t, &me)
	if me.XP != 50 || me.Today.Labs != 1 || me.Today.XP != 50 {
		t.Fatalf("me after lab: %+v (today %+v)", me, me.Today)
	}

	expect(t, call(t, h, http.MethodDelete, "/api/v1/lab-sessions/"+v.ID, nil), http.StatusNoContent)
	expect(t, call(t, h, http.MethodGet, "/api/v1/lab-sessions/"+v.ID, nil), http.StatusNotFound)
	startLab(t, h, "debug", http.StatusCreated)
}

func TestLabSessionsArePrivate(t *testing.T) {
	e := newEnv(t, labTemplate("scale", 50))
	ana, bia := e.as("ana"), e.as("bia")
	v := startLab(t, ana, "scale", http.StatusCreated)
	e.setStatus(t, v.ID, func(s *labsv1alpha1.LabSessionStatus) { s.Phase = labsv1alpha1.LabReady })

	expect(t, call(t, bia, http.MethodGet, "/api/v1/lab-sessions/"+v.ID, nil), http.StatusNotFound)
	expect(t, call(t, bia, http.MethodPost, "/api/v1/lab-sessions/"+v.ID+"/check", nil), http.StatusNotFound)
	expect(t, call(t, bia, http.MethodDelete, "/api/v1/lab-sessions/"+v.ID, nil), http.StatusNotFound)

	// bia's own session is independent of ana's.
	if own := startLab(t, bia, "scale", http.StatusCreated); own.ID == v.ID {
		t.Fatal("bia got ana's session")
	}
	getSession(t, ana, v.ID)
}

func TestPassedSessionDoesNotBlockTheNextLab(t *testing.T) {
	e := newEnv(t, labTemplate("scale", 50), labTemplate("debug", 40))
	h := e.as("ana")
	v := startLab(t, h, "scale", http.StatusCreated)
	e.setStatus(t, v.ID, func(s *labsv1alpha1.LabSessionStatus) {
		s.Phase = labsv1alpha1.LabPassed
		s.PassedAt = &metav1.Time{Time: time.Now()}
	})

	// The same lab still returns the passed session.
	if again := startLab(t, h, "scale", http.StatusOK); again.ID != v.ID {
		t.Fatalf("got session %s, want the passed one %s", again.ID, v.ID)
	}

	next := startLab(t, h, "debug", http.StatusCreated)
	if next.ID == v.ID || next.Lab != "debug" {
		t.Fatalf("next lab: %+v", next)
	}
	expect(t, call(t, h, http.MethodGet, "/api/v1/lab-sessions/"+v.ID, nil), http.StatusNotFound)

	// XP from the replaced session was recorded, once.
	r := call(t, h, http.MethodGet, "/api/v1/me", nil)
	expect(t, r, http.StatusOK)
	var me meResponse
	r.decode(t, &me)
	if me.XP != 50 {
		t.Fatalf("XP after replacing a passed session: %d, want 50", me.XP)
	}
}

func TestRunningSessionStillBlocksAnotherLab(t *testing.T) {
	e := newEnv(t, labTemplate("scale", 50), labTemplate("debug", 40))
	h := e.as("ana")
	v := startLab(t, h, "scale", http.StatusCreated)
	e.setStatus(t, v.ID, func(s *labsv1alpha1.LabSessionStatus) { s.Phase = labsv1alpha1.LabReady })

	expect(t, call(t, h, http.MethodPost, "/api/v1/labs/debug/sessions", nil), http.StatusConflict)
	getSession(t, h, v.ID)
}

func TestEndedSessionsAreNotActive(t *testing.T) {
	e := newEnv(t, labTemplate("scale", 50), labTemplate("debug", 40))
	h := e.as("ana")
	v := startLab(t, h, "scale", http.StatusCreated)
	e.setStatus(t, v.ID, func(s *labsv1alpha1.LabSessionStatus) { s.Phase = labsv1alpha1.LabExpired })

	r := call(t, h, http.MethodGet, "/api/v1/labs", nil)
	expect(t, r, http.StatusOK)
	var list struct {
		Active *labSessionView `json:"active"`
	}
	r.decode(t, &list)
	if list.Active != nil {
		t.Fatalf("expired session is still active: %+v", list.Active)
	}
	expect(t, call(t, h, http.MethodPost, "/api/v1/lab-sessions/"+v.ID+"/check", nil), http.StatusConflict)
	startLab(t, h, "debug", http.StatusCreated)
}

func TestPassingALabAgainTheSameDayEarnsNoXP(t *testing.T) {
	e := newEnv(t, labTemplate("scale", 50))
	h := e.as("ana")
	pass := func() labSessionView {
		v := startLab(t, h, "scale", http.StatusCreated)
		e.setStatus(t, v.ID, func(s *labsv1alpha1.LabSessionStatus) {
			s.Phase = labsv1alpha1.LabPassed
			s.PassedAt = &metav1.Time{Time: time.Now()}
		})
		v = getSession(t, h, v.ID)
		expect(t, call(t, h, http.MethodDelete, "/api/v1/lab-sessions/"+v.ID, nil), http.StatusNoContent)
		return v
	}

	if v := pass(); v.XPAwarded != 50 || v.Reward != "first" || v.Me == nil || v.Me.XP != 50 {
		t.Fatalf("first pass: %+v", v)
	}
	if v := pass(); v.XPAwarded != 0 || v.Reward != "practice" || v.Me == nil || v.Me.XP != 50 {
		t.Fatalf("second pass: %+v", v)
	}
}

func TestLabsAreCappedAcrossLearners(t *testing.T) {
	e := newEnv(t, labTemplate("scale", 50))
	e.maxLabs = 2
	ana := startLab(t, e.as("ana"), "scale", http.StatusCreated)
	startLab(t, e.as("bia"), "scale", http.StatusCreated)

	r := call(t, e.as("cara"), http.MethodPost, "/api/v1/labs/scale/sessions", nil)
	expect(t, r, http.StatusServiceUnavailable)
	if !bytes.Contains(r.body, []byte(`"code":"labs_full"`)) {
		t.Fatalf("body %s", r.body)
	}
	// A learner who already has a lab keeps getting it back.
	if again := startLab(t, e.as("ana"), "scale", http.StatusOK); again.ID != ana.ID {
		t.Fatalf("ana got %s, want %s", again.ID, ana.ID)
	}

	// When a lab ends, its place frees up.
	e.setStatus(t, ana.ID, func(st *labsv1alpha1.LabSessionStatus) { st.Phase = labsv1alpha1.LabExpired })
	startLab(t, e.as("cara"), "scale", http.StatusCreated)
}
