// Package factory runs the simulation on the server: it feeds new events from the
// event log to the world, ticks 10 times a second while at least one intake is open,
// sleeps otherwise, and saves snapshots.
package factory

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/mcbulazs/tokenworks/internal/sim"
	"github.com/mcbulazs/tokenworks/internal/store"
)

const (
	tickEvery = time.Second / sim.TicksPerSecond
	idleEvery = time.Second      // check for events this often while paused (Wake is faster)
	saveEvery = 30 * time.Second // while running
	batch     = 500              // events read per step
)

// Runner owns the world. Step and Run are for one goroutine; View and Wake are safe
// from any.
type Runner struct {
	store *store.Store
	now   func() time.Time
	wake  chan struct{}

	mu       sync.Mutex
	world    *sim.World
	cursor   int64 // last event id applied
	running  bool
	dirty    bool // changed since the last save
	lastSave time.Time
}

// New loads the saved factory, or starts an empty one that skips the events already
// in the log (they happened before the factory existed). now may be nil (time.Now).
func New(ctx context.Context, st *store.Store, now func() time.Time) (*Runner, error) {
	if now == nil {
		now = time.Now
	}
	r := &Runner{store: st, now: now, wake: make(chan struct{}, 1)}
	f, ok, err := st.LoadFactory(ctx)
	if err != nil {
		return nil, err
	}
	if ok {
		if f.Version != sim.SnapshotVersion {
			return nil, fmt.Errorf("factory snapshot version %d, this build reads %d", f.Version, sim.SnapshotVersion)
		}
		if r.world, err = sim.Decode(f.World); err != nil {
			return nil, fmt.Errorf("factory snapshot: %w", err)
		}
		r.cursor = f.EventCursor
		last, err := st.LastEventID(ctx)
		if err != nil {
			return nil, err
		}
		if last < r.cursor { // the event log was emptied: ids started again
			slog.Warn("event ids went back below the factory's cursor; resetting it", "cursor", r.cursor, "last", last)
			r.cursor = last
		}
	} else {
		r.world = sim.New()
		if r.cursor, err = st.LastEventID(ctx); err != nil {
			return nil, err
		}
		r.dirty = true
	}
	r.lastSave = now()
	return r, nil
}

// Wake tells a paused runner that events arrived.
func (r *Runner) Wake() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

// View calls fn with the world locked. fn must not keep it.
func (r *Runner) View(fn func(w *sim.World, running bool)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	fn(r.world, r.running)
}

// Step applies new events, mirrors which intakes are open, ticks once if any is
// open, and saves when the factory pauses or every 30 s while it runs.
// It reports whether it ticked.
func (r *Runner) Step(ctx context.Context) (bool, error) {
	evs, err := r.store.EventsAfter(ctx, r.cursor, batch)
	if err != nil {
		return false, err
	}
	open, err := r.store.OpenSessionIDs(ctx)
	if err != nil {
		return false, err
	}

	r.mu.Lock()
	for _, e := range evs {
		r.world.Apply(sim.Event{Session: e.Session, Hook: e.Hook, Tool: e.Tool, OK: e.OK, At: e.At.UnixMilli(), Stale: e.Stale})
		r.cursor = e.ID
		r.dirty = true
	}
	r.world.SetOpen(open)
	r.running = r.world.AnyOpen()
	if r.running {
		r.world.Step()
		r.dirty = true
	}
	ran := r.running
	r.mu.Unlock()

	if r.dirty && (!ran || r.now().Sub(r.lastSave) >= saveEvery) {
		if err := r.Save(ctx); err != nil {
			return ran, err
		}
	}
	return ran, nil
}

// Save writes a snapshot.
func (r *Runner) Save(ctx context.Context) error {
	r.mu.Lock()
	data, err := r.world.Encode()
	f := store.Factory{Version: sim.SnapshotVersion, Tick: r.world.Tick, EventCursor: r.cursor, World: data, SavedAt: r.now()}
	r.mu.Unlock()
	if err != nil {
		return err
	}
	if err := r.store.SaveFactory(ctx, f); err != nil {
		return err
	}
	r.mu.Lock()
	r.dirty, r.lastSave = false, f.SavedAt
	r.mu.Unlock()
	return nil
}

// Run steps every 100 ms while the factory runs and waits for Wake (or 1 s) while it
// is paused, until ctx is done; then it saves.
func (r *Runner) Run(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	ran := false
	for {
		wake := r.wake
		if ran {
			wake = nil // running: tick on the timer only, so it stays at 10/s
		}
		select {
		case <-ctx.Done():
			if err := r.Save(context.Background()); err != nil {
				slog.Error("factory save on shutdown", "err", err)
			}
			return
		case <-timer.C:
		case <-wake:
		}
		start := time.Now()
		var err error
		ran, err = r.Step(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Error("factory step", "err", err)
		}
		next := idleEvery
		if ran {
			next = max(tickEvery-time.Since(start), 0)
		}
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(next)
	}
}
