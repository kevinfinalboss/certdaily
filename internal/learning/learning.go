// Package learning holds the rules for scoring lessons and keeping streaks.
package learning

import "time"

const (
	XPPerExercise   = 10
	XPPerfectBonus  = 10
	XPComboBonus    = 5
	ComboBonusFloor = 3
)

// Answer is one graded submission, in the order it was made.
type Answer struct {
	ExerciseID string
	Correct    bool
}

// Score is the outcome of a finished lesson.
type Score struct {
	Base         int `json:"base"`
	PerfectBonus int `json:"perfectBonus"`
	ComboBonus   int `json:"comboBonus"`
	Total        int `json:"total"`
	Attempts     int `json:"attempts"`
	Mistakes     int `json:"mistakes"`
	MaxCombo     int `json:"maxCombo"`
	Accuracy     int `json:"accuracy"`
}

// Finished reports whether every exercise has been answered correctly at least once.
func Finished(exerciseIDs []string, answers []Answer) bool {
	solved := make(map[string]bool, len(exerciseIDs))
	for _, a := range answers {
		if a.Correct {
			solved[a.ExerciseID] = true
		}
	}
	for _, id := range exerciseIDs {
		if !solved[id] {
			return false
		}
	}
	return true
}

// ScoreLesson computes XP for a lesson with exerciseCount exercises.
func ScoreLesson(exerciseCount int, answers []Answer) Score {
	s := Score{Base: exerciseCount * XPPerExercise, Attempts: len(answers)}
	combo := 0
	for _, a := range answers {
		if a.Correct {
			combo++
			s.MaxCombo = max(s.MaxCombo, combo)
			continue
		}
		combo = 0
		s.Mistakes++
	}
	if s.Mistakes == 0 {
		s.PerfectBonus = XPPerfectBonus
	}
	if s.MaxCombo >= ComboBonusFloor {
		s.ComboBonus = XPComboBonus
	}
	s.Total = s.Base + s.PerfectBonus + s.ComboBonus
	if s.Attempts > 0 {
		s.Accuracy = (s.Attempts - s.Mistakes) * 100 / s.Attempts
	}
	return s
}

// Day truncates t to the calendar day in loc.
func Day(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// NextStreak returns the streak after practicing on today, given the last day
// with practice. Both dates must come from Day.
func NextStreak(current int, lastActive *time.Time, today time.Time) (streak int, extended bool) {
	switch {
	case lastActive == nil:
		return 1, true
	case lastActive.Equal(today):
		return max(current, 1), false
	case lastActive.AddDate(0, 0, 1).Equal(today):
		return current + 1, true
	default:
		return 1, true
	}
}

// CurrentStreak is the streak to show today: it drops to zero once a full day is missed.
func CurrentStreak(stored int, lastActive *time.Time, today time.Time) int {
	if lastActive == nil {
		return 0
	}
	if lastActive.Equal(today) || lastActive.AddDate(0, 0, 1).Equal(today) {
		return stored
	}
	return 0
}

// DailyGoalXP is the XP target that meets the daily SLO.
const DailyGoalXP = 30

// WeekStart returns the instant the week containing t began in loc (Monday 00:00).
func WeekStart(t time.Time, loc *time.Location) time.Time {
	local := t.In(loc)
	offset := (int(local.Weekday()) + 6) % 7
	y, m, d := local.AddDate(0, 0, -offset).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}
