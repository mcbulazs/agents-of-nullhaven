package encounter

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestTurnPosition(t *testing.T) {
	c := ClaudeCode
	for _, tc := range []struct {
		name string
		t    Turn
		x, y float64
		hasX bool
	}{
		{"all look, average thinking", turn(0, 4, 0, 0, 0, 2400), -1, 0, true},
		{"all do, quick", turn(0, 0, 6, 0, 0, 0), 1, 1, true},
		{"no tools: deliberate, no X", turn(0, 0, 0, 0, 0, 800), 0, -1, false},
		{"only other tools: no X", turn(0, 0, 0, 3, 0, 1800), 0, 0, false},
	} {
		p := turnPosition(tc.t, c.SignalsOf(tc.t))
		if p.hasX != tc.hasX || math.Abs(p.x-tc.x) > 1e-9 || math.Abs(p.y-tc.y) > 1e-9 {
			t.Errorf("%s: %+v, want x %v y %v hasX %v", tc.name, p, tc.x, tc.y, tc.hasX)
		}
	}
}

// feed gives a hero n turns of one shape, one an hour from t0, and returns the last end.
func feed(h *Hero, n int, look, do float64, out int64) time.Time {
	var end time.Time
	for i := range n {
		tr := turn(0, look, do, 0, 0, out)
		end = t0.Add(time.Duration(i) * time.Hour)
		tr.Start, tr.End = end.Add(-time.Minute), end
		h.Next(tr)
	}
	return end
}

func TestCorners(t *testing.T) {
	for _, tc := range []struct {
		name     string
		look, do float64
		out      int64
		want     string
	}{
		{"reads, thinks long", 8, 2, 30000, "Tactician"},
		{"reads, fast calls", 8, 2, 500, "Scout"},
		{"does, thinks long", 2, 8, 30000, "Brawler"},
		{"does, fast calls", 2, 8, 500, "Reckless"},
		{"even", 5, 5, 6000, "Balanced"},
	} {
		h := NewHero(ClaudeCode)
		end := feed(h, 100, tc.look, tc.do, tc.out)
		if p := h.Position(end); p.Name() != tc.want {
			t.Errorf("%s: %s at %+v, want %s", tc.name, p.Name(), p, tc.want)
		}
	}
}

func TestNewHeroStartsInTheMiddle(t *testing.T) {
	h := NewHero(ClaudeCode)
	if p := h.Position(t0); p != (Position{}) {
		t.Errorf("no turns: %+v", p)
	}
	end := feed(h, 2, 10, 0, 500)
	early := h.Position(end)
	end = feed(h, 60, 10, 0, 500)
	if late := h.Position(end); !(early.X > late.X && early.X < 0) {
		t.Errorf("should settle toward patient: after 2 turns %+v, after 60 %+v", early, late)
	}
}

func TestOneOddDayBarelyMovesIt(t *testing.T) {
	h := NewHero(ClaudeCode)
	end := feed(h, 13*24, 5, 5, 6000) // 13 days, one turn an hour
	before := h.Position(end)
	for i := range 10 { // an odd day: 10 pure-doing, fast turns
		tr := turn(0, 0, 10, 0, 0, 500)
		tr.End = end.Add(time.Duration(i+1) * time.Hour)
		tr.Start = tr.End.Add(-time.Minute)
		h.Next(tr)
	}
	after := h.Position(end.Add(11 * time.Hour))
	if math.Hypot(after.X-before.X, after.Y-before.Y) > 0.15 || after.Name() != "Balanced" {
		t.Errorf("an odd day moved it from %+v to %+v (%s)", before, after, after.Name())
	}
}

func TestTendencies(t *testing.T) {
	for _, tc := range []struct {
		p    Position
		want []string
	}{
		{Position{0, 0}, []string{"adapts to the fight"}},
		{Position{-0.8, 0.1}, []string{"always studies the enemy and waits for an opening"}},
		{Position{0.4, -0.4}, []string{"tends to attack at once"}},
	} {
		got := tc.p.Tendencies()
		if !slices.Contains(got, tc.want[0]) {
			t.Errorf("%+v: %q, want %q", tc.p, got, tc.want[0])
		}
	}
}

func TestDrift(t *testing.T) {
	for _, tc := range []struct {
		from, to Position
		want     string
	}{
		{Position{0, 0}, Position{0.05, -0.05}, "held steady"},
		{Position{0, 0}, Position{-0.3, 0}, "grew more patient"},
		{Position{0, 0}, Position{0.3, 0.3}, "grew more direct and quicker"},
	} {
		if got := Drift(tc.from, tc.to); got != tc.want {
			t.Errorf("%+v → %+v: %q, want %q", tc.from, tc.to, got, tc.want)
		}
	}
}
