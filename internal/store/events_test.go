package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fixture is a store with one machine ("laptop", id 1).
type fixture struct {
	t  *testing.T
	s  *Store
	t0 time.Time
}

func newFixture(t *testing.T) *fixture {
	s := openTest(t)
	t0 := time.UnixMilli(1_800_000_000_000)
	if _, err := s.PutMachine(context.Background(), "laptop", []byte("h"), t0); err != nil {
		t.Fatal(err)
	}
	return &fixture{t: t, s: s, t0: t0}
}

// rec records an event on session "s1" at t0+sec (client and server time alike).
func (f *fixture) rec(sec int, hook, tool, id string) Recorded {
	f.t.Helper()
	at := f.t0.Add(time.Duration(sec) * time.Second)
	r, err := f.s.RecordEvent(context.Background(), Event{
		MachineID: 1, Session: "s1", Project: "proj", Hook: hook, Tool: tool, OK: true,
		ToolUseID: id, At: at, ReceivedAt: at,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return r
}

func (f *fixture) open() bool {
	var open bool
	f.s.db.QueryRow("SELECT open FROM sessions WHERE id = 's1'").Scan(&open)
	return open
}

func TestTurnOpensAndCloses(t *testing.T) {
	f := newFixture(t)
	if r := f.rec(0, HookUserPromptSubmit, "", ""); !r.Opened {
		t.Fatal("prompt should open")
	}
	if r := f.rec(1, HookPostToolUse, "Edit", "toolu_1"); r.Opened || !f.open() {
		t.Fatal("tool use should keep it open without reopening")
	}
	if r := f.rec(2, HookStop, "", ""); !r.Closed || f.open() {
		t.Fatal("stop should close")
	}
	if r := f.rec(3, HookPostToolUse, "Read", "toolu_2"); !r.Opened {
		t.Fatal("tool use on a closed session should reopen")
	}
	if r := f.rec(4, HookSessionEnd, "", ""); !r.Closed {
		t.Fatal("session end should close")
	}
	var ended bool
	f.s.db.QueryRow("SELECT ended_at IS NOT NULL FROM sessions").Scan(&ended)
	if !ended {
		t.Fatal("session end should set ended_at")
	}
}

func TestLateToolUseDoesNotReopen(t *testing.T) {
	f := newFixture(t)
	f.rec(0, HookUserPromptSubmit, "", "")
	f.rec(5, HookStop, "", "")
	// The last tool call's hook (client time 4 s) arrives after Stop.
	if r := f.rec(4, HookPostToolUse, "Bash", "toolu_late"); r.Opened || f.open() {
		t.Fatal("late tool use reopened the intake")
	}
	var n int
	f.s.db.QueryRow("SELECT count(*) FROM events").Scan(&n)
	if n != 3 {
		t.Fatalf("late event not stored: %d events", n)
	}
	evs, _ := f.s.EventsAfter(context.Background(), 0, 10)
	if len(evs) != 3 || evs[0].Stale || evs[1].Stale || !evs[2].Stale {
		t.Fatalf("stale flags: %+v", evs)
	}
}

func TestToolUseAtSameTimeAsStopDoesNotReopen(t *testing.T) {
	f := newFixture(t)
	f.rec(0, HookUserPromptSubmit, "", "")
	f.rec(5, HookStop, "", "")
	if r := f.rec(5, HookPostToolUse, "Bash", "toolu_tie"); r.Opened {
		t.Fatal("tie reopened the intake")
	}
}

func TestStaleStopDoesNotClose(t *testing.T) {
	f := newFixture(t)
	f.rec(10, HookUserPromptSubmit, "", "")
	if r := f.rec(9, HookStop, "", ""); r.Closed || !f.open() {
		t.Fatal("stop from the previous turn closed the new one")
	}
}

func TestDuplicateToolUse(t *testing.T) {
	f := newFixture(t)
	f.rec(0, HookPostToolUse, "Edit", "toolu_1")
	if r := f.rec(1, HookPostToolUse, "Edit", "toolu_1"); !r.Duplicate {
		t.Fatal("want duplicate")
	}
	// Events without an id are never duplicates.
	f.rec(2, HookStop, "", "")
	if r := f.rec(3, HookStop, "", ""); r.Duplicate {
		t.Fatal("id-less event flagged duplicate")
	}
	var n int
	f.s.db.QueryRow("SELECT count(*) FROM events").Scan(&n)
	if n != 3 {
		t.Fatalf("events = %d, want 3", n)
	}
}

func TestSessionOwnedByOtherMachine(t *testing.T) {
	f := newFixture(t)
	f.rec(0, HookUserPromptSubmit, "", "")
	f.s.PutMachine(context.Background(), "pc", []byte("h2"), f.t0)
	_, err := f.s.RecordEvent(context.Background(), Event{MachineID: 2, Session: "s1",
		Hook: HookStop, OK: true, At: f.t0, ReceivedAt: f.t0})
	if !errors.Is(err, ErrSessionMachine) {
		t.Fatalf("got %v", err)
	}
}
