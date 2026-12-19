package live

import (
	"encoding/json"
	"log/slog"

	"github.com/mcbulazs/tokenworks/internal/factory"
	"github.com/mcbulazs/tokenworks/internal/sim"
)

// Server to client.

type helloMsg struct {
	Type     string              `json:"type"`
	W        int                 `json:"w"`
	H        int                 `json:"h"`
	Tick     int64               `json:"tick"`
	Running  bool                `json:"running"`
	Pieces   []json.RawMessage   `json:"pieces"`
	Sessions []sessionMsg        `json:"sessions"`
	Counts   sim.Counts          `json:"counts"`
	Credits  int                 `json:"credits"` // 0 until P4
	RP       int                 `json:"rp"`      // 0 until P4
	Feed     []factory.FeedEntry `json:"feed"`
}

type diffMsg struct {
	Type     string            `json:"type"`
	Tick     int64             `json:"tick"`
	Running  bool              `json:"running"`
	Pieces   []json.RawMessage `json:"pieces"`
	Removed  []int             `json:"removed"`
	Sessions []sessionMsg      `json:"sessions"`
	Counts   sim.Counts        `json:"counts"`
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
}
