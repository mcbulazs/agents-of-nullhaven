package sim

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

var (
	ErrOutOfBounds = errors.New("out of bounds")
	ErrOverlap     = errors.New("overlaps another piece")
	ErrReserved    = errors.New("column 0 is reserved for intakes")
	ErrNoPiece     = errors.New("no such piece")
	ErrBadPiece    = errors.New("bad piece")
	ErrBadState    = errors.New("bad snapshot state")
	ErrNoCredits   = errors.New("not enough ₵")
)

// SnapshotVersion is the format of World's JSON. Bump it (and teach Decode the old
// one) when a change would make old snapshots load wrong.
const SnapshotVersion = 1

// World is the whole factory state. It encodes to JSON as is (layouts and snapshots);
// the unexported fields are indexes rebuilt from it.
type World struct {
	W      int      `json:"w"`
	H      int      `json:"h"`
	Tick   int64    `json:"tick"`
	NextID int      `json:"next_id"`
	Pieces []*Piece `json:"pieces"` // ascending ID

	Sessions []*Session `json:"sessions,omitempty"` // Claude sessions the factory knows, oldest first
	Seq      int64      `json:"seq,omitempty"`      // counts intake openings (orders ports by age)
	Shipped  Counts     `json:"shipped"`            // everything ever shipped

	Credits int  `json:"credits"`           // ₵: shipping pays, machines cost
	RP      int  `json:"rp"`                // research points: orders pay
	Economy bool `json:"economy,omitempty"` // credits exist; false in snapshots from before P4

	Recycled int      `json:"recycled,omitempty"` // slag ever recycled
	Docked   int64    `json:"docked,omitempty"`   // items ever taken into docks
	Unlocked []string `json:"research,omitempty"` // research bought, in order

	Orders    []*Order `json:"orders,omitempty"`     // offered, oldest first
	NextOrder int      `json:"next_order,omitempty"` // last order id given
	Rand      uint64   `json:"rand,omitempty"`       // order generator state

	cells []int          // y*W+x → piece ID, 0 = empty
	byID  map[int]*Piece // ID → piece
	order []*Piece       // update order, nil = recompute

	freePower bool // tests: every machine counts as powered
}

// New returns an empty floor of the starting size.
func New() *World {
	w := &World{W: StartW, H: StartH, NextID: 1, Credits: StartCredits, Economy: true}
	w.reindex()
	w.fillOrders()
	return w
}

// Decode reads a World from JSON (a layout or a snapshot) and checks it.
// A layout may leave out w, h, next_id and piece ids.
func Decode(data []byte) (*World, error) {
	w := &World{}
	if err := json.Unmarshal(data, w); err != nil {
		return nil, err
	}
	if w.W == 0 && w.H == 0 {
		w.W, w.H = StartW, StartH
	}
	if !w.Economy { // a layout or a snapshot from before credits: pieces already there stay free
		w.Credits, w.Economy = StartCredits, true
	}
	if w.Credits < 0 || w.RP < 0 || w.NextOrder < 0 || w.Recycled < 0 || w.Docked < 0 {
		return nil, fmt.Errorf("%w: negative credits, rp or counter", ErrBadState)
	}
	seenNode := map[string]bool{}
	for _, id := range w.Unlocked {
		if _, ok := node(id); !ok || seenNode[id] {
			return nil, fmt.Errorf("%w: unknown or repeated research %q", ErrBadState, id)
		}
		seenNode[id] = true
	}
	orderIDs := map[int]bool{}
	for _, o := range w.Orders {
		if err := o.check(); err != nil {
			return nil, err
		}
		if orderIDs[o.ID] {
			return nil, fmt.Errorf("%w: repeated order id %d", ErrBadState, o.ID)
		}
		orderIDs[o.ID] = true
		if o.ID > w.NextOrder {
			return nil, fmt.Errorf("%w: order id past next_order", ErrBadState)
		}
	}
	if w.W <= 0 || w.H <= 0 || w.W > MaxSize || w.H > MaxSize {
		return nil, fmt.Errorf("bad floor size %dx%d", w.W, w.H)
	}
	maxID := 0
	for _, p := range w.Pieces {
		if p == nil || p.ID < 0 {
			return nil, fmt.Errorf("%w: null piece or negative id", ErrBadPiece)
		}
		maxID = max(maxID, p.ID)
	}
	for _, p := range w.Pieces { // layouts: number pieces without an id in file order
		if p.ID == 0 {
			maxID++
			p.ID = maxID
		}
	}
	w.NextID = max(w.NextID, maxID+1)
	sort.SliceStable(w.Pieces, func(i, j int) bool { return w.Pieces[i].ID < w.Pieces[j].ID })
	if err := w.reindex(); err != nil {
		return nil, err
	}
	w.fillOrders()
	return w, nil
}

// Encode writes the World as JSON.
func (w *World) Encode() ([]byte, error) { return json.Marshal(w) }

// reindex rebuilds cells and byID, checking every piece.
func (w *World) reindex() error {
	w.cells = make([]int, w.W*w.H)
	w.byID = make(map[int]*Piece, len(w.Pieces))
	w.order = nil
	seen := map[string]bool{}
	for _, s := range w.Sessions {
		if s == nil || s.ID == "" || seen[s.ID] {
			return fmt.Errorf("%w: missing or duplicate session", ErrBadState)
		}
		seen[s.ID] = true
		for _, it := range s.Queue {
			if it == None {
				return fmt.Errorf("%w: empty item in session %s's queue", ErrBadState, s.ID)
			}
		}
	}
	for _, p := range w.Pieces {
		if _, dup := w.byID[p.ID]; dup {
			return fmt.Errorf("%w: duplicate id %d", ErrBadPiece, p.ID)
		}
		if err := w.check(p, 0); err != nil {
			return fmt.Errorf("piece %d (%s at %d,%d): %w", p.ID, p.Kind, p.X, p.Y, err)
		}
		if err := p.checkState(); err != nil {
			return fmt.Errorf("piece %d (%s at %d,%d): %w", p.ID, p.Kind, p.X, p.Y, err)
		}
		w.byID[p.ID] = p
		w.mark(p, p.ID)
	}
	return nil
}

// check says whether p fits, ignoring the piece with id skip (0 = none).
func (w *World) check(p *Piece, skip int) error {
	if p.Kind == 0 || p.Kind >= numKinds || p.Dir > W {
		return ErrBadPiece
	}
	switch p.Kind {
	case Assembler:
		if _, ok := assemblerRecipe(p.Recipe); !ok {
			return fmt.Errorf("%w: unknown recipe %q", ErrBadPiece, p.Recipe)
		}
	case Intake:
		if p.Session == "" {
			return fmt.Errorf("%w: intake without session", ErrBadPiece)
		}
	default:
		if p.Recipe != "" || p.Session != "" {
			return fmt.Errorf("%w: %s takes no recipe or session", ErrBadPiece, p.Kind)
		}
	}
	// The corner first: with X near the largest int, X+width wraps and cells() is empty.
	if p.X < 0 || p.Y < 0 || p.X >= w.W || p.Y >= w.H {
		return ErrOutOfBounds
	}
	for _, c := range p.cells() {
		if c[0] < 0 || c[1] < 0 || c[0] >= w.W || c[1] >= w.H {
			return ErrOutOfBounds
		}
		if c[0] == 0 && p.Kind != Intake {
			return ErrReserved
		}
		if id := w.cells[c[1]*w.W+c[0]]; id != 0 && id != skip {
			return ErrOverlap
		}
	}
	return nil
}

func (w *World) mark(p *Piece, id int) {
	for _, c := range p.cells() {
		w.cells[c[1]*w.W+c[0]] = id
	}
}

// At returns the piece covering cell (x, y), or nil.
func (w *World) At(x, y int) *Piece {
	if x < 0 || y < 0 || x >= w.W || y >= w.H {
		return nil
	}
	return w.byID[w.cells[y*w.W+x]]
}

// Piece returns the piece with the given id, or nil.
func (w *World) Piece(id int) *Piece { return w.byID[id] }

// Place puts a new piece on the floor and returns its id. recipe is for assemblers only.
func (w *World) Place(k Kind, x, y int, d Dir, recipe string) (int, error) {
	if k == Intake {
		return 0, fmt.Errorf("%w: intakes are placed by the game", ErrBadPiece)
	}
	if k == Assembler && !w.recipeUnlocked(recipe) {
		return 0, ErrLocked
	}
	if k > 0 && k < numKinds && Costs[k] > w.Credits {
		return 0, ErrNoCredits
	}
	id, err := w.add(&Piece{Kind: k, X: x, Y: y, Dir: d, Recipe: recipe, Paid: Costs[k]})
	if err == nil {
		w.Credits -= Costs[k]
	}
	return id, err
}

func (w *World) add(p *Piece) (int, error) {
	if err := w.check(p, 0); err != nil {
		return 0, err
	}
	p.ID = w.NextID
	w.NextID++
	w.Pieces = append(w.Pieces, p) // NextID only grows: order stays ascending
	w.byID[p.ID] = p
	w.mark(p, p.ID)
	w.order = nil
	return p.ID, nil
}

// Rotate turns a piece clockwise in place (top-left cell kept). It fails if the turned
// footprint doesn't fit.
func (w *World) Rotate(id int) error {
	p := w.byID[id]
	if p == nil {
		return ErrNoPiece
	}
	if p.Kind == Intake {
		return fmt.Errorf("%w: intakes can't be turned", ErrBadPiece)
	}
	turned := *p
	turned.Dir = p.Dir.Right()
	if err := w.check(&turned, id); err != nil {
		return err
	}
	w.mark(p, 0)
	p.Dir = turned.Dir
	w.mark(p, id)
	w.order = nil
	return nil
}

// Move puts a piece with its top-left at (x, y), same facing, keeping its state (items,
// machine, stock). It fails like Place and leaves the world unchanged then.
func (w *World) Move(id, x, y int) error {
	p := w.byID[id]
	if p == nil {
		return ErrNoPiece
	}
	if p.Kind == Intake {
		return fmt.Errorf("%w: intakes can't be moved", ErrBadPiece)
	}
	moved := *p
	moved.X, moved.Y = x, y
	if err := w.check(&moved, id); err != nil {
		return err
	}
	w.mark(p, 0)
	p.X, p.Y = x, y
	w.mark(p, id)
	w.order = nil
	return nil
}

// SetRecipe switches an assembler to another recipe (same recipe: nothing happens).
// The machine stays valid by dropping what the new recipe can't use: a running job
// of the old recipe is lost with the inputs it took, and buffered inputs the new
// recipe doesn't use go; those it does use are kept up to two batches. Finished
// goods in the output buffer still leave.
func (w *World) SetRecipe(id int, recipe string) error {
	p := w.byID[id]
	if p == nil {
		return ErrNoPiece
	}
	if p.Kind != Assembler {
		return fmt.Errorf("%w: only assemblers have a recipe", ErrBadPiece)
	}
	r, ok := assemblerRecipe(recipe)
	if !ok {
		return fmt.Errorf("%w: unknown recipe %q", ErrBadPiece, recipe)
	}
	if p.Recipe == recipe {
		return nil
	}
	if !w.recipeUnlocked(recipe) {
		return ErrLocked
	}
	p.Recipe = recipe
	if m := p.M; m != nil {
		m.Job, m.Left = "", 0
		for it, n := range m.In {
			m.In[it] = min(n, 2*r.In[it])
		}
		if m.In.Total() == 0 && m.Out.Total() == 0 {
			p.M = nil
		}
	}
	return nil
}

// Remove takes a piece off the floor, with any items on it.
func (w *World) Remove(id int) error {
	p := w.byID[id]
	if p == nil {
		return ErrNoPiece
	}
	if p.Kind == Intake {
		return fmt.Errorf("%w: intakes are removed by the game", ErrBadPiece)
	}
	w.remove(p)
	w.Credits += p.Paid // pieces from before credits were free and refund nothing
	return nil
}

func (w *World) remove(p *Piece) {
	w.mark(p, 0)
	delete(w.byID, p.ID)
	for i, q := range w.Pieces {
		if q == p {
			w.Pieces = append(w.Pieces[:i], w.Pieces[i+1:]...)
			break
		}
	}
	w.order = nil
}

// checkState rejects runtime state a snapshot could carry that the simulation can't
// handle (it would panic or block forever on it).
func (p *Piece) checkState() error {
	bad := func(what string) error { return fmt.Errorf("%w: %s", ErrBadState, what) }
	if p.Next < 0 || p.Paid < 0 {
		return bad("negative next or paid")
	}
	if len(p.Items) > 0 && p.Kind != Conveyor || p.Hold != None && p.Kind != Splitter ||
		p.Slots != nil && p.Kind != Merger || p.M != nil && p.Kind != Smelter && p.Kind != Assembler && p.Kind != Recycler ||
		p.Stock != nil && p.Kind != Dock || p.Fuel != nil && p.Kind != Boiler ||
		p.Store != nil && p.Kind != Storage || p.Filter != nil && p.Kind != Splitter ||
		p.Stuck != 0 && p.Kind != Conveyor {
		return bad("state for another kind of piece")
	}
	last := TileLen + BeltSpacing
	for _, b := range p.Items {
		if b.Item == None || b.Pos < 0 || b.Pos > TileLen || b.Pos > last-BeltSpacing {
			return bad("belt item out of place")
		}
		last = b.Pos
	}
	if p.Slots != nil && len(p.Slots) != 3 {
		return bad("merger needs 3 slots")
	}
	if m := p.M; m != nil {
		if m.Next < 0 || m.NextOut < 0 || m.Left < 0 || m.Slow < 0 || m.Scrap < 0 || negative(m.In) || negative(m.Out) {
			return bad("negative machine state")
		}
		known := m.Job == ""
		for _, r := range p.recipes() {
			known = known || r.Name == m.Job
		}
		if !known {
			return bad("unknown job " + m.Job)
		}
	}
	if p.Stock != nil && negative(*p.Stock) {
		return bad("negative dock stock")
	}
	if p.Filter != nil && len(p.Filter) != 3 || p.Stuck < 0 || p.Stuck > OverflowTicks {
		return bad("bad filter or stuck count")
	}
	if len(p.Store) > StorageMax {
		return bad("storage over its size")
	}
	for _, it := range p.Store {
		if it == None {
			return bad("empty item in storage")
		}
	}
	if f := p.Fuel; f != nil && (f.Coal < 0 || f.Coal > BoilerCoalMax || f.Burn < 0 || f.Burn > BoilerBurnTicks) {
		return bad("boiler fuel out of range")
	}
	return nil
}

func negative(c Counts) bool {
	for _, n := range c {
		if n < 0 {
			return true
		}
	}
	return false
}

// Contents counts the items on the floor (belts, splitter holds, merger slots, machine
// buffers) and the goods waiting in docks. Items still queued at a port are not
// counted (they are in each Session's Queue).
func (w *World) Contents() (floor, dock Counts) {
	for _, p := range w.Pieces {
		for _, b := range p.Items {
			floor[b.Item]++
		}
		floor[p.Hold]++
		for _, it := range p.Slots {
			floor[it]++
		}
		if p.M != nil {
			floor.Add(p.M.In)
			floor.Add(p.M.Out)
		}
		if p.Stock != nil {
			dock.Add(*p.Stock)
		}
		if p.Fuel != nil {
			floor[Coal] += p.Fuel.Coal
		}
		for _, it := range p.Store {
			floor[it]++
		}
	}
	floor[None] = 0
	return floor, dock
}
