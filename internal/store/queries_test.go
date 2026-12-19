package store

import (
	"context"
	"testing"
)

func TestSessionInfo(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if got, err := f.s.SessionInfo(ctx, nil); err != nil || got != nil {
		t.Fatalf("no ids: %v %v", got, err)
	}
	f.rec(1, HookUserPromptSubmit, "", "")
	got, err := f.s.SessionInfo(ctx, []string{"s1", "nope"})
	if err != nil || len(got) != 1 {
		t.Fatalf("got %+v err %v", got, err)
	}
	s := got[0]
	if s.ID != "s1" || s.Machine != "laptop" || s.Project != "proj" || !s.Open || !s.OpenedAt.Equal(f.t0.Add(1e9)) || s.Ended {
		t.Fatalf("session %+v", s)
	}
	f.rec(2, HookStop, "", "")
	got, _ = f.s.SessionInfo(ctx, []string{"s1"})
	if len(got) != 1 || got[0].Open {
		t.Fatalf("after stop %+v", got)
	}
}
