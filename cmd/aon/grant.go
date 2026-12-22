package main

import (
	"context"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// grantCmd adds credits and RP to the saved factory and unlocks research, for test
// servers and playtesting. The server must be stopped: a running one would save
// over the change.
func grantCmd(args []string) error {
	fs := flag.NewFlagSet("grant", flag.ExitOnError)
	credits := fs.Int("credits", 0, "₵ to add")
	rp := fs.Int("rp", 0, "RP to add")
	research := fs.String("research", "", "research to unlock, comma separated (parents first; costs nothing)")
	fs.Parse(args)

	st, _, err := open()
	if err != nil {
		return err
	}
	defer st.Close()
	ctx := context.Background()
	return grant(ctx, st, *credits, *rp, *research)
}

func grant(ctx context.Context, st *store.Store, credits, rp int, research string) error {
	f, ok, err := st.LoadFactory(ctx)
	if err != nil {
		return err
	}
	var w *sim.World
	if ok {
		if f.Version != sim.SnapshotVersion {
			return fmt.Errorf("factory snapshot version %d, this build reads %d", f.Version, sim.SnapshotVersion)
		}
		if w, err = sim.Decode(f.World); err != nil {
			return err
		}
	} else { // a new factory starts after the events already logged, as the runner's does
		w = sim.New()
		f = store.Factory{Version: sim.SnapshotVersion}
		if f.EventCursor, err = st.LastEventID(ctx); err != nil {
			return err
		}
	}
	w.Credits = max(0, w.Credits+credits)
	w.RP = max(0, w.RP+rp)
	for _, id := range strings.Split(research, ",") {
		if id = strings.TrimSpace(id); id == "" || w.Has(id) {
			continue
		}
		w.RP += costOf(id)
		if err := w.Research(id); err != nil {
			return fmt.Errorf("research %s: %w", id, err)
		}
	}
	data, err := w.Encode()
	if err != nil {
		return err
	}
	f.Tick, f.World, f.Credits, f.RP, f.SavedAt = w.Tick, data, w.Credits, w.RP, time.Now()
	if err := st.SaveFactory(ctx, f); err != nil {
		return err
	}
	fmt.Printf("₵%d RP %d research %s\n", w.Credits, w.RP, strings.Join(w.Unlocked, ","))
	return nil
}

func costOf(id string) int {
	for _, n := range sim.Tree {
		if n.ID == id {
			return n.Cost
		}
	}
	return 0
}
