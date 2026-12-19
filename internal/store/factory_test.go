package store

import (
	"context"
	"testing"
	"time"
)

func TestFactoryRoundTrip(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if _, ok, err := s.LoadFactory(ctx); err != nil || ok {
		t.Fatalf("empty db: ok %v err %v", ok, err)
	}
	at := time.UnixMilli(1_800_000_000_000).UTC()
	for i, world := range []string{`{"tick":5}`, `{"tick":9}`} {
		want := Factory{Version: 1, Tick: int64(5 + 4*i), EventCursor: int64(40 + i), World: []byte(world), Credits: 300 + i, RP: 7 * i, SavedAt: at}
		if err := s.SaveFactory(ctx, want); err != nil {
			t.Fatal(err)
		}
		got, ok, err := s.LoadFactory(ctx)
		if err != nil || !ok {
			t.Fatalf("load: ok %v err %v", ok, err)
		}
		if got.Version != want.Version || got.Tick != want.Tick || got.EventCursor != want.EventCursor || got.Credits != want.Credits || got.RP != want.RP ||
			string(got.World) != world || !got.SavedAt.Equal(at) {
			t.Fatalf("save %d: got %+v", i, got)
		}
	}
}
