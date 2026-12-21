package store

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"
)

// machineFor gives the player (made if new) a machine with this token hash, through an
// install code.
func machineFor(t *testing.T, s *Store, name string, tok []byte, now time.Time) Joined {
	t.Helper()
	ctx := context.Background()
	ps, _ := s.Players(ctx)
	id := int64(0)
	for _, p := range ps {
		if p.Name == name {
			id = p.ID
		}
	}
	if id == 0 {
		if _, err := s.AddInvite(ctx, name, []byte("inv-"+name), now, now.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		ps, _ = s.Players(ctx)
		for _, p := range ps {
			if p.Name == name {
				id = p.ID
			}
		}
	}
	code := append([]byte("ic-"), tok...)
	if err := s.CreateInstallCode(ctx, id, code, now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	j, err := s.JoinWithInstallCode(ctx, code, tok, now)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func TestAddInvite(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	week := now.Add(7 * 24 * time.Hour)

	created, err := s.AddInvite(ctx, "anna", []byte("code1"), now, week)
	if err != nil || !created {
		t.Fatalf("AddInvite = %v, %v", created, err)
	}
	if created, err = s.AddInvite(ctx, "anna", []byte("code2"), now, week); err != nil || created {
		t.Fatalf("second AddInvite = %v, %v; want an existing player", created, err)
	}
	j := machineFor(t, s, "anna", []byte("tok3"), now)
	if j.Machine != "anna-1" || j.Player.Name != "anna" {
		t.Fatalf("machine = %+v", j)
	}
	m, err := s.MachineByTokenHash(ctx, []byte("tok3"))
	if err != nil || m.Name != "anna-1" {
		t.Fatalf("machine of tok3 = %+v, %v", m, err)
	}
}

func TestDeletePlayer(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	ja := machineFor(t, s, "anna", []byte("ta"), now)
	jb := machineFor(t, s, "bob", []byte("tb"), now)
	ma, _ := s.MachineByTokenHash(ctx, []byte("ta"))
	mb, _ := s.MachineByTokenHash(ctx, []byte("tb"))
	for i, m := range []Machine{ma, mb, ma} {
		r := Report{MachineID: m.ID, Session: "s", Turn: "t" + string(rune('0'+i)), V: 1, Agent: "claude-code",
			Start: now, End: now.Add(time.Minute), Body: "{}", ReceivedAt: now}
		if _, err := s.RecordReport(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if rs, _ := s.PlayerReports(ctx, ja.Player.ID); len(rs) != 2 {
		t.Fatalf("anna has %d reports, want 2", len(rs))
	}

	if n, err := s.DeletePlayerReports(ctx, ja.Player.ID); err != nil || n != 2 {
		t.Fatalf("DeletePlayerReports = %d, %v", n, err)
	}
	if rs, _ := s.PlayerReports(ctx, jb.Player.ID); len(rs) != 1 {
		t.Fatalf("bob's report went too: %d left", len(rs))
	}

	if err := s.DeletePlayer(ctx, ja.Player.ID, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.MachineByTokenHash(ctx, []byte("ta")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted player's token works: %v", err)
	}
	ms, _ := s.Machines(ctx)
	for _, m := range ms {
		if m.Name == "anna-1" {
			t.Fatalf("machine still named after the deleted player: %+v", m)
		}
	}
	// The name is free again.
	if j := machineFor(t, s, "anna", []byte("ta2"), now); j.Machine != "anna-1" {
		t.Fatalf("rejoin = %+v", j)
	}
	if err := s.DeletePlayer(ctx, 999, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown player: %v", err)
	}
}

func TestSignUpGitHub(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)

	a, err := s.SignUpGitHub(ctx, 1, "Anna", now)
	if err != nil || a.Name != "anna" || a.GitHubLogin != "Anna" {
		t.Fatalf("first: %+v, %v", a, err)
	}
	// The same account again (a second callback) gets the same hero, not an error or a copy.
	if again, err := s.SignUpGitHub(ctx, 1, "Anna", now); err != nil || again.ID != a.ID {
		t.Fatalf("repeat: %+v, %v", again, err)
	}
	if b, err := s.SignUpGitHub(ctx, 2, "anna", now); err != nil || b.Name != "anna-2" {
		t.Fatalf("taken name: %+v, %v", b, err)
	}
	// A reserved hero goes to its login only (any case), never to a stranger.
	machineFor(t, s, "bob", []byte("tok"), now)
	if err := s.ReserveForGitHub(ctx, "bob", "RealBob"); err != nil {
		t.Fatal(err)
	}
	if c, err := s.SignUpGitHub(ctx, 3, "bob", now); err != nil || c.Name != "bob-2" {
		t.Fatalf("stranger named bob: %+v, %v", c, err)
	}
	if d, err := s.SignUpGitHub(ctx, 4, "realbob", now); err != nil || d.Name != "bob" || d.GitHubID != 4 {
		t.Fatalf("reserved: %+v, %v", d, err)
	}
	// A bound hero's login is not a reservation.
	if err := s.UpdateGitHubLogin(ctx, a.ID, "anna-new"); err != nil {
		t.Fatal(err)
	}
	if e, err := s.SignUpGitHub(ctx, 5, "anna-new", now); err != nil || e.ID == a.ID {
		t.Fatalf("renamed login: %+v, %v", e, err)
	}
}

func TestNameFromLoginIsAPlayerName(t *testing.T) {
	re := regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,23}$`)
	for _, in := range []string{"", "-", "---", "_", "a_", "-a", "a--b", "A-", "x" + strings.Repeat("-", 38),
		strings.Repeat("a", 23) + "-b", strings.Repeat("9", 39), "ÄÖ", "a.b"} {
		got := NameFromLogin(in)
		if !re.MatchString(got) {
			t.Errorf("NameFromLogin(%q) = %q: not a player name", in, got)
		}
		for _, suf := range []string{"-2", "-10", "-999"} {
			n := got
			if len(n)+len(suf) > 24 {
				n = n[:24-len(suf)]
			}
			if n += suf; !re.MatchString(n) {
				t.Errorf("%q%s: %q: not a player name", in, suf, n)
			}
		}
	}
}
