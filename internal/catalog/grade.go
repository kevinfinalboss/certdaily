package catalog

import (
	"slices"
	"strings"
	"unicode"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/learning"
)

// Submission is a learner's answer. Choice is used by choice, fill, select
// and bug exercises; Choices by multi (the picked options) and order (the item
// indexes in the learner's order); Pairs by match (an option per item); Yes by
// yesno (an answer per statement); Tokens by build; Text by command; Recall by
// flashcards (card).
type Submission struct {
	Choice  *int32          `json:"choice,omitempty"`
	Choices []int32         `json:"choices,omitempty"`
	Pairs   []int32         `json:"pairs,omitempty"`
	Yes     []bool          `json:"yes,omitempty"`
	Tokens  []string        `json:"tokens,omitempty"`
	Text    string          `json:"text,omitempty"`
	Recall  learning.Recall `json:"recall,omitempty"`
}

// Solution is revealed after grading so the learner can see the right answer.
type Solution struct {
	Choice      *int32   `json:"choice,omitempty"`
	Choices     []int32  `json:"choices,omitempty"`
	Pairs       []int32  `json:"pairs,omitempty"`
	Yes         []bool   `json:"yes,omitempty"`
	Tokens      []string `json:"tokens,omitempty"`
	Command     string   `json:"command,omitempty"`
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

// Answerable reports whether a submission has what the exercise needs to be
// graded. Only flashcards are checked: a card needs one of the four ratings.
func Answerable(e *contentv1alpha1.Exercise, s Submission) bool {
	return e.Type != contentv1alpha1.ExerciseCard || s.Recall.Valid()
}

// Grade checks a submission against an exercise. The explanation is returned in locale.
func Grade(e *contentv1alpha1.Exercise, s Submission, locale string) (bool, Solution) {
	sol := Solution{Explanation: e.Explanation.In(locale)}
	switch e.Type {
	case contentv1alpha1.ExerciseMulti:
		sol.Choices = slices.Sorted(slices.Values(e.Answers))
		return slices.Equal(slices.Sorted(slices.Values(s.Choices)), sol.Choices), sol
	case contentv1alpha1.ExerciseYesNo:
		sol.Yes = e.Truths
		return slices.Equal(s.Yes, e.Truths), sol
	case contentv1alpha1.ExerciseMatch:
		sol.Pairs = e.Pairs
		return slices.Equal(s.Pairs, e.Pairs), sol
	case contentv1alpha1.ExerciseOrder:
		sol.Choices = e.AnswerOrder
		return slices.Equal(s.Choices, e.AnswerOrder), sol
	case contentv1alpha1.ExerciseCard:
		// The learner grades a flashcard: it counts as right when they remembered it.
		return s.Recall.Remembered(), sol
	case contentv1alpha1.ExerciseBuild:
		sol.Tokens = e.AnswerTokens
		return slices.Equal(s.Tokens, e.AnswerTokens), sol
	case contentv1alpha1.ExerciseCommand:
		if len(e.Accept) > 0 {
			sol.Command = e.Accept[0]
		}
		typed := Words(s.Text)
		if len(typed) == 0 {
			return false, sol
		}
		for _, a := range e.Accept {
			if slices.Equal(typed, Words(a)) {
				return true, sol
			}
		}
		return false, sol
	default:
		sol.Choice = e.Answer
		return s.Choice != nil && e.Answer != nil && *s.Choice == *e.Answer, sol
	}
}

// maxCommand caps what Words reads from a learner's answer.
const maxCommand = 1000

// literal marks a $ or ` that the shell would not expand, so that
// `echo '$HOME'` and `echo "$HOME"` give different words. The input cannot
// hold it: Words drops NUL bytes first.
const literal = '\x00'

// writeLiteral writes r, marking it when it would otherwise expand.
func writeLiteral(b *strings.Builder, r rune) {
	if r == '$' || r == '`' {
		b.WriteRune(literal)
	}
	b.WriteRune(r)
}

// Words splits a command into words like a shell does, so that extra spaces
// and the choice of quotes do not change the result: `grep -r "a b" .` and
// `grep  -r 'a b' .` both give [grep -r a b .]. A leading "$ " prompt is
// dropped, since people copy it from docs. Backslash escapes a character
// outside single quotes. Quoting still matters where the shell cares: a $ in
// single quotes or after a backslash is kept apart from one that expands.
func Words(cmd string) []string {
	if len(cmd) > maxCommand {
		cmd = cmd[:maxCommand]
	}
	cmd = strings.ReplaceAll(cmd, string(literal), "")
	cmd = strings.TrimSpace(cmd)
	cmd = strings.TrimPrefix(cmd, "$ ")
	var words []string
	var cur strings.Builder
	inWord := false
	var quote rune
	escaped := false
	for _, r := range cmd {
		switch {
		case escaped:
			writeLiteral(&cur, r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped, inWord = true, true
		case quote == '\'':
			if r == quote {
				quote = 0
			} else {
				writeLiteral(&cur, r)
			}
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case unicode.IsSpace(r):
			if inWord {
				words = append(words, cur.String())
				cur.Reset()
				inWord = false
			}
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words
}

// Score grades an answer in a practice exam, where each right part of an
// answer is worth one point, as Microsoft says of its exams: each right option
// of a multi exercise, each statement of a yesno and each item of a match.
// Other exercises are worth one point, all or nothing. Picking more options
// than asked earns nothing, so picking every option is never worth it.
func Score(e *contentv1alpha1.Exercise, s Submission, locale string) (points, maxPoints int, sol Solution) {
	correct, sol := Grade(e, s, locale)
	switch e.Type {
	case contentv1alpha1.ExerciseMulti:
		if len(s.Choices) > len(e.Answers) {
			return 0, len(e.Answers), sol
		}
		for _, c := range slices.Compact(slices.Sorted(slices.Values(s.Choices))) {
			if slices.Contains(e.Answers, c) {
				points++
			}
		}
		return points, len(e.Answers), sol
	case contentv1alpha1.ExerciseYesNo:
		return countEqual(s.Yes, e.Truths), len(e.Truths), sol
	case contentv1alpha1.ExerciseMatch:
		return countEqual(s.Pairs, e.Pairs), len(e.Pairs), sol
	}
	if correct {
		return 1, 1, sol
	}
	return 0, 1, sol
}

func countEqual[T comparable](got, want []T) int {
	n := 0
	for i := range min(len(got), len(want)) {
		if got[i] == want[i] {
			n++
		}
	}
	return n
}
