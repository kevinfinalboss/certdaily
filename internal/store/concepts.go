package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// MarkConceptRead records that a user read a concept. Reading again keeps the first time.
func (s *Store) MarkConceptRead(ctx context.Context, userID, concept string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO concept_reads (user_id, concept) VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, concept)
	return err
}

// ReadConcepts returns the concepts a user has read.
func (s *Store) ReadConcepts(ctx context.Context, userID string) (map[string]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT concept FROM concept_reads WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out, nil
}
