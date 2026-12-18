package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ErrNotFound means no matching row.
var ErrNotFound = errors.New("not found")

// Machine is a computer allowed to post events.
type Machine struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	LastSeen  time.Time // zero if never
	Revoked   bool
}

// PutMachine creates a machine, or gives an existing one a new token hash
// (and un-revokes it). It reports whether the machine already existed.
func (s *Store) PutMachine(ctx context.Context, name string, tokenHash []byte, now time.Time) (existed bool, err error) {
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM machines WHERE name = ?", name).Scan(&id)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			_, err = tx.ExecContext(ctx,
				"INSERT INTO machines (name, token_hash, created_at) VALUES (?, ?, ?)",
				name, tokenHash, now.UnixMilli())
			return err
		case err != nil:
			return err
		}
		existed = true
		_, err = tx.ExecContext(ctx,
			"UPDATE machines SET token_hash = ?, revoked_at = NULL WHERE id = ?", tokenHash, id)
		return err
	})
	return existed, err
}

// RevokeMachine stops a machine's token from working.
func (s *Store) RevokeMachine(ctx context.Context, name string, now time.Time) error {
	res, err := s.db.ExecContext(ctx,
		"UPDATE machines SET revoked_at = ? WHERE name = ? AND revoked_at IS NULL", now.UnixMilli(), name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// MachineByTokenHash finds the non-revoked machine with this token hash.
func (s *Store) MachineByTokenHash(ctx context.Context, hash []byte) (Machine, error) {
	rows, err := s.queryMachines(ctx, "WHERE token_hash = ? AND revoked_at IS NULL", hash)
	if err != nil {
		return Machine{}, err
	}
	if len(rows) == 0 {
		return Machine{}, ErrNotFound
	}
	return rows[0], nil
}

// Machines lists all machines by name.
func (s *Store) Machines(ctx context.Context) ([]Machine, error) {
	return s.queryMachines(ctx, "ORDER BY name")
}

func (s *Store) queryMachines(ctx context.Context, where string, args ...any) ([]Machine, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, name, created_at, last_seen, revoked_at FROM machines "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Machine
	for rows.Next() {
		var m Machine
		var created int64
		var seen, revoked sql.NullInt64
		if err := rows.Scan(&m.ID, &m.Name, &created, &seen, &revoked); err != nil {
			return nil, err
		}
		m.CreatedAt = time.UnixMilli(created).UTC()
		if seen.Valid {
			m.LastSeen = time.UnixMilli(seen.Int64).UTC()
		}
		m.Revoked = revoked.Valid
		out = append(out, m)
	}
	return out, rows.Err()
}
