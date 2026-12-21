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
	if err := s.RecordFight(ctx, a.ID, c1, FightResult{Win: true, XP: 100, Slot: "weapon", Item: `{"name":"Keen Sword"}`}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordFight(ctx, a.ID, c1, FightResult{XP: 50}); !errors.Is(err, ErrFought) {
		t.Fatalf("second fight of a card: %v", err)
	}
	if err := s.RecordFight(ctx, a.ID, CardKey{"s", "t2"}, FightResult{XP: 50}); err != nil {
		t.Fatal(err)
	}
	h, _ = s.HeroState(ctx, a.ID)
	if h.Class != "blade" || h.XP != 150 || h.Items["weapon"] != `{"name":"Keen Sword"}` {
		t.Fatalf("after fights %+v", h)
	}
	// A new item replaces the slot; a class change renames the weapon.
	s.RecordFight(ctx, b.ID, c1, FightResult{Win: true, XP: 100, Slot: "weapon", Item: `{"name":"bob's"}`}) // bob's own, no clash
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
	if err := s.RecordFight(ctx, 999, CardKey{"x", "y"}, FightResult{Win: true, XP: 1}); !errors.Is(err, ErrNotFound) {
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

func TestRegionsAndPassives(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	a, _ := s.SignUpGitHub(ctx, 1, "anna", time.Unix(0, 0))
	if err := s.SetClass(ctx, a.ID, "bow", ""); err != nil {
		t.Fatal(err)
	}
	h, _ := s.HeroState(ctx, a.ID)
	if h.Region != 0 || len(h.Passives) != 0 {
		t.Fatalf("new hero %+v", h)
	}
	// A gatekeeper win opens region 1; a later lower number never closes it.
	if err := s.RecordFight(ctx, a.ID, CardKey{"s", "g"}, FightResult{Win: true, XP: 100, Opens: 1}); err != nil {
		t.Fatal(err)
	}
	s.RecordFight(ctx, a.ID, CardKey{"s", "h"}, FightResult{XP: 50})
	if h, _ = s.HeroState(ctx, a.ID); h.Region != 1 || h.XP != 150 {
		t.Fatalf("after the gate %+v", h)
	}
	// One passive per class and level; another class keeps its own.
	if err := s.SetPassive(ctx, a.ID, "bow", 0, "eagle"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPassive(ctx, a.ID, "bow", 0, "quickdraw"); !errors.Is(err, ErrPicked) {
		t.Errorf("second pick: %v", err)
	}
	s.SetPassive(ctx, a.ID, "blade", 0, "iron")
	if h, _ = s.HeroState(ctx, a.ID); h.Passives[0] != "eagle" || len(h.Passives) != 1 {
		t.Errorf("bow passives %v", h.Passives)
	}
	s.SetClass(ctx, a.ID, "blade", "")
	if h, _ = s.HeroState(ctx, a.ID); h.Passives[0] != "iron" || h.Region != 1 {
		t.Errorf("blade %+v", h)
	}
	if err := s.SetPassive(ctx, 999, "bow", 0, "eagle"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown player: %v", err)
	}
	// Leave deletes them.
	if err := s.DeletePlayer(ctx, a.ID, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	var n int
	s.db.QueryRow("SELECT count(*) FROM hero_passives").Scan(&n)
	if n != 0 {
		t.Errorf("%d passives left", n)
	}
}

func TestFightLog(t *testing.T) {
	s := openTest(t)
	ctx := t.Context()
	for _, e := range []string{`{"n":1}`, `{"n":2}`} {
		if err := s.AddFightLog(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.FightLog(ctx)
	if err != nil || len(got) != 2 || got[0] != `{"n":1}` {
		t.Fatalf("fight log %v %v", got, err)
	}
	// past the cap the oldest go
	if _, err := s.db.Exec(`UPDATE fight_log SET id = id + ? WHERE entry = '{"n":2}'`, FightLogCap); err != nil {
		t.Fatal(err)
	}
	if err := s.AddFightLog(ctx, `{"n":3}`); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.FightLog(ctx); len(got) != 2 || got[0] != `{"n":2}` {
		t.Errorf("after the cap: %v", got)
	}
}
