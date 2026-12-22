package factory

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// start runs the runner's loop; stop ends it and waits.
func (f *fixture) start(r *Runner) (stop func()) {
	ctx, cancel := context.WithCancel(f.ctx)
	done := make(chan struct{})
	go func() { r.Run(ctx); close(done) }()
	var once sync.Once
	stop = func() { once.Do(func() { cancel(); <-done }) }
	f.t.Cleanup(stop)
	return stop
}

func place(x, y int) func(w *sim.World) error {
	return func(w *sim.World) error {
		_, err := w.Place(sim.Conveyor, x, y, sim.E, "")
		return err
	}
}

func pieces(r *Runner) (n int) {
	r.View(func(w *sim.World, _ bool) { n = len(w.Pieces) })
	return
}

func TestCommandWhilePausedAppliesAndSaves(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	f.start(r)
	before := pieces(r)
	tick, _, _ := world(r)
	if err := r.Do(f.ctx, place(8, 5)); err != nil {
		t.Fatal(err)
	}
	if pieces(r) != before+1 {
		t.Fatal("piece not placed")
	}
	if tick2, _, _ := world(r); tick2 != tick {
		t.Fatalf("command advanced tick %d -> %d", tick, tick2)
	}
	saved, ok, err := f.st.LoadFactory(f.ctx)
	if err != nil || !ok {
		t.Fatalf("not saved: %v %v", ok, err)
	}
	w, err := sim.Decode(saved.World)
	if err != nil || len(w.Pieces) != before+1 || saved.Tick != tick {
		t.Fatalf("snapshot has %d pieces tick %d (err %v)", len(w.Pieces), saved.Tick, err)
	}
}

func TestCommandWhileRunningKeepsTickRate(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	f.rec("A", store.HookUserPromptSubmit, "")
	f.start(r)
	waitFor(t, func() bool { tk, _, _ := world(r); return tk >= 2 })
	t0, start := func() int64 { tk, _, _ := world(r); return tk }(), time.Now()
	for i := 0; i < 20; i++ {
		if err := r.Do(f.ctx, place(2+i%12, 5+i/12)); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(300 * time.Millisecond)
	tk, _, _ := world(r)
	elapsed := time.Since(start)
	if max := int64(elapsed/tickEvery) + 1; tk-t0 > max {
		t.Fatalf("%d ticks in %v (max %d): commands caused extra ticks", tk-t0, elapsed, max)
	}
	if tk == t0 {
		t.Fatal("ticking stopped")
	}
}

func TestFailingCommandReturnsErrorAndStaysClean(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	if err := r.Save(f.ctx); err != nil { // clear the new world's dirty flag
		t.Fatal(err)
	}
	f.start(r)
	if err := r.Do(f.ctx, place(8, 5)); err != nil {
		t.Fatal(err)
	}
	if err := r.Do(f.ctx, func(*sim.World) error { return nil }); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	r.dirty = false
	r.mu.Unlock()
	if err := r.Do(f.ctx, place(8, 5)); err == nil { // overlap
		t.Fatal("overlapping place succeeded")
	}
	r.mu.Lock()
	dirty := r.dirty
	r.mu.Unlock()
	if dirty {
		t.Fatal("failed command marked the world dirty")
	}
}

func TestDoAfterStopAndCancelled(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	stop := f.start(r)
	stop()
	res := make(chan error, 1)
	go func() { res <- r.Do(f.ctx, place(8, 5)) }()
	select {
	case err := <-res:
		if !errors.Is(err, ErrStopped) {
			t.Fatalf("got %v, want ErrStopped", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Do hung after Run stopped")
	}

	r2 := f.runner() // never started: nobody takes the command
	ctx, cancel := context.WithCancel(f.ctx)
	cancel()
	if err := r2.Do(ctx, place(8, 5)); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
}

func TestFeedOrderCapAndAfter(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	f.rec("A", store.HookUserPromptSubmit, "")
	for i := 0; i < 60; i++ {
		f.rec("A", store.HookPostToolUse, "Edit")
	}
	f.step(r, 1)
	feed := r.Feed(0)
	if len(feed) != feedKeep {
		t.Fatalf("feed has %d entries, want %d", len(feed), feedKeep)
	}
	for i := 1; i < len(feed); i++ {
		if feed[i].ID <= feed[i-1].ID {
			t.Fatal("feed not oldest first")
		}
	}
	if last := feed[len(feed)-1]; last.ID != 61 || last.Item != sim.ItemFor("Edit", true) || last.Hook != sim.HookPostToolUse {
		t.Fatalf("last entry %+v", last)
	}
	if got := r.Feed(55); len(got) != 6 || got[0].ID != 56 {
		t.Fatalf("Feed(55) = %d entries starting at %d", len(got), got[0].ID)
	}
	if len(r.Feed(61)) != 0 {
		t.Fatal("Feed after the newest should be empty")
	}
}

func TestFeedAmountZeroWhenRateLimitedAndStopShips(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	f.rec("A", store.HookUserPromptSubmit, "")
	f.rec("A", store.HookPostToolUse, "Edit")
	f.rec("A", store.HookStop, "")
	f.step(r, 1)
	feed := r.Feed(0)
	if len(feed) != 2 || feed[0].N != sim.PerEvent || feed[1].Hook != sim.HookStop || feed[1].Session != "A" {
		t.Fatalf("feed %+v", feed)
	}
}

func TestDoneOncePerStopNotStale(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	sub := r.Subscribe()
	defer sub.Close()
	f.rec("A", store.HookUserPromptSubmit, "")
	f.rec("A", store.HookPostToolUse, "Edit")
	f.rec("A", store.HookStop, "")
	f.step(r, 1)
	c := sub.Take()
	if len(c.Done) != 1 || c.Done[0].Session != "A" || c.Done[0].Report == nil || !c.Feed || !c.World {
		t.Fatalf("change %+v", c)
	}
	f.step(r, 3)
	if c := sub.Take(); len(c.Done) != 0 {
		t.Fatalf("done fired again: %+v", c)
	}
}

func TestStaleStopGivesNoDone(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	sub := r.Subscribe()
	defer sub.Close()
	f.rec("A", store.HookUserPromptSubmit, "")
	f.rec("A", store.HookStop, "")
	f.step(r, 1)
	sub.Take()
	// Mark the next Stop stale directly in the log: late events are stored with Stale set.
	f.now = f.now.Add(time.Second)
	if _, err := f.st.RecordEvent(f.ctx, store.Event{MachineID: f.machine, Session: "A", Hook: store.HookStop,
		OK: true, At: f.now.Add(-time.Hour), ReceivedAt: f.now}); err != nil {
		t.Fatal(err)
	}
	f.step(r, 1)
	if c := sub.Take(); len(c.Done) != 0 {
		t.Fatalf("stale stop signalled done: %+v", c)
	}
}

func TestCoalescedNotificationsKeepDone(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	sub := r.Subscribe()
	defer sub.Close()
	for _, s := range []string{"A", "B", "C"} {
		f.rec(s, store.HookUserPromptSubmit, "")
		f.rec(s, store.HookStop, "")
		f.step(r, 1) // three notifications, never read in between
	}
	if len(sub.C) != 1 {
		t.Fatalf("%d signals queued, want 1 coalesced", len(sub.C))
	}
	<-sub.C
	if c := sub.Take(); len(c.Done) != 3 {
		t.Fatalf("done %v, want 3 ids", c.Done)
	}
}

func TestNeverReadingSubscriberDoesNotBlock(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	r.Subscribe()
	f.rec("A", store.HookUserPromptSubmit, "")
	done := make(chan struct{})
	go func() {
		f.step(r, 50)
		r.notify(Change{World: true})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("a subscriber that never reads blocked the runner")
	}
}

func TestCommandAndPauseNotify(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	f.start(r)
	sub := r.Subscribe()
	defer sub.Close()
	if err := r.Do(f.ctx, place(8, 5)); err != nil {
		t.Fatal(err)
	}
	if c := sub.Take(); !c.World {
		t.Fatalf("command didn't notify: %+v", c)
	}
	f.rec("A", store.HookUserPromptSubmit, "")
	r.Wake()
	var toggled bool
	waitFor(t, func() bool { toggled = toggled || sub.Take().Toggle; return toggled })
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestPanickingCommandIsAnErrorAndLoopSurvives(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	f.start(r)
	err := r.Do(f.ctx, func(w *sim.World) error {
		var p *sim.Piece
		_ = p.Kind // nil dereference
		return nil
	})
	if err == nil {
		t.Fatal("panicking command returned nil")
	}
	before := pieces(r) // would deadlock if the world stayed locked
	if err := r.Do(f.ctx, place(8, 5)); err != nil {
		t.Fatalf("loop did not survive: %v", err)
	}
	if pieces(r) != before+1 {
		t.Fatal("piece not placed after the panic")
	}
}

func TestCommandSavedBeforeDoReturns(t *testing.T) {
	for i := 0; i < 20; i++ {
		f := newFixture(t)
		r := f.runner()
		f.start(r)
		if err := r.Do(f.ctx, place(8, 5)); err != nil {
			t.Fatal(err)
		}
		saved, ok, err := f.st.LoadFactory(f.ctx)
		if err != nil || !ok {
			t.Fatalf("run %d: not saved when Do returned: %v %v", i, ok, err)
		}
		w, err := sim.Decode(saved.World)
		if err != nil || len(w.Pieces) != pieces(r) {
			t.Fatalf("run %d: snapshot stale", i)
		}
	}
}
