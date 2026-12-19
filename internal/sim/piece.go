package sim

import "fmt"

// Dir is a facing. Pieces face the way their output goes.
type Dir uint8

const (
	N Dir = iota
	E
	S
	W
)

var dirNames = [4]string{"N", "E", "S", "W"}

func (d Dir) String() string { return dirNames[d&3] }

// Right is d turned clockwise, Left counter-clockwise, Back the opposite.
func (d Dir) Right() Dir { return (d + 1) & 3 }
func (d Dir) Left() Dir  { return (d + 3) & 3 }
func (d Dir) Back() Dir  { return (d + 2) & 3 }

// Vec is the grid step one cell in direction d (y grows downwards).
func (d Dir) Vec() (dx, dy int) {
	switch d {
	case N:
		return 0, -1
	case E:
		return 1, 0
	case S:
		return 0, 1
	default:
		return -1, 0
	}
}

func (d Dir) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

func (d *Dir) UnmarshalText(b []byte) error {
	for i, n := range dirNames {
		if n == string(b) {
			*d = Dir(i)
			return nil
		}
	}
	return fmt.Errorf("unknown direction %q", b)
}

// Kind is a type of piece.
type Kind uint8

const (
	Conveyor Kind = iota + 1
	Splitter
	Merger
	Smelter
	Assembler
	Dock
	Intake // placed by the game for a session, never by the player
	Recycler
	Boiler
	Storage
	numKinds
)

var kindNames = [numKinds]string{"", "conveyor", "splitter", "merger", "smelter", "assembler", "dock", "intake",
	"recycler", "boiler", "storage"}

// baseSize is a kind's footprint (width, height) when facing N; E and W swap them.
var baseSize = [numKinds][2]int{{}, {1, 1}, {1, 1}, {1, 1}, {2, 2}, {2, 2}, {2, 3}, {2, 1}, {2, 2}, {2, 2}, {2, 2}}

func (k Kind) String() string {
	if k < numKinds {
		return kindNames[k]
	}
	return fmt.Sprintf("kind(%d)", k)
}

func (k Kind) MarshalText() ([]byte, error) {
	if k == 0 || k >= numKinds {
		return nil, fmt.Errorf("cannot encode kind %d", k)
	}
	return []byte(kindNames[k]), nil
}

func (k *Kind) UnmarshalText(b []byte) error {
	for i := Kind(1); i < numKinds; i++ {
		if kindNames[i] == string(b) {
			*k = i
			return nil
		}
	}
	return fmt.Errorf("unknown piece kind %q", b)
}

// Size is the footprint of kind k facing d.
func Size(k Kind, d Dir) (w, h int) {
	s := baseSize[k]
	if d == E || d == W {
		return s[1], s[0]
	}
	return s[0], s[1]
}

// Piece is one thing on the floor. X, Y is the top-left cell of its footprint.
// The fields after Dir are runtime state; layouts leave them out.
type Piece struct {
	ID      int    `json:"id"`
	Kind    Kind   `json:"kind"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Dir     Dir    `json:"dir"`
	Recipe  string `json:"recipe,omitempty"`  // assembler: which recipe it makes
	Paid    int    `json:"paid,omitempty"`    // ₵ it cost when placed; removing refunds this
	Session string `json:"session,omitempty"` // intake: the session it belongs to

	Items  []BeltItem `json:"items,omitempty"`   // conveyor: front-most first
	Hold   Item       `json:"hold,omitempty"`    // splitter: the item passing through
	Slots  []Item     `json:"slots,omitempty"`   // merger: left, back, right input (nil = all empty)
	Next   int        `json:"next,omitempty"`    // splitter, merger: round-robin position
	M      *Machine   `json:"machine,omitempty"` // smelter, assembler
	Stock  *Counts    `json:"stock,omitempty"`   // dock: goods waiting for the next shipment
	Fuel   *Fuel      `json:"fuel,omitempty"`    // boiler
	Store  []Item     `json:"store,omitempty"`   // storage: oldest first
	Filter []Item     `json:"filter,omitempty"`  // splitter: left, front, right output filter ("" = any)
	Stuck  int        `json:"stuck,omitempty"`   // conveyor: ticks its front item has waited at the edge
}

// BeltItem is an item on a conveyor at Pos (0 = just entered, TileLen = at the front edge).
type BeltItem struct {
	Item Item  `json:"item"`
	Pos  int   `json:"pos"`
	In   int64 `json:"in,omitempty"` // tick it entered: it doesn't move again that tick
}

// Size is the piece's footprint.
func (p *Piece) Size() (w, h int) { return Size(p.Kind, p.Dir) }

// cells lists the cells the piece covers, row by row.
func (p *Piece) cells() [][2]int {
	w, h := p.Size()
	out := make([][2]int, 0, w*h)
	for y := p.Y; y < p.Y+h; y++ {
		for x := p.X; x < p.X+w; x++ {
			out = append(out, [2]int{x, y})
		}
	}
	return out
}

// front lists the cells just past the piece's front edge, left to right as seen
// facing Dir. Belts, splitters and machines hand items into these.
func (p *Piece) front() [][2]int {
	w, h := p.Size()
	var out [][2]int
	switch p.Dir {
	case N:
		for x := p.X; x < p.X+w; x++ {
			out = append(out, [2]int{x, p.Y - 1})
		}
	case E:
		for y := p.Y; y < p.Y+h; y++ {
			out = append(out, [2]int{p.X + w, y})
		}
	case S:
		for x := p.X + w - 1; x >= p.X; x-- {
			out = append(out, [2]int{x, p.Y + h})
		}
	case W:
		for y := p.Y + h - 1; y >= p.Y; y-- {
			out = append(out, [2]int{p.X - 1, y})
		}
	}
	return out
}
