package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/doublekt-corporate/certdaily/internal/learning"
)

// finishWith completes an attempt of lesson with the given answers on today.
func finishWith(t *testing.T, s *Store, user, lesson string, today time.Time, answers ...learning.Answer) {
	t.Helper()
	ctx := context.Background()
	a, err := s.CreateAttempt(ctx, user, lesson)
	if err != nil {
		t.Fatal(err)
	}
	for _, ans := range answers {
		if err := s.AddAnswer(ctx, a.ID, ans.ExerciseID, ans.Correct); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.CompleteAttempt(ctx, a.ID, user, 30, Day{Date: today, Start: today}); err != nil {
		t.Fatal(err)
	}
}

// dueKeys lists the exercises due for ana on today.
func dueKeys(t *testing.T, s *Store, today time.Time) map[string]bool {
	t.Helper()
	items, err := s.DueReviews(context.Background(), "ana", today, 50)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, it := range items {
		out[ItemKey(it.Lesson, it.ExerciseID)] = true
	}
	return out
}

func TestCompletingALessonSchedulesItsExercises(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")
	finishWith(t, s, "ana", "l1", day("2026-11-02"),
		learning.Answer{ExerciseID: "easy", Correct: true},
		learning.Answer{ExerciseID: "hard", Correct: false},
		learning.Answer{ExerciseID: "hard", Correct: true},
	)

	if got := dueKeys(t, s, day("2026-11-02")); len(got) != 0 {
		t.Fatalf("due the same day: %v", got)
	}
	// Missed first: back tomorrow. Right first time: in three days.
	if got := dueKeys(t, s, day("2026-11-03")); len(got) != 1 || !got["l1:hard"] {
		t.Fatalf("due on day 1: %v", got)
	}
	if got := dueKeys(t, s, day("2026-11-05")); len(got) != 2 {
		t.Fatalf("due on day 3: %v", got)
	}

	due, next, err := s.ReviewQueue(ctx, "ana", day("2026-11-02"))
	if err != nil {
		t.Fatal(err)
	}
	if due != 0 || next == nil || !next.Equal(day("2026-11-03")) {
		t.Fatalf("queue: due=%d next=%v", due, next)
	}

	// Doing the lesson again does not reset the schedule.
	finishWith(t, s, "ana", "l1", day("2026-11-02"), learning.Answer{ExerciseID: "easy", Correct: false})
	if got := dueKeys(t, s, day("2026-11-04")); got["l1:easy"] {
		t.Fatalf("repeat reset the schedule: %v", got)
	}
}

func TestShiftReschedulesOnTheFirstAnswer(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")
	newUser(t, s, "bia")
	finishWith(t, s, "ana", "l1", day("2026-11-01"),
		learning.Answer{ExerciseID: "a", Correct: false}, learning.Answer{ExerciseID: "a", Correct: true},
		learning.Answer{ExerciseID: "b", Correct: false}, learning.Answer{ExerciseID: "b", Correct: true},
	)
	today := day("2026-11-02")
	a, b := ShiftItem{"l1", "a"}, ShiftItem{"l1", "b"}

	sh, err := s.CreateShift(ctx, "ana", []ShiftItem{a, b})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Shift(ctx, sh.ID, "bia"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another user's shift: %v", err)
	}
	got, err := s.Shift(ctx, sh.ID, "ana")
	if err != nil || len(got.Items) != 2 || got.Items[0] != a {
		t.Fatalf("shift: %+v %v", got, err)
	}

	// a: right the first time (1 -> 3 days). b: wrong first (1 day, one lapse), then right.
	for _, step := range []struct {
		item    ShiftItem
		correct bool
	}{{a, true}, {b, false}, {b, true}, {a, false}} {
		if err := s.AnswerShift(ctx, sh.ID, "ana", step.item, step.correct, "", today); err != nil {
			t.Fatal(err)
		}
	}
	if got := dueKeys(t, s, day("2026-11-03")); len(got) != 1 || !got["l1:b"] {
		t.Fatalf("due tomorrow: %v", got)
	}
	if got := dueKeys(t, s, day("2026-11-05")); len(got) != 2 {
		t.Fatalf("due in three days: %v", got)
	}

	answers, err := s.ShiftAnswers(ctx, sh.ID)
	if err != nil || len(answers) != 4 || answers[1] != (learning.Answer{ExerciseID: "l1:b", Correct: false}) {
		t.Fatalf("answers: %+v %v", answers, err)
	}
}

func TestOneShiftADayPays(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")
	item := []ShiftItem{{"l1", "a"}}

	run := func(date string) Completion {
		t.Helper()
		sh, err := s.CreateShift(ctx, "ana", item)
		if err != nil {
			t.Fatal(err)
		}
		c, err := s.CompleteShift(ctx, sh.ID, "ana", 20, on(date))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.CompleteShift(ctx, sh.ID, "ana", 20, on(date)); !errors.Is(err, ErrAlreadyCompleted) {
			t.Fatalf("completed twice: %v", err)
		}
		if err := s.AnswerShift(ctx, sh.ID, "ana", item[0], true, "", day(date)); !errors.Is(err, ErrAlreadyCompleted) {
			t.Fatalf("answered a closed shift: %v", err)
		}
		// Completions are stamped with now(); move this one to noon of its day.
		if _, err := s.pool.Exec(ctx, `UPDATE review_shifts SET completed_at = $2 WHERE id::text = $1`, sh.ID, day(date).Add(12*time.Hour)); err != nil {
			t.Fatal(err)
		}
		return c
	}

	if c := run("2026-11-02"); c.XP != 20 || c.User.Streak != 1 {
		t.Fatalf("first shift: %+v", c)
	}
	if c := run("2026-11-02"); c.XP != 0 || c.Reward != learning.RewardPractice || c.User.XP != 20 {
		t.Fatalf("second shift the same day: %+v", c)
	}
	if c := run("2026-11-03"); c.XP != 20 || c.User.XP != 40 || c.User.Streak != 2 {
		t.Fatalf("next day: %+v", c)
	}

	done, err := s.ShiftDoneToday(ctx, "ana", day("2026-11-03"))
	if err != nil || !done {
		t.Fatalf("done today: %v %v", done, err)
	}
	board, err := s.Leaderboard(ctx, day("2026-11-01"), 10)
	if err != nil || len(board) != 1 || board[0].XP != 40 {
		t.Fatalf("shift XP missing from the leaderboard: %+v %v", board, err)
	}
	recent, err := s.RecentCompletions(ctx, "ana", 1)
	if err != nil || len(recent) != 1 || recent[0].Kind != "review" {
		t.Fatalf("recent: %+v %v", recent, err)
	}
}

func TestShiftSchedulesFlashcardsByRecall(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "bia")
	// Three cards learned wrong first, so each starts at 1 day.
	finishWith(t, s, "bia", "deck", day("2026-11-01"),
		learning.Answer{ExerciseID: "hard", Correct: false}, learning.Answer{ExerciseID: "hard", Correct: true},
		learning.Answer{ExerciseID: "good", Correct: false}, learning.Answer{ExerciseID: "good", Correct: true},
		learning.Answer{ExerciseID: "easy", Correct: false}, learning.Answer{ExerciseID: "easy", Correct: true},
	)
	hard, good, easy := ShiftItem{"deck", "hard"}, ShiftItem{"deck", "good"}, ShiftItem{"deck", "easy"}
	sh, err := s.CreateShift(ctx, "bia", []ShiftItem{hard, good, easy})
	if err != nil {
		t.Fatal(err)
	}
	today := day("2026-11-02")
	for item, recall := range map[ShiftItem]learning.Recall{hard: learning.RecallHard, good: learning.RecallGood, easy: learning.RecallEasy} {
		if err := s.AnswerShift(ctx, sh.ID, "bia", item, true, recall, today); err != nil {
			t.Fatal(err)
		}
	}
	// hard keeps 1 day, good moves to 3, easy to 7.
	for date, want := range map[string]int{"2026-11-03": 1, "2026-11-05": 2, "2026-11-09": 3} {
		due, err := s.DueReviews(ctx, "bia", day(date), 10)
		if err != nil || len(due) != want {
			t.Fatalf("due on %s: %v %v, want %d", date, due, err, want)
		}
	}
}
