// Package fight holds the game's fight rules and the files the fight page runs: the engine
// (static/engine.js, from the phase A prototype), the loot (static/items.js) and the rules
// shared with the career check (static/rules.json). The browser runs the fight; the server
// hands out the seed and the difficulty and keeps the result (docs/plans/phase-a.md step 6).
package fight

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"hash/fnv"
	"io/fs"
	"strings"
	"sync"

	"github.com/mcbulazs/tokenworks/internal/encounter"
)

//go:embed static
var static embed.FS

// Version is a hash of the fight page's files: the page loads them from /fight/v/<version>/, so
// a release changes every URL and a browser (or Cloudflare, which rewrites the cache headers)
// never runs an old engine against a new server.
var Version = sync.OnceValue(func() string {
	h := sha256.New()
	err := fs.WalkDir(static, "static", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := static.ReadFile(p)
		h.Write([]byte(p))
		h.Write(b)
		return err
	})
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
})

// Static is the fight page's files (engine.js, items.js, rules.json, ...), at the root.
func Static() fs.FS {
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}
	return sub
}

// Rules are static/rules.json.
type Rules struct {
	XP struct {
		Win  int `json:"win"`
		Loss int `json:"loss"`
	} `json:"xp"`
	Levels struct {
		First int `json:"first"`
		Step  int `json:"step"`
	} `json:"levels"`
	Difficulty struct {
		Start float64            `json:"start"`
		Per   float64            `json:"per"`
		Trail float64            `json:"trail"` // levels the enemies fall behind at a level-up (TrailLevel)
		Cls   map[string]float64 `json:"cls"`
	} `json:"difficulty"`
	Regions       []Region               `json:"regions"`
	PassiveLevels []int                  `json:"passiveLevels"`
	Passives      map[string][][]Passive `json:"passives"`
}

// Region is a step of the ladder (step 7): its enemies' levels are the hero's held inside
// [Lo, Hi] (Hi 0: no cap), and its gatekeeper opens the next region, or in the last one the next,
// deeper map.
type Region struct {
	Key  string  `json:"key"`
	Name string  `json:"name"`
	Lo   int     `json:"lo"`
	Hi   int     `json:"hi"`
	Far  string  `json:"far"`
	Gate *Gate   `json:"gate"`
	Mul  float64 `json:"mul"` // scales the enemies of the region's ordinary fights (0: 1)
	// Depth is what each map deeper adds in the endless region: Enemy to the enemies' strength
	// (0.02 is 2%), Loot to the loot's level.
	Depth struct {
		Enemy float64 `json:"enemy"`
		Loot  int     `json:"loot"`
	} `json:"depth"`
}

// Gate is a region's gatekeeper: a Boss at the region's top level, Mul times as strong.
type Gate struct {
	Name   string  `json:"name"`
	Sprite string  `json:"sprite"`
	Mul    float64 `json:"mul"`
}

// Passive is one pick of a class at a passive level; its effect is in engine.js PASSIVES.
type Passive struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Say  string `json:"say"`
}

// The rules, read once.
var rules = func() Rules {
	b, err := static.ReadFile("static/rules.json")
	if err != nil {
		panic(err)
	}
	var r Rules
	if err := json.Unmarshal(b, &r); err != nil {
		panic(err)
	}
	return r
}()

// Classes the player can pick.
var Classes = []string{"blade", "bow", "spark"}

// ValidClass says whether c is a class.
func ValidClass(c string) bool {
	for _, k := range Classes {
		if k == c {
			return true
		}
	}
	return false
}

// XPFor is the XP a fight gives: a loss gives half (game-loop.md 4.1).
func XPFor(win bool) int {
	if win {
		return rules.XP.Win
	}
	return rules.XP.Loss
}

// Level is the level a hero with this much XP has, and the XP into it and needed for the next.
func Level(xp int) (level, into, need int) {
	level, need = 1, rules.Levels.First
	for xp >= need {
		xp -= need
		level++
		need = rules.Levels.First + rules.Levels.Step*(level-1)
	}
	return level, xp, need
}

// Difficulty is the engine's enemy strength for a hero of this class and level.
func Difficulty(class string, level int) float64 { return difficulty(class, float64(level)) }

func difficulty(class string, level float64) float64 {
	c, ok := rules.Difficulty.Cls[class]
	if !ok {
		c = 1
	}
	return rules.Difficulty.Start * (1 + rules.Difficulty.Per*c*(level-1))
}

// TrailLevel is the level the enemies fight at for a hero with this much XP: they swing
// difficulty.trail levels over each level, from trail/2 below the hero's level right after a
// level-up to trail/2 above it just before the next, so a level-up is felt (a run of easier
// fights) and the average stays at the hero's level.
func TrailLevel(xp int) float64 {
	level, into, need := Level(xp)
	return float64(level) - rules.Difficulty.Trail*(0.5-float64(into)/float64(need))
}

// RegionDifficulty is the enemies' strength in a region for a hero of this class and XP: the
// trailing level held inside the region's band, and a little more on each map deeper.
func RegionDifficulty(class string, region, xp, depth int) float64 {
	r := rules.Regions[region]
	lv := TrailLevel(xp)
	if r.Hi > 0 {
		lv = min(lv, float64(r.Hi))
	}
	mul := r.Mul
	if mul == 0 {
		mul = 1
	}
	return difficulty(class, max(lv, float64(r.Lo))) * mul * (1 + r.Depth.Enemy*float64(depth))
}

// LootLevel is the level loot rolls at in a region: the enemies', and more on deeper maps.
func LootLevel(region, level, depth int) int {
	return EnemyLevel(region, level) + rules.Regions[region].Depth.Loot*depth
}

// Kind is the fight a card plays as, run.js's kind: "explore", "waves", "swarm" or "boss"
// (each its own fight since step 8). A card with no kind (None) plays as a Swarm.
func Kind(k encounter.Kind) string {
	if k < 0 || k >= encounter.NumKinds {
		return "swarm"
	}
	return strings.ToLower(k.String())
}

// Seed is the card's fight: the same player and card always give the same fight.
func Seed(playerID int64, session, turn string) uint32 {
	f := fnv.New32a()
	f.Write([]byte{byte(playerID), byte(playerID >> 8), byte(playerID >> 16), byte(playerID >> 24)})
	f.Write([]byte(session + "\x00" + turn))
	return f.Sum32()
}

// Regions are the ladder, in order; the player's region is an index into it.
func Regions() []Region { return rules.Regions }

// EnemyLevel is the level of a region's enemies for a hero of this level.
func EnemyLevel(region, level int) int {
	r := rules.Regions[region]
	if r.Hi > 0 && level > r.Hi {
		level = r.Hi
	}
	return max(level, r.Lo)
}

// GateDifficulty is the engine's strength of a region's gatekeeper for this class, and the
// level its loot rolls at: the region's top level, or in the endless region the hero's.
func GateDifficulty(class string, region, xp, depth int) (d float64, level int) {
	r := rules.Regions[region]
	if r.Hi == 0 {
		lvl, _, _ := Level(xp)
		return RegionDifficulty(class, region, xp, depth) * r.Gate.Mul, LootLevel(region, lvl, depth)
	}
	return Difficulty(class, r.Hi) * r.Gate.Mul, r.Hi
}

// PassiveLevels are the levels at which a passive is picked (5 and 10).
func PassiveLevels() []int { return rules.PassiveLevels }

// PassiveChoices are the three passives a class picks from at its nth passive level.
func PassiveChoices(class string, nth int) []Passive {
	ps := rules.Passives[class]
	if nth < 0 || nth >= len(ps) {
		return nil
	}
	return ps[nth]
}

// FindPassive finds a passive of a class by key, and which pick it is.
func FindPassive(class, key string) (p Passive, nth int, ok bool) {
	for n, picks := range rules.Passives[class] {
		for _, p := range picks {
			if p.Key == key {
				return p, n, true
			}
		}
	}
	return Passive{}, 0, false
}
