package factory

// The P2 done check: the recorded scenarios in testdata/scenarios drive the starter
// factory through the real event store, intake rules, sweeper and runner. Fake time:
// every 100 ms of a scenario is one runner step.

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/intake"
	"github.com/mcbulazs/agents-of-nullhaven/internal/replay"
	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

type harness struct {
	*fixture
	r       *Runner
	sweeper *intake.Sweeper
	carry   int // ms not yet stepped
	steps   int
	ids     int
}

// newHarness saves the starter layout as the factory and starts a runner on it.
func newHarness(t *testing.T) *harness { return newHarnessOn(t, "starter") }

// newHarnessOn is newHarness on testdata/layouts/<layout>.json.
func newHarnessOn(t *testing.T, layout string) *harness {
	f := newFixture(t)
	b, err := os.ReadFile("../../testdata/layouts/" + layout + ".json")
	if err != nil {
		t.Fatal(err)
	}
	w, err := sim.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := w.Encode()
	if err := f.st.SaveFactory(f.ctx, store.Factory{Version: sim.SnapshotVersion, World: data, SavedAt: f.now}); err != nil {
		t.Fatal(err)
	}
	h := &harness{fixture: f, r: f.runner()}
	h.sweeper = &intake.Sweeper{Store: f.st, Now: func() time.Time { return h.now }}
	return h
}

// advance lets ms of wall time pass: one runner step per 100 ms, a sweep every 30 s.
func (h *harness) advance(ms int) {
	h.t.Helper()
	h.carry += ms
	for ; h.carry >= 100; h.carry -= 100 {
		h.now = h.now.Add(100 * time.Millisecond)
		if _, err := h.r.Step(h.ctx); err != nil {
			h.t.Fatal(err)
		}
		h.steps++
		if h.steps%300 == 0 {
			h.sweeper.Sweep(h.ctx)
		}
	}
}

// play runs a scenario file. Session labels map to fixed ids, so playing a scenario
// again is the same session's next turn; tool_use_id labels are fresh per play.
func (h *harness) play(name string, each func(i int, s replay.Step)) {
	h.t.Helper()
	fh, err := os.Open("../../testdata/scenarios/" + name + ".jsonl")
	if err != nil {
		h.t.Fatal(err)
	}
	defer fh.Close()
	steps, err := replay.Parse(fh)
	if err != nil {
		h.t.Fatal(err)
	}
	h.ids++
	for i, s := range steps {
		h.advance(s.Wait)
		ev := store.Event{MachineID: h.machine, Session: "s-" + s.Session, Hook: s.Hook, Tool: s.Tool,
			OK: s.OK == nil || *s.OK, At: h.now.Add(-time.Duration(s.Late) * time.Millisecond), ReceivedAt: h.now,
			Project: s.Project}
		switch {
		case s.ID != "":
			ev.ToolUseID = fmt.Sprintf("toolu_%d_%s", h.ids, s.ID)
		case s.Hook == store.HookPostToolUse:
			ev.ToolUseID = fmt.Sprintf("toolu_%d_%d", h.ids, i)
		}
		if _, err := h.st.RecordEvent(h.ctx, ev); err != nil {
			h.t.Fatal(err)
		}
		h.advance(0)
		if each != nil {
			each(i, s)
		}
	}
}

func (h *harness) look(fn func(w *sim.World)) {
	h.r.View(func(w *sim.World, _ bool) { fn(w) })
}

func (h *harness) tick() (t int64) {
	h.look(func(w *sim.World) { t = w.Tick })
	return
}

// onFloor counts items on belts, splitters and mergers.
func onFloor(w *sim.World) sim.Counts {
	var c sim.Counts
	for _, p := range w.Pieces {
		for _, b := range p.Items {
			c[b.Item]++
		}
		c[p.Hold]++
		for _, it := range p.Slots {
			c[it]++
		}
	}
	c[sim.None] = 0
	return c
}

func TestScenarioNormalTurns(t *testing.T) {
	h := newHarness(t)
	for turn := 0; turn < 6; turn++ {
		h.play("normal-turn", nil)
		before := h.tick()
		h.advance(20_000) // you read the answer and think: the factory waits
		if h.tick() != before {
			t.Fatalf("turn %d: factory ticked between turns", turn)
		}
	}
	h.look(func(w *sim.World) {
		t.Logf("after 6 turns: tick %d, shipped %s", w.Tick, mustJSON(w.Shipped))
		if w.Tick >= int64(h.steps) {
			t.Errorf("ticked %d of %d steps: should pause between turns", w.Tick, h.steps)
		}
		for _, it := range []sim.Item{sim.Gear, sim.Circuit, sim.Coal, sim.Crystal} {
			if w.Shipped[it] == 0 {
				t.Errorf("no %v shipped", it)
			}
		}
	})
}

func TestScenarioFailuresClog(t *testing.T) {
	h := newHarness(t)
	for turn := 0; turn < 4; turn++ {
		h.play("failures", nil)
	}
	h.look(func(w *sim.World) {
		floor := onFloor(w)
		t.Logf("slag on the floor %d, shipped %s", floor[sim.Slag], mustJSON(w.Shipped))
		if floor[sim.Slag] == 0 || w.Shipped[sim.Slag] != 0 {
			t.Fatalf("slag on floor %d, shipped %d", floor[sim.Slag], w.Shipped[sim.Slag])
		}
		// The line into the dock is stuck behind slag.
		stuck := false
		for _, p := range w.Pieces {
			if p.Kind == sim.Conveyor && len(p.Items) > 0 && p.Items[0].Item == sim.Slag && p.Items[0].Pos == sim.TileLen {
				if q := w.At(p.X+dx(p.Dir), p.Y+dy(p.Dir)); q != nil && q.Kind == sim.Dock {
					stuck = true
				}
			}
		}
		if !stuck {
			t.Fatal("no slag waiting in front of the dock")
		}
	})
}

func TestScenarioParallel(t *testing.T) {
	h := newHarness(t)
	var both bool
	var tickAtBStop int64
	h.play("parallel", func(i int, s replay.Step) {
		h.look(func(w *sim.World) {
			ports := 0
			for _, p := range w.Pieces {
				if p.Kind == sim.Intake {
					ports++
				}
			}
			both = both || ports == 2
		})
		if s.Session == "B" && s.Hook == store.HookStop {
			tickAtBStop = h.tick()
		}
	})
	if !both {
		t.Fatal("never had two ports at once")
	}
	end := h.tick()
	if end <= tickAtBStop+20 {
		t.Fatalf("factory stopped when B finished (tick %d at B's Stop, %d at the end)", tickAtBStop, end)
	}
	h.advance(10_000)
	if h.tick() != end {
		t.Fatal("factory ticked after both turns ended")
	}
	h.look(func(w *sim.World) {
		if a, b := w.Session("s-A"), w.Session("s-B"); a == nil || b == nil || a.Open || b.Open {
			t.Fatalf("sessions %+v %+v", a, b)
		}
	})
}

func TestScenarioKilled(t *testing.T) {
	h := newHarness(t)
	h.play("killed", nil)
	h.advance(9 * 60_000)
	running := h.tick()
	if running < 9*60*sim.TicksPerSecond {
		t.Fatalf("tick %d: a killed session's intake should stay open for 10 min", running)
	}
	h.advance(2 * 60_000) // the sweeper closes it after 10 min of silence
	stopped := h.tick()
	h.advance(5 * 60_000)
	if h.tick() != stopped || stopped > (10*60+40)*sim.TicksPerSecond {
		t.Fatalf("tick %d then %d: should have paused at about 10 min", stopped, h.tick())
	}
}

func TestScenarioOutOfOrder(t *testing.T) {
	h := newHarness(t)
	var atStop int64
	h.play("out-of-order", func(i int, s replay.Step) {
		if s.Hook == store.HookStop {
			atStop = h.tick()
		}
	})
	h.advance(10_000)
	if h.tick() != atStop {
		t.Fatalf("tick %d after Stop at %d: the late tool event reopened the intake", h.tick(), atStop)
	}
	open, _ := h.st.OpenSessionIDs(h.ctx)
	if len(open) != 0 {
		t.Fatalf("open intakes %v", open)
	}
	h.look(func(w *sim.World) {
		var queued sim.Counts
		if s := w.Session("s-A"); s != nil {
			for _, it := range s.Queue {
				queued[it]++
			}
			if len(s.Recent) != 2 {
				t.Errorf("counted %d tool events, want 2 (the duplicate once, the late one once)", len(s.Recent))
			}
		}
		floor := onFloor(w)
		// The duplicate Edit counts once; the late Bash still gives its coal.
		if got := queued[sim.IronOre] + floor[sim.IronOre]; got != sim.PerEvent {
			t.Errorf("iron ore %d, want %d", got, sim.PerEvent)
		}
		if queued[sim.Coal] != sim.PerEvent {
			t.Errorf("coal queued %d, want %d", queued[sim.Coal], sim.PerEvent)
		}
		for _, p := range w.Pieces {
			if p.Kind == sim.Intake {
				t.Error("port still on the floor after SessionEnd")
			}
		}
	})
}

func dx(d sim.Dir) int { x, _ := d.Vec(); return x }
func dy(d sim.Dir) int { _, y := d.Vec(); return y }

func mustJSON(c sim.Counts) string {
	b, _ := c.MarshalJSON()
	return string(b)
}
