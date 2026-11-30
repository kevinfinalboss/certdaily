package catalog

import (
	"slices"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
)

// Submission is a learner's answer. Choice is used by choice, fill and bug
// exercises; Tokens by build exercises.
type Submission struct {
	Choice *int32   `json:"choice,omitempty"`
	Tokens []string `json:"tokens,omitempty"`
}

// Solution is revealed after grading so the learner can see the right answer.
type Solution struct {
	Choice      *int32   `json:"choice,omitempty"`
	Tokens      []string `json:"tokens,omitempty"`
	Explanation string   `json:"explanation,omitempty"`
}

// FindExercise returns the exercise with the given id.
func FindExercise(l *contentv1alpha1.Lesson, id string) (*contentv1alpha1.Exercise, bool) {
	for i := range l.Spec.Exercises {
		if l.Spec.Exercises[i].ID == id {
			return &l.Spec.Exercises[i], true
		}
	}
	return nil, false
}

// Grade checks a submission against an exercise. The explanation is returned in locale.
func Grade(e *contentv1alpha1.Exercise, s Submission, locale string) (bool, Solution) {
	sol := Solution{Explanation: e.Explanation.In(locale)}
	switch e.Type {
	case contentv1alpha1.ExerciseBuild:
		sol.Tokens = e.AnswerTokens
		return slices.Equal(s.Tokens, e.AnswerTokens), sol
	default:
		sol.Choice = e.Answer
		return s.Choice != nil && e.Answer != nil && *s.Choice == *e.Answer, sol
	}
}
