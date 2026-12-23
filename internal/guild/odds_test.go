package guild

import (
	"errors"
	"math"
	"testing"
	"time"
)

// The four words follow the enemy's strength, and stay the same for the same guild.
func TestOdds(t *testing.T) {
	seen, last := map[string]bool{}, 1.1
	for d := 1; d < 12; d++ {
		c := Chance(Stats{}, ordinaryWay, "", TierFor(d), "")
		if c > last+0.05 {
			t.Errorf("danger %d: %.2f, better than nearer (%.2f)", d, c, last)
		}
		last = c
		seen[OddsWord(c)] = true
		if again := Chance(Stats{}, ordinaryWay, "", TierFor(d), ""); again != c {
			t.Errorf("danger %d: %.2f, then %.2f", d, c, again)
		}
	}
	for _, w := range []string{Safe, Even, Risky, Hopeless} {
		if !seen[w] {
			t.Errorf("a new guild never sees %q", w)
		}
	}
	if c := Chance(Stats{}, ordinaryWay, "", RuleSets[Gate].Tier, Gate); c != 0 {
		t.Errorf("a guild without nodes wins %.2f at the Shut Gate", c)
	}
}

// The odds learn how the guild's Claude works: one that only reads isn't told what an ordinary one's chances are.
func TestHabits(t *testing.T) {
	near := func(a, b, by float64) bool { return math.Abs(a-b) <= by }
	if w := (&Habits{}).way(); !near(w.Look, 0.28, 0.05) || !near(w.NoTools, 0.12, 0.05) || !near(w.Size, 1, 0.1) {
		t.Errorf("nothing seen yet: %+v", w)
	}
	for _, want := range []Way{{Look: 0.8, Other: 0.05, Fail: 0.02, NoTools: 0.1, Quiet: 0.1, Size: 1}, {Look: 0.1, Ally: 0.05, Fail: 0.5, Size: 1.6}, {Look: 0.3, NoTools: 0.8, Quiet: 0.3, Size: 0.6}} {
		h := &Habits{}
		for _, place := range turnsOf(want)[:20] {
			acts := 0
			for _, e := range place {
				if e.k == End {
					h.endTurn(acts == 0)
					acts = 0
					continue
				}
				h.add(e.k, e.ok)
				if e.k != Prompt && e.k != Quiet {
					acts++
				}
			}
		}
		if w := h.way(); !near(w.Look, want.Look, 0.15) || !near(w.Fail, want.Fail, 0.12) || !near(w.NoTools, want.NoTools, 0.15) || !near(w.Quiet, want.Quiet, 0.2) || !near(w.Size, want.Size, 0.6) {
			t.Errorf("a Claude that works like %+v is taken for %+v", want, w)
		}
	}
}

// Losing must never be the better way (progression-ideas.md 1): a guild earns less XP a turn where it
// loses than where it wins. Land has to be won to be passed, so a guild meets enemies at most a
// little past what it can beat; ten steps are far more than that.
func TestLosingNeverPaysBetter(t *testing.T) {
	t.Parallel()
	for name, s := range map[string]Stats{"no nodes": {}, "a strong guild": {"power": 60, "hp": 20, "armour": 15}} {
		for _, trait := range []string{"", Relentless, Cruel, ThickHide} {
			best, worst, at, beaten := 0.0, 0.0, 0, 1
			for d := 1; d <= beaten+10; d++ {
				xp, turns, won := 0, 0, 0
				for i, events := range turnsOf(ordinaryWay) {
					f := NewFight(s, trait, TierFor(d), int64(i), "")
					for _, e := range events {
						if f.Result == "" {
							f.Play("", e.k, e.ok)
							if e.k == End || f.Result != "" {
								turns++
							}
						}
					}
					xp += XPFor(d, f.Result == "won")
					if f.Result == "won" {
						won++
					}
				}
				rate := float64(xp) / float64(turns)
				if won >= oddsPlays/2 {
					best, beaten = max(best, rate), d
				} else if won < oddsPlays/7 && rate > worst {
					worst, at = rate, d
				}
			}
			if best == 0 || worst >= best {
				t.Errorf("%s against %q: %.2f XP a turn losing at danger %d, at most %.2f where it wins", name, trait, worst, at, best)
			}
			t.Logf("%s against %q: winning %.2f, losing at most %.2f (danger %d; wins up to %d)", name, trait, best, worst, at, beaten)
		}
	}
}

// decide ends the open place as if it had been fought.
func (s *server) decide(won bool) *Decided {
	var d *Decided
	if err := s.change(func(st *State, world func() (*World, error)) error {
		w, err := world()
		if err != nil {
			return err
		}
		if st.Place == nil {
			st.moveOn(w)
		}
		f := st.Place.Fight
		f.Ended = RulesOf(f.Rules).Pushes - 1
		if won {
			f.Foe, f.FoeRaw = 2, 0.001
		} else {
			f.HP = 0.001
		}
		if _, err := st.Event("a", Prompt, true, day, world); err != nil {
			return err
		}
		f.Open["a"].Shell = 0
		o, err := st.Event("a", End, true, day, world)
		d = o.Decided
		return err
	}); err != nil {
		s.t.Fatal(err)
	}
	if d == nil || d.Won != won {
		s.t.Fatalf("wanted won %v, got %+v", won, d)
	}
	return d
}

func (s *server) with(fn func(st *State, w *World)) {
	if err := s.change(func(st *State, world func() (*World, error)) error {
		w, err := world()
		if err == nil {
			fn(st, w)
		}
		return err
	}); err != nil {
		s.t.Fatal(err)
	}
}

// A lost place pays a fifth and helps no building, and the guild steps back to another, safe place.
func TestLossStepsBack(t *testing.T) {
	s := newServer(t, 1)
	for range 6 {
		s.decide(true)
	}
	fed := func() (n int) {
		for _, v := range s.get().Tally.Land {
			n += v
		}
		return n
	}
	if fed() != 6 {
		t.Errorf("6 places won, %d fed a building", fed())
	}
	lost := s.decide(false)
	st := s.get()
	if fed() != 6 {
		t.Error("a lost place fed a building")
	}
	if st.Tally.XP == 0 || st.Tally.Gold != 6*GoldWon+GoldLost {
		t.Errorf("earned in all: %d XP, %d gold", st.Tally.XP, st.Tally.Gold)
	}
	s.with(func(st *State, w *World) {
		p := w.Place(lost.ID)
		if lost.XP != XPFor(p.Danger, true)/5 {
			t.Errorf("a loss paid %d of %d XP", lost.XP, XPFor(p.Danger, true))
		}
		if st.Place.ID == lost.ID {
			t.Error("the same place again")
		}
		if o := st.OddsAt(w, w.Place(st.Place.ID)); o != Safe {
			t.Errorf("stepped back to %s ground", o)
		}
	})
}

// With a target the guild tries another place once after a loss, then goes on toward the target.
func TestLossOnTheWay(t *testing.T) {
	s := newServer(t, 3735928559)
	var far string
	s.with(func(st *State, w *World) {
		r := st.Realm(w)
		for _, id := range r.SeenIDs() {
			if p := w.Place(id); !r.Held[id] && !r.Open(p) && p.Type != "stronghold" {
				far = id
			}
		}
		if err := st.SetTarget(far, w); err != nil {
			t.Fatal(err)
		}
	})
	on := s.get().Place.ID
	s.decide(false)
	if st := s.get(); st.Place.ID == on || st.Target != far {
		t.Errorf("at %s after losing %s, target %q", st.Place.ID, on, st.Target)
	}
	s.decide(true)
	s.with(func(st *State, w *World) {
		if n := st.Realm(w).Toward(w.Place(far)); n == nil || st.Place.ID != n.ID {
			t.Errorf("at %s, not on the way to %s", st.Place.ID, far)
		}
	})
}

// The standing order decides the ground: risky ground is harder than even, and even than safe.
func TestOrders(t *testing.T) {
	s := newServer(t, 20261222)
	for range 25 {
		s.decide(true)
	}
	s.with(func(st *State, w *World) {
		for _, order := range []string{Safe, Even, Risky} {
			if err := st.SetOrder(order, w); err != nil {
				t.Fatal(err)
			}
			if got := st.OddsAt(w, w.Place(st.Place.ID)); got != order {
				t.Errorf("order %s went to %s ground", order, got)
			}
		}
		if err := st.SetOrder("reckless", w); !errors.Is(err, ErrTarget) {
			t.Errorf("an unknown order: %v", err)
		}
	})
}

// A guild that has outgrown all it sees takes the hardest of it, unless it was told to stay safe.
func TestOrdersOutgrown(t *testing.T) {
	s := newServer(t, 20261222)
	for range 25 {
		s.decide(true)
	}
	s.with(func(st *State, w *World) {
		st.Way = nil // an ordinary Claude, not one whose every turn is empty as in s.decide
		r, near, far := st.Realm(w), math.MaxInt, 0
		for _, id := range r.SeenIDs() {
			if p := w.Place(id); p.Type != "stronghold" && r.Open(p) {
				near, far = min(near, p.Danger), max(far, p.Danger)
			}
		}
		if near == far {
			t.Fatal("all open places are as hard: nothing to choose")
		}
		for _, n := range TheTrees.Nodes { // far stronger than anything in sight
			if n.FX["power"] > 0 && len(n.FX) == 1 {
				st.Taken = append(st.Taken, n.ID)
			}
		}
		for _, c := range []struct {
			order string
			want  int
		}{{Even, far}, {Risky, far}, {Safe, near}} {
			if err := st.SetOrder(c.order, w); err != nil {
				t.Fatal(err)
			}
			p := w.Place(st.Place.ID)
			if o := st.OddsAt(w, p); o != Safe {
				t.Fatalf("order %s: %s ground, so not all is outgrown", c.order, o)
			}
			if p.Danger != c.want {
				t.Errorf("order %s went to danger %d, not %d (open: %d to %d)", c.order, p.Danger, c.want, near, far)
			}
		}
	})
}

// gateServer is a guild that stands before the Shut Gate.
func gateServer(t *testing.T, seed uint32) (*server, string) {
	t.Helper()
	s, id := newServer(t, seed), ""
	s.with(func(st *State, w *World) {
		for _, p := range w.Chunk(w.First[0], w.First[1]).Places {
			if w.RulesAt(p) == Gate {
				id = p.ID
			}
		}
		if id == "" {
			t.Fatal("no first stronghold")
		}
		for r := st.Realm(w); !r.Open(w.Place(id)); {
			n := r.Toward(w.Place(id))
			r.Take(n)
			st.Held = append(st.Held, n.ID)
		}
		st.Place = nil
		st.moveOn(w)
	})
	return s, id
}

// A stronghold only starts when the player says so; losing it means winning five other places first.
func TestStrongholdNeedsAWord(t *testing.T) {
	t.Parallel()
	for _, seed := range []uint32{1, 7, 20261222} {
		s, gate := gateServer(t, seed)
		for _, order := range []string{Safe, Even, Risky} {
			s.with(func(st *State, w *World) { st.SetOrder(order, w) })
			for range 8 {
				s.with(func(st *State, w *World) {
					if w.Place(st.Place.ID).Type == "stronghold" {
						t.Fatalf("seed %d: the order %q started a stronghold", seed, order)
					}
				})
				s.decide(true)
			}
		}
		s.with(func(st *State, w *World) {
			if err := st.SetTarget(gate, w); err != nil {
				t.Fatal(err)
			}
			f := st.Place.Fight
			if st.Place.ID != gate || st.Place.Name != "The Shut Gate" || f.Rules != Gate || f.Tier != RuleSets[Gate].Tier || f.Max != 200 {
				t.Fatalf("at the gate: %+v, fight %+v", st.Place, f)
			}
			// a guild that prepares at the gate goes in as it is now
			st.Level = 2
			if err := st.SaveTrees([]string{"h1"}); err != nil || st.Place.Fight.S["hp"] == 0 || st.Place.Fight.Rules != Gate {
				t.Errorf("%v, the waiting fight has %v", err, st.Place.Fight.S)
			}
		})
		d := s.decide(false)
		if d.Why == "" {
			t.Error("a lost stronghold doesn't say why")
		}
		for i := range WinsToRetry {
			s.with(func(st *State, w *World) {
				if err := st.SetTarget(gate, w); !errors.Is(err, ErrTarget) || st.Place.ID == gate {
					t.Errorf("after %d wins the gate can be tried again (%v)", i, err)
				}
			})
			s.decide(true)
		}
		s.with(func(st *State, w *World) {
			if err := st.SetTarget(gate, w); err != nil || st.Place.ID != gate {
				t.Errorf("after five wins: %v, at %s", err, st.Place.ID)
			}
		})
		won := s.decide(true)
		if st := s.get(); won.Why != "" || !contains(st.Held, gate) || !contains(st.Relics, "hinge") || won.XP <= XPFor(1, true) {
			t.Errorf("won %+v, relics %v", won, st.Relics)
		}
	}
}

// A guild stored before strongholds had rules: it could wait at one, fight at one or hold one.
func TestSettleOldGuild(t *testing.T) {
	t.Parallel()
	old := func(st *State, w *World, gate string) { // as the version before stored it
		p := w.Place(gate)
		st.Place = &AtPlace{ID: gate, Name: p.Name, Trait: p.Trait, Danger: p.Danger, Fight: NewFight(st.Stats(), p.Trait, TierFor(p.Danger), 1, "")}
	}
	s, gate := gateServer(t, 7)
	s.with(func(st *State, w *World) {
		old(st, w, gate)
		if next := st.Settle(w); next == nil || next.ID == gate {
			t.Errorf("a guild nobody sent there still waits at the gate: %+v", next)
		}
		st.Target = gate
		old(st, w, gate)
		if st.Settle(w); st.Place.ID != gate || st.Place.Fight.Rules != Gate || st.Place.Pushes != 10 || st.Place.Shell <= 0 {
			t.Errorf("a guild sent there: %+v", st.Place)
		}
		old(st, w, gate)
		st.Place.Fight.Opened = 1
		if st.Settle(w); st.Place.ID != gate || st.Place.Fight.Rules != "" || st.Place.Pushes != Pushes {
			t.Errorf("a fight that has begun was changed: %+v", st.Place)
		}
		st.Place.Fight.Result = "won"
		if d := st.decide(w, time.Now()); d.Relic == "" || len(st.Relics) != 1 {
			t.Errorf("no relic for an old fight won: %+v", d)
		}
		st.Relics = nil
		if st.Settle(w); len(st.Relics) != 1 {
			t.Error("a guild that holds the gate has no relic")
		}
		st.Settle(w)
		if len(st.Relics) != 1 {
			t.Error("the relic was given twice")
		}
	})
	s, gate = gateServer(t, 1)
	s.with(func(st *State, w *World) {
		old(st, w, gate)
		out, err := st.Event("a", Prompt, true, time.Now(), func() (*World, error) { return w, nil })
		if err != nil || out.Next == nil || st.Place.ID == gate || st.Place.Fight.Opened != 1 {
			t.Errorf("the first action after the change: %+v, %v", st.Place, err)
		}
	})
}

func contains(l []string, x string) bool {
	for _, y := range l {
		if x == y {
			return true
		}
	}
	return false
}
