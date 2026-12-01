package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/doublekt-corporate/certdaily/internal/learning"
	"github.com/doublekt-corporate/certdaily/internal/store/storetest"
)

func open(t *testing.T) *Store {
	t.Helper()
	ctx := context.Background()
	s, err := Open(ctx, storetest.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return s
}

// newUser creates a user with an account named id.
func newUser(t *testing.T, s *Store, id string) {
	t.Helper()
	if _, err := s.pool.Exec(context.Background(),
		`INSERT INTO users (id, name, email) VALUES ($1, $1, $1 || '@example.com')`, id); err != nil {
		t.Fatal(err)
	}
}

func day(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

// on is the learner's day for a date in tests.
func on(date string) Day { d := day(date); return Day{Date: d, Start: d} }

// finish creates an attempt for lesson and completes it on today. Completions
// are stamped with now(), so the attempt is moved to noon of today.
func finish(t *testing.T, s *Store, user, lesson string, xp int, today time.Time) Completion {
	t.Helper()
	ctx := context.Background()
	a, err := s.CreateAttempt(ctx, user, lesson)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.CompleteAttempt(ctx, a.ID, user, xp, Day{Date: today, Start: today})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE lesson_attempts SET completed_at = $2 WHERE id::text = $1`, a.ID, today.Add(12*time.Hour)); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestMigrateIsIdempotent(t *testing.T) {
	s := open(t)
	if err := s.Migrate(context.Background()); err != nil {
		t.Fatalf("second migration run: %v", err)
	}
}

func TestUser(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")
	finish(t, s, "ana", "l1", 30, day("2026-11-02"))

	u, err := s.User(ctx, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if u.XP != 30 || u.Streak != 1 || u.Name != "ana" || u.Email != "ana@example.com" || u.Guest() {
		t.Fatalf("User: %+v", u)
	}
	if _, err := s.User(ctx, "nobody"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown user: got %v, want ErrNotFound", err)
	}
}

func TestAttemptBelongsToItsUser(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")
	newUser(t, s, "bia")
	a, err := s.CreateAttempt(ctx, "ana", "l1")
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.Attempt(ctx, a.ID, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if got.Lesson != "l1" || got.CompletedAt != nil {
		t.Fatalf("unexpected attempt: %+v", got)
	}
	for _, tc := range []struct{ id, user string }{
		{a.ID, "bia"},
		{"not-a-uuid", "ana"},
		{"00000000-0000-0000-0000-000000000000", "ana"},
	} {
		if _, err := s.Attempt(ctx, tc.id, tc.user); !errors.Is(err, ErrNotFound) {
			t.Errorf("Attempt(%q, %q): got %v, want ErrNotFound", tc.id, tc.user, err)
		}
	}
}

func TestAnswersKeepOrder(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")
	a, err := s.CreateAttempt(ctx, "ana", "l1")
	if err != nil {
		t.Fatal(err)
	}
	want := []learning.Answer{
		{ExerciseID: "e1", Correct: false},
		{ExerciseID: "e1", Correct: true},
		{ExerciseID: "e2", Correct: true},
	}
	for _, ans := range want {
		if err := s.AddAnswer(ctx, a.ID, ans.ExerciseID, ans.Correct); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Answers(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("got %d answers, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("answer %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestCompleteAttemptAwardsXPOnce(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")
	newUser(t, s, "bia")
	a, err := s.CreateAttempt(ctx, "ana", "l1")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.CompleteAttempt(ctx, a.ID, "bia", 40, on("2026-11-02")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("completing another user's attempt: got %v, want ErrNotFound", err)
	}

	c, err := s.CompleteAttempt(ctx, a.ID, "ana", 40, on("2026-11-02"))
	if err != nil {
		t.Fatal(err)
	}
	if c.User.XP != 40 || c.User.Streak != 1 || !c.StreakExtended {
		t.Fatalf("first completion: %+v", c)
	}

	if _, err := s.CompleteAttempt(ctx, a.ID, "ana", 40, on("2026-11-02")); !errors.Is(err, ErrAlreadyCompleted) {
		t.Fatalf("second completion: got %v, want ErrAlreadyCompleted", err)
	}
	u, err := s.User(ctx, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if u.XP != 40 {
		t.Fatalf("XP after repeated completion: got %d, want 40", u.XP)
	}
	bia, err := s.User(ctx, "bia")
	if err != nil {
		t.Fatal(err)
	}
	if bia.XP != 0 {
		t.Fatalf("other user got XP: %d", bia.XP)
	}

	done, err := s.CompletedLessons(ctx, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if !done["l1"] || len(done) != 1 {
		t.Fatalf("CompletedLessons: %v", done)
	}
}

func TestStreakAcrossDays(t *testing.T) {
	s := open(t)
	newUser(t, s, "ana")

	steps := []struct {
		today    string
		streak   int
		longest  int
		extended bool
	}{
		{"2026-11-02", 1, 1, true},
		{"2026-11-02", 1, 1, false}, // same day does not extend
		{"2026-11-03", 2, 2, true},
		{"2026-11-04", 3, 3, true},
		{"2026-11-06", 1, 3, true}, // a missed day resets, longest is kept
		{"2026-11-07", 2, 3, true},
	}
	var xp int64
	for i, st := range steps {
		c := finish(t, s, "ana", fmt.Sprintf("l%d", i), 10, day(st.today))
		xp += 10
		if c.User.Streak != st.streak || c.User.LongestStreak != st.longest || c.StreakExtended != st.extended {
			t.Fatalf("step %d (%s): got streak=%d longest=%d extended=%v, want %d %d %v",
				i, st.today, c.User.Streak, c.User.LongestStreak, c.StreakExtended, st.streak, st.longest, st.extended)
		}
		if c.User.XP != xp {
			t.Fatalf("step %d: XP %d, want %d", i, c.User.XP, xp)
		}
		if c.User.LastActiveDate == nil || !c.User.LastActiveDate.Equal(day(st.today)) {
			t.Fatalf("step %d: last active %v", i, c.User.LastActiveDate)
		}
	}

	u, err := s.User(context.Background(), "ana")
	if err != nil {
		t.Fatal(err)
	}
	if u.Streak != 2 || u.LongestStreak != 3 || !u.LastActiveDate.Equal(day("2026-11-07")) {
		t.Fatalf("stored user: %+v", u)
	}
}

func TestCompleteLabAwardsOncePerSession(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")

	c, recorded, err := s.CompleteLab(ctx, "ana", "ls-1", "scale", 50, on("2026-11-02"))
	if err != nil {
		t.Fatal(err)
	}
	if !recorded || c.XP != 50 || c.Reward != learning.RewardFirst || c.User.XP != 50 || c.User.Streak != 1 || !c.StreakExtended {
		t.Fatalf("first record: recorded=%v %+v", recorded, c)
	}
	at(t, s, "scale", day("2026-11-02").Add(12*time.Hour))

	_, recorded, err = s.CompleteLab(ctx, "ana", "ls-1", "scale", 50, on("2026-11-02"))
	if err != nil {
		t.Fatal(err)
	}
	if recorded {
		t.Fatal("the same session was recorded twice")
	}

	// Passing the lab again on a later day is a review: a fifth of the XP.
	c, recorded, err = s.CompleteLab(ctx, "ana", "ls-2", "scale", 50, on("2026-11-03"))
	if err != nil {
		t.Fatal(err)
	}
	if !recorded || c.XP != 10 || c.Reward != learning.RewardReview || c.User.XP != 60 || c.User.Streak != 2 {
		t.Fatalf("second session: recorded=%v %+v", recorded, c)
	}

	// Again the same day: practice, no XP.
	c, recorded, err = s.CompleteLab(ctx, "ana", "ls-3", "scale", 50, on("2026-11-03"))
	if err != nil {
		t.Fatal(err)
	}
	if !recorded || c.XP != 0 || c.Reward != learning.RewardPractice || c.User.XP != 60 {
		t.Fatalf("third session: recorded=%v %+v", recorded, c)
	}

	passed, err := s.PassedLabs(ctx, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if !passed["scale"] || len(passed) != 1 {
		t.Fatalf("PassedLabs: %v", passed)
	}
}

// at moves every completion of item to t, since completions are stamped with now().
func at(t *testing.T, s *Store, item string, when time.Time) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, `UPDATE lesson_attempts SET completed_at = $2 WHERE lesson = $1 AND completed_at IS NOT NULL`, item, when); err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `UPDATE lab_completions SET completed_at = $2 WHERE lab = $1`, item, when); err != nil {
		t.Fatal(err)
	}
}

func TestStatsUseLocalDays(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	newUser(t, s, "ana")
	newUser(t, s, "bia")

	// 01:30 UTC on Nov 3 is still Nov 2 in São Paulo (UTC-3).
	finish(t, s, "ana", "late", 20, day("2026-11-02"))
	at(t, s, "late", time.Date(2026, 11, 3, 1, 30, 0, 0, time.UTC))
	finish(t, s, "ana", "morning", 30, day("2026-11-03"))
	at(t, s, "morning", time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC))
	if _, _, err := s.CompleteLab(ctx, "ana", "ls-1", "lab", 50, on("2026-11-03")); err != nil {
		t.Fatal(err)
	}
	at(t, s, "lab", time.Date(2026, 11, 3, 15, 0, 0, 0, time.UTC))
	finish(t, s, "bia", "old", 500, day("2026-10-01"))
	at(t, s, "old", time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC))
	finish(t, s, "bia", "recent", 60, day("2026-11-03"))
	at(t, s, "recent", time.Date(2026, 11, 3, 13, 0, 0, 0, time.UTC))

	since := time.Date(2026, 11, 1, 0, 0, 0, 0, sp)
	days, err := s.XPByDay(ctx, "ana", since, sp)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 2 ||
		!days[0].Day.Equal(day("2026-11-02")) || days[0].XP != 20 ||
		!days[1].Day.Equal(day("2026-11-03")) || days[1].XP != 80 {
		t.Fatalf("XPByDay: %+v", days)
	}

	startOfNov3 := time.Date(2026, 11, 3, 0, 0, 0, 0, sp)
	lessons, err := s.LessonsCompletedSince(ctx, "ana", startOfNov3)
	if err != nil {
		t.Fatal(err)
	}
	labs, err := s.LabsCompletedSince(ctx, "ana", startOfNov3)
	if err != nil {
		t.Fatal(err)
	}
	if lessons != 1 || labs != 1 {
		t.Fatalf("completed since Nov 3: lessons=%d labs=%d, want 1 and 1", lessons, labs)
	}

	recent, err := s.RecentCompletions(ctx, "ana", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(recent) != 2 || recent[0].Lesson != "lab" || recent[0].Kind != "lab" || recent[1].Lesson != "morning" || recent[1].Kind != "lesson" {
		t.Fatalf("RecentCompletions: %+v", recent)
	}

	// The October lesson is outside the week, so bia only has 60 XP.
	board, err := s.Leaderboard(ctx, since, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []LeaderboardEntry{{"ana", "ana", 100}, {"bia", "bia", 60}}
	if len(board) != len(want) || board[0] != want[0] || board[1] != want[1] {
		t.Fatalf("Leaderboard: %+v, want %+v", board, want)
	}
}

func TestConceptReads(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	newUser(t, s, "ana")
	newUser(t, s, "bia")

	for range 2 {
		if err := s.MarkConceptRead(ctx, "ana", "k8s-pod"); err != nil {
			t.Fatal(err)
		}
	}
	read, err := s.ReadConcepts(ctx, "ana")
	if err != nil {
		t.Fatal(err)
	}
	if len(read) != 1 || !read["k8s-pod"] {
		t.Fatalf("ana read: %v", read)
	}
	if read, _ := s.ReadConcepts(ctx, "bia"); len(read) != 0 {
		t.Fatalf("bia read: %v", read)
	}
}

func TestRepeatedLessonsEarnLess(t *testing.T) {
	s := open(t)
	newUser(t, s, "ana")
	newUser(t, s, "bia")

	steps := []struct {
		user, today string
		xp          int
		reward      learning.Reward
	}{
		{"ana", "2026-11-02", 30, learning.RewardFirst},
		{"ana", "2026-11-02", 0, learning.RewardPractice},
		{"ana", "2026-11-03", 6, learning.RewardReview},
		{"ana", "2026-11-03", 0, learning.RewardPractice},
		{"bia", "2026-11-03", 30, learning.RewardFirst}, // another learner is unaffected
	}
	for i, st := range steps {
		c := finish(t, s, st.user, "l1", 30, day(st.today))
		if c.XP != st.xp || c.Reward != st.reward {
			t.Fatalf("step %d: got %d %s, want %d %s", i, c.XP, c.Reward, st.xp, st.reward)
		}
	}
	u, err := s.User(context.Background(), "ana")
	if err != nil {
		t.Fatal(err)
	}
	if u.XP != 36 || u.Streak != 2 {
		t.Fatalf("ana: %+v", u)
	}

	// The XP stored on each attempt feeds the stats and leaderboard.
	board, err := s.Leaderboard(context.Background(), day("2026-11-01"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(board) != 2 || board[0] != (LeaderboardEntry{"ana", "ana", 36}) {
		t.Fatalf("leaderboard: %+v", board)
	}
}
