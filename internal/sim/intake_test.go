package sim

import "testing"

func portY(w *World, id string) int {
	if p := w.port(id); p != nil {
		return p.Y
	}
	return -1
}

func TestPortPlacement(t *testing.T) {
	w := New()
	w.SetOpen([]string{"A"})
	w.SetOpen([]string{"A", "B"})
	if portY(w, "A") != 0 || portY(w, "B") != 2 {
		t.Fatalf("ports at %d, %d", portY(w, "A"), portY(w, "B"))
	}
	if p := w.port("A"); p.Dir != E || w.At(0, 1) != p {
		t.Fatalf("port A is %+v", p)
	}
	w.SetOpen([]string{"B"}) // A's turn ended: its port stays
	if portY(w, "A") != 0 || w.Session("A").Open {
		t.Fatal("closed intake lost its port or stayed open")
	}
	w.Enqueue("A", Coal)
	w.EndSession("A")
	if portY(w, "A") != -1 || w.Session("A") == nil || len(w.Session("A").Queue) != 1 {
		t.Fatal("SessionEnd should remove the port and keep the queue")
	}
	w.SetOpen([]string{"B", "C"})
	if portY(w, "C") != 0 || portY(w, "B") != 2 {
		t.Fatalf("C at %d, B at %d", portY(w, "C"), portY(w, "B"))
	}
	w.SetOpen([]string{"A", "B", "C"}) // A came back
	if portY(w, "A") != 4 || w.Session("A").Ended {
		t.Fatalf("A back at %d", portY(w, "A"))
	}

	w.EndSession("B") // nothing queued: forgotten
	if w.Session("B") != nil {
		t.Fatal("ended empty session kept")
	}
}

func TestPortReclaimsOldestClosed(t *testing.T) {
	w := New() // 12 rows: 6 slots
	ids := []string{"s1", "s2", "s3", "s4", "s5", "s6"}
	for i := range ids {
		w.SetOpen(ids[:i+1])
	}
	w.SetOpen(ids[2:]) // s1 and s2 close; s1 opened first
	w.SetOpen(append(ids[2:], "s7"))
	if portY(w, "s7") != 0 || portY(w, "s1") != -1 || portY(w, "s2") != 2 {
		t.Fatalf("s7 at %d, s1 at %d, s2 at %d", portY(w, "s7"), portY(w, "s1"), portY(w, "s2"))
	}
	all := append(ids[1:], "s7", "s8") // s8: every port open, so it waits
	w.SetOpen(all)
	if portY(w, "s8") != -1 {
		t.Fatal("s8 got a port with all six open")
	}
	w.SetOpen(append(ids[2:], "s7", "s8")) // s2 closes: s8 takes its slot
	if portY(w, "s8") != 2 {
		t.Fatalf("s8 at %d", portY(w, "s8"))
	}
}

func TestPortOutput(t *testing.T) {
	w := New()
	w.SetOpen([]string{"A"})
	belt := put(t, w, Conveyor, 1, 0, E, "") // only the top front cell has a belt
	w.Enqueue("A", IronOre, CopperOre, Coal, Slag, Crystal, IronOre)
	steps(w, 20) // outputs on ticks 5, 10, 15, 20
	if n := len(w.Session("A").Queue); n != 2 {
		t.Fatalf("queue %d, want 2", n)
	}
	if len(belt.Items) != 4 || belt.Items[0].Item != IronOre || belt.Items[3].Item != Slag {
		t.Fatalf("belt holds %v, want the first four in order", belt.Items)
	}
	w.SetOpen(nil) // turn over: the port stops
	steps(w, 50)
	if n := len(w.Session("A").Queue); n != 2 {
		t.Fatalf("closed port put items out: queue %d", n)
	}
	for i := 0; i < IntakeQueueMax+10; i++ {
		w.Enqueue("A", Coal)
	}
	if n := len(w.Session("A").Queue); n != IntakeQueueMax {
		t.Fatalf("queue %d, want cap %d", n, IntakeQueueMax)
	}
}

func TestDockAndShip(t *testing.T) {
	w := New()
	d := put(t, w, Dock, 10, 2, W, "")
	in := put(t, w, Conveyor, 13, 2, W, "")
	in.Items = []BeltItem{{Item: Slag, Pos: TileLen}}
	if !w.give([2]int{10, 2}, E, Gear) || !w.give([2]int{11, 3}, N, Crystal) || w.give([2]int{10, 2}, E, Slag) {
		t.Fatal("dock should take gear and crystal, refuse slag")
	}
	steps(w, 10)
	if len(in.Items) != 1 {
		t.Fatal("slag got into the dock")
	}
	got := w.Ship()
	if got[Gear] != 1 || got[Crystal] != 1 || w.Shipped[Gear] != 1 || d.Stock != nil {
		t.Fatalf("ship: %v, total %v, stock %v", got, w.Shipped, d.Stock)
	}
	w.give([2]int{10, 2}, E, Gear)
	w.Ship()
	if w.Shipped[Gear] != 2 {
		t.Fatalf("shipped total %v", w.Shipped)
	}
}
