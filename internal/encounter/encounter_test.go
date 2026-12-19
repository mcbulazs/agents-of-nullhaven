package encounter

import (
	"math"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)

// turn builds a turn ending i minutes after t0, two minutes long.
func turn(i int, look, do, other float64, failed int, out int64) Turn {
	end := t0.Add(time.Duration(i) * time.Minute)
	t := Turn{Hero: "laptop", Session: "s", ID: string(rune('a' + i%26)), Start: end.Add(-2 * time.Minute), End: end,
		Look: look, Do: do, Other: other, Failed: failed}
	if out >= 0 {
		t.Tokens = &Tokens{Out: out}
	}
	return t
}

func TestSignals(t *testing.T) {
	c := ClaudeCode
	m := c.Prior.Mean
	sh := func(x, n float64, k Kind) float64 { return (x + smallTurn*m[k]) / (n + smallTurn) }
	for _, tc := range []struct {
		name string
		t    Turn
		want Signals
	}{
		{"no tools is all thinking", turn(0, 0, 0, 0, 0, 900), Signals{0, 0, 0, 1}},
		{"shares, pulled to the usual", turn(0, 3, 1, 0, 0, 2400), Signals{sh(3, 4, 0), sh(1, 4, 1), sh(0, 4, 2), 0.5}},
		{"big turns barely pulled", turn(0, 300, 100, 0, 0, 240000), Signals{sh(300, 400, 0), sh(100, 400, 1), sh(0, 400, 2), 0.5}},
		{"failures weigh x3", turn(0, 0, 10, 0, 1, 6000), Signals{sh(0, 10, 0), sh(10, 10, 1), sh(3, 10, 2), 0.5}},
		{"failure share caps at 1", turn(0, 0, 2, 0, 2, 1200), Signals{sh(0, 2, 0), sh(2, 2, 1), 1, 0.5}},
		{"no tokens: calls a minute", turn(0, 0, 15, 0, 0, -1), Signals{sh(0, 15, 0), sh(15, 15, 1), sh(0, 15, 2), 0.5}}, // 7.5 a minute
	} {
		got := c.SignalsOf(tc.t)
		for k := range NumKinds {
			if math.Abs(got[k]-tc.want[k]) > 1e-9 {
				t.Errorf("%s: %v = %.3f, want %.3f", tc.name, k, got[k], tc.want[k])
			}
		}
	}
	if a, b := c.SignalsOf(turn(0, 300, 100, 0, 0, 1)), c.SignalsOf(turn(0, 30, 10, 0, 0, 1)); math.Abs(a[0]-0.75) > 0.01 || b[0] > a[0] {
		t.Errorf("big turns should keep their shares: %.3f, %.3f", a[0], b[0])
	}
}

func TestNoSwarmWithoutFailures(t *testing.T) {
	// A hero that fails a lot: a turn with no failures is still no Swarm.
	h := NewHero(ClaudeCode)
	for i := range 40 {
		h.Next(turn(i, 2, 8, 0, 4, 6000))
	}
	if c := h.Next(turn(50, 5, 5, 0, 0, 6000)); c.Kind == Swarm || strings.Contains(c.Reason, "failures") {
		t.Errorf("no failures, but %v: %q", c.Kind, c.Reason)
	}
}

// warm gives a hero n mixed turns (every kind among their cards, so the variety floor
// stays out of the way).
func warm(n int) *Hero {
	h := NewHero(ClaudeCode)
	shapes := []Turn{turn(0, 5, 3, 0, 0, 4800), turn(0, 3, 5, 0, 0, 4800), turn(0, 2, 4, 0, 1, 3600),
		turn(0, 1, 1, 0, 0, 3000), turn(0, 2, 2, 0, 0, 2400)}
	for i := range n {
		tr := shapes[i%len(shapes)]
		tr.End = t0.Add(time.Duration(i) * time.Minute)
		tr.Start = tr.End.Add(-2 * time.Minute)
		h.Next(tr)
	}
	return h
}

func TestKind(t *testing.T) {
	for _, tc := range []struct {
		name   string
		t      Turn
		kind   Kind
		twist  Kind
		reason string
	}{
		{"mostly reading", turn(100, 9, 1, 0, 0, 6000), Explore, None, "looked around more than usual (9 of 10"},
		{"mostly editing", turn(100, 1, 9, 0, 0, 6000), Waves, None, "did more than usual (9 of 10"},
		{"failures", turn(100, 4, 4, 0, 3, 4800), Swarm, None, "more failures than usual (3 of 8 calls failed)"},
		{"no tools", turn(100, 0, 0, 0, 0, 500), Boss, None, "all thinking, no tool calls"},
		{"few calls, much output", turn(100, 1, 1, 0, 0, 12000), Boss, None, "thought long between calls (6.0k"},
		{"edits that fail", turn(100, 0, 8, 0, 3, 4800), Swarm, Waves, "a wave room too"},
	} {
		c := warm(30).Next(tc.t)
		if c.Kind != tc.kind || c.Twist != tc.twist || !strings.Contains(c.Reason, tc.reason) {
			t.Errorf("%s: %v twist %v %q; want %v twist %v, reason with %q (z %.2f)", tc.name, c.Kind, c.Twist,
				c.Reason, tc.kind, tc.twist, tc.reason, c.Z)
		}
	}
}

func TestNormalIsTheHerosOwn(t *testing.T) {
	// A hero that always reads: a reading turn is ordinary, an editing one stands out.
	h := NewHero(ClaudeCode)
	for i := range 100 {
		h.Next(turn(i, 9, 1, 0, 0, 6000))
	}
	c := h.Next(turn(150, 9, 1, 0, 0, 6000))
	if !strings.Contains(c.Reason, "ordinary turn") {
		t.Errorf("usual turn: %q", c.Reason)
	}
	if c := h.Next(turn(151, 4, 6, 0, 0, 6000)); c.Kind != Waves {
		t.Errorf("unusual for this hero: %v %q", c.Kind, c.Reason)
	}
}

func TestWindowForgets(t *testing.T) {
	h := NewHero(ClaudeCode)
	for i := range 40 {
		h.Next(turn(i, 9, 1, 0, 0, 6000))
	}
	later := turn(0, 2, 2, 0, 0, 2400)
	later.Start, later.End = t0.Add(15*24*time.Hour), t0.Add(15*24*time.Hour+time.Minute)
	if c := h.Next(later); c.Normal.Turns != 0 {
		t.Errorf("turns older than 14 days still count: %d", c.Normal.Turns)
	}
}

func TestHelpers(t *testing.T) {
	tr := turn(100, 2, 2, 1, 0, 3000)
	tr.Subagents = 5
	c := warm(30).Next(tr)
	if c.Helpers != maxHelpers || !strings.Contains(c.Reason, "3 helpers from subagents") {
		t.Errorf("helpers %d, reason %q", c.Helpers, c.Reason)
	}
}

func TestSameTurnSameCard(t *testing.T) {
	a, b := warm(30).Next(turn(100, 3, 4, 1, 1, 5000)), warm(30).Next(turn(100, 3, 4, 1, 1, 5000))
	if a.Seed != b.Seed || a.Kind != b.Kind || a.Reason != b.Reason {
		t.Errorf("same turn, different cards: %+v / %+v", a, b)
	}
	if c := warm(30).Next(turn(100, 3, 4, 1, 2, 5000)); c.Seed == a.Seed {
		t.Error("different turns, same seed")
	}
}

// A hero whose every turn reads the same still sees all four kinds, each about 10% or more.
func TestVarietyFloor(t *testing.T) {
	h := NewHero(ClaudeCode)
	var n [NumKinds]int
	const total = 1000
	for i := range total {
		c := h.Next(turn(i, 9, 1, 0, 0, 6000))
		n[c.Kind]++
		if c.Variety && !strings.Contains(c.Reason, "for variety") {
			t.Errorf("variety card without saying so: %q", c.Reason)
		}
	}
	for k := range NumKinds {
		if share := float64(n[k]) / total; share < 0.07 {
			t.Errorf("%v: %.0f%% of cards", k, share*100)
		}
	}
}

func TestTop2(t *testing.T) {
	for _, tc := range []struct {
		z      [NumKinds]float64
		f, sec Kind
	}{
		{[NumKinds]float64{1, 2, 3, 4}, Boss, Swarm},
		{[NumKinds]float64{4, 3, 2, 1}, Explore, Waves},
		{[NumKinds]float64{0, 5, 1, 4}, Waves, Boss},
	} {
		if f, s := top2(tc.z); f != tc.f || s != tc.sec {
			t.Errorf("%v: %v %v, want %v %v", tc.z, f, s, tc.f, tc.sec)
		}
	}
}

func TestOrdinaryTurnsGoToTheKindMetLeast(t *testing.T) {
	h := warm(30)
	var n [NumKinds]int
	for _, p := range h.past {
		n[p.kind]++
	}
	least := Kind(0)
	for k := range NumKinds {
		if n[k] < n[least] {
			least = k
		}
	}
	c := h.Next(turn(100, 3, 3, 0, 0, 3600)) // an ordinary turn for this hero
	if !c.Ordinary || c.Kind != least || !strings.Contains(c.Reason, "ordinary turn, so the kind it met least lately") {
		t.Errorf("ordinary %v, %v (least %v, counts %v): %q, z %.2f", c.Ordinary, c.Kind, least, n, c.Reason, c.Z)
	}
}
