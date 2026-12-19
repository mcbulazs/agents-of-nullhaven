package sim

// Session is a Claude Code session as the factory sees it: its intake port (an
// Intake piece with this session id) and the items waiting to come out of it.
type Session struct {
	ID      string `json:"id"`
	Open    bool   `json:"open,omitempty"`     // intake open (mirrored from the event store)
	Ended   bool   `json:"ended,omitempty"`    // SessionEnd seen: no port until it comes back
	Opened  int64  `json:"opened,omitempty"`   // World.Seq when it last opened
	Queue   []Item `json:"queue,omitempty"`    // waiting to come out of the port, oldest first
	Turn    Counts `json:"turn"`               // items its events gave since its intake last opened
	Calls   Calls  `json:"calls"`              // its tool calls since then, by group
	StartAt int64  `json:"start_at,omitempty"` // client time (unix ms) of the prompt that opened this turn

	Recent []int64 `json:"recent,omitempty"` // event times (unix ms) in the trailing minute
	Carry  int     `json:"carry,omitempty"`  // half-rate remainder, see resources.go

	fresh      Counts // enqueued since the last SetOpen: events applied in the same step that opens the port
	freshCalls Calls  // calls counted since the last SetOpen, likewise
}

// session returns the session with id, creating it if needed.
func (w *World) session(id string) *Session {
	for _, s := range w.Sessions {
		if s.ID == id {
			return s
		}
	}
	s := &Session{ID: id}
	w.Sessions = append(w.Sessions, s)
	return s
}

// Session returns the session with id, or nil.
func (w *World) Session(id string) *Session {
	for _, s := range w.Sessions {
		if s.ID == id {
			return s
		}
	}
	return nil
}

// port returns the intake piece of session id, or nil.
func (w *World) port(id string) *Piece {
	for _, p := range w.Pieces {
		if p.Kind == Intake && p.Session == id {
			return p
		}
	}
	return nil
}

// AnyOpen says whether any intake is open, that is, whether the factory runs.
func (w *World) AnyOpen() bool {
	for _, s := range w.Sessions {
		if s.Open {
			return true
		}
	}
	return false
}

// SetOpen marks exactly the sessions in ids as open (the event store decides that)
// and gives every open session a port.
func (w *World) SetOpen(ids []string) {
	open := make(map[string]bool, len(ids))
	for _, id := range ids {
		open[id] = true
		w.session(id) // creates new sessions in the order given
	}
	for _, s := range w.Sessions {
		if open[s.ID] && !s.Open {
			w.Seq++
			s.Opened = w.Seq
			s.Ended = false
			s.Turn = s.fresh // a new turn; keeps what this step's events already gave
			s.Calls = s.freshCalls
		}
		s.Open = open[s.ID]
		s.fresh = Counts{}
		s.freshCalls = Calls{}
	}
	for _, s := range w.Sessions {
		if s.Open && w.port(s.ID) == nil {
			w.placePort(s)
		}
	}
}

// placePort puts s's port on column 0 in the first free two-row slot. If there is
// none, it takes the slot of the closed session that opened longest ago; with every
// port open, s gets no port for now and its items wait.
func (w *World) placePort(s *Session) {
	for y := 0; y+1 < w.H; y += 2 {
		if w.At(0, y) == nil && w.At(0, y+1) == nil {
			if _, err := w.add(&Piece{Kind: Intake, X: 0, Y: y, Dir: E, Session: s.ID}); err == nil {
				return
			}
		}
	}
	var oldest *Piece
	var oldestSeq int64
	for _, p := range w.Pieces {
		if p.Kind != Intake {
			continue
		}
		if o := w.Session(p.Session); o != nil && !o.Open && (oldest == nil || o.Opened < oldestSeq) {
			oldest, oldestSeq = p, o.Opened
		}
	}
	if oldest != nil {
		x, y := oldest.X, oldest.Y
		w.remove(oldest)
		w.add(&Piece{Kind: Intake, X: x, Y: y, Dir: E, Session: s.ID})
	}
}

// EndSession handles SessionEnd: the intake closes and its port leaves the floor.
// Waiting items stay with the session in case it comes back.
func (w *World) EndSession(id string) {
	s := w.session(id)
	s.Open, s.Ended = false, true
	if p := w.port(id); p != nil {
		w.remove(p)
	}
	w.forget()
}

// forget drops ended sessions with nothing left in their queue.
func (w *World) forget() {
	kept := w.Sessions[:0]
	for _, s := range w.Sessions {
		if !s.Ended || len(s.Queue) > 0 {
			kept = append(kept, s)
		}
	}
	w.Sessions = kept
}

// Enqueue adds items to session id's queue, up to IntakeQueueMax, and returns how many
// fit. The session's turn tally counts those.
func (w *World) Enqueue(id string, items ...Item) int {
	s := w.session(id)
	n := 0
	for _, it := range items {
		if len(s.Queue) >= IntakeQueueMax {
			break
		}
		s.Queue = append(s.Queue, it)
		s.Turn[it]++
		s.fresh[it]++
		n++
	}
	return n
}

// updateIntake puts the next waiting item out every IntakeEvery ticks while the
// session's intake is open, alternating the two cells in front of the port.
func (w *World) updateIntake(p *Piece) {
	if w.Tick%IntakeEvery != 0 {
		return
	}
	s := w.Session(p.Session)
	if s == nil || !s.Open || len(s.Queue) == 0 {
		return
	}
	cells, dirs := p.outputs()
	for k := 0; k < len(cells); k++ {
		i := (p.Next + k) % len(cells)
		if w.give(cells[i], dirs[i], s.Queue[0]) {
			s.Queue = s.Queue[1:]
			if len(s.Queue) == 0 {
				s.Queue = nil
			}
			p.Next = (i + 1) % len(cells)
			return
		}
	}
}
