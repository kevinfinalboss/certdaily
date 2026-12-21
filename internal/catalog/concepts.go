package catalog

import (
	"cmp"
	"context"
	"errors"
	"slices"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
)

// Link points to another piece of content by name.
type Link struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

// ConceptSummary is a concept as shown in listings.
type ConceptSummary struct {
	Name           string `json:"name"`
	Title          string `json:"title"`
	Summary        string `json:"summary"`
	ReadingMinutes int32  `json:"readingMinutes"`
	Read           bool   `json:"read"`
}

// Concept is the full reading with what to read and practice next.
type Concept struct {
	ConceptSummary
	Body    string           `json:"body"`
	Track   Link             `json:"track"`
	Unit    Link             `json:"unit"`
	Related []ConceptSummary `json:"related"`
	Lessons []LessonSummary  `json:"lessons"`
	Labs    []LabSummary     `json:"labs"`
}

func (c *Catalog) readyConcepts(ctx context.Context) ([]contentv1alpha1.Concept, error) {
	var list contentv1alpha1.ConceptList
	if err := c.reader.List(ctx, &list, client.InNamespace(c.namespace)); err != nil {
		return nil, err
	}
	ready := slices.DeleteFunc(list.Items, func(x contentv1alpha1.Concept) bool {
		return !apimeta.IsStatusConditionTrue(x.Status.Conditions, conditionReady)
	})
	slices.SortStableFunc(ready, func(a, b contentv1alpha1.Concept) int {
		return cmp.Or(cmp.Compare(a.Spec.Order, b.Spec.Order), cmp.Compare(a.Name, b.Name))
	})
	return ready, nil
}

func conceptSummary(x *contentv1alpha1.Concept, locale string, read bool) ConceptSummary {
	return ConceptSummary{
		Name:           x.Name,
		Title:          x.Spec.Title.In(locale),
		Summary:        x.Spec.Summary.In(locale),
		ReadingMinutes: x.Spec.ReadingMinutes,
		Read:           read,
	}
}

// placeConcepts adds each ready concept of the track to its unit, in order.
func placeConcepts(t *Track, concepts []contentv1alpha1.Concept, locale string, read map[string]bool) {
	for i := range concepts {
		x := &concepts[i]
		if x.Spec.TrackRef.Name != t.Name {
			continue
		}
		for u := range t.Units {
			if t.Units[u].ID == x.Spec.Unit {
				t.Units[u].Concepts = append(t.Units[u].Concepts, conceptSummary(x, locale, read[x.Name]))
			}
		}
	}
}

// placeLabs adds the labs of the track to their unit, or to the track when
// they name no unit or one the track does not have.
func placeLabs(t *Track, labs []labsv1alpha1.LabTemplate, locale string, passed map[string]bool) {
	slices.SortFunc(labs, func(a, b labsv1alpha1.LabTemplate) int { return cmp.Compare(a.Name, b.Name) })
	for i := range labs {
		l := &labs[i]
		if l.Spec.Track != t.Name {
			continue
		}
		summary := LabSummaryOf(l, locale, passed[l.Name])
		placed := false
		for u := range t.Units {
			if t.Units[u].ID == l.Spec.Unit {
				t.Units[u].Labs = append(t.Units[u].Labs, summary)
				placed = true
			}
		}
		if !placed {
			t.Labs = append(t.Labs, summary)
		}
	}
}

// ConceptLinks resolves concept names into links in the given locale.
// Concepts that do not exist or are not ready are left out.
func (c *Catalog) ConceptLinks(ctx context.Context, names []string, locale string) ([]Link, error) {
	out := []Link{}
	for _, name := range names {
		x, err := c.rawConcept(ctx, name)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, Link{Name: x.Name, Title: x.Spec.Title.In(locale)})
	}
	return out, nil
}

func (c *Catalog) rawConcept(ctx context.Context, name string) (*contentv1alpha1.Concept, error) {
	var x contentv1alpha1.Concept
	if err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: name}, &x); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !apimeta.IsStatusConditionTrue(x.Status.Conditions, conditionReady) {
		return nil, ErrNotFound
	}
	return &x, nil
}

// Concept returns a ready concept with its related concepts and the lessons
// and labs that practice it.
func (c *Catalog) Concept(ctx context.Context, name, locale string, p Progress) (*Concept, error) {
	x, err := c.rawConcept(ctx, name)
	if err != nil {
		return nil, err
	}
	out := &Concept{
		ConceptSummary: conceptSummary(x, locale, p.ReadConcepts[x.Name]),
		Body:           x.Spec.Body.In(locale),
		Track:          Link{Name: x.Spec.TrackRef.Name, Title: x.Spec.TrackRef.Name},
		Unit:           Link{Name: x.Spec.Unit, Title: x.Spec.Unit},
		Related:        []ConceptSummary{},
		Lessons:        []LessonSummary{},
		Labs:           []LabSummary{},
	}

	var track contentv1alpha1.Track
	if err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: x.Spec.TrackRef.Name}, &track); err == nil {
		out.Track.Title = track.Spec.Title.In(locale)
		for _, u := range track.Spec.Units {
			if u.ID == x.Spec.Unit {
				out.Unit.Title = u.Title.In(locale)
			}
		}
	} else if !apierrors.IsNotFound(err) {
		return nil, err
	}

	for _, r := range x.Spec.Related {
		rel, err := c.rawConcept(ctx, r)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out.Related = append(out.Related, conceptSummary(rel, locale, p.ReadConcepts[rel.Name]))
	}

	var lessons contentv1alpha1.LessonList
	if err := c.reader.List(ctx, &lessons, client.InNamespace(c.namespace)); err != nil {
		return nil, err
	}
	slices.SortFunc(lessons.Items, func(a, b contentv1alpha1.Lesson) int {
		return cmp.Or(cmp.Compare(a.Spec.TrackRef.Name, b.Spec.TrackRef.Name), cmp.Compare(a.Spec.Order, b.Spec.Order), cmp.Compare(a.Name, b.Name))
	})
	for i := range lessons.Items {
		l := &lessons.Items[i]
		if l.Spec.Bank || !slices.Contains(l.Spec.Concepts, x.Name) || !apimeta.IsStatusConditionTrue(l.Status.Conditions, conditionReady) {
			continue
		}
		out.Lessons = append(out.Lessons, LessonSummary{
			Name: l.Name, Title: l.Spec.Title.In(locale), ExerciseCount: len(l.Spec.Exercises), Completed: p.CompletedLessons[l.Name],
		})
	}

	var labs labsv1alpha1.LabTemplateList
	if err := c.reader.List(ctx, &labs, client.InNamespace(c.namespace)); err != nil {
		return nil, err
	}
	slices.SortFunc(labs.Items, func(a, b labsv1alpha1.LabTemplate) int { return cmp.Compare(a.Name, b.Name) })
	for i := range labs.Items {
		if slices.Contains(labs.Items[i].Spec.Concepts, x.Name) {
			out.Labs = append(out.Labs, LabSummaryOf(&labs.Items[i], locale, p.PassedLabs[labs.Items[i].Name]))
		}
	}
	return out, nil
}
