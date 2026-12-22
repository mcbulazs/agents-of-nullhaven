package intake

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

func TestSweeperUsesSilenceAndRetention(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	st.PutMachine(ctx, "laptop", []byte("h"), t0)
	st.RecordEvent(ctx, store.Event{MachineID: 1, Session: "s", Hook: store.HookUserPromptSubmit,
		OK: true, At: t0, ReceivedAt: t0})

	now := t0.Add(Silence - time.Second)
	sw := &Sweeper{Store: st, Now: func() time.Time { return now }}
	sw.Sweep(ctx)
	if open := openIntakes(t, st); open != 1 {
		t.Fatalf("open = %d before timeout", open)
	}
	now = t0.Add(Silence + time.Second)
	sw.Sweep(ctx)
	if open := openIntakes(t, st); open != 0 {
		t.Fatalf("open = %d after timeout", open)
	}

	now = t0.Add(Retention + time.Second)
	sw.Prune(ctx)
	if n, _ := st.PruneEvents(ctx, now); n != 0 {
		t.Fatal("prune left old events")
	}
}

func openIntakes(t *testing.T, st *store.Store) int {
	t.Helper()
	ss, err := st.OpenSessions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return len(ss)
}
