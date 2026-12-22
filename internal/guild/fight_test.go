package guild

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

type fixture struct {
	Stats  Stats    `json:"stats"`
	Trait  string   `json:"trait"`
	Tier   float64  `json:"tier"`
	Seed   int64    `json:"seed"`
	Events []string `json:"events"`
	Beats  [][]any  `json:"beats"`
	Result string   `json:"result"`
}

func loadFights(t *testing.T) []fixture {
	t.Helper()
	b, err := os.ReadFile("testdata/fight.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx []fixture
	if err := json.Unmarshal(b, &fx); err != nil {
		t.Fatal(err)
	}
	return fx
}

func event(e string) (string, bool) { return strings.TrimSuffix(e, "!"), !strings.HasSuffix(e, "!") }

func row(b Beat) []any {
	d := 0.0
	if b.Down {
		d = 1
	}
	return []any{b.B, b.N, float64(b.Push), b.HP, b.Max, b.Foe, d, float64(b.Marks)}
}

func same(a, b []any) bool {
	if a[0] != b[0] {
		return false
	}
	for i := 1; i < len(a); i++ {
		if math.Abs(a[i].(float64)-b[i].(float64)) > 1e-5 {
			return false
		}
	}
	return true
}

// The Go fight plays every fixture place beat for beat like the JS rules.
func TestFightMatchesJS(t *testing.T) {
	for i, fx := range loadFights(t) {
		f := NewFight(fx.Stats, fx.Trait, fx.Tier, fx.Seed)
		var got [][]any
		for _, e := range fx.Events {
			k, ok := event(e)
			for _, b := range f.Play(k, ok) {
				got = append(got, row(b))
			}
		}
		if f.Result != fx.Result {
			t.Errorf("place %d: result %q, JS %q", i, f.Result, fx.Result)
		}
		if len(got) != len(fx.Beats) {
			t.Errorf("place %d: %d beats, JS %d", i, len(got), len(fx.Beats))
			continue
		}
		for j := range got {
			if !same(got[j], fx.Beats[j]) {
				t.Errorf("place %d beat %d: %v, JS %v", i, j, got[j], fx.Beats[j])
				break
			}
		}
	}
}

// A fight stored between any two events and loaded again plays on the same.
func TestFightSurvivesStoring(t *testing.T) {
	for i, fx := range loadFights(t)[:20] {
		a := NewFight(fx.Stats, fx.Trait, fx.Tier, fx.Seed)
		b := NewFight(fx.Stats, fx.Trait, fx.Tier, fx.Seed)
		for _, e := range fx.Events {
			k, ok := event(e)
			a.Play(k, ok)
			raw, err := json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			var c Fight
			if err := json.Unmarshal(raw, &c); err != nil {
				t.Fatal(err)
			}
			b = &c
			b.Play(k, ok)
		}
		if a.Result != b.Result || a.HP != b.HP || a.Foe != b.Foe || a.N != b.N {
			t.Errorf("place %d: stored %v/%v/%v, kept %v/%v/%v", i, b.Result, b.HP, b.Foe, a.Result, a.HP, a.Foe)
		}
	}
}

// Events after a place is decided change nothing.
func TestFightDecided(t *testing.T) {
	fx := loadFights(t)[0]
	f := NewFight(fx.Stats, fx.Trait, fx.Tier, fx.Seed)
	for _, e := range fx.Events {
		f.Play(event(e))
	}
	hp := f.HP
	if b := f.Play(Strike, true); len(b) != 0 || f.HP != hp {
		t.Error("a decided place still plays")
	}
}
