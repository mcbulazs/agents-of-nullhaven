// Package turns gathers a machine's agent turns for the encounter generator
// (docs/plans/phase-a.md A2.3): work reports where there are any, else turns rebuilt from
// the old per-tool-call event log.
package turns

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/mcbulazs/tokenworks/internal/encounter"
	"github.com/mcbulazs/tokenworks/internal/store"
)

// Silence is how long after a turn's Stop the session's tool calls still belong to it (a
// background subagent still working), and how long after a session's last report its
// event-log turns are still covered by the reports.
const Silence = 10 * time.Minute

// HeroOf names the hero a connection feeds: one per agent and machine.
func HeroOf(machine, agent string) string { return machine + "/" + agent }

// FromReport is a work report as a turn.
func FromReport(r store.Report) encounter.Turn {
	c := r.Calls
	t := encounter.Turn{
		Hero: HeroOf(r.Machine, r.Agent), Session: r.Session, ID: r.Turn, Start: r.Start, End: r.End,
		Look:      float64(c.Read + c.Search + c.Web + c.ShellLook),
		Do:        float64(c.Edit + c.ShellDo),
		Other:     float64(c.Agent + c.Other),
		Failed:    r.Failed,
		Subagents: r.Subagents, Interrupted: r.Interrupted,
	}
	if r.Tokens != nil {
		t.Tokens = &encounter.Tokens{Out: r.Tokens.Out, Thinking: r.Tokens.Thinking}
	}
	return t
}

// ReadDump reads work reports, one JSON object a line, as the hook's --dump prints them.
func ReadDump(r io.Reader) ([]store.Report, error) {
	var out []store.Report
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for line := 1; sc.Scan(); line++ {
		text := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\uFEFF"))
		if text == "" {
			continue
		}
		var in struct {
			V       int       `json:"v"`
			Agent   string    `json:"agent"`
			Machine string    `json:"machine"`
			Session string    `json:"session"`
			Turn    string    `json:"turn"`
			Start   time.Time `json:"start"`
			End     time.Time `json:"end"`
			Calls   struct {
				Read      int `json:"read"`
				Search    int `json:"search"`
				Web       int `json:"web"`
				Edit      int `json:"edit"`
				ShellLook int `json:"shell_look"`
				ShellDo   int `json:"shell_do"`
				Agent     int `json:"agent"`
				Other     int `json:"other"`
			} `json:"calls"`
			Failed    int `json:"failed"`
			Subagents int `json:"subagents"`
			Tokens    *struct {
				In       int64 `json:"in"`
				Out      int64 `json:"out"`
				Thinking int64 `json:"thinking"`
			} `json:"tokens"`
			Interrupted bool `json:"interrupted"`
		}
		if err := json.Unmarshal([]byte(text), &in); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if in.V != 1 || in.Machine == "" || in.Session == "" || in.Turn == "" {
			return nil, fmt.Errorf("line %d: not a v1 work report", line)
		}
		var tok *store.Tokens
		if in.Tokens != nil {
			tok = &store.Tokens{In: in.Tokens.In, Out: in.Tokens.Out, Thinking: in.Tokens.Thinking}
		}
		c := in.Calls
		out = append(out, store.Report{Machine: in.Machine, Session: in.Session, Turn: in.Turn, V: in.V,
			Agent: in.Agent, Start: in.Start.UTC(), End: in.End.UTC(),
			Calls:  store.Calls{Read: c.Read, Search: c.Search, Web: c.Web, Edit: c.Edit, ShellLook: c.ShellLook, ShellDo: c.ShellDo, Agent: c.Agent, Other: c.Other},
			Failed: in.Failed, Subagents: in.Subagents, Tokens: tok, Interrupted: in.Interrupted})
	}
	return out, sc.Err()
}

// FromEvents rebuilds turns from the event log (events in order of session and time, as
// store.EventsSince gives them): a turn runs from a prompt to its Stop; one with no Stop
// ends at SessionEnd or the next prompt (marked interrupted). Subagents' calls arrive on the
// parent session and count toward its turn, also when a background subagent is still
// working after the Stop (within Silence). A burst of prompts within a second is one turn.
// A call after a long silence within an open turn is a long tool call, not a new turn.
// The log can't tell a reading shell call from a changing one, so shell calls are split by
// the share measured in the reports (ShellLook) and the turn is marked Guessed.
func FromEvents(evs []store.Event) []encounter.Turn {
	var out []encounter.Turn
	var cur *encounter.Turn
	prev := -1 // the session's last closed turn in out, or -1
	var last time.Time
	closeTurn := func(interrupted bool) {
		if cur != nil {
			cur.End, cur.Interrupted = last, interrupted
			out = append(out, *cur)
			prev = len(out) - 1
			cur = nil
		}
	}
	session := ""
	for _, e := range evs {
		if e.Session != session {
			closeTurn(true)
			session, prev = e.Session, -1
		}
		open := func() {
			cur = &encounter.Turn{Hero: HeroOf(e.Machine, "claude-code"), Session: e.Session, Start: e.At, Guessed: true}
		}
		switch e.Hook {
		case store.HookUserPromptSubmit:
			if cur != nil && cur.Calls() == 0 && e.At.Sub(cur.Start) < burst {
				break // the same prompt sent again, or several queued at once
			}
			closeTurn(true)
			open()
		case store.HookPostToolUse:
			if e.Tool == "SubagentHandback" {
				break // a marker of the old hooks, not a call
			}
			if cur == nil {
				if prev >= 0 && e.At.Sub(out[prev].End) <= Silence {
					addCall(&out[prev], e) // a background subagent after the Stop
					out[prev].End = e.At
					last = e.At
					continue
				}
				open() // a resumed session, or a missed prompt hook
			}
			addCall(cur, e)
		case store.HookStop:
			last = e.At
			closeTurn(false)
		case store.HookSessionEnd:
			last = e.At
			closeTurn(true)
		}
		last = e.At
	}
	closeTurn(true)
	return out
}

// burst is how close prompts must come to count as one.
const burst = time.Second

// ShellLook is the share of shell calls that only read, from the work reports of the
// laptop week (937 of 2487, Dec 12–19, 2026).
const ShellLook = 0.38

func addCall(t *encounter.Turn, e store.Event) {
	switch e.Tool {
	case "Read", "Grep", "Glob", "WebFetch", "WebSearch":
		t.Look++
	case "Edit", "Write", "NotebookEdit":
		t.Do++
	case "Bash", "PowerShell":
		t.Look += ShellLook
		t.Do += 1 - ShellLook
	case "Agent", "Task":
		t.Other++
		t.Subagents++
	default:
		t.Other++
	}
	if !e.OK {
		t.Failed++
	}
}

// Merge puts reports and event turns together, in order of their end. Where a session has
// reports, they cover it: an event turn of the same hero and session is dropped when it
// falls anywhere from the session's first report to Silence after its last (the reports
// know more: tokens, shell look or do, background subagents). A report seen twice (the db
// and a dump) counts once, the copy with the later end.
func Merge(reports []store.Report, events []encounter.Turn) []encounter.Turn {
	type key struct{ hero, session, turn string }
	at := map[key]int{}
	var out []encounter.Turn
	for _, r := range reports {
		t := FromReport(r)
		k := key{t.Hero, t.Session, t.ID}
		if i, ok := at[k]; ok {
			if t.End.After(out[i].End) { // of two copies the later one is complete
				out[i] = t
			}
			continue
		}
		at[k] = len(out)
		out = append(out, t)
	}
	type span struct{ from, to time.Time }
	covered := map[[2]string]span{}
	for _, t := range out {
		k := [2]string{t.Hero, t.Session}
		sp, ok := covered[k]
		if !ok || t.Start.Before(sp.from) {
			sp.from = t.Start
		}
		if !ok || t.End.Add(Silence).After(sp.to) {
			sp.to = t.End.Add(Silence)
		}
		covered[k] = sp
	}
	for _, e := range events {
		sp, ok := covered[[2]string{e.Hero, e.Session}]
		if !ok || e.End.Before(sp.from) || e.Start.After(sp.to) {
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(a, b encounter.Turn) int { return a.End.Compare(b.End) })
	return out
}
