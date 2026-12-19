package sim

import "testing"

func call(w *World, s, tool string, ok bool, at int64) {
	w.Apply(Event{Session: s, Hook: HookPostToolUse, Tool: tool, OK: ok, At: at})
}

// A whole turn: the prompt opens it, calls are counted by group, the Stop ships a
// dock and the report has it all.
func TestTurnReport(t *testing.T) {
	w := New()
	d := put(t, w, Dock, 5, 5, E, "")
	w.Apply(Event{Session: "A", Hook: HookUserPromptSubmit, At: 1_000})
	call(w, "A", "Edit", true, 1_100) // same step as the prompt: must survive SetOpen
	w.SetOpen([]string{"A"})
	for i, tool := range []string{"Write", "Read", "Grep", "Bash", "WebFetch", "mcp__x", "Edit"} {
		call(w, "A", tool, i != 6, int64(2_000+i))
	}
	for i := 0; i < 31; i++ {
		w.dockAccept(d, Gear)
	}
	w.dockAccept(d, IronPlate)
	shipOrder(w, Gear, 30, 3)
	g := w.Apply(Event{Session: "A", Hook: HookStop, At: 193_000})
	r := g.Report
	if r == nil {
		t.Fatal("no report")
	}
	want := Calls{Edit: 2, Read: 2, Bash: 1, Web: 1, Other: 1, Failed: 1}
	if r.Calls != want || r.Calls.Total() != 8 {
		t.Fatalf("calls %+v", r.Calls)
	}
	if r.Gave[IronOre] != 2*PerEvent || r.Gave[Slag] != PerEvent || r.DurationMS != 192_000 {
		t.Fatalf("gave %v duration %d", r.Gave, r.DurationMS)
	}
	if r.ShipCredits != 31*Prices[Gear]+Prices[IronPlate] || r.Shipped[Gear] != 31 {
		t.Fatalf("shipped %v for %d", r.Shipped, r.ShipCredits)
	}
	if len(r.Settled.Orders) != 1 || !r.Settled.Orders[0].Paid || r.Credits != w.Credits || r.RP != w.RP {
		t.Fatalf("settled %+v", r.Settled)
	}
	if r.Headline != "8 tool calls became 31 gears." {
		t.Fatalf("headline %q", r.Headline)
	}
}

func TestParallelSessionsCountTheirOwnCalls(t *testing.T) {
	w := New()
	w.SetOpen([]string{"A", "B"})
	call(w, "A", "Edit", true, 1)
	call(w, "A", "Edit", true, 2)
	call(w, "B", "Read", true, 3)
	ra := w.Apply(Event{Session: "A", Hook: HookStop}).Report
	w.SetOpen([]string{"B"})
	rb := w.Apply(Event{Session: "B", Hook: HookStop}).Report
	if ra.Calls != (Calls{Edit: 2}) || rb.Calls != (Calls{Read: 1}) {
		t.Fatalf("A %+v B %+v", ra.Calls, rb.Calls)
	}
	// A's next turn starts its count from zero.
	w.SetOpen([]string{"A"})
	call(w, "A", "Bash", true, 4)
	if w.Session("A").Calls != (Calls{Bash: 1}) {
		t.Fatalf("new turn %+v", w.Session("A").Calls)
	}
}

func TestStaleStopHasNoReport(t *testing.T) {
	w := New()
	if g := w.Apply(Event{Session: "A", Hook: HookStop, Stale: true}); g.Report != nil {
		t.Fatal("stale stop reported")
	}
}

func TestHeadline(t *testing.T) {
	for _, c := range []struct {
		calls   int
		shipped Counts
		want    string
	}{
		{1, Counts{}, "1 tool call, but nothing reached a dock."},
		{12, counts(Gear, 3, Circuit, 1), "12 tool calls became 1 circuit."},
		{5, counts(CopperWire, 9), "5 tool calls became 9 copper wire."},
		{5, counts(Lens, 2), "5 tool calls became 2 lenses."},
		{5, counts(IronPlate, 4), "5 tool calls became 4 iron plates."},
	} {
		if got := headline(c.calls, c.shipped); got != c.want {
			t.Errorf("%d %v: %q", c.calls, c.shipped, got)
		}
	}
}
