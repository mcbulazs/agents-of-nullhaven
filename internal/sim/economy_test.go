package sim

import (
	"errors"
	"testing"
)

func TestNewWorldStartsWithCredits(t *testing.T) {
	if w := New(); w.Credits != StartCredits || w.RP != 0 {
		t.Fatalf("credits %d rp %d", w.Credits, w.RP)
	}
}

func TestPlaceCharges(t *testing.T) {
	w := New()
	if _, err := w.Place(Smelter, 3, 3, E, ""); err != nil {
		t.Fatal(err)
	}
	if w.Credits != StartCredits-Costs[Smelter] {
		t.Fatalf("credits %d", w.Credits)
	}
	before := w.Credits
	for _, k := range []Kind{Conveyor, Splitter, Merger} {
		if _, err := w.Place(k, 8+int(k), 1, E, ""); err != nil {
			t.Fatal(err)
		}
	}
	if w.Credits != before {
		t.Fatalf("belts cost: %d → %d", before, w.Credits)
	}
}

func TestPlaceWithoutCreditsFails(t *testing.T) {
	w := New()
	w.Credits = Costs[Dock] - 1
	n := len(w.Pieces)
	if _, err := w.Place(Dock, 3, 3, E, ""); !errors.Is(err, ErrNoCredits) {
		t.Fatalf("err = %v", err)
	}
	if len(w.Pieces) != n || w.Credits != Costs[Dock]-1 {
		t.Fatal("failed place changed the world")
	}
}

func TestFailedPlaceDoesNotCharge(t *testing.T) {
	w := New()
	if _, err := w.Place(Smelter, 0, 3, E, ""); err == nil {
		t.Fatal("placed on column 0")
	}
	if w.Credits != StartCredits {
		t.Fatalf("credits %d", w.Credits)
	}
}

// Remove refunds in full, so remove + undo (place again) costs nothing.
func TestRemoveRefundsAndUndoIsFree(t *testing.T) {
	w := New()
	id, _ := w.Place(Assembler, 3, 3, E, "gear")
	if err := w.Remove(id); err != nil {
		t.Fatal(err)
	}
	if w.Credits != StartCredits {
		t.Fatalf("after remove %d", w.Credits)
	}
	if _, err := w.Place(Assembler, 3, 3, E, "gear"); err != nil {
		t.Fatal(err)
	}
	if w.Credits != StartCredits-Costs[Assembler] {
		t.Fatalf("after undo %d", w.Credits)
	}
}

func TestShipPays(t *testing.T) {
	w := New()
	id, _ := w.Place(Dock, 3, 3, E, "")
	d := w.Piece(id)
	for _, it := range []Item{Gear, Gear, Circuit, IronOre, IronPlate} {
		w.dockAccept(d, it)
	}
	before := w.Credits
	w.Ship()
	want := 2*Prices[Gear] + Prices[Circuit] + Prices[IronOre] + Prices[IronPlate]
	if w.Credits-before != want {
		t.Fatalf("paid %d, want %d", w.Credits-before, want)
	}
}

func TestOldSnapshotGetsStartCredits(t *testing.T) {
	w, err := Decode([]byte(p2Snapshot))
	if err != nil {
		t.Fatal(err)
	}
	if w.Credits != StartCredits || !w.Economy {
		t.Fatalf("credits %d economy %v", w.Credits, w.Economy)
	}
	w.Credits = 7
	w2 := valid(t, w)
	if w2.Credits != 7 {
		t.Fatalf("round trip credits %d", w2.Credits)
	}
	if _, err := Decode([]byte(`{"economy":true,"credits":-1}`)); err == nil {
		t.Fatal("negative credits decoded")
	}
}

// Pieces from before credits existed were free: removing them refunds nothing.
func TestOldPiecesRefundNothing(t *testing.T) {
	w, err := Decode([]byte(p2Snapshot))
	if err != nil {
		t.Fatal(err)
	}
	before := w.Credits
	if err := w.Remove(w.At(3, 2).ID); err != nil { // the smelter
		t.Fatal(err)
	}
	if w.Credits != before {
		t.Fatalf("refunded %d for a free piece", w.Credits-before)
	}
}

func TestBadCountersDoNotDecode(t *testing.T) {
	for _, s := range []string{`{"economy":true,"next_order":-5}`, `{"economy":true,"recycled":-1}`,
		`{"orders":[{"id":1,"kind":"ship","item":"gear","target":5,"turns":3},{"id":1,"kind":"ship","item":"coal","target":5,"turns":3}],"next_order":2}`} {
		if _, err := Decode([]byte(s)); err == nil {
			t.Errorf("decoded %s", s)
		}
	}
}
