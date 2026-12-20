package catalog

import (
	"encoding/json"
	"strings"
	"testing"

	"k8s.io/utils/ptr"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

func examExercises() map[string]*contentv1alpha1.Exercise {
	opts := func(n ...string) []contentv1alpha1.LocalizedText {
		out := make([]contentv1alpha1.LocalizedText, len(n))
		for i, s := range n {
			out[i] = pt(s)
		}
		return out
	}
	return map[string]*contentv1alpha1.Exercise{
		"multi":  {ID: "m", Type: "multi", Prompt: pt("Escolha duas"), Options: opts("a", "b", "c", "d"), Answers: []int32{3, 1}},
		"yesno":  {ID: "y", Type: "yesno", Prompt: pt("Sim ou não"), Statements: opts("s1", "s2", "s3"), Truths: []bool{true, false, true}},
		"match":  {ID: "p", Type: "match", Prompt: pt("Associe"), Items: opts("VM", "Functions", "App Service"), Options: opts("IaaS", "PaaS", "Serverless"), Pairs: []int32{0, 2, 1}},
		"order":  {ID: "o", Type: "order", Prompt: pt("Ordene"), Items: opts("assinatura", "grupo de gerenciamento", "recurso", "grupo de recursos"), AnswerOrder: []int32{1, 0, 3, 2}},
		"select": {ID: "s", Type: "select", Prompt: pt("Complete"), Before: "Uma VM é", After: ".", Options: opts("IaaS", "SaaS"), Answer: ptr.To[int32](0)},
	}
}

func TestGradeExamTypes(t *testing.T) {
	ex := examExercises()
	cases := []struct {
		name string
		ex   string
		sub  Submission
		want bool
	}{
		{"multi in any order", "multi", Submission{Choices: []int32{1, 3}}, true},
		{"multi missing one", "multi", Submission{Choices: []int32{1}}, false},
		{"multi with an extra", "multi", Submission{Choices: []int32{1, 2, 3}}, false},
		{"yesno right", "yesno", Submission{Yes: []bool{true, false, true}}, true},
		{"yesno one wrong", "yesno", Submission{Yes: []bool{true, true, true}}, false},
		{"yesno incomplete", "yesno", Submission{Yes: []bool{true, false}}, false},
		{"match right", "match", Submission{Pairs: []int32{0, 2, 1}}, true},
		{"match swapped", "match", Submission{Pairs: []int32{0, 1, 2}}, false},
		{"order right", "order", Submission{Choices: []int32{1, 0, 3, 2}}, true},
		{"order wrong", "order", Submission{Choices: []int32{0, 1, 2, 3}}, false},
		{"select right", "select", Submission{Choice: ptr.To[int32](0)}, true},
		{"select wrong", "select", Submission{Choice: ptr.To[int32](1)}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got, _ := Grade(ex[c.ex], c.sub, "pt-BR"); got != c.want {
				t.Fatalf("Grade = %v, want %v", got, c.want)
			}
		})
	}
	if _, sol := Grade(ex["multi"], Submission{}, "pt-BR"); len(sol.Choices) != 2 || sol.Choices[0] != 1 {
		t.Fatalf("multi solution = %+v", sol)
	}
	if _, sol := Grade(ex["match"], Submission{}, "pt-BR"); len(sol.Pairs) != 3 {
		t.Fatalf("match solution = %+v", sol)
	}
}

func TestPublicExamTypesHideAnswers(t *testing.T) {
	for name, e := range examExercises() {
		pub := PublicExercise(e, "pt-BR")
		b, err := json.Marshal(pub)
		if err != nil {
			t.Fatal(err)
		}
		for _, leak := range []string{"answer", "truths", "pairs", "answerOrder", "true", "false"} {
			if strings.Contains(string(b), leak) {
				t.Fatalf("%s leaks %q: %s", name, leak, b)
			}
		}
	}
	pub := PublicExercise(examExercises()["multi"], "pt-BR")
	if pub.Choose != 2 || len(pub.Options) != 4 {
		t.Fatalf("multi = %+v", pub)
	}
	pub = PublicExercise(examExercises()["match"], "pt-BR")
	if len(pub.Items) != 3 || pub.Items[1] != "Functions" || len(pub.Options) != 3 {
		t.Fatalf("match = %+v", pub)
	}
	if pub = PublicExercise(examExercises()["yesno"], "pt-BR"); len(pub.Statements) != 3 {
		t.Fatalf("yesno = %+v", pub)
	}
}
