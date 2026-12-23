package guild

import "math"

// Buildings grow from what Claude does (docs/design/guild.md 3.3). Every finished turn gives the
// same growth, 1, split by what happened in it, however long it was; a place won gives 1 to
// the building in its picture. A building's level opens the outer rings of its tree; points are still spent
// anywhere. Growth counts before a building is opened too, so nothing is lost by opening it late.
//
//	reads, searches                    → the Scouts' lodge
//	edits, runs things, sends subagents → the Weapon hall
//	a turn without tools               → the Quiet tower
//	a turn that got going again after a failure → half of it to the Infirmary
//	a place won                        → the building it carries; a shrine the one grown least

// Rings are the building levels the rings of its tree open at (trees.js RINGS).
var Rings = [4]int{0, 3, 8, 15}

// Mix is what a turn has held so far.
type Mix struct {
	Looks  int  `json:"looks,omitempty"`
	Works  int  `json:"works,omitempty"` // strikes and allies
	Others int  `json:"others,omitempty"`
	Failed bool `json:"failed,omitempty"` // a call failed and nothing has worked since
	Rose   bool `json:"rose,omitempty"`   // something worked after a failure
}

// add counts an action.
func (m *Mix) add(kind string, ok bool) {
	switch kind {
	case Look, Strike, Other, Ally:
	default:
		return
	}
	if !ok {
		m.Failed = true
	} else if m.Failed {
		m.Failed, m.Rose = false, true
	}
	// a failed call is still what Claude was doing
	switch kind {
	case Look:
		m.Looks++
	case Other:
		m.Others++
	default:
		m.Works++
	}
}

// split is how a finished turn's growth is shared: always 1 in all.
func (m Mix) split() map[string]float64 {
	if m.Looks+m.Works+m.Others == 0 {
		return map[string]float64{"tower": 1}
	}
	left, out := 1.0, map[string]float64{}
	if m.Rose {
		out["infirmary"], left = 0.5, 0.5
	}
	if n := m.Looks + m.Works; n == 0 { // only other tools: neither reading nor working
		out["scouts"], out["weapons"] = left/2, left/2
	} else {
		if m.Looks > 0 {
			out["scouts"] = left * float64(m.Looks) / float64(n)
		}
		if m.Works > 0 {
			out["weapons"] = left * float64(m.Works) / float64(n)
		}
	}
	return out
}

// Feeds is the building a place helps when it is won: the one it carries, or for a shrine the one
// that has grown least.
func (st *State) Feeds(p *Place) string {
	if p.Type != "shrine" {
		return p.House
	}
	least := ""
	for _, t := range TheTrees.Order {
		if t != "hall" && (least == "" || st.Growth[t] < st.Growth[least]) {
			least = t
		}
	}
	return least
}

// GrowthFor is the growth that reaches a level: level n costs 4n.
func GrowthFor(level int) float64 { return float64(2 * level * (level + 1)) }

// LevelOf is the level a building has with this much growth. It has no end.
func LevelOf(growth float64) int {
	// a hair of room: growth is a sum of fractions
	return int(math.Floor((-1 + math.Sqrt(1+2*(growth+1e-6))) / 2))
}

// Building is how far a building has grown, for the page.
type Building struct {
	Level int     `json:"level"`
	Have  float64 `json:"have"` // growth into this level
	Need  float64 `json:"need"` // what the next one takes
}

// Buildings are the levels of every house (the town hall doesn't grow: its tree has one ring).
func (st *State) Buildings() map[string]Building {
	out := map[string]Building{}
	for _, t := range TheTrees.Order {
		if t == "hall" {
			continue
		}
		g := st.Growth[t]
		l := LevelOf(g)
		out[t] = Building{Level: l, Have: math.Max(0, g-GrowthFor(l)), Need: GrowthFor(l+1) - GrowthFor(l)}
	}
	return out
}

// Grown: the building has grown enough for the node's ring.
func (st *State) Grown(id string) bool {
	n := TheTrees.Node(id)
	return n != nil && (n.Tree == "hall" || LevelOf(st.Growth[n.Tree]) >= Rings[n.Ring])
}

// grow adds growth and says which buildings gained a level.
func (st *State) grow(by map[string]float64) []Grew {
	if st.Growth == nil {
		st.Growth = map[string]float64{}
	}
	var out []Grew
	for _, t := range TheTrees.Order { // in order, so the news reads the same every time
		if by[t] == 0 {
			continue
		}
		was := LevelOf(st.Growth[t])
		st.Growth[t] += by[t]
		if now := LevelOf(st.Growth[t]); now > was {
			g := Grew{Building: t, Level: now}
			for _, r := range Rings[1:] {
				g.Ring = g.Ring || was < r && r <= now
			}
			out = append(out, g)
		}
	}
	return out
}

// Grew is a building that gained a level. Ring: that opened a ring of its tree.
type Grew struct {
	Building string `json:"building"`
	Level    int    `json:"level"`
	Ring     bool   `json:"ring,omitempty"`
}
