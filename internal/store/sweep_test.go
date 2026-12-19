package store

import (
	"context"
	"testing"
	"time"
)

func TestCloseSilent(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.rec(0, HookUserPromptSubmit, "", "")
	f.rec(60, HookPostToolUse, "Edit", "toolu_1")

	// 9 min 59 s after the last event: still open.
	if n, _ := f.s.CloseSilent(ctx, f.t0.Add(60*time.Second).Add(-time.Second)); n != 0 || !f.open() {
		t.Fatal("closed too early")
	}
	if n, _ := f.s.CloseSilent(ctx, f.t0.Add(61*time.Second)); n != 1 || f.open() {
		t.Fatal("not closed after silence")
	}
	// A real event later reopens it.
	if r := f.rec(2000, HookPostToolUse, "Read", "toolu_2"); !r.Opened {
		t.Fatal("event after timeout should reopen")
	}
}

func TestPruneEvents(t *testing.T) {
	f := newFixture(t)
	f.rec(0, HookUserPromptSubmit, "", "")
	f.rec(100, HookStop, "", "")
	n, err := f.s.PruneEvents(context.Background(), f.t0.Add(50*time.Second))
	if err != nil || n != 1 {
		t.Fatalf("pruned %d, %v", n, err)
	}
	// Everything is old now, but the newest event stays so ids keep growing.
	n, err = f.s.PruneEvents(context.Background(), f.t0.Add(time.Hour))
	if last, _ := f.s.LastEventID(context.Background()); err != nil || n != 0 || last != 2 {
		t.Fatalf("pruned %d, last id %d, %v", n, last, err)
	}
}

func TestQueries(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.rec(0, HookUserPromptSubmit, "", "")
	f.rec(1, HookPostToolUse, "Edit", "toolu_1")
	ss, err := f.s.OpenSessions(ctx)
	if err != nil || len(ss) != 1 || ss[0].Machine != "laptop" || ss[0].Project != "proj" || ss[0].Events != 2 {
		t.Fatalf("open sessions: %+v %v", ss, err)
	}
	evs, err := f.s.RecentEvents(ctx, 1)
	if err != nil || len(evs) != 1 || evs[0].Tool != "Edit" || evs[0].Machine != "laptop" {
		t.Fatalf("recent: %+v %v", evs, err)
	}
}

func TestEventsSince(t *testing.T) {
	f := newFixture(t)
	f.rec(0, HookUserPromptSubmit, "", "")
	f.rec(5, HookPostToolUse, "Read", "toolu_1")
	f.rec(9, HookStop, "", "")
	evs, err := f.s.EventsSince(context.Background(), f.t0.Add(time.Second))
	if err != nil || len(evs) != 2 || evs[0].Tool != "Read" || evs[0].Machine != "laptop" || evs[1].Hook != HookStop {
		t.Fatalf("events since: %+v %v", evs, err)
	}
}
