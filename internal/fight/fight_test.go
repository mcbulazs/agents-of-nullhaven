package fight

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/mcbulazs/tokenworks/internal/encounter"
)

func TestLevels(t *testing.T) {
	for _, c := range []struct{ xp, level, into, need int }{
		{0, 1, 0, 150}, {149, 1, 149, 150}, {150, 2, 0, 200}, {350, 3, 0, 250}, {600, 4, 0, 300}, {899, 4, 299, 300}, {900, 5, 0, 350},
	} {
		l, into, need := Level(c.xp)
		if l != c.level || into != c.into || need != c.need {
			t.Errorf("Level(%d) = %d %d %d, want %d %d %d", c.xp, l, into, need, c.level, c.into, c.need)
		}
	}
	if XPFor(true) != 100 || XPFor(false) != 50 {
		t.Error("xp")
	}
	if d := Difficulty("blade", 1); d != rules.Difficulty.Start {
		t.Errorf("difficulty at level 1: %v", d)
	}
	if Difficulty("spark", 10) >= Difficulty("blade", 10) {
		t.Error("blade should face more at the same level (it grows faster)")
	}
}

func TestKindAndSeed(t *testing.T) {
	want := map[encounter.Kind]string{encounter.Boss: "boss", encounter.Explore: "explore", encounter.Swarm: "swarm",
		encounter.Waves: "waves", encounter.None: "swarm"}
	for k, w := range want {
		if Kind(k) != w {
			t.Errorf("%v plays as %s", k, Kind(k))
		}
	}
	if Seed(1, "s", "t") != Seed(1, "s", "t") || Seed(1, "s", "t") == Seed(2, "s", "t") || Seed(1, "s", "t") == Seed(1, "s", "u") ||
		Seed(1, "ab", "c") == Seed(1, "a", "bc") {
		t.Error("seed")
	}
}

func TestCheckItem(t *testing.T) {
	ok := []string{
		`{"slot":"weapon","name":"Keen Sword","rarity":"common","stats":{"power":0.06}}`,
		`{"slot":"boots","name":"Old Boots","rarity":"rare","stats":{"speed":0.05,"hp":0.07}}`,
		`{"slot":"trinket","name":"Second wind Charm","rarity":"epic","stats":{"focus":0.07},"effect":"secondwind"}`,
	}
	for _, adj := range []string{"Worn", "Sturdy", "Keen", "Old", "Bright", "Grim", "Quiet", "Swift", "Opener", "Second wind", "Steady hand"} {
		for _, noun := range []string{"Coat", "Hood", "Boots", "Charm"} {
			ok = append(ok, `{"slot":"armour","name":"`+adj+" "+noun+`","rarity":"common","stats":{"guard":0.02}}`)
		}
	}
	for _, s := range ok {
		if _, _, err := CheckItem([]byte(s), "blade", 1, "", false); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
	if _, _, err := CheckItem([]byte(`{"slot":"trinket","name":"Second Charm","rarity":"epic","stats":{"focus":0.07},"effect":"secondwind"}`), "blade", 1, "", false); err != nil {
		t.Errorf("epic: %v", err)
	}
	bad := []string{
		`{"slot":"weapon","name":"Keen Staff","rarity":"common","stats":{"power":0.06}}`,         // another class's weapon
		`{"slot":"cape","name":"Keen Cape","rarity":"common","stats":{"power":0.06}}`,            // no such slot
		`{"slot":"boots","name":"Old Boots","rarity":"common","stats":{"power":0.5}}`,            // too strong
		`{"slot":"boots","name":"Old Boots","rarity":"common","stats":{"power":0.03,"hp":0.03}}`, // common has one stat
		`{"slot":"boots","name":"Old Boots","rarity":"epic","stats":{"power":0.03}}`,             // epic without effect
		`{"slot":"boots","name":"Old Boots","rarity":"rare","stats":{"power":0.03,"luck":0.03}}`, // unknown stat
		`{"slot":"boots","name":"<b>x</b>","rarity":"common","stats":{"power":0.03}}`,            // name
		`{"slot":"boots","name":"Old Boots","rarity":"common","stats":{"power":-0.03}}`,
		`not json`,
	}
	for _, s := range bad {
		if _, _, err := CheckItem([]byte(s), "blade", 1, "", false); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
	// Higher levels roll stronger items.
	if _, _, err := CheckItem([]byte(`{"slot":"boots","name":"Old Boots","rarity":"common","stats":{"power":0.1}}`), "blade", 10, "", false); err != nil {
		t.Errorf("level 10 item: %v", err)
	}
	if got := Reweapon(`{"slot":"weapon","name":"Keen Sword","rarity":"common","stats":{"power":0.06}}`, "bow"); !strings.Contains(got, `"Keen Longbow"`) {
		t.Errorf("reweapon: %s", got)
	}
}

// The Go copy of the loot numbers must match static/items.js.
func TestItemsMatchJS(t *testing.T) {
	b, err := os.ReadFile("static/items.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(b)
	for k, v := range statSteps {
		if !regexp.MustCompile(k + `: \{ name: "[^"]+", step: ` + regexp.QuoteMeta(fmt.Sprint(v)) + `,`).MatchString(js) {
			t.Errorf("stat %s step %v not in items.js", k, v)
		}
	}
	for e := range effects {
		if !strings.Contains(js, "  "+e+": {") {
			t.Errorf("effect %s not in items.js", e)
		}
	}
	for c, n := range weapons {
		if !strings.Contains(js, c+`: "`+n+`"`) {
			t.Errorf("weapon %s %s not in items.js", c, n)
		}
	}
	if !strings.Contains(js, `"weapon", "armour", "helmet", "boots", "trinket"`) || !strings.Contains(js, "1 + 0.08 * (level - 1)") {
		t.Error("slots or scale differ")
	}
}

func TestRegions(t *testing.T) {
	rs := Regions()
	if len(rs) != 3 || rs[0].Gate == nil || rs[1].Gate == nil || rs[2].Gate == nil {
		t.Fatalf("regions %+v", rs)
	}
	for _, c := range []struct{ region, level, want int }{
		{0, 1, 1}, {0, 3, 3}, {0, 9, 4}, {1, 3, 5}, {1, 7, 7}, {1, 20, 9}, {2, 4, 10}, {2, 30, 30},
	} {
		if got := EnemyLevel(c.region, c.level); got != c.want {
			t.Errorf("EnemyLevel(%d, %d) = %d, want %d", c.region, c.level, got, c.want)
		}
	}
	d, lvl := GateDifficulty("bow", 0, 0, 0)
	if lvl != 4 || d <= Difficulty("bow", 4) {
		t.Errorf("gate 0: %v %d", d, lvl)
	}
	// the endless region's gatekeeper keeps pace with the hero, and deeper maps are harder
	d0, l0 := GateDifficulty("bow", 2, 5000, 0)
	d3, l3 := GateDifficulty("bow", 2, 5000, 3)
	if d0 <= 0 || d3 <= d0 || l3 != l0+3 {
		t.Errorf("edge gate: %v %d, depth 3: %v %d", d0, l0, d3, l3)
	}
	if RegionDifficulty("bow", 1, 5000, 3) != RegionDifficulty("bow", 1, 5000, 0) || LootLevel(1, 7, 3) != 7 {
		t.Error("depth only counts in the endless region")
	}
}

func TestCheckItemPlace(t *testing.T) {
	rare := []byte(`{"slot":"boots","name":"Old Boots","rarity":"rare","stats":{"speed":0.05,"hp":0.07}}`)
	common := []byte(`{"slot":"boots","name":"Old Boots","rarity":"common","stats":{"speed":0.05}}`)
	for _, c := range []struct {
		raw  []byte
		slot string
		hard bool
		ok   bool
	}{{rare, "boots", false, true}, {rare, "helmet", false, false}, {rare, "", true, true}, {common, "", true, false}, {common, "boots", false, true}} {
		if _, _, err := CheckItem(c.raw, "blade", 1, c.slot, c.hard); (err == nil) != c.ok {
			t.Errorf("%s in %q (hard %v): %v", c.raw, c.slot, c.hard, err)
		}
	}
}

// Every passive in rules.json has an effect in engine.js, and each class has 3 per level.
func TestPassivesMatchJS(t *testing.T) {
	js, err := static.ReadFile("static/engine.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, cls := range Classes {
		if len(rules.Passives[cls]) != len(PassiveLevels()) {
			t.Fatalf("%s: %d passive levels", cls, len(rules.Passives[cls]))
		}
		for n := range PassiveLevels() {
			ps := PassiveChoices(cls, n)
			if len(ps) != 3 {
				t.Errorf("%s pick %d: %d choices", cls, n, len(ps))
			}
			for _, p := range ps {
				if !regexp.MustCompile(`\n  ` + p.Key + `: \{`).Match(js) {
					t.Errorf("%s: no effect for %q in engine.js", cls, p.Key)
				}
				if got, nth, ok := FindPassive(cls, p.Key); !ok || nth != n || got.Name != p.Name {
					t.Errorf("FindPassive(%s, %s) = %v %d %v", cls, p.Key, got, nth, ok)
				}
			}
		}
	}
	if _, _, ok := FindPassive("bow", "cleaver"); ok {
		t.Error("bow found a blade passive")
	}
}

func TestTrailLevel(t *testing.T) {
	first := rules.Levels.First
	// right after a level-up the enemies fall behind, then catch up over the level
	if got := TrailLevel(first); got != 2-rules.Difficulty.Trail/2 {
		t.Errorf("just levelled to 2: %v", got)
	}
	if TrailLevel(first-1) <= TrailLevel(first) {
		t.Error("a level-up should drop the enemies' level")
	}
	if d := RegionDifficulty("bow", 0, 0, 0); d != Difficulty("bow", 1) {
		t.Errorf("a new hero meets level 1 enemies: %v", d)
	}
}
