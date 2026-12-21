package store

import (
	"context"
	"database/sql"
	"errors"
)

// ErrPicked means the hero already has a passive at that level for its class.
var ErrPicked = errors.New("passive already picked")

// HeroState is the game side of a hero: what the player chose and won, never anything about
// their work (game-loop.md 7). The level comes from XP (internal/game).
type HeroState struct {
	Class    string // "blade", "bow", "spark", or "" before the first fight
	XP       int
	Items    map[string]string // slot → the item as JSON
	Region   int               // the top region opened, an index into internal/fight's regions
	Passives map[int]string    // the current class's passives: passive level index → key
}

// FightResult is what a fight gives the hero.
type FightResult struct {
	XP    int
	Slot  string // the item won, if Slot is not empty
	Item  string
	Opens int // a beaten gatekeeper opens this region (0: none)
}

// CardKey names a turn.
type CardKey struct{ Session, Turn string }

// HeroState reads the hero's class, XP and items.
func (s *Store) HeroState(ctx context.Context, playerID int64) (HeroState, error) {
	var h HeroState
	var class sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT class, xp, region FROM players WHERE id = ?", playerID).Scan(&class, &h.XP, &h.Region)
	if errors.Is(err, sql.ErrNoRows) {
		return h, ErrNotFound
	}
	if err != nil {
		return h, err
	}
	h.Class = class.String
	h.Items = map[string]string{}
	rows, err := s.db.QueryContext(ctx, "SELECT slot, item FROM hero_items WHERE player_id = ?", playerID)
	if err != nil {
		return h, err
	}
	defer rows.Close()
	for rows.Next() {
		var slot, item string
		if err := rows.Scan(&slot, &item); err != nil {
			return h, err
		}
		h.Items[slot] = item
	}
	if err := rows.Err(); err != nil {
		return h, err
	}
	h.Passives = map[int]string{}
	prows, err := s.db.QueryContext(ctx, "SELECT nth, passive FROM hero_passives WHERE player_id = ? AND class = ?", playerID, h.Class)
	if err != nil {
		return h, err
	}
	defer prows.Close()
	for prows.Next() {
		var nth int
		var key string
		if err := prows.Scan(&nth, &key); err != nil {
			return h, err
		}
		h.Passives[nth] = key
	}
	return h, prows.Err()
}

// SetPassive keeps a passive the hero picked for a class at a passive level, once (ErrPicked).
func (s *Store) SetPassive(ctx context.Context, playerID int64, class string, nth int, key string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM players WHERE id = ?", playerID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO hero_passives (player_id, class, nth, passive) VALUES (?, ?, ?, ?)
			ON CONFLICT DO NOTHING`, playerID, class, nth, key)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrPicked
		}
		return nil
	})
}

// SetClass sets the hero's class. weapon, if not empty, replaces the item in the "weapon" slot
// (the same weapon renamed for the new class), in the same transaction.
func (s *Store) SetClass(ctx context.Context, playerID int64, class, weapon string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE players SET class = ? WHERE id = ?", class, playerID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		if weapon == "" {
			return nil
		}
		_, err = tx.ExecContext(ctx, "UPDATE hero_items SET item = ? WHERE player_id = ? AND slot = 'weapon'", weapon, playerID)
		return err
	})
}

// ChangeMap reads a player's map (internal/world's State as JSON; "" when they have none yet)
// and top region, lets change work on it, and stores the map it returns ("" leaves it as it is)
// with the fight's XP, item and opened region, if there was one: all in one transaction, so two
// tabs can't fight the same place twice. An error from change stores nothing.
func (s *Store) ChangeMap(ctx context.Context, playerID int64, change func(state string, region int) (string, *FightResult, error)) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var region int
		var state sql.NullString
		err := tx.QueryRowContext(ctx, `SELECT p.region, m.state FROM players p LEFT JOIN maps m ON m.player_id = p.id WHERE p.id = ?`,
			playerID).Scan(&region, &state)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		next, r, err := change(state.String, region)
		if err != nil {
			return err
		}
		if next != "" && next != state.String {
			if _, err := tx.ExecContext(ctx, `INSERT INTO maps (player_id, state) VALUES (?, ?)
				ON CONFLICT (player_id) DO UPDATE SET state = excluded.state`, playerID, next); err != nil {
				return err
			}
		}
		if r == nil {
			return nil
		}
		if _, err := tx.ExecContext(ctx, "UPDATE players SET xp = xp + ?, region = max(region, ?) WHERE id = ?",
			r.XP, r.Opens, playerID); err != nil {
			return err
		}
		if r.Slot == "" {
			return nil
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO hero_items (player_id, slot, item) VALUES (?, ?, ?)
			ON CONFLICT (player_id, slot) DO UPDATE SET item = excluded.item`, playerID, r.Slot, r.Item)
		return err
	})
}

// FoughtCards maps the turns the player fought before the map (step 10) to their result (true =
// won); a player's first map leaves them out.
func (s *Store) FoughtCards(ctx context.Context, playerID int64) (map[CardKey]bool, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT session, turn, win FROM card_results WHERE player_id = ?", playerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[CardKey]bool{}
	for rows.Next() {
		var k CardKey
		var win bool
		if err := rows.Scan(&k.Session, &k.Turn, &win); err != nil {
			return nil, err
		}
		out[k] = win
	}
	return out, rows.Err()
}

// PruneCardResults deletes the results of cards whose report is gone (expired or deleted),
// and returns how many.
func (s *Store) PruneCardResults(ctx context.Context) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM card_results WHERE NOT EXISTS (
		SELECT 1 FROM reports r JOIN machines m ON m.id = r.machine_id
		WHERE m.player_id = card_results.player_id AND r.session = card_results.session AND r.turn = card_results.turn)`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// FightLogCap is how many fight log entries are kept; older ones go first.
const FightLogCap = 20000

// AddFightLog keeps one anonymous fight log entry (JSON), dropping the oldest past the cap.
func (s *Store) AddFightLog(ctx context.Context, entry string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO fight_log (entry) VALUES (?)", entry); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM fight_log WHERE id <= (SELECT max(id) FROM fight_log) - ?", FightLogCap)
		return err
	})
}

// FightLog lists the fight log's entries, oldest first.
func (s *Store) FightLog(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT entry FROM fight_log ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var e string
		if err := rows.Scan(&e); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
