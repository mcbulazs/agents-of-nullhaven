package sim

import (
	"fmt"
	"strings"
)

// Calls counts a turn's tool calls by group, as the turn report shows them.
type Calls struct {
	Edit   int `json:"edit,omitempty"`   // Edit, Write, NotebookEdit
	Read   int `json:"read,omitempty"`   // Read, Grep, Glob
	Bash   int `json:"bash,omitempty"`   // Bash, PowerShell
	Web    int `json:"web,omitempty"`    // web search and fetch, subagents
	Other  int `json:"other,omitempty"`  // MCP and other tools
	Failed int `json:"failed,omitempty"` // any call that failed
}

// Total is the number of calls.
func (c Calls) Total() int { return c.Edit + c.Read + c.Bash + c.Web + c.Other + c.Failed }

func (c *Calls) add(o Calls) {
	c.Edit += o.Edit
	c.Read += o.Read
	c.Bash += o.Bash
	c.Web += o.Web
	c.Other += o.Other
	c.Failed += o.Failed
}

// count adds one call of tool to its group.
func (c *Calls) count(tool string, ok bool) {
	if !ok {
		c.Failed++
		return
	}
	_, known := toolItems[tool]
	switch it := ItemFor(tool, ok); {
	case it == IronOre:
		c.Edit++
	case it == Coal:
		c.Bash++
	case it == Crystal:
		c.Web++
	case known:
		c.Read++
	default:
		c.Other++
	}
}

// Report is a session's turn report, made when its Stop ships.
type Report struct {
	Session     string     `json:"session"`
	DurationMS  int64      `json:"duration_ms"`  // from its prompt to its Stop, by the hook's clock; 0 if unknown
	Calls       Calls      `json:"calls"`        // its tool calls this turn, by group
	Gave        Counts     `json:"gave"`         // the raw material they gave
	Shipped     Counts     `json:"shipped"`      // what left the docks at this Stop
	ShipCredits int        `json:"ship_credits"` // what the shipment paid
	Settled     Settlement `json:"settled"`      // what the turn end did to the orders
	Credits     int        `json:"credits"`      // ₵ and RP after the turn end
	RP          int        `json:"rp"`
	Headline    string     `json:"headline"`
}

func (w *World) report(s *Session, stopAt int64, shipped Counts, settled Settlement) *Report {
	r := &Report{Session: s.ID, Calls: s.Calls, Gave: s.Turn, Shipped: shipped, ShipCredits: Value(shipped),
		Settled: settled, Credits: w.Credits, RP: w.RP}
	if s.StartAt > 0 && stopAt > s.StartAt {
		r.DurationMS = stopAt - s.StartAt
	}
	r.Headline = headline(r.Calls.Total(), shipped)
	return r
}

// headline sums a turn up: "42 tool calls became 31 gears." — the shipped good worth
// the most in total.
func headline(calls int, shipped Counts) string {
	best := None
	for it := Item(1); it < numItems; it++ {
		if shipped[it] > 0 && (best == None || shipped[it]*Prices[it] > shipped[best]*Prices[best]) {
			best = it
		}
	}
	what := fmt.Sprintf("%d tool %s", calls, plural(calls, "call", "calls"))
	if best == None {
		return what + ", but nothing reached a dock."
	}
	return fmt.Sprintf("%s became %d %s.", what, shipped[best], itemWords(best, shipped[best]))
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// itemWords names n of an item in plain words.
func itemWords(it Item, n int) string {
	switch it {
	case IronOre, CopperOre, Coal, CopperWire:
		return strings.ReplaceAll(it.String(), "_", " ")
	case Lens:
		return plural(n, "lens", "lenses")
	case Slag:
		return "slag"
	}
	name := strings.ReplaceAll(it.String(), "_", " ")
	return plural(n, name, name+"s")
}
