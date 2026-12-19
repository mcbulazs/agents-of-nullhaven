// Package encounter turns agent turns into encounter cards and hero personalities
// (docs/design/game-loop.md 3.1 and 3.2). It is pure: no clock, no randomness but the
// turn's own numbers, so the same history always gives the same cards.
//
// A Hero reads its connection's turns in order. Each turn becomes four signal shares
// (looking, doing, failing, thinking); each share is compared with the hero's own last 14
// days, and the one furthest above its normal picks the kind. Nothing here ever makes one
// turn worth more than another: kinds only change what is played.
package encounter

import (
	"fmt"
	"hash/fnv"
	"math"
	"time"
)

// Kind is an encounter kind.
type Kind int

const (
	Explore Kind = iota // looking: read, search, web
	Waves               // doing: edit, write, shell that changes things
	Swarm               // failing: failed calls
	Boss                // thinking: few calls for the output, or none
	NumKinds
	None Kind = -1
)

var kindNames = [NumKinds]string{"Explore", "Waves", "Swarm", "Boss"}

func (k Kind) String() string {
	if k < 0 || k >= NumKinds {
		return "-"
	}
	return kindNames[k]
}

// Window is how far back the hero's normal and personality reach.
const Window = 14 * 24 * time.Hour

// Turn is one agent turn as the game sees it: counts only (the work report's numbers).
// Look and Do are float64 because the old event log can't tell a reading shell call from a
// changing one, so it counts each shell call half to each.
type Turn struct {
	Hero        string // the connection feeding the hero (machine and agent)
	Session, ID string // ID is the report's turn id, or empty for turns rebuilt from events
	Start, End  time.Time
	Look        float64 // read, search, web, shell that only reads
	Do          float64 // edit, write, shell that changes things
	Other       float64 // subagent launches, MCP and other tools
	Failed      int
	Subagents   int
	Tokens      *Tokens // nil when the agent didn't report them
	Interrupted bool
	Guessed     bool // Look and Do are estimates (rebuilt from the old event log)
}

// Tokens are the output tokens of a turn; Thinking is part of Out.
type Tokens struct{ Out, Thinking int64 }

// Calls is the turn's total tool calls.
func (t Turn) Calls() float64 { return t.Look + t.Do + t.Other }

// Calibration holds an agent type's constants, so that agents that report differently land
// in the same ranges.
type Calibration struct {
	// OutPerCall is the output tokens per tool call at which a turn counts as half thinking.
	OutPerCall float64
	// CallsPerMinute is the same midpoint for turns without tokens (the old event log).
	CallsPerMinute float64
	// Prior is the normal a new hero starts from; it weighs as much as PriorTurns real turns.
	Prior      Normal
	PriorTurns float64
	// Centre and Spread place the personality: a 14-day average at Centre is the middle of
	// the chart, Centre ± Spread its edge. A new hero starts at Centre and settles over its
	// first PriorTurns turns.
	Centre, Spread Position
}

// ClaudeCode is the calibration for Claude Code, from the user's laptop week (Dec 12–19,
// 2026: 308 turns): median 600 output tokens per call, median 7.5 calls a minute.
var ClaudeCode = Calibration{
	OutPerCall:     600,
	CallsPerMinute: 7.5,
	Prior: Normal{
		Mean: [NumKinds]float64{0.35, 0.40, 0.03, 0.55},
		SD:   [NumKinds]float64{0.25, 0.25, 0.08, 0.25},
	},
	PriorTurns: 10,
	Centre:     Position{X: 0, Y: 0},
	Spread:     Position{X: 0.5, Y: 0.5},
}

// Signals are a turn's four shares, each 0..1, indexed by Kind.
type Signals [NumKinds]float64

// SignalsOf measures a turn. Every signal is a share of the turn, never a count, so a
// talkative agent and a terse one are treated alike. Small turns are pulled toward the
// calibration's usual shares; a hero pulls them toward its own (signals).
func (c Calibration) SignalsOf(t Turn) Signals { return c.signals(t, c.Prior.Mean) }

func (c Calibration) signals(t Turn, usual [NumKinds]float64) Signals {
	var s Signals
	n := t.Calls()
	if n <= 0 {
		s[Boss] = 1 // a turn with no tools is all thinking
		return s
	}
	// A turn of one or two calls says little about its shape: its shares are pulled toward
	// the usual ones, as if it had smallTurn more calls of the usual kind. Pulling toward the
	// usual never moves a share across it, so "more than usual" stays true of the raw counts.
	shrink := func(x float64, k Kind) float64 { return (x + smallTurn*usual[k]) / (n + smallTurn) }
	s[Explore] = shrink(t.Look, Explore)
	s[Waves] = shrink(t.Do, Waves)
	s[Swarm] = math.Min(1, shrink(3*float64(t.Failed), Swarm)) // failures are rare: weighed ×3
	s[Boss] = c.thinking(t)
	return s
}

// smallTurn is how many usual calls a turn's shares are blended with.
const smallTurn = 3

// shows says whether the turn did any of what a kind stands for: a turn with no failures
// is never a Swarm, one with no reading never an Explore.
func shows(t Turn, k Kind) bool {
	switch k {
	case Explore:
		return t.Look > 0
	case Waves:
		return t.Do > 0
	case Swarm:
		return t.Failed > 0
	}
	return true
}

// thinking is 0..1: output per call against the calibration's midpoint, or, without tokens,
// slow calls against the calls-per-minute midpoint.
func (c Calibration) thinking(t Turn) float64 {
	n := t.Calls()
	if t.Tokens != nil {
		opc := float64(t.Tokens.Out) / n
		return opc / (opc + c.OutPerCall)
	}
	min := t.End.Sub(t.Start).Minutes()
	if min <= 0 {
		return 0.5 // no time to measure: neither slow nor fast
	}
	cpm := n / min
	return c.CallsPerMinute / (cpm + c.CallsPerMinute)
}

// Normal is the hero's usual signals.
type Normal struct {
	Mean, SD [NumKinds]float64
	Turns    int // real turns behind it (the prior not counted)
}

// minSD keeps a signal that never moves from making every small change look huge.
const minSD = 0.05

// normal blends the prior with the signals of the window's turns that used tools. A turn
// with no tool calls is all thinking by definition: it has no looking, doing or failing to
// compare, and counting it at full thinking would make every tool turn look hasty.
func (c Calibration) normal(window []past) Normal {
	nw := Normal{Turns: len(window)}
	for k := range NumKinds {
		var xs []float64
		for _, p := range window {
			if p.tools {
				xs = append(xs, p.sig[k])
			}
		}
		w := c.PriorTurns + float64(len(xs))
		sum := c.PriorTurns * c.Prior.Mean[k]
		for _, x := range xs {
			sum += x
		}
		mean := sum / w
		ss := c.PriorTurns * (c.Prior.SD[k]*c.Prior.SD[k] + (c.Prior.Mean[k]-mean)*(c.Prior.Mean[k]-mean))
		for _, x := range xs {
			ss += (x - mean) * (x - mean)
		}
		nw.Mean[k], nw.SD[k] = mean, math.Max(minSD, math.Sqrt(ss/w))
	}
	return nw
}

// Card is one encounter.
type Card struct {
	Turn     Turn
	Kind     Kind
	Twist    Kind // None, or a second kind that adds a room (a blend)
	Helpers  int  // temporary allies from subagents; enemies scale up to match
	Variety  bool // picked by the variety floor, not by the turn's shape
	Ordinary bool // no signal stood out; the kind is the one met least lately
	Seed     uint64
	Signals  Signals
	Normal   Normal
	Z        [NumKinds]float64 // how far above normal each signal was, in usual spreads
	Reason   string
}

// Thresholds (tuned once on the real log, A2.5).
const (
	twistZ      = 1.0  // the second signal must be this far above normal for a blend
	plainZ      = 0.5  // below this the turn was ordinary
	floorShare  = 0.10 // every kind keeps at least about this share of a hero's cards
	floorChance = 0.5  // how often a starved kind takes a turn
	floorCards  = 20   // the floor waits until the window has this many cards
	maxHelpers  = 3
	// bossWeight weighs the thinking signal down for turns that used tools: a quarter of all
	// turns use none and are Boss by definition, so tool turns need a clearer sign.
	bossWeight = 0.4
	// minLeastSeen is how many cards the window needs before ordinary turns are spread.
	minLeastSeen = 8
)

// Hero turns one connection's turns, in order, into cards and a personality.
type Hero struct {
	cal  Calibration
	past []past // turns in the window, oldest first
}

type past struct {
	end   time.Time
	sig   Signals
	kind  Kind
	tools bool // the turn made tool calls
	pos   turnPos
}

// NewHero starts a hero with no history.
func NewHero(cal Calibration) *Hero { return &Hero{cal: cal} }

// Next makes the card for a turn. Turns must come in order of their end.
func (h *Hero) Next(t Turn) Card {
	h.forget(t.End)
	nw := h.cal.normal(h.past)
	sig := h.cal.signals(t, nw.Mean)
	c := Card{Turn: t, Signals: sig, Normal: nw, Twist: None, Seed: Seed(t)}
	for k := range NumKinds {
		c.Z[k] = (sig[k] - nw.Mean[k]) / nw.SD[k]
	}
	var pick [NumKinds]float64
	for k := range NumKinds {
		pick[k] = c.Z[k]
		if k == Boss {
			pick[k] *= bossWeight
		}
		if !shows(t, k) {
			pick[k] = math.Inf(-1)
		}
	}
	first, second := top2(pick)
	c.Kind = first
	if pick[second] >= twistZ {
		c.Twist = second
	}
	if pick[first] < plainZ {
		// Nothing stood out: the kind the hero met least lately, so ordinary turns keep the
		// mix even instead of always falling to the same kind.
		c.Ordinary = true
		if k, ok := h.leastSeen(); ok {
			c.Kind = k
		}
	}
	if k, ok := h.starved(c); ok {
		c.Kind, c.Variety = k, true
		if c.Twist == k {
			c.Twist = None
		}
	}
	c.Helpers = min(t.Subagents, maxHelpers)
	c.Reason = reason(h.cal, c, first)
	h.past = append(h.past, past{end: t.End, sig: sig, kind: c.Kind, tools: t.Calls() > 0,
		pos: turnPosition(t, sig)})
	return c
}

// forget drops turns that left the window.
func (h *Hero) forget(now time.Time) {
	i := 0
	for i < len(h.past) && now.Sub(h.past[i].end) > Window {
		i++
	}
	h.past = h.past[i:]
}

// leastSeen is the kind with the fewest cards in the window (ties: the first kind); false
// while the window has too few cards to tell.
func (h *Hero) leastSeen() (Kind, bool) {
	if len(h.past) < minLeastSeen {
		return None, false
	}
	var n [NumKinds]int
	for _, p := range h.past {
		n[p.kind]++
	}
	best := Kind(0)
	for k := range NumKinds {
		if n[k] < n[best] {
			best = k
		}
	}
	return best, true
}

// starved is the variety floor: when a kind has had less than its share of the window's
// cards, it takes this turn on some turns (decided by the turn's own seed), the starved kind
// closest to the turn's shape first.
func (h *Hero) starved(c Card) (Kind, bool) {
	if len(h.past) < floorCards {
		return None, false
	}
	var n [NumKinds]int
	for _, p := range h.past {
		n[p.kind]++
	}
	best := None
	for k := range NumKinds {
		if float64(n[k]) < floorShare*float64(len(h.past)) && (best == None || c.Z[k] > c.Z[best]) {
			best = k
		}
	}
	if best == None || best == c.Kind {
		return None, false
	}
	if float64(c.Seed%1000)/1000 >= floorChance {
		return None, false
	}
	return best, true
}

func top2(z [NumKinds]float64) (Kind, Kind) {
	first, second := Kind(0), Kind(1)
	if z[second] > z[first] {
		first, second = second, first
	}
	for k := Kind(2); k < NumKinds; k++ {
		switch {
		case z[k] > z[first]:
			first, second = k, first
		case z[k] > z[second]:
			second = k
		}
	}
	return first, second
}

// Seed is the turn's own number: the same turn always gives the same card.
func Seed(t Turn) uint64 {
	f := fnv.New64a()
	fmt.Fprintf(f, "%s|%s|%s|%d|%g|%g|%g|%d|%d", t.Hero, t.Session, t.ID, t.Start.UnixMilli(),
		t.Look, t.Do, t.Other, t.Failed, t.Subagents)
	if t.Tokens != nil {
		fmt.Fprintf(f, "|%d|%d", t.Tokens.Out, t.Tokens.Thinking)
	}
	return f.Sum64()
}
