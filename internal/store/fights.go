package store

import (
	"context"
	"database/sql"
	"errors"
)

// ErrFought means the card has been fought already: every card is fought once.
var ErrFought = errors.New("card already fought")

// HeroState is the game side of a hero: what the player chose and won, never anything about
// their work (game-loop.md 7). The level comes from XP (internal/game).
type HeroState struct {
	Class string // "blade", "bow", "spark", or "" before the first fight
	XP    int
	Items map[string]string // slot → the item as JSON
}

// CardKey names a card: the turn it came from.
type CardKey struct{ Session, Turn string }

// HeroState reads the hero's class, XP and items.
func (s *Store) HeroState(ctx context.Context, playerID int64) (HeroState, error) {
	var h HeroState
	var class sql.NullString
	err := s.db.QueryRowContext(ctx, "SELECT class, xp FROM players WHERE id = ?", playerID).Scan(&class, &h.XP)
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
	return h, rows.Err()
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

// RecordFight stores a fought card once (ErrFought the second time), adds the XP and, if slot
// is not empty, puts the item in that slot, all in one transaction.
func (s *Store) RecordFight(ctx context.Context, playerID int64, card CardKey, win bool, xp int, slot, item string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM players WHERE id = ?", playerID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM card_results WHERE player_id = ? AND session = ? AND turn = ?",
			playerID, card.Session, card.Turn).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return ErrFought
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO card_results (player_id, session, turn, win) VALUES (?, ?, ?, ?)",
			playerID, card.Session, card.Turn, win); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE players SET xp = xp + ? WHERE id = ?", xp, playerID); err != nil {
			return err
		}
		if slot == "" {
			return nil
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO hero_items (player_id, slot, item) VALUES (?, ?, ?)
			ON CONFLICT (player_id, slot) DO UPDATE SET item = excluded.item`, playerID, slot, item)
		return err
	})
}

// FoughtCards maps the player's fought cards to their result (true = won).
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
