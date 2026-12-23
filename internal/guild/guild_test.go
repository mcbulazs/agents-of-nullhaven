package guild

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"
)

// server keeps a guild the way the real one will: the state as JSON, the map as stored chunks,
// both loaded for every event and saved after it.
type server struct {
	t      *testing.T
	state  []byte
	chunks map[[2]int][]byte
	loads  int
}

func newServer(t *testing.T, seed uint32) *server {
	b, _ := json.Marshal(NewState(seed))
	return &server{t: t, state: b, chunks: map[[2]int][]byte{}}
}

func (s *server) change(fn func(st *State, world func() (*World, error)) error) error {
	var st State
	if err := json.Unmarshal(s.state, &st); err != nil {
		s.t.Fatal(err)
	}
	var w *World
	world := func() (*World, error) {
		if w == nil {
			s.loads++
			var stored []*Chunk
			for _, b := range s.chunks {
				var c Chunk
				if err := json.Unmarshal(b, &c); err != nil {
					return nil, err
				}
				stored = append(stored, &c)
			}
			w = NewWorld(st.Seed, DefaultWorld, stored)
		}
		return w, nil
	}
	if err := fn(&st, world); err != nil {
		return err
	}
	if w != nil {
		for k := range w.Touched {
			b, _ := json.Marshal(w.GetChunk(k[0], k[1]))
			s.chunks[k] = b
		}
	}
	s.state, _ = json.Marshal(&st)
	return nil
}

func (s *server) get() State {
	var st State
	json.Unmarshal(s.state, &st)
	return st
}

var day = time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)

// turn plays one turn of an adventurer and returns what was decided in it.
func (s *server) turn(adv string, kinds ...string) []*Decided {
	var out []*Decided
	for _, k := range append(append([]string{Prompt}, kinds...), End) {
		ok := true
		if k == "fail" {
			k, ok = Strike, false
		}
		if err := s.change(func(st *State, world func() (*World, error)) error {
			o, err := st.Event(adv, k, ok, day, world)
			if o.Decided != nil {
				out = append(out, o.Decided)
			}
			return err
		}); err != nil {
			s.t.Fatal(err)
		}
	}
	return out
}

func TestGuildPlays(t *testing.T) {
	s := newServer(t, 20261222)
	var decided []*Decided
	for i := 0; i < 60; i++ {
		decided = append(decided, s.turn("a", Look, Strike, Quiet, Strike, Other, Strike)...)
	}
	st := s.get()
	if len(decided) < 12 || st.Tally.Pushes != 60 || st.Tally.Won+st.Tally.Lost != len(decided) {
		t.Fatalf("60 turns: %d decided, tally %+v", len(decided), st.Tally)
	}
	if st.Tally.Won == 0 || len(st.Held) != st.Tally.Won {
		t.Errorf("won %d, held %v", st.Tally.Won, st.Held)
	}
	xp := 0
	for _, d := range decided {
		xp += d.XP
	}
	got := st.XP
	for l := 1; l < st.Level; l++ {
		got += XPNeeded(l)
	}
	if got != xp || st.Level < 3 || st.Points() != st.Level-1 {
		t.Errorf("xp %d in, level %d with %d xp: %d; points %d", xp, st.Level, st.XP, got, st.Points())
	}
	if st.Tally.Days["2026-12-22"] != len(decided) || len(st.Adventurers) != 1 || st.Adventurers["a"].Pushes != 60 {
		t.Errorf("tally %+v, adventurers %+v", st.Tally, st.Adventurers)
	}
	if st.Place == nil || st.Place.Fight.Opened > 4 {
		t.Error("the next place should be waiting")
	}
	// fights don't load the map; only moving on does
	if s.loads > len(decided)+1 {
		t.Errorf("the map was loaded %d times for %d places", s.loads, len(decided))
	}
}

func TestGuildLostPlace(t *testing.T) {
	s := newServer(t, 1)
	s.change(func(st *State, world func() (*World, error)) error {
		st.Event("a", Prompt, true, day, world)
		st.Place.Fight.Tier, st.Place.Fight.HP = 5, 1 // hopeless
		return nil
	})
	first := s.get().Place.ID
	d := s.turn("a", "fail", Strike)
	if len(d) != 1 || d[0].Won || d[0].XP != XPFor(1, false) || s.get().Place.ID == first {
		t.Fatalf("%+v, now at %s (was %s)", d, s.get().Place.ID, first)
	}
}

func TestGuildTarget(t *testing.T) {
	s := newServer(t, 3735928559)
	s.turn("a", Strike)
	var far string
	s.change(func(st *State, world func() (*World, error)) error {
		w, _ := world()
		r := st.Realm(w)
		for _, id := range r.SeenIDs() {
			if !r.Held[id] && !r.Open(w.Place(id)) {
				far = id
			}
		}
		if err := st.SetTarget("nowhere", w); err == nil {
			t.Error("an unknown place can be aimed at")
		}
		// a push has begun here, so the guild stays until the place is decided
		was := st.Place.ID
		if err := st.SetTarget(far, w); err != nil || st.Place.ID != was {
			t.Errorf("%v, moved to %s", err, st.Place.ID)
		}
		return nil
	})
	for i := 0; i < 4; i++ {
		s.turn("a", Strike)
	}
	st := s.get()
	s.change(func(st *State, world func() (*World, error)) error {
		w, _ := world()
		if want := st.Realm(w).Toward(w.Place(far)); want == nil || st.Place.ID != want.ID {
			t.Errorf("moved to %s, not toward %s", st.Place.ID, far)
		}
		return nil
	})
	if st.Target != far {
		t.Errorf("target %q", st.Target)
	}
}

func TestGuildTrees(t *testing.T) {
	st := NewState(1)
	if err := st.SaveTrees([]string{"h1"}); !errors.Is(err, ErrTrees) {
		t.Error("a node with no points")
	}
	st.Level, st.Gold = 4, 3
	if err := st.SaveTrees([]string{"h1", "u_smithy", "s1"}); err != nil || st.Points() != 0 || st.Stats()["hp"] != TheTrees.Node("h1").FX["hp"]+TheTrees.Node("s1").FX["hp"] {
		t.Fatalf("%v, points %d, stats %v", err, st.Points(), st.Stats())
	}
	if err := st.SaveTrees([]string{"h1", "s1"}); !errors.Is(err, ErrTrees) {
		t.Error("a build that doesn't hang together")
	}
	if err := st.SaveTrees([]string{"h1"}); !errors.Is(err, ErrTrees) || st.Gold != 3 {
		t.Errorf("giving back two costs 4 gold, there are 3: %v, gold %d", err, st.Gold)
	}
	if err := st.SaveTrees([]string{"h1", "u_smithy"}); err != nil || st.Gold != 1 {
		t.Errorf("%v, gold %d", err, st.Gold)
	}
	// changes count from the next place
	s := newServer(t, 1)
	s.change(func(st *State, world func() (*World, error)) error {
		st.Event("a", Prompt, true, day, world)
		st.Level = 2
		if err := st.SaveTrees([]string{"h1"}); err != nil || st.Place.Fight.S["hp"] != 0 {
			t.Errorf("%v %v", err, st.Place.Fight.S)
		}
		return nil
	})
}

func TestGuildTogether(t *testing.T) {
	s := newServer(t, 7)
	// two sessions interleave: every action of a is followed by one of b
	a := []string{Prompt, Look, Strike, Strike, End}
	for round := 0; round < 5; round++ {
		for i := range a {
			for _, adv := range []string{"a", "b"} {
				if err := s.change(func(st *State, world func() (*World, error)) error {
					_, err := st.Event(adv, a[i], true, day, world)
					return err
				}); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	st := s.get()
	// a's push ends the first place in round 3 (the fifth); b's push there is cut, and the rest of b's
	// turn is a push at the next place. There the enemy falls to the fourth push, a's in round 5, and b
	// is cut again: 6 pushes begun at the first, 5 at the second, 1 at the third
	if st.Tally.Pushes != 12 || st.Tally.Won+st.Tally.Lost != 2 || len(st.Adventurers) != 2 {
		t.Fatalf("tally %+v, %d adventurers", st.Tally, len(st.Adventurers))
	}
	if st.Adventurers["a"].Name == st.Adventurers["b"].Name {
		t.Error("two adventurers with one name")
	}
}

func TestAdventurerNames(t *testing.T) {
	taken := map[string]bool{}
	for i := 0; i < 500; i++ {
		n := AdventurerName(string(rune('a'+i%26))+string(rune(i)), taken)
		if taken[n] {
			t.Fatalf("%s twice", n)
		}
		taken[n] = true
	}
}

func TestGuildBadEvent(t *testing.T) {
	st := NewState(1)
	if _, err := st.Event("a", "rm -rf", true, day, nil); err == nil {
		t.Error("an unknown kind was played")
	}
}

func TestGuildForgets(t *testing.T) {
	s := newServer(t, 1)
	for i := 0; i < maxAdventurers+30; i++ {
		s.change(func(st *State, world func() (*World, error)) error {
			_, err := st.Event(fmt.Sprintf("%032x", i), Prompt, true, day.Add(time.Duration(i)*time.Minute), world)
			return err
		})
	}
	st := s.get()
	if len(st.Adventurers) != maxAdventurers || st.Adventurers[fmt.Sprintf("%032x", 0)] != nil {
		t.Errorf("%d adventurers, the first kept: %v", len(st.Adventurers), st.Adventurers[fmt.Sprintf("%032x", 0)] != nil)
	}
	// a month later the old ones are gone
	s.change(func(st *State, world func() (*World, error)) error {
		_, err := st.Event("new", Prompt, true, day.Add(40*24*time.Hour), world)
		return err
	})
	if n := len(s.get().Adventurers); n != 1 {
		t.Errorf("%d after a month", n)
	}
}

// Silence before an action is played as quiet beats: one after 12 s, two after 24 s, three after
// 48 s, never more than 8; none before a prompt (no push is open) and none without a gap.
func TestGuildQuietFromGaps(t *testing.T) {
	s := newServer(t, 7)
	at := day
	quiets := func(k string, gap time.Duration) int {
		at = at.Add(gap)
		n := 0
		if err := s.change(func(st *State, world func() (*World, error)) error {
			o, err := st.Event("a", k, true, at, world)
			for _, b := range o.Beats {
				if b.B == Quiet {
					n++
				}
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := quiets(Prompt, time.Hour); n != 0 {
		t.Errorf("prompt after an hour: %d quiet", n)
	}
	for _, c := range []struct {
		gap  time.Duration
		want int
	}{{time.Second, 0}, {13 * time.Second, 1}, {25 * time.Second, 2}, {49 * time.Second, 2}, {time.Hour, 2}} {
		if n := quiets(Look, c.gap); n != c.want { // a tool's own run and waits for the user count at most 2
			t.Errorf("look after %v: %d quiet, want %d", c.gap, n, c.want)
		}
	}
	if n := quiets(End, 49*time.Second); n != 3 {
		t.Errorf("end after 49 s: %d quiet, want 3", n)
	}
	quiets(Prompt, time.Second)
	if n := quiets(End, time.Hour); n != 8 {
		t.Errorf("end after an hour: %d quiet, want 8", n)
	}
}

// An action that arrives after its turn's end (hook calls race) opens no push.
func TestGuildLateAction(t *testing.T) {
	s := newServer(t, 7)
	s.turn("a", Look, Strike)
	play := func(k string) []Beat {
		var beats []Beat
		s.change(func(st *State, world func() (*World, error)) error {
			o, err := st.Event("a", k, true, day, world)
			beats = o.Beats
			return err
		})
		return beats
	}
	if b := play(Look); len(b) != 0 {
		t.Errorf("a late look played %v", b)
	}
	if b := play(Strike); len(b) != 0 {
		t.Errorf("a strike from an unknown turn played %v", b)
	}
	st := s.get()
	if len(st.Place.Fight.Open) != 0 || st.Tally.Events != 4 {
		t.Errorf("open pushes %v, events %d", st.Place.Fight.Open, st.Tally.Events)
	}
	if b := play(Prompt); len(b) == 0 {
		t.Error("the next prompt should open a push")
	}
}
