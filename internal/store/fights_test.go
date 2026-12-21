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
	// a map and a fight's gains are stored together
	fight := func(id int64, state string, r FightResult) error {
		return s.ChangeMap(ctx, id, func(string, int) (string, *FightResult, error) { return state, &r, nil })
	}
	read := func(id int64) (got string, region int) {
		s.ChangeMap(ctx, id, func(st string, r int) (string, *FightResult, error) { got, region = st, r; return "", nil, nil })
		return got, region
	}
	if st, r := read(a.ID); st != "" || r != 0 {
		t.Fatalf("no map yet: %q %d", st, r)
	}
	if err := fight(a.ID, `{"depth":1,"waiting":[1],"used":["x"]}`, FightResult{XP: 100, Slot: "weapon", Item: `{"name":"Keen Sword"}`}); err != nil {
		t.Fatal(err)
	}
	if err := fight(a.ID, "", FightResult{XP: 50}); err != nil {
		t.Fatal(err)
	}
	if st, _ := read(a.ID); st != `{"depth":1,"waiting":[1],"used":["x"]}` {
		t.Errorf("an empty state changed the map: %s", st)
	}
	// an error stores nothing
	boom := errors.New("boom")
	if err := s.ChangeMap(ctx, a.ID, func(string, int) (string, *FightResult, error) { return `{}`, &FightResult{XP: 1000}, boom }); err != boom {
		t.Errorf("change's error: %v", err)
	}
	h, _ = s.HeroState(ctx, a.ID)
	if h.Class != "blade" || h.XP != 150 || h.Items["weapon"] != `{"name":"Keen Sword"}` {
		t.Fatalf("after fights %+v", h)
	}
	// A new item replaces the slot; a class change renames the weapon.
	fight(b.ID, `{"b":1}`, FightResult{XP: 100, Slot: "weapon", Item: `{"name":"bob's"}`}) // bob's own, no clash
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
	if err := fight(999, `{}`, FightResult{XP: 1}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown player: %v", err)
	}

	// Results from before the map: bob's has no report behind it, anna's has.
	for _, q := range []string{"INSERT INTO card_results VALUES (1, 's', 't1', 1)", "INSERT INTO card_results VALUES (2, 's', 't1', 1)"} {
		if _, err := s.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := s.PruneCardResults(ctx); err != nil || n != 1 {
		t.Fatalf("prune: %d %v", n, err)
	}
	if f, _ := s.FoughtCards(ctx, a.ID); len(f) != 1 || !f[CardKey{"s", "t1"}] {
		t.Fatalf("fought %v", f)
	}
	// Deleting the reports deletes what leans on them; the map, XP and items stay.
	if _, err := s.DeletePlayerReports(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if f, _ := s.FoughtCards(ctx, a.ID); len(f) != 0 {
		t.Fatalf("fights after deleting reports: %v", f)
	}
	if st, _ := read(a.ID); st != `{"depth":1}` {
		t.Errorf("the map after deleting reports: %s", st)
	}
	if st, _ := read(b.ID); st != `{"b":1}` {
		t.Errorf("bob's map: %s", st)
	}
	// Leave deletes everything.
	if err := s.DeletePlayer(ctx, a.ID, t0); err != nil {
		t.Fatal(err)
	}
	var n int
	s.db.QueryRow("SELECT (SELECT count(*) FROM hero_items WHERE player_id = ?1) + (SELECT count(*) FROM maps WHERE player_id = ?1)", a.ID).Scan(&n)
	if n != 0 {
		t.Errorf("items or maps left: %d", n)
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
	for _, r := range []FightResult{{XP: 100, Opens: 1}, {XP: 50}} {
		if err := s.ChangeMap(ctx, a.ID, func(string, int) (string, *FightResult, error) { return "", &r, nil }); err != nil {
			t.Fatal(err)
		}
	}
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
