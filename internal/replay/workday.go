package replay

import "sort"

// Workday makes a scripted work day: turns of two Claude sessions with realistic tool
// mixes, some failures, one messy debugging turn, a few turns that overlap, and idle
// gaps between prompts. The same seed gives the same day.
func Workday(seed uint64, turns int) []Step {
	r := new(rng)
	*r = rng(seed | 1)
	type ev struct {
		at int
		s  Step
	}
	var evs []ev
	ok := func(v bool) *bool { return &v }
	projects := map[string]string{"A": "tokenworks", "B": "homelab-dashboard"}
	free := map[string]int{} // when each session may start its next turn
	clock := 0
	for t := 0; t < turns; t++ {
		sess := "A"
		if t%3 == 1 {
			sess = "B"
		}
		start := max(clock, free[sess])
		evs = append(evs, ev{start, Step{Session: sess, Hook: "UserPromptSubmit", Project: projects[sess]}})
		at := start
		calls := 10 + r.n(31)
		failRate := 8
		if t == turns/2 {
			calls, failRate = 45, 30 // the debugging turn
		}
		for i := 0; i < calls; i++ {
			at += 300 + r.n(3700)
			tool := pick(r)
			evs = append(evs, ev{at, Step{Session: sess, Hook: "PostToolUse", Tool: tool, OK: ok(r.n(100) >= failRate)}})
		}
		at += 500 + r.n(2000)
		evs = append(evs, ev{at, Step{Session: sess, Hook: "Stop"}})
		free[sess] = at + 20_000 + r.n(70_000) // reading what Claude did, writing the next prompt
		if t%4 == 2 {
			clock = start + (at-start)/2 // the other session starts while this one works
		} else {
			clock = at
		}
	}
	sort.SliceStable(evs, func(i, j int) bool { return evs[i].at < evs[j].at })
	steps := make([]Step, len(evs))
	last := 0
	for i, e := range evs {
		e.s.Wait = e.at - last
		last = e.at
		steps[i] = e.s
	}
	return steps
}

// pick draws a tool: reads 40%, edits 25%, Bash 25%, web and subagents 5%, MCP 5%.
func pick(r *rng) string {
	switch n := r.n(100); {
	case n < 40:
		return []string{"Read", "Grep", "Glob"}[r.n(3)]
	case n < 65:
		return []string{"Edit", "Edit", "Write"}[r.n(3)]
	case n < 90:
		return "Bash"
	case n < 95:
		return []string{"WebSearch", "WebFetch", "Agent"}[r.n(3)]
	}
	return "mcp__penpot__execute_code"
}

type rng uint64

func (r *rng) n(k int) int {
	x := uint64(*r)
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	*r = rng(x)
	return int(x % uint64(k))
}
