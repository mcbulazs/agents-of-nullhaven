package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestInviteAndJoin(t *testing.T) {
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

	j, err := s.Join(ctx, []byte("code1"), []byte("tok1"), []byte("link1"), now)
	if err != nil {
		t.Fatal(err)
	}
	if j.Machine != "anna-1" || !j.NewLink || j.Player.Name != "anna" {
		t.Fatalf("first join = %+v", j)
	}
	if _, err := s.Join(ctx, []byte("code1"), []byte("tok9"), []byte("link9"), now); !errors.Is(err, ErrInviteUsed) {
		t.Fatalf("reused code: %v", err)
	}
	if _, err := s.Join(ctx, []byte("nope"), []byte("tok9"), []byte("link9"), now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown code: %v", err)
	}
	if _, err := s.Join(ctx, []byte("code2"), []byte("tok2"), []byte("link2"), week.Add(time.Second)); !errors.Is(err, ErrInviteExpired) {
		t.Fatalf("expired code: %v", err)
	}

	s.AddInvite(ctx, "anna", []byte("code3"), now, week)
	j, err = s.Join(ctx, []byte("code3"), []byte("tok3"), []byte("link3"), now)
	if err != nil || j.Machine != "anna-2" || j.NewLink {
		t.Fatalf("second machine = %+v, %v; want anna-2 keeping the first link", j, err)
	}
	p, err := s.PlayerByLinkHash(ctx, []byte("link1"))
	if err != nil || p.Name != "anna" {
		t.Fatalf("PlayerByLinkHash = %+v, %v", p, err)
	}
	if _, err := s.PlayerByLinkHash(ctx, []byte("link3")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a later join's link must not work: %v", err)
	}
	m, err := s.MachineByTokenHash(ctx, []byte("tok3"))
	if err != nil || m.Name != "anna-2" {
		t.Fatalf("machine of tok3 = %+v, %v", m, err)
	}

	if err := s.SetPlayerLink(ctx, "anna", []byte("link4")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PlayerByLinkHash(ctx, []byte("link1")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("old link still works after a new one: %v", err)
	}
}

func TestDeletePlayer(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	s.AddInvite(ctx, "anna", []byte("a"), now, now.Add(time.Hour))
	s.AddInvite(ctx, "bob", []byte("b"), now, now.Add(time.Hour))
	ja, _ := s.Join(ctx, []byte("a"), []byte("ta"), []byte("la"), now)
	jb, _ := s.Join(ctx, []byte("b"), []byte("tb"), []byte("lb"), now)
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
	if _, err := s.PlayerByLinkHash(ctx, []byte("la")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted player's link works: %v", err)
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
	s.AddInvite(ctx, "anna", []byte("a2"), now, now.Add(time.Hour))
	if j, err := s.Join(ctx, []byte("a2"), []byte("ta2"), []byte("la2"), now); err != nil || j.Machine != "anna-1" || !j.NewLink {
		t.Fatalf("rejoin = %+v, %v", j, err)
	}
	if err := s.DeletePlayer(ctx, 999, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown player: %v", err)
	}
}
