package sim

import "testing"

// newPowered is a world for tests about machines rather than power or research:
// every machine counts as powered and the circuit and lens recipes are unlocked.
func newPowered() *World {
	w := New()
	w.freePower = true
	w.Unlocked = []string{SorterFilters, Circuits, CrystalLens}
	return w
}

// smelterWith puts a smelter at (x,y) facing E with n iron ore in its buffer.
func smelterWith(t *testing.T, w *World, x, y, n int) *Piece {
	t.Helper()
	id, err := w.Place(Smelter, x, y, E, "")
	if err != nil {
		t.Fatal(err)
	}
	p := w.Piece(id)
	for i := 0; i < n; i++ {
		w.machineAccept(p, IronOre)
	}
	return p
}

// ticksToPlate counts ticks until p has an iron plate in its output.
func ticksToPlate(w *World, p *Piece) int {
	for i := 1; i <= 1000; i++ {
		w.Step()
		if p.M != nil && p.M.Out[IronPlate] > 0 {
			return i
		}
	}
	return -1
}

func boilerWith(t *testing.T, w *World, x, y, coal int) *Piece {
	t.Helper()
	id, err := w.Place(Boiler, x, y, E, "")
	if err != nil {
		t.Fatal(err)
	}
	b := w.Piece(id)
	for i := 0; i < coal; i++ {
		if !w.boilerAccept(b, Coal) {
			t.Fatalf("boiler refused coal %d", i)
		}
	}
	return b
}

func TestUnpoweredSmelterIsFourTimesSlower(t *testing.T) {
	fast := newPowered()
	slow := New()
	f := ticksToPlate(fast, smelterWith(t, fast, 3, 3, 1))
	s := ticksToPlate(slow, smelterWith(t, slow, 3, 3, 1))
	if f <= 0 || s < 4*f-UnpoweredEvery || s > 4*f+UnpoweredEvery {
		t.Fatalf("powered %d ticks, unpowered %d", f, s)
	}
}

func TestBoilerPowersItsArea(t *testing.T) {
	w := New()
	boilerWith(t, w, 5, 5, 3)
	// The boiler covers (5..6, 5..6); its reach is x 3..8, y 3..8.
	near := smelterWith(t, w, 8, 5, 0)  // x 8..9: touches the reach
	far := smelterWith(t, w, 9, 8, 0)   // x 9..10: one past it
	diag := smelterWith(t, w, 1, 1, 0)  // x 1..2, y 1..2: outside
	above := smelterWith(t, w, 4, 1, 0) // y 1..2: outside
	w.Step()
	if !w.Powered(near) || w.Powered(far) || w.Powered(diag) || w.Powered(above) {
		t.Fatalf("near %v far %v diag %v above %v", w.Powered(near), w.Powered(far), w.Powered(diag), w.Powered(above))
	}
	if p, n := w.Power(); p != 1 || n != 4 {
		t.Fatalf("power %d/%d", p, n)
	}
	// A powered smelter in reach runs at full speed.
	powered := newPowered()
	want := ticksToPlate(powered, smelterWith(t, powered, 3, 3, 1))
	near.M = nil
	w.machineAccept(near, IronOre)
	if got := ticksToPlate(w, near); got != want {
		t.Fatalf("smelter by a lit boiler took %d ticks, want %d", got, want)
	}
}

func TestBoilerBurnsOut(t *testing.T) {
	w := New()
	b := boilerWith(t, w, 5, 5, 2)
	m := smelterWith(t, w, 8, 5, 0)
	for i := 0; i < 2*BoilerBurnTicks; i++ {
		w.Step()
		if !w.Powered(m) {
			t.Fatalf("went out at tick %d", i+1)
		}
	}
	w.Step()
	if w.Powered(m) || b.Fuel != nil {
		t.Fatalf("still lit after its coal: %+v", b.Fuel)
	}
}

func TestBoilerTakesOnlyCoalUpToMax(t *testing.T) {
	w := New()
	b := boilerWith(t, w, 5, 5, BoilerCoalMax)
	if w.boilerAccept(b, Coal) || w.boilerAccept(b, IronOre) {
		t.Fatal("took more than it should")
	}
	if fl, _ := w.Contents(); fl[Coal] != BoilerCoalMax {
		t.Fatalf("contents count %d coal", fl[Coal])
	}
	valid(t, w)
	w.Step()
	w2 := valid(t, w)
	if f := w2.At(5, 5).Fuel; f == nil || !f.Lit || f.Coal != BoilerCoalMax-1 {
		t.Fatal("lit state lost on round trip")
	}
}

// A belt of coal feeds the boiler; ore on the same belt blocks it.
func TestBeltFeedsBoiler(t *testing.T) {
	w := New()
	b := boilerWith(t, w, 5, 5, 0)
	bid, _ := w.Place(Conveyor, 4, 5, E, "")
	belt := w.Piece(bid)
	w.beltAccept(belt, E, Coal)
	steps(w, 10)
	if b.Fuel == nil || !b.Fuel.Lit {
		t.Fatalf("boiler not lit: %+v", b.Fuel)
	}
	w.beltAccept(belt, E, IronOre)
	steps(w, 10)
	if len(belt.Items) != 1 {
		t.Fatal("ore went into the boiler")
	}
}
