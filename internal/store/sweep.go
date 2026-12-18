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

// PruneEvents deletes events received before cutoff and returns how many. It always
// keeps the newest event: event ids are max(id)+1, so an empty table would restart them
// at 1, below the factory's cursor, and the factory would skip new events.
func (s *Store) PruneEvents(ctx context.Context, cutoff time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM events WHERE received_at < ?
		AND id < (SELECT max(id) FROM events)`, cutoff.UnixMilli())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
