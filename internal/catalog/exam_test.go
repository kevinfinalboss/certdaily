package catalog

import (
	"fmt"
	"testing"

	"github.com/doublekt-corporate/certdaily/internal/learning"
)

func TestScore(t *testing.T) {
	ex := examExercises()
	zero, one := int32(0), int32(1)
	for name, tc := range map[string]struct {
		sub       Submission
		kind      string
		want, max int
	}{
		"both right":        {Submission{Choices: []int32{1, 3}}, "multi", 2, 2},
		"one of two":        {Submission{Choices: []int32{1, 0}}, "multi", 1, 2},
		"same option twice": {Submission{Choices: []int32{1, 1}}, "multi", 1, 2},
		"every option":      {Submission{Choices: []int32{0, 1, 2, 3}}, "multi", 0, 2},
		"two statements":    {Submission{Yes: []bool{true, true, true}}, "yesno", 2, 3},
		"no answer":         {Submission{}, "yesno", 0, 3},
		"one pair":          {Submission{Pairs: []int32{0, 0, 0}}, "match", 1, 3},
		"wrong order":       {Submission{Choices: []int32{0, 1, 3, 2}}, "order", 0, 1},
		"select right":      {Submission{Choice: &zero}, "select", 1, 1},
		"select wrong":      {Submission{Choice: &one}, "select", 0, 1},
	} {
		if got, maxPoints, _ := Score(ex[tc.kind], tc.sub, "pt-BR"); got != tc.want || maxPoints != tc.max {
			t.Errorf("%s: %d/%d, want %d/%d", name, got, maxPoints, tc.want, tc.max)
		}
	}
}

func TestDraw(t *testing.T) {
	var p ExamPool
	for u, weight := range []int{28, 39, 33} {
		unit := ExamUnit{ID: fmt.Sprint(u), Weight: weight}
		for q := range 100 {
			unit.Items = append(unit.Items, PoolItem{Lesson: unit.ID, ExerciseID: fmt.Sprint(q)})
		}
		p.Units = append(p.Units, unit)
	}
	asked := map[PoolItem]int{}
	for round := range 5 {
		per := map[string]int{}
		for _, q := range p.Draw(learning.ExamQuestions, func(it PoolItem) int { return asked[it] }) {
			if asked[q.PoolItem]++; asked[q.PoolItem] > 1 {
				t.Fatalf("round %d repeats %v before running out of new questions", round, q)
			}
			per[q.Unit]++
		}
		if per["0"] < 13 || per["0"] > 15 || per["1"] < 19 || per["1"] > 21 || per["2"] < 16 || per["2"] > 17 {
			t.Fatalf("questions per module = %v", per)
		}
	}
}
