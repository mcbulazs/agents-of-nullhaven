package turns

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/mcbulazs/tokenworks/internal/encounter"
	"github.com/mcbulazs/tokenworks/internal/store"
)

var t0 = time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)

func ev(session string, sec int, hook, tool string, ok bool) store.Event {
	return store.Event{Machine: "laptop", Session: session, Hook: hook, Tool: tool, OK: ok,
		At: t0.Add(time.Duration(sec) * time.Second)}
}

func TestFromEvents(t *testing.T) {
	const P, T, S, E = store.HookUserPromptSubmit, store.HookPostToolUse, store.HookStop, store.HookSessionEnd
	evs := []store.Event{
		// a normal turn: prompt, calls, Stop; a background subagent goes on after the Stop
		ev("a", 0, P, "", true), ev("a", 5, T, "Read", true), ev("a", 6, T, "Bash", false),
		ev("a", 7, T, "Agent", true), ev("a", 8, T, "SubagentHandback", true), ev("a", 9, T, "Edit", true),
		ev("a", 20, S, "", true), ev("a", 25, T, "Grep", true),
		// a no-tool turn, its prompt sent three times at once
		ev("a", 30, P, "", true), ev("a", 30, P, "", true), ev("a", 30, P, "", true), ev("a", 40, S, "", true),
		// interrupted: no Stop, the next prompt ends it
		ev("a", 50, P, "", true), ev("a", 55, T, "Grep", true),
		// a long tool call (11 minutes) stays in its turn, SessionEnd ends it
		ev("a", 60, P, "", true), ev("a", 65, T, "Write", true),
		ev("a", 65+11*60, T, "Bash", true), ev("a", 65+11*60+5, E, "", true),
		// another session: a call long after the last Stop starts a turn of its own
		ev("b", 1, P, "", true), ev("b", 2, T, "mcp__x__y", true), ev("b", 3, S, "", true),
		ev("b", 3+11*60, T, "Read", true),
	}
	got := FromEvents(evs)
	const l, d = ShellLook, 1 - ShellLook
	want := []encounter.Turn{
		{Session: "a", Start: at(0), End: at(25), Look: 2 + l, Do: 1 + d, Other: 1, Failed: 1, Subagents: 1},
		{Session: "a", Start: at(30), End: at(40)},
		{Session: "a", Start: at(50), End: at(55), Look: 1, Interrupted: true},
		{Session: "a", Start: at(60), End: at(730), Look: l, Do: 1 + d, Interrupted: true},
		{Session: "b", Start: at(1), End: at(3), Other: 1},
		{Session: "b", Start: at(663), End: at(663), Look: 1, Interrupted: true},
	}
	if len(got) != len(want) {
		t.Fatalf("%d turns, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		want[i].Hero, want[i].Guessed = "laptop/claude-code", true
		if g, w := got[i], want[i]; g.Hero != w.Hero || g.Session != w.Session || !g.Start.Equal(w.Start) ||
			!g.End.Equal(w.End) || math.Abs(g.Look-w.Look) > 1e-9 || math.Abs(g.Do-w.Do) > 1e-9 || !g.Guessed || g.Other != w.Other ||
			g.Failed != w.Failed || g.Subagents != w.Subagents || g.Interrupted != w.Interrupted {
			t.Errorf("turn %d:\n got %+v\nwant %+v", i, g, w)
		}
	}
}

func at(sec int) time.Time { return t0.Add(time.Duration(sec) * time.Second) }

const dump = "\uFEFF" + `{"v":1,"agent":"claude-code","machine":"laptop","session":"s1","turn":"t1","start":"2026-12-18T09:00:00.000Z","end":"2026-12-18T09:01:00.000Z","calls":{"read":2,"search":1,"web":1,"edit":3,"shell_look":4,"shell_do":5,"agent":1,"other":2},"failed":1,"subagents":1,"tokens":{"in":100,"out":50,"thinking":10},"interrupted":false}

{"v":1,"agent":"claude-code","machine":"laptop","session":"s1","turn":"t2","start":"2026-12-18T09:05:00.000Z","end":"2026-12-18T09:06:00.000Z","calls":{"read":0,"search":0,"web":0,"edit":0,"shell_look":0,"shell_do":0,"agent":0,"other":0},"failed":0,"subagents":0,"interrupted":true}
`

func TestReadDumpAndFromReport(t *testing.T) {
	rs, err := ReadDump(strings.NewReader(dump))
	if err != nil || len(rs) != 2 {
		t.Fatalf("%d reports, %v", len(rs), err)
	}
	a := FromReport(rs[0])
	if a.Hero != "laptop/claude-code" || a.ID != "t1" || a.Look != 8 || a.Do != 8 || a.Other != 3 ||
		a.Failed != 1 || a.Subagents != 1 || a.Tokens == nil || a.Tokens.Out != 50 || a.Tokens.Thinking != 10 ||
		a.End.Sub(a.Start) != time.Minute {
		t.Errorf("first: %+v", a)
	}
	if b := FromReport(rs[1]); b.Tokens != nil || !b.Interrupted || b.Calls() != 0 {
		t.Errorf("second: %+v", b)
	}
	if _, err := ReadDump(strings.NewReader(`{"v":2}`)); err == nil {
		t.Error("v2 accepted")
	}
}

func TestMerge(t *testing.T) {
	rs, _ := ReadDump(strings.NewReader(dump))
	later := rs[0]
	later.End = later.End.Add(time.Second)
	later.Calls.Edit = 9
	reports := append(rs, later) // the db's later copy of t1
	events := []encounter.Turn{
		{Hero: "laptop/claude-code", Session: "s1", Start: at(30), End: at(50)},     // overlaps t1: dropped
		{Hero: "laptop/claude-code", Session: "s1", Start: at(120), End: at(130)},   // between reports: dropped
		{Hero: "laptop/claude-code", Session: "s1", Start: at(361), End: at(400)},   // right after t2: dropped
		{Hero: "laptop/claude-code", Session: "s1", Start: at(2000), End: at(2010)}, // long after: kept
		{Hero: "laptop/claude-code", Session: "s2", Start: at(30), End: at(50)},     // other session: kept
	}
	got := Merge(reports, events)
	if len(got) != 4 {
		t.Fatalf("%d turns: %+v", len(got), got)
	}
	if got[0].Session != "s2" || got[1].ID != "t1" || got[1].Do != 14 || got[2].ID != "t2" || !got[3].End.Equal(at(2010)) {
		t.Errorf("merged: %+v", got)
	}
}
