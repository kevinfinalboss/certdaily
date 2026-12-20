package store

import (
	"context"
	"errors"
	"testing"
)

func TestCheckpoints(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")
	items := []ShiftItem{{"l1", "q1"}, {"l1", "q2"}, {"l2", "q1"}, {"l2", "q2"}, {"l2", "q3"}}

	run := func(correct int, date string) CheckpointResult {
		t.Helper()
		cp, err := s.CreateCheckpoint(ctx, "ana", "az-900", "m1", items)
		if err != nil {
			t.Fatal(err)
		}
		got, err := s.Checkpoint(ctx, cp.ID, "ana")
		if err != nil || len(got.Items) != len(items) || got.Track != "az-900" || got.Unit != "m1" {
			t.Fatalf("Checkpoint = %+v, %v", got, err)
		}
		if _, err := s.CompleteCheckpoint(ctx, cp.ID, "ana", 80, 50, on(date)); !errors.Is(err, ErrUnanswered) {
			t.Fatalf("completing before answering: %v", err)
		}
		for i, it := range items {
			if err := s.AnswerCheckpoint(ctx, cp.ID, "ana", it, i < correct); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.AnswerCheckpoint(ctx, cp.ID, "ana", items[0], true); !errors.Is(err, ErrAlreadyAnswered) {
			t.Fatalf("second answer: %v", err)
		}
		res, err := s.CompleteCheckpoint(ctx, cp.ID, "ana", 80, 50, on(date))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.CompleteCheckpoint(ctx, cp.ID, "ana", 80, 50, on(date)); !errors.Is(err, ErrAlreadyCompleted) {
			t.Fatalf("completing twice: %v", err)
		}
		if err := s.AnswerCheckpoint(ctx, cp.ID, "ana", items[0], true); !errors.Is(err, ErrAlreadyCompleted) {
			t.Fatalf("answering a completed checkpoint: %v", err)
		}
		return res
	}

	failed := run(3, "2027-03-01")
	if failed.Passed || failed.XP != 0 || failed.Correct != 3 || failed.Total != 5 || !failed.StreakExtended {
		t.Fatalf("3 of 5 = %+v", failed)
	}
	if passed, _ := s.PassedCheckpoints(ctx, "ana"); len(passed) != 0 {
		t.Fatalf("passed after a failure: %v", passed)
	}

	first := run(4, "2027-03-02")
	if !first.Passed || !first.FirstPass || first.XP != 50 || first.User.XP != 50 {
		t.Fatalf("4 of 5 = %+v", first)
	}
	again := run(5, "2027-03-03")
	if !again.Passed || again.FirstPass || again.XP != 0 {
		t.Fatalf("passing again = %+v", again)
	}

	passed, err := s.PassedCheckpoints(ctx, "ana")
	if err != nil || len(passed) != 1 || passed[UnitKey("az-900", "m1")].IsZero() {
		t.Fatalf("PassedCheckpoints = %v, %v", passed, err)
	}

	if _, err := s.Checkpoint(ctx, "00000000-0000-0000-0000-000000000000", "ana"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing checkpoint: %v", err)
	}
	recent, err := s.RecentCompletions(ctx, "ana", 10)
	if err != nil || len(recent) != 3 || recent[0].Kind != "checkpoint" || recent[0].Lesson != "az-900/m1" {
		t.Fatalf("RecentCompletions = %+v, %v", recent, err)
	}
}
