package replay

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/server"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// replayAll runs the named scenarios (in order, sharing one server) and returns the store.
func replayAll(t *testing.T, names ...string) (*store.Store, Result) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h, _ := auth.NewHasher(strings.Repeat("p", 32))
	tok := auth.NewToken()
	st.PutMachine(context.Background(), "laptop", h.Hash(tok), time.Now())
	srv := server.New(st, h, nil)
	srv.Dev = true // the old event log
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)

	total := Result{Status: map[int]int{}}
	for _, name := range names {
		f, err := os.Open(filepath.Join("..", "..", "testdata", "scenarios", name+".jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		steps, err := Parse(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		res, err := Run(context.Background(), Config{URL: ts.URL, Token: tok, Machine: "laptop"}, steps)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for k, v := range res.Status {
			total.Status[k] += v
		}
		total.Duplicates += res.Duplicates
	}
	return st, total
}

func openCount(t *testing.T, st *store.Store) int {
	ss, err := st.OpenSessions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return len(ss)
}

func TestScenariosEndClosed(t *testing.T) {
	for _, name := range []string{"normal-turn", "failures", "parallel", "out-of-order"} {
		t.Run(name, func(t *testing.T) {
			st, res := replayAll(t, name)
			if len(res.Status) != 1 || res.Status[200] == 0 {
				t.Fatalf("statuses %v", res.Status)
			}
			if n := openCount(t, st); n != 0 {
				t.Fatalf("%d intakes left open", n)
			}
		})
	}
}

func TestKilledSessionStaysOpen(t *testing.T) {
	st, _ := replayAll(t, "killed")
	if n := openCount(t, st); n != 1 {
		t.Fatalf("open = %d, want 1 until the sweeper runs", n)
	}
}

func TestOutOfOrderCountsOneDuplicate(t *testing.T) {
	st, res := replayAll(t, "out-of-order")
	if res.Duplicates != 1 {
		t.Fatalf("duplicates = %d", res.Duplicates)
	}
	evs, _ := st.RecentEvents(context.Background(), 100)
	if len(evs) != 5 {
		t.Fatalf("stored %d events, want 5", len(evs))
	}
}

func TestParseRejectsUnknownFields(t *testing.T) {
	if _, err := Parse(strings.NewReader(`{"session":"A","hook":"Stop","prompt":"x"}`)); err == nil {
		t.Fatal("want error")
	}
}
