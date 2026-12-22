package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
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
