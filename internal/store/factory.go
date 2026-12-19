package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Factory is the saved simulation.
type Factory struct {
	Version     int    // snapshot format version
	Tick        int64  // copy of the world's tick, for queries
	EventCursor int64  // last events.id applied
	World       []byte // simulation state, JSON
	Credits     int    // copies of the world's ₵ and RP, for queries
	RP          int
	SavedAt     time.Time
}

// LoadFactory returns the saved factory; ok is false if none was saved yet.
func (s *Store) LoadFactory(ctx context.Context) (f Factory, ok bool, err error) {
	var saved int64
	err = s.db.QueryRowContext(ctx, `SELECT version, tick, event_cursor, world, credits, rp, saved_at FROM factory WHERE id = 1`).
		Scan(&f.Version, &f.Tick, &f.EventCursor, &f.World, &f.Credits, &f.RP, &saved)
	if errors.Is(err, sql.ErrNoRows) {
		return Factory{}, false, nil
	}
	if err != nil {
		return Factory{}, false, err
	}
	f.SavedAt = time.UnixMilli(saved).UTC()
	return f, true, nil
}

// SaveFactory writes the factory, replacing the saved one.
func (s *Store) SaveFactory(ctx context.Context, f Factory) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO factory (id, version, tick, event_cursor, world, credits, rp, saved_at)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET version = excluded.version, tick = excluded.tick,
			event_cursor = excluded.event_cursor, world = excluded.world, credits = excluded.credits,
			rp = excluded.rp, saved_at = excluded.saved_at`,
		f.Version, f.Tick, f.EventCursor, string(f.World), f.Credits, f.RP, f.SavedAt.UnixMilli())
	return err
}
