package store

import (
	"context"
	"errors"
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
