package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Player errors.
var (
	ErrInviteUsed    = errors.New("invite code already used")
	ErrInviteExpired = errors.New("invite code expired")
)

// Player is a colleague in the test: a name and the machines that feed their hero.
type Player struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	HasLink   bool
}

// AddInvite stores a one-time invite code (its hash) for the player name, creating the
// player if it is new.
func (s *Store) AddInvite(ctx context.Context, name string, codeHash []byte, now, expires time.Time) (created bool, err error) {
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM players WHERE name = ?", name).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			res, err := tx.ExecContext(ctx, "INSERT INTO players (name, created_at) VALUES (?, ?)", name, now.UnixMilli())
			if err != nil {
				return err
			}
			created = true
			id, _ = res.LastInsertId()
		} else if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO invites (player_id, code_hash, created_at, expires_at) VALUES (?, ?, ?, ?)",
			id, codeHash, now.UnixMilli(), expires.UnixMilli())
		return err
	})
	return created, err
}

// Joined is what a used invite gave: the new machine, and whether linkHash became the
// player's page link (only on their first machine).
type Joined struct {
	Player  Player
	Machine string
	NewLink bool
}

// Join uses an invite code: it makes a machine named "<player>-<n>" with the token hash, for
// the code's player, and gives the player linkHash as their page link if they have none.
func (s *Store) Join(ctx context.Context, codeHash, tokenHash, linkHash []byte, now time.Time) (Joined, error) {
	var j Joined
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var inv int64
		var expires int64
		var used sql.NullInt64
		var link []byte
		var created int64
		err := tx.QueryRowContext(ctx, `SELECT i.id, i.expires_at, i.used_at, p.id, p.name, p.link_hash, p.created_at
			FROM invites i JOIN players p ON p.id = i.player_id WHERE i.code_hash = ?`, codeHash).
			Scan(&inv, &expires, &used, &j.Player.ID, &j.Player.Name, &link, &created)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrNotFound
		case err != nil:
			return err
		case used.Valid:
			return ErrInviteUsed
		case now.UnixMilli() > expires:
			return ErrInviteExpired
		}
		j.Player.CreatedAt = time.UnixMilli(created).UTC()
		if _, err := tx.ExecContext(ctx, "UPDATE invites SET used_at = ? WHERE id = ?", now.UnixMilli(), inv); err != nil {
			return err
		}
		for n := 1; ; n++ {
			name := fmt.Sprintf("%s-%d", j.Player.Name, n)
			var taken int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM machines WHERE name = ?", name).Scan(&taken); err != nil {
				return err
			}
			if taken == 0 {
				j.Machine = name
				break
			}
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO machines (name, token_hash, created_at, player_id) VALUES (?, ?, ?, ?)",
			j.Machine, tokenHash, now.UnixMilli(), j.Player.ID); err != nil {
			return err
		}
		if link == nil {
			if _, err := tx.ExecContext(ctx, "UPDATE players SET link_hash = ? WHERE id = ?", linkHash, j.Player.ID); err != nil {
				return err
			}
			j.NewLink = true
		}
		j.Player.HasLink = true
		return nil
	})
	return j, err
}

// SetPlayerLink gives a player a new page link; the old one stops working.
func (s *Store) SetPlayerLink(ctx context.Context, name string, linkHash []byte) error {
	res, err := s.db.ExecContext(ctx, "UPDATE players SET link_hash = ? WHERE name = ?", linkHash, name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// PlayerByLinkHash finds the player whose page link this is.
func (s *Store) PlayerByLinkHash(ctx context.Context, linkHash []byte) (Player, error) {
	ps, err := s.queryPlayers(ctx, "WHERE link_hash = ?", linkHash)
	if err != nil {
		return Player{}, err
	}
	if len(ps) == 0 {
		return Player{}, ErrNotFound
	}
	return ps[0], nil
}

// Players lists all players by name.
func (s *Store) Players(ctx context.Context) ([]Player, error) {
	return s.queryPlayers(ctx, "ORDER BY name")
}

func (s *Store) queryPlayers(ctx context.Context, tail string, args ...any) ([]Player, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, link_hash IS NOT NULL, created_at FROM players "+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Player
	for rows.Next() {
		var p Player
		var created int64
		if err := rows.Scan(&p.ID, &p.Name, &p.HasLink, &created); err != nil {
			return nil, err
		}
		p.CreatedAt = time.UnixMilli(created).UTC()
		out = append(out, p)
	}
	return out, rows.Err()
}

// PlayerMachines lists the player's machines (revoked ones too) by name.
func (s *Store) PlayerMachines(ctx context.Context, playerID int64) ([]Machine, error) {
	return s.queryMachines(ctx, "WHERE player_id = ? ORDER BY name", playerID)
}

// PlayerReports lists every stored report of the player's machines, oldest turn first.
func (s *Store) PlayerReports(ctx context.Context, playerID int64) ([]Report, error) {
	return s.reports(ctx, `WHERE m.player_id = ? ORDER BY r.end_at, r.id`, playerID)
}

// DeletePlayerReports deletes every report of the player's machines and returns how many.
func (s *Store) DeletePlayerReports(ctx context.Context, playerID int64) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		"DELETE FROM reports WHERE machine_id IN (SELECT id FROM machines WHERE player_id = ?)", playerID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeletePlayer removes a player and everything their machines sent: reports, events and
// sessions are deleted, the machines' tokens stop working (the rows stay, renamed, so the
// names can be used again, with no link to the player), and the invites and the page link go.
func (s *Store) DeletePlayer(ctx context.Context, playerID int64, now time.Time) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		mine := "(SELECT id FROM machines WHERE player_id = ?)"
		for _, q := range []string{
			"DELETE FROM reports WHERE machine_id IN " + mine,
			"DELETE FROM events WHERE session_id IN (SELECT id FROM sessions WHERE machine_id IN " + mine + ")",
			"DELETE FROM sessions WHERE machine_id IN " + mine,
		} {
			if _, err := tx.ExecContext(ctx, q, playerID); err != nil {
				return err
			}
		}
		// A deleted machine keeps its row (ids stay unique) but nothing that names it; "~" is
		// never in a real machine name, so the new name can't clash.
		if _, err := tx.ExecContext(ctx, `UPDATE machines SET revoked_at = coalesce(revoked_at, ?),
			name = '~deleted-' || id, player_id = NULL WHERE player_id = ?`, now.UnixMilli(), playerID); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, "DELETE FROM players WHERE id = ?", playerID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}
