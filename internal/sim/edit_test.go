package sim

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"testing"
)

// valid re-decodes the world, which runs checkState on every piece.
func valid(t *testing.T, w *World) *World {
	t.Helper()
	b, err := w.Encode()
	if err != nil {
		t.Fatal(err)
	}
	w2, err := Decode(b)
	if err != nil {
		t.Fatalf("world no longer decodes: %v\n%s", err, b)
	}
	return w2
}

// assemblerLine is an assembler at (5,3) facing a dock at (7,3).
func assemblerLine(t *testing.T, recipe string) (*World, *Piece, *Piece) {
	t.Helper()
	w := newPowered()
	id, err := w.Place(Assembler, 5, 3, E, recipe)
	if err != nil {
		t.Fatal(err)
	}
	did, err := w.Place(Dock, 7, 3, E, "")
	if err != nil {
		t.Fatal(err)
	}
	return w, w.Piece(id), w.Piece(did)
}

func TestSetRecipe(t *testing.T) {
	w, a, dock := assemblerLine(t, "gear")
	for i := 0; i < 3; i++ {
		w.machineAccept(a, IronPlate)
	}
	if w.machineAccept(a, CopperWire) {
		t.Fatal("gear took wire")
	}
	steps(w, 3) // a gear job is running, one plate left
	if a.M.Job != "gear" || a.M.In[IronPlate] != 1 {
		t.Fatalf("setup: %+v", a.M)
	}

	if err := w.SetRecipe(a.ID, "gear"); err != nil || a.M.Job != "gear" {
		t.Fatalf("same recipe should do nothing: %v %+v", err, a.M)
	}
	if err := w.SetRecipe(a.ID, "circuit"); err != nil {
		t.Fatal(err)
	}
	if a.Recipe != "circuit" || a.M.Job != "" || a.M.In[IronPlate] != 1 {
		t.Fatalf("after switch: %q %+v", a.Recipe, a.M)
	}
	valid(t, w)
	w.machineAccept(a, CopperWire)
	w.machineAccept(a, CopperWire)
	steps(w, 100)
	if dock.Stock == nil || dock.Stock[Circuit] != 1 {
		t.Fatalf("circuit not made: %+v", dock.Stock)
	}

	// Back to gear mid-job: wire is dropped, the job is lost, the machine still works.
	w.machineAccept(a, IronPlate)
	w.machineAccept(a, CopperWire)
	w.machineAccept(a, CopperWire)
	steps(w, 3)
	if a.M == nil || a.M.Job != "circuit" {
		t.Fatalf("circuit job should be running: %+v", a.M)
	}
	if err := w.SetRecipe(a.ID, "gear"); err != nil {
		t.Fatal(err)
	}
	valid(t, w)
	if a.M != nil {
		t.Fatalf("empty machine should be dropped: %+v", a.M)
	}
	w.machineAccept(a, IronPlate)
	w.machineAccept(a, IronPlate)
	steps(w, 100)
	if dock.Stock[Gear] != 1 {
		t.Fatalf("gear not made: %+v", dock.Stock)
	}
}

func TestSetRecipeCapsInputs(t *testing.T) {
	w, a, _ := assemblerLine(t, "circuit")
	a.M = &Machine{}
	a.M.In[IronPlate], a.M.In[CopperWire] = 2, 4
	if err := w.SetRecipe(a.ID, "gear"); err != nil {
		t.Fatal(err)
	}
	if a.M.In[IronPlate] != 2 || a.M.In[CopperWire] != 0 {
		t.Fatalf("in = %v", a.M.In)
	}
	valid(t, w)
}

func TestSetRecipeFails(t *testing.T) {
	w := New()
	sid, _ := w.Place(Smelter, 3, 3, N, "")
	aid, _ := w.Place(Assembler, 6, 3, N, "gear")
	w.SetOpen([]string{"A"})
	cases := []struct {
		name   string
		id     int
		recipe string
		want   error
	}{
		{"smelter", sid, "gear", ErrBadPiece},
		{"unknown recipe", aid, "rocket", ErrBadPiece},
		{"empty recipe", aid, "", ErrBadPiece},
		{"missing", 99, "gear", ErrNoPiece},
		{"intake", w.port("A").ID, "gear", ErrBadPiece},
	}
	for _, c := range cases {
		if err := w.SetRecipe(c.id, c.recipe); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
	if w.Piece(aid).Recipe != "gear" {
		t.Fatal("failed SetRecipe changed the recipe")
	}
}

func TestMoveKeepsState(t *testing.T) {
	w := newPowered()
	bid, _ := w.Place(Conveyor, 3, 3, E, "")
	w.Place(Conveyor, 4, 3, E, "")
	w.Place(Conveyor, 5, 3, E, "")
	aid, _ := w.Place(Assembler, 8, 5, N, "gear")
	b, a := w.Piece(bid), w.Piece(aid)
	b.Items = []BeltItem{{Item: Coal, Pos: 600}}
	w.machineAccept(a, IronPlate)
	w.machineAccept(a, IronPlate)
	w.Step()
	job, belt := *a.M, b.Items[0]

	if err := w.Move(bid, 3, 7); err != nil {
		t.Fatal(err)
	}
	if err := w.Move(aid, 9, 8); err != nil {
		t.Fatal(err)
	}
	if b.X != 3 || b.Y != 7 || len(b.Items) != 1 || b.Items[0] != belt || w.At(3, 3) != nil || w.At(3, 7) != b {
		t.Fatalf("belt after move: %+v", b)
	}
	if a.X != 9 || a.Y != 8 || *a.M != job || w.At(8, 5) != nil || w.At(10, 9) != a || a.Dir != N {
		t.Fatalf("assembler after move: %+v", a)
	}
	valid(t, w)
	steps(w, 50) // moved machine still runs (output has nowhere to go but it finishes)
	if a.M.Out[Gear] != 1 {
		t.Fatalf("moved machine did not finish: %+v", a.M)
	}
}

func TestMoveOntoOwnCells(t *testing.T) {
	w := New()
	id, _ := w.Place(Smelter, 4, 4, N, "")
	if err := w.Move(id, 5, 4); err != nil { // overlaps its old cells
		t.Fatal(err)
	}
	if err := w.Move(id, 5, 4); err != nil { // same place
		t.Fatal(err)
	}
	if w.At(4, 4) != nil || w.At(6, 5) != w.Piece(id) {
		t.Fatal("cells not updated")
	}
}

func TestMoveFails(t *testing.T) {
	w := New()
	sid, _ := w.Place(Smelter, 4, 4, N, "")
	w.Place(Conveyor, 8, 8, N, "")
	w.SetOpen([]string{"A"})
	port := w.port("A")
	before, _ := w.Encode()
	cases := []struct {
		name string
		id   int
		x, y int
		want error
	}{
		{"overlap", sid, 7, 7, ErrOverlap},
		{"column 0", sid, 0, 4, ErrReserved},
		{"off right", sid, 15, 4, ErrOutOfBounds},
		{"off bottom", sid, 4, 11, ErrOutOfBounds},
		{"negative", sid, -1, 4, ErrOutOfBounds},
		{"huge x wraps the footprint", sid, math.MaxInt, 4, ErrOutOfBounds},
		{"huge y", sid, 4, math.MaxInt, ErrOutOfBounds},
		{"intake", port.ID, 3, 3, ErrBadPiece},
		{"missing", 99, 3, 3, ErrNoPiece},
	}
	for _, c := range cases {
		if err := w.Move(c.id, c.x, c.y); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
	if after, _ := w.Encode(); !bytes.Equal(before, after) {
		t.Fatalf("failed moves changed the world:\n%s\n%s", before, after)
	}
	if w.At(4, 4) == nil || w.At(8, 8) == nil {
		t.Fatal("index changed")
	}
}

func TestPlaceHugeCoordinates(t *testing.T) {
	w := New()
	for _, k := range []Kind{Conveyor, Smelter} {
		for _, xy := range [][2]int{{math.MaxInt, 3}, {math.MaxInt - 1, 3}, {3, math.MaxInt}, {math.MinInt, 3}} {
			if _, err := w.Place(k, xy[0], xy[1], N, ""); !errors.Is(err, ErrOutOfBounds) {
				t.Errorf("%v at %v: err = %v", k, xy, err)
			}
		}
	}
	if len(w.Pieces) != 0 {
		t.Fatalf("%d pieces", len(w.Pieces))
	}
}

// Recycler, boiler and storage are 2×2. Fed coal, each backs up its belt: the recycler
// refuses it, the boiler and storage once full.
func TestTwoByTwoKinds(t *testing.T) {
	for _, k := range []Kind{Recycler, Boiler, Storage} {
		t.Run(k.String(), func(t *testing.T) {
			w := New()
			id, err := w.Place(k, 6, 0, N, "")
			if err != nil {
				t.Fatal(err)
			}
			if p := w.Piece(id); w.At(7, 1) != p {
				t.Fatal("not 2x2")
			}
			if _, err := w.Place(k, 7, 1, N, ""); !errors.Is(err, ErrOverlap) {
				t.Fatalf("overlap: %v", err)
			}
			if _, err := w.Place(k, 1, 1, N, "gear"); !errors.Is(err, ErrBadPiece) {
				t.Fatalf("recipe: %v", err)
			}
			for i := 0; i < 4; i++ { // turning keeps it 2x2
				if err := w.Rotate(id); err != nil {
					t.Fatal(err)
				}
			}
			// a belt line pointing into it, and a feeding intake
			w.SetOpen([]string{"A"})
			for i := 0; i < StorageMax+30; i++ {
				w.Enqueue("A", Coal)
			}
			for x := 1; x <= 5; x++ { // the intake's belt runs into the piece
				w.Place(Conveyor, x, 0, E, "")
			}
			w.Move(id, 6, 2)
			w.Move(id, 6, 0)
			steps(w, 5*(StorageMax+30))
			p := w.Piece(id)
			if p.M != nil || p.Stock != nil || len(p.Items) != 0 || p.Hold != None {
				t.Fatalf("piece has state for another kind: %+v", p)
			}
			if len(w.At(5, 0).Items) == 0 {
				t.Fatal("belt into it should back up with items")
			}
			valid(t, w)
			if err := w.Remove(id); err != nil || w.At(6, 0) != nil {
				t.Fatalf("remove: %v", err)
			}
			steps(w, 20)
		})
	}
}

func TestNewKindsRoundTrip(t *testing.T) {
	w := New()
	w.Place(Recycler, 3, 3, N, "")
	w.Place(Boiler, 6, 3, E, "")
	w.Place(Storage, 9, 3, S, "")
	w.SetOpen([]string{"A"})
	w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Edit", OK: true, At: 1000})
	enc, _ := w.Encode()
	w2, err := Decode(enc)
	if err != nil {
		t.Fatal(err)
	}
	enc2, _ := w2.Encode()
	if !bytes.Equal(enc, enc2) {
		t.Fatalf("round trip differs:\n%s\n%s", enc, enc2)
	}
	if w2.At(10, 4).Kind != Storage || w2.Session("A").Turn[IronOre] != 2 {
		t.Fatal("kind or turn lost")
	}
	if Intake != 7 || Recycler != 8 {
		t.Fatal("kind numbers moved")
	}
}

func TestApplyResults(t *testing.T) {
	w := New()
	w.SetOpen([]string{"A"})
	if g := w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Bash", OK: true, At: 0}); g.Item != Coal || g.N != PerEvent || g.Ship {
		t.Errorf("tool ok: %+v", g)
	}
	if g := w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Edit", OK: false, At: 1}); g.Item != Slag || g.N != PerEvent {
		t.Errorf("tool failed: %+v", g)
	}
	// rate limit: past HalfRate events in a minute gives nothing
	for i := 0; i < HalfRate; i++ {
		w.Apply(Event{Session: "B", Hook: HookPostToolUse, Tool: "Read", OK: true, At: int64(i)})
	}
	if g := w.Apply(Event{Session: "B", Hook: HookPostToolUse, Tool: "Read", OK: true, At: 500}); g.N != 0 || g.Item != CopperOre {
		t.Errorf("rate limited: %+v", g)
	}
	// a full queue also gives nothing
	if g := w.Apply(Event{Session: "A", Hook: HookUserPromptSubmit}); !reflect.DeepEqual(g, Gave{}) {
		t.Errorf("prompt: %+v", g)
	}

	dock, _ := w.Place(Dock, 5, 5, N, "")
	w.Piece(dock).Stock = &Counts{}
	w.Piece(dock).Stock[Gear] = 3
	if g := w.Apply(Event{Session: "A", Hook: HookStop, Stale: true}); g.Ship || w.Piece(dock).Stock[Gear] != 3 {
		t.Errorf("stale stop: %+v", g)
	}
	g := w.Apply(Event{Session: "A", Hook: HookStop})
	if !g.Ship || g.Shipped[Gear] != 3 || w.Shipped[Gear] != 3 {
		t.Errorf("stop: %+v", g)
	}
	if g := w.Apply(Event{Session: "A", Hook: HookStop}); !g.Ship || g.Shipped.Total() != 0 {
		t.Errorf("empty stop: %+v", g)
	}
}

func TestTurnTally(t *testing.T) {
	w := New()
	w.SetOpen([]string{"A", "B"})
	tool := func(s, name string, at int64) {
		w.Apply(Event{Session: s, Hook: HookPostToolUse, Tool: name, OK: true, At: at})
	}
	tool("A", "Edit", 0)
	tool("A", "Bash", 1)
	tool("A", "Edit", 2)
	tool("B", "Read", 3)
	a, b := w.Session("A"), w.Session("B")
	if a.Turn[IronOre] != 2*PerEvent || a.Turn[Coal] != PerEvent || a.Turn.Total() != 3*PerEvent || b.Turn[CopperOre] != PerEvent {
		t.Fatalf("turn A %v, B %v", a.Turn, b.Turn)
	}
	w.SetOpen([]string{"A", "B"}) // still open: no reset
	if a.Turn.Total() != 3*PerEvent {
		t.Fatal("reset while open")
	}
	w.SetOpen([]string{"B"}) // A closes: tally stays for the report
	if a.Turn.Total() != 3*PerEvent {
		t.Fatal("reset on close")
	}
	w.SetOpen([]string{"A", "B"}) // A reopens
	if a.Turn.Total() != 0 || b.Turn[CopperOre] != PerEvent {
		t.Fatalf("after reopen: A %v, B %v", a.Turn, b.Turn)
	}
}

// p2Snapshot is what the P2 encoder wrote: no turn tally, no new kinds.
const p2Snapshot = `{"w":16,"h":12,"tick":120,"next_id":6,"pieces":[
{"id":1,"kind":"intake","x":0,"y":2,"dir":"E","session":"A"},
{"id":2,"kind":"conveyor","x":1,"y":2,"dir":"E","items":[{"item":"iron_ore","pos":500,"in":118}]},
{"id":3,"kind":"conveyor","x":2,"y":2,"dir":"E"},
{"id":4,"kind":"smelter","x":3,"y":2,"dir":"E","machine":{"in":{"iron_ore":1},"out":{},"job":"iron_plate","left":5}},
{"id":5,"kind":"dock","x":5,"y":2,"dir":"E","stock":{"gear":1}}],
"sessions":[{"id":"A","open":true,"opened":1,"queue":["iron_ore","coal"],"recent":[100000],"carry":1}],
"seq":1,"shipped":{"gear":2}}`

func TestDecodeP2Snapshot(t *testing.T) {
	w, err := Decode([]byte(p2Snapshot))
	if err != nil {
		t.Fatal(err)
	}
	s := w.Session("A")
	if s == nil || s.Turn.Total() != 0 || len(s.Queue) != 2 {
		t.Fatalf("session = %+v", s)
	}
	steps(w, 400)
	if w.At(5, 2).Stock == nil || w.At(5, 2).Stock[IronPlate] == 0 {
		t.Fatalf("snapshot did not keep running: %+v", w.At(5, 2).Stock)
	}
	valid(t, w)
	w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Edit", OK: true, At: 130000})
	if w.Session("A").Turn[IronOre] != PerEvent {
		t.Fatal("tally did not start")
	}
}

// The runner applies a step's events before SetOpen opens the port, so the first
// events of a turn must survive the reset.
func TestTurnTallyKeepsEventsOfTheOpeningStep(t *testing.T) {
	w := New()
	w.Apply(Event{Session: "A", Hook: HookUserPromptSubmit})
	w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Edit", OK: true, At: 0})
	w.SetOpen([]string{"A"})
	a := w.Session("A")
	if a.Turn[IronOre] != PerEvent {
		t.Fatalf("first event lost from the tally: %v", a.Turn)
	}
	w.SetOpen([]string{"A"}) // next step: nothing new
	w.SetOpen(nil)           // turn ends
	w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Bash", OK: true, At: 10})
	w.SetOpen([]string{"A"}) // next turn opens in the same step as its first event
	if a.Turn[IronOre] != 0 || a.Turn[Coal] != PerEvent {
		t.Fatalf("second turn: %v", a.Turn)
	}
}

func TestEnqueueFullQueue(t *testing.T) {
	w := New()
	w.SetOpen([]string{"A"})
	for i := 0; i < IntakeQueueMax-1; i++ {
		w.Enqueue("A", Coal)
	}
	if g := w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Bash", OK: true, At: 0}); g.N != 1 {
		t.Fatalf("one slot left: %+v", g)
	}
	if g := w.Apply(Event{Session: "A", Hook: HookPostToolUse, Tool: "Bash", OK: true, At: 1}); g.N != 0 || g.Item != Coal {
		t.Fatalf("full: %+v", g)
	}
	if got := w.Session("A").Turn[Coal]; got != IntakeQueueMax {
		t.Fatalf("tally counted dropped items: %d", got)
	}
}

func TestMoveRelinksBelts(t *testing.T) {
	w := New()
	w.Place(Conveyor, 3, 3, E, "")
	w.Place(Conveyor, 4, 3, E, "")
	mid, _ := w.Place(Conveyor, 4, 6, E, "") // off the line
	dock, _ := w.Place(Dock, 6, 3, E, "")
	steps(w, 5) // primes the update order
	w.Piece(mid).Items = []BeltItem{{Item: Coal, Pos: 500}}
	if err := w.Move(mid, 5, 3); err != nil {
		t.Fatal(err)
	}
	steps(w, 30)
	if s := w.Piece(dock).Stock; s == nil || s[Coal] != 1 {
		t.Fatalf("item did not reach the dock: %+v", s)
	}
}
