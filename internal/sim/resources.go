package sim

// Hook names, as the event log stores them.
const (
	HookUserPromptSubmit = "UserPromptSubmit"
	HookPostToolUse      = "PostToolUse"
	HookStop             = "Stop"
	HookSessionEnd       = "SessionEnd"
)

// Event is one Claude hook call, as the factory sees it.
type Event struct {
	Session string
	Hook    string
	Tool    string
	OK      bool
	At      int64 // client time, unix ms
	Stale   bool  // arrived after a newer open/close of its session: no lifecycle effects
}

// ItemFor is the raw material a tool call gives.
func ItemFor(tool string, ok bool) Item {
	if !ok {
		return Slag
	}
	if it, found := toolItems[tool]; found {
		return it
	}
	return CopperOre
}

// Apply feeds one event to the factory. Whether an intake is open is not decided
// here but by the event store (SetOpen), which knows about late and duplicate events.
//
//   - PostToolUse queues raw material at the session's intake;
//   - Stop ships every dock (a turn finished);
//   - SessionEnd takes the session's port off the floor.
//
// A stale Stop or SessionEnd (late, out of order) only registers the session.
func (w *World) Apply(ev Event) {
	switch ev.Hook {
	case HookUserPromptSubmit:
		w.session(ev.Session)
	case HookPostToolUse:
		s := w.session(ev.Session)
		n := s.amount(ev.At)
		it := ItemFor(ev.Tool, ev.OK)
		for i := 0; i < n; i++ {
			w.Enqueue(ev.Session, it)
		}
	case HookStop:
		w.session(ev.Session)
		if !ev.Stale {
			w.Ship()
		}
	case HookSessionEnd:
		if ev.Stale {
			w.session(ev.Session)
		} else {
			w.EndSession(ev.Session)
		}
	}
}

// amount is how many items an event at time at gives, counting it towards the
// session's rate.
func (s *Session) amount(at int64) int {
	kept := s.Recent[:0]
	for _, t := range s.Recent {
		if t > at-RateWindow && t <= at+RateWindow {
			kept = append(kept, t)
		}
	}
	n := len(kept)
	kept = append(kept, at)
	if len(kept) > HalfRate { // only the count up to HalfRate matters
		kept = kept[len(kept)-HalfRate:]
	}
	s.Recent = kept
	switch {
	case n < FullRate:
		return PerEvent
	case n < HalfRate:
		s.Carry += PerEvent
		give := s.Carry / 2
		s.Carry %= 2
		return give
	}
	return 0
}
