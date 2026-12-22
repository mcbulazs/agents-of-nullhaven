package factory

import (
	"testing"

	"github.com/mcbulazs/agents-of-nullhaven/internal/replay"
	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// The P4a done check: a scripted work day (testdata/scenarios/workday.jsonl, made by
// tools/day) on the work-day layout through the real store and runner. Between turns
// the player buys research. Shipping pays, orders fill and pay, the boiler powers
// machines, the recycler eats slag, and the factory waits between turns.
func TestScenarioWorkday(t *testing.T) {
	h := newHarnessOn(t, "workday")
	sub := h.r.Subscribe()
	defer sub.Close()

	var reports []*sim.Report
	var bought []string
	powered, pausedBetween := false, false
	startCredits := 0
	h.look(func(w *sim.World) { startCredits = w.Credits })

	lastTick := int64(0)
	h.play("workday", func(i int, s replay.Step) {
		// A long wait (between turns) in which the factory did not tick: paused.
		if t := h.tick(); s.Wait >= 5000 && t == lastTick {
			pausedBetween = true
		}
		defer func() { lastTick = h.tick() }()
		for _, d := range sub.Take().Done {
			reports = append(reports, d.Report)
		}
		h.look(func(w *sim.World) {
			p, _ := w.Power()
			powered = powered || p > 0
		})
		if s.Hook != store.HookStop {
			return
		}
		// The player reads Claude's answer; meanwhile they buy what research they can.
		// (The harness steps the runner itself, so the command runs here, not via Do.)
		if err := h.r.runCommand(func(w *sim.World) error {
			for _, n := range sim.Tree {
				if !n.Later && !w.Has(n.ID) && w.Research(n.ID) == nil {
					bought = append(bought, n.ID)
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	})
	h.advance(1000)
	for _, d := range sub.Take().Done {
		reports = append(reports, d.Report)
	}

	if len(reports) != 12 {
		t.Fatalf("%d turn reports, want 12", len(reports))
	}
	shipPaid, ordersPaid := 0, 0
	for _, r := range reports {
		if r == nil || r.Calls.Total() == 0 || r.Headline == "" {
			t.Fatalf("empty report %+v", r)
		}
		shipPaid += r.ShipCredits
		for _, o := range r.Settled.Orders {
			if o.Paid {
				ordersPaid++
			}
		}
	}
	if shipPaid == 0 || ordersPaid == 0 || len(bought) == 0 || !powered || !pausedBetween {
		t.Fatalf("shipping paid ₵%d, orders paid %d, research %v, powered %v, paused between turns %v",
			shipPaid, ordersPaid, bought, powered, pausedBetween)
	}
	h.look(func(w *sim.World) {
		t.Logf("after the day: ₵%d RP %d, research %v, recycled %d, shipped %s",
			w.Credits, w.RP, w.Unlocked, w.Recycled, mustJSON(w.Shipped))
		if w.Recycled == 0 || w.Credits <= startCredits {
			t.Fatalf("recycled %d, credits %d → %d", w.Recycled, startCredits, w.Credits)
		}
		floor := onFloor(w)
		if floor[sim.Slag] > 10 {
			t.Fatalf("%d slag stuck on the floor: the recycler should keep up", floor[sim.Slag])
		}
	})
}
