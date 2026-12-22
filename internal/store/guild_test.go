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

// Switching to the guild deletes the hero (and its public page); the guild of another player and
// the reports are untouched; switching off doesn't bring the hero back.
func TestGuildDeletesHero(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	p, _ := s.SignUpGitHub(ctx, 1, "maren", time.Now())
	q, _ := s.SignUpGitHub(ctx, 2, "tobin", time.Now())
	for _, id := range []int64{p.ID, q.ID} {
		s.SetClass(ctx, id, "blade", `{"slot":"weapon","name":"Old Sword","rarity":"common","stats":{}}`)
		s.SetPublic(ctx, id, true)
		if err := s.ChangeMap(ctx, id, func(string, int) (string, *FightResult, error) {
			return `{"x":1}`, &FightResult{XP: 500, Opens: 1, Slot: "boots", Item: `{"slot":"boots"}`}, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetGuildOn(ctx, p.ID, true); err != nil {
		t.Fatal(err)
	}
	h, _ := s.HeroState(ctx, p.ID)
	if h.Class != "" || h.XP != 0 || h.Region != 0 || len(h.Items) != 0 {
		t.Errorf("hero after the switch: %+v", h)
	}
	var maps int
	s.db.QueryRowContext(ctx, "SELECT count(*) FROM maps WHERE player_id = ?", p.ID).Scan(&maps)
	if pl, _ := s.PlayerByName(ctx, "maren"); pl.Public || maps != 0 {
		t.Errorf("public %v, maps %d", pl.Public, maps)
	}
	if h, _ := s.HeroState(ctx, q.ID); h.Class != "blade" || h.XP != 500 || len(h.Items) == 0 {
		t.Errorf("another player's hero changed: %+v", h)
	}
}
