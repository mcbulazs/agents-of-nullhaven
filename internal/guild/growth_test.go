package guild

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"
)

// Every finished turn gives the same growth, whatever happened in it and however long it was.
func TestTurnsGrowTheSame(t *testing.T) {
	for _, c := range []struct {
		name string
		acts []string
		want map[string]float64
	}{
		{"no tools", nil, map[string]float64{"tower": 1}},
		{"only quiet", []string{Quiet}, map[string]float64{"tower": 1}},
		{"reads", []string{Look, Look}, map[string]float64{"scouts": 1}},
		{"one of each", []string{Look, Strike}, map[string]float64{"scouts": 0.5, "weapons": 0.5}},
		{"subagents work", []string{Ally, Look, Strike, Strike}, map[string]float64{"scouts": 0.25, "weapons": 0.75}},
		{"other tools only", []string{Other}, map[string]float64{"scouts": 0.5, "weapons": 0.5}},
		{"recovers", []string{Strike, Strike + "!", Strike}, map[string]float64{"infirmary": 0.5, "weapons": 0.5}},
		{"recovers often", []string{Strike + "!", Strike, Strike + "!", Strike}, map[string]float64{"infirmary": 0.5, "weapons": 0.5}},
		{"fails and gives up", []string{Strike, Strike + "!"}, map[string]float64{"weapons": 1}},
	} {
		var m Mix
		for _, a := range c.acts {
			k, ok := event(a)
			m.add(k, ok)
		}
		got, sum := m.split(), 0.0
		for k, v := range got {
			sum += v
			if math.Abs(v-c.want[k]) > 1e-9 {
				t.Errorf("%s: %v, want %v", c.name, got, c.want)
			}
		}
		if math.Abs(sum-1) > 1e-9 || len(got) != len(c.want) {
			t.Errorf("%s: %v adds up to %v", c.name, got, sum)
		}
	}
}

func TestLevelOf(t *testing.T) {
	for _, c := range []struct {
		growth float64
		level  int
	}{{0, 0}, {3.9, 0}, {4, 1}, {11.9, 1}, {12, 2}, {24, 3}, {144, 8}, {480, 15}, {20200, 100}} {
		if got := LevelOf(c.growth); got != c.level {
			t.Errorf("%v: level %d, want %d", c.growth, got, c.level)
		}
	}
	sum := 0.0
	for i := 0; i < 12; i++ { // thirds that add up to 4
		sum += 1.0 / 3
	}
	if LevelOf(sum) != 1 {
		t.Error("a sum of fractions falls short of its level")
	}
}

// Playing turns grows the buildings through Event, and a place won the Smithy.
func TestEventsGrow(t *testing.T) {
	st := NewState(5)
	w := NewWorld(5, DefaultWorld, nil)
	now, turns, grew := time.Unix(1e9, 0), 0, 0
	for ; turns < 40; turns++ {
		for _, k := range []string{Prompt, Look, Strike, End} {
			now = now.Add(time.Second)
			o, err := st.Event("aa", k, true, now, func() (*World, error) { return w, nil })
			if err != nil {
				t.Fatal(err)
			}
			grew += len(o.Grew)
		}
	}
	if st.Growth["scouts"] != 20 || st.Growth["weapons"] != 20 {
		t.Errorf("growth after %d turns: %v", turns, st.Growth)
	}
	if got := st.Growth["smithy"]; got != float64(st.Tally.Won) || got == 0 {
		t.Errorf("smithy %v, places won %d", got, st.Tally.Won)
	}
	b := st.Buildings()
	if b["scouts"].Level != 2 || b["scouts"].Have != 8 || b["scouts"].Need != 12 || grew < 4 {
		t.Errorf("buildings %v, %d levels gained", b, grew)
	}
}

// A node of an outer ring needs its building grown; the points alone aren't enough.
func TestRingsHoldNodes(t *testing.T) {
	st := NewState(1)
	st.Level = 200
	path := func(id string) []string { // the way there from the hall, by breadth
		prev, q := map[string]string{"hall": ""}, []string{"hall"}
		for len(q) > 0 {
			x := q[0]
			q = q[1:]
			for _, l := range TheTrees.Node(x).Links {
				if _, ok := prev[l]; !ok {
					prev[l] = x
					q = append(q, l)
				}
			}
		}
		var out []string
		for x := id; x != "hall"; x = prev[x] {
			if TheTrees.Node(x).Kind != "r" {
				out = append(out, x)
			}
		}
		return out
	}
	for _, n := range TheTrees.Nodes {
		if n.Kind == "r" || n.Tree == "hall" {
			continue
		}
		way := path(n.ID)
		need := 0
		for _, id := range way {
			if x := TheTrees.Node(id); x.Tree != "hall" {
				need = max(need, Rings[x.Ring])
			}
		}
		if need != Rings[n.Ring] {
			t.Errorf("%s: the way there needs level %d, its own ring %d", n.ID, need, Rings[n.Ring])
		}
		st.Taken, st.Growth = nil, map[string]float64{n.Tree: GrowthFor(need)}
		st.Relics = []string{"hinge"}
		if err := st.SaveTrees(way); err != nil {
			t.Errorf("%s at level %d: %v", n.ID, need, err)
		}
		if need > 0 {
			st.Taken, st.Growth[n.Tree] = nil, GrowthFor(need)-1
			if err := st.SaveTrees(way); !errors.Is(err, ErrTrees) {
				t.Errorf("%s below level %d: %v", n.ID, need, err)
			}
		}
	}
}

// A guild stored with the old trees gets its points back; one that fits keeps its build.
func TestRenew(t *testing.T) {
	var st State
	if err := json.Unmarshal([]byte(`{"level":9,"gold":4,"taken":["h1","u_smithy","s1","sShields"]}`), &st); err != nil {
		t.Fatal(err)
	}
	if err := st.Build("hall", hallPlot(t), true); err != nil {
		t.Fatal(err)
	}
	for _, p := range TheTown.Plots {
		if p.Level <= st.Level && TheTown.Fits("smithy", &p) && !p.Hall {
			st.Town["smithy"] = Standing{Plot: p.ID}
			break
		}
	}
	st.Renew()
	// the Smithy stays open and standing; only the points inside it come back
	if len(st.Taken) != 2 || st.Points() != 6 || st.Gold != 4 || len(st.Town) != 2 || st.Returned != 2 {
		t.Errorf("%+v", st)
	}
	st.Taken = []string{"h1", "u_smithy", "s1"}
	st.Renew()
	if len(st.Taken) != 3 {
		t.Error("a build that fits was given back")
	}
}

func hallPlot(t *testing.T) string {
	for _, p := range TheTown.Plots {
		if p.Hall {
			return p.ID
		}
	}
	t.Fatal("no plot for the hall")
	return ""
}

// Failing never pays: getting up heals at most what the fall took, whatever the guild holds.
func TestRiseHealsNoMoreThanTheFall(t *testing.T) {
	all := Stats{}
	for _, n := range TheTrees.Nodes {
		for k, v := range n.FX {
			all[k] += v
		}
	}
	for _, k := range []string{"berserk", "ironWill", "martyr", "door", "barrier", "quietBarrier"} {
		delete(all, k)
	}
	for _, s := range []Stats{{"rise": 50}, {"rise": 50, "overheal": 1, "healHit": 500}, all} {
		f := NewFight(s, Relentless, 1, 3, "")
		f.Play("", Prompt, true)
		f.Barrier = 0
		hp, foe := f.HP, f.Foe
		f.Play("", Strike, false)
		took := hp - f.HP
		for _, b := range f.Play("", Look, true) {
			if b.B == "rise" && b.N > took+1e-9 {
				t.Errorf("rose by %v after a fall of %v", b.N, took)
			}
			if b.B == "rise" && b.Foe < foe {
				t.Error("getting up hurt the enemy")
			}
		}
	}
}
