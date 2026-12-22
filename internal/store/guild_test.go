package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestGuild(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	p, err := s.SignUpGitHub(ctx, 1, "maren", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if on, err := s.GuildOn(ctx, p.ID); err != nil || on {
		t.Fatalf("on by default: %v %v", on, err)
	}
	if err := s.SetGuildOn(ctx, p.ID, true); err != nil {
		t.Fatal(err)
	}
	if on, _ := s.GuildOn(ctx, p.ID); !on {
		t.Fatal("switch")
	}
	if _, err := s.GuildOn(ctx, 999); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	// first change: no state, no map; stores both
	err = s.ChangeGuild(ctx, p.ID, func(state string, load func() ([]GuildChunk, error)) (string, []GuildChunk, error) {
		if state != "" {
			t.Errorf("state %q", state)
		}
		if c, err := load(); err != nil || len(c) != 0 {
			t.Errorf("chunks %v %v", c, err)
		}
		return `{"level":1}`, []GuildChunk{{0, 0, "[a]"}, {1, 0, "[b]"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// a chunk is replaced, one added; an error stores nothing
	s.ChangeGuild(ctx, p.ID, func(string, func() ([]GuildChunk, error)) (string, []GuildChunk, error) {
		return `{"level":2}`, []GuildChunk{{1, 0, "[b2]"}, {0, 1, "[c]"}}, nil
	})
	boom := errors.New("boom")
	if err := s.ChangeGuild(ctx, p.ID, func(string, func() ([]GuildChunk, error)) (string, []GuildChunk, error) {
		return `{"level":9}`, []GuildChunk{{5, 5, "[x]"}}, boom
	}); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	state, chunks, err := s.Guild(ctx, p.ID, true)
	if err != nil || state != `{"level":2}` || len(chunks) != 3 {
		t.Fatalf("%q %v %v", state, chunks, err)
	}
	for _, c := range chunks {
		if c.CX == 1 && c.Places != "[b2]" {
			t.Errorf("chunk 1,0: %q", c.Places)
		}
	}
	if err := s.DeletePlayer(ctx, p.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Guild(ctx, p.ID, true); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

// A machine's last-seen is kept to the day.
func TestTouchMachine(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	if _, err := s.PutMachine(ctx, "laptop", []byte("h"), time.Now()); err != nil {
		t.Fatal(err)
	}
	m, _ := s.MachineByTokenHash(ctx, []byte("h"))
	at := time.Date(2026, 12, 22, 15, 4, 5, 0, time.UTC)
	if err := s.TouchMachine(ctx, m.ID, at); err != nil {
		t.Fatal(err)
	}
	m, _ = s.MachineByTokenHash(ctx, []byte("h"))
	if !m.LastSeen.Equal(time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("last seen %v", m.LastSeen)
	}
}
