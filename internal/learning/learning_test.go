package learning

import (
	"slices"
	"testing"
	"time"
)

func TestScoreLesson(t *testing.T) {
	ok := func(id string) Answer { return Answer{ExerciseID: id, Correct: true} }
	bad := func(id string) Answer { return Answer{ExerciseID: id} }

	tests := []struct {
		name    string
		answers []Answer
		want    Score
	}{
		{
			name:    "perfect run gets both bonuses",
			answers: []Answer{ok("a"), ok("b"), ok("c")},
			want:    Score{Base: 30, PerfectBonus: 10, ComboBonus: 5, Total: 45, Attempts: 3, MaxCombo: 3, Accuracy: 100},
		},
		{
			name:    "a mistake drops the perfect bonus and resets the combo",
			answers: []Answer{ok("a"), bad("b"), ok("b"), ok("c")},
			want:    Score{Base: 30, Total: 30, Attempts: 4, Mistakes: 1, MaxCombo: 2, Accuracy: 75},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ScoreLesson(3, tt.answers); got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestFinished(t *testing.T) {
	ids := []string{"a", "b"}
	if Finished(ids, []Answer{{"a", true}, {"b", false}}) {
		t.Fatal("lesson with an unsolved exercise reported as finished")
	}
	if !Finished(ids, []Answer{{"a", true}, {"b", false}, {"b", true}}) {
		t.Fatal("lesson with every exercise solved reported as unfinished")
	}
}

func TestStreak(t *testing.T) {
	day := func(d int) *time.Time { v := time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC); return &v }
	today := *day(29)

	cases := []struct {
		name         string
		current      int
		last         *time.Time
		wantStreak   int
		wantExtended bool
		wantShown    int
	}{
		{"first lesson ever", 0, nil, 1, true, 0},
		{"second lesson today", 4, day(29), 4, false, 4},
		{"practiced yesterday", 4, day(28), 5, true, 4},
		{"missed a day", 4, day(27), 1, true, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, ext := NextStreak(c.current, c.last, today)
			if s != c.wantStreak || ext != c.wantExtended {
				t.Fatalf("NextStreak = (%d, %v), want (%d, %v)", s, ext, c.wantStreak, c.wantExtended)
			}
			if got := CurrentStreak(c.current, c.last, today); got != c.wantShown {
				t.Fatalf("CurrentStreak = %d, want %d", got, c.wantShown)
			}
		})
	}
}

func TestDayUsesLocation(t *testing.T) {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Skip("timezone data unavailable")
	}
	late := time.Date(2026, 11, 30, 1, 30, 0, 0, time.UTC)
	if got := Day(late, sp); got.Day() != 29 {
		t.Fatalf("01:30 UTC should still be the 29th in São Paulo, got %v", got)
	}
}

func TestWeekStart(t *testing.T) {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Skip("timezone data unavailable")
	}
	cases := map[string]time.Time{
		"sunday night belongs to the week that started on monday": time.Date(2026, 11, 29, 23, 0, 0, 0, sp),
		"monday morning starts a new week":                        time.Date(2026, 11, 30, 0, 30, 0, 0, sp),
	}
	want := map[string]time.Time{
		"sunday night belongs to the week that started on monday": time.Date(2026, 11, 23, 0, 0, 0, 0, sp),
		"monday morning starts a new week":                        time.Date(2026, 11, 30, 0, 0, 0, 0, sp),
	}
	for name, at := range cases {
		t.Run(name, func(t *testing.T) {
			if got := WeekStart(at, sp); !got.Equal(want[name]) {
				t.Fatalf("WeekStart(%v) = %v, want %v", at, got, want[name])
			}
		})
	}
}

func TestRepeatsEarnLess(t *testing.T) {
	for _, tc := range []struct {
		h      History
		reward Reward
		xp     int
	}{
		{History{}, RewardFirst, 50},
		{History{Before: true}, RewardReview, 10},
		{History{Before: true, Today: true}, RewardPractice, 0},
	} {
		r := RewardFor(tc.h)
		if r != tc.reward || XPFor(50, r) != tc.xp {
			t.Errorf("%+v: got %s %d, want %s %d", tc.h, r, XPFor(50, r), tc.reward, tc.xp)
		}
	}
	// A review never rounds down to nothing.
	if got := XPFor(3, RewardReview); got != 1 {
		t.Errorf("review of 3 XP: got %d, want 1", got)
	}
	if got := XPFor(33, RewardReview); got != 7 {
		t.Errorf("review of 33 XP: got %d, want 7 (rounded)", got)
	}
}

func TestReviewIntervals(t *testing.T) {
	steps := []int{1, 3, 7, 14, 30, 60, 60}
	cur := 0
	for _, want := range steps {
		cur = NextInterval(cur)
		if cur != want {
			t.Fatalf("got %d, want %d", cur, want)
		}
	}
	if FirstInterval(true) != 3 || FirstInterval(false) != 1 {
		t.Fatal("first intervals")
	}
}

func TestRecallInterval(t *testing.T) {
	cases := []struct {
		current int
		recall  Recall
		want    int
	}{
		{3, RecallHard, 3},
		{0, RecallHard, 1},
		{3, RecallGood, 7},
		{3, RecallEasy, 14},
		{60, RecallEasy, 60},
	}
	for _, c := range cases {
		if got := RecallInterval(c.current, c.recall); got != c.want {
			t.Errorf("RecallInterval(%d, %s) = %d, want %d", c.current, c.recall, got, c.want)
		}
	}
	if Recall("").Valid() || !RecallAgain.Valid() || RecallAgain.Remembered() || !RecallHard.Remembered() {
		t.Fatal("Valid or Remembered is wrong")
	}
}

func TestSplitQuestions(t *testing.T) {
	for _, tc := range []struct {
		n              int
		weights, sizes []int
		want           []int
	}{
		{10, []int{50, 50}, []int{99, 99}, []int{5, 5}},
		{10, []int{50, 50}, []int{2, 99}, []int{2, 8}},
		{10, []int{50, 50}, []int{2, 3}, []int{2, 3}},
		{4, []int{75, 25}, []int{9, 9}, []int{3, 1}},
		{5, []int{0, 100}, []int{9, 3}, []int{2, 3}},
	} {
		if got := SplitQuestions(tc.n, tc.weights, tc.sizes); !slices.Equal(got, tc.want) {
			t.Errorf("SplitQuestions(%d, %v, %v) = %v, want %v", tc.n, tc.weights, tc.sizes, got, tc.want)
		}
	}
}

func TestExamScore(t *testing.T) {
	if got := ExamScore(7, 10); got != ExamPassScore {
		t.Errorf("7 of 10 = %d", got)
	}
	if got := ExamScore(0, 0); got != 0 {
		t.Errorf("no points = %d", got)
	}
}
