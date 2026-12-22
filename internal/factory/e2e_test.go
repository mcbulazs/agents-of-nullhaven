package factory

import (
	"context"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/replay"
	"github.com/mcbulazs/agents-of-nullhaven/internal/server"
	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
)

// End to end: the replayer posts a normal turn over HTTP, the server stores it and
// wakes the runner, the runner applies it and saves the factory in the database.
func TestEndToEnd(t *testing.T) {
	f := newFixture(t)
	h, err := auth.NewHasher(strings.Repeat("p", 32))
	if err != nil {
		t.Fatal(err)
	}
	tok := auth.NewToken()
	if _, err := f.st.PutMachine(f.ctx, "pc", h.Hash(tok), time.Now()); err != nil {
		t.Fatal(err)
	}
	r, err := New(f.ctx, f.st, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(f.ctx)
	done := make(chan struct{})
	go func() { r.Run(ctx); close(done) }()
	srv := server.New(f.st, h, nil)
	srv.Dev = true
	srv.OnEvent = r.Wake
	ts := httptest.NewServer(srv)
	defer ts.Close()

	fh, err := os.Open("../../testdata/scenarios/normal-turn.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	steps, _ := replay.Parse(fh)
	fh.Close()
	tools := 0
	for _, s := range steps {
		if s.Hook == "PostToolUse" {
			tools++
		}
	}
	res, err := replay.Run(ctx, replay.Config{URL: ts.URL, Token: tok, Machine: "pc", Speed: 20}, steps)
	if err != nil || res.Status[200] != len(steps) {
		t.Fatalf("replay: %+v %v", res, err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		var seen int
		var running bool
		r.View(func(w *sim.World, run bool) {
			running = run
			for _, s := range w.Sessions {
				seen += len(s.Recent)
			}
		})
		if seen == tools && !running {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("runner saw %d of %d tool events, running %v", seen, tools, running)
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	<-done

	saved, ok, err := f.st.LoadFactory(f.ctx)
	last, _ := f.st.LastEventID(f.ctx)
	if err != nil || !ok || saved.EventCursor != last || saved.Tick == 0 {
		t.Fatalf("saved %+v (ok %v, err %v), last event %d", saved, ok, err, last)
	}
	w, err := sim.Decode(saved.World)
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Sessions) != 1 || len(w.Sessions[0].Recent) != tools || w.Sessions[0].Open {
		t.Fatalf("saved sessions %+v", w.Sessions)
	}
}
