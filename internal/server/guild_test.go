package server

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func (e *env) guildEvent(token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/api/guild/event", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.serve(req)
}

const adv = "0123456789abcdef0123456789abcdef"

func gev(k string, ok bool) string {
	b, _ := json.Marshal(map[string]any{"k": k, "ok": ok, "s": adv})
	return string(b)
}

func TestGuildEvents(t *testing.T) {
	e := newEnv(t)
	tok := e.join("anna")
	anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
	p, _ := e.st.PlayerByName(context.Background(), "anna")

	for _, c := range []struct {
		tok, body string
		code      int
	}{
		{"", gev("strike", true), 401},
		{"nope", gev("strike", true), 401},
		{e.tokens["laptop"], gev("strike", true), 401}, // a machine of no player
		{tok, gev("strike", true), 403},                // the guild is off
	} {
		if rr := e.guildEvent(c.tok, c.body); rr.Code != c.code {
			t.Errorf("%s: %d %s", c.body, rr.Code, rr.Body)
		}
	}
	if rr := anna.do("GET", "/guild/state", ""); rr.Code != 404 {
		t.Errorf("state with the guild off: %d", rr.Code)
	}
	if err := e.st.SetGuildOn(context.Background(), p.ID, true); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		`{"k":"rm -rf /","ok":true,"s":"` + adv + `"}`,
		`{"k":"strike","ok":true}`,
		`{"k":"strike","s":"` + adv + `"}`,
		`{"k":"strike","ok":true,"s":"a50df38e-1111-raw-session-id"}`, // the raw id must never come
		`{"k":"strike","ok":true,"s":"` + adv + `","tool":"Bash"}`,
		`{"k":"strike","ok":true,"s":"` + adv + `"} {}`,
		`{"k":"end","ok":false,"s":"` + adv + `"}`,
	} {
		if rr := e.guildEvent(tok, body); rr.Code != 400 {
			t.Errorf("%s: %d %s", body, rr.Code, rr.Body)
		}
	}
	for _, k := range []string{"prompt", "look", "strike", "quiet", "strike", "end"} {
		if rr := e.guildEvent(tok, gev(k, k != "quiet")); rr.Code != 200 {
			t.Fatalf("%s: %d %s", k, rr.Code, rr.Body)
		}
	}
	rr := anna.do("GET", "/guild/state", "")
	var view struct {
		State struct {
			Level       int
			Place       struct{ ID, Name string }
			Adventurers map[string]struct {
				Name   string
				Pushes int
			}
			Tally struct{ Pushes, Falls, Events int }
		}
		Need, Points int
		Places       []struct {
			ID         string
			Held, Open bool
		}
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &view); err != nil || rr.Code != 200 {
		t.Fatalf("%d %v %s", rr.Code, err, rr.Body)
	}
	st := view.State
	if st.Tally.Pushes != 1 || st.Tally.Events != 6 || st.Adventurers[adv].Pushes != 1 || st.Adventurers[adv].Name == "" || st.Place.ID == "" {
		t.Errorf("after one turn: %+v", st)
	}
	held, open := 0, 0
	for _, pl := range view.Places {
		if pl.Held {
			held++
		}
		if pl.Open {
			open++
		}
	}
	if held != 1 || open == 0 || len(view.Places) < 5 || view.Need != 30 {
		t.Errorf("%d places seen, %d held, %d open, need %d", len(view.Places), held, open, view.Need)
	}
	// nobody else sees it
	bob := e.signedUp(e.github(), "bob", 12, "bob-gh")
	if rr := bob.do("GET", "/guild/state", ""); rr.Code != 404 {
		t.Errorf("bob: %d", rr.Code)
	}
	if rr := e.browser().do("GET", "/guild/state", ""); rr.Code != 401 {
		t.Errorf("signed out: %d", rr.Code)
	}
	// five turns decide the place
	for i := 0; i < 4; i++ {
		for _, k := range []string{"prompt", "strike", "strike", "end"} {
			e.guildEvent(tok, gev(k, true))
		}
	}
	rr = anna.do("GET", "/guild/state", "")
	var after struct {
		State struct{ Recent []struct{ Won bool } }
	}
	json.Unmarshal(rr.Body.Bytes(), &after)
	if len(after.State.Recent) != 1 {
		t.Errorf("five turns: %s", rr.Body)
	}
}

func TestGuildStream(t *testing.T) {
	e := newEnv(t)
	tok := e.join("anna")
	anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
	p, _ := e.st.PlayerByName(context.Background(), "anna")
	e.st.SetGuildOn(context.Background(), p.ID, true)

	ts := httptest.NewServer(e.srv)
	defer ts.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/guild/stream", nil)
	for _, c := range anna.cookies {
		req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("%d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	lines := bufio.NewScanner(resp.Body)
	lines.Scan() // ": hello"
	e.guildEvent(tok, gev("prompt", true))
	for lines.Scan() {
		if l := lines.Text(); strings.HasPrefix(l, "data: ") {
			var news struct {
				Adv, Name string
				Beats     []struct{ B string }
				New       bool
			}
			json.Unmarshal([]byte(l[6:]), &news)
			if news.Adv != adv || !news.New || news.Name == "" || len(news.Beats) != 1 || news.Beats[0].B != "out" {
				t.Errorf("news: %s", l)
			}
			return
		}
	}
	t.Fatal("no news on the stream", lines.Err())
}

// A ninth page is refused rather than bumping an open one (they would keep bumping each other).
func TestGuildStreamLimit(t *testing.T) {
	var h guildHub
	for i := 0; i < maxGuildStreams; i++ {
		if ch, _ := h.subscribe(1); ch == nil {
			t.Fatal("refused too early")
		}
	}
	if ch, _ := h.subscribe(1); ch != nil {
		t.Error("a ninth stream")
	}
	ch, stop := h.subscribe(2)
	stop()
	if ch == nil || h.subs[2] != nil {
		t.Error("an empty player stays in the hub")
	}
}
