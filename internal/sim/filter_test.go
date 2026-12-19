package sim

import (
	"errors"
	"testing"
)

// sorter is a splitter at (5,5) facing E with a belt out of each output, unlocked.
func sorter(t *testing.T) (w *World, s *Piece, left, front, right *Piece) {
	t.Helper()
	w = New()
	w.Unlocked = []string{SorterFilters}
	s = put(t, w, Splitter, 5, 5, E, "")
	left = put(t, w, Conveyor, 5, 4, N, "")
	front = put(t, w, Conveyor, 6, 5, E, "")
	right = put(t, w, Conveyor, 5, 6, S, "")
	return
}

// feed holds items at the splitter one at a time, stepping until each leaves.
func feed(w *World, s *Piece, items ...Item) {
	for _, it := range items {
		for i := 0; i < 50 && !w.splitterAccept(s, E, it); i++ {
			w.Step()
		}
		w.Step()
	}
}

func itemsOn(p *Piece) (out []Item) {
	for _, b := range p.Items {
		out = append(out, b.Item)
	}
	return out
}

func TestFilterRoutesByItem(t *testing.T) {
	w, s, left, front, right := sorter(t)
	if err := w.SetFilter(s.ID, 0, IronOre); err != nil {
		t.Fatal(err)
	}
	if err := w.SetFilter(s.ID, 2, CopperOre); err != nil {
		t.Fatal(err)
	}
	feed(w, s, IronOre, CopperOre, Coal, IronOre, Slag)
	if l, f, r := itemsOn(left), itemsOn(front), itemsOn(right); len(l) != 2 || l[0] != IronOre || l[1] != IronOre ||
		len(r) != 1 || r[0] != CopperOre || len(f) != 2 {
		t.Fatalf("left %v front %v right %v", l, f, r)
	}
	valid(t, w)
}

// A filtered output that is blocked makes its items wait at the splitter.
func TestBlockedFilteredOutputWaits(t *testing.T) {
	w, s, left, _, _ := sorter(t)
	w.SetFilter(s.ID, 0, IronOre)
	w.Remove(left.ID)
	w.splitterAccept(s, E, IronOre)
	steps(w, 20)
	if s.Hold != IronOre {
		t.Fatalf("hold %v", s.Hold)
	}
}

func TestFilterNeedsResearch(t *testing.T) {
	w, s, _, _, _ := sorter(t)
	w.Unlocked = nil
	if err := w.SetFilter(s.ID, 0, IronOre); !errors.Is(err, ErrLocked) {
		t.Fatalf("err %v", err)
	}
	w.Unlocked = []string{SorterFilters}
	if err := w.SetFilter(s.ID, 3, IronOre); !errors.Is(err, ErrBadPiece) {
		t.Fatalf("out 3: %v", err)
	}
	w.SetFilter(s.ID, 1, Gear)
	w.SetFilter(s.ID, 1, None)
	if s.Filter != nil {
		t.Fatalf("cleared filter kept %v", s.Filter)
	}
}

// overflow: a belt at (5,5) into nothing, a storage near it and one further off.
func overflow(t *testing.T, research bool) (*World, *Piece, *Piece, *Piece) {
	t.Helper()
	w := New()
	if research {
		w.Unlocked = []string{FasterBelts1, Recycler2, OverflowValve}
	}
	belt := put(t, w, Conveyor, 5, 5, E, "")
	far := put(t, w, Storage, 8, 7, E, "")  // nearest cell (8,7): 5 away, in reach
	near := put(t, w, Storage, 2, 6, E, "") // nearest cell (3,6): 3 away
	return w, belt, near, far
}

func TestOverflowSpillsIntoNearestStorage(t *testing.T) {
	w, belt, near, far := overflow(t, true)
	w.beltAccept(belt, E, Gear)
	steps(w, 8+OverflowTicks+1)
	if len(belt.Items) != 0 || len(near.Store) != 1 || far.Store != nil {
		t.Fatalf("belt %v near %v far %v", belt.Items, near.Store, far.Store)
	}
	valid(t, w)
}

func TestNoSpillWithoutResearch(t *testing.T) {
	w, belt, near, _ := overflow(t, false)
	w.beltAccept(belt, E, Gear)
	steps(w, 100)
	if len(belt.Items) != 1 || near.Store != nil || belt.Stuck != OverflowTicks {
		t.Fatalf("belt %+v near %v", belt, near.Store)
	}
	valid(t, w)
}

// Two storages the same distance away: the lower id gets it.
func TestSpillTieGoesToLowerID(t *testing.T) {
	w := New()
	w.Unlocked = []string{FasterBelts1, Recycler2, OverflowValve}
	belt := put(t, w, Conveyor, 5, 5, E, "")
	first := put(t, w, Storage, 5, 7, E, "")  // (5,7): 2 away
	second := put(t, w, Storage, 5, 2, E, "") // (5,3): 2 away
	w.beltAccept(belt, E, Gear)
	steps(w, 8+OverflowTicks+1)
	if len(first.Store) != 1 || second.Store != nil {
		t.Fatalf("first %v second %v", first.Store, second.Store)
	}
}

func TestNoSpillOutOfReach(t *testing.T) {
	w, belt, near, far := overflow(t, true)
	w.Remove(near.ID)
	w.Remove(far.ID)
	put(t, w, Storage, 9, 9, E, "") // (9,9): 8 away
	w.beltAccept(belt, E, Gear)
	steps(w, 100)
	if len(belt.Items) != 1 {
		t.Fatal("spilled into a storage out of reach")
	}
}
