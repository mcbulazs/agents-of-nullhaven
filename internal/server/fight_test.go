package server

import (
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/mcbulazs/tokenworks/internal/fight"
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
	if d.Card != c1 || d.Hero.Cls != "bow" || d.Hero.Level != 1 || d.Difficulty != fight.Difficulty("bow", 1) ||
		d.Seed == 0 || (d.Fight != "boss" && d.Fight != "swarm") || d.Rules.Win != 100 {
		t.Fatalf("fight data %+v", d)
	}
	if !strings.Contains(rec.Body.String(), `src="/fight/fight.js"`) {
		t.Error("no script")
	}

	// A win with an item; the card is spent.
	item := `{"slot":"weapon","name":"Keen Longbow","rarity":"common","stats":{"power":0.05}}`
	if rec := anna.json("/hero/fight/"+c1+"/result", `{"win":true,"item":{"slot":"weapon","name":"Keen Sword","rarity":"common","stats":{"power":0.05}}}`); rec.Code != 400 {
		t.Errorf("another class's weapon: %d %s", rec.Code, rec.Body)
	}
	rec = anna.json("/hero/fight/"+c1+"/result", `{"win":true,"item":`+item+`}`)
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
	rec = anna.json("/hero/fight/"+c2+"/result", `{"win":false}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"level":2`) || !strings.Contains(rec.Body.String(), `"levelUp":true`) {
		t.Fatalf("loss: %d %s", rec.Code, rec.Body)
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
	} {
		rec := e.do("GET", path, "")
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", path, rec.Code, want)
		}
		if want == 200 && strings.HasSuffix(path, ".js") && !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
			t.Errorf("%s type %q", path, rec.Header().Get("Content-Type"))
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

	own := anna.do("GET", "/hero", "").Body.String()
	for _, want := range []string{"Bow</b> · level 1", "100 / 150", "Keen Longbow", "1 to fight", `class="result won"`} {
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
