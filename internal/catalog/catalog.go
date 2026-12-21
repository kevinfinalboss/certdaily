// Package catalog serves learning content from the Track and Lesson resources
// in the cluster, stripping answers before anything reaches a learner.
package catalog

import (
	"context"
	"errors"
	"slices"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/learning"
)

var ErrNotFound = errors.New("not found")

const conditionReady = "Ready"

// Catalog reads content through a cache that shares its objects: treat
// everything it lists or gets as read-only.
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

// Unit holds, in reading order, the concepts to read, the lessons to practice
// and the labs to apply them.
type Unit struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	Description string           `json:"description,omitempty"`
	Concepts    []ConceptSummary `json:"concepts"`
	Lessons     []LessonSummary  `json:"lessons"`
	Labs        []LabSummary     `json:"labs"`
	// Weight, Locked and Checkpoint are only set in a certification track.
	Weight int `json:"weight,omitempty"`
	// Locked is true while an earlier module is not complete.
	Locked     bool        `json:"locked,omitempty"`
	Checkpoint *Checkpoint `json:"checkpoint,omitempty"`
}

// Checkpoint is the state of the round that closes a module.
type Checkpoint struct {
	// Ready is true once every lesson of the module is done.
	Ready    bool       `json:"ready"`
	Passed   bool       `json:"passed"`
	PassedAt *time.Time `json:"passedAt,omitempty"`
	// Size is how many exercises the checkpoint asks.
	Size        int `json:"size"`
	PassPercent int `json:"passPercent"`
}

// Certification describes the exam a certification track prepares for.
type Certification struct {
	Code         string `json:"code"`
	Issuer       string `json:"issuer"`
	GuideURL     string `json:"guideUrl,omitempty"`
	GuideVersion string `json:"guideVersion,omitempty"`
	// EarnedAt is set once every module is complete.
	EarnedAt *time.Time `json:"earnedAt,omitempty"`
}

type Track struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Level       string `json:"level"`
	Units       []Unit `json:"units"`
	// Labs of the track that are not placed in a unit.
	Labs []LabSummary `json:"labs"`
	// Certification is set when the track prepares for an exam.
	Certification *Certification `json:"certification,omitempty"`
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
	// Choose is how many options a multi exercise wants picked.
	Choose int `json:"choose,omitempty"`
	// Statements to answer yes or no to (yesno).
	Statements []string `json:"statements,omitempty"`
	// Items to match (match) or to put in order (order).
	Items  []string `json:"items,omitempty"`
	Tokens []string `json:"tokens,omitempty"`
	File   string   `json:"file,omitempty"`
	Lines  []string `json:"lines,omitempty"`
	// Back is the answer side of a flashcard. It is not secret: the learner
	// flips the card and grades their own recall.
	Back string `json:"back,omitempty"`
	// Manual names the Concept learners can open while answering.
	Manual string `json:"manual,omitempty"`
	// Source is the title of the lesson the exercise comes from, set in review shifts.
	Source string `json:"source,omitempty"`
}

type Lesson struct {
	Name      string     `json:"name"`
	Title     string     `json:"title"`
	Track     string     `json:"track"`
	Unit      string     `json:"unit"`
	Concepts  []Link     `json:"concepts"`
	Exercises []Exercise `json:"exercises"`
}

// Progress is what a learner has done, used to mark items in listings.
type Progress struct {
	CompletedLessons map[string]bool
	PassedLabs       map[string]bool
	ReadConcepts     map[string]bool
	// PassedCheckpoints maps a unit, as "<track>/<unit>", to when its checkpoint was first passed.
	PassedCheckpoints map[string]time.Time
}

// Tracks lists every ready track in the given locale, with each unit's
// concepts, lessons and labs marked with the learner's progress.
func (c *Catalog) Tracks(ctx context.Context, locale string, p Progress) ([]Track, error) {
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
	concepts, err := c.readyConcepts(ctx)
	if err != nil {
		return nil, err
	}
	var labs labsv1alpha1.LabTemplateList
	if err := c.reader.List(ctx, &labs, client.InNamespace(c.namespace)); err != nil {
		return nil, err
	}

	out := make([]Track, 0, len(tracks.Items))
	for i := range tracks.Items {
		t := &tracks.Items[i]
		if !apimeta.IsStatusConditionTrue(t.Status.Conditions, conditionReady) {
			continue
		}
		tr := toTrack(t, locale, byName, p)
		placeConcepts(&tr, concepts, locale, p.ReadConcepts)
		placeLabs(&tr, labs.Items, locale, p.PassedLabs)
		out = append(out, tr)
	}
	slices.SortFunc(out, func(a, b Track) int { return compareStrings(a.Title, b.Title) })
	return out, nil
}

func toTrack(t *contentv1alpha1.Track, locale string, lessons map[string]*contentv1alpha1.Lesson, p Progress) Track {
	syllabus := make(map[string][]string, len(t.Status.Syllabus))
	for _, su := range t.Status.Syllabus {
		syllabus[su.ID] = su.Lessons
	}
	tr := Track{
		Name:        t.Name,
		Title:       t.Spec.Title.In(locale),
		Description: t.Spec.Description.In(locale),
		Level:       string(t.Spec.Level),
		Labs:        []LabSummary{},
	}
	for _, u := range t.Spec.Units {
		unit := Unit{
			ID: u.ID, Title: u.Title.In(locale), Description: u.Description.In(locale),
			Concepts: []ConceptSummary{}, Lessons: []LessonSummary{}, Labs: []LabSummary{},
		}
		for _, name := range syllabus[u.ID] {
			l, ok := lessons[name]
			if !ok || l.Spec.Bank {
				continue
			}
			unit.Lessons = append(unit.Lessons, LessonSummary{
				Name:          l.Name,
				Title:         l.Spec.Title.In(locale),
				ExerciseCount: len(l.Spec.Exercises),
				Completed:     p.CompletedLessons[l.Name],
			})
		}
		tr.Units = append(tr.Units, unit)
	}
	if c := t.Spec.Certification; c != nil {
		tr.Certification = &Certification{Code: c.Code, Issuer: c.Issuer, GuideURL: c.GuideURL, GuideVersion: c.GuideVersion}
		placeModules(&tr, t, syllabus, lessons, p.PassedCheckpoints)
	}
	return tr
}

// placeModules sets the weight, lock and checkpoint of every unit of a
// certification track. Modules are taken in order: a module is complete when
// its lessons are done and its checkpoint is passed, and the next one stays
// locked until then. A module with nothing to ask in a checkpoint (only
// flashcards) is complete with its lessons. The certification is earned when
// every module is complete.
func placeModules(tr *Track, t *contentv1alpha1.Track, syllabus map[string][]string, lessons map[string]*contentv1alpha1.Lesson, passed map[string]time.Time) {
	locked := false
	var earned time.Time
	for i, u := range t.Spec.Units {
		unit := &tr.Units[i]
		unit.Weight = int(u.Weight)
		unit.Locked = locked
		lessonsDone := len(unit.Lessons) > 0
		for _, l := range unit.Lessons {
			lessonsDone = lessonsDone && l.Completed
		}
		complete := lessonsDone
		if size := len(CheckpointPool(syllabus[u.ID], lessons)); size > 0 {
			cp := &Checkpoint{
				Ready:       lessonsDone && !locked,
				Size:        min(size, learning.CheckpointSize),
				PassPercent: learning.CheckpointPassPercent,
			}
			if at, ok := passed[UnitKey(t.Name, u.ID)]; ok {
				cp.Passed, cp.PassedAt = true, &at
				earned = later(earned, at)
			}
			unit.Checkpoint = cp
			complete = lessonsDone && cp.Passed
		}
		locked = locked || !complete
	}
	if !locked && !earned.IsZero() {
		tr.Certification.EarnedAt = &earned
	}
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// UnitKey identifies a unit of a track, as the store does.
func UnitKey(track, unit string) string { return track + "/" + unit }

// PoolItem is an exercise a checkpoint can ask.
type PoolItem struct {
	Lesson     string
	ExerciseID string
}

// CheckpointPool lists, in syllabus order, the exercises of a unit's lessons
// that a checkpoint can ask: every exercise graded by the server, which leaves
// out flashcards. Question banks are left out too: they are for practice exams.
func CheckpointPool(lessonNames []string, lessons map[string]*contentv1alpha1.Lesson) []PoolItem {
	return pool(lessonNames, lessons, false, nil)
}

// pool lists the graded exercises of the lessons, of the given types when there
// are any, with those of question banks when banks is set.
func pool(lessonNames []string, lessons map[string]*contentv1alpha1.Lesson, banks bool, types []contentv1alpha1.ExerciseType) []PoolItem {
	var out []PoolItem
	for _, name := range lessonNames {
		l, ok := lessons[name]
		if !ok || (l.Spec.Bank && !banks) {
			continue
		}
		for _, e := range l.Spec.Exercises {
			if e.Type != contentv1alpha1.ExerciseCard && (len(types) == 0 || slices.Contains(types, e.Type)) {
				out = append(out, PoolItem{Lesson: name, ExerciseID: e.ID})
			}
		}
	}
	return out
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
	out := Lesson{Name: l.Name, Title: l.Spec.Title.In(locale), Track: l.Spec.TrackRef.Name, Unit: l.Spec.Unit, Concepts: []Link{}}
	for i := range l.Spec.Exercises {
		out.Exercises = append(out.Exercises, PublicExercise(&l.Spec.Exercises[i], locale))
	}
	return out
}

// PublicExercise converts an exercise into what learners may see: no answer, no explanation.
func PublicExercise(e *contentv1alpha1.Exercise, locale string) Exercise {
	options := make([]string, 0, len(e.Options))
	for _, o := range e.Options {
		options = append(options, o.In(locale))
	}
	return Exercise{
		ID: e.ID, Type: string(e.Type), Prompt: e.Prompt.In(locale), Code: e.Code,
		Before: e.Before, After: e.After, Options: options, Choose: len(e.Answers),
		Statements: localize(e.Statements, locale), Items: localize(e.Items, locale),
		Tokens: e.Tokens, File: e.File, Lines: e.Lines, Back: e.Back.In(locale), Manual: e.Manual,
	}
}

func localize(texts []contentv1alpha1.LocalizedText, locale string) []string {
	if len(texts) == 0 {
		return nil
	}
	out := make([]string, len(texts))
	for i, t := range texts {
		out[i] = t.In(locale)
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

// Module is a unit of a certification track as the learner sees it now, with
// the exercises its checkpoint can ask.
type Module struct {
	Track Track
	Unit  Unit
	Pool  []PoolItem
}

// Module returns a unit of a certification track with the learner's progress.
// It returns ErrNotFound when the track is not a certification or has no such unit.
func (c *Catalog) Module(ctx context.Context, track, unit, locale string, p Progress) (Module, error) {
	tracks, err := c.Tracks(ctx, locale, p)
	if err != nil {
		return Module{}, err
	}
	for _, t := range tracks {
		if t.Name != track || t.Certification == nil {
			continue
		}
		for _, u := range t.Units {
			if u.ID != unit {
				continue
			}
			var raw contentv1alpha1.Track
			if err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: track}, &raw); err != nil {
				return Module{}, err
			}
			var names []string
			for _, su := range raw.Status.Syllabus {
				if su.ID == unit {
					names = su.Lessons
				}
			}
			lessons := map[string]*contentv1alpha1.Lesson{}
			for _, n := range names {
				if l, err := c.RawLesson(ctx, n); err == nil {
					lessons[n] = l
				}
			}
			return Module{Track: t, Unit: u, Pool: CheckpointPool(names, lessons)}, nil
		}
	}
	return Module{}, ErrNotFound
}

// ExamPool is what a practice exam of a certification track can ask: for each
// unit, in the track's order, its weight and every graded exercise of its
// lessons and question banks.
type ExamPool struct {
	Track  Track
	Format ExamFormat
	Units  []ExamUnit
}

// ExamFormat is the size, duration, passing score and scoring of a practice exam.
type ExamFormat struct {
	Questions int
	Minutes   int
	PassScore int
	// Types the exam draws; empty for every type but card.
	Types []contentv1alpha1.ExerciseType
	// AllOrNothing gives no partial points.
	AllOrNothing bool
}

func examFormat(t *contentv1alpha1.Track) ExamFormat {
	if c := t.Spec.Certification; c != nil && c.Exam != nil {
		return ExamFormat{
			Questions: int(c.Exam.Questions), Minutes: int(c.Exam.Minutes), PassScore: int(c.Exam.PassScore),
			Types: c.Exam.ExerciseTypes, AllOrNothing: c.Exam.AllOrNothing,
		}
	}
	return ExamFormat{Questions: learning.ExamQuestions, Minutes: learning.ExamMinutes, PassScore: learning.ExamPassScore}
}

// ExamFormat returns the practice exam format of a track. A track that no
// longer exists gets the default, so its exams can still be graded.
func (c *Catalog) ExamFormat(ctx context.Context, track string) (ExamFormat, error) {
	var t contentv1alpha1.Track
	err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: track}, &t)
	if client.IgnoreNotFound(err) != nil {
		return ExamFormat{}, err
	}
	return examFormat(&t), nil
}

type ExamUnit struct {
	ID     string
	Weight int
	Items  []PoolItem
}

// ExamPool returns the exercises a practice exam of track can ask. It returns
// ErrNotFound when the track is not a certification.
func (c *Catalog) ExamPool(ctx context.Context, track, locale string, p Progress) (ExamPool, error) {
	tracks, err := c.Tracks(ctx, locale, p)
	if err != nil {
		return ExamPool{}, err
	}
	i := slices.IndexFunc(tracks, func(t Track) bool { return t.Name == track && t.Certification != nil })
	if i < 0 {
		return ExamPool{}, ErrNotFound
	}
	var raw contentv1alpha1.Track
	if err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: track}, &raw); err != nil {
		return ExamPool{}, err
	}
	var all contentv1alpha1.LessonList
	if err := c.reader.List(ctx, &all, client.InNamespace(c.namespace)); err != nil {
		return ExamPool{}, err
	}
	lessons := map[string]*contentv1alpha1.Lesson{}
	for k := range all.Items {
		if l := &all.Items[k]; apimeta.IsStatusConditionTrue(l.Status.Conditions, conditionReady) {
			lessons[l.Name] = l
		}
	}
	syllabus := map[string][]string{}
	for _, su := range raw.Status.Syllabus {
		syllabus[su.ID] = su.Lessons
	}
	out := ExamPool{Track: tracks[i], Format: examFormat(&raw)}
	for _, u := range raw.Spec.Units {
		out.Units = append(out.Units, ExamUnit{ID: u.ID, Weight: int(u.Weight), Items: pool(syllabus[u.ID], lessons, true, out.Format.Types)})
	}
	return out, nil
}

// LessonModule returns the module a lesson belongs to when its track is a
// certification. ok is false for lessons of other tracks.
func (c *Catalog) LessonModule(ctx context.Context, l *contentv1alpha1.Lesson, locale string, p Progress) (Unit, bool, error) {
	m, err := c.Module(ctx, l.Spec.TrackRef.Name, l.Spec.Unit, locale, p)
	if errors.Is(err, ErrNotFound) {
		return Unit{}, false, nil
	}
	return m.Unit, err == nil, err
}

// TrackTitle returns the title of a track in locale, or its name when it no longer exists.
func (c *Catalog) TrackTitle(ctx context.Context, track, locale string) string {
	var t contentv1alpha1.Track
	if err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: track}, &t); err != nil {
		return track
	}
	return t.Spec.Title.In(locale)
}

// UnitOrder returns the position of each unit of a track, by id.
func (c *Catalog) UnitOrder(ctx context.Context, track string) map[string]int {
	var t contentv1alpha1.Track
	if err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: track}, &t); err != nil {
		return nil
	}
	order := make(map[string]int, len(t.Spec.Units))
	for i, u := range t.Spec.Units {
		order[u.ID] = i
	}
	return order
}

// UnitTitle returns the title of a unit in locale, or its id when the track or
// unit no longer exists.
func (c *Catalog) UnitTitle(ctx context.Context, track, unit, locale string) string {
	var t contentv1alpha1.Track
	if err := c.reader.Get(ctx, client.ObjectKey{Namespace: c.namespace, Name: track}, &t); err != nil {
		return unit
	}
	for _, u := range t.Spec.Units {
		if u.ID == unit {
			return u.Title.In(locale)
		}
	}
	return unit
}
