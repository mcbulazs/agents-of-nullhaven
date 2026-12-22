package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestGuildDebug(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	ctx := context.Background()
	gh := e.github()
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	bob := e.signedUp(gh, "bob", 12, "bob-gh")
	for _, n := range []string{"anna", "bob"} {
		p, _ := e.st.PlayerByName(ctx, n)
		e.st.SetGuildOn(ctx, p.ID, true)
	}
	e.srv.DebugPlayers = []string{"anna"}

	type state struct {
		State struct {
			Seed        uint32
			XP          int
			Adventurers map[string]any
			Recent      []any
			Tally       struct{ Events int }
		}
	}
	look := func(b *browser) (v state) {
		t.Helper()
		rr := b.do("GET", "/guild/state", "")
		if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil || rr.Code != 200 {
			t.Fatalf("%d %v", rr.Code, err)
		}
		return v
	}
	const strike = `{"session":1,"k":"strike","ok":true}`

	// only for the named players, only from the page itself
	if rr := bob.do("POST", "/guild/debug/reset", "{}"); rr.Code != 404 {
		t.Errorf("bob resets: %d", rr.Code)
	}
	if rr := bob.do("POST", "/guild/debug/event", strike); rr.Code != 404 {
		t.Errorf("bob plays: %d", rr.Code)
	}
	if strings.Contains(bob.do("GET", "/guild", "").Body.String(), `id="debug"`) {
		t.Error("bob sees the panel")
	}
	if !strings.Contains(anna.do("GET", "/guild", "").Body.String(), `id="debug"`) {
		t.Error("anna doesn't see the panel")
	}
	if rr := e.browser().do("POST", "/guild/debug/reset", "{}"); rr.Code != 401 {
		t.Errorf("signed out: %d", rr.Code)
	}
	anna.origin = "http://evil.example"
	if rr := anna.do("POST", "/guild/debug/reset", "{}"); rr.Code != 403 {
		t.Errorf("another site: %d", rr.Code)
	}
	anna.origin = "http://example.com"

	for _, body := range []string{`{"session":0,"k":"strike","ok":true}`, `{"session":4,"k":"strike","ok":true}`,
		`{"session":1,"k":"rm","ok":true}`, `{"session":1,"k":"end","ok":false}`} {
		if rr := anna.do("POST", "/guild/debug/event", body); rr.Code != 400 {
			t.Errorf("%s: %d", body, rr.Code)
		}
	}
	// an action before any prompt plays nothing
	if rr := anna.do("POST", "/guild/debug/event", strike); rr.Code != 200 {
		t.Errorf("before a prompt: %d %s", rr.Code, rr.Body)
	}
	// five turns decide a place
	for i := 0; i < 5; i++ {
		for _, k := range []string{"prompt", "look", "strike", "end"} {
			if rr := anna.do("POST", "/guild/debug/event", `{"session":1,"k":"`+k+`","ok":true}`); rr.Code != 200 {
				t.Fatalf("%s: %d %s", k, rr.Code, rr.Body)
			}
		}
	}
	level := func() int {
		var v struct{ State struct{ Level int } }
		json.Unmarshal(anna.do("GET", "/guild/state", "").Body.Bytes(), &v)
		return v.State.Level
	}
	was := level()
	if rr := bob.do("POST", "/guild/debug/levels", "{}"); rr.Code != 404 {
		t.Errorf("bob levels up: %d", rr.Code)
	}
	if rr := anna.do("POST", "/guild/debug/levels", "{}"); rr.Code != 200 || level() != was+debugLevels {
		t.Errorf("levels: %d, %d → %d", rr.Code, was, level())
	}
	bobs, before := look(bob), look(anna)
	if len(before.State.Recent) != 1 || len(before.State.Adventurers) != 1 || before.State.XP == 0 {
		t.Errorf("five turns: %+v", before.State)
	}
	if rr := anna.do("POST", "/guild/debug/reset", "{}"); rr.Code != 200 {
		t.Fatalf("reset: %d %s", rr.Code, rr.Body)
	}
	after := look(anna)
	if after.State.Tally.Events != 0 || len(after.State.Recent) != 0 || after.State.XP != 0 || after.State.Seed == before.State.Seed {
		t.Errorf("after the reset: %+v", after.State)
	}
	if look(bob).State.Seed != bobs.State.Seed {
		t.Error("bob's guild changed too")
	}
}
