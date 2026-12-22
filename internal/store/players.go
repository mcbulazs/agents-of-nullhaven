package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Player errors.
var (
	ErrInviteUsed    = errors.New("invite code already used")
	ErrInviteExpired = errors.New("invite code expired")
	// ErrGitHubTaken means the GitHub account already belongs to a player.
	ErrGitHubTaken = errors.New("github account already has a player")
	// ErrAlreadyBound means the player already has a GitHub account.
	ErrAlreadyBound = errors.New("player already has a github account")
)

// LoginTTL is how long a login lasts after its last refresh; LoginRefreshEvery is how often
// LoginPlayer pushes the expiry out (at most once a day, so use doesn't write every time).
const (
	LoginTTL          = 30 * 24 * time.Hour
	LoginRefreshEvery = 24 * time.Hour
)

// Player is a colleague in the test: a name and the machines that feed their hero.
type Player struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	GitHubID  int64 // 0 = no GitHub account yet
	// GitHubLogin is the GitHub user name at the last sign-in ("" if none); with GitHubID 0, the
	// login the hero is reserved for (ReserveForGitHub).
	GitHubLogin string
	// Public says the hero may be shown to everyone (off by default).
	Public bool
}

// AddInvite stores a one-time invite code (its hash) for the player name, creating the
// player if it is new. A player who already has a GitHub account gets ErrAlreadyBound.
func (s *Store) AddInvite(ctx context.Context, name string, codeHash []byte, now, expires time.Time) (created bool, err error) {
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var id int64
		var gh sql.NullInt64
		err := tx.QueryRowContext(ctx, "SELECT id, github_id FROM players WHERE name = ?", name).Scan(&id, &gh)
		if err == nil && gh.Valid {
			return ErrAlreadyBound
		}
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

// Joined is what a used install code gave: the player and the new machine's name.
type Joined struct {
	Player  Player
	Machine string
}

// Players lists all players by name.
func (s *Store) Players(ctx context.Context) ([]Player, error) {
	return s.queryPlayers(ctx, "ORDER BY name")
}

func (s *Store) queryPlayers(ctx context.Context, tail string, args ...any) ([]Player, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, created_at, github_id, github_login, public FROM players "+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Player
	for rows.Next() {
		var p Player
		var created int64
		var gh sql.NullInt64
		var login sql.NullString
		if err := rows.Scan(&p.ID, &p.Name, &created, &gh, &login, &p.Public); err != nil {
			return nil, err
		}
		p.GitHubID, p.GitHubLogin = gh.Int64, login.String
		p.CreatedAt = time.UnixMilli(created).UTC()
		out = append(out, p)
	}
	return out, rows.Err()
}

// PlayerMachines lists the player's machines by name. Revoked ones (removed computers) are
// left out; their reports stay on the hero.
func (s *Store) PlayerMachines(ctx context.Context, playerID int64) ([]Machine, error) {
	return s.queryMachines(ctx, "WHERE player_id = ? AND revoked_at IS NULL ORDER BY name", playerID)
}

// PlayerReports lists every stored report of the player's machines, oldest turn first.
func (s *Store) PlayerReports(ctx context.Context, playerID int64) ([]Report, error) {
	return s.reports(ctx, `WHERE m.player_id = ? ORDER BY r.end_at, r.id`, playerID)
}

// DeletePlayerReports deletes every report of the player's machines and returns how many.
func (s *Store) DeletePlayerReports(ctx context.Context, playerID int64) (int64, error) {
	var n int64
	err := s.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			"DELETE FROM reports WHERE machine_id IN (SELECT id FROM machines WHERE player_id = ?)", playerID)
		if err != nil {
			return err
		}
		if n, err = res.RowsAffected(); err != nil {
			return err
		}
		// What still leans on them goes too: the finds in waiting and the turns the map has
		// counted. Places keep what was found.
		if _, err = tx.ExecContext(ctx, "DELETE FROM card_results WHERE player_id = ?", playerID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE maps SET state = json_remove(state, '$.waiting', '$.used') WHERE player_id = ?", playerID)
		return err
	})
	return n, err
}

// DeletePlayer removes a player and everything their machines sent: reports, events and
// sessions are deleted, the machines' tokens stop working (the rows stay, renamed, so the
// names can be used again, with no link to the player), and the logins, install codes and invites go with the player (and with them the GitHub id).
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
		// Foreign keys are on, but delete explicitly rather than lean on CASCADE.
		for _, t := range []string{"logins", "install_codes", "invites", "card_results", "hero_items", "hero_passives", "guilds", "guild_chunks"} {
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+t+" WHERE player_id = ?", playerID); err != nil {
				return err
			}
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

// PlayerByGitHubID finds the player with this GitHub account id.
func (s *Store) PlayerByGitHubID(ctx context.Context, id int64) (Player, error) {
	return s.onePlayer(ctx, "WHERE github_id = ?", id)
}

// PlayerByName finds a player by name.
func (s *Store) PlayerByName(ctx context.Context, name string) (Player, error) {
	return s.onePlayer(ctx, "WHERE name = ?", name)
}

func (s *Store) onePlayer(ctx context.Context, tail string, args ...any) (Player, error) {
	ps, err := s.queryPlayers(ctx, tail, args...)
	if err != nil {
		return Player{}, err
	}
	if len(ps) == 0 {
		return Player{}, ErrNotFound
	}
	return ps[0], nil
}

// SignUp spends a sign-up invite (by hash) and binds the GitHub account to the invite's
// player, in one transaction. Errors: ErrNotFound (no such invite), ErrInviteUsed,
// ErrInviteExpired, ErrGitHubTaken (that GitHub id already has a player), ErrAlreadyBound
// (the invite's player already has a GitHub account). Nothing changes on an error.
func (s *Store) SignUp(ctx context.Context, inviteHash []byte, githubID int64, githubLogin string, now time.Time) (Player, error) {
	var playerID int64
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var inv, expires int64
		var used, gh sql.NullInt64
		err := tx.QueryRowContext(ctx, `SELECT i.id, i.expires_at, i.used_at, p.id, p.github_id
			FROM invites i JOIN players p ON p.id = i.player_id WHERE i.code_hash = ?`, inviteHash).
			Scan(&inv, &expires, &used, &playerID, &gh)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrNotFound
		case err != nil:
			return err
		case used.Valid:
			return ErrInviteUsed
		case now.UnixMilli() >= expires:
			return ErrInviteExpired
		}
		var taken int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM players WHERE github_id = ?", githubID).Scan(&taken); err != nil {
			return err
		}
		if taken > 0 {
			return ErrGitHubTaken
		}
		if gh.Valid {
			return ErrAlreadyBound
		}
		if _, err := tx.ExecContext(ctx, "UPDATE invites SET used_at = ? WHERE id = ?", now.UnixMilli(), inv); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE players SET github_id = ?, github_login = ? WHERE id = ?", githubID, githubLogin, playerID)
		return err
	})
	if err != nil {
		return Player{}, err
	}
	return s.onePlayer(ctx, "WHERE id = ?", playerID)
}

// SignUpGitHub gives a GitHub account that has no player yet its hero (open sign-up: the first
// sign-in makes the account). A player the operator reserved for this login
// (ReserveForGitHub: their hero from before sign-in existed) gets the account; otherwise a new
// player is named after the login (NameFromLogin), with "-2", "-3"... if the name is taken.
func (s *Store) SignUpGitHub(ctx context.Context, githubID int64, login string, now time.Time) (Player, error) {
	base := NameFromLogin(login)
	var playerID int64
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var taken int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM players WHERE github_id = ?", githubID).Scan(&taken); err != nil {
			return err
		}
		if taken > 0 {
			// A second callback for the same account (double click, two tabs) lost the race:
			// the hero exists now, so it is that account's.
			return tx.QueryRowContext(ctx, "SELECT id FROM players WHERE github_id = ?", githubID).Scan(&playerID)
		}
		err := tx.QueryRowContext(ctx, `SELECT id FROM players WHERE github_id IS NULL
			AND github_login IS NOT NULL AND lower(github_login) = lower(?) ORDER BY id LIMIT 1`, login).Scan(&playerID)
		switch {
		case err == nil:
			_, err = tx.ExecContext(ctx, "UPDATE players SET github_id = ?, github_login = ? WHERE id = ?", githubID, login, playerID)
			return err
		case !errors.Is(err, sql.ErrNoRows):
			return err
		}
		for n := 1; n < 1000; n++ {
			name := base
			if n > 1 {
				suffix := fmt.Sprintf("-%d", n)
				if len(name)+len(suffix) > 24 {
					name = name[:24-len(suffix)]
				}
				name += suffix
			}
			var exists int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM players WHERE name = ?", name).Scan(&exists); err != nil {
				return err
			}
			if exists > 0 {
				continue
			}
			res, err := tx.ExecContext(ctx, "INSERT INTO players (name, github_id, github_login, created_at) VALUES (?, ?, ?, ?)",
				name, githubID, login, now.UnixMilli())
			if err != nil {
				return err
			}
			playerID, err = res.LastInsertId()
			return err
		}
		return fmt.Errorf("no free player name for %q", base)
	})
	if err != nil {
		return Player{}, err
	}
	return s.onePlayer(ctx, "WHERE id = ?", playerID)
}

// NameFromLogin turns a GitHub login into a player name: lowercase letters, digits and
// hyphens, starting with a letter or digit, at most 24 characters (machine names add "-<n>").
func NameFromLogin(login string) string {
	b := make([]byte, 0, len(login))
	for _, c := range []byte(strings.ToLower(login)) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || (c == '-' && len(b) > 0) {
			b = append(b, c)
		}
	}
	if len(b) > 24 {
		b = b[:24]
	}
	if len(b) == 0 {
		return "hero"
	}
	return string(b)
}

// ReserveForGitHub keeps a player made before sign-in existed for a GitHub login: the
// account's first sign-in gets this hero instead of a new one. ErrNotFound for no such player,
// ErrAlreadyBound if it already has an account.
func (s *Store) ReserveForGitHub(ctx context.Context, name, login string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		var gh sql.NullInt64
		err := tx.QueryRowContext(ctx, "SELECT github_id FROM players WHERE name = ?", name).Scan(&gh)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrNotFound
		case err != nil:
			return err
		case gh.Valid:
			return ErrAlreadyBound
		}
		_, err = tx.ExecContext(ctx, "UPDATE players SET github_login = ? WHERE name = ?", login, name)
		return err
	})
}

// UpdateGitHubLogin stores the player's current GitHub login (it can be renamed on GitHub);
// called at each sign-in.
func (s *Store) UpdateGitHubLogin(ctx context.Context, playerID int64, login string) error {
	return s.expectOne(s.db.ExecContext(ctx, "UPDATE players SET github_login = ? WHERE id = ?", login, playerID))
}

// SetPublic turns "show my hero to everyone" on or off.
func (s *Store) SetPublic(ctx context.Context, playerID int64, public bool) error {
	return s.expectOne(s.db.ExecContext(ctx, "UPDATE players SET public = ? WHERE id = ?", public, playerID))
}

// PublicPlayers lists the players whose hero is public, by name.
func (s *Store) PublicPlayers(ctx context.Context) ([]Player, error) {
	return s.queryPlayers(ctx, "WHERE public = 1 AND guild = 0 ORDER BY name")
}

func (s *Store) expectOne(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateLogin stores a login (the hash of the cookie token) for the player, valid until
// expires (callers use now+LoginTTL). Expired logins of anyone are deleted on the way.
func (s *Store) CreateLogin(ctx context.Context, playerID int64, tokenHash []byte, now, expires time.Time) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM logins WHERE expires_at < ?", now.UnixMilli()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO logins (token_hash, player_id, created_at, expires_at, refreshed_at) VALUES (?, ?, ?, ?, ?)",
			tokenHash, playerID, now.UnixMilli(), expires.UnixMilli(), now.UnixMilli())
		return err
	})
}

// LoginPlayer finds the player of a login token hash: ErrNotFound if there is none or it has
// expired. It slides the login: when the last refresh is over LoginRefreshEvery old, the expiry
// moves to now+LoginTTL.
func (s *Store) LoginPlayer(ctx context.Context, tokenHash []byte, now time.Time) (Player, error) {
	var playerID int64
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var id, expires, refreshed int64
		err := tx.QueryRowContext(ctx, "SELECT id, player_id, expires_at, refreshed_at FROM logins WHERE token_hash = ?", tokenHash).
			Scan(&id, &playerID, &expires, &refreshed)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if now.UnixMilli() >= expires {
			return ErrNotFound
		}
		if now.Sub(time.UnixMilli(refreshed)) > LoginRefreshEvery {
			_, err = tx.ExecContext(ctx, "UPDATE logins SET expires_at = ?, refreshed_at = ? WHERE id = ?",
				now.Add(LoginTTL).UnixMilli(), now.UnixMilli(), id)
		}
		return err
	})
	if err != nil {
		return Player{}, err
	}
	return s.onePlayer(ctx, "WHERE id = ?", playerID)
}

// DeleteLogin signs a browser out. A missing login is not an error.
func (s *Store) DeleteLogin(ctx context.Context, tokenHash []byte) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM logins WHERE token_hash = ?", tokenHash)
	return err
}

// CreateInstallCode stores a one-time install code (its hash) for the player.
func (s *Store) CreateInstallCode(ctx context.Context, playerID int64, codeHash []byte, now, expires time.Time) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO install_codes (player_id, code_hash, created_at, expires_at) VALUES (?, ?, ?, ?)",
		playerID, codeHash, now.UnixMilli(), expires.UnixMilli())
	return err
}

// JoinWithInstallCode spends an install code: it makes a machine named "<player>-<n>" with
// the token hash for the code's player. Errors: ErrNotFound (unknown code), ErrInviteUsed,
// ErrInviteExpired (the same errors as invites).
func (s *Store) JoinWithInstallCode(ctx context.Context, codeHash, machineTokenHash []byte, now time.Time) (Joined, error) {
	var j Joined
	err := s.tx(ctx, func(tx *sql.Tx) error {
		var code, expires, created int64
		var used sql.NullInt64
		err := tx.QueryRowContext(ctx, `SELECT c.id, c.expires_at, c.used_at, p.id, p.name, p.created_at
			FROM install_codes c JOIN players p ON p.id = c.player_id WHERE c.code_hash = ?`, codeHash).
			Scan(&code, &expires, &used, &j.Player.ID, &j.Player.Name, &created)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrNotFound
		case err != nil:
			return err
		case used.Valid:
			return ErrInviteUsed
		case now.UnixMilli() >= expires:
			return ErrInviteExpired
		}
		j.Player.CreatedAt = time.UnixMilli(created).UTC()
		if _, err := tx.ExecContext(ctx, "UPDATE install_codes SET used_at = ? WHERE id = ?", now.UnixMilli(), code); err != nil {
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
		_, err = tx.ExecContext(ctx, "INSERT INTO machines (name, token_hash, created_at, player_id) VALUES (?, ?, ?, ?)",
			j.Machine, machineTokenHash, now.UnixMilli(), j.Player.ID)
		return err
	})
	return j, err
}

// RemoveMachine revokes one of the player's computers: its token stops working and it
// leaves PlayerMachines. The row keeps its name and player_id (reports reach the hero through
// machines.player_id, so the hero's history stays, and the name is not reused: the next
// computer gets a new number). A machine of another player is ErrNotFound.
func (s *Store) RemoveMachine(ctx context.Context, playerID, machineID int64, now time.Time) error {
	return s.expectOne(s.db.ExecContext(ctx, `UPDATE machines SET revoked_at = coalesce(revoked_at, ?)
		WHERE id = ? AND player_id = ? AND revoked_at IS NULL`, now.UnixMilli(), machineID, playerID))
}
