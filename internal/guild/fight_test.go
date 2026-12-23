package guild

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
)

type fixture struct {
	Stats  Stats    `json:"stats"`
	Rules  string   `json:"rules"`
	Blows  int      `json:"blows"`
	Shut   int      `json:"shut"`
	Mended float64  `json:"mended"`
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
	return []any{b.B, b.N, float64(b.Push), b.HP, b.Max, b.Foe, d, float64(b.Marks), b.Shell}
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

// The fixtures hold guilds with nodes: for a while they were all empty by a mistake in
// gen-fight.mjs, and the test below proved nothing about the trees (2026-12-23).
func TestFixturesHoldEffects(t *testing.T) {
	seen, full := map[string]bool{}, 0
	fights := loadFights(t)
	for _, fx := range fights {
		for k, v := range fx.Stats {
			seen[k] = seen[k] || v != 0
		}
		if len(fx.Stats) > 5 {
			full++
		}
	}
	for k := range TheTrees.FX {
		if !seen[k] {
			t.Errorf("no fixture plays %q", k)
		}
	}
	if full < len(fights)/2 {
		t.Errorf("only %d of %d guilds have nodes", full, len(fights))
	}
}

// The Go fight plays every fixture place beat for beat like the JS rules.
func TestFightMatchesJS(t *testing.T) {
	for i, fx := range loadFights(t) {
		f := NewFight(fx.Stats, fx.Trait, fx.Tier, fx.Seed, fx.Rules)
		var got [][]any
		for _, e := range fx.Events {
			k, ok := event(e)
			for _, b := range f.Play("", k, ok) {
				got = append(got, row(b))
			}
		}
		if f.Result != fx.Result {
			t.Errorf("place %d: result %q, JS %q", i, f.Result, fx.Result)
		}
		if f.Blows != fx.Blows || f.Shut != fx.Shut || math.Abs(f.Mended-fx.Mended) > 1e-5 {
			t.Errorf("place %d: %d blows, %d shut, %f mended; JS %d, %d, %f", i, f.Blows, f.Shut, f.Mended, fx.Blows, fx.Shut, fx.Mended)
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
	for i, fx := range append(loadFights(t)[:20], loadFights(t)[240:260]...) {
		a := NewFight(fx.Stats, fx.Trait, fx.Tier, fx.Seed, fx.Rules)
		b := NewFight(fx.Stats, fx.Trait, fx.Tier, fx.Seed, fx.Rules)
		for _, e := range fx.Events {
			k, ok := event(e)
			a.Play("", k, ok)
			raw, err := json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			var c Fight
			if err := json.Unmarshal(raw, &c); err != nil {
				t.Fatal(err)
			}
			b = &c
			b.Play("", k, ok)
		}
		if a.Result != b.Result || a.HP != b.HP || a.Foe != b.Foe || a.N != b.N {
			t.Errorf("place %d: stored %v/%v/%v, kept %v/%v/%v", i, b.Result, b.HP, b.Foe, a.Result, a.HP, a.Foe)
		}
	}
}

// Events after a place is decided change nothing.
func TestFightDecided(t *testing.T) {
	fx := loadFights(t)[0]
	f := NewFight(fx.Stats, fx.Trait, fx.Tier, fx.Seed, fx.Rules)
	for _, e := range fx.Events {
		k, ok := event(e)
		f.Play("", k, ok)
	}
	hp := f.HP
	if b := f.Play("", Strike, true); len(b) != 0 || f.HP != hp {
		t.Error("a decided place still plays")
	}
}

// Two sessions at once: each fights its own push against the same enemy with the same health,
// and the place is decided when the enemy falls or the fifth push ends, whoever ends it.
func TestFightTogether(t *testing.T) {
	f := NewFight(Stats{}, Cruel, 0.5, 7, "")
	turn := []string{Prompt, Look, Strike, Strike, End}
	var pushes []int
	for round := 0; f.Result == ""; round++ {
		// a and b interleave; a starts every turn, b only every other round
		for i, k := range turn {
			for _, b := range f.Play("a", k, true) {
				if b.B == "out" {
					pushes = append(pushes, b.Push)
				}
			}
			if round%2 == 0 && f.Result == "" {
				for _, b := range f.Play("b", turn[i], i != 2) {
					if b.B == "out" {
						pushes = append(pushes, b.Push)
					}
				}
			}
		}
		if round > 10 {
			t.Fatal("never decided")
		}
	}
	if f.Ended > Pushes || f.Ended < Pushes && f.Foe > 0 || len(f.Open) != 0 {
		t.Errorf("decided with %d pushes ended, %d open", f.Ended, len(f.Open))
	}
	for i, n := range pushes {
		if n != i+1 {
			t.Errorf("push numbers %v", pushes)
			break
		}
	}
	if f.Result != "won" {
		t.Errorf("a weak enemy: %s, foe %.1f", f.Result, f.Foe)
	}
}

// Healing mends the gate only while it stands: once beaten it can't get its health back.
func TestGateStaysBeaten(t *testing.T) {
	f := NewFight(Stats{"quietHeal": 50}, "", 1, 1, Gate)
	f.Play("", Prompt, true)
	f.HP, f.FoeRaw, f.Foe = f.Max/2, 0, 2
	f.Play("", Quiet, true)
	if f.Mended != 0 || f.FoeRaw > 0 {
		t.Errorf("a beaten gate was mended by %f", f.Mended)
	}
	if f.Play("", End, true); f.Result != "won" {
		t.Errorf("beaten, but %q", f.Result)
	}
}

// A place is won in the push that beats its enemy, a stronghold with rules too.
func TestFightEndsWhenBeaten(t *testing.T) {
	play := func(rules string) *Fight {
		f := NewFight(Stats{"power": 900, "hp": 2000}, "", 1, 1, rules)
		for f.Result == "" {
			for _, k := range []string{Prompt, Look, Strike, End} {
				f.Play("", k, true)
				if k == Strike && f.Result != "" {
					t.Fatal("decided before the push's last blow")
				}
			}
		}
		return f
	}
	if f := play(""); f.Result != "won" || f.Ended != 1 {
		t.Errorf("a weak enemy: %s after %d pushes", f.Result, f.Ended)
	}
	if f := play(Gate); f.Result != "won" || f.Ended != 1 {
		t.Errorf("the gate: %s after %d pushes", f.Result, f.Ended)
	}
}

// Thorns in the answer to the last blow don't stand a beaten enemy up again (review, 2026-12-22):
// with a guild that can't fall, thorns may only add wins.
func TestFightThornsKeepAWin(t *testing.T) {
	wins := func(th float64) int {
		won := 0
		for seed := int64(1); seed <= 200; seed++ {
			f := NewFight(Stats{"thorns": th, "hp": 2000}, "", 1, seed, "")
			for f.Result == "" {
				for _, k := range []string{Prompt, Look, Strike, Quiet, End} {
					f.Play("", k, true)
				}
			}
			if f.Result == "won" {
				won++
			}
		}
		return won
	}
	if a, b := wins(0), wins(3); b < a || a < 50 {
		t.Errorf("%d of 200 won without thorns, %d with", a, b)
	}
}

// A session that never finishes its turn doesn't keep pushes open forever.
func TestFightOpenCapped(t *testing.T) {
	f := NewFight(Stats{}, "", 1, 1, "")
	for i := 0; i < 50; i++ {
		f.Play(fmt.Sprint(i), Prompt, true)
	}
	if len(f.Open) != maxOpen {
		t.Errorf("%d open", len(f.Open))
	}
}

// Every lost place says why, a won one says nothing.
func TestWhyLost(t *testing.T) {
	for _, trait := range []string{"", ThickHide} {
		f := NewFight(Stats{}, trait, 5, 7, "") // far too strong
		for i := 0; i < 5 && f.Result == ""; i++ {
			f.Play("a", Prompt, true)
			f.Play("a", Strike, true)
			f.Play("a", Strike, false)
			f.Play("a", End, true)
		}
		why := f.Why()
		if f.Result != "lost" || why == "" || (trait == ThickHide) != strings.Contains(why, "thick hide") {
			t.Errorf("%q: %s, %q", trait, f.Result, why)
		}
	}
	f := NewFight(Stats{}, "", 0.1, 7, "")
	f.Play("a", Prompt, true)
	f.Play("a", End, true)
	if f.Result != "won" || f.Why() != "" {
		t.Errorf("%s, %q", f.Result, f.Why())
	}
}

// When the enemy's answer to the blow that fells it brings the guild down too, the reason says so, not "0% still to go".
func TestWhyFellTogether(t *testing.T) {
	together := 0
	for seed := int64(0); seed < 400; seed++ {
		f := NewFight(Stats{}, "", 1.05, seed, "")
		for f.Result == "" {
			for _, k := range []string{Prompt, Look, Strike, Strike, End} {
				if f.Result == "" {
					f.Play("a", k, true)
				}
			}
		}
		why := f.Why()
		if strings.Contains(why, " 0% ") {
			t.Fatalf("seed %d: %s", seed, why)
		}
		if f.Result == "lost" && f.Foe <= 0 {
			together++
			if !strings.Contains(why, "fell together") {
				t.Errorf("seed %d: %s", seed, why)
			}
		}
	}
	if together == 0 {
		t.Error("no fight ended with both down: the test checks nothing")
	}
}
