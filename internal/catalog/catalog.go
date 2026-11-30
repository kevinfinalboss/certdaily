// Package catalog serves learning content from the Track and Lesson resources
// in the cluster, stripping answers before anything reaches a learner.
package catalog

import (
	"context"
	"errors"
	"slices"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

var ErrNotFound = errors.New("not found")

const conditionReady = "Ready"

type Catalog struct {
	reader    client.Reader
	namespace string
}

func New(reader client.Reader, namespace string) *Catalog {
	return &Catalog{reader: reader, namespace: namespace}
}

type LessonSummary struct {
	Name          string `json:"name"`
	Title         string `json:"title"`
	ExerciseCount int    `json:"exerciseCount"`
	Completed     bool   `json:"completed"`
}

type Unit struct {
	ID          string          `json:"id"`
	Title       string          `json:"title"`
	Description string          `json:"description,omitempty"`
	Lessons     []LessonSummary `json:"lessons"`
}

type Track struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Level       string `json:"level"`
	Units       []Unit `json:"units"`
}

// Exercise is what a learner sees: no answers, no explanation.
type Exercise struct {
	ID      string   `json:"id"`
	Type    string   `json:"type"`
	Prompt  string   `json:"prompt"`
	Code    string   `json:"code,omitempty"`
	Before  string   `json:"before,omitempty"`
	After   string   `json:"after,omitempty"`
	Options []string `json:"options,omitempty"`
	Tokens  []string `json:"tokens,omitempty"`
	File    string   `json:"file,omitempty"`
	Lines   []string `json:"lines,omitempty"`
}

type Lesson struct {
	Name      string     `json:"name"`
	Title     string     `json:"title"`
	Track     string     `json:"track"`
	Unit      string     `json:"unit"`
	Exercises []Exercise `json:"exercises"`
}

// Tracks lists every ready track in the given locale. completed marks lessons the learner has finished.
func (c *Catalog) Tracks(ctx context.Context, locale string, completed map[string]bool) ([]Track, error) {
	var tracks contentv1alpha1.TrackList
	if err := c.reader.List(ctx, &tracks, client.InNamespace(c.namespace)); err != nil {
		return nil, err
	}
	var lessons contentv1alpha1.LessonList
	if err := c.reader.List(ctx, &lessons, client.InNamespace(c.namespace)); err != nil {
		return nil, err
	}
	byName := make(map[string]*contentv1alpha1.Lesson, len(lessons.Items))
	for i := range lessons.Items {
		byName[lessons.Items[i].Name] = &lessons.Items[i]
	}

	out := make([]Track, 0, len(tracks.Items))
	for i := range tracks.Items {
		t := &tracks.Items[i]
		if !apimeta.IsStatusConditionTrue(t.Status.Conditions, conditionReady) {
			continue
		}
		out = append(out, toTrack(t, locale, byName, completed))
	}
	slices.SortFunc(out, func(a, b Track) int { return compareStrings(a.Title, b.Title) })
	return out, nil
}

func toTrack(t *contentv1alpha1.Track, locale string, lessons map[string]*contentv1alpha1.Lesson, completed map[string]bool) Track {
	syllabus := make(map[string][]string, len(t.Status.Syllabus))
	for _, su := range t.Status.Syllabus {
		syllabus[su.ID] = su.Lessons
	}
	tr := Track{
		Name:        t.Name,
		Title:       t.Spec.Title.In(locale),
		Description: t.Spec.Description.In(locale),
		Level:       string(t.Spec.Level),
	}
	for _, u := range t.Spec.Units {
		unit := Unit{ID: u.ID, Title: u.Title.In(locale), Description: u.Description.In(locale), Lessons: []LessonSummary{}}
		for _, name := range syllabus[u.ID] {
			l, ok := lessons[name]
			if !ok {
				continue
			}
			unit.Lessons = append(unit.Lessons, LessonSummary{
				Name:          l.Name,
				Title:         l.Spec.Title.In(locale),
				ExerciseCount: len(l.Spec.Exercises),
				Completed:     completed[l.Name],
			})
		}
		tr.Units = append(tr.Units, unit)
	}
	return tr
}

// RawLesson returns the full lesson, answers included. Never send it to a client.
func (c *Catalog) RawLesson(ctx context.Context, name string) (*contentv1alpha1.Lesson, error) {
	var l contentv1alpha1.Lesson
	if err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: name}, &l); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !apimeta.IsStatusConditionTrue(l.Status.Conditions, conditionReady) {
		return nil, ErrNotFound
	}
	return &l, nil
}

// Public converts a lesson into what learners are allowed to see, in the given locale.
func Public(l *contentv1alpha1.Lesson, locale string) Lesson {
	out := Lesson{Name: l.Name, Title: l.Spec.Title.In(locale), Track: l.Spec.TrackRef.Name, Unit: l.Spec.Unit}
	for _, e := range l.Spec.Exercises {
		options := make([]string, 0, len(e.Options))
		for _, o := range e.Options {
			options = append(options, o.In(locale))
		}
		out.Exercises = append(out.Exercises, Exercise{
			ID: e.ID, Type: string(e.Type), Prompt: e.Prompt.In(locale), Code: e.Code,
			Before: e.Before, After: e.After, Options: options,
			Tokens: e.Tokens, File: e.File, Lines: e.Lines,
		})
	}
	return out
}

// ExerciseIDs lists the exercise ids of a lesson in order.
func ExerciseIDs(l *contentv1alpha1.Lesson) []string {
	ids := make([]string, len(l.Spec.Exercises))
	for i, e := range l.Spec.Exercises {
		ids[i] = e.ID
	}
	return ids
}

func compareStrings(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
