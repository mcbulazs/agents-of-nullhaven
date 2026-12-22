package factory

import (
	"sync"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
)

const feedKeep = 50 // feed entries the runner remembers

// FeedEntry is one thing the factory took from Claude: a tool call that gave raw
// material, or a Stop that shipped the docks.
type FeedEntry struct {
	ID      int64      `json:"id"` // event id
	At      time.Time  `json:"at"`
	Session string     `json:"session"`
	Hook    string     `json:"hook"`
	Tool    string     `json:"tool,omitempty"`
	OK      bool       `json:"ok"`
	Item    sim.Item   `json:"item,omitempty"` // PostToolUse: the raw material
	N       int        `json:"n"`              // how many it gave; 0 when rate-limited
	Shipped sim.Counts `json:"shipped"`        // Stop: what left the docks
}

// feedEntry makes the feed entry for an applied event, if it belongs in the feed.
func feedEntry(id int64, at time.Time, ev sim.Event, g sim.Gave) (FeedEntry, bool) {
	e := FeedEntry{ID: id, At: at, Session: ev.Session, Hook: ev.Hook, Tool: ev.Tool, OK: ev.OK}
	switch ev.Hook {
	case sim.HookPostToolUse:
		e.Item, e.N = g.Item, g.N
	case sim.HookStop:
		if !g.Ship {
			return e, false
		}
		e.Shipped = g.Shipped
	default:
		return e, false
	}
	return e, true
}

// Feed returns the remembered feed entries with an event id above after, oldest first.
func (r *Runner) Feed(after int64) []FeedEntry {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []FeedEntry
	for _, e := range r.feed {
		if e.ID > after {
			out = append(out, e)
		}
	}
	return out
}

// Change says what happened since a subscriber last took its changes.
type Change struct {
	World  bool   // the world changed (events applied, a tick, a command)
	Feed   bool   // new feed entries
	Toggle bool   // the factory started or paused
	Done   []Done // turns that finished (a Stop that shipped), each once
}

// Done is a finished turn: the session and its turn report.
type Done struct {
	Session string
	Report  *sim.Report
}

func (c *Change) merge(o Change) {
	c.World = c.World || o.World
	c.Feed = c.Feed || o.Feed
	c.Toggle = c.Toggle || o.Toggle
	c.Done = append(c.Done, o.Done...)
}

// Subscription gets a signal on C whenever something changed. Signals coalesce (C
// holds at most one), so Take returns everything gathered since the last Take,
// Done ids included. A subscriber that never reads costs the runner nothing but the
// ids it collects, so Close it.
type Subscription struct {
	C <-chan struct{}

	r       *Runner
	signal  chan struct{}
	mu      sync.Mutex
	pending Change
}

// Subscribe starts a subscription.
func (r *Runner) Subscribe() *Subscription {
	sig := make(chan struct{}, 1)
	s := &Subscription{C: sig, signal: sig, r: r}
	r.subMu.Lock()
	r.subs[s] = struct{}{}
	r.subMu.Unlock()
	return s
}

// Take returns and clears what changed since the last Take.
func (s *Subscription) Take() Change {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.pending
	s.pending = Change{}
	return c
}

// Close ends the subscription.
func (s *Subscription) Close() {
	s.r.subMu.Lock()
	delete(s.r.subs, s)
	s.r.subMu.Unlock()
}

// notify tells every subscriber, without ever blocking.
func (r *Runner) notify(c Change) {
	r.subMu.Lock()
	defer r.subMu.Unlock()
	for s := range r.subs {
		s.mu.Lock()
		s.pending.merge(c)
		s.mu.Unlock()
		select {
		case s.signal <- struct{}{}:
		default:
		}
	}
}
