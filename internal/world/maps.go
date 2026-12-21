// Package world holds the map's rules (docs/design/game-loop.md 4.3): regions of places joined
// by paths. Each finished turn the hero scouts one place out of the fog; the player points the
// hero and fights what it found. Pure: no database, no clock; the same calls always give the
// same map.
package world

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io/fs"
	"math/rand/v2"

	"github.com/mcbulazs/tokenworks/internal/fight"
)

// Place types.
const (
	Slot   = "slot"   // loot of the slot shown
	Open   = "open"   // loot of any slot
	Hard   = "hard"   // a condition, and better loot
	Shrine = "shrine" // a third potion until the region's gatekeeper falls
	Gate   = "gate"   // the gatekeeper
)

// Camp is where a map's paths start; the player always holds it. GateKey is the gatekeeper's.
const (
	Camp    = "camp"
	GateKey = "gate"
)

// Place is one place on a map.
type Place struct {
	Key  string  `json:"key"`
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Type string  `json:"type"`
	Slot string  `json:"slot,omitempty"`
	Cond string  `json:"cond,omitempty"`
}

// Map is a region's places and paths.
type Map struct {
	Width  float64     `json:"width"`
	Camp   Point       `json:"camp"`
	Places []Place     `json:"places"`
	Paths  [][2]string `json:"paths"`
	// OneWay maps (Null's Edge) are walked forward only: taking a place closes the branches
	// it doesn't lead to.
	OneWay bool `json:"-"`

	next, prev map[string][]string
}

// Point is a spot on the page's map.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

func (m *Map) link() {
	m.next, m.prev = map[string][]string{}, map[string][]string{}
	for _, p := range m.Paths {
		m.next[p[0]] = append(m.next[p[0]], p[1])
		m.prev[p[1]] = append(m.prev[p[1]], p[0])
	}
}

// Place finds a place by key.
func (m *Map) Place(key string) (Place, bool) {
	for _, p := range m.Places {
		if p.Key == key {
			return p, true
		}
	}
	return Place{}, false
}

// around lists the places a path away: both ways, or only forward on a one-way map.
func (m *Map) around(key string) []string {
	if m.OneWay {
		return m.next[key]
	}
	return append(append([]string{}, m.next[key]...), m.prev[key]...)
}

// steps counts the paths from any of the starts to every place that can be reached.
func (m *Map) steps(from ...string) map[string]int {
	d := map[string]int{}
	queue := append([]string{}, from...)
	for _, k := range from {
		d[k] = 0
	}
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		for _, n := range m.around(k) {
			if _, seen := d[n]; !seen {
				d[n] = d[k] + 1
				queue = append(queue, n)
			}
		}
	}
	return d
}

// shortest is a shortest way from the camp to the gatekeeper, the gatekeeper included.
func (m *Map) shortest() []string {
	d := m.steps(Camp)
	var way []string
	for at := GateKey; at != Camp; {
		way = append([]string{at}, way...)
		for _, p := range append(append([]string{}, m.prev[at]...), m.next[at]...) {
			if n, ok := d[p]; ok && n == d[at]-1 {
				at = p
				break
			}
		}
	}
	return way
}

type mapsFile struct {
	Maps []*Map `json:"maps"`
	Edge struct {
		Names []string `json:"names"`
	} `json:"edge"`
}

var maps = func() mapsFile {
	b, err := fs.ReadFile(fight.Static(), "maps.json")
	if err != nil {
		panic(err)
	}
	var f mapsFile
	if err := json.Unmarshal(b, &f); err != nil {
		panic(err)
	}
	for i, m := range f.Maps {
		m.link()
		m.nameGate(i)
	}
	return f
}()

func (m *Map) nameGate(region int) {
	for i := range m.Places {
		if g := fight.Regions()[region].Gate; m.Places[i].Type == Gate && g != nil {
			m.Places[i].Name = g.Name
		}
	}
}

// Last is the endless region: Null's Edge.
var Last = len(maps.Maps)

// Edge maps: lanes × steps, then the gatekeeper.
const (
	edgeLanes = 3
	edgeSteps = 7
	edgeWalks = 4 // the walks drawn from the camp to the gatekeeper; they make the branches
)

// Conditions of hard places.
var Conditions = []string{"fog", "withered", "cold"}

// edgeSeed is the seed of a player's Edge map at a depth.
func edgeSeed(seed uint64, depth int) uint64 {
	f := fnv.New64a()
	fmt.Fprintf(f, "edge %d %d", seed, depth)
	return f.Sum64()
}

// makeEdge draws a Null's Edge map: walks over a grid that may join and part but never cross.
func makeEdge(seed uint64, depth int) *Map {
	r := rand.New(rand.NewPCG(edgeSeed(seed, depth), 7))
	m := &Map{Width: 1240, Camp: Point{60, 290}, OneWay: true}
	key := func(step, lane int) string { return fmt.Sprintf("e%d%d", step, lane) }
	used, has := map[string]bool{}, map[[2]string]bool{}
	path := func(a, b string) {
		if p := [2]string{a, b}; !has[p] {
			has[p] = true
			m.Paths = append(m.Paths, p)
		}
	}
	first := r.IntN(edgeLanes)
	for w := range edgeWalks {
		lane := r.IntN(edgeLanes)
		switch w {
		case 0:
			lane = first
		case 1:
			lane = (first + 1 + r.IntN(edgeLanes-1)) % edgeLanes // at least two ways to start
		}
		path(Camp, key(0, lane))
		used[key(0, lane)] = true
		for step := 1; step < edgeSteps; step++ {
			to := min(edgeLanes-1, max(0, lane+r.IntN(3)-1))
			if to != lane && has[[2]string{key(step-1, to), key(step, lane)}] {
				to = lane // would cross another walk
			}
			path(key(step-1, lane), key(step, to))
			used[key(step, to)] = true
			lane = to
		}
		path(key(edgeSteps-1, lane), GateKey)
	}
	names := append([]string{}, maps.Edge.Names...)
	r.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	for step := range edgeSteps {
		for lane := range edgeLanes {
			if !used[key(step, lane)] {
				continue
			}
			p := Place{Key: key(step, lane), Name: names[len(m.Places)], Type: Slot,
				X: 200 + float64(step)*130 + float64(r.IntN(31)-15), Y: 130 + float64(lane)*160 + float64(r.IntN(41)-20)}
			switch n := r.IntN(10); {
			case step > 0 && n < 2:
				p.Type, p.Cond = Hard, Conditions[r.IntN(len(Conditions))]
			case n < 4:
				p.Type = Open
			default:
				p.Slot = fight.Slots[r.IntN(len(fight.Slots))]
			}
			m.Places = append(m.Places, p)
		}
	}
	// one shrine, in the middle of the map
	var mid []int
	for i, p := range m.Places {
		if p.Key[1] >= '2' && p.Key[1] <= '4' {
			mid = append(mid, i)
		}
	}
	s := &m.Places[mid[r.IntN(len(mid))]]
	s.Type, s.Slot, s.Cond = Shrine, "", ""
	m.Places = append(m.Places, Place{Key: GateKey, Type: Gate, X: 1140, Y: 290})
	m.nameGate(Last)
	m.link()
	return m
}
