package sim

import (
	"reflect"
	"testing"
)

func TestNewWorldOffersThreeOrders(t *testing.T) {
	w := New()
	if len(w.Orders) != 3 {
		t.Fatalf("%d orders", len(w.Orders))
	}
	seen := map[Item]bool{}
	for _, o := range w.Orders {
		if seen[o.Item] || o.Item == Circuit || o.Item == Lens || o.Turns < OrderMinTurns || o.Turns > OrderMaxTurns ||
			o.Credits <= 0 || o.RP < OrderMinRP {
			t.Fatalf("order %+v", o)
		}
		seen[o.Item] = true
	}
	valid(t, w)
}

func TestSameHistorySameOrders(t *testing.T) {
	a, b := New(), New()
	for i := 0; i < 20; i++ {
		a.settle(Counts{})
		b.settle(Counts{})
	}
	if !reflect.DeepEqual(a.Orders, b.Orders) {
		t.Fatal("orders differ")
	}
}

// shipOrder replaces w's orders with a single ship order.
func shipOrder(w *World, it Item, target, turns int) *Order {
	w.NextOrder++
	o := &Order{ID: w.NextOrder, Kind: OrderShip, Item: it, Target: target, Turns: turns, Credits: 100, RP: 5}
	w.Orders = []*Order{o}
	return o
}

func TestShipOrderFillsOverTwoTurnsAndPaysOnce(t *testing.T) {
	w := New()
	o := shipOrder(w, Gear, 10, 3)
	s := w.settle(counts(Gear, 6))
	if o.Progress != 6 || o.Turns != 2 || len(s.Orders) != 1 || s.Orders[0].Before != 0 || s.Credits != 0 {
		t.Fatalf("turn 1: %+v %+v", o, s)
	}
	c, rp := w.Credits, w.RP
	s = w.settle(counts(Gear, 9))
	if !s.Orders[0].Paid || s.Orders[0].Before != 6 || s.Orders[0].Order.Progress != 10 || w.Credits != c+100 || w.RP != rp+5 || s.RP != 5 {
		t.Fatalf("turn 2: %+v, credits %d rp %d", s, w.Credits, w.RP)
	}
	for _, n := range w.Orders {
		if n.ID == o.ID {
			t.Fatal("paid order still offered")
		}
	}
	if len(w.Orders) != 3 {
		t.Fatalf("slots not refilled: %d", len(w.Orders))
	}
}

func TestOldestOrderCountsFirst(t *testing.T) {
	w := New()
	old := shipOrder(w, Gear, 5, 3)
	young := &Order{ID: w.NextOrder + 1, Kind: OrderShip, Item: Gear, Target: 5, Turns: 3, Credits: 10, RP: 2}
	w.NextOrder++
	w.Orders = append(w.Orders, young)
	w.settle(counts(Gear, 7))
	if old.Progress != 5 || young.Progress != 2 {
		t.Fatalf("old %d young %d", old.Progress, young.Progress)
	}
}

func TestOrderExpires(t *testing.T) {
	w := New()
	o := shipOrder(w, Gear, 10, 2)
	w.settle(Counts{})
	c := w.Credits
	s := w.settle(counts(Gear, 3))
	if !s.Orders[0].Expired || s.Orders[0].Order.Progress != 3 || w.Credits != c {
		t.Fatalf("%+v", s)
	}
	for _, n := range w.Orders {
		if n.ID == o.ID {
			t.Fatal("expired order still offered")
		}
	}
}

// A recycle order counts live, shows ready, and pays at the turn end.
func TestRecycleOrderReadyPaysAtTurnEnd(t *testing.T) {
	w := newPowered()
	w.NextOrder++
	o := &Order{ID: w.NextOrder, Kind: OrderRecycle, Item: Slag, Target: 3, Turns: 4, Credits: 30, RP: 3}
	w.Orders = []*Order{o}
	rid, _ := w.Place(Recycler, 5, 3, E, "")
	for i := 0; i < 5; i++ {
		w.machineAccept(w.Piece(rid), Slag)
	}
	steps(w, 100)
	if !o.Ready() || o.Progress != 3 {
		t.Fatalf("order %+v", o)
	}
	rp := w.RP
	s := w.settle(Counts{})
	if !s.Orders[0].Paid || w.RP != rp+3 {
		t.Fatalf("%+v", s)
	}
}

func TestOrderSlotResearchAddsOrder(t *testing.T) {
	w := New()
	w.RP = CostExpansion1 + CostOrderSlot4
	w.Research(Expansion1)
	if err := w.Research(OrderSlot4); err != nil {
		t.Fatal(err)
	}
	if len(w.Orders) != 4 {
		t.Fatalf("%d orders", len(w.Orders))
	}
}

func TestCircuitOrdersAfterResearch(t *testing.T) {
	w := New()
	w.Unlocked = []string{SorterFilters, Circuits}
	saw := false
	for i := 0; i < 60 && !saw; i++ {
		w.settle(Counts{})
		for _, o := range w.Orders {
			saw = saw || o.Item == Circuit
		}
	}
	if !saw {
		t.Fatal("no circuit order in 60 turns")
	}
}

// A shipping Stop settles the orders.
func TestStopSettles(t *testing.T) {
	w := New()
	shipOrder(w, Gear, 1, 3)
	d := put(t, w, Dock, 5, 5, E, "")
	w.dockAccept(d, Gear)
	w.SetOpen([]string{"A"})
	g := w.Apply(Event{Session: "A", Hook: HookStop})
	if len(g.Settled.Orders) != 1 || !g.Settled.Orders[0].Paid {
		t.Fatalf("%+v", g.Settled)
	}
	g = w.Apply(Event{Session: "A", Hook: HookStop, Stale: true})
	if g.Settled.Orders != nil {
		t.Fatal("stale stop settled")
	}
}

func TestBadOrderDoesNotDecode(t *testing.T) {
	for _, s := range []string{
		`{"orders":[{"id":1,"kind":"ship","item":"gear","target":0,"turns":3}],"next_order":1}`,
		`{"orders":[{"id":1,"kind":"recycle","item":"gear","target":5,"turns":3}],"next_order":1}`,
		`{"orders":[{"id":4,"kind":"ship","item":"gear","target":5,"turns":3}],"next_order":1}`,
	} {
		if _, err := Decode([]byte(s)); err == nil {
			t.Errorf("decoded %s", s)
		}
	}
}
