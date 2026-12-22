package world

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/mcbulazs/tokenworks/internal/fight"
)

var first = Find{Ref: "", Kind: "boss", Seed: 1}

func all(string) bool { return true }

// turns makes n finds with their own refs and seeds.
var made uint32 = 100

func turns(n int) (out []Find) {
	for range n {
		made++
		out = append(out, Find{Ref: fmt.Sprint(made), Kind: []string{"boss", "swarm", "explore", "waves"}[made%4], Seed: made})
	}
	return out
}

func win(t *testing.T, s *State, region int, key string) Outcome {
	t.Helper()
	o, err := s.Fight(region, key, s.Boards[region].Found[key].Seed, true, false)
	if err != nil {
		t.Fatalf("%s: %v (%s)", key, err, s.Status(region, key))
	}
	return o
}

func TestHandmadeMaps(t *testing.T) {
	want := []struct{ places, shortest int }{{8, 5}, {20, 12}}
	if len(maps.Maps) != len(want) || Last != len(fight.Regions())-1 {
		t.Fatalf("%d maps, last %d", len(maps.Maps), Last)
	}
	for i, m := range maps.Maps {
		if len(m.Places) != want[i].places || len(m.shortest()) != want[i].shortest {
			t.Errorf("map %d: %d places, shortest %v", i, len(m.Places), m.shortest())
		}
		check(t, m)
		for _, p := range m.Places {
			if p.Name == "" || len(m.around(p.Key)) == 0 {
				t.Errorf("map %d: %+v", i, p)
			}
		}
	}
}

// check holds for every map: all places reached, one gatekeeper and one shrine, valid types.
func check(t *testing.T, m *Map) {
	t.Helper()
	d, count, keys := m.steps(Camp), map[string]int{}, map[string]bool{}
	for _, p := range m.Places {
		count[p.Type]++
		if keys[p.Key] {
			t.Errorf("%s twice", p.Key)
		}
		keys[p.Key] = true
		if _, ok := d[p.Key]; !ok {
			t.Errorf("%s can't be reached", p.Key)
		}
		if _, ok := m.steps(p.Key)[GateKey]; !ok {
			t.Errorf("%s leads nowhere", p.Key)
		}
		if (p.Type == Slot) != slices.Contains(fight.Slots, p.Slot) || (p.Type == Hard) != slices.Contains(Conditions, p.Cond) {
			t.Errorf("place %+v", p)
		}
	}
	if count[Gate] != 1 || count[Shrine] != 1 {
		t.Errorf("types %v", count)
	}
	for _, p := range m.Paths {
		if (p[0] != Camp && !keys[p[0]]) || !keys[p[1]] {
			t.Errorf("path %v", p)
		}
	}
}

func TestEdgeMaps(t *testing.T) {
	for seed := range uint64(1000) {
		m := makeEdge(seed, int(seed%5))
		check(t, m)
		if len(m.next[Camp]) < 2 || len(m.shortest()) != 8 {
			t.Fatalf("seed %d: starts %v, shortest %v", seed, m.next[Camp], m.shortest())
		}
		names := map[string]bool{}
		for _, p := range m.Places {
			if p.Name == "" || names[p.Name] {
				t.Fatalf("seed %d: name %q", seed, p.Name)
			}
			names[p.Name] = true
		}
		for _, p := range m.Paths { // no crossing paths
			var a, b, step int
			if n, _ := fmt.Sscanf(p[0]+" "+p[1], "e%1d%1d", &step, &a); n != 2 {
				continue
			}
			if n, _ := fmt.Sscanf(p[1], "e%1d%1d", &step, &b); n != 2 || a == b {
				continue
			}
			if slices.Contains(m.Paths, [2]string{fmt.Sprintf("e%d%d", step-1, b), fmt.Sprintf("e%d%d", step, a)}) {
				t.Fatalf("seed %d: %v crosses", seed, p)
			}
		}
	}
	a, _ := json.Marshal(makeEdge(5, 1))
	b, _ := json.Marshal(makeEdge(5, 1))
	c, _ := json.Marshal(makeEdge(5, 2))
	if string(a) != string(b) || string(a) == string(c) {
		t.Error("the same seed and depth must give the same map, another depth another one")
	}
}

func TestNew(t *testing.T) {
	s := New(9, 0, first)
	if !s.CanFight(0, "ford") || s.Top() != 0 {
		t.Error("a new player fights at the first place")
	}
	s = New(9, 1, first)
	if s.Top() != 1 || len(s.Boards[0].Taken) != 5 || s.Status(0, GateKey) != Taken || s.Status(0, "crypt") != Fogged || len(s.Boards[1].Taken) != 0 {
		t.Errorf("one region passed: %+v", s.Boards)
	}
	if s = New(9, 2, first); s.Top() != Last || len(s.Boards[1].Taken) != 12 || s.Status(Last, GateKey) != Fogged {
		t.Errorf("both passed: %+v", s.Boards)
	}
}

func TestScouting(t *testing.T) {
	s := New(9, 0, first)
	s.Apply(turns(1), false, all)
	if s.Status(0, "mill") != Found {
		t.Errorf("found %v", s.Boards[0].Found)
	}
	if err := s.Point(0, "farm"); err != nil {
		t.Fatal(err)
	}
	s.Apply(turns(1), false, all)
	if s.Status(0, "farm") != Found || s.Head != nil {
		t.Errorf("the order: %v %v", s.Boards[0].Found, s.Head)
	}
	// nothing in reach is fogged: finds wait, at most MaxWaiting, the newest kept
	more := turns(14)
	s.Apply(more, false, all)
	if len(s.Waiting) != MaxWaiting || s.Waiting[9].Ref != more[13].Ref {
		t.Errorf("waiting %v", s.Waiting)
	}
	if s.Apply(more, false, all); len(s.Waiting) != MaxWaiting {
		t.Error("a turn counts once")
	}
	// a win opens fog; the oldest find in waiting is used at once
	oldest := s.Waiting[0]
	win(t, s, 0, "ford")
	if len(s.Waiting) != MaxWaiting-3 || s.Boards[0].Found["shrine"].Ref != oldest.Ref {
		t.Errorf("after a win: %v, waiting %d", s.Boards[0].Found, len(s.Waiting))
	}
	if s.CanFight(0, "orchard") || !s.CanFight(0, "mill") {
		t.Error("only places next to held land can be fought")
	}
	if err := s.Point(0, "mill"); err != ErrNoScout {
		t.Errorf("pointing at a found place: %v", err)
	}
	if err := s.Point(1, GateKey); err != ErrNoPlace {
		t.Errorf("pointing at a closed region: %v", err)
	}
	s.Forget()
	if len(s.Waiting) != 0 || len(s.Boards[0].Found) == 0 {
		t.Error("forget drops the finds in waiting only")
	}
	if s.Apply(nil, false, func(string) bool { return false }); len(s.Used) != 0 {
		t.Error("turns without a report are forgotten")
	}
}

func TestPersonality(t *testing.T) {
	found := func(patient bool) map[string]Find {
		s := New(9, 1, first)
		s.Apply(turns(2), patient, all)
		win(t, s, 1, "milestone")
		s.Apply(turns(1), patient, all)
		return s.Boards[1].Found
	}
	if f := found(false); len(f["toll"].Kind) == 0 {
		t.Errorf("a direct hero goes deeper: %v", f)
	}
	if f := found(true); len(f["marsh"].Kind) == 0 {
		t.Errorf("a patient hero looks around first: %v", f)
	}
}

func TestLoss(t *testing.T) {
	s := New(9, 0, first)
	if _, err := s.Fight(0, "ford", 77, true, false); err != ErrNotOpen {
		t.Error("another encounter than the one there")
	}
	o, err := s.Fight(0, "ford", 1, false, false)
	if err != nil || !o.Lost || s.Status(0, "ford") != Fogged {
		t.Errorf("lost: %+v %v %s", o, err, s.Status(0, "ford"))
	}
	tn := turns(1)
	s.Apply(tn, false, all)
	if s.Boards[0].Found["ford"].Ref != tn[0].Ref {
		t.Errorf("nothing to play, so the next turn finds the ford again: %v", s.Boards[0].Found)
	}
	// with a find in waiting, the place is found again at once
	s.Apply(turns(3), false, all)
	n := len(s.Waiting)
	if _, err := s.Fight(0, "ford", tn[0].Seed, false, false); err != nil || s.Status(0, "ford") != Found || len(s.Waiting) != n-1 {
		t.Errorf("waiting %d → %d, %v", n, len(s.Waiting), err)
	}
}

func TestGateAndShrine(t *testing.T) {
	s := New(9, 0, first)
	for _, k := range []string{"ford", "mill", "shrine"} {
		s.Apply(turns(6), false, all)
		win(t, s, 0, k)
	}
	if !s.Blessed(0) {
		t.Error("the shrine's gift")
	}
	s.Apply(turns(9), false, all)
	win(t, s, 0, "tower")
	if f := s.Boards[0].Found[GateKey]; f.Kind != "boss" || f.Twist != "" {
		t.Errorf("the gatekeeper is a Boss: %+v", f)
	}
	if o := win(t, s, 0, GateKey); o.Opens != 1 || s.Top() != 1 || s.Blessed(0) {
		t.Errorf("%+v, top %d", o, s.Top())
	}
	// skipped places stay open: point the hero back at one
	s.Apply(turns(12), false, all)
	for _, k := range []string{"crypt", "farm"} {
		if s.Status(0, k) == Fogged {
			if err := s.Point(0, k); err != nil {
				t.Fatal(err)
			}
			s.Apply(turns(1), false, all)
		}
		if s.Status(0, k) != Found {
			t.Errorf("%s: %s", k, s.Status(0, k))
		}
	}
}

// Whole games with random choices: always something to fight after a turn, no find lost to a
// closed branch, and the map survives being stored.
func reload(t *testing.T, s *State) *State {
	t.Helper()
	b, _ := json.Marshal(s)
	s = &State{}
	if err := json.Unmarshal(b, s); err != nil {
		t.Fatal(err)
	}
	return s
}

// What a closing road gives back outlives older finds when more than ten wait.
func TestReleasedFindsStay(t *testing.T) {
	s := New(3, 2, first)
	s.Apply(turns(40), false, all)
	var open []string
	for _, p := range s.Map(2).Places {
		if s.CanFight(2, p.Key) {
			open = append(open, p.Key)
		}
	}
	if len(open) < 2 || len(s.Waiting) != MaxWaiting {
		t.Fatalf("open %v, %d waiting", open, len(s.Waiting))
	}
	other := s.Boards[2].Found[open[1]]
	if _, err := s.Fight(2, open[0], s.Boards[2].Found[open[0]].Seed, true, false); err != nil {
		t.Fatal(err)
	}
	kept := slices.Contains(s.Waiting, other)
	for _, f := range s.Boards[2].Found {
		kept = kept || f == other
	}
	if !kept {
		t.Error("the closed road's find is gone")
	}
}

func TestPlaythroughs(t *testing.T) {
	for seed := range uint64(300) {
		r := rand.New(rand.NewPCG(seed, 1))
		s := New(seed, 0, first)
		for turn := 0; s.Depth < 2; turn++ {
			if turn > 2000 {
				t.Fatalf("seed %d stuck: %+v", seed, s)
			}
			s = reload(t, s) // as the server does: every change is stored and read back
			s.Apply(turns(1+r.IntN(3)), r.IntN(2) == 0, all)
			s = reload(t, s)
			top := s.Top()
			var can, fog []string
			for _, p := range s.Map(top).Places {
				if s.CanFight(top, p.Key) {
					can = append(can, p.Key)
				}
				if s.Status(top, p.Key) == Fogged {
					fog = append(fog, p.Key)
				}
			}
			if len(can) == 0 {
				t.Fatalf("seed %d: nothing to fight after a turn: %+v", seed, s.Boards[top])
			}
			if len(fog) > 0 && r.IntN(3) == 0 {
				if err := s.Point(top, fog[r.IntN(len(fog))]); err != nil {
					t.Fatal(err)
				}
			}
			k := can[r.IntN(len(can))]
			before := len(s.Waiting)
			for _, bd := range s.Boards {
				before += len(bd.Found)
			}
			if _, err := s.Fight(top, k, s.Boards[top].Found[k].Seed, r.IntN(10) < 7, false); err != nil {
				t.Fatal(err)
			}
			after := len(s.Waiting)
			for _, bd := range s.Boards {
				after += len(bd.Found)
			}
			if after != before-1 && len(s.Waiting) < MaxWaiting {
				t.Fatalf("seed %d: finds %d → %d", seed, before, after)
			}
		}
	}
}
