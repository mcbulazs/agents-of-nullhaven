package fight

import (
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"strings"
)

// Item is one piece of loot as static/items.js makes it. The browser picks it; the server only
// checks it could have been rolled (the client is trusted: there's nothing to gain but your
// own hero, so this keeps junk out rather than cheats).
type Item struct {
	Slot   string             `json:"slot"`
	Name   string             `json:"name"`
	Rarity string             `json:"rarity"`
	Stats  map[string]float64 `json:"stats"`
	Effect string             `json:"effect,omitempty"`
}

// The same numbers as static/items.js (a test reads that file to keep them equal).
var (
	Slots     = []string{"weapon", "armour", "helmet", "boots", "trinket"}
	statSteps = map[string]float64{"power": 0.05, "guard": 0.025, "speed": 0.05, "focus": 0.06, "hp": 0.06}
	effects   = map[string]bool{"opener": true, "secondwind": true, "steady": true}
	weapons   = map[string]string{"blade": "Sword", "bow": "Longbow", "spark": "Staff"}
	itemScale = 0.08 // stats grow 8% a level
	reItem    = regexp.MustCompile(`^[A-Z][a-z]*( [A-Za-z]+){1,3}$`)
)

// ErrItem means the item could not have been rolled.
var ErrItem = errors.New("not an item the game rolls")

// CheckItem parses an item a hero of this class and level could have won and returns it as it
// is stored.
func CheckItem(raw []byte, class string, level int) (Item, []byte, error) {
	var it Item
	if len(raw) > 1024 || json.Unmarshal(raw, &it) != nil {
		return it, nil, ErrItem
	}
	slotOK := false
	for _, s := range Slots {
		slotOK = slotOK || s == it.Slot
	}
	want := map[string]int{"common": 1, "rare": 2, "epic": 1}[it.Rarity]
	if !slotOK || want == 0 || len(it.Stats) != want || !reItem.MatchString(it.Name) || len(it.Name) > 40 {
		return it, nil, ErrItem
	}
	if (it.Rarity == "epic") != (it.Effect != "") || (it.Effect != "" && !effects[it.Effect]) {
		return it, nil, ErrItem
	}
	if it.Slot == "weapon" && !strings.HasSuffix(it.Name, " "+weapons[class]) {
		return it, nil, ErrItem
	}
	scale := 1 + itemScale*float64(level-1)
	for k, v := range it.Stats {
		step, ok := statSteps[k]
		// items.js rolls step × (0.8…1.2) × scale, rounded to 0.01
		if !ok || v <= 0 || v > math.Round(step*1.2*scale*100)/100+0.005 || math.IsNaN(v) {
			return it, nil, ErrItem
		}
	}
	b, _ := json.Marshal(it)
	return it, b, nil
}

// Reweapon renames a stored weapon for another class (the stats stay).
func Reweapon(raw string, class string) string {
	var it Item
	if json.Unmarshal([]byte(raw), &it) != nil || it.Slot != "weapon" {
		return ""
	}
	if i := strings.LastIndex(it.Name, " "); i > 0 {
		it.Name = it.Name[:i] + " " + weapons[class]
	}
	b, _ := json.Marshal(it)
	return string(b)
}
