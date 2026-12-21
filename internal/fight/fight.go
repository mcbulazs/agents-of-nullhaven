// Package fight holds the game's fight rules and the files the fight page runs: the engine
// (static/engine.js, from the phase A prototype), the loot (static/items.js) and the rules
// shared with the career check (static/rules.json). The browser runs the fight; the server
// hands out the seed and the difficulty and keeps the result (docs/plans/phase-a.md step 6).
package fight

import (
	"embed"
	"encoding/json"
	"hash/fnv"
	"io/fs"

	"github.com/mcbulazs/tokenworks/internal/encounter"
)

//go:embed static
var static embed.FS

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
		Cls   map[string]float64 `json:"cls"`
	} `json:"difficulty"`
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
func Difficulty(class string, level int) float64 {
	c, ok := rules.Difficulty.Cls[class]
	if !ok {
		c = 1
	}
	return rules.Difficulty.Start * (1 + rules.Difficulty.Per*c*float64(level-1))
}

// Kind is the fight a card plays as: Boss and Swarm as themselves; Explore and Waves as a
// Boss and a Swarm until their own fights exist (every card is playable, rule 7).
func Kind(k encounter.Kind) string {
	switch k {
	case encounter.Boss, encounter.Explore:
		return "boss"
	default:
		return "swarm"
	}
}

// Seed is the card's fight: the same player and card always give the same fight.
func Seed(playerID int64, session, turn string) uint32 {
	f := fnv.New32a()
	f.Write([]byte{byte(playerID), byte(playerID >> 8), byte(playerID >> 16), byte(playerID >> 24)})
	f.Write([]byte(session + "\x00" + turn))
	return f.Sum32()
}
