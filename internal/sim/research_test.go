package sim

import (
	"errors"
	"testing"
)

func TestResearchCostsRPAndNeedsParent(t *testing.T) {
	w := New()
	if err := w.Research(SorterFilters); !errors.Is(err, ErrNoRP) {
		t.Fatalf("no RP: %v", err)
	}
	w.RP = 100
	if err := w.Research(Circuits); !errors.Is(err, ErrNeeds) {
		t.Fatalf("skipped parent: %v", err)
	}
	if err := w.Research(SorterFilters); err != nil {
		t.Fatal(err)
	}
	if err := w.Research(SorterFilters); !errors.Is(err, ErrResearched) {
		t.Fatalf("twice: %v", err)
	}
	if err := w.Research(Circuits); err != nil {
		t.Fatal(err)
	}
	if w.RP != 100-CostSorterFilters-CostCircuits || !w.Has(Circuits) {
		t.Fatalf("rp %d unlocked %v", w.RP, w.Unlocked)
	}
	if err := w.Research("warp_drive"); !errors.Is(err, ErrUnknownNode) {
		t.Fatalf("unknown: %v", err)
	}
	w2 := valid(t, w)
	if !w2.Has(Circuits) || w2.RP != w.RP {
		t.Fatal("research lost on round trip")
	}
}

func TestNewSiteIsLater(t *testing.T) {
	w := New()
	w.RP = 1000
	for _, n := range Tree {
		if n.ID != NewSite {
			if err := w.Research(n.ID); err != nil && !errors.Is(err, ErrNeeds) {
				t.Fatalf("%s: %v", n.ID, err)
			}
		}
	}
	for _, n := range Tree { // second pass: parents are in now
		if n.ID != NewSite && !w.Has(n.ID) {
			if err := w.Research(n.ID); err != nil {
				t.Fatalf("%s: %v", n.ID, err)
			}
		}
	}
	if err := w.Research(NewSite); !errors.Is(err, ErrLater) {
		t.Fatalf("new site: %v", err)
	}
}

func TestRecipesLockedUntilResearched(t *testing.T) {
	w := New()
	if _, err := w.Place(Assembler, 3, 3, E, "circuit"); !errors.Is(err, ErrLocked) {
		t.Fatalf("place circuit: %v", err)
	}
	if w.Credits != StartCredits {
		t.Fatal("locked place charged")
	}
	id, _ := w.Place(Assembler, 3, 3, E, "gear")
	if err := w.SetRecipe(id, "circuit"); !errors.Is(err, ErrLocked) {
		t.Fatalf("set circuit: %v", err)
	}
	w.Unlocked = []string{SorterFilters, Circuits}
	if err := w.SetRecipe(id, "circuit"); err != nil {
		t.Fatal(err)
	}
	if err := w.SetRecipe(id, "lens"); !errors.Is(err, ErrLocked) {
		t.Fatalf("set lens: %v", err)
	}
}

// A circuit assembler in an old snapshot keeps running without the research.
func TestOldCircuitAssemblerKeepsRunning(t *testing.T) {
	w, err := Decode([]byte(`{"pieces":[{"kind":"assembler","x":3,"y":3,"dir":"E","recipe":"circuit"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	w.freePower = true
	a := w.At(3, 3)
	for _, it := range []Item{IronPlate, CopperWire, CopperWire} {
		w.machineAccept(a, it)
	}
	steps(w, 60)
	if a.M == nil || a.M.Out[Circuit] != 1 {
		t.Fatalf("machine %+v", a.M)
	}
}

func TestFasterBelts(t *testing.T) {
	ticksAcross := func(w *World) int {
		id, _ := w.Place(Conveyor, 3, 3, E, "")
		b := w.Piece(id)
		w.beltAccept(b, E, IronOre)
		for i := 1; i < 100; i++ {
			w.Step()
			if b.Items[0].Pos >= TileLen {
				return i
			}
		}
		return -1
	}
	slow := ticksAcross(New())
	w := New()
	w.RP = CostFasterBelts1
	if err := w.Research(FasterBelts1); err != nil {
		t.Fatal(err)
	}
	fast := ticksAcross(w)
	if slow != 8 || fast != 6 {
		t.Fatalf("slow %d fast %d ticks per tile", slow, fast)
	}
}

func TestRecycler2GivesIronOre(t *testing.T) {
	w := newPowered()
	w.Unlocked = append(w.Unlocked, FasterBelts1, Recycler2)
	rid, _ := w.Place(Recycler, 5, 3, E, "")
	r := w.Piece(rid)
	oid, _ := w.Place(Conveyor, 7, 3, E, "")
	out := w.Piece(oid)
	for i := 0; i < 4; i++ {
		w.machineAccept(r, Slag)
	}
	var got []Item
	for i := 0; i < 100; i++ {
		w.Step()
		if len(out.Items) > 0 && out.Items[0].Pos >= TileLen {
			got = append(got, out.Items[0].Item)
			out.Items = out.Items[1:]
		}
	}
	if w.Recycled != 4 || len(got) != 2 || got[0] != IronOre || r.M != nil {
		t.Fatalf("recycled %d, out %v, machine %+v", w.Recycled, got, r.M)
	}
}

// Recycler II with a blocked front: it stops at two ore waiting, keeping its slag.
func TestRecycler2BlockedFront(t *testing.T) {
	w := newPowered()
	w.Unlocked = append(w.Unlocked, FasterBelts1, Recycler2)
	rid, _ := w.Place(Recycler, 5, 3, E, "")
	r := w.Piece(rid)
	for i := 0; i < RecyclerBuffer; i++ {
		w.machineAccept(r, Slag)
	}
	steps(w, 300)
	if r.M.Out[IronOre] != 2 || w.Recycled > 2*RecycleOreEvery+1 {
		t.Fatalf("machine %+v recycled %d", r.M, w.Recycled)
	}
	valid(t, w)
}

func TestExpansionGrowsFloor(t *testing.T) {
	w := New()
	id, _ := w.Place(Smelter, 14, 10, E, "")
	if _, err := w.Place(Conveyor, 17, 3, E, ""); !errors.Is(err, ErrOutOfBounds) {
		t.Fatalf("before: %v", err)
	}
	w.RP = CostExpansion1
	if err := w.Research(Expansion1); err != nil {
		t.Fatal(err)
	}
	if w.W != ExpandW || w.H != ExpandH || w.At(15, 11) != w.Piece(id) {
		t.Fatalf("floor %dx%d", w.W, w.H)
	}
	if _, err := w.Place(Conveyor, 19, 15, E, ""); err != nil {
		t.Fatal(err)
	}
	valid(t, w)
}

func TestOrderSlots(t *testing.T) {
	w := New()
	if w.OrderSlots() != 3 {
		t.Fatal("start")
	}
	w.Unlocked = []string{Expansion1, OrderSlot4}
	if w.OrderSlots() != 4 {
		t.Fatal("after research")
	}
}
