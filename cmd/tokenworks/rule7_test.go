package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mcbulazs/tokenworks/internal/store"
)

// On a server with players no command shows when someone works (game-loop.md 7).
func TestTokenListHidesLastSeen(t *testing.T) {
	seen := time.Date(2026, 12, 18, 14, 3, 0, 0, time.UTC)
	ms := []store.Machine{{Name: "anna-1", CreatedAt: seen.Add(-49 * time.Hour), LastSeen: seen}}
	var out bytes.Buffer
	if err := listMachines(&out, ms, false); err != nil {
		t.Fatal(err)
	}
	if s := out.String(); strings.Contains(s, "LAST SEEN") || strings.Contains(s, "14:03") || !strings.Contains(s, "anna-1") {
		t.Errorf("token list on a game server:\n%s", s)
	}
	out.Reset()
	listMachines(&out, ms, true)
	if s := out.String(); !strings.Contains(s, "14:03") {
		t.Errorf("token list on a dev server:\n%s", s)
	}
}

func TestCardsDBOnlyInDev(t *testing.T) {
	t.Setenv("DEV", "")
	err := cardsCmd([]string{"-db", t.TempDir() + "/x.db"})
	if err == nil || !strings.Contains(err.Error(), "DEV=1") {
		t.Errorf("cards -db without DEV: %v", err)
	}
}

func TestFightlogSummary(t *testing.T) {
	var out bytes.Buffer
	err := summarize(&out, []string{
		`{"kind":"waves","place":"top","cls":"bow","level":6,"win":true,"hpEnd":0.5,"t":60,"resolved":null}`,
		`{"kind":"waves","place":"top","cls":"bow","level":7,"win":false,"t":40,"resolved":{"room":2}}`,
		`not json`,
	})
	if err != nil {
		t.Fatal(err)
	}
	s := out.String()
	for _, want := range []string{"waves", "top", "L5-8", "50%", "class bow"} {
		if !strings.Contains(s, want) {
			t.Errorf("summary lacks %q:\n%s", want, s)
		}
	}
}
