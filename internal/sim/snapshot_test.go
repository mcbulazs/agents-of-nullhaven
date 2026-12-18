package sim

import (
	"bytes"
	"os"
	"testing"
)

// starter loads testdata/layouts/starter.json: two intake slots feed a main line;
// splitters drop ore into two smelters; plates and wire go past a gear and a circuit
// assembler; everything ends in the dock.
func starter(t *testing.T) *World {
	t.Helper()
	b, err := os.ReadFile("../../testdata/layouts/starter.json")
	if err != nil {
		t.Fatal(err)
	}
	w, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// busy runs a starter factory with a steady mix of tool calls for n ticks.
func busy(w *World, from, n int) {
	tools := []string{"Edit", "Read", "Edit", "Grep", "Bash", "Write", "Read", "WebSearch"}
	for i := from; i < from+n; i++ {
		if i%7 == 0 {
			w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: tools[(i/7)%len(tools)], OK: true, At: int64(i * 100)})
		}
		w.Step()
	}
}

func TestStarterMakesGoods(t *testing.T) {
	w := starter(t)
	w.SetOpen([]string{"A"})
	busy(w, 0, 3000)
	w.Ship()
	if w.Shipped[Gear] == 0 || w.Shipped[Circuit] == 0 || w.Shipped[Coal] == 0 || w.Shipped[Crystal] == 0 {
		t.Fatalf("shipped %v", w.Shipped)
	}
}

// Saving and loading mid-run changes nothing: N ticks, save, load, M ticks is the same
// as N+M ticks straight through.
func TestSnapshotResume(t *testing.T) {
	straight := starter(t)
	straight.SetOpen([]string{"A"})
	busy(straight, 0, 1500)

	half := starter(t)
	half.SetOpen([]string{"A"})
	busy(half, 0, 700)
	b, err := half.Encode()
	if err != nil {
		t.Fatal(err)
	}
	resumed, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	busy(resumed, 700, 800)

	x, _ := straight.Encode()
	y, _ := resumed.Encode()
	if !bytes.Equal(x, y) {
		t.Fatalf("resumed world differs from the straight run:\n%s\n%s", x, y)
	}
}
