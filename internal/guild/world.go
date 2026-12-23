package guild

import (
	"fmt"
	"math"
	"sort"
)

// The endless map (docs/design/guild.md 4.1–4.3): a port of proto/battle/js/worldgen.js, which
// stays the reference; testdata/world.json holds what the JS made. The world is made chunk by
// chunk; the places in a chunk are scattered at random and joined to their neighbours. A chunk
// depends on the chunks that existed when it was made, so chunks are stored once and never made
// again: load them with AddChunk, and store what Touched names after a change.

// ChunkSide is a chunk's side.
const ChunkSide = 800

// WorldOpts are the generator's settings (the map test's defaults).
type WorldOpts struct {
	Density, Paths float64
	Links          int
}

// DefaultWorld is what the map test settled on.
var DefaultWorld = WorldOpts{Density: 1, Paths: 0.3, Links: 3}

// Houses and lands.
var (
	Houses = []string{"smithy", "weapons", "scouts", "infirmary", "tower"}
	Lands  = map[string]struct {
		Name   string
		Houses []string
	}{
		"margin": {"The Green Margin", []string{"smithy", "weapons"}},
		"road":   {"The Old Roads", []string{"weapons", "scouts"}},
		"marsh":  {"The Drowned Marsh", []string{"infirmary", "scouts"}},
		"ash":    {"The Ashlands", []string{"smithy", "tower"}},
		"edge":   {"Null's Edge", []string{"tower", "infirmary"}},
	}
	worldTraits = []string{ThickHide, Relentless, Cruel}
	placeNames  = map[string][2][]string{
		"margin": {{"Old", "Green", "Miller's", "Quiet", "Hollow", "Sunken"}, {"Mill", "Orchard", "Ford", "Farm", "Copse", "Barrow"}},
		"road":   {{"Broken", "Toll", "King's", "Long", "Beggar's", "Lost"}, {"Milestone", "Bridge", "Inn", "Crossing", "Causeway", "Gate"}},
		"marsh":  {{"Drowned", "Weeping", "Black", "Reed", "Leech", "Sinking"}, {"Chapel", "Pool", "Hut", "Landing", "Mire", "Isle"}},
		"ash":    {{"Burnt", "Cinder", "Red", "Smoking", "Iron", "Scorched"}, {"Forge", "Pit", "Village", "Kiln", "Ridge", "Field"}},
		"edge":   {{"Unmade", "Pale", "Silent", "Last", "Nameless", "Fading"}, {"Stair", "Door", "Spire", "Shore", "Hall", "Arch"}},
	}
)

const voidLevel = 0.69

// Place is one spot on the map.
type Place struct {
	ID     string   `json:"id"` // "cx,cy,i"
	X      float64  `json:"x"`
	Y      float64  `json:"y"`
	CX     int      `json:"cx"`
	CY     int      `json:"cy"`
	Links  []string `json:"links"`
	Type   string   `json:"type"` // hall, place, watchtower, stronghold, shrine
	Land   string   `json:"land"`
	Name   string   `json:"name"`
	House  string   `json:"house"`           // whose reward it carries
	Trait  string   `json:"trait,omitempty"` // the enemy's
	Danger int      `json:"danger"`
}

// Chunk is one square of the map, as stored.
type Chunk struct {
	CX     int      `json:"cx"`
	CY     int      `json:"cy"`
	Places []*Place `json:"places"`
}

type ckey [2]int

// World is the generated land of one guild.
type World struct {
	Seed   uint32
	Opts   WorldOpts
	First  [2]int // the chunk of the stronghold about a work week away
	Hall   *Place
	chunks map[ckey]*Chunk
	made   []*Chunk // in the order made here
	places map[string]*Place
	// Touched names the chunks made or changed (new links) since it was last cleared.
	Touched map[[2]int]bool
}

// --- the JS number functions, bit for bit ---

func i32(v int64) uint32 { return uint32(v) } // JS ToInt32 bits for the integers used here

func hashN(n ...int64) uint32 {
	h := uint32(2166136261)
	for _, v := range n {
		h = (h ^ i32(v)) * 16777619
		h = (h ^ h>>15) * 2246822507
	}
	return h ^ h>>13
}

func mulberry32(seed uint32) func() float64 {
	a := seed
	return func() float64 {
		a += 0x6d2b79f5
		t := (a ^ a>>15) * (1 | a)
		t = (t + (t^t>>7)*(61|t)) ^ t
		return float64(t^t>>14) / 4294967296
	}
}

func jsRound(v float64) int { return int(math.Floor(v + 0.5)) }

func noise(seed int64, x, y, size float64) float64 {
	gx, gy := math.Floor(x/size), math.Floor(y/size)
	s := func(t float64) float64 { return t * t * (3 - 2*t) }
	fx, fy := s(x/size-gx), s(y/size-gy)
	v := func(i, j float64) float64 { return float64(hashN(seed, int64(i), int64(j))) / 4294967296 }
	return (v(gx, gy)*(1-fx)+v(gx+1, gy)*fx)*(1-fy) + (v(gx, gy+1)*(1-fx)+v(gx+1, gy+1)*fx)*fy
}

func voidAt(seed uint32, x, y float64) float64 {
	r := math.Hypot(x, y)
	s := int64(seed)
	return noise(s+11, x, y, 520)*0.7 + noise(s+12, x, y, 190)*0.3 - math.Max(0, 1-r/700)
}

func landAt(seed uint32, x, y float64) string {
	s := int64(seed)
	wx, wy := x+(noise(s+21, x, y, 420)-0.5)*700, y+(noise(s+22, x, y, 420)-0.5)*700
	r := math.Hypot(wx, wy)
	if r < 900 {
		return "margin"
	}
	// the null's edge gets more common on the way out, up to about a third of the land
	if noise(s+23, wx, wy, 1900)+math.Min(0.2, r/45000) > 0.8 {
		return "edge"
	}
	a, b := noise(s+24, wx, wy, 1500), noise(s+25, wx, wy, 1500)
	if math.Abs(a-0.5) > math.Abs(b-0.5) {
		if a > 0.5 {
			return "marsh"
		}
		return "road"
	}
	if b > 0.5 {
		return "ash"
	}
	return "margin"
}

type pt struct{ x, y float64 }

func dist(a, b pt) float64      { return math.Hypot(a.x-b.x, a.y-b.y) }
func (p *Place) pt() pt         { return pt{p.X, p.Y} }
func pdist(a, b *Place) float64 { return dist(a.pt(), b.pt()) }

func crosses(a, b, c, d *Place) bool {
	if a == c || a == d || b == c || b == d {
		return false
	}
	o := func(p, q, r *Place) float64 { return (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X) }
	return o(a, b, c)*o(a, b, d) < 0 && o(c, d, a)*o(c, d, b) < 0
}

func fromSegment(p, a, b *Place) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	t := math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/(dx*dx+dy*dy)))
	return math.Hypot(p.X-a.X-t*dx, p.Y-a.Y-t*dy)
}

// NewWorld starts a world; with no stored chunks it makes the hall's chunk.
func NewWorld(seed uint32, opts WorldOpts, stored []*Chunk) *World {
	w := &World{Seed: seed, Opts: opts, chunks: map[ckey]*Chunk{}, places: map[string]*Place{}, Touched: map[[2]int]bool{}}
	a := float64(hashN(int64(seed), 77)) / 4294967296 * math.Pi * 2
	w.First = [2]int{jsRound(math.Cos(a) * 2100 / ChunkSide), jsRound(math.Sin(a) * 2100 / ChunkSide)}
	for _, c := range stored {
		w.AddChunk(c)
	}
	w.Hall = w.Chunk(0, 0).Places[0]
	return w
}

// AddChunk loads a stored chunk.
func (w *World) AddChunk(c *Chunk) {
	w.chunks[ckey{c.CX, c.CY}] = c
	for _, p := range c.Places {
		w.places[p.ID] = p
	}
}

// Has: the chunk exists.
func (w *World) Has(cx, cy int) bool { return w.chunks[ckey{cx, cy}] != nil }

// Place by id, or nil if its chunk wasn't made.
func (w *World) Place(id string) *Place { return w.places[id] }

// Chunks in no particular order.
func (w *World) Chunks() []*Chunk {
	out := make([]*Chunk, 0, len(w.chunks))
	for _, c := range w.chunks {
		out = append(out, c)
	}
	return out
}

// GetChunk returns a chunk, or nil (it makes nothing).
func (w *World) GetChunk(cx, cy int) *Chunk { return w.chunks[ckey{cx, cy}] }

// Chunk returns the chunk, made now if it doesn't exist.
func (w *World) Chunk(cx, cy int) *Chunk {
	if c := w.chunks[ckey{cx, cy}]; c != nil {
		return c
	}
	c := &Chunk{CX: cx, CY: cy}
	w.chunks[ckey{cx, cy}] = c
	w.made = append(w.made, c)
	w.Touched[[2]int{cx, cy}] = true
	rng := mulberry32(hashN(int64(w.Seed), int64(cx), int64(cy), 1))
	var around []*Place
	for i := -1; i <= 1; i++ {
		for j := -1; j <= 1; j++ {
			if n := w.chunks[ckey{cx + i, cy + j}]; n != nil && n != c {
				around = append(around, n.Places...)
			}
		}
	}
	w.scatter(c, around, rng)
	w.join(c, rng)
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if n := w.chunks[ckey{cx + d[0], cy + d[1]}]; n != nil {
			w.border(c, n)
		}
	}
	w.settle(c, around, rng)
	return c
}

// Known: everything a place links to is known once the four chunks beside its own exist.
func (w *World) Known(p *Place) []*Place {
	w.Chunk(p.CX+1, p.CY)
	w.Chunk(p.CX-1, p.CY)
	w.Chunk(p.CX, p.CY+1)
	w.Chunk(p.CX, p.CY-1)
	out := make([]*Place, len(p.Links))
	for i, id := range p.Links {
		out[i] = w.places[id]
	}
	return out
}

func (w *World) scatter(c *Chunk, around []*Place, rng func() float64) {
	x0, y0 := float64(c.CX*ChunkSide-ChunkSide/2), float64(c.CY*ChunkSide-ChunkSide/2)
	add := func(x, y float64) {
		p := &Place{ID: fmt.Sprintf("%d,%d,%d", c.CX, c.CY, len(c.Places)), X: x, Y: y, CX: c.CX, CY: c.CY, Links: []string{}, Type: "place"}
		c.Places = append(c.Places, p)
		w.places[p.ID] = p
	}
	if c.CX == 0 && c.CY == 0 {
		add(0, 0)
	}
	for k := 0; k < 900; k++ {
		x := x0 + rng()*ChunkSide
		y := y0 + rng()*ChunkSide
		// the null's holes stay empty, unless the chunk would have nearly no land
		if voidAt(w.Seed, x, y) > voidLevel && !(k > 700 && len(c.Places) < 6) {
			continue
		}
		// crowded here, thin there
		thin := math.Min(1, 1.25*noise(int64(w.Seed)+31, x, y, 300))
		d := (72 + 190*thin*thin*thin) / w.Opts.Density
		ok := true
		for _, l := range [][]*Place{c.Places, around} {
			for _, n := range l {
				if !(dist(n.pt(), pt{x, y}) > d) {
					ok = false
					break
				}
			}
		}
		if ok {
			add(x, y)
		}
	}
}

func (w *World) link(a, b *Place) {
	a.Links = append(a.Links, b.ID)
	b.Links = append(b.Links, a.ID)
	w.Touched[[2]int{a.CX, a.CY}] = true
	w.Touched[[2]int{b.CX, b.CY}] = true
}

type pair struct {
	a, b *Place
	d    float64
}

// Inside a chunk: the shortest net that joins every place, plus some of the other short links.
// Both come from the Gabriel graph, whose links never cross or brush past a third place.
func (w *World) join(c *Chunk, rng func() float64) {
	var pairs []pair
	for i := 0; i < len(c.Places); i++ {
		for j := i + 1; j < len(c.Places); j++ {
			a, b := c.Places[i], c.Places[j]
			d := pdist(a, b)
			mid := pt{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
			ok := true
			for _, n := range c.Places {
				if n != a && n != b && !(dist(n.pt(), mid) >= d/2) {
					ok = false
					break
				}
			}
			if ok {
				pairs = append(pairs, pair{a, b, d})
			}
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].d < pairs[j].d })
	root := map[*Place]*Place{}
	for _, n := range c.Places {
		root[n] = n
	}
	find := func(n *Place) *Place {
		for root[n] != n {
			n = root[n]
		}
		return n
	}
	var rest []pair
	for _, p := range pairs {
		a, b := find(p.a), find(p.b)
		if a == b {
			rest = append(rest, p)
			continue
		}
		root[a] = b
		w.link(p.a, p.b)
	}
	for _, p := range rest {
		hall := (w.Hall != nil && p.a == w.Hall) || (p.a == c.Places[0] && c.CX == 0 && c.CY == 0)
		if hall {
			if len(p.a.Links) < 5 {
				w.link(p.a, p.b)
			}
		} else if p.d < 260 && rng() < w.Opts.Paths && len(p.a.Links) < 4 && len(p.b.Links) < 4 {
			w.link(p.a, p.b)
		}
	}
}

// Across a border: join the nearest places on both sides, a few pairs apart from each other.
func (w *World) border(c, n *Chunk) {
	var pairs []pair
	for _, a := range c.Places {
		for _, b := range n.Places {
			pairs = append(pairs, pair{a, b, pdist(a, b)})
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].d < pairs[j].d })
	near := append(append([]*Place{}, c.Places...), n.Places...)
	var lines [][2]*Place
	for _, x := range near {
		for _, y := range x.Links {
			lines = append(lines, [2]*Place{x, w.places[y]})
		}
	}
	var made []pt
	fits := func(p pair, strict bool) bool {
		for _, l := range lines {
			if crosses(p.a, p.b, l[0], l[1]) {
				return false
			}
		}
		if strict {
			for _, q := range near {
				if q != p.a && q != p.b && !(fromSegment(q, p.a, p.b) > 26) {
					return false
				}
			}
		}
		return true
	}
	for _, strict := range []bool{true, false} {
		for _, p := range pairs {
			limit := 1
			if strict {
				limit = w.Opts.Links
			}
			if len(made) >= limit {
				break
			}
			if len(made) > 0 && p.d > 240 {
				break
			}
			mid := pt{(p.a.X + p.b.X) / 2, (p.a.Y + p.b.Y) / 2}
			crowded := false
			for _, m := range made {
				if dist(m, mid) < ChunkSide/5 {
					crowded = true
					break
				}
			}
			if crowded || !fits(p, strict) {
				continue
			}
			w.link(p.a, p.b)
			lines = append(lines, [2]*Place{p.a, p.b})
			made = append(made, mid)
		}
	}
}

// What stands at each place.
func (w *World) settle(c *Chunk, around []*Place, rng func() float64) {
	pickS := func(l []string) string { return l[int(math.Floor(rng()*float64(len(l))))] }
	pickP := func(l []*Place) *Place {
		i := int(math.Floor(rng() * float64(len(l))))
		if i >= len(l) {
			return nil
		}
		return l[i]
	}
	origin := c.CX == 0 && c.CY == 0
	free := func() []*Place {
		var out []*Place
		for i, n := range c.Places {
			if n.Type == "place" && !(origin && i == 0) {
				out = append(out, n)
			}
		}
		return out
	}
	at := pt{float64(c.CX*ChunkSide) + (rng()-0.5)*ChunkSide*0.4, 0}
	at.y = float64(c.CY*ChunkSide) + (rng()-0.5)*ChunkSide*0.4
	all := append(append([]*Place{}, around...), c.Places...)
	apart := func(n *Place, typ string, d float64) bool {
		for _, m := range all {
			if m.Type == typ && !(pdist(m, n) > d) {
				return false
			}
		}
		return true
	}
	var towers []*Place
	for _, n := range free() {
		if math.Hypot(n.X, n.Y) > 260 && apart(n, "watchtower", 560) {
			towers = append(towers, n)
		}
	}
	sort.SliceStable(towers, func(i, j int) bool { return dist(towers[i].pt(), at) < dist(towers[j].pt(), at) })
	if len(towers) > 0 {
		towers[0].Type = "watchtower"
	}
	far := math.Hypot(float64(c.CX), float64(c.CY)) * ChunkSide
	if (c.CX == w.First[0] && c.CY == w.First[1]) || (far > 2600 && rng() < 0.14 && (len(c.Places) == 0 || apart(c.Places[0], "stronghold", 1500))) {
		if n := pickP(free()); n != nil {
			n.Type = "stronghold"
		}
	}
	if rng() < 0.4 {
		if n := pickP(free()); n != nil {
			n.Type = "shrine"
		}
	}
	for _, n := range c.Places {
		n.Land = landAt(w.Seed, n.X, n.Y)
		names := placeNames[n.Land]
		switch n.Type {
		case "watchtower":
			n.Name = pickS(names[0]) + " Watch"
		case "stronghold":
			n.Name = pickS(names[0]) + " Stronghold"
		case "shrine":
			n.Name = pickS(names[0]) + " Shrine"
		default:
			first := pickS(names[0])
			n.Name = first + " " + pickS(names[1])
		}
		if rng() < 0.6 {
			n.House = pickS(Lands[n.Land].Houses)
		} else {
			n.House = pickS(Houses)
		}
		if n.Type == "stronghold" || rng() < 0.5 {
			n.Trait = pickS(worldTraits)
		}
		n.Danger = 1 + int(math.Floor(math.Hypot(n.X, n.Y)/260))
	}
	if origin {
		h := c.Places[0]
		h.Type, h.Name, h.Land, h.Trait = "hall", "Your guild hall", "margin", ""
	}
}

// ---------- the player's side: what is held and what is seen ----------

// Realm is what a guild holds and sees of its world.
type Realm struct {
	World  *World
	Radius float64 // how far a watchtower sees, as the crow flies
	Sight  int     // steps seen ahead of held land
	Held   map[string]bool
	seen   map[string]int // place → steps from what revealed it
	order  []string       // seen, in the order first seen
}

// Seen is a place seen and how many steps from what revealed it.
type Seen struct {
	ID    string
	Steps float64
}

// NewRealm starts with the hall held; held lists the other places already taken, in order.
func NewRealm(w *World, radius float64, sight int, held []string) *Realm {
	r := &Realm{World: w, Radius: radius, Sight: sight, Held: map[string]bool{w.Hall.ID: true}, seen: map[string]int{}}
	r.look(w.Hall, sight)
	for _, id := range held {
		if p := w.Place(id); p != nil {
			r.Take(p)
		}
	}
	return r
}

// IsSeen: the place is out of the fog.
func (r *Realm) IsSeen(id string) bool { _, ok := r.seen[id]; return ok }

// Steps is how far from what revealed it a seen place is (0 for held land).
func (r *Realm) Steps(id string) int { return r.seen[id] }

// SeenIDs in the order first seen.
func (r *Realm) SeenIDs() []string { return r.order }

func (r *Realm) see(id string, k int) {
	if was, ok := r.seen[id]; ok {
		r.seen[id] = min(was, k)
		return
	}
	r.seen[id] = k
	r.order = append(r.order, id)
}

// survey: a watchtower sees everything in a circle, whether a path leads there or not.
func (r *Realm) survey(t *Place) []Seen {
	var fresh []Seen
	R := r.Radius
	c := func(v float64) int { return jsRound(v / ChunkSide) }
	for i := c(t.X - R); i <= c(t.X+R); i++ {
		for j := c(t.Y - R); j <= c(t.Y+R); j++ {
			for _, n := range r.World.Chunk(i, j).Places {
				d := pdist(n, t)
				if d > R || r.IsSeen(n.ID) {
					continue
				}
				r.World.Known(n)
				r.see(n.ID, 1)
				fresh = append(fresh, Seen{n.ID, 4 * d / R})
			}
		}
	}
	return fresh
}

func (r *Realm) look(from *Place, steps int) []Seen {
	var fresh []*Place
	done := map[*Place]int{from: 0}
	ring := []*Place{from}
	for k := 0; len(ring) > 0; k++ {
		var next []*Place
		for _, n := range ring {
			if !r.IsSeen(n.ID) {
				fresh = append(fresh, n)
			}
			if was, ok := r.seen[n.ID]; ok {
				r.seen[n.ID] = min(k, was)
			} else {
				r.see(n.ID, min(k, 99))
			}
			if k == steps {
				continue
			}
			for _, m := range r.World.Known(n) {
				if _, ok := done[m]; !ok {
					done[m] = k + 1
					next = append(next, m)
				}
			}
		}
		ring = next
	}
	out := make([]Seen, len(fresh))
	for i, n := range fresh {
		out[i] = Seen{n.ID, float64(done[n])}
	}
	return out
}

// Open: not held, and next to held land.
func (r *Realm) Open(p *Place) bool {
	if r.Held[p.ID] {
		return false
	}
	for _, id := range p.Links {
		if r.Held[id] {
			return true
		}
	}
	return false
}

// Take holds an open place and returns what it revealed (nil if it wasn't open).
func (r *Realm) Take(p *Place) []Seen {
	if !r.Open(p) {
		return nil
	}
	r.Held[p.ID] = true
	fresh := r.look(p, r.Sight)
	if p.Type == "watchtower" {
		fresh = append(fresh, r.survey(p)...)
	}
	return fresh
}

// RulesAt are the rules of a place's fight (RuleSets): the first stronghold of the map's seed is the Shut Gate.
func (w *World) RulesAt(p *Place) string {
	if p.Type == "stronghold" && p.CX == w.First[0] && p.CY == w.First[1] {
		return Gate
	}
	return ""
}

// Toward is the next place to take on the way to `to`: the server knows the paths under the fog. The way never leads
// through another stronghold: those are only fought when the player says so.
func (r *Realm) Toward(to *Place) *Place {
	const limit = 1500 // places looked at; each may make chunks, which are stored
	if r.Held[to.ID] {
		return nil
	}
	from := map[*Place]bool{to: true}
	ring := []*Place{to}
	for len(ring) > 0 && len(from) < limit {
		var next []*Place
		for _, n := range ring {
			if n.Type == "stronghold" && n != to {
				continue
			}
			links := r.World.Known(n)
			if r.Open(n) {
				return n
			}
			for _, m := range links {
				if !from[m] {
					from[m] = true
					next = append(next, m)
				}
			}
		}
		ring = next
	}
	return nil
}

// Nearest is the open place seen nearest the hall, strongholds aside.
func (r *Realm) Nearest() *Place {
	var best *Place
	for _, id := range r.order {
		n := r.World.Place(id)
		if n.Type != "stronghold" && r.Open(n) && (best == nil || math.Hypot(n.X, n.Y) < math.Hypot(best.X, best.Y)) {
			best = n
		}
	}
	return best
}
