package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Guild core, phase 1 (docs/plans/guild-p1.md): the state and the map are internal/guild's, kept
// here as JSON.

// GuildOn says the player is in the guild test.
func (s *Store) GuildOn(ctx context.Context, playerID int64) (bool, error) {
	var on bool
	err := s.db.QueryRowContext(ctx, "SELECT guild FROM players WHERE id = ?", playerID).Scan(&on)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrNotFound
	}
	return on, err
}

// SetGuildOn puts a player in the guild test, or takes them out (their guild is kept).
func (s *Store) SetGuildOn(ctx context.Context, playerID int64, on bool) error {
	return s.expectOne(s.db.ExecContext(ctx, "UPDATE players SET guild = ? WHERE id = ?", on, playerID))
}

// TouchMachine notes the day a machine was last heard from (the day only: no times are kept).
func (s *Store) TouchMachine(ctx context.Context, machineID int64, now time.Time) error {
	day := now.UTC().Truncate(24 * time.Hour).UnixMilli()
	_, err := s.db.ExecContext(ctx, "UPDATE machines SET last_seen = ? WHERE id = ? AND (last_seen IS NULL OR last_seen <> ?)", day, machineID, day)
	return err
}

// GuildChunk is one stored chunk of a guild's map: its places as JSON.
type GuildChunk struct {
	CX, CY int
	Places string
}

// Guild reads a guild's state ("" if it has none yet) and, when chunks is set, its whole map.
func (s *Store) Guild(ctx context.Context, playerID int64, chunks bool) (string, []GuildChunk, error) {
	var state string
	var out []GuildChunk
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var err error
		state, out, err = readGuild(ctx, tx, playerID, chunks)
		return err
	})
	return state, out, err
}

func readGuild(ctx context.Context, tx *sql.Tx, playerID int64, chunks bool) (string, []GuildChunk, error) {
	var state sql.NullString
	err := tx.QueryRowContext(ctx, "SELECT g.state FROM players p LEFT JOIN guilds g ON g.player_id = p.id WHERE p.id = ?",
		playerID).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, ErrNotFound
	}
	if err != nil || !chunks {
		return state.String, nil, err
	}
	out, err := guildChunks(ctx, tx, playerID)
	return state.String, out, err
}

func guildChunks(ctx context.Context, tx *sql.Tx, playerID int64) ([]GuildChunk, error) {
	rows, err := tx.QueryContext(ctx, "SELECT cx, cy, places FROM guild_chunks WHERE player_id = ?", playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GuildChunk
	for rows.Next() {
		var c GuildChunk
		if err := rows.Scan(&c.CX, &c.CY, &c.Places); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ChangeGuild reads a guild's state ("" when it has none yet), lets change work on it, and stores
// the state it returns ("" leaves it) and the chunks it returns (made or changed), all in one
// transaction. change gets the map only when it asks for it (load). An error stores nothing.
func (s *Store) ChangeGuild(ctx context.Context, playerID int64,
	change func(state string, load func() ([]GuildChunk, error)) (string, []GuildChunk, error)) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		state, _, err := readGuild(ctx, tx, playerID, false)
		if err != nil {
			return err
		}
		next, chunks, err := change(state, func() ([]GuildChunk, error) { return guildChunks(ctx, tx, playerID) })
		if err != nil {
			return err
		}
		if next != "" && next != state {
			if _, err := tx.ExecContext(ctx, `INSERT INTO guilds (player_id, state) VALUES (?, ?)
				ON CONFLICT (player_id) DO UPDATE SET state = excluded.state`, playerID, next); err != nil {
				return err
			}
		}
		for _, c := range chunks {
			if _, err := tx.ExecContext(ctx, `INSERT INTO guild_chunks (player_id, cx, cy, places) VALUES (?, ?, ?, ?)
				ON CONFLICT (player_id, cx, cy) DO UPDATE SET places = excluded.places`, playerID, c.CX, c.CY, c.Places); err != nil {
				return err
			}
		}
		return nil
	})
}

// ResetGuild deletes a player's guild and its map; the next look or action starts a new one. The
// switch and the computers stay.
func (s *Store) ResetGuild(ctx context.Context, playerID int64) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		for _, table := range []string{"guild_chunks", "guilds"} {
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE player_id = ?", playerID); err != nil {
				return err
			}
		}
		return nil
	})
}

// MachinePlayer is the player a machine belongs to (ErrNotFound for a deleted one).
func (s *Store) MachinePlayer(ctx context.Context, machineID int64) (int64, error) {
	var id sql.NullInt64
	err := s.db.QueryRowContext(ctx, "SELECT player_id FROM machines WHERE id = ?", machineID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !id.Valid {
		return 0, ErrNotFound
	}
	return id.Int64, err
}
