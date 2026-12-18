package sim

import (
	"bytes"
	"errors"
	"testing"
)

func TestPlaceBoundsOverlapReserved(t *testing.T) {
	w := New()
	if _, err := w.Place(Smelter, 2, 2, N, ""); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		k    Kind
		x, y int
		d    Dir
		want error
	}{
		{"overlap corner", Conveyor, 3, 3, E, ErrOverlap},
		{"2x2 on column 0", Smelter, 0, 5, N, ErrReserved}, {"overlap 2x2 b", Smelter, 3, 1, N, ErrOverlap},
		{"column 0", Conveyor, 0, 5, E, ErrReserved},
		{"off right", Conveyor, 16, 0, E, ErrOutOfBounds},
		{"dock off bottom", Dock, 5, 10, N, ErrOutOfBounds}, // 2x3 from row 10 needs rows 10..12
		{"dock E fits", Dock, 5, 10, E, nil},                // 3x2 from row 10 fits
		{"negative", Merger, -1, 0, N, ErrOutOfBounds},
	}
	for _, c := range cases {
		_, err := w.Place(c.k, c.x, c.y, c.d, "")
		if !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
	if _, err := w.Place(Assembler, 8, 2, N, "rocket"); !errors.Is(err, ErrBadPiece) {
		t.Errorf("unknown recipe: err = %v", err)
	}
	if _, err := w.Place(Intake, 0, 0, E, ""); !errors.Is(err, ErrBadPiece) {
		t.Errorf("player intake: err = %v", err)
	}
}

func TestRotate(t *testing.T) {
	w := New()
	id, _ := w.Place(Dock, 13, 0, N, "") // 2x3 at columns 13-14
	if err := w.Rotate(id); err != nil { // 3x2 at columns 13-15
		t.Fatal(err)
	}
	if p := w.Piece(id); p.Dir != E || w.At(15, 1) != p || w.At(13, 2) != nil {
		t.Fatalf("after rotate: dir %v, (15,1)=%v, (13,2)=%v", p.Dir, w.At(15, 1), w.At(13, 2))
	}
	if err := w.Rotate(id); err != nil { // back to 2x3, facing S
		t.Fatal(err)
	}
	w.Place(Conveyor, 15, 0, S, "")
	if err := w.Rotate(id); !errors.Is(err, ErrOverlap) { // W would be 3x2 again: hits the belt
		t.Fatalf("blocked rotate: err = %v", err)
	}
	if w.Piece(id).Dir != S {
		t.Fatal("failed rotate changed the piece")
	}
	if err := w.Rotate(999); !errors.Is(err, ErrNoPiece) {
		t.Fatalf("missing piece: err = %v", err)
	}
}

func TestRemove(t *testing.T) {
	w := New()
	id, _ := w.Place(Assembler, 4, 4, N, "gear")
	if err := w.Remove(id); err != nil {
		t.Fatal(err)
	}
	if w.At(5, 5) != nil || w.Piece(id) != nil || len(w.Pieces) != 0 {
		t.Fatal("piece still there")
	}
	if _, err := w.Place(Smelter, 4, 4, N, ""); err != nil {
		t.Fatalf("cell not freed: %v", err)
	}
}

func TestFront(t *testing.T) {
	p := &Piece{Kind: Smelter, X: 4, Y: 4}
	for d, want := range map[Dir][][2]int{
		N: {{4, 3}, {5, 3}},
		E: {{6, 4}, {6, 5}},
		S: {{5, 6}, {4, 6}},
		W: {{3, 5}, {3, 4}},
	} {
		p.Dir = d
		got := p.front()
		if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("%v: front = %v, want %v", d, got, want)
		}
	}
}

func TestLayoutRoundTrip(t *testing.T) {
	layout := []byte(`{"pieces":[
		{"kind":"conveyor","x":1,"y":0,"dir":"E"},
		{"kind":"assembler","x":3,"y":3,"dir":"S","recipe":"circuit"},
		{"id":7,"kind":"dock","x":10,"y":2,"dir":"W"}
	]}`)
	w, err := Decode(layout)
	if err != nil {
		t.Fatal(err)
	}
	if w.W != StartW || w.H != StartH || w.NextID != 10 {
		t.Fatalf("size %dx%d next %d", w.W, w.H, w.NextID)
	}
	if p := w.At(4, 4); p == nil || p.Recipe != "circuit" || p.ID != 9 {
		t.Fatalf("assembler = %+v", p)
	}
	enc, err := w.Encode()
	if err != nil {
		t.Fatal(err)
	}
	w2, err := Decode(enc)
	if err != nil {
		t.Fatal(err)
	}
	enc2, _ := w2.Encode()
	if !bytes.Equal(enc, enc2) {
		t.Fatalf("round trip differs:\n%s\n%s", enc, enc2)
	}

	for name, bad := range map[string]string{
		"overlap":   `{"pieces":[{"kind":"smelter","x":2,"y":2,"dir":"N"},{"kind":"conveyor","x":3,"y":3,"dir":"N"}]}`,
		"kind":      `{"pieces":[{"kind":"rocket","x":2,"y":2,"dir":"N"}]}`,
		"dup id":    `{"pieces":[{"id":1,"kind":"conveyor","x":2,"y":2,"dir":"N"},{"id":1,"kind":"conveyor","x":3,"y":2,"dir":"N"}]}`,
		"no recipe": `{"pieces":[{"kind":"assembler","x":2,"y":2,"dir":"N"}]}`,
	} {
		if _, err := Decode([]byte(bad)); err == nil {
			t.Errorf("%s: decoded without error", name)
		}
	}
}

func TestCountsJSON(t *testing.T) {
	c := Counts{}
	c[Gear], c[IronOre] = 3, 1
	b, _ := c.MarshalJSON()
	if string(b) != `{"gear":3,"iron_ore":1}` {
		t.Fatalf("got %s", b)
	}
	var d Counts
	if err := d.UnmarshalJSON(b); err != nil || d != c {
		t.Fatalf("round trip: %v %v", d, err)
	}
}

func TestDecodeRejectsBadState(t *testing.T) {
	for name, bad := range map[string]string{
		"huge floor":      `{"w":100000,"h":100000}`,
		"short slots":     `{"pieces":[{"kind":"merger","x":2,"y":2,"dir":"E","slots":["iron_ore"]}]}`,
		"negative next":   `{"pieces":[{"kind":"splitter","x":2,"y":2,"dir":"E","next":-1}]}`,
		"machine next":    `{"pieces":[{"kind":"smelter","x":2,"y":2,"dir":"E","machine":{"in":{},"out":{},"next_out":-2}}]}`,
		"unknown job":     `{"pieces":[{"kind":"smelter","x":2,"y":2,"dir":"E","machine":{"in":{},"out":{},"job":"gear","left":3}}]}`,
		"empty belt item": `{"pieces":[{"kind":"conveyor","x":2,"y":2,"dir":"E","items":[{"item":"","pos":0}]}]}`,
		"belt overlap":    `{"pieces":[{"kind":"conveyor","x":2,"y":2,"dir":"E","items":[{"item":"coal","pos":500},{"item":"coal","pos":400}]}]}`,
		"wrong state":     `{"pieces":[{"kind":"conveyor","x":2,"y":2,"dir":"E","hold":"coal"}]}`,
		"empty in queue":  `{"sessions":[{"id":"A","queue":["coal",""]}]}`,
		"dup session":     `{"sessions":[{"id":"A"},{"id":"A"}]}`,
	} {
		if _, err := Decode([]byte(bad)); err == nil {
			t.Errorf("%s: decoded without error", name)
		}
	}
}
