package catalog

import (
	"encoding/json"
	"slices"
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

func TestWords(t *testing.T) {
	for in, want := range map[string][]string{
		`grep -r "a b" .`:        {"grep", "-r", "a b", "."},
		`  grep   -r 'a b'  . `:  {"grep", "-r", "a b", "."},
		`$ ls -la`:               {"ls", "-la"},
		`echo it\'s`:             {"echo", "it's"},
		`echo ''`:                {"echo", ""},
		`kubectl get po -o=json`: {"kubectl", "get", "po", "-o=json"},
		``:                       nil,
		`   `:                    nil,
	} {
		if got := Words(in); !slices.Equal(got, want) {
			t.Errorf("Words(%q) = %q, want %q", in, got, want)
		}
	}
}

// Quotes that change what the shell does must still tell answers apart.
func TestWordsKeepsExpansion(t *testing.T) {
	same := func(a, b string) bool { return slices.Equal(Words(a), Words(b)) }
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{`echo "$HOME"`, `echo $HOME`, true},
		{`echo '$HOME'`, `echo \$HOME`, true},
		{`echo '$HOME'`, `echo "$HOME"`, false},
		{`echo '$(date)'`, `echo "$(date)"`, false},
		{`grep 'a b' f`, `grep "a b" f`, true},
		{"echo \x00$HOME", `echo '$HOME'`, false},
	} {
		if got := same(c.a, c.b); got != c.want {
			t.Errorf("same(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestGradeCommand(t *testing.T) {
	e := &contentv1alpha1.Exercise{
		Type:   contentv1alpha1.ExerciseCommand,
		Accept: []string{"git log --oneline -n 5", "git log -n 5 --oneline", "git log --oneline -5"},
	}
	for typed, want := range map[string]bool{
		"git log --oneline -n 5":           true,
		"git  log -n 5  --oneline ":        true,
		"$ git log --oneline -5":           true,
		"git log --oneline":                false,
		"":                                 false,
		"git log --oneline -n 5; rm -rf /": false,
	} {
		ok, sol := Grade(e, Submission{Text: typed}, "en")
		if ok != want || sol.Command != "git log --oneline -n 5" {
			t.Errorf("Grade(%q) = %v %q, want %v", typed, ok, sol.Command, want)
		}
	}
}
