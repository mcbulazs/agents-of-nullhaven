package encounter

import (
	"fmt"
	"math"
	"strings"
)

// reason is the card's one line: why it is what it is, in plain words. shaped is the kind
// the turn's shape picked (different from c.Kind when the variety floor stepped in).
func reason(cal Calibration, c Card, shaped Kind) string {
	var b strings.Builder
	if c.Ordinary && !c.Variety {
		fmt.Fprintf(&b, "%s: an ordinary turn, so the kind it met least lately", c.Kind)
	} else if c.Variety {
		fmt.Fprintf(&b, "%s for variety: few %ss lately (the turn itself: %s)", c.Kind, strings.ToLower(c.Kind.String()),
			why(cal, c, shaped))
	} else {
		fmt.Fprintf(&b, "%s: %s", c.Kind, why(cal, c, c.Kind))
	}
	if c.Twist != None {
		fmt.Fprintf(&b, "; %s", twist(c.Twist))
	}
	if c.Helpers > 0 {
		fmt.Fprintf(&b, "; %s", plural(c.Helpers, "helper", "helpers")+" from subagents")
	}
	return b.String()
}

// why says what a signal did this turn against its normal.
func why(cal Calibration, c Card, k Kind) string {
	t := c.Turn
	n := t.Calls()
	mean := c.Normal.Mean[k]
	if c.Z[k] < plainZ {
		return fmt.Sprintf("an ordinary turn, leaning to %s", leaning[k])
	}
	switch k {
	case Explore:
		if guessed(t) {
			return fmt.Sprintf("looked around more than usual (about %s in 10 calls, shell calls guessed; usually %s)",
				num(math.Round(10*t.Look/n)), inTen(mean))
		}
		return fmt.Sprintf("looked around more than usual (%s of %s calls read or searched; usually %s)",
			num(t.Look), num(n), inTen(mean))
	case Waves:
		if guessed(t) {
			return fmt.Sprintf("did more than usual (about %s in 10 calls, shell calls guessed; usually %s)",
				num(math.Round(10*t.Do/n)), inTen(mean))
		}
		return fmt.Sprintf("did more than usual (%s of %s calls changed or ran things; usually %s)",
			num(t.Do), num(n), inTen(mean))
	case Swarm:
		return fmt.Sprintf("more failures than usual (%d of %s calls failed)", t.Failed, num(n))
	case Boss:
		if n == 0 {
			return "all thinking, no tool calls"
		}
		if t.Tokens != nil {
			return fmt.Sprintf("thought long between calls (%s output tokens a call; usually about %s)",
				round(float64(t.Tokens.Out)/n), round(cal.OutPerCall*mean/(1-mean)))
		}
		min := t.End.Sub(t.Start).Minutes()
		if min < 1 {
			return fmt.Sprintf("slow, careful calls (%s in %d seconds)", plural(int(n), "call", "calls"),
				int(t.End.Sub(t.Start).Seconds()))
		}
		return fmt.Sprintf("slow, careful calls (%.1f a minute over %s)", n/min, plural(int(math.Round(min)), "minute", "minutes"))
	}
	return ""
}

// guessed says the turn's look and do counts are estimates (the old event log can't tell a
// reading shell call from a changing one).
func guessed(t Turn) bool {
	return t.Look != math.Trunc(t.Look) || t.Do != math.Trunc(t.Do) || t.Guessed
}

var leaning = [NumKinds]string{"looking", "doing", "failures", "thinking"}

func twist(k Kind) string {
	switch k {
	case Explore:
		return "a hidden room too (it also looked around a lot)"
	case Waves:
		return "a wave room too (it also did a lot)"
	case Swarm:
		return "a swarm room too (failures were up as well)"
	case Boss:
		return "a boss room too (it also thought long)"
	}
	return ""
}

// inTen says a share as "about N in 10" (or "about 1 in N" when small).
func inTen(x float64) string {
	switch {
	case x >= 0.95:
		return "nearly all"
	case x >= 0.05:
		return fmt.Sprintf("about %d in 10", int(math.Round(x*10)))
	case x > 0:
		return fmt.Sprintf("about 1 in %d", int(math.Round(1/x)))
	}
	return "none"
}

func num(x float64) string {
	if x == math.Trunc(x) {
		return fmt.Sprintf("%d", int(x))
	}
	return fmt.Sprintf("%.1f", x)
}

func round(x float64) string {
	switch {
	case math.IsInf(x, 0):
		return "∞"
	case x >= 1000:
		return fmt.Sprintf("%.1fk", x/1000)
	}
	return fmt.Sprintf("%d", int(math.Round(x/10)*10))
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
