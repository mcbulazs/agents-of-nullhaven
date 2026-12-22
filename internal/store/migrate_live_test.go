package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

// A database as the live server has it at migration 5 (page links, used and unused
// invites, machines of players and a machine with no player) must migrate to 6 and keep
// working: the old machine still authenticates, and its player can sign up and add computers.
func TestMigrateFromVersion5Data(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "live.db")
	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 5; i++ {
		body, err := migrations.ReadFile(fmt.Sprintf("migrations/%03d_%s", i, migrationName(t, i)))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := raw.Exec(string(body)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := raw.Exec("PRAGMA user_version = 5"); err != nil {
		t.Fatal(err)
	}
	now := t0.UnixMilli()
	for _, q := range []string{
		`INSERT INTO players (id, name, link_hash, created_at) VALUES (1, 'anna', x'aa01', ` + fmt.Sprint(now) + `), (2, 'bob', NULL, ` + fmt.Sprint(now) + `)`,
		`INSERT INTO machines (id, name, token_hash, created_at, player_id) VALUES (1, 'anna-1', x'bb01', ` + fmt.Sprint(now) + `, 1), (2, 'old', x'bb02', ` + fmt.Sprint(now) + `, NULL)`,
		`INSERT INTO invites (player_id, code_hash, created_at, expires_at, used_at) VALUES (1, x'cc01', ` + fmt.Sprint(now) + `, ` + fmt.Sprint(now+1e9) + `, ` + fmt.Sprint(now) + `)`,
		`INSERT INTO invites (player_id, code_hash, created_at, expires_at) VALUES (2, x'cc02', ` + fmt.Sprint(now) + `, ` + fmt.Sprint(now+1e9) + `)`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	raw.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatalf("migrate 5 -> 6: %v", err)
	}
	defer s.Close()

	// Old links are gone; players read fine and are private and unbound.
	ps, err := s.Players(ctx)
	if err != nil || len(ps) != 2 || ps[0].GitHubID != 0 {
		t.Fatalf("Players = %+v, %v", ps, err)
	}
	var links int
	s.db.QueryRow("SELECT count(*) FROM players WHERE link_hash IS NOT NULL").Scan(&links)
	if links != 0 {
		t.Fatalf("%d page links survived", links)
	}

	// The old machine's token still works.
	m, err := s.MachineByTokenHash(ctx, []byte{0xbb, 0x01})
	if err != nil || m.Name != "anna-1" || m.Revoked {
		t.Fatalf("old machine = %+v, %v", m, err)
	}
	if ms, err := s.PlayerMachines(ctx, 1); err != nil || len(ms) != 1 || ms[0].Name != "anna-1" {
		t.Fatalf("PlayerMachines = %+v, %v", ms, err)
	}
	if _, err := s.MachineByTokenHash(ctx, []byte{0xbb, 0x02}); err != nil {
		t.Fatalf("player-less machine: %v", err)
	}

	// The invite spent under the old flow stays spent; the unused one still signs bob up.
	if _, err := s.SignUp(ctx, []byte{0xcc, 0x01}, 100, "anna-gh", t0); !errors.Is(err, ErrInviteUsed) {
		t.Fatalf("old used invite: %v", err)
	}
	bob, err := s.SignUp(ctx, []byte{0xcc, 0x02}, 101, "bob-gh", t0)
	if err != nil || bob.Name != "bob" {
		t.Fatalf("sign up bob: %+v, %v", bob, err)
	}
	// Anna gets a fresh invite (no GitHub yet), signs up, and adds a computer.
	if _, err := s.AddInvite(ctx, "anna", []byte("new"), t0, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	anna, err := s.SignUp(ctx, []byte("new"), 100, "anna-gh", t0)
	if err != nil || anna.ID != 1 {
		t.Fatalf("sign up anna: %+v, %v", anna, err)
	}
	if err := s.CreateInstallCode(ctx, anna.ID, []byte("ic"), t0, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	j, err := s.JoinWithInstallCode(ctx, []byte("ic"), []byte("tok"), t0)
	if err != nil || j.Machine != "anna-2" {
		t.Fatalf("join = %+v, %v", j, err)
	}
}

// A database at migration 11 with a hero game in it migrates to 12: the hero's tables and
// columns and the reports are gone, players, machines and guilds stay.
func TestMigrateHeroAway(t *testing.T) {
	path := filepath.Join(t.TempDir(), "live.db")
	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 11; i++ {
		body, err := migrations.ReadFile(fmt.Sprintf("migrations/%03d_%s", i, migrationName(t, i)))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := raw.Exec(string(body)); err != nil {
			t.Fatalf("migration %d: %v", i, err)
		}
	}
	now := fmt.Sprint(t0.UnixMilli())
	for _, q := range []string{
		"PRAGMA user_version = 11",
		`INSERT INTO players (id, name, created_at, class, xp, region, public, guild) VALUES (1, 'anna', ` + now + `, 'blade', 900, 2, 1, 1)`,
		`INSERT INTO machines (id, name, token_hash, created_at, player_id) VALUES (1, 'anna-1', x'bb01', ` + now + `, 1)`,
		`INSERT INTO guilds (player_id, state) VALUES (1, '{"level":3}')`,
		`INSERT INTO hero_items (player_id, slot, item) VALUES (1, 'boots', '{}')`,
		`INSERT INTO maps (player_id, state) VALUES (1, '{}')`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	raw.Close()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("migrate 11 -> 12: %v", err)
	}
	defer s.Close()
	for _, table := range []string{"reports", "card_results", "hero_items", "hero_passives", "maps", "fight_log"} {
		var n int
		s.db.QueryRow("SELECT count(*) FROM sqlite_master WHERE name = ?", table).Scan(&n)
		if n != 0 {
			t.Errorf("table %s still there", table)
		}
	}
	if _, err := s.db.Exec("SELECT class FROM players"); err == nil {
		t.Error("players.class still there")
	}
	ctx := context.Background()
	if on, err := s.GuildOn(ctx, 1); err != nil || !on {
		t.Errorf("guild switch lost: %v %v", on, err)
	}
	if st, _, err := s.Guild(ctx, 1, false); err != nil || st != `{"level":3}` {
		t.Errorf("guild lost: %q %v", st, err)
	}
	if m, err := s.MachineByTokenHash(ctx, []byte{0xbb, 0x01}); err != nil || m.Name != "anna-1" {
		t.Errorf("machine lost: %+v %v", m, err)
	}
}

func migrationName(t *testing.T, n int) string {
	t.Helper()
	names, err := migrations.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	return names[n-1].Name()[4:]
}
