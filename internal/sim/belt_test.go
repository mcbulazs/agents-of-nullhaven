package sim

import "testing"

// put places a piece and fails the test if it doesn't fit.
func put(t *testing.T, w *World, k Kind, x, y int, d Dir, recipe string) *Piece {
	t.Helper()
	id, err := w.Place(k, x, y, d, recipe)
	if err != nil {
		t.Fatalf("place %v at %d,%d: %v", k, x, y, err)
	}
	return w.Piece(id)
}

func steps(w *World, n int) {
	for i := 0; i < n; i++ {
		w.Step()
	}
}

func TestBeltStraightTiming(t *testing.T) {
	w := New()
	var b [4]*Piece
	for i := range b {
		b[i] = put(t, w, Conveyor, 1+i, 0, E, "")
	}
	b[0].Items = []BeltItem{{Item: IronOre}}
	steps(w, 8)
	if len(b[0].Items) != 0 || len(b[1].Items) != 1 || b[1].Items[0].Pos != 0 {
		t.Fatalf("after 8 ticks: %v / %v", b[0].Items, b[1].Items)
	}
	steps(w, 24)
	if len(b[3].Items) != 1 || b[3].Items[0].Pos != TileLen {
		t.Fatalf("after 32 ticks the item should wait at the end: %v", b[3].Items)
	}
	steps(w, 10)
	if b[3].Items[0].Pos != TileLen {
		t.Fatal("item moved past the end of the line")
	}
}

func TestBeltFullStall(t *testing.T) {
	w := New()
	var b [3]*Piece
	for i := range b {
		b[i] = put(t, w, Conveyor, 1+i, 0, E, "")
	}
	for i := 0; i < 200; i++ {
		w.give([2]int{1, 0}, E, Coal)
		w.Step()
	}
	for i, p := range b {
		if len(p.Items) != 5 {
			t.Errorf("belt %d holds %d items, want 5", i, len(p.Items))
		}
		for j := 1; j < len(p.Items); j++ {
			if gap := p.Items[j-1].Pos - p.Items[j].Pos; gap < BeltSpacing {
				t.Errorf("belt %d: gap %d < spacing", i, gap)
			}
		}
	}
	if b[2].Items[0].Pos != TileLen {
		t.Errorf("front item at %d", b[2].Items[0].Pos)
	}
}

// A chain of belts runs at full rate: one item every BeltSpacing/BeltSpeed ticks.
func TestBeltThroughput(t *testing.T) {
	w := New()
	for x := 1; x <= 5; x++ {
		put(t, w, Conveyor, x, 0, E, "")
	}
	sink := put(t, w, Conveyor, 6, 0, E, "")
	got := 0
	for i := 0; i < 200; i++ {
		w.give([2]int{1, 0}, E, IronOre)
		w.Step()
		got += len(sink.Items)
		sink.Items = nil
	}
	// The first item needs 5 tiles × 8 ticks; then one every 2 ticks.
	if want := (200 - 40) / 2; got < want-1 || got > want+1 {
		t.Fatalf("delivered %d items, want about %d", got, want)
	}
}

func TestBeltCornerAndHeadOn(t *testing.T) {
	w := New()
	put(t, w, Conveyor, 1, 0, E, "")
	put(t, w, Conveyor, 2, 0, S, "")
	end := put(t, w, Conveyor, 2, 1, S, "")
	w.At(1, 0).Items = []BeltItem{{Item: Gear}}
	steps(w, 16)
	if len(end.Items) != 1 {
		t.Fatalf("item didn't turn the corner: %v", end.Items)
	}

	w2 := New()
	a := put(t, w2, Conveyor, 1, 0, E, "")
	put(t, w2, Conveyor, 2, 0, W, "")
	a.Items = []BeltItem{{Item: Gear}}
	steps(w2, 20)
	if len(a.Items) != 1 || a.Items[0].Pos != TileLen {
		t.Fatalf("head-on belt took the item: %v", a.Items)
	}
}

func TestBeltLoop(t *testing.T) {
	w := New()
	a := put(t, w, Conveyor, 1, 0, E, "")
	put(t, w, Conveyor, 2, 0, S, "")
	c := put(t, w, Conveyor, 2, 1, W, "")
	put(t, w, Conveyor, 1, 1, N, "")
	a.Items = []BeltItem{{Item: Coal}}
	c.Items = []BeltItem{{Item: Slag}}
	for lap := 0; lap < 3; lap++ {
		steps(w, 32) // 4 tiles × 8 ticks: one lap
		if len(a.Items) != 1 || a.Items[0].Item != Coal || a.Items[0].Pos != 0 ||
			len(c.Items) != 1 || c.Items[0].Item != Slag || c.Items[0].Pos != 0 {
			t.Fatalf("lap %d: a=%v c=%v", lap, a.Items, c.Items)
		}
	}
}

func TestRemoveDropsItems(t *testing.T) {
	w := New()
	a := put(t, w, Conveyor, 1, 0, E, "")
	a.Items = []BeltItem{{Item: Gear}}
	w.Remove(a.ID)
	b := put(t, w, Conveyor, 1, 0, E, "")
	if len(b.Items) != 0 {
		t.Fatal("new belt inherited items")
	}
}
