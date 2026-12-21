package catalog

import (
	"math/rand/v2"
	"slices"

	"github.com/doublekt-corporate/certdaily/internal/learning"
)

// ExamQuestion is a question drawn for a practice exam.
type ExamQuestion struct {
	Unit string
	PoolItem
}

// Draw picks up to n questions of the pool, split among the units by weight
// and shuffled. Questions asked fewer times before, as asked says, go first,
// so a new exam repeats questions only when it runs out of new ones.
func (p ExamPool) Draw(n int, asked func(PoolItem) int) []ExamQuestion {
	weights, sizes := make([]int, len(p.Units)), make([]int, len(p.Units))
	for i, u := range p.Units {
		weights[i], sizes[i] = u.Weight, len(u.Items)
	}
	var out []ExamQuestion
	for i, share := range learning.SplitQuestions(n, weights, sizes) {
		items := slices.Clone(p.Units[i].Items)
		rand.Shuffle(len(items), func(a, b int) { items[a], items[b] = items[b], items[a] })
		slices.SortStableFunc(items, func(a, b PoolItem) int { return asked(a) - asked(b) })
		for _, it := range items[:share] {
			out = append(out, ExamQuestion{Unit: p.Units[i].ID, PoolItem: it})
		}
	}
	rand.Shuffle(len(out), func(a, b int) { out[a], out[b] = out[b], out[a] })
	return out
}

// Size is how many questions the pool holds.
func (p ExamPool) Size() int {
	n := 0
	for _, u := range p.Units {
		n += len(u.Items)
	}
	return n
}
