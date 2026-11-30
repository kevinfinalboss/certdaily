package catalog

import (
	"context"
	"slices"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
)

// LabSummary is a lab as shown in listings. Scripts are never included.
type LabSummary struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Summary string `json:"summary,omitempty"`
	Track   string `json:"track,omitempty"`
	Minutes int32  `json:"minutes"`
	XP      int32  `json:"xp"`
	Passed  bool   `json:"passed"`
}

// Labs lists every lab template in the given locale.
func (c *Catalog) Labs(ctx context.Context, locale string, passed map[string]bool) ([]LabSummary, error) {
	var list labsv1alpha1.LabTemplateList
	if err := c.reader.List(ctx, &list, client.InNamespace(c.namespace)); err != nil {
		return nil, err
	}
	out := make([]LabSummary, 0, len(list.Items))
	for i := range list.Items {
		out = append(out, LabSummaryOf(&list.Items[i], locale, passed[list.Items[i].Name]))
	}
	slices.SortFunc(out, func(a, b LabSummary) int { return compareStrings(a.Title, b.Title) })
	return out, nil
}

func LabSummaryOf(t *labsv1alpha1.LabTemplate, locale string, passed bool) LabSummary {
	return LabSummary{
		Name:    t.Name,
		Title:   t.Spec.Title.In(locale),
		Summary: t.Spec.Summary.In(locale),
		Track:   t.Spec.Track,
		Minutes: max(t.Spec.DurationMinutes, 5),
		XP:      t.Spec.XP,
		Passed:  passed,
	}
}

// Lab returns a lab template, scripts included. Never send it to a client.
func (c *Catalog) Lab(ctx context.Context, name string) (*labsv1alpha1.LabTemplate, error) {
	var t labsv1alpha1.LabTemplate
	if err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: name}, &t); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

// Namespace is where content and lab templates live.
func (c *Catalog) Namespace() string { return c.namespace }
