package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFights(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	a := signedUp(t, s, "anna", 1)
	b := signedUp(t, s, "bob", 2)
	s.CreateInstallCode(ctx, a.ID, []byte("ca"), t0, t0.Add(time.Hour))
	s.JoinWithInstallCode(ctx, []byte("ca"), []byte("ta"), t0)
	ma, _ := s.MachineByTokenHash(ctx, []byte("ta"))
	for _, turn := range []string{"t1", "t2"} {
		if _, err := s.RecordReport(ctx, Report{MachineID: ma.ID, Session: "s", Turn: turn, V: 1, Agent: "claude-code",
			Start: t0, End: t0.Add(time.Minute), Body: "{}", ReceivedAt: t0}); err != nil {
			t.Fatal(err)
		}
	}

	h, err := s.HeroState(ctx, a.ID)
	if err != nil || h.Class != "" || h.XP != 0 || len(h.Items) != 0 {
		t.Fatalf("new hero %+v %v", h, err)
	}
	if err := s.SetClass(ctx, a.ID, "blade", ""); err != nil {
		t.Fatal(err)
	}
	c1 := CardKey{"s", "t1"}
	if err := s.RecordFight(ctx, a.ID, c1, true, 100, "weapon", `{"name":"Keen Sword"}`); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordFight(ctx, a.ID, c1, false, 50, "", ""); !errors.Is(err, ErrFought) {
		t.Fatalf("second fight of a card: %v", err)
	}
	if err := s.RecordFight(ctx, a.ID, CardKey{"s", "t2"}, false, 50, "", ""); err != nil {
		t.Fatal(err)
	}
	h, _ = s.HeroState(ctx, a.ID)
	if h.Class != "blade" || h.XP != 150 || h.Items["weapon"] != `{"name":"Keen Sword"}` {
		t.Fatalf("after fights %+v", h)
	}
	// A new item replaces the slot; a class change renames the weapon.
	s.RecordFight(ctx, b.ID, c1, true, 100, "weapon", `{"name":"bob's"}`) // bob's own, no clash
	if err := s.SetClass(ctx, a.ID, "spark", `{"name":"Keen Staff"}`); err != nil {
		t.Fatal(err)
	}
	h, _ = s.HeroState(ctx, a.ID)
	if h.Class != "spark" || h.Items["weapon"] != `{"name":"Keen Staff"}` {
		t.Fatalf("class change %+v", h)
	}
	if hb, _ := s.HeroState(ctx, b.ID); hb.Items["weapon"] != `{"name":"bob's"}` || hb.XP != 100 {
		t.Fatalf("bob %+v", hb)
	}
	f, _ := s.FoughtCards(ctx, a.ID)
	if len(f) != 2 || !f[c1] || f[CardKey{"s", "t2"}] {
		t.Fatalf("fought %v", f)
	}
	if err := s.RecordFight(ctx, 999, CardKey{"x", "y"}, true, 1, "", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown player: %v", err)
	}

	// Pruning: bob's result has no report behind it; anna's do.
	if n, err := s.PruneCardResults(ctx); err != nil || n != 1 {
		t.Fatalf("prune: %d %v", n, err)
	}
	// Deleting the reports deletes the fights (XP and items stay).
	if _, err := s.DeletePlayerReports(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if f, _ := s.FoughtCards(ctx, a.ID); len(f) != 0 {
		t.Fatalf("fights after deleting reports: %v", f)
	}
	// Leave deletes everything.
	if err := s.DeletePlayer(ctx, a.ID, t0); err != nil {
		t.Fatal(err)
	}
	var n int
	s.db.QueryRow("SELECT count(*) FROM hero_items WHERE player_id = ?", a.ID).Scan(&n)
	if n != 0 {
		t.Errorf("items left: %d", n)
	}
	if _, err := s.HeroState(ctx, a.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("hero after leave: %v", err)
	}
}
