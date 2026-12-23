package guild

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// The buildings' trees (docs/design/guild.md 3.4): the town hall and five houses, a node is one
// point. trees.json is written from the trees test (gen-trees.mjs); the server only reads it.

//go:embed trees.json
var treesJSON []byte

// Node is one point in a tree. Kind: r root (free), s small, n notable, k keystone, u unlock
// (opens a house; its root then comes free), x a relic's socket.
type Node struct {
	ID    string             `json:"id"`
	Tree  string             `json:"tree"`
	Kind  string             `json:"kind"`
	Name  string             `json:"name"`
	FX    map[string]float64 `json:"fx"` // numbers the fight reads
	X     float64            `json:"x"`
	Y     float64            `json:"y"`
	Orbit any                `json:"orbit"`
	Ring  int                `json:"ring"`  // 0-3; opens with the building's level (growth.go)
	Links []string           `json:"links"` // both ways
	Relic string             `json:"relic"` // the relic this socket holds (kind x)
}

// Relic is what a stronghold gives: a node of its own, set into one of its sockets for a point.
type Relic struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// Tree is one building.
type Tree struct {
	Name   string `json:"name"`
	Text   string `json:"text"`
	Unlock string `json:"unlock"` // the town hall's node that opens it ("" for the hall)
}

// Trees is everything trees.json holds.
type Trees struct {
	FX     map[string]string `json:"fx"`
	Order  []string          `json:"order"`
	Trees  map[string]Tree   `json:"trees"`
	Nodes  []Node            `json:"nodes"`
	Relics map[string]Relic  `json:"relics"`

	byID    map[string]*Node
	unlocks map[string]string // unlock node → the house's root
}

// TheTrees are the game's trees.
var TheTrees = func() *Trees {
	var t Trees
	if err := json.Unmarshal(treesJSON, &t); err != nil {
		panic(err)
	}
	t.byID = map[string]*Node{}
	for i := range t.Nodes {
		t.byID[t.Nodes[i].ID] = &t.Nodes[i]
	}
	t.unlocks = map[string]string{}
	for _, n := range t.Nodes {
		if n.Kind == "r" && n.Tree != "hall" {
			t.unlocks[t.Trees[n.Tree].Unlock] = n.ID
		}
	}
	return &t
}()

// Node returns a node by id, or nil.
func (t *Trees) Node(id string) *Node { return t.byID[id] }

// Held is every node a build holds: the taken ones, the hall, and the root of every house opened.
func (t *Trees) Held(taken []string) map[string]bool {
	h := map[string]bool{"hall": true}
	for _, id := range taken {
		h[id] = true
	}
	for u, r := range t.unlocks {
		if h[u] {
			h[r] = true
		}
	}
	return h
}

// Frontier is what can be taken next, sorted, relics aside.
func (t *Trees) Frontier(taken []string) []string {
	h, out := t.Held(taken), map[string]bool{}
	for id := range h {
		for _, l := range t.byID[id].Links {
			if !h[l] && t.byID[l].Kind != "r" && t.byID[l].Relic == "" {
				out[l] = true
			}
		}
	}
	return sortedKeys(out)
}

// connected: everything held hangs together from the hall.
func (t *Trees) connected(h map[string]bool) bool {
	seen, q := map[string]bool{"hall": true}, []string{"hall"}
	for len(q) > 0 {
		id := q[len(q)-1]
		q = q[:len(q)-1]
		for _, l := range t.byID[id].Links {
			if h[l] && !seen[l] {
				seen[l] = true
				q = append(q, l)
			}
		}
	}
	return len(seen) == len(h)
}

// CanRefund: a node can be given back only if everything else stays connected to the hall.
func (t *Trees) CanRefund(taken []string, id string) bool {
	rest := slices.DeleteFunc(slices.Clone(taken), func(x string) bool { return x == id })
	return t.connected(t.Held(rest))
}

// Valid: every node exists, none is a root or taken twice, a relic sits in one socket at most, and the build hangs
// together.
func (t *Trees) Valid(taken []string) bool {
	seen := map[string]bool{}
	for _, id := range taken {
		n := t.byID[id]
		if n == nil || n.Kind == "r" || seen[id] {
			return false
		}
		seen[id] = true
		if n.Relic != "" {
			if seen["relic "+n.Relic] {
				return false
			}
			seen["relic "+n.Relic] = true
		}
	}
	return t.connected(t.Held(taken))
}

// Stats adds up the effects of everything held.
func (t *Trees) Stats(taken []string) Stats {
	s := Stats{}
	for id := range t.Held(taken) {
		for k, v := range t.byID[id].FX {
			s[k] += v
		}
	}
	return s
}

func sortedKeys[M ~map[string]V, V any](m M) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
