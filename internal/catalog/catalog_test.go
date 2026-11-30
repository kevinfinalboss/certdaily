package catalog

import (
	"encoding/json"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

func sampleLesson() *contentv1alpha1.Lesson {
	return &contentv1alpha1.Lesson{
		ObjectMeta: metav1.ObjectMeta{Name: "primeiros-comandos"},
		Spec: contentv1alpha1.LessonSpec{
			TrackRef: contentv1alpha1.TrackReference{Name: "docker"},
			Unit:     "fundamentos",
			Title:    contentv1alpha1.LocalizedText{"en": "First commands", "pt-BR": "Primeiros comandos"},
			Exercises: []contentv1alpha1.Exercise{
				{
					ID:          "ps",
					Type:        "choice",
					Prompt:      contentv1alpha1.LocalizedText{"en": "Lists containers?", "pt-BR": "Lista containers?"},
					Options:     []contentv1alpha1.LocalizedText{{"en": "docker ps"}, {"en": "None", "pt-BR": "Nenhum"}},
					Answer:      ptr.To[int32](0),
					Explanation: contentv1alpha1.LocalizedText{"en": "SECRET-EXPLANATION"},
				},
				{ID: "build", Type: "build", Prompt: contentv1alpha1.LocalizedText{"en": "Build"}, Tokens: []string{".", "build", "docker"}, AnswerTokens: []string{"docker", "build", "."}},
			},
		},
	}
}

func TestPublicHidesAnswers(t *testing.T) {
	b, err := json.Marshal(Public(sampleLesson(), "en"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, leak := range []string{"answer", "SECRET-EXPLANATION", "explanation"} {
		if strings.Contains(s, leak) {
			t.Fatalf("public lesson leaks %q: %s", leak, s)
		}
	}
}

func TestGrade(t *testing.T) {
	l := sampleLesson()
	choice, _ := FindExercise(l, "ps")
	build, _ := FindExercise(l, "build")

	cases := []struct {
		name string
		ex   *contentv1alpha1.Exercise
		sub  Submission
		want bool
	}{
		{"right option", choice, Submission{Choice: ptr.To[int32](0)}, true},
		{"wrong option", choice, Submission{Choice: ptr.To[int32](1)}, false},
		{"no option", choice, Submission{}, false},
		{"tokens in order", build, Submission{Tokens: []string{"docker", "build", "."}}, true},
		{"tokens out of order", build, Submission{Tokens: []string{"docker", ".", "build"}}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, sol := Grade(c.ex, c.sub, "en")
			if got != c.want {
				t.Fatalf("Grade = %v, want %v", got, c.want)
			}
			if sol.Choice == nil && sol.Tokens == nil {
				t.Fatal("solution is empty")
			}
		})
	}
}

func TestPublicLocalizes(t *testing.T) {
	cases := map[string]struct{ title, option0, option1 string }{
		"pt-BR": {"Primeiros comandos", "docker ps", "Nenhum"},
		"pt":    {"Primeiros comandos", "docker ps", "Nenhum"},
		"en":    {"First commands", "docker ps", "None"},
		"fr":    {"First commands", "docker ps", "None"},
	}
	for locale, want := range cases {
		t.Run(locale, func(t *testing.T) {
			l := Public(sampleLesson(), locale)
			got := []string{l.Title, l.Exercises[0].Options[0], l.Exercises[0].Options[1]}
			if got[0] != want.title || got[1] != want.option0 || got[2] != want.option1 {
				t.Fatalf("got %v, want %+v", got, want)
			}
		})
	}
}
