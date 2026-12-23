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

	"github.com/mcbulazs/agents-of-nullhaven/internal/guild"
	"github.com/mcbulazs/agents-of-nullhaven/internal/guildui"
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
	lines.Scan()                           // "event: hello"
	e.guildEvent(tok, gev("strike", true)) // moves the guild to its first place, plays nothing
	e.guildEvent(tok, gev("strike", true)) // outside a turn: no news at all
	e.guildEvent(tok, gev("prompt", true))
	first := true
	for lines.Scan() {
		if l := lines.Text(); strings.HasPrefix(l, "data: ") && l != "data: {}" {
			var news struct {
				Adv, Name string
				Beats     []struct{ B string }
				New       bool
			}
			json.Unmarshal([]byte(l[6:]), &news)
			if first {
				first = false
				if news.Beats == nil || len(news.Beats) != 0 {
					t.Errorf("an action that plays nothing must send an empty list: %s", l)
				}
				continue
			}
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

// The guild page (G7): only for a player with the guild on; its scripts from /guild/v/<version>/;
// pointing the guild at a seen place, same-origin only; places under the fog keep only their
// shape.
func TestGuildPage(t *testing.T) {
	e := newEnv(t)
	anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
	p, _ := e.st.PlayerByName(context.Background(), "anna")
	if rr := anna.do("GET", "/guild", ""); rr.Code != 303 || rr.Header().Get("Location") != "/account" {
		t.Errorf("guild off: %d %s", rr.Code, rr.Header().Get("Location"))
	}
	if rr := e.browser().do("GET", "/guild", ""); rr.Code != 303 || rr.Header().Get("Location") != "/" {
		t.Errorf("signed out: %d", rr.Code)
	}
	e.st.SetGuildOn(context.Background(), p.ID, true)
	rr := anna.do("GET", "/guild", "")
	ver := guildui.Version()
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), "/guild/v/"+ver+"/guild.js") || !strings.Contains(rr.Header().Get("Content-Security-Policy"), "script-src 'self'") {
		t.Fatalf("page: %d %s", rr.Code, rr.Body)
	}
	if !strings.Contains(rr.Body.String(), `href="/guild/town"`) || strings.Contains(rr.Body.String(), `href="/hero/me"`) {
		t.Error("the menu should be the guild's")
	}
	for path, code := range map[string]int{
		"/guild/v/" + ver + "/guild.js":                        200,
		"/guild/v/" + ver + "/art/foes/wild-millback.png":       200,
		"/guild/v/" + ver + "/art/parts/mage.weapon-staff.png": 200,
		"/guild/v/" + ver + "/art/foes/foes.json":              200,
		"/guild/v/" + ver + "/nope.js":                         404,
		"/guild/v/" + ver + "/":                                404,
		"/guild/v/" + ver + "/art/":                            404,
	} {
		if rr := e.do("GET", path, ""); rr.Code != code {
			t.Errorf("%s: %d, want %d", path, rr.Code, code)
		}
	}
	if rr := e.do("GET", "/guild/v/"+ver+"/../../guildui.go", ""); rr.Code == 200 {
		t.Error("served a file outside the page's")
	}
	if rr := e.do("GET", "/guild/v/"+ver+"/guild.js", ""); !strings.Contains(rr.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("cache %q", rr.Header().Get("Cache-Control"))
	}
	if rr := e.do("GET", "/guild/v/old/guild.js", ""); rr.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("old version cached: %q", rr.Header().Get("Cache-Control"))
	}

	type place struct {
		ID, Name, House, Type string
		Held, Open            bool
	}
	var view struct {
		State struct {
			Target string
			Place  struct{ ID string }
		}
		Places []place
		Chunks []struct{ Places []place }
	}
	rr = anna.do("GET", "/guild/state", "")
	json.Unmarshal(rr.Body.Bytes(), &view)
	seen := map[string]bool{}
	for _, pl := range view.Places {
		seen[pl.ID] = true
	}
	fogged := 0
	for _, c := range view.Chunks {
		for _, pl := range c.Places {
			if seen[pl.ID] {
				continue
			}
			fogged++
			if pl.Name != "" || pl.House != "" || (pl.Type != "place" && pl.Type != "watchtower" && pl.Type != "stronghold") {
				t.Errorf("a place under the fog tells too much: %+v", pl)
			}
		}
	}
	if len(view.Chunks) == 0 || fogged == 0 {
		t.Fatalf("chunks %d, under the fog %d", len(view.Chunks), fogged)
	}
	var far, near string
	for _, pl := range view.Places {
		if !pl.Held && !pl.Open && far == "" {
			far = pl.ID
		}
		if pl.Open && pl.ID != view.State.Place.ID && near == "" {
			near = pl.ID
		}
	}
	var fog string
	for _, c := range view.Chunks {
		for _, pl := range c.Places {
			if !seen[pl.ID] {
				fog = pl.ID
			}
		}
	}

	cross := e.browser()
	cross.cookies, cross.origin = anna.cookies, "https://evil.example"
	if rr := cross.do("POST", "/guild/target", `{"id":"`+near+`"}`); rr.Code != 403 {
		t.Errorf("cross-site target: %d", rr.Code)
	}
	for _, body := range []string{`{"id":"` + fog + `"}`, `{"id":"0,0,0"}`, `{"id":"9,9,9"}`, `{"id":1}`, `{"id":"","x":1}`} {
		if rr := anna.do("POST", "/guild/target", body); rr.Code != 400 {
			t.Errorf("%s: %d %s", body, rr.Code, rr.Body)
		}
	}
	// nothing begun at the open place: the guild turns to a picked open place at once
	rr = anna.do("POST", "/guild/target", `{"id":"`+near+`"}`)
	json.Unmarshal(rr.Body.Bytes(), &view)
	if rr.Code != 200 || view.State.Place.ID != near {
		t.Errorf("target %s: %d, now at %s", near, rr.Code, view.State.Place.ID)
	}
	if far != "" {
		rr = anna.do("POST", "/guild/target", `{"id":"`+far+`"}`)
		json.Unmarshal(rr.Body.Bytes(), &view)
		if rr.Code != 200 || view.State.Target != far {
			t.Errorf("far target %s: %d %s", far, rr.Code, view.State.Target)
		}
	}
	rr = anna.do("POST", "/guild/target", `{"id":""}`)
	json.Unmarshal(rr.Body.Bytes(), &view)
	if rr.Code != 200 || view.State.Target != "" {
		t.Errorf("back to the nearest: %d %q", rr.Code, view.State.Target)
	}
}

// The town page (G8): saving a build checks it on the server, and giving nodes back costs gold.
func TestGuildTrees(t *testing.T) {
	e := newEnv(t)
	anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
	p, _ := e.st.PlayerByName(context.Background(), "anna")
	e.st.SetGuildOn(context.Background(), p.ID, true)
	if rr := anna.do("GET", "/guild/town", ""); rr.Code != 200 || !strings.Contains(rr.Body.String(), "/town.js") {
		t.Fatalf("page: %d", rr.Code)
	}
	if rr := anna.do("GET", "/guild/buildings", ""); rr.Code != 301 || rr.Header().Get("Location") != "/guild/town" {
		t.Errorf("the page's old address: %d %s", rr.Code, rr.Header().Get("Location"))
	}
	set := func(level, gold int) {
		if err := e.srv.changeGuild(context.Background(), p.ID, func(st *guild.State, _ func() (*guild.World, error)) error {
			st.Level, st.Gold = level, gold
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	set(3, 1)
	type view struct {
		State struct {
			Taken []string
			Gold  int
		}
		Points, Refund int
	}
	save := func(b *browser, body string, code int) view {
		t.Helper()
		rr := b.do("POST", "/guild/trees", body)
		if rr.Code != code {
			t.Fatalf("%s: %d %s", body, rr.Code, rr.Body)
		}
		var v view
		json.Unmarshal(rr.Body.Bytes(), &v)
		return v
	}
	if v := save(anna, `{"taken":["h1","h2"]}`, 200); v.Points != 0 || len(v.State.Taken) != 2 || v.Refund != guild.RefundGold {
		t.Errorf("saved: %+v", v)
	}
	save(anna, `{"taken":["h1","h2","h3"]}`, 400) // more than the points
	save(anna, `{"taken":["h7"]}`, 400)           // doesn't hang together
	save(anna, `{"taken":["hall"]}`, 400)         // a root
	save(anna, `{"taken":["h1","h1"]}`, 400)
	save(anna, `{"taken":["h1"],"gold":99}`, 400)
	if rr := anna.do("POST", "/guild/trees", `{"taken":["h1"]}`); rr.Code != 400 || !strings.Contains(rr.Body.String(), "giving back costs 2 gold") {
		t.Errorf("giving back without the gold: %d %s", rr.Code, rr.Body)
	}
	set(3, 5)
	if v := save(anna, `{"taken":["h1"]}`, 200); v.State.Gold != 3 || v.Points != 1 {
		t.Errorf("given back: %+v", v)
	}
	cross := e.browser()
	cross.cookies, cross.origin = anna.cookies, "https://evil.example"
	save(cross, `{"taken":[]}`, 403)
}

// The town map: a building stands where the player puts it, checked on the server, and stays there.
func TestGuildTown(t *testing.T) {
	e := newEnv(t)
	gh := e.github()
	anna, bob := e.signedUp(gh, "anna", 11, "anna-gh"), e.signedUp(gh, "bob", 12, "bob-gh")
	p, _ := e.st.PlayerByName(context.Background(), "anna")
	e.st.SetGuildOn(context.Background(), p.ID, true)
	plot := ""
	for _, q := range guild.TheTown.Plots {
		if !q.Hall && q.Level == 1 && guild.TheTown.Fits("library", &q) {
			plot = q.ID
		}
	}
	body := `{"kind":"library","plot":"` + plot + `","turned":true}`
	if rr := bob.do("POST", "/guild/town", body); rr.Code != 404 {
		t.Errorf("bob has no guild: %d", rr.Code)
	}
	if rr := e.browser().do("POST", "/guild/town", body); rr.Code != 401 {
		t.Errorf("signed out: %d", rr.Code)
	}
	cross := e.browser()
	cross.cookies, cross.origin = anna.cookies, "https://evil.example"
	if rr := cross.do("POST", "/guild/town", body); rr.Code != 403 {
		t.Errorf("another site: %d", rr.Code)
	}
	if rr := anna.do("POST", "/guild/town", `{"kind":"smithy","plot":"`+plot+`"}`); rr.Code != 400 || !strings.Contains(rr.Body.String(), `"open it in the town hall first"`) {
		t.Errorf("a closed building: %d %s", rr.Code, rr.Body)
	}
	if rr := anna.do("POST", "/guild/town", `{"kind":"library","plot":"`+plot+`","level":5}`); rr.Code != 400 {
		t.Errorf("an unknown field: %d", rr.Code)
	}
	if rr := anna.do("POST", "/guild/town", body); rr.Code != 200 {
		t.Fatalf("building: %d %s", rr.Code, rr.Body)
	}
	town := func() map[string]guild.Standing {
		var v struct {
			State struct{ Town map[string]guild.Standing }
		}
		json.Unmarshal(anna.do("GET", "/guild/state", "").Body.Bytes(), &v)
		return v.State.Town
	}
	if s := town()["library"]; s.Plot != plot || !s.Turned {
		t.Errorf("it doesn't stand there: %+v", town())
	}
	if rr := anna.do("POST", "/guild/town", `{"kind":"library","plot":""}`); rr.Code != 200 || len(town()) != 0 {
		t.Errorf("taking down: %d %+v", rr.Code, town())
	}
	if rr := anna.do("GET", "/guild/v/"+guildui.Version()+"/art/town/dirt.webp", ""); rr.Code != 200 || rr.Header().Get("Content-Type") != "image/webp" {
		t.Errorf("the ground's picture: %d %s", rr.Code, rr.Header().Get("Content-Type"))
	}
}

// G9: a guild player's old hero addresses lead to the guild, and the account page shows the guild's tabs.
func TestGuildPlayerPages(t *testing.T) {
	e := newEnv(t)
	anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
	p, _ := e.st.PlayerByName(context.Background(), "anna")
	e.st.SetGuildOn(context.Background(), p.ID, true)
	for _, path := range []string{"/hero", "/hero/me"} {
		if rr := anna.do("GET", path, ""); rr.Code != 303 || rr.Header().Get("Location") != "/guild" {
			t.Errorf("%s: %d %s", path, rr.Code, rr.Header().Get("Location"))
		}
	}
	rr := anna.do("GET", "/account", "")
	if rr.Code != 200 || !strings.Contains(rr.Body.String(), `href="/guild/town"`) {
		t.Errorf("account page: %d", rr.Code)
	}
	rr = anna.do("POST", "/account/machines/new", "")
	if !strings.Contains(rr.Body.String(), "install.sh | bash -s -- aoc_") {
		t.Errorf("no install command:\n%s", rr.Body)
	}
}

// The standing order and the first stronghold on the map: its rules, its relic and how it looks for
// the guild can be read while it is only a shape in the fog, and nothing else about it.
func TestGuildOrderAndGate(t *testing.T) {
	e := newEnv(t)
	anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
	ctx := context.Background()
	p, _ := e.st.PlayerByName(ctx, "anna")
	e.st.SetGuildOn(ctx, p.ID, true)
	for _, body := range []string{`{"order":"reckless"}`, `{"order":""}`, `{}`, `{"order":"safe","x":1}`} {
		if rr := anna.do("POST", "/guild/order", body); rr.Code != 400 {
			t.Errorf("%s: %d %s", body, rr.Code, rr.Body)
		}
	}
	cross := e.browser()
	cross.cookies, cross.origin = anna.cookies, "https://evil.example"
	if rr := cross.do("POST", "/guild/order", `{"order":"safe"}`); rr.Code != 403 {
		t.Errorf("cross-site order: %d", rr.Code)
	}
	var view guildView
	rr := anna.do("POST", "/guild/order", `{"order":"risky"}`)
	json.Unmarshal(rr.Body.Bytes(), &view)
	if rr.Code != 200 || view.State.Order != guild.Risky {
		t.Fatalf("order: %d, %q", rr.Code, view.State.Order)
	}
	for _, pl := range view.Places {
		if (pl.Odds == "") != pl.Held {
			t.Errorf("%s (held %v) looks %q", pl.Name, pl.Held, pl.Odds)
		}
	}
	// make the land around the first stronghold, as marching near it would
	e.srv.changeGuild(ctx, p.ID, func(st *guild.State, world func() (*guild.World, error)) error {
		w, err := world()
		if err == nil {
			w.Chunk(w.First[0], w.First[1])
		}
		return err
	})
	rr = anna.do("GET", "/guild/state", "")
	view = guildView{}
	json.Unmarshal(rr.Body.Bytes(), &view)
	if len(view.Gates) != 1 {
		t.Fatalf("%d gates to read", len(view.Gates))
	}
	for id, g := range view.Gates {
		if g.Name != "The Shut Gate" || len(g.Text) < 4 || g.Relic != "The Red Hinge" || g.Gives == "" || g.Odds != guild.Hopeless || g.Wins != 0 {
			t.Errorf("the gate reads %+v", g)
		}
		for _, c := range view.Chunks {
			for _, pl := range c.Places {
				if pl.ID == id && (pl.Name != "" || pl.Trait != "" || pl.Danger != 0) {
					t.Errorf("the fog tells %+v", pl)
				}
			}
		}
		if rr := anna.do("POST", "/guild/target", `{"id":"`+id+`"}`); rr.Code != 400 {
			t.Errorf("sent into the fog: %d", rr.Code)
		}
	}
}
