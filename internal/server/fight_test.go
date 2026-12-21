package server

import (
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/mcbulazs/tokenworks/internal/fight"
	"github.com/mcbulazs/tokenworks/internal/store"
)

// fightSetup signs anna up with a computer and two cards (turns p-1 and p-2).
func fightSetup(t *testing.T) (*env, *browser) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	tok := e.join("anna")
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	for _, turn := range []string{"p-1", "p-2"} {
		if rr := e.postReport(tok, strings.Replace(with("machine", `"anna-1"`), `"p-1"`, `"`+turn+`"`, 1)); rr.Code != 200 {
			t.Fatalf("report: %d %s", rr.Code, rr.Body)
		}
	}
	return e, anna
}

var reData = regexp.MustCompile(`(?s)<script type="application/json" id="fight-data">(.*?)</script>`)

func fightDataOf(t *testing.T, body string) fightData {
	t.Helper()
	m := reData.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no fight data:\n%s", body)
	}
	var d fightData
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil {
		t.Fatalf("fight data %q: %v", m[1], err)
	}
	return d
}

func TestFightFlow(t *testing.T) {
	e, anna := fightSetup(t)
	c1, c2 := cardID("a50df38e-1111", "p-1"), cardID("a50df38e-1111", "p-2")

	// The hero page has the cards; the first fight asks for a class.
	rec := anna.do("GET", "/hero/fight/"+c1, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Pick your hero's class") || strings.Contains(rec.Body.String(), "fight-data") {
		t.Fatalf("class pick: %d\n%s", rec.Code, rec.Body)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe-eval") {
		t.Errorf("csp %q", csp)
	}
	if rec := anna.do("POST", "/hero/class", "class=wizard&card="+c1); rec.Code != 400 {
		t.Errorf("bad class: %d", rec.Code)
	}
	if rec := anna.do("POST", "/hero/class", "class=bow&card="+c1); rec.Code != 303 || rec.Header().Get("Location") != "/hero/fight/"+c1 {
		t.Fatalf("class: %d %s", rec.Code, rec.Header().Get("Location"))
	}

	// The fight page carries the seed, difficulty and hero.
	rec = anna.do("GET", "/hero/fight/"+c1, "")
	d := fightDataOf(t, rec.Body.String())
	if d.Card != c1 || d.Hero.Cls != "bow" || d.Hero.Level != 1 || len(d.Places) != 2 ||
		d.Places[0].Place != "top" || d.Places[0].Difficulty != fight.Difficulty("bow", 1) || d.Places[0].Fight != d.Fight ||
		d.Places[1].Place != "gate" || d.Places[1].Fight != "boss" || d.Places[1].Gate == "" ||
		d.Seed == 0 || d.Fight != strings.ToLower(d.Kind) || d.Rules.Win != 100 {
		t.Fatalf("fight data %+v", d)
	}
	if !strings.Contains(rec.Body.String(), `src="/fight/v/`+fight.Version()+`/fight.js"`) {
		t.Error("no script")
	}

	// A win with an item; the card is spent.
	item := `{"slot":"weapon","name":"Keen Longbow","rarity":"common","stats":{"power":0.05}}`
	// A weapon rolled before a class change (in another tab) is renamed for the class, not refused.
	rec = anna.json("/hero/fight/"+c1+"/result", `{"win":true,"item":{"slot":"weapon","name":"Keen Sword","rarity":"common","stats":{"power":0.05}}}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"xp":100`) || !strings.Contains(rec.Body.String(), `"level":1`) {
		t.Fatalf("result: %d %s", rec.Code, rec.Body)
	}
	if rec := anna.json("/hero/fight/"+c1+"/result", `{"win":true}`); rec.Code != 409 {
		t.Errorf("second result: %d", rec.Code)
	}
	if rec := anna.do("GET", "/hero/fight/"+c1, ""); rec.Code != 303 || rec.Header().Get("Location") != "/hero?done=fought" {
		t.Errorf("fought card: %d %s", rec.Code, rec.Header().Get("Location"))
	}

	// A loss: no loot, half XP, a level up at 150.
	if rec := anna.json("/hero/fight/"+c2+"/result", `{"win":false,"item":`+item+`}`); rec.Code != 400 {
		t.Errorf("loot from a loss: %d", rec.Code)
	}
	rec = anna.json("/hero/fight/"+c2+"/result", `{"win":false,"log":{"kind":"waves","level":1,"win":false}}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"level":2`) || !strings.Contains(rec.Body.String(), `"levelUp":true`) {
		t.Fatalf("loss: %d %s", rec.Code, rec.Body)
	}
	// the fight log keeps the entry as sent: no player, card or time added
	if log, err := e.st.FightLog(t.Context()); err != nil || len(log) != 1 || log[0] != `{"kind":"waves","level":1,"win":false}` {
		t.Errorf("fight log %v %v", log, err)
	}
	p, _ := e.st.PlayerByName(t.Context(), "anna")
	h, _ := e.st.HeroState(t.Context(), p.ID)
	if h.XP != 150 || !strings.Contains(h.Items["weapon"], "Keen Longbow") {
		t.Fatalf("hero %+v", h)
	}

	// Changing class renames the weapon and keeps level and items.
	anna.do("POST", "/hero/class", "class=spark")
	h, _ = e.st.HeroState(t.Context(), p.ID)
	if h.Class != "spark" || h.XP != 150 || !strings.Contains(h.Items["weapon"], "Keen Staff") {
		t.Fatalf("class change %+v", h)
	}
}

func TestFightGuards(t *testing.T) {
	e, anna := fightSetup(t)
	c1 := cardID("a50df38e-1111", "p-1")
	anna.do("POST", "/hero/class", "class=blade")

	bob := e.signedUp(e.github(), "bob", 12, "bob-gh")
	if rec := bob.do("GET", "/hero/fight/"+c1, ""); rec.Code != 404 {
		t.Errorf("bob sees anna's card: %d", rec.Code)
	}
	if rec := bob.json("/hero/fight/"+c1+"/result", `{"win":true}`); rec.Code != 404 {
		t.Errorf("bob fights anna's card: %d", rec.Code)
	}
	for _, id := range []string{"nope", "0123456789abcdef", "../../etc"} {
		if rec := anna.do("GET", "/hero/fight/"+id, ""); rec.Code != 404 && rec.Code != 307 { // 307: the mux cleans ".."
			t.Errorf("card %q: %d", id, rec.Code)
		}
	}
	// Cross-site posts and signed-out requests.
	evil := e.browser()
	evil.cookies = anna.cookies
	evil.origin = "https://evil.example"
	if rec := evil.json("/hero/fight/"+c1+"/result", `{"win":true}`); rec.Code != 403 {
		t.Errorf("cross-site result: %d", rec.Code)
	}
	if rec := evil.do("POST", "/hero/class", "class=bow"); rec.Code != 403 {
		t.Errorf("cross-site class: %d", rec.Code)
	}
	if rec := e.browser().do("GET", "/hero/fight/"+c1, ""); rec.Code != 303 {
		t.Errorf("signed out: %d", rec.Code)
	}
	// Junk bodies don't spend the card.
	for _, body := range []string{`nope`, `{"win":true,"extra":1}`, `{"win":true,"item":{"slot":"boots","name":"X Boots","rarity":"common","stats":{"power":9}}}`} {
		if rec := anna.json("/hero/fight/"+c1+"/result", body); rec.Code != 400 {
			t.Errorf("%s: %d", body, rec.Code)
		}
	}
	if rec := anna.json("/hero/fight/"+c1+"/result", `{"win":true}`); rec.Code != 200 {
		t.Errorf("card spent by junk: %d", rec.Code)
	}
	// Deleting the reports deletes the fights (the cards are gone).
	anna.do("POST", "/hero/reports/delete", "")
	p, _ := e.st.PlayerByName(t.Context(), "anna")
	if f, _ := e.st.FoughtCards(t.Context(), p.ID); len(f) != 0 {
		t.Errorf("fights left: %v", f)
	}
}

func TestFightFiles(t *testing.T) {
	e := newEnv(t)
	for path, want := range map[string]int{
		"/fight/engine.js": 200, "/fight/items.js": 200, "/fight/rules.json": 200, "/fight/fight.js": 200,
		"/fight/art/blade.png": 200, "/fight/": 404, "/fight/art/": 404, "/fight/career.mjs": 404,
		"/fight/fight.go": 404, "/fight/nope.js": 404, "/fight/../fight.go": 307, // the mux redirects to the clean path
		"/fight/v/" + fight.Version() + "/engine.js": 200, "/fight/v/old/art/blade.png": 200, "/fight/v/x/career.mjs": 404,
	} {
		rec := e.do("GET", path, "")
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", path, rec.Code, want)
		}
		if want == 200 && strings.HasSuffix(path, ".js") && !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
			t.Errorf("%s type %q", path, rec.Header().Get("Content-Type"))
		}
	}
	// the current version is cached for good, an old one and the bare path are not
	for path, want := range map[string]string{
		"/fight/v/" + fight.Version() + "/fight.js": "public, max-age=31536000, immutable",
		"/fight/v/old/fight.js":                     "no-store", "/fight/fight.js": "no-cache",
	} {
		if got := e.do("GET", path, "").Header().Get("Cache-Control"); got != want {
			t.Errorf("%s Cache-Control %q, want %q", path, got, want)
		}
	}
}

// json posts a JSON body as the page's script does.
func (b *browser) json(path, body string) *httptest.ResponseRecorder {
	req := b.e.req("POST", path, body)
	req.Header.Set("Content-Type", "application/json")
	if b.origin != "" {
		req.Header.Set("Origin", b.origin)
	}
	for _, c := range b.cookies {
		req.AddCookie(c)
	}
	return b.take(b.e.serve(req))
}

// The game side stays on the owner's page: a public hero shows no level, XP, items or fights.
func TestFightsStayPrivate(t *testing.T) {
	e, anna := fightSetup(t)
	c1 := cardID("a50df38e-1111", "p-1")
	anna.do("POST", "/hero/class", "class=bow")
	anna.json("/hero/fight/"+c1+"/result", `{"win":true,"item":{"slot":"weapon","name":"Keen Longbow","rarity":"common","stats":{"power":0.05}}}`)
	anna.do("POST", "/hero/public", "public=on")

	own := anna.do("GET", "/hero", "").Body.String() + anna.do("GET", "/hero/me", "").Body.String()
	for _, want := range []string{"Bow · level 1", "100 / 150", "Keen Longbow", "1 waiting", `class="result stamp won"`} {
		if !strings.Contains(own, want) {
			t.Errorf("own page lacks %q", want)
		}
	}
	for _, path := range []string{"/h/anna", "/"} {
		body := e.do("GET", path, "").Body.String()
		if !strings.Contains(body, "anna") {
			t.Fatalf("%s doesn't list anna", path)
		}
		for _, leak := range []string{"level", "XP", "Longbow", ">won<", "to fight", "/hero/fight/"} {
			if strings.Contains(body, leak) {
				t.Errorf("%s shows %q", path, leak)
			}
		}
	}
}

// Step 7: the gatekeeper opens the next region; the region below and passives follow.
func TestRegionsAndPassivesRoutes(t *testing.T) {
	e, anna := fightSetup(t)
	c1, c2 := cardID("a50df38e-1111", "p-1"), cardID("a50df38e-1111", "p-2")
	anna.do("POST", "/hero/class", "class=blade")
	p, _ := e.st.PlayerByName(t.Context(), "anna")

	// No region below the first one yet.
	if rec := anna.json("/hero/fight/"+c1+"/result", `{"win":true,"place":"below"}`); rec.Code != 400 {
		t.Errorf("below the first region: %d", rec.Code)
	}
	if rec := anna.json("/hero/fight/"+c1+"/result", `{"win":true,"place":"moon"}`); rec.Code != 400 {
		t.Errorf("unknown place: %d", rec.Code)
	}
	// Loot from the gatekeeper rolls at its level (4), more than the hero's.
	strong := `{"slot":"weapon","name":"Keen Sword","rarity":"common","stats":{"power":0.07}}`
	if rec := anna.json("/hero/fight/"+c1+"/result", `{"win":true,"item":`+strong+`}`); rec.Code != 400 {
		t.Errorf("level-4 loot from a level-1 fight: %d", rec.Code)
	}
	if rec := anna.json("/hero/fight/"+c1+"/result", `{"win":true,"place":"gate"}`); rec.Code != 409 {
		t.Errorf("gate without its region: %d", rec.Code)
	}
	rec := anna.json("/hero/fight/"+c1+"/result", `{"win":true,"place":"gate","index":0,"item":`+strong+`}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"opened":"The Deprecated Road"`) {
		t.Fatalf("gate: %d %s", rec.Code, rec.Body)
	}
	h, _ := e.st.HeroState(t.Context(), p.ID)
	if h.Region != 1 {
		t.Fatalf("region %d", h.Region)
	}
	// Now there's a region below, and the next gatekeeper.
	d := fightDataOf(t, anna.do("GET", "/hero/fight/"+c2, "").Body.String())
	if len(d.Places) != 3 || d.Places[0].Region != "The Deprecated Road" || d.Places[0].Level != 5 ||
		d.Places[1].Place != "below" || d.Places[1].Level != 1 || d.Places[2].Gate != "The Deprecated Knight" {
		t.Fatalf("places %+v", d.Places)
	}
	// A stale page's win against the first gatekeeper doesn't skip the second.
	if rec := anna.json("/hero/fight/"+c2+"/result", `{"win":true,"place":"gate","index":0}`); rec.Code != 409 {
		t.Errorf("stale gate: %d %s", rec.Code, rec.Body)
	}
	if h, _ := e.st.HeroState(t.Context(), p.ID); h.Region != 1 {
		t.Errorf("region skipped to %d", h.Region)
	}
	page := anna.do("GET", "/hero/world", "").Body.String()
	if !strings.Contains(page, "The Deprecated Knight") || !strings.Contains(page, "you fight here</span>\n  <div class=\"cap\"><b>The Deprecated Road") {
		t.Errorf("hero page lacks the ladder")
	}

	// Passives: not before level 5, then once, and they reach the fight page.
	if rec := anna.do("POST", "/hero/passive", "passive=iron"); rec.Code != 400 {
		t.Errorf("passive at level 1: %d", rec.Code)
	}
	// 100 XP from the gate + 800 = 900: level 5
	if err := e.st.RecordFight(t.Context(), p.ID, store.CardKey{Session: "x", Turn: "y"}, store.FightResult{Win: true, XP: 800}); err != nil {
		t.Fatal(err)
	}
	if page := anna.do("GET", "/hero/me", "").Body.String(); !strings.Contains(page, "Level 5: pick a passive") || !strings.Contains(page, `value="cleaver"`) {
		t.Errorf("no passive pick at level 5")
	}
	if rec := anna.do("POST", "/hero/passive", "passive=eagle"); rec.Code != 400 {
		t.Errorf("another class's passive: %d", rec.Code)
	}
	if rec := anna.do("POST", "/hero/passive", "passive=thick"); rec.Code != 400 {
		t.Errorf("a level-10 passive at 5: %d", rec.Code)
	}
	// Level 10, but the level-5 pick comes first.
	if err := e.st.RecordFight(t.Context(), p.ID, store.CardKey{Session: "x", Turn: "z"}, store.FightResult{Win: true, XP: 2000}); err != nil {
		t.Fatal(err)
	}
	if rec := anna.do("POST", "/hero/passive", "passive=thick"); rec.Code != 400 {
		t.Errorf("level-10 pick before level 5's: %d", rec.Code)
	}
	if rec := anna.do("POST", "/hero/passive", "passive=iron"); rec.Code != 303 || rec.Header().Get("Location") != "/hero/me?done=passive" {
		t.Fatalf("pick: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := anna.do("POST", "/hero/passive", "passive=cleaver"); rec.Header().Get("Location") != "/hero/me?done=picked" {
		t.Errorf("second pick: %s", rec.Header().Get("Location"))
	}
	if d := fightDataOf(t, anna.do("GET", "/hero/fight/"+c2, "").Body.String()); len(d.Hero.Passives) != 1 || d.Hero.Passives[0] != "iron" {
		t.Errorf("fight passives %v", d.Hero.Passives)
	}
	evil := e.browser()
	evil.cookies, evil.origin = anna.cookies, "https://evil.example"
	if rec := evil.do("POST", "/hero/passive", "passive=thick"); rec.Code != 403 {
		t.Errorf("cross-site passive: %d", rec.Code)
	}
	// None of it on the public page.
	anna.do("POST", "/hero/public", "public=on")
	for _, path := range []string{"/h/anna", "/"} {
		body := e.do("GET", path, "").Body.String()
		for _, leak := range []string{"Deprecated", "Margin", "Iron skin", "passive"} {
			if strings.Contains(body, leak) {
				t.Errorf("%s shows %q", path, leak)
			}
		}
	}
}
