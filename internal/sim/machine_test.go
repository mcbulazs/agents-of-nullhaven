package sim

import "testing"

func TestSmelterTiming(t *testing.T) {
	w := newPowered()
	put(t, w, Smelter, 2, 2, E, "")
	out := put(t, w, Conveyor, 4, 2, E, "")
	if !w.give([2]int{2, 2}, E, IronOre) {
		t.Fatal("smelter refused iron ore")
	}
	steps(w, 20) // tick 1 starts the job, ticks 2-21 run it
	if len(out.Items) != 0 {
		t.Fatalf("plate out after 20 ticks: %v", out.Items)
	}
	w.Step()
	if len(out.Items) != 1 || out.Items[0].Item != IronPlate {
		t.Fatalf("after 21 ticks: %v", out.Items)
	}
}

func TestSmelterBufferAndRefusal(t *testing.T) {
	w := newPowered()
	s := put(t, w, Smelter, 2, 2, E, "")
	c := [2]int{3, 3}
	if !w.give(c, N, IronOre) || !w.give(c, W, IronOre) || w.give(c, S, IronOre) {
		t.Fatal("want two iron ore taken, the third refused")
	}
	if !w.give(c, N, CopperOre) {
		t.Fatal("copper has its own buffer")
	}
	for _, it := range []Item{Slag, Coal, Crystal, IronPlate} {
		if w.give(c, N, it) {
			t.Errorf("smelter took %v", it)
		}
	}
	// No output belt: it makes two batches of output, then stops.
	steps(w, 200)
	m := s.M
	if m.Job != "" || m.Out[IronPlate] != 2 || m.Out[CopperWire] != 1 {
		t.Fatalf("blocked smelter: %+v", m)
	}
	// Both recipes ran: they alternate when both inputs are there.
	if m.In[IronOre] != 0 || m.In[CopperOre] != 0 {
		t.Fatalf("inputs left: %+v", m.In)
	}
}

func TestSlagBlocksTheBelt(t *testing.T) {
	w := newPowered()
	in := put(t, w, Conveyor, 1, 2, E, "")
	put(t, w, Smelter, 2, 2, E, "")
	out := put(t, w, Conveyor, 4, 2, E, "")
	in.Items = []BeltItem{{Item: Slag, Pos: 500}, {Item: IronOre, Pos: 0}}
	steps(w, 100)
	if len(out.Items) != 0 || len(in.Items) != 2 || in.Items[0].Item != Slag || in.Items[0].Pos != TileLen {
		t.Fatalf("slag should block: in %v, out %v", in.Items, out.Items)
	}
}

func TestAssemblerGearAndCircuit(t *testing.T) {
	for _, c := range []struct {
		recipe string
		feed   []Item
		want   Item
		ticks  int
	}{
		{"gear", []Item{IronPlate, IronPlate}, Gear, 3 * TicksPerSecond},
		{"circuit", []Item{CopperWire, IronPlate, CopperWire}, Circuit, 5 * TicksPerSecond},
		{"lens", []Item{Crystal, Circuit}, Lens, 8 * TicksPerSecond},
	} {
		w := newPowered()
		a := put(t, w, Assembler, 2, 2, S, c.recipe)
		out := put(t, w, Conveyor, 3, 4, S, "") // left front cell of a S-facing 2x2
		for _, it := range c.feed {
			if !w.give([2]int{2, 2}, E, it) {
				t.Fatalf("%s: refused %v", c.recipe, it)
			}
		}
		if w.give([2]int{2, 2}, E, Gear) {
			t.Fatalf("%s: took a gear", c.recipe)
		}
		steps(w, c.ticks)
		if len(out.Items) != 0 {
			t.Fatalf("%s: done too early", c.recipe)
		}
		w.Step()
		if len(out.Items) != 1 || out.Items[0].Item != c.want {
			t.Fatalf("%s: out %v, machine %+v", c.recipe, out.Items, a.M)
		}
	}
}

// A smelter facing E alternates its two front cells.
func TestMachineOutputAlternates(t *testing.T) {
	w := newPowered()
	put(t, w, Smelter, 2, 2, E, "")
	top := put(t, w, Conveyor, 4, 2, E, "")
	bottom := put(t, w, Conveyor, 4, 3, E, "")
	var got [2]int
	for i := 0; i < 400; i++ {
		w.give([2]int{2, 2}, E, IronOre)
		w.Step()
		per, _ := drain(top, bottom)
		got[0] += per[0]
		got[1] += per[1]
	}
	if got[0]+got[1] < 18 || got[0]-got[1] > 1 || got[1]-got[0] > 1 {
		t.Fatalf("top %d, bottom %d", got[0], got[1])
	}
}
