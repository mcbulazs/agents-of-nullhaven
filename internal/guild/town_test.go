package guild

import (
	"errors"
	"testing"
)

func plotFor(t *testing.T, st *State, kind string) string {
	t.Helper()
	used := map[string]bool{}
	for _, s := range st.Town {
		used[s.Plot] = true
	}
	for _, p := range TheTown.Plots {
		if !p.Hall && !used[p.ID] && p.Level <= st.Level && TheTown.Fits(kind, &p) {
			return p.ID
		}
	}
	t.Fatalf("no free plot for the %s at level %d", kind, st.Level)
	return ""
}

// Every building with a tree is on the map, and as soon as the hall can open one (level 3: two
// points) there is a plot with room for it. In the end everything fits at once.
func TestTownHasRoom(t *testing.T) {
	halls := 0
	for _, p := range TheTown.Plots {
		if p.Hall {
			halls++
			if p.Level != 1 || !TheTown.Fits("hall", &p) {
				t.Errorf("the hall's plot: %+v", p)
			}
		}
	}
	if halls != 1 {
		t.Errorf("%d plots for the hall", halls)
	}
	for kind, tr := range TheTrees.Trees {
		if TheTown.Need[kind] == "" {
			t.Errorf("the %s isn't on the map", kind)
		}
		if kind != "hall" {
			st := NewState(1)
			st.Level, st.Taken = 3, []string{tr.Unlock}
			if err := st.Build(kind, plotFor(t, st, kind), false); err != nil {
				t.Errorf("%s: %v", kind, err)
			}
		}
	}
	st := NewState(1)
	st.Level = 30
	for _, tr := range TheTrees.Trees {
		if tr.Unlock != "" {
			st.Taken = append(st.Taken, tr.Unlock)
		}
	}
	for _, size := range []string{"L", "M", "S"} {
		for kind, need := range TheTown.Need {
			if kind != "hall" && need == size {
				if err := st.Build(kind, plotFor(t, st, kind), true); err != nil {
					t.Errorf("%s: %v", kind, err)
				}
			}
		}
	}
}

func TestBuild(t *testing.T) {
	st := NewState(1)
	hall, late, small, large := "", "", "", ""
	for _, p := range TheTown.Plots {
		switch {
		case p.Hall:
			hall = p.ID
		case p.Level > 20:
			late = p.ID
		case p.Size == "S":
			small = p.ID
		case p.Size == "L":
			large = p.ID
		}
	}
	free := plotFor(t, st, "library")
	for _, c := range []struct{ kind, plot string }{
		{"palace", free}, {"library", "1,1"}, {"library", hall}, {"library", late}, {"smithy", free}, {"hall", free}, {"hall", ""}, {"smithy", ""},
	} {
		if err := st.Build(c.kind, c.plot, false); !errors.Is(err, ErrTown) {
			t.Errorf("%s on %q: %v", c.kind, c.plot, err)
		}
	}
	if err := st.Build("hall", hall, true); err != nil || !st.Town["hall"].Turned {
		t.Errorf("turning the hall: %v", err)
	}
	if err := st.Build("library", free, false); err != nil {
		t.Fatal(err)
	}
	if err := st.Build("library", free, true); err != nil || !st.Town["library"].Turned {
		t.Errorf("turning it where it stands: %v", err)
	}
	if err := st.Build("chapel", free, false); !errors.Is(err, ErrTown) {
		t.Errorf("a taken plot: %v", err)
	}
	st.Level = 30
	if err := st.Build("stables", small, false); !errors.Is(err, ErrTown) {
		t.Errorf("a large building on a small plot: %v", err)
	}
	if err := st.Build("library", large, false); err != nil || st.Town["library"].Plot != large || len(st.Town) != 2 {
		t.Errorf("moving: %v %+v", err, st.Town)
	}
	if err := st.Build("library", "", false); err != nil || len(st.Town) != 1 {
		t.Errorf("taking down: %v %+v", err, st.Town)
	}
}

// Giving back the node that opened a building takes the building down.
func TestTownFollowsTheTrees(t *testing.T) {
	st := NewState(1)
	st.Level, st.Gold = 5, 50
	if err := st.SaveTrees([]string{"h1", "u_smithy"}); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"smithy", "library"} {
		if err := st.Build(k, plotFor(t, st, k), false); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SaveTrees([]string{"h1"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Town["smithy"]; ok || len(st.Town) != 1 {
		t.Errorf("after giving the smithy back: %+v", st.Town)
	}
}
