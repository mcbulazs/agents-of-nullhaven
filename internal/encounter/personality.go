package encounter

import (
	"fmt"
	"math"
	"time"
)

// Position is a hero's place on the two personality axes, each -1..1:
// X from patient (looks first, -1) to direct (acts at once, +1),
// Y from deliberate (thinks long per call, -1) to quick (many fast calls, +1).
type Position struct{ X, Y float64 }

// turnPos is one turn's raw place on the axes; an axis the turn has nothing to say about
// (no looking or doing calls for X) is left out of the average.
type turnPos struct {
	x, y float64
	hasX bool
}

// turnPosition places a turn: X from its looking and doing calls, Y from its thinking
// signal. Failures stay out of it (they make Swarm cards; as a trait they'd read as a judgement).
func turnPosition(t Turn, s Signals) turnPos {
	p := turnPos{y: 1 - 2*s[Boss]}
	if ld := t.Look + t.Do; ld > 0 {
		p.x, p.hasX = (t.Do-t.Look)/ld, true
	}
	return p
}

// Position is the hero's personality at now: the average of its turns of the last 14 days,
// pulled toward the middle while it has few turns, then placed by the calibration.
func (h *Hero) Position(now time.Time) Position {
	c := h.cal
	sx, nx := c.PriorTurns*c.Centre.X, c.PriorTurns
	sy, ny := c.PriorTurns*c.Centre.Y, c.PriorTurns
	for _, p := range h.past {
		if p.end.After(now) || now.Sub(p.end) > Window {
			continue
		}
		if p.pos.hasX {
			sx, nx = sx+p.pos.x, nx+1
		}
		sy, ny = sy+p.pos.y, ny+1
	}
	return Position{
		X: clamp((sx/nx - c.Centre.X) / c.Spread.X),
		Y: clamp((sy/ny - c.Centre.Y) / c.Spread.Y),
	}
}

func clamp(v float64) float64 { return math.Max(-1, math.Min(1, v)) }

// balanced is how near the middle a hero must be to be Balanced.
const balanced = 0.25

// Name is the nearest corner: Tactician (patient, deliberate), Scout (patient, quick),
// Brawler (direct, deliberate), Reckless (direct, quick), or Balanced near the middle.
func (p Position) Name() string {
	switch {
	case math.Hypot(p.X, p.Y) < balanced:
		return "Balanced"
	case p.X < 0 && p.Y < 0:
		return "Tactician"
	case p.X < 0:
		return "Scout"
	case p.Y < 0:
		return "Brawler"
	}
	return "Reckless"
}

// Tendencies say in plain words how the hero fights.
func (p Position) Tendencies() []string {
	var out []string
	say := func(v float64, low, high [][2]string) {
		phrases := high
		if v < 0 {
			phrases = low
		}
		switch a := math.Abs(v); {
		case a < balanced:
		case a < 0.6:
			for _, ph := range phrases {
				out = append(out, "tends to "+ph[0])
			}
		default:
			for _, ph := range phrases {
				out = append(out, "always "+ph[1])
			}
		}
	}
	say(p.X, [][2]string{{"study the enemy and wait for an opening", "studies the enemy and waits for an opening"}},
		[][2]string{{"attack at once", "attacks at once"}})
	say(p.Y, [][2]string{{"save its ability for the right moment", "saves its ability for the right moment"},
		{"drink potions late", "drinks potions late"}},
		[][2]string{{"use its ability as soon as it's ready", "uses its ability as soon as it's ready"},
			{"drink potions early", "drinks potions early"}})
	if len(out) == 0 {
		out = append(out, "adapts to the fight")
	}
	return out
}

// Drift is the weekly line: how the hero changed from one position to the next.
func Drift(from, to Position) string {
	const step = 0.15
	var parts []string
	switch dx := to.X - from.X; {
	case dx <= -step:
		parts = append(parts, "more patient")
	case dx >= step:
		parts = append(parts, "more direct")
	}
	switch dy := to.Y - from.Y; {
	case dy <= -step:
		parts = append(parts, "more deliberate")
	case dy >= step:
		parts = append(parts, "quicker")
	}
	switch len(parts) {
	case 0:
		return "held steady"
	case 1:
		return "grew " + parts[0]
	}
	return fmt.Sprintf("grew %s and %s", parts[0], parts[1])
}
