package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrAlreadyAnswered is returned when an exercise of a checkpoint is answered twice.
var ErrAlreadyAnswered = errors.New("exercise already answered")

// Checkpoint is the round of exercises that closes a module of a certification track.
type Checkpoint struct {
	ID          string
	UserID      string
	Track       string
	Unit        string
	StartedAt   time.Time
	CompletedAt *time.Time
	Items       []ShiftItem
}

// CheckpointResult is how a finished checkpoint went.
type CheckpointResult struct {
	Correct int
	Total   int
	Passed  bool
	// FirstPass is true when this checkpoint is the first one the learner
	// passed for its module.
	FirstPass bool
	Completion
}

// UnitKey identifies a unit of a track in maps.
func UnitKey(track, unit string) string { return track + "/" + unit }

// CreateCheckpoint opens a checkpoint for a unit with the given exercises, in order.
func (s *Store) CreateCheckpoint(ctx context.Context, userID, track, unit string, items []ShiftItem) (Checkpoint, error) {
	cp := Checkpoint{UserID: userID, Track: track, Unit: unit, Items: items}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO checkpoints (user_id, track, unit) VALUES ($1, $2, $3) RETURNING id::text, started_at`,
			userID, track, unit).Scan(&cp.ID, &cp.StartedAt); err != nil {
			return err
		}
		for i, it := range items {
			if _, err := tx.Exec(ctx,
				`INSERT INTO checkpoint_items (checkpoint_id, position, lesson, exercise_id) VALUES ($1::uuid, $2, $3, $4)`,
				cp.ID, i, it.Lesson, it.ExerciseID); err != nil {
				return err
			}
		}
		return nil
	})
	return cp, err
}

// Checkpoint returns a checkpoint owned by userID with its exercises.
func (s *Store) Checkpoint(ctx context.Context, id, userID string) (Checkpoint, error) {
	cp := Checkpoint{ID: id, UserID: userID}
	err := s.pool.QueryRow(ctx,
		`SELECT track, unit, started_at, completed_at FROM checkpoints WHERE id::text = $1 AND user_id = $2`, id, userID).
		Scan(&cp.Track, &cp.Unit, &cp.StartedAt, &cp.CompletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return cp, ErrNotFound
	}
	if err != nil {
		return cp, err
	}
	rows, err := s.pool.Query(ctx,
		`SELECT lesson, exercise_id FROM checkpoint_items WHERE checkpoint_id = $1::uuid ORDER BY position`, id)
	if err != nil {
		return cp, err
	}
	cp.Items, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (ShiftItem, error) {
		var it ShiftItem
		return it, r.Scan(&it.Lesson, &it.ExerciseID)
	})
	return cp, err
}

// AnswerCheckpoint records the answer to one exercise of an open checkpoint.
// Each exercise is answered once: a second answer returns ErrAlreadyAnswered.
func (s *Store) AnswerCheckpoint(ctx context.Context, id, userID string, item ShiftItem, correct bool) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var completedAt *time.Time
		err := tx.QueryRow(ctx,
			`SELECT completed_at FROM checkpoints WHERE id::text = $1 AND user_id = $2 FOR UPDATE`, id, userID).
			Scan(&completedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if completedAt != nil {
			return ErrAlreadyCompleted
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO checkpoint_answers (checkpoint_id, lesson, exercise_id, correct) VALUES ($1::uuid, $2, $3, $4)
			ON CONFLICT DO NOTHING`, id, item.Lesson, item.ExerciseID, correct)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrAlreadyAnswered
		}
		return nil
	})
}

// CompleteCheckpoint closes a checkpoint once every exercise was answered. It
// passes when at least passPercent of the answers are right. The first pass of
// a module pays xp; any finished checkpoint counts for the streak.
func (s *Store) CompleteCheckpoint(ctx context.Context, id, userID string, passPercent, xp int, day Day) (CheckpointResult, error) {
	var res CheckpointResult
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var completedAt *time.Time
		var track, unit string
		err := tx.QueryRow(ctx,
			`SELECT completed_at, track, unit FROM checkpoints WHERE id::text = $1 AND user_id = $2 FOR UPDATE`, id, userID).
			Scan(&completedAt, &track, &unit)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if completedAt != nil {
			return ErrAlreadyCompleted
		}
		var answered int
		if err := tx.QueryRow(ctx, `
			SELECT (SELECT COUNT(*) FROM checkpoint_items WHERE checkpoint_id = $1::uuid),
			       COUNT(*), COUNT(*) FILTER (WHERE correct)
			FROM checkpoint_answers WHERE checkpoint_id = $1::uuid`, id).
			Scan(&res.Total, &answered, &res.Correct); err != nil {
			return err
		}
		if answered < res.Total {
			return ErrUnanswered
		}
		res.Passed = res.Total > 0 && res.Correct*100 >= passPercent*res.Total
		var passedBefore bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM checkpoints WHERE user_id = $1 AND track = $2 AND unit = $3 AND passed)`,
			userID, track, unit).Scan(&passedBefore); err != nil {
			return err
		}
		res.FirstPass = res.Passed && !passedBefore
		if res.FirstPass {
			res.XP = xp
		}
		u, extended, err := awardXP(ctx, tx, userID, res.XP, day.Date)
		if err != nil {
			return err
		}
		res.User, res.StreakExtended = u, extended
		_, err = tx.Exec(ctx, `
			UPDATE checkpoints SET completed_at = now(), correct = $2, total = $3, passed = $4, xp_awarded = $5
			WHERE id = $1::uuid`, id, res.Correct, res.Total, res.Passed, res.XP)
		return err
	})
	return res, err
}

// PassedCheckpoints returns, by UnitKey, when the user first passed the
// checkpoint of each unit.
func (s *Store) PassedCheckpoints(ctx context.Context, userID string) (map[string]time.Time, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT track, unit, MIN(completed_at) FROM checkpoints
		WHERE user_id = $1 AND passed GROUP BY track, unit`, userID)
	if err != nil {
		return nil, err
	}
	out := map[string]time.Time{}
	_, err = pgx.CollectRows(rows, func(r pgx.CollectableRow) (struct{}, error) {
		var track, unit string
		var at time.Time
		if err := r.Scan(&track, &unit, &at); err != nil {
			return struct{}{}, err
		}
		out[UnitKey(track, unit)] = at
		return struct{}{}, nil
	})
	return out, err
}
