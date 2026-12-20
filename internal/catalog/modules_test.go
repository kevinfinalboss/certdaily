package catalog

import (
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/learning"
)

func pt(s string) contentv1alpha1.LocalizedText { return contentv1alpha1.LocalizedText{"pt-BR": s} }

func choiceEx(id string) contentv1alpha1.Exercise {
	return contentv1alpha1.Exercise{ID: id, Type: "choice", Prompt: pt(id), Options: []contentv1alpha1.LocalizedText{pt("a"), pt("b")}, Answer: ptr.To[int32](0)}
}

func cardEx(id string) contentv1alpha1.Exercise {
	return contentv1alpha1.Exercise{ID: id, Type: "card", Prompt: pt(id), Back: pt("verso " + id)}
}

// certTrack is a certification with two modules: m1 has a lesson with two
// questions and a deck of flashcards, m2 only a deck.
func certTrack() (*contentv1alpha1.Track, map[string]*contentv1alpha1.Lesson) {
	t := &contentv1alpha1.Track{
		ObjectMeta: metav1.ObjectMeta{Name: "az-900"},
		Spec: contentv1alpha1.TrackSpec{
			Title:         pt("AZ-900"),
			Certification: &contentv1alpha1.Certification{Code: "AZ-900", Issuer: "Microsoft"},
			Units:         []contentv1alpha1.Unit{{ID: "m1", Title: pt("Nuvem"), Weight: 40}, {ID: "m2", Title: pt("Azure"), Weight: 60}},
		},
		Status: contentv1alpha1.TrackStatus{Syllabus: []contentv1alpha1.SyllabusUnit{
			{ID: "m1", Lessons: []string{"l1", "deck1"}},
			{ID: "m2", Lessons: []string{"deck2"}},
		}},
	}
	lesson := func(name string, ex ...contentv1alpha1.Exercise) *contentv1alpha1.Lesson {
		return &contentv1alpha1.Lesson{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: contentv1alpha1.LessonSpec{Title: pt(name), Exercises: ex}}
	}
	return t, map[string]*contentv1alpha1.Lesson{
		"l1":    lesson("l1", choiceEx("q1"), choiceEx("q2")),
		"deck1": lesson("deck1", cardEx("c1")),
		"deck2": lesson("deck2", cardEx("c2")),
	}
}

func TestModulesUnlockInOrder(t *testing.T) {
	track, lessons := certTrack()
	passedAt := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name       string
		completed  map[string]bool
		passed     map[string]time.Time
		m1Ready    bool
		m2Locked   bool
		wantEarned bool
	}{
		{"nothing done", nil, nil, false, true, false},
		{"lessons done, checkpoint pending", map[string]bool{"l1": true, "deck1": true}, nil, true, true, false},
		{"module 1 passed", map[string]bool{"l1": true, "deck1": true}, map[string]time.Time{"az-900/m1": passedAt}, true, false, false},
		{"every module done", map[string]bool{"l1": true, "deck1": true, "deck2": true}, map[string]time.Time{"az-900/m1": passedAt}, true, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tr := toTrack(track, "pt-BR", lessons, Progress{CompletedLessons: c.completed, PassedCheckpoints: c.passed})
			m1, m2 := tr.Units[0], tr.Units[1]
			if m1.Locked {
				t.Fatal("the first module is locked")
			}
			if m1.Weight != 40 || m2.Weight != 60 {
				t.Fatalf("weights = %d, %d", m1.Weight, m2.Weight)
			}
			if m1.Checkpoint == nil || m1.Checkpoint.Size != 2 || m1.Checkpoint.PassPercent != learning.CheckpointPassPercent {
				t.Fatalf("checkpoint of m1 = %+v", m1.Checkpoint)
			}
			if m1.Checkpoint.Ready != c.m1Ready {
				t.Fatalf("m1 ready = %v, want %v", m1.Checkpoint.Ready, c.m1Ready)
			}
			if m2.Checkpoint != nil {
				t.Fatal("a module with only flashcards has a checkpoint")
			}
			if m2.Locked != c.m2Locked {
				t.Fatalf("m2 locked = %v, want %v", m2.Locked, c.m2Locked)
			}
			if got := tr.Certification.EarnedAt != nil; got != c.wantEarned {
				t.Fatalf("earned = %v, want %v", got, c.wantEarned)
			}
			if c.wantEarned && !tr.Certification.EarnedAt.Equal(passedAt) {
				t.Fatalf("earned at %v, want %v", tr.Certification.EarnedAt, passedAt)
			}
		})
	}
}

func TestRegularTracksHaveNoModules(t *testing.T) {
	track, lessons := certTrack()
	track.Spec.Certification = nil
	tr := toTrack(track, "pt-BR", lessons, Progress{})
	if tr.Certification != nil || tr.Units[1].Locked || tr.Units[0].Checkpoint != nil || tr.Units[0].Weight != 0 {
		t.Fatalf("a regular track got module fields: %+v", tr)
	}
}

func TestCheckpointPoolLeavesOutFlashcards(t *testing.T) {
	_, lessons := certTrack()
	pool := CheckpointPool([]string{"l1", "deck1", "missing"}, lessons)
	want := []PoolItem{{"l1", "q1"}, {"l1", "q2"}}
	if len(pool) != len(want) || pool[0] != want[0] || pool[1] != want[1] {
		t.Fatalf("pool = %v, want %v", pool, want)
	}
}

func TestFlashcards(t *testing.T) {
	ex := cardEx("c1")
	if pub := PublicExercise(&ex, "en"); pub.Back != "verso c1" || pub.Prompt != "c1" {
		t.Fatalf("public card = %+v", pub)
	}
	for recall, want := range map[learning.Recall]bool{"again": false, "hard": true, "good": true, "easy": true} {
		if got, _ := Grade(&ex, Submission{Recall: recall}, "pt-BR"); got != want {
			t.Fatalf("Grade(%s) = %v, want %v", recall, got, want)
		}
	}
	if Answerable(&ex, Submission{}) || Answerable(&ex, Submission{Recall: "maybe"}) {
		t.Fatal("a card without a valid rating is answerable")
	}
	choice := choiceEx("q1")
	if !Answerable(&choice, Submission{}) {
		t.Fatal("only cards need a rating")
	}
}
