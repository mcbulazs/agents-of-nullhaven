package store

import (
	"context"
	"time"
)

// CloseSilent closes every open intake with no event since cutoff (server time)
// and returns how many it closed. state_at is left alone, so a real event that
// arrives later reopens the intake.
func (s *Store) CloseSilent(ctx context.Context, cutoff time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		"UPDATE sessions SET open = 0 WHERE open = 1 AND last_event_at < ?", cutoff.UnixMilli())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// PruneEvents deletes events received before cutoff and returns how many.
func (s *Store) PruneEvents(ctx context.Context, cutoff time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM events WHERE received_at < ?", cutoff.UnixMilli())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
