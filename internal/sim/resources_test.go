package sim

import "testing"

func TestItemFor(t *testing.T) {
	for tool, want := range map[string]Item{
		"Edit": IronOre, "Write": IronOre, "NotebookEdit": IronOre,
		"Read": CopperOre, "Grep": CopperOre, "Glob": CopperOre,
		"Bash":      Coal,
		"WebSearch": Crystal, "WebFetch": Crystal, "Task": Crystal, "Agent": Crystal,
		"mcp__penpot__execute_code": CopperOre, "": CopperOre,
	} {
		if got := ItemFor(tool, true); got != want {
			t.Errorf("%q: %v, want %v", tool, got, want)
		}
	}
	if ItemFor("Edit", false) != Slag {
		t.Error("failed call should give slag")
	}
}

func TestApplyQueues(t *testing.T) {
	w := New()
	w.Apply(Event{Session: "A", Hook: HookUserPromptSubmit, At: 1000})
	w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Edit", OK: true, At: 1100})
	w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Bash", OK: false, At: 1200})
	q := w.Session("A").Queue
	if len(q) != 2*PerEvent || q[0] != IronOre || q[PerEvent] != Slag {
		t.Fatalf("queue %v", q)
	}
	if w.port("A") != nil {
		t.Fatal("port placed without SetOpen")
	}
}

func TestDiminishingReturns(t *testing.T) {
	w := New()
	for i := 0; i < 130; i++ {
		w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Read", OK: true, At: int64(1000 + i*100)})
	}
	// 60 at full rate, 60 at half, 10 for nothing.
	if want := 60*PerEvent + 60*PerEvent/2; len(w.Session("A").Queue) != want {
		t.Fatalf("queued %d, want %d", len(w.Session("A").Queue), want)
	}
	// A minute later the window is empty again.
	w.Session("A").Queue = nil
	w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Read", OK: true, At: 1000 + 129*100 + RateWindow})
	if len(w.Session("A").Queue) != PerEvent {
		t.Fatalf("after the window: %d", len(w.Session("A").Queue))
	}
	// Another session has its own rate.
	w.Apply(Event{Session: "B", Hook: HookPostToolUse, Tool: "Read", OK: true, At: 1000})
	if len(w.Session("B").Queue) != PerEvent {
		t.Fatal("rate shared between sessions")
	}
}

func TestHalfRateCarry(t *testing.T) {
	s := &Session{}
	for i := 0; i < FullRate; i++ {
		s.amount(int64(i))
	}
	got := 0
	for i := 0; i < 10; i++ {
		got += s.amount(int64(FullRate + i))
	}
	if got != 10*PerEvent/2 {
		t.Fatalf("10 half-rate events gave %d", got)
	}
}

func TestApplyStopAndEnd(t *testing.T) {
	w := New()
	w.SetOpen([]string{"A"})
	put(t, w, Dock, 5, 5, N, "")
	w.give([2]int{5, 5}, S, Gear)
	w.Apply(Event{Session: "A", Hook: HookStop})
	if w.Shipped[Gear] != 1 {
		t.Fatal("Stop didn't ship")
	}
	w.Apply(Event{Session: "A", Hook: HookSessionEnd})
	if w.port("A") != nil || w.Session("A") != nil {
		t.Fatal("SessionEnd left the port or the empty session")
	}
}

func TestStaleLifecycleIgnored(t *testing.T) {
	w := New()
	w.SetOpen([]string{"A"})
	put(t, w, Dock, 5, 5, N, "")
	w.give([2]int{5, 5}, S, Gear)
	w.Apply(Event{Session: "A", Hook: HookStop, Stale: true})
	w.Apply(Event{Session: "A", Hook: HookSessionEnd, Stale: true})
	if w.Shipped[Gear] != 0 || w.port("A") == nil {
		t.Fatal("a stale Stop shipped or a stale SessionEnd removed the port")
	}
	w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Edit", OK: true, Stale: true})
	if len(w.Session("A").Queue) != PerEvent {
		t.Fatal("a stale tool call should still give resources")
	}
}
