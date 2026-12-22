package main

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

func TestGrant(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "tw.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	if err := grant(ctx, st, 1000, 5, "sorter_filters, circuits"); err != nil {
		t.Fatal(err)
	}
	if err := grant(ctx, st, -50, 0, "circuits"); err != nil { // again: adds to the saved one
		t.Fatal(err)
	}
	f, ok, err := st.LoadFactory(ctx)
	if err != nil || !ok {
		t.Fatalf("ok %v err %v", ok, err)
	}
	w, err := sim.Decode(f.World)
	if err != nil {
		t.Fatal(err)
	}
	if w.Credits != sim.StartCredits+950 || w.RP != 5 || !w.Has(sim.Circuits) || f.Credits != w.Credits {
		t.Fatalf("credits %d rp %d research %v", w.Credits, w.RP, w.Unlocked)
	}
	if err := grant(ctx, st, 0, 0, "crystal_lens,warp"); err == nil {
		t.Fatal("unknown research granted")
	}
}
