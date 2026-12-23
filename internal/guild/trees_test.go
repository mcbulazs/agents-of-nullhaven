package guild

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"slices"
	"testing"
)

// Held nodes, the frontier, what can be given back and the stats agree with the JS trees.
func TestTreesMatchJS(t *testing.T) {
	b, err := os.ReadFile("testdata/trees-check.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx []struct {
		Taken, Held, Frontier, Refund []string
		Stats                         Stats
	}
	if err := json.Unmarshal(b, &fx); err != nil {
		t.Fatal(err)
	}
	tr := TheTrees
	for i, c := range fx {
		if !tr.Valid(c.Taken) {
			t.Errorf("build %d: not valid", i)
		}
		if got := sortedKeys(tr.Held(c.Taken)); !slices.Equal(got, c.Held) {
			t.Errorf("build %d held: %v, JS %v", i, got, c.Held)
		}
		if got := tr.Frontier(c.Taken); !slices.Equal(got, c.Frontier) {
			t.Errorf("build %d frontier: %v, JS %v", i, got, c.Frontier)
		}
		var refund []string
		for _, id := range c.Taken {
			if tr.CanRefund(c.Taken, id) {
				refund = append(refund, id)
			}
		}
		slices.Sort(refund)
		if !slices.Equal(refund, c.Refund) && !(len(refund) == 0 && len(c.Refund) == 0) {
			t.Errorf("build %d refund: %v, JS %v", i, refund, c.Refund)
		}
		got := tr.Stats(c.Taken)
		for k, v := range c.Stats {
			if math.Abs(got[k]-v) > 1e-3 {
				t.Errorf("build %d stat %s: %v, JS %v", i, k, got[k], v)
			}
		}
		if len(got) != len(c.Stats) {
			t.Errorf("build %d: %d stats, JS %d", i, len(got), len(c.Stats))
		}
	}
}

func TestTreesValid(t *testing.T) {
	tr := TheTrees
	for _, c := range []struct {
		taken []string
		ok    bool
	}{
		{nil, true},
		{[]string{"h1"}, true},
		{[]string{"h1", "h1"}, false}, // twice
		{[]string{"hall"}, false},     // a root
		{[]string{"s1"}, false},       // the Smithy isn't open
		{[]string{"h1", "u_smithy", "s1"}, true},
		{[]string{"nope"}, false},
		{[]string{"h7"}, false}, // not next to anything held
	} {
		if tr.Valid(c.taken) != c.ok {
			t.Errorf("%v: valid %v", c.taken, !c.ok)
		}
	}
	if !tr.CanRefund([]string{"h1", "u_smithy", "s1"}, "s1") || tr.CanRefund([]string{"h1", "u_smithy", "s1"}, "u_smithy") {
		t.Error("refund")
	}
}

// A relic has to be won, costs a point and sits in one socket at a time.
func TestRelic(t *testing.T) {
	st := NewState(1)
	st.Level, st.Gold = 60, 100
	st.Growth = map[string]float64{"weapons": GrowthFor(20), "tower": GrowthFor(20)}
	way := func(to string) []string { // the build that reaches a socket
		from, q := map[string]string{"hall": ""}, []string{"hall"}
		for len(q) > 0 && from[to] == "" {
			id := q[0]
			q = q[1:]
			for _, l := range TheTrees.Node(id).Links {
				if _, ok := from[l]; !ok {
					from[l] = id
					q = append(q, l)
				}
			}
		}
		var out []string
		for x := to; x != "hall"; x = from[x] {
			if TheTrees.Node(x).Kind != "r" {
				out = append(out, x)
			}
		}
		return out
	}
	weapons, tower := way("wHinge"), way("tHinge")
	if err := st.SaveTrees(weapons); !errors.Is(err, ErrTrees) {
		t.Errorf("a relic that wasn't won was set: %v", err)
	}
	st.Relics = []string{"hinge"}
	if err := st.SaveTrees(weapons); err != nil || st.Stats()["lastWound"] != 1 || st.Points() != 59-len(weapons) {
		t.Errorf("%v, stats %v, %d points left", err, st.Stats(), st.Points())
	}
	both := append([]string{}, weapons...)
	for _, id := range tower {
		if !slices.Contains(both, id) {
			both = append(both, id)
		}
	}
	if err := st.SaveTrees(both); !errors.Is(err, ErrTrees) {
		t.Errorf("one relic in two sockets: %v", err)
	}
	if err := st.SaveTrees(tower); err != nil {
		t.Errorf("moving it to the tower: %v", err)
	}
	st.Renew()
	if !slices.Contains(st.Taken, "tHinge") {
		t.Error("a stored guild lost its relic's node")
	}
}
