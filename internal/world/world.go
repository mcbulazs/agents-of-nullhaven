package world

import (
	"errors"
	"slices"
)

const (
	// Reach is how many steps from held land the hero scouts.
	Reach = 2
	// MaxWaiting is how many finds wait while there's no fog in reach; the oldest go first.
	MaxWaiting = 10
)

// Find is what a turn uncovers: the encounter the agent's turn made (internal/encounter).
type Find struct {
	Ref   string `json:"ref,omitempty"` // the turn, hashed; never its session id
	Kind  string `json:"kind"`          // run.js's kind: boss, swarm, explore or waves
	Twist string `json:"twist,omitempty"`
	Seed  uint32 `json:"seed"`
}

// Board is the player's progress on one region's map.
type Board struct {
	Found map[string]Find `json:"found,omitempty"` // uncovered, not beaten
	Taken []string        `json:"taken,omitempty"` // beaten, in order
}

// State is a player's whole map, stored as JSON.
type State struct {
	Boards  []Board  `json:"boards"`         // one per opened region
	Depth   int      `json:"depth"`          // of the Null's Edge map
	Seed    uint64   `json:"seed"`           // of the player's Edge maps
	Head    *Spot    `json:"head,omitempty"` // where the player pointed the hero
	Waiting []Find   `json:"waiting,omitempty"`
	Used    []string `json:"used,omitempty"` // turns already applied, while their reports live

	edge *Map
}

// Spot is a place in a region.
type Spot struct {
	Region int    `json:"region"`
	Key    string `json:"key"`
}

// What a place looks like to the player.
const (
	Fogged = "fogged"
	Found  = "found"
	Taken  = "taken"
	Closed = "closed"
)

// Errors of the player's moves.
var (
	ErrNoPlace = errors.New("no such place")
	ErrNotOpen = errors.New("this place can't be fought now")
	ErrNoScout = errors.New("the hero can't scout there")
)

// New starts a map for a player whose top region is top: the shortest way through every region
// already passed is taken, the top one starts at its camp. first is the encounter that waits at
// the first place of the first region, so a new player can fight before any turn.
func New(seed uint64, top int, first Find) *State {
	s := &State{Seed: seed}
	for r := 0; r <= min(top, Last); r++ {
		s.open()
		if r < top && r < Last {
			s.Boards[r].Taken = s.Map(r).shortest()
		}
	}
	if top == 0 {
		s.Boards[0].Found[maps.Maps[0].Places[0].Key] = first
	}
	return s
}

func (s *State) open() { s.Boards = append(s.Boards, Board{Found: map[string]Find{}}) }

// Top is the newest region opened.
func (s *State) Top() int { return len(s.Boards) - 1 }

// Map is a region's map (the current one, for Null's Edge).
func (s *State) Map(region int) *Map {
	if region < Last {
		return maps.Maps[region]
	}
	if s.edge == nil {
		s.edge = makeEdge(s.Seed, s.Depth)
	}
	return s.edge
}

// held is the land scouting and fighting start from: the camp and what's taken, or, on a
// one-way map, only the last place taken.
func (s *State) held(region int) []string {
	taken := s.Boards[region].Taken
	if s.Map(region).OneWay {
		if len(taken) == 0 {
			return []string{Camp}
		}
		return taken[len(taken)-1:]
	}
	return append([]string{Camp}, taken...)
}

// Status is how a place stands.
func (s *State) Status(region int, key string) string {
	b := s.Boards[region]
	if slices.Contains(b.Taken, key) {
		return Taken
	}
	if m := s.Map(region); m.OneWay {
		if _, ok := m.steps(s.held(region)...)[key]; !ok {
			return Closed
		}
	}
	if _, ok := b.Found[key]; ok {
		return Found
	}
	return Fogged
}

// CanFight says whether a place is found and joined to held land.
func (s *State) CanFight(region int, key string) bool {
	return s.Status(region, key) == Found && s.Map(region).steps(s.held(region)...)[key] == 1
}

// Blessed says whether a region's shrine is taken and its gatekeeper still stands: the hero
// carries one more potion there.
func (s *State) Blessed(region int) bool {
	b := s.Boards[region]
	if slices.Contains(b.Taken, GateKey) {
		return false
	}
	for _, p := range s.Map(region).Places {
		if p.Type == Shrine && slices.Contains(b.Taken, p.Key) {
			return true
		}
	}
	return false
}

// Point sends the hero toward a fogged place of an opened region; an empty key takes the order
// back. Turns that came before it must be applied first (Apply).
func (s *State) Point(region int, key string) error {
	if key == "" {
		s.Head = nil
		return nil
	}
	if region < 0 || region > s.Top() {
		return ErrNoPlace
	}
	if _, ok := s.Map(region).Place(key); !ok {
		return ErrNoPlace
	}
	if s.Status(region, key) != Fogged {
		return ErrNoScout
	}
	s.Head = &Spot{region, key}
	return nil
}

// Apply scouts with new turns, in order of their end. patient is the personality's say when the
// player gave no order: a patient hero looks at everything near held land first, any other goes
// for the gatekeeper. live says whether a turn's report still exists; applied turns without one are
// forgotten.
func (s *State) Apply(finds []Find, patient bool, live func(ref string) bool) {
	s.Used = slices.DeleteFunc(s.Used, func(ref string) bool { return !live(ref) })
	seen := make(map[string]bool, len(s.Used))
	for _, ref := range s.Used {
		seen[ref] = true
	}
	for _, b := range s.Boards { // a deleted turn the hook sends again already stands somewhere
		for _, f := range b.Found {
			seen[f.Ref] = true
		}
	}
	for _, f := range finds {
		if !seen[f.Ref] {
			seen[f.Ref] = true
			s.Used = append(s.Used, f.Ref)
			s.Waiting = append(s.Waiting, f)
		}
	}
	s.scout(patient)
}

// scout uncovers places with the finds in waiting while there's fog in reach.
func (s *State) scout(patient bool) {
	for len(s.Waiting) > 0 {
		at, ok := s.Next(patient)
		if !ok {
			break
		}
		f := s.Waiting[0]
		s.Waiting = s.Waiting[1:]
		if p, _ := s.Map(at.Region).Place(at.Key); p.Type == Gate {
			f.Kind, f.Twist = "boss", "" // the gatekeeper is always itself
		}
		b := &s.Boards[at.Region]
		if b.Found == nil { // a board stored with nothing found on it
			b.Found = map[string]Find{}
		}
		b.Found[at.Key] = f
		if s.Head != nil && *s.Head == at {
			s.Head = nil
		}
	}
	if n := len(s.Waiting); n > MaxWaiting {
		s.Waiting = slices.Clone(s.Waiting[n-MaxWaiting:])
	}
}

// Next is the place the next turn uncovers; ok is false when there's no fog in reach.
func (s *State) Next(patient bool) (at Spot, ok bool) {
	if h := s.Head; h != nil {
		if key, ok := s.pick(h.Region, h.Key, false); ok {
			return Spot{h.Region, key}, true
		}
	}
	key, ok := s.pick(s.Top(), GateKey, patient)
	return Spot{s.Top(), key}, ok
}

// pick chooses the fogged place to scout in a region: in reach, and next to land that is held
// or already found, so the hero never skips over fog. A direct hero (or one with an order)
// takes the one nearest to the target; a patient one looks at everything near held land first.
// While nothing in the region can be fought, only the places right at held land count, so a
// turn always leaves something to play.
func (s *State) pick(region int, target string, patient bool) (string, bool) {
	m := s.Map(region)
	dist := m.steps(s.held(region)...)
	idle := !slices.ContainsFunc(m.Places, func(p Place) bool { return s.CanFight(region, p.Key) })
	edge := map[string]bool{}
	for k, d := range dist {
		if d == 0 || s.Status(region, k) == Found {
			for _, n := range m.around(k) {
				edge[n] = true
			}
		}
	}
	best, bestScore := "", [2]int{}
	for _, p := range m.Places {
		d, ok := dist[p.Key]
		if !ok || d > Reach || (idle && d > 1) || !edge[p.Key] || s.Status(region, p.Key) != Fogged {
			continue
		}
		to, ok := m.steps(p.Key)[target]
		if !ok {
			to = 1000 // a branch that doesn't lead there: only when nothing else is left
		}
		score := [2]int{to, d}
		if patient {
			score = [2]int{d, to}
		}
		if best == "" || score[0] < bestScore[0] || (score[0] == bestScore[0] && score[1] < bestScore[1]) {
			best, bestScore = p.Key, score
		}
	}
	return best, best != ""
}

// Outcome is what a fight changed on the map.
type Outcome struct {
	Opens    int  // the region a fallen gatekeeper opened (0: none)
	NewDepth int  // the depth of the new Null's Edge map (0: none)
	Closed   int  // finds that went back to waiting because their branch closed
	Lost     bool // the fog took the place back
}

// Fight records a fight at a place. seed is the encounter that was fought: another one there
// now (a stale page) is refused.
func (s *State) Fight(region int, key string, seed uint32, win, patient bool) (Outcome, error) {
	var out Outcome
	if region < 0 || region > s.Top() || !s.CanFight(region, key) || s.Boards[region].Found[key].Seed != seed {
		return out, ErrNotOpen
	}
	b := &s.Boards[region]
	delete(b.Found, key)
	if !win {
		out.Lost = true
		s.scout(patient)
		return out, nil
	}
	b.Taken = append(b.Taken, key)
	switch {
	case key == GateKey && region == Last:
		out.Closed = s.release(region, func(string) bool { return true })
		s.Depth++
		s.edge = nil
		*b = Board{Found: map[string]Find{}}
		out.NewDepth = s.Depth
	case key == GateKey && region == s.Top():
		s.open()
		out.Opens = s.Top()
	case s.Map(region).OneWay:
		out.Closed = s.release(region, func(k string) bool { return s.Status(region, k) == Closed })
	}
	if h := s.Head; h != nil && (out.NewDepth > 0 && h.Region == Last || s.Status(h.Region, h.Key) != Fogged) {
		s.Head = nil
	}
	s.scout(patient)
	return out, nil
}

// release sends a board's finds back to waiting, ahead of newer turns, in the map's order. The
// gatekeeper's find has lost its own kind, so it stays a Boss.
func (s *State) release(region int, gone func(key string) bool) int {
	b := &s.Boards[region]
	var back []Find
	for _, p := range s.Map(region).Places {
		if f, ok := b.Found[p.Key]; ok && gone(p.Key) {
			back = append(back, f)
			delete(b.Found, p.Key)
		}
	}
	s.Waiting = append(s.Waiting, back...) // last: past the cap the oldest finds go first
	return len(back)
}

// Forget drops everything that still leans on work reports: the finds in waiting.
func (s *State) Forget() { s.Waiting = nil }
