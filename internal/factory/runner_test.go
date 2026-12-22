package factory

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

type fixture struct {
	t       *testing.T
	ctx     context.Context
	path    string
	st      *store.Store
	machine int64
	now     time.Time
	n       int
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{t: t, ctx: context.Background(), path: filepath.Join(t.TempDir(), "tw.db"),
		now: time.UnixMilli(1_800_000_000_000).UTC()}
	f.reopen()
	if _, err := f.st.PutMachine(f.ctx, "laptop", []byte("hash"), f.now); err != nil {
		t.Fatal(err)
	}
	m, err := f.st.MachineByTokenHash(f.ctx, []byte("hash"))
	if err != nil {
		t.Fatal(err)
	}
	f.machine = m.ID
	return f
}

func (f *fixture) reopen() {
	if f.st != nil {
		f.st.Close()
	}
	st, err := store.Open(f.path)
	if err != nil {
		f.t.Fatal(err)
	}
	f.st = st
	f.t.Cleanup(func() { st.Close() })
}

// rec records an event one second after the previous one.
func (f *fixture) rec(session, hook, tool string) {
	f.t.Helper()
	f.now = f.now.Add(time.Second)
	f.n++
	ev := store.Event{MachineID: f.machine, Session: session, Hook: hook, Tool: tool, OK: true,
		At: f.now, ReceivedAt: f.now}
	if hook == store.HookPostToolUse {
		ev.ToolUseID = "toolu_" + string(rune('a'+f.n%26)) + time.Duration(f.n).String()
	}
	if _, err := f.st.RecordEvent(f.ctx, ev); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) runner() *Runner {
	r, err := New(f.ctx, f.st, func() time.Time { return f.now })
	if err != nil {
		f.t.Fatal(err)
	}
	return r
}

func (f *fixture) step(r *Runner, n int) (ticked int) {
	f.t.Helper()
	for i := 0; i < n; i++ {
		ran, err := r.Step(f.ctx)
		if err != nil {
			f.t.Fatal(err)
		}
		if ran {
			ticked++
		}
	}
	return ticked
}

func world(r *Runner) (tick int64, queue int, port bool) {
	r.View(func(w *sim.World, _ bool) {
		tick = w.Tick
		for _, s := range w.Sessions {
			queue += len(s.Queue)
		}
		for _, p := range w.Pieces {
			port = port || p.Kind == sim.Intake
		}
	})
	return
}

func TestTicksOnlyWhileOpen(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	if n := f.step(r, 10); n != 0 {
		t.Fatalf("ticked %d times with no intake open", n)
	}
	f.rec("A", store.HookUserPromptSubmit, "")
	f.rec("A", store.HookPostToolUse, "Edit")
	if n := f.step(r, 3); n != 3 {
		t.Fatalf("ticked %d of 3 with A open", n)
	}
	if tick, queue, port := world(r); tick != 3 || queue != sim.PerEvent || !port {
		t.Fatalf("tick %d queue %d port %v", tick, queue, port)
	}
	f.rec("A", store.HookStop, "")
	if n := f.step(r, 5); n != 0 {
		t.Fatalf("ticked %d times after Stop", n)
	}
	// Pausing saved the factory, cursor included.
	saved, ok, err := f.st.LoadFactory(f.ctx)
	if err != nil || !ok || saved.Tick != 3 || saved.EventCursor != 3 {
		t.Fatalf("saved %+v ok %v err %v", saved, ok, err)
	}
}

func TestSavesEvery30sWhileRunning(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	f.rec("A", store.HookUserPromptSubmit, "")
	f.step(r, 51)
	if _, ok, _ := f.st.LoadFactory(f.ctx); ok {
		t.Fatal("saved before 30 s passed")
	}
	f.now = f.now.Add(30 * time.Second)
	f.step(r, 1)
	saved, ok, _ := f.st.LoadFactory(f.ctx)
	if !ok || saved.Tick != 52 {
		t.Fatalf("saved %v tick %d, want 52", ok, saved.Tick)
	}
	f.step(r, 10)
	if again, _, _ := f.st.LoadFactory(f.ctx); again.Tick != 52 {
		t.Fatalf("saved again at tick %d right after a save", again.Tick)
	}
}

func TestRestartResumesFromCursor(t *testing.T) {
	f := newFixture(t)
	f.rec("old", store.HookUserPromptSubmit, "") // before the factory existed: skipped
	f.rec("old", store.HookPostToolUse, "Edit")
	f.rec("old", store.HookStop, "")
	r := f.runner()
	f.rec("A", store.HookUserPromptSubmit, "")
	for i := 0; i < 4; i++ {
		f.rec("A", store.HookPostToolUse, "Read")
	}
	f.step(r, 1)
	if err := r.Save(f.ctx); err != nil {
		t.Fatal(err)
	}
	tick, queue, _ := world(r)
	if r.world.Session("old") != nil {
		t.Fatal("events from before the factory were applied")
	}

	f.reopen() // server restart
	r2 := f.runner()
	f.step(r2, 1) // nothing new: must not apply the four Reads again
	tick2, queue2, _ := world(r2)
	if tick2 != tick+1 || queue2 > queue {
		t.Fatalf("after restart tick %d queue %d, before tick %d queue %d", tick2, queue2, tick, queue)
	}
	f.rec("A", store.HookPostToolUse, "Read")
	f.step(r2, 1)
	if _, q, _ := world(r2); q != queue2+sim.PerEvent {
		t.Fatalf("new event: queue %d, want %d", q, queue2+sim.PerEvent)
	}
}

func TestRunWakesAndSavesOnShutdown(t *testing.T) {
	f := newFixture(t)
	r := f.runner()
	ctx, cancel := context.WithCancel(f.ctx)
	done := make(chan struct{})
	go func() { r.Run(ctx); close(done) }()

	f.rec("A", store.HookUserPromptSubmit, "")
	r.Wake()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if tick, _, _ := world(r); tick >= 3 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("runner didn't start ticking")
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	<-done
	tick, _, _ := world(r)
	saved, _, _ := f.st.LoadFactory(f.ctx)
	if saved.Tick != tick {
		t.Fatalf("saved tick %d, world tick %d", saved.Tick, tick)
	}
}

// If the event log was emptied and ids started again, the factory must not skip new events.
func TestCursorAheadOfLogIsReset(t *testing.T) {
	f := newFixture(t)
	data, _ := sim.New().Encode()
	f.st.SaveFactory(f.ctx, store.Factory{Version: sim.SnapshotVersion, EventCursor: 50_000, World: data, SavedAt: f.now})
	r := f.runner()
	f.rec("A", store.HookUserPromptSubmit, "")
	f.rec("A", store.HookPostToolUse, "Edit")
	f.step(r, 1)
	if _, queue, _ := world(r); queue != sim.PerEvent {
		t.Fatalf("queue %d: new events were skipped", queue)
	}
}
