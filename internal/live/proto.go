package live

import (
	"encoding/json"
	"log/slog"

	"github.com/mcbulazs/agents-of-nullhaven/internal/factory"
	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
)

// Server to client.

type helloMsg struct {
	Type     string            `json:"type"`
	Tick     int64             `json:"tick"`
	Running  bool              `json:"running"`
	Pieces   []json.RawMessage `json:"pieces"`
	Sessions []sessionMsg      `json:"sessions"`
	Counts   sim.Counts        `json:"counts"`
	gameMsg
	Catalog catalog             `json:"catalog"`
	Feed    []factory.FeedEntry `json:"feed"`
}

// gameMsg is the game state hello and diff carry besides the floor.
type gameMsg struct {
	W          int          `json:"w"`
	H          int          `json:"h"`
	Credits    int          `json:"credits"`
	RP         int          `json:"rp"`
	Orders     []*sim.Order `json:"orders"`
	Research   []string     `json:"research"` // unlocked node ids
	BeltSpeed  int          `json:"belt_speed"`
	Power      powerMsg     `json:"power"`
	Throughput int          `json:"throughput"` // items into docks in the last minute of factory time
}

type powerMsg struct {
	Powered int `json:"powered"`
	Total   int `json:"total"`
}

// catalog is the game's fixed data, so the client has one source of truth.
type catalog struct {
	Costs   map[string]int `json:"costs"` // by kind; free kinds left out
	Prices  sim.Counts     `json:"prices"`
	Tree    []sim.Node     `json:"tree"`
	Recipes []recipeMsg    `json:"recipes"` // assembler recipes
}

type recipeMsg struct {
	Name  string     `json:"name"`
	In    sim.Counts `json:"in"`
	Out   sim.Counts `json:"out"`
	Ticks int        `json:"ticks"`
	Needs string     `json:"needs,omitempty"` // research node
}

func newCatalog() catalog {
	c := catalog{Costs: map[string]int{}, Prices: sim.Prices, Tree: sim.Tree}
	for k, cost := range sim.Costs {
		if cost > 0 {
			c.Costs[sim.Kind(k).String()] = cost
		}
	}
	for _, r := range sim.AssemblerRecipes {
		c.Recipes = append(c.Recipes, recipeMsg{Name: r.Name, In: r.In, Out: r.Out, Ticks: r.Ticks, Needs: sim.RecipeNeeds(r.Name)})
	}
	return c
}

type diffMsg struct {
	Type     string            `json:"type"`
	Tick     int64             `json:"tick"`
	Running  bool              `json:"running"`
	Pieces   []json.RawMessage `json:"pieces"`
	Removed  []int             `json:"removed"`
	Sessions []sessionMsg      `json:"sessions"`
	Counts   sim.Counts        `json:"counts"`
	gameMsg
}

type feedMsg struct {
	Type    string              `json:"type"`
	Entries []factory.FeedEntry `json:"entries"`
}

type doneMsg struct {
	Type    string      `json:"type"`
	Session string      `json:"session"`
	Machine string      `json:"machine"`
	Project string      `json:"project"`
	Report  *sim.Report `json:"report,omitempty"`
}

type ackMsg struct {
	Type  string          `json:"type"`
	Req   json.RawMessage `json:"req,omitempty"`
	OK    bool            `json:"ok"`
	Error string          `json:"error,omitempty"`
	ID    int             `json:"id,omitempty"`
}

func msg(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		slog.Error("encode message", "err", err)
		return []byte(`{"type":"error"}`)
	}
	return b
}

// Client to server: one struct for every command, each reads the fields it needs.
type command struct {
	Type   string          `json:"type"`
	Req    json.RawMessage `json:"req"`
	Kind   sim.Kind        `json:"kind"`
	X      int             `json:"x"`
	Y      int             `json:"y"`
	Dir    sim.Dir         `json:"dir"`
	Recipe string          `json:"recipe"`
	ID     int             `json:"id"`
	Node   string          `json:"node"` // research
	Out    int             `json:"out"`  // filter: 0 left, 1 front, 2 right
	Item   sim.Item        `json:"item"` // filter: "" = any
}
