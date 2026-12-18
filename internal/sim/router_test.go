package sim

import "testing"

// drain empties the given belts after a step and counts what they held, per belt and item.
func drain(belts ...*Piece) (per []int, items Counts) {
	per = make([]int, len(belts))
	for i, b := range belts {
		for _, x := range b.Items {
			per[i]++
			items[x.Item]++
		}
		b.Items = nil
	}
	return per, items
}

func TestSplitterRoundRobin(t *testing.T) {
	w := New()
	put(t, w, Conveyor, 1, 2, E, "")
	put(t, w, Splitter, 2, 2, E, "")
	left := put(t, w, Conveyor, 2, 1, N, "")
	front := put(t, w, Conveyor, 3, 2, E, "")
	right := put(t, w, Conveyor, 2, 3, S, "")
	outs := []*Piece{left, front, right}
	got := make([]int, 3)
	fed := 0
	for i := 0; i < 400 && fed < 30; i++ {
		if w.give([2]int{1, 2}, E, IronOre) {
			fed++
		}
		w.Step()
		per, _ := drain(outs...)
		for j := range got {
			got[j] += per[j]
		}
	}
	steps(w, 40)
	per, _ := drain(outs...)
	for j := range got {
		got[j] += per[j]
	}
	if got[0] != 10 || got[1] != 10 || got[2] != 10 {
		t.Fatalf("left/front/right got %v, want 10 each", got)
	}

	// Without a front output the items alternate left and right.
	w.Remove(front.ID)
	got = make([]int, 3)
	for i := 0; i < 100; i++ {
		w.give([2]int{1, 2}, E, IronOre)
		w.Step()
		per, _ := drain(outs...)
		for j := range got {
			got[j] += per[j]
		}
	}
	if got[1] != 0 || got[0] < 20 || got[0]-got[2] > 1 || got[2]-got[0] > 1 {
		t.Fatalf("with the front missing: %v", got)
	}
}

func TestSplitterOnlyFromBack(t *testing.T) {
	w := New()
	s := put(t, w, Splitter, 2, 2, E, "")
	for _, d := range []Dir{N, S, W} {
		if w.give([2]int{2, 2}, d, Coal) {
			t.Errorf("took an item travelling %v", d)
		}
	}
	if !w.give([2]int{2, 2}, E, Coal) || w.give([2]int{2, 2}, E, Coal) {
		t.Fatal("should take one item from the back, then be full")
	}
	if s.Hold != Coal {
		t.Fatal("hold not set")
	}
}

func TestMergerFair(t *testing.T) {
	w := New()
	put(t, w, Conveyor, 3, 2, S, "") // left input of an E-facing merger
	put(t, w, Conveyor, 2, 3, E, "") // back
	put(t, w, Conveyor, 3, 4, N, "") // right
	put(t, w, Merger, 3, 3, E, "")
	put(t, w, Conveyor, 4, 3, E, "")
	sink := put(t, w, Conveyor, 5, 3, E, "")
	var got Counts
	for i := 0; i < 300; i++ {
		w.give([2]int{3, 2}, S, IronOre)
		w.give([2]int{2, 3}, E, CopperOre)
		w.give([2]int{3, 4}, N, Coal)
		w.Step()
		_, c := drain(sink)
		got.Add(c)
	}
	a, b, c := got[IronOre], got[CopperOre], got[Coal]
	if a < 40 || max(a, b, c)-min(a, b, c) > 1 {
		t.Fatalf("merged iron %d, copper %d, coal %d: want equal shares", a, b, c)
	}
	if w.give([2]int{3, 3}, W, Coal) {
		t.Fatal("merger took an item into its front")
	}
}
