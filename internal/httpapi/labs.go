package httpapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/catalog"
)

// LabSessionField is the LabSession selectable field holding the owner.
const LabSessionField = "spec.user"

type labCheck struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Passed  *bool  `json:"passed"`
	Message string `json:"message,omitempty"`
}

type labSessionView struct {
	ID           string         `json:"id"`
	Lab          string         `json:"lab"`
	Title        string         `json:"title"`
	Instructions string         `json:"instructions"`
	Phase        string         `json:"phase"`
	ExpiresAt    *time.Time     `json:"expiresAt,omitempty"`
	SecondsLeft  int            `json:"secondsLeft"`
	PreviewURL   string         `json:"previewUrl,omitempty"`
	Checks       []labCheck     `json:"checks"`
	Concepts     []catalog.Link `json:"concepts"`
	Checking     bool           `json:"checking"`
	XP           int32          `json:"xp"`
	XPAwarded    int            `json:"xpAwarded,omitempty"`
	Reward       string         `json:"reward,omitempty"`
	Me           *meResponse    `json:"me,omitempty"`
}

func (s *Server) labs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	passed, err := s.Store.PassedLabs(ctx, userID(ctx))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	labs, err := s.Catalog.Labs(ctx, locale(r), passed)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	active, err := s.activeSession(ctx, userID(ctx))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := struct {
		Labs   []catalog.LabSummary `json:"labs"`
		Active *labSessionView      `json:"active"`
	}{Labs: labs}
	if active != nil {
		out.Active, err = s.sessionView(r, active)
		if err != nil {
			s.fail(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// labsFull reports whether MaxActiveLabs sessions are already running.
// Two learners starting at the same instant may go one over the cap; the
// per-lab quota keeps that harmless.
func (s *Server) labsFull(ctx context.Context) (bool, error) {
	if s.MaxActiveLabs <= 0 {
		return false, nil
	}
	var list labsv1alpha1.LabSessionList
	if err := s.Labs.List(ctx, &list, client.InNamespace(s.LabsNamespace)); err != nil {
		return false, err
	}
	live := 0
	for _, l := range list.Items {
		if !l.Status.Phase.Terminal() && l.DeletionTimestamp.IsZero() {
			live++
		}
	}
	return live >= s.MaxActiveLabs, nil
}

// activeSession returns the user's newest session that has not ended, if any.
func (s *Server) activeSession(ctx context.Context, user string) (*labsv1alpha1.LabSession, error) {
	var list labsv1alpha1.LabSessionList
	if err := s.Labs.List(ctx, &list, client.InNamespace(s.LabsNamespace), client.MatchingFields{LabSessionField: user}); err != nil {
		return nil, err
	}
	live := slices.DeleteFunc(list.Items, func(l labsv1alpha1.LabSession) bool {
		return l.Status.Phase.Terminal() || !l.DeletionTimestamp.IsZero()
	})
	if len(live) == 0 {
		return nil, nil
	}
	slices.SortFunc(live, func(a, b labsv1alpha1.LabSession) int {
		return b.CreationTimestamp.Compare(a.CreationTimestamp.Time)
	})
	return &live[0], nil
}

func (s *Server) startLab(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	user := userID(ctx)
	tmpl, err := s.Catalog.Lab(ctx, r.PathValue("lab"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	active, err := s.activeSession(ctx, user)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// A passed session stays open so the learner can keep exploring, but it
	// must not block the next lab: record its XP and end it.
	if active != nil && active.Spec.TemplateRef.Name != tmpl.Name && active.Status.Phase == labsv1alpha1.LabPassed {
		if _, err := s.sessionView(r, active); err != nil {
			s.fail(w, r, err)
			return
		}
		if err := s.Labs.Delete(ctx, active); client.IgnoreNotFound(err) != nil {
			s.fail(w, r, err)
			return
		}
		active = nil
	}
	if active != nil {
		view, err := s.sessionView(r, active)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		if active.Spec.TemplateRef.Name == tmpl.Name {
			writeJSON(w, http.StatusOK, view)
			return
		}
		writeJSON(w, http.StatusConflict, map[string]any{errorKey: "another lab is still running", "active": view})
		return
	}
	if full, err := s.labsFull(ctx); err != nil || full {
		if err != nil {
			s.fail(w, r, err)
			return
		}
		writeJSON(w, http.StatusServiceUnavailable, apiError("all labs are busy, try again in a few minutes", "labs_full"))
		return
	}
	session := &labsv1alpha1.LabSession{
		ObjectMeta: metav1.ObjectMeta{GenerateName: "ls-", Namespace: s.LabsNamespace},
		Spec: labsv1alpha1.LabSessionSpec{
			TemplateRef: labsv1alpha1.LabTemplateReference{Name: tmpl.Name, Namespace: s.Catalog.Namespace()},
			User:        user,
		},
	}
	if err := s.Labs.Create(ctx, session); err != nil {
		s.fail(w, r, err)
		return
	}
	view, err := s.sessionView(r, session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, view)
}

// session loads a LabSession owned by the current user.
func (s *Server) session(ctx context.Context, id string) (*labsv1alpha1.LabSession, error) {
	var ls labsv1alpha1.LabSession
	if err := s.Labs.Get(ctx, client.ObjectKey{Namespace: s.LabsNamespace, Name: id}, &ls); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, catalog.ErrNotFound
		}
		return nil, err
	}
	if ls.Spec.User != userID(ctx) {
		return nil, catalog.ErrNotFound
	}
	return &ls, nil
}

func (s *Server) getLabSession(w http.ResponseWriter, r *http.Request) {
	ls, err := s.session(r.Context(), r.PathValue("session"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	view, err := s.sessionView(r, ls)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) checkLabSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("session")
	var ls *labsv1alpha1.LabSession
	err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		var err error
		if ls, err = s.session(ctx, id); err != nil {
			return err
		}
		if !ls.Status.Phase.Usable() {
			return errLabNotReady
		}
		ls.Spec.CheckRequest = max(ls.Spec.CheckRequest, ls.Status.ObservedCheckRequest) + 1
		return s.Labs.Update(ctx, ls)
	})
	if errors.Is(err, errLabNotReady) {
		writeError(w, http.StatusConflict, "the lab environment is not ready")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	view, err := s.sessionView(r, ls)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusAccepted, view)
}

var errLabNotReady = errors.New("lab not ready")

func (s *Server) stopLabSession(w http.ResponseWriter, r *http.Request) {
	ls, err := s.session(r.Context(), r.PathValue("session"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.Labs.Delete(r.Context(), ls); client.IgnoreNotFound(err) != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// sessionView builds what the learner sees and records XP the first time a
// passed session is observed.
func (s *Server) sessionView(r *http.Request, ls *labsv1alpha1.LabSession) (*labSessionView, error) {
	ctx := r.Context()
	loc := locale(r)
	view := &labSessionView{
		ID:         ls.Name,
		Lab:        ls.Spec.TemplateRef.Name,
		Phase:      string(ls.Status.Phase),
		PreviewURL: ls.Status.PreviewURL,
		Checks:     []labCheck{},
		Concepts:   []catalog.Link{},
		Checking:   ls.Spec.CheckRequest > ls.Status.ObservedCheckRequest,
	}
	if view.Phase == "" {
		view.Phase = string(labsv1alpha1.LabPending)
	}
	if ls.Status.ExpiresAt != nil {
		t := ls.Status.ExpiresAt.Time
		view.ExpiresAt = &t
		view.SecondsLeft = max(0, int(t.Sub(s.Now()).Seconds()))
	}

	tmpl, err := s.Catalog.Lab(ctx, ls.Spec.TemplateRef.Name)
	if errors.Is(err, catalog.ErrNotFound) {
		view.Title = ls.Spec.TemplateRef.Name
		return view, nil
	}
	if err != nil {
		return nil, err
	}
	view.Title = tmpl.Spec.Title.In(loc)
	view.Instructions = tmpl.Spec.Instructions.In(loc)
	view.XP = tmpl.Spec.XP
	if view.Concepts, err = s.Catalog.ConceptLinks(ctx, tmpl.Spec.Concepts, loc); err != nil {
		return nil, err
	}

	results := map[string]labsv1alpha1.CheckResult{}
	for _, c := range ls.Status.Checks {
		results[c.ID] = c
	}
	for _, c := range tmpl.Spec.Checks {
		lc := labCheck{ID: c.ID, Title: c.Title.In(loc)}
		if res, ok := results[c.ID]; ok {
			passed := res.Passed
			lc.Passed = &passed
			if !passed {
				lc.Message = res.Message
			}
		}
		view.Checks = append(view.Checks, lc)
	}

	if ls.Status.Phase == labsv1alpha1.LabPassed && ls.Status.PassedAt != nil {
		c, recorded, err := s.Store.CompleteLab(ctx, ls.Spec.User, ls.Name, tmpl.Name, int(tmpl.Spec.XP), s.day())
		if err != nil {
			return nil, err
		}
		if recorded {
			view.XPAwarded = c.XP
			view.Reward = string(c.Reward)
			me := s.meFrom(c.User)
			view.Me = &me
		}
	}
	return view, nil
}
