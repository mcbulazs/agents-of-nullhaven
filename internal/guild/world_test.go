package guild

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
)

type worldFixture struct {
	Seed  uint32 `json:"seed"`
	First [2]int `json:"first"`
	Steps []struct {
		Target string  `json:"target"`
		Took   string  `json:"took"`
		Fresh  [][]any `json:"fresh"`
	} `json:"steps"`
	Chunks []Chunk `json:"chunks"`
	Seen   [][]any `json:"seen"`
}

func loadWorlds(t *testing.T) []worldFixture {
	t.Helper()
	b, err := os.ReadFile("testdata/world.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx []worldFixture
	if err := json.Unmarshal(b, &fx); err != nil {
		t.Fatal(err)
	}
	return fx
}

// play makes the same choices the JS fixture made.
func play(t *testing.T, fx worldFixture) (*World, *Realm, []*Chunk) {
	w := NewWorld(fx.Seed, DefaultWorld, nil)
	var order []*Chunk
	seenChunk := map[*Chunk]bool{}
	track := func() {
		// the chunks made so far, in the order they were made, by their first place's id order
		for _, c := range w.made {
			if !seenChunk[c] {
				seenChunk[c] = true
				order = append(order, c)
			}
		}
	}
	r := NewRealm(w, 450, 2, nil)
	for i, st := range fx.Steps {
		var target *Place
		if i%7 == 3 {
			for _, id := range r.SeenIDs() {
				n := w.Place(id)
				if !r.Held[id] && (target == nil || math.Hypot(n.X, n.Y) > math.Hypot(target.X, target.Y)) {
					target = n
				}
			}
		}
		var n *Place
		if target != nil {
			n = r.Toward(target)
		}
		if n == nil {
			n = r.Nearest()
		}
		tid := ""
		if target != nil {
			tid = target.ID
		}
		if tid != st.Target || n == nil || n.ID != st.Took {
			t.Fatalf("seed %d step %d: aimed %q took %v, JS aimed %q took %q", fx.Seed, i, tid, n, st.Target, st.Took)
		}
		fresh := r.Take(n)
		if len(fresh) != len(st.Fresh) {
			t.Fatalf("seed %d step %d: %d revealed, JS %d", fx.Seed, i, len(fresh), len(st.Fresh))
		}
		for j, f := range fresh {
			if f.ID != st.Fresh[j][0] || math.Abs(f.Steps-st.Fresh[j][1].(float64)) > 1e-3 {
				t.Fatalf("seed %d step %d reveal %d: %v, JS %v", fx.Seed, i, j, f, st.Fresh[j])
			}
		}
	}
	track()
	return w, r, order
}

func TestWorldMatchesJS(t *testing.T) {
	for _, fx := range loadWorlds(t) {
		w, r, order := play(t, fx)
		if w.First != fx.First {
			t.Errorf("seed %d: first stronghold chunk %v, JS %v", fx.Seed, w.First, fx.First)
		}
		if len(order) != len(fx.Chunks) {
			t.Fatalf("seed %d: %d chunks, JS %d", fx.Seed, len(order), len(fx.Chunks))
		}
		for i, want := range fx.Chunks {
			got := order[i]
			if got.CX != want.CX || got.CY != want.CY || len(got.Places) != len(want.Places) {
				t.Fatalf("seed %d chunk %d: %d,%d with %d places, JS %d,%d with %d", fx.Seed, i, got.CX, got.CY, len(got.Places), want.CX, want.CY, len(want.Places))
			}
			for j, p := range want.Places {
				g := got.Places[j]
				if g.ID != p.ID || math.Abs(g.X-p.X) > 1e-3 || math.Abs(g.Y-p.Y) > 1e-3 || g.Type != p.Type || g.Land != p.Land ||
					g.Name != p.Name || g.House != p.House || g.Trait != p.Trait || g.Danger != p.Danger || fmt.Sprint(g.Links) != fmt.Sprint(p.Links) {
					t.Fatalf("seed %d place %s:\n go %+v\n js %+v", fx.Seed, p.ID, *g, *p)
				}
			}
		}
		if len(r.SeenIDs()) != len(fx.Seen) {
			t.Errorf("seed %d: %d seen, JS %d", fx.Seed, len(r.SeenIDs()), len(fx.Seen))
		}
		for i, s := range fx.Seen {
			if id := r.SeenIDs()[i]; id != s[0] || float64(r.seen[id]) != s[1].(float64) {
				t.Errorf("seed %d seen %d: %s %d, JS %v", fx.Seed, i, id, r.seen[id], s)
				break
			}
		}
	}
}

// A world stored after any step and loaded again goes on exactly like one that was never stored.
func TestWorldStored(t *testing.T) {
	fx := loadWorlds(t)[1]
	w, r, _ := play(t, fx)
	raw, err := json.Marshal(w.Chunks())
	if err != nil {
		t.Fatal(err)
	}
	var stored []*Chunk
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	var held []string
	for _, st := range fx.Steps {
		held = append(held, st.Took)
	}
	w2 := NewWorld(fx.Seed, DefaultWorld, stored)
	r2 := NewRealm(w2, 450, 2, held)
	for i := 0; i < 15; i++ {
		a, b := r.Nearest(), r2.Nearest()
		if a == nil || b == nil || a.ID != b.ID {
			t.Fatalf("step %d: %v vs %v", i, a, b)
		}
		r.Take(a)
		r2.Take(b)
	}
	for _, c := range w.Chunks() {
		c2 := w2.GetChunk(c.CX, c.CY)
		if c2 == nil || len(c2.Places) != len(c.Places) {
			t.Fatalf("chunk %d,%d differs", c.CX, c.CY)
		}
		for j := range c.Places {
			if fmt.Sprint(c.Places[j].Links) != fmt.Sprint(c2.Places[j].Links) {
				t.Fatalf("place %s links differ", c.Places[j].ID)
			}
		}
	}
}
