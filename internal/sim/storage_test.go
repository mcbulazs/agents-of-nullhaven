package sim

import "testing"

// A belt of slag runs into a recycler: it all goes, each pays and counts.
func TestRecyclerTakesSlag(t *testing.T) {
	w := newPowered()
	rid, _ := w.Place(Recycler, 5, 3, E, "")
	r := w.Piece(rid)
	bid, _ := w.Place(Conveyor, 4, 3, E, "")
	belt := w.Piece(bid)
	before := w.Credits
	fed := 0
	for i := 0; i < 400; i++ {
		if fed < 6 && w.beltAccept(belt, E, Slag) {
			fed++
		}
		w.Step()
	}
	if fed != 6 || len(belt.Items) != 0 || r.M != nil {
		t.Fatalf("fed %d, belt %v, recycler %+v", fed, belt.Items, r.M)
	}
	if w.Recycled != 6 || w.Credits-before != 6*RecycleCredits {
		t.Fatalf("recycled %d, paid %d", w.Recycled, w.Credits-before)
	}
	if w.machineAccept(r, IronOre) {
		t.Fatal("recycler took ore")
	}
	for i := 0; i < RecyclerBuffer; i++ {
		if !w.machineAccept(r, Slag) {
			t.Fatalf("buffer refused slag %d", i)
		}
	}
	if w.machineAccept(r, Slag) {
		t.Fatal("buffer over its size")
	}
	valid(t, w)
}

// An unpowered recycler is slow too.
func TestRecyclerNeedsPower(t *testing.T) {
	w := New()
	rid, _ := w.Place(Recycler, 5, 3, E, "")
	w.machineAccept(w.Piece(rid), Slag)
	steps(w, RecyclerRecipes[0].Ticks+2)
	if w.Recycled != 0 {
		t.Fatal("unpowered recycler at full speed")
	}
	steps(w, 4*RecyclerRecipes[0].Ticks)
	if w.Recycled != 1 {
		t.Fatalf("recycled %d", w.Recycled)
	}
}

func TestStorageKeepsOrderAndOutputs(t *testing.T) {
	w := New()
	sid, _ := w.Place(Storage, 3, 3, E, "")
	s := w.Piece(sid)
	for _, it := range []Item{Gear, Slag, IronOre} {
		if !w.storageAccept(s, it) {
			t.Fatal("refused")
		}
	}
	if fl, _ := w.Contents(); fl[Gear] != 1 || fl[Slag] != 1 {
		t.Fatalf("contents %v", fl)
	}
	valid(t, w)
	bid, _ := w.Place(Conveyor, 5, 3, E, "") // the top front cell
	belt := w.Piece(bid)
	var got []Item
	for i := 0; i < 200 && len(got) < 3; i++ {
		w.Step()
		if n := len(belt.Items); n > 0 && belt.Items[0].Pos >= TileLen {
			got = append(got, belt.Items[0].Item)
			belt.Items = belt.Items[1:]
		}
	}
	if len(got) != 3 || got[0] != Gear || got[1] != Slag || got[2] != IronOre || s.Store != nil {
		t.Fatalf("out %v, left %v", got, s.Store)
	}
}

func TestStorageFull(t *testing.T) {
	w := New()
	sid, _ := w.Place(Storage, 3, 3, E, "")
	s := w.Piece(sid)
	for i := 0; i < StorageMax; i++ {
		w.storageAccept(s, Coal)
	}
	if w.storageAccept(s, Coal) {
		t.Fatal("took more than StorageMax")
	}
	s.Store = append(s.Store, Coal)
	if _, err := Decode(mustEncode(t, w)); err == nil {
		t.Fatal("oversized storage decoded")
	}
}

func mustEncode(t *testing.T, w *World) []byte {
	t.Helper()
	b, err := w.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return b
}
