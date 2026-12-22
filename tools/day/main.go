// Command day plays a scripted work day (replay.Workday) on a layout, headless and
// with a simple player who buys research between turns, and prints a table per turn:
// the balance tool for orders, prices and research costs.
//
//	docker compose run --rm test go run ./tools/day
//	docker compose run --rm test go run ./tools/day -turns 30 -seed 7
//	docker compose run --rm test go run ./tools/day -jsonl testdata/scenarios/workday.jsonl
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/mcbulazs/agents-of-nullhaven/internal/replay"
	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
)

func main() {
	layout := flag.String("layout", "testdata/layouts/workday.json", "starting layout")
	turns := flag.Int("turns", 12, "turns in the day")
	seed := flag.Uint64("seed", 1, "work day seed")
	jsonl := flag.String("jsonl", "", "write the work day as a replay scenario to this file and stop")
	research := flag.Bool("research", true, "buy research between turns")
	flag.Parse()

	steps := replay.Workday(*seed, *turns)
	if *jsonl != "" {
		if err := writeScenario(*jsonl, *seed, *turns, steps); err != nil {
			fail(err)
		}
		return
	}
	b, err := os.ReadFile(*layout)
	if err != nil {
		fail(err)
	}
	w, err := sim.Decode(b)
	if err != nil {
		fail(err)
	}
	run(w, steps, *research)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "day:", err)
	os.Exit(1)
}

func writeScenario(path string, seed uint64, turns int, steps []replay.Step) error {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# A work day: %d turns of two sessions (go run ./tools/day -seed %d -turns %d -jsonl ...).\n", turns, seed, turns)
	for _, s := range steps {
		b, err := json.Marshal(s)
		if err != nil {
			return err
		}
		sb.Write(b)
		sb.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

// run plays the day: the factory ticks while any session's turn is open.
func run(w *sim.World, steps []replay.Step, research bool) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(tw, "turn\tsession\tmin\tcalls\tshipped\tship ₵\torders\t₵\tRP\tpower\tresearch\t")
	var open []string
	const base = int64(1_800_000_000_000)
	clock, turn, ticks := int64(0), 0, 0
	paid, expired := 0, 0
	for _, s := range steps {
		for ms := 0; ms+100 <= s.Wait; ms += 100 {
			if len(open) > 0 {
				w.Step()
				ticks++
			}
		}
		clock += int64(s.Wait)
		ok := s.OK == nil || *s.OK
		g := w.Apply(sim.Event{Session: s.Session, Hook: s.Hook, Tool: s.Tool, OK: ok, At: base + clock})
		switch s.Hook {
		case "UserPromptSubmit":
			if !contains(open, s.Session) {
				open = append(open, s.Session)
			}
			w.SetOpen(open)
		case "Stop":
			open = remove(open, s.Session)
			w.SetOpen(open)
			turn++
			r := g.Report
			var os []string
			for _, o := range r.Settled.Orders {
				switch {
				case o.Paid:
					paid++
					os = append(os, fmt.Sprintf("✓%d %s", o.Order.Target, o.Order.Item))
				case o.Expired:
					expired++
					os = append(os, fmt.Sprintf("✗%d %s", o.Order.Target, o.Order.Item))
				}
			}
			var bought []string
			if research {
				bought = buy(w)
			}
			pw, pt := w.Power()
			fmt.Fprintf(tw, "%d\t%s\t%.1f\t%d\t%s\t%d\t%s\t%d\t%d\t%d/%d\t%s\t\n", turn, s.Session,
				float64(r.DurationMS)/60000, r.Calls.Total(), short(r.Shipped), r.ShipCredits, strings.Join(os, " "),
				w.Credits, w.RP, pw, pt, strings.Join(bought, " "))
		}
	}
	tw.Flush()
	floor, _ := w.Contents()
	fmt.Printf("\n%d turns, %.1f min of factory time. Orders paid %d, expired %d. Slag recycled %d.\n",
		turn, float64(ticks)/sim.TicksPerSecond/60, paid, expired, w.Recycled)
	fmt.Printf("Shipped in all: %s\nStill on the floor: %s\nResearch: %s\nOpen orders:\n",
		short(w.Shipped), short(floor), strings.Join(w.Unlocked, ", "))
	for _, o := range w.Orders {
		fmt.Printf("  %s %d %s: %d/%d, %d turns left, ₵%d RP %d\n", o.Kind, o.Target, o.Item, o.Progress, o.Target, o.Turns, o.Credits, o.RP)
	}
}

// buy is a simple player: the cheapest research it can afford, again while it can;
// once it has circuits, the second gear assembler switches to circuits.
func buy(w *sim.World) (bought []string) {
	for {
		best := ""
		cost := 0
		for _, n := range sim.Tree {
			if n.Later || w.Has(n.ID) || n.Cost > w.RP || !needsMet(w, n) {
				continue
			}
			if best == "" || n.Cost < cost {
				best, cost = n.ID, n.Cost
			}
		}
		if best == "" {
			return bought
		}
		if err := w.Research(best); err != nil {
			fail(err)
		}
		bought = append(bought, best)
		if best == sim.Circuits {
			if a := w.At(11, 4); a != nil && a.Kind == sim.Assembler {
				w.SetRecipe(a.ID, "circuit")
			}
		}
	}
}

func needsMet(w *sim.World, n sim.Node) bool {
	for _, x := range n.Needs {
		if !w.Has(x) {
			return false
		}
	}
	return true
}

func short(c sim.Counts) string {
	var parts []string
	for it := sim.Item(1); int(it) < len(c); it++ {
		if c[it] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", c[it], it))
		}
	}
	sort.Strings(parts)
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, " · ")
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

func remove(xs []string, x string) []string {
	out := xs[:0]
	for _, y := range xs {
		if y != x {
			out = append(out, y)
		}
	}
	return out
}
