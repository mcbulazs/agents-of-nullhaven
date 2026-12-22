// Package factory runs the simulation on the server: it feeds new events from the
// event log to the world, ticks 10 times a second while at least one intake is open,
// sleeps otherwise, and saves snapshots.
package factory

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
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
	cmds  chan command  // commands for the run loop
	done  chan struct{} // closed when Run returns

	subMu sync.Mutex
	subs  map[*Subscription]struct{}

	mu       sync.Mutex
	world    *sim.World
	cursor   int64 // last event id applied
	running  bool
	dirty    bool // changed since the last save
	lastSave time.Time
	feed     []FeedEntry // the last feedKeep, oldest first
}

// command is a function for the run loop to run on the world.
type command struct {
	fn    func(w *sim.World) error
	reply chan error
}

// New loads the saved factory, or starts an empty one that skips the events already
// in the log (they happened before the factory existed). now may be nil (time.Now).
func New(ctx context.Context, st *store.Store, now func() time.Time) (*Runner, error) {
	if now == nil {
		now = time.Now
	}
	r := &Runner{store: st, now: now, wake: make(chan struct{}, 1), cmds: make(chan command),
		done: make(chan struct{}), subs: map[*Subscription]struct{}{}}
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

	var ch Change
	r.mu.Lock()
	for _, e := range evs {
		ev := sim.Event{Session: e.Session, Hook: e.Hook, Tool: e.Tool, OK: e.OK, At: e.At.UnixMilli(), Stale: e.Stale}
		g := r.world.Apply(ev)
		r.cursor = e.ID
		r.dirty = true
		ch.World = true
		if fe, ok := feedEntry(e.ID, e.At, ev, g); ok {
			r.feed = append(r.feed, fe)
			ch.Feed = true
			if g.Ship {
				ch.Done = append(ch.Done, Done{Session: e.Session, Report: g.Report})
			}
		}
	}
	if len(r.feed) > feedKeep {
		r.feed = append(r.feed[:0], r.feed[len(r.feed)-feedKeep:]...)
	}
	r.world.SetOpen(open)
	was := r.running
	r.running = r.world.AnyOpen()
	ch.Toggle = r.running != was
	if r.running {
		r.world.Step()
		r.dirty = true
	}
	ran := r.running
	r.mu.Unlock()
	if ran || ch.Toggle {
		ch.World = true
	}
	if ch.World || ch.Feed || ch.Toggle || len(ch.Done) > 0 {
		r.notify(ch)
	}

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
	f := store.Factory{Version: sim.SnapshotVersion, Tick: r.world.Tick, EventCursor: r.cursor, World: data,
		Credits: r.world.Credits, RP: r.world.RP, SavedAt: r.now()}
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

// Do runs fn on the world in the Run goroutine, between steps, with the world
// locked, and returns fn's error. A nil result marks the world changed; a command
// never ticks the world. It works while the factory is paused or running. Do
// returns ctx.Err() if ctx ends first (fn may still have run) and an error if Run
// has returned. fn must not keep the world.
func (r *Runner) Do(ctx context.Context, fn func(w *sim.World) error) error {
	c := command{fn: fn, reply: make(chan error, 1)}
	select {
	case r.cmds <- c:
	case <-r.done:
		return ErrStopped
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-c.reply: // the loop always answers a command it took
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// ErrStopped is what Do returns once Run has returned.
var ErrStopped = errors.New("factory runner stopped")

// command runs one command. It leaves the timer alone, so the tick rate holds. A
// paused factory has no Step coming that would save the change, so it saves here.
// It answers last, so a caller that got nil sees the change saved and notified. A
// panic in fn comes back as an error instead of killing the run loop.
func (r *Runner) command(ctx context.Context, c command) {
	err := r.runCommand(c.fn)
	paused := false
	if err == nil {
		r.mu.Lock()
		paused = !r.running
		r.mu.Unlock()
		r.notify(Change{World: true})
		if paused {
			if err := r.Save(ctx); err != nil && ctx.Err() == nil {
				slog.Error("factory save after command", "err", err)
			}
		}
	}
	c.reply <- err
}

// runCommand runs fn with the world locked, turning a panic into an error. A
// panicking fn may have half-changed the world, so that case counts as a change.
func (r *Runner) runCommand(fn func(w *sim.World) error) (err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	defer func() {
		if p := recover(); p != nil {
			r.dirty = true
			err = fmt.Errorf("command panicked: %v", p)
		}
	}()
	if err = fn(r.world); err == nil {
		r.dirty = true
	}
	return err
}

// Run steps every 100 ms while the factory runs and waits for Wake (or 1 s) while it
// is paused, until ctx is done; then it saves.
func (r *Runner) Run(ctx context.Context) {
	defer close(r.done)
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
		case c := <-r.cmds:
			r.command(ctx, c)
			continue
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
