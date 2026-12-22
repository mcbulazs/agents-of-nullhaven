package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/mcbulazs/tokenworks/internal/fight"
	"github.com/mcbulazs/tokenworks/internal/store"
	"github.com/mcbulazs/tokenworks/internal/world"
)

// fightSetup signs anna up with a computer and two cards (turns p-1 and p-2).
func fightSetup(t *testing.T) (*env, *browser) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	tok := e.join("anna")
	e.tokens["anna"] = tok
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

// result posts a fight's result for the encounter that stands at a place now.
func (b *browser) result(place string, rest string) *httptest.ResponseRecorder {
	b.e.t.Helper()
	d := fightDataOf(b.e.t, b.do("GET", "/hero/fight/"+place, "").Body.String())
	return b.json("/hero/fight/"+place+"/result", fmt.Sprintf(`{"seed":%d,%s}`, d.Seed, rest))
}

// report sends one more finished turn from anna's computer.
func (e *env) report(tok, turn string) {
	e.t.Helper()
	if rr := e.postReport(tok, strings.Replace(with("machine", `"anna-1"`), `"p-1"`, `"`+turn+`"`, 1)); rr.Code != 200 {
		e.t.Fatalf("report: %d %s", rr.Code, rr.Body)
	}
}

func TestFightFlow(t *testing.T) {
	e, anna := fightSetup(t)

	// The first place can be fought from the start; it asks for a class.
	rec := anna.do("GET", "/hero/fight/0.ford", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Pick your hero's class") || strings.Contains(rec.Body.String(), "fight-data") {
		t.Fatalf("class pick: %d\n%s", rec.Code, rec.Body)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe-eval") {
		t.Errorf("csp %q", csp)
	}
	if rec := anna.do("POST", "/hero/class", "class=wizard&place=0.ford"); rec.Code != 400 {
		t.Errorf("bad class: %d", rec.Code)
	}
	if rec := anna.do("POST", "/hero/class", "class=bow&place=0.ford"); rec.Code != 303 || rec.Header().Get("Location") != "/hero/fight/0.ford" {
		t.Fatalf("class: %d %s", rec.Code, rec.Header().Get("Location"))
	}

	// The fight page carries the seed, the place and the hero.
	rec = anna.do("GET", "/hero/fight/0.ford", "")
	d := fightDataOf(t, rec.Body.String())
	if d.Place.ID != "0.ford" || d.Place.Slot != "weapon" || d.Place.Difficulty != fight.Difficulty("bow", 1) || d.Fight != "boss" ||
		d.Hero.Cls != "bow" || d.Hero.Level != 1 || d.Seed == 0 || d.Kind != "Boss" || d.Rules.Win != 100 {
		t.Fatalf("fight data %+v", d)
	}
	if !strings.Contains(rec.Body.String(), `src="/fight/v/`+fight.Version()+`/fight.js"`) {
		t.Error("no script")
	}

	// Loot must fit the place. A weapon rolled before a class change (in another tab) is
	// renamed for the class, not refused.
	if rec := anna.result("0.ford", `"win":true,"item":{"slot":"boots","name":"Old Boots","rarity":"common","stats":{"speed":0.05}}`); rec.Code != 400 {
		t.Errorf("boots from a weapon place: %d", rec.Code)
	}
	rec = anna.result("0.ford", `"win":true,"item":{"slot":"weapon","name":"Keen Sword","rarity":"common","stats":{"power":0.05}}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"xp":100`) || !strings.Contains(rec.Body.String(), `"level":1`) {
		t.Fatalf("result: %d %s", rec.Code, rec.Body)
	}
	if rec := anna.json("/hero/fight/0.ford/result", fmt.Sprintf(`{"seed":%d,"win":true}`, d.Seed)); rec.Code != 409 {
		t.Errorf("second result: %d", rec.Code)
	}
	if rec := anna.do("GET", "/hero/fight/0.ford", ""); rec.Code != 303 || rec.Header().Get("Location") != "/hero?done=gone&place=0.ford#here" {
		t.Errorf("a taken place: %d %s", rec.Code, rec.Header().Get("Location"))
	}

	// The two turns found the mill and the farm. A loss: no loot, half XP, a level up at 150,
	// and the fog takes the place back.
	if rec := anna.result("0.mill", `"win":false,"item":{"slot":"helmet","name":"Old Hood","rarity":"common","stats":{"power":0.05}}`); rec.Code != 400 {
		t.Errorf("loot from a loss: %d", rec.Code)
	}
	rec = anna.result("0.mill", `"win":false,"log":{"kind":"waves","level":1,"win":false}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"level":2`) || !strings.Contains(rec.Body.String(), `"levelUp":true`) {
		t.Fatalf("loss: %d %s", rec.Code, rec.Body)
	}
	if rec := anna.do("GET", "/hero/fight/0.mill", ""); rec.Code != 303 {
		t.Errorf("a lost place can be fought at once: %d", rec.Code)
	}
	// the fight log keeps the entry as sent: no player, turn or time added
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
	anna.do("POST", "/hero/class", "class=blade")
	seed := fightDataOf(t, anna.do("GET", "/hero/fight/0.ford", "").Body.String()).Seed

	// Every player has their own map: anna's encounter isn't bob's.
	bob := e.signedUp(e.github(), "bob", 12, "bob-gh")
	bob.do("POST", "/hero/class", "class=blade")
	if rec := bob.json("/hero/fight/0.ford/result", fmt.Sprintf(`{"seed":%d,"win":true}`, seed)); rec.Code != 409 {
		t.Errorf("bob fights anna's encounter: %d", rec.Code)
	}
	for id, want := range map[string]int{"nope": 404, "9.ford": 404, "0.nope": 404, "0.camp": 404, "1.milestone": 404, "0.mill": 303, "0.gate": 303, "../../etc": 307} { // 307: the mux cleans ".."
		if rec := anna.do("GET", "/hero/fight/"+id, ""); rec.Code != want {
			t.Errorf("place %q: %d, want %d", id, rec.Code, want)
		}
	}
	// Cross-site posts and signed-out requests.
	evil := e.browser()
	evil.cookies = anna.cookies
	evil.origin = "https://evil.example"
	if rec := evil.json("/hero/fight/0.ford/result", fmt.Sprintf(`{"seed":%d,"win":true}`, seed)); rec.Code != 403 {
		t.Errorf("cross-site result: %d", rec.Code)
	}
	for _, path := range []string{"/hero/class", "/hero/scout"} {
		if rec := evil.do("POST", path, "class=bow&place=0.crypt"); rec.Code != 403 {
			t.Errorf("cross-site %s: %d", path, rec.Code)
		}
	}
	for _, path := range []string{"/hero/fight/0.ford", "/hero"} {
		if rec := e.browser().do("GET", path, ""); rec.Code != 303 {
			t.Errorf("signed out %s: %d", path, rec.Code)
		}
	}
	// Junk bodies and places out of reach change nothing.
	for body, want := range map[string]int{`nope`: 400, `{"win":true}`: 400, `{"seed":SEED,"win":true,"extra":1}`: 400,
		`{"seed":SEED,"win":true,"item":{"slot":"weapon","name":"X Sword","rarity":"common","stats":{"power":9}}}`: 400, `{"seed":7,"win":true}`: 409} {
		if rec := anna.json("/hero/fight/0.ford/result", strings.Replace(body, "SEED", fmt.Sprint(seed), 1)); rec.Code != want {
			t.Errorf("%s: %d, want %d", body, rec.Code, want)
		}
	}
	for place, want := range map[string]int{"0.gate": 409, "2.gate": 409, "0.zzz": 409, "x": 404} {
		if rec := anna.json("/hero/fight/"+place+"/result", `{"seed":1,"win":true}`); rec.Code != want {
			t.Errorf("result at %s: %d, want %d", place, rec.Code, want)
		}
	}
	if rec := anna.result("0.ford", `"win":true`); rec.Code != 200 {
		t.Errorf("place spent by junk: %d", rec.Code)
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

// The game side stays on the owner's page: a public hero shows no level, XP, items or map.
func TestFightsStayPrivate(t *testing.T) {
	e, anna := fightSetup(t)
	anna.do("POST", "/hero/class", "class=bow")
	anna.result("0.ford", `"win":true,"item":{"slot":"weapon","name":"Keen Longbow","rarity":"common","stats":{"power":0.05}}`)
	anna.do("POST", "/hero/public", "public=on")

	own := anna.do("GET", "/hero", "").Body.String() + anna.do("GET", "/hero/me", "").Body.String()
	for _, want := range []string{"Bow · level 1", "100 / 150", "Keen Longbow", "Old Mill", `class="pl taken t-slot s-weapon"`} {
		if !strings.Contains(own, want) {
			t.Errorf("own page lacks %q", want)
		}
	}
	for _, path := range []string{"/h/anna", "/"} {
		body := e.do("GET", path, "").Body.String()
		if !strings.Contains(body, "anna") {
			t.Fatalf("%s doesn't list anna", path)
		}
		for _, leak := range []string{"level", "XP", "Longbow", "Mill", "Margin", `class="map"`, "/hero/fight/"} {
			if strings.Contains(body, leak) {
				t.Errorf("%s shows %q", path, leak)
			}
		}
	}
}

// The agent's turns scout; the player's order says where.
func TestScouting(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	tok := e.join("anna")
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	page := func(q string) string {
		t.Helper()
		rec := anna.do("GET", "/hero"+q, "")
		if rec.Code != 200 {
			t.Fatalf("map: %d", rec.Code)
		}
		return rec.Body.String()
	}
	if b := page(""); !strings.Contains(b, "The Ford") || !strings.Contains(b, "/hero/fight/0.ford") || strings.Contains(b, "<script") {
		t.Errorf("a new player's map:\n%s", b)
	}
	if b := page("?place=0.farm"); !strings.Contains(b, "Scout this way") {
		t.Error("no way to point the hero")
	}
	if rec := anna.do("POST", "/hero/scout", "place=0.farm"); rec.Code != 303 || rec.Header().Get("Location") != "/hero?done=scout&place=0.farm#here" {
		t.Fatalf("scout: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if b := page(""); !strings.Contains(b, "your order") {
		t.Error("the order isn't shown")
	}
	e.report(tok, "p-1")
	b := page("?place=0.farm")
	if !strings.Contains(b, `class="pl found t-slot s-armour`) || strings.Contains(b, "your order") || !strings.Contains(b, "Take a place next to it first") {
		t.Errorf("the turn should find the farm:\n%s", b)
	}
	// the same turn sent again (the hooks do that) finds nothing new
	e.report(tok, "p-1")
	if strings.Contains(page(""), `class="pl found t-slot s-helmet`) {
		t.Error("a turn counted twice")
	}
	// orders that can't be given
	for body, want := range map[string]string{"place=0.ford": "/hero?done=noscout&place=0.ford#here", "place=1.gate": "/hero?done=noscout&place=1.gate#here", "place=": "/hero?done=unscout#here"} {
		if rec := anna.do("POST", "/hero/scout", body); rec.Header().Get("Location") != want {
			t.Errorf("%s: %d %s", body, rec.Code, rec.Header().Get("Location"))
		}
	}
	if rec := anna.do("POST", "/hero/scout", "place=junk!"); rec.Code != 400 {
		t.Errorf("junk place: %d", rec.Code)
	}
	if rec := anna.do("GET", "/hero/world", ""); rec.Code != 303 || rec.Header().Get("Location") != "/hero" {
		t.Errorf("the old world tab: %d", rec.Code)
	}
	for _, q := range []string{"?region=9", "?region=-4", "?region=x", "?place=2.gate", "?place=0.zzz", "?place=%00"} {
		page(q) // never an error
	}
	// deleting the reports keeps the map, and finds in waiting go
	for i := range 6 {
		e.report(tok, fmt.Sprintf("q-%d", i))
	}
	if b := page(""); !strings.Contains(b, "more finds wait") {
		t.Errorf("no finds in waiting:\n%s", b)
	}
	anna.do("POST", "/hero/reports/delete", "")
	if b := page(""); strings.Contains(b, "more finds wait") || !strings.Contains(b, `class="pl found t-slot s-armour`) {
		t.Error("after deleting the reports")
	}
}

// A hero from before the map (step 9) keeps its region; its old turns become finds.
func TestMapForAnOldHero(t *testing.T) {
	e, anna := fightSetup(t)
	p, _ := e.st.PlayerByName(t.Context(), "anna")
	if err := e.st.ChangeMap(t.Context(), p.ID, func(string, int) (string, *store.FightResult, error) {
		return "", &store.FightResult{XP: 900, Opens: 1}, nil
	}); err != nil {
		t.Fatal(err)
	}
	b := anna.do("GET", "/hero", "").Body.String()
	if !strings.Contains(b, "First Milestone") || strings.Count(b, `class="pl found`) != 2 {
		t.Errorf("the second region should be open with both turns' finds: %d", strings.Count(b, `class="pl found`))
	}
	if b := anna.do("GET", "/hero?region=0", "").Body.String(); strings.Count(b, `class="pl taken`) != 5 || strings.Contains(b, "/hero/fight/") {
		t.Errorf("the first region: %d taken", strings.Count(b, `class="pl taken`))
	}
}

// A step 9 database upgrades: fought cards don't come back as finds, the newest ten others do.
func TestUpgradeFromCards(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	tok := e.join("anna")
	anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
	for i := range 16 {
		e.report(tok, fmt.Sprintf("u-%02d", i))
	}
	db, err := sql.Open("sqlite", e.db)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{
		`INSERT INTO card_results SELECT p.id, r.session, r.turn, 1 FROM reports r, players p WHERE p.name = 'anna' AND r.turn IN ('u-13', 'u-14', 'u-15')`,
		"DROP TABLE maps", "DROP TABLE guild_chunks", "DROP TABLE guilds", "ALTER TABLE players DROP COLUMN guild",
		"PRAGMA user_version = 9"} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	if e.srv.store, err = store.Open(e.db); err != nil {
		t.Fatal(err)
	}
	defer e.srv.store.Close()
	for range 2 { // the second look must not bring anything back
		anna.do("GET", "/hero", "")
	}
	var raw string
	if err := db.QueryRow("SELECT state FROM maps").Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var st world.State
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		t.Fatal(err)
	}
	found := len(st.Waiting) - 1 // the first place's own encounter is no turn's
	for _, b := range st.Boards {
		found += len(b.Found)
	}
	if found != 10 || len(st.Used) != 16 {
		t.Errorf("%d finds, %d turns used: %s", found, len(st.Used), raw)
	}
}

// Playing the first region through opens the second; passives follow the level.
func TestRegionsAndPassivesRoutes(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	tok := e.join("anna")
	anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
	anna.do("POST", "/hero/class", "class=blade")
	p, _ := e.st.PlayerByName(t.Context(), "anna")
	for i := range 9 {
		e.report(tok, fmt.Sprintf("r-%d", i))
	}
	for _, k := range []string{"ford", "mill", "crypt", "farm", "orchard", "tower"} {
		if k == "crypt" { // needs the farm
			if rec := anna.do("GET", "/hero/fight/0.crypt", ""); rec.Code != 303 {
				t.Errorf("crypt before the farm: %d", rec.Code)
			}
			continue
		}
		if rec := anna.result("0."+k, `"win":true`); rec.Code != 200 {
			t.Fatalf("%s: %d %s", k, rec.Code, rec.Body)
		}
	}
	d := fightDataOf(t, anna.do("GET", "/hero/fight/0.crypt", "").Body.String())
	if d.Place.Cond != "fog" || d.Place.Type != "hard" {
		t.Errorf("the crypt: %+v", d.Place)
	}
	d = fightDataOf(t, anna.do("GET", "/hero/fight/0.gate", "").Body.String())
	if d.Fight != "boss" || d.Twist != "" || d.Place.Name != "Warden of the Margin" || d.Place.Sprite == "" || d.Place.Loot != 4 {
		t.Errorf("the gatekeeper: %+v", d)
	}
	rec := anna.result("0.gate", `"win":true,"item":{"slot":"boots","name":"Old Boots","rarity":"common","stats":{"power":0.07}}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"opened":"The Deprecated Road"`) {
		t.Fatalf("gate: %d %s", rec.Code, rec.Body)
	}
	if rec := anna.json("/hero/fight/0.gate/result", fmt.Sprintf(`{"seed":%d,"win":true}`, d.Seed)); rec.Code != 409 {
		t.Errorf("the gatekeeper beaten twice: %d", rec.Code)
	}
	if h, _ := e.st.HeroState(t.Context(), p.ID); h.Region != 1 || h.XP != 600 {
		t.Fatalf("after the gate: %+v", h)
	}
	if page := anna.do("GET", "/hero", "").Body.String(); !strings.Contains(page, "The Deprecated Knight") {
		t.Error("the map doesn't show the next region")
	}

	// Passives: not before level 5, then once, and they reach the fight page.
	gain := func(xp int) {
		t.Helper()
		if err := e.st.ChangeMap(t.Context(), p.ID, func(string, int) (string, *store.FightResult, error) {
			return "", &store.FightResult{XP: xp}, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	if rec := anna.do("POST", "/hero/passive", "passive=iron"); rec.Code != 400 {
		t.Errorf("passive at level 4: %d", rec.Code)
	}
	gain(300) // 900: level 5
	if page := anna.do("GET", "/hero/me", "").Body.String(); !strings.Contains(page, "Level 5: pick a passive") || !strings.Contains(page, `value="cleaver"`) {
		t.Errorf("no passive pick at level 5")
	}
	if rec := anna.do("POST", "/hero/passive", "passive=eagle"); rec.Code != 400 {
		t.Errorf("another class's passive: %d", rec.Code)
	}
	if rec := anna.do("POST", "/hero/passive", "passive=thick"); rec.Code != 400 {
		t.Errorf("a level-10 passive at 5: %d", rec.Code)
	}
	gain(2000) // level 10, but the level-5 pick comes first
	if rec := anna.do("POST", "/hero/passive", "passive=thick"); rec.Code != 400 {
		t.Errorf("level-10 pick before level 5's: %d", rec.Code)
	}
	if rec := anna.do("POST", "/hero/passive", "passive=iron"); rec.Code != 303 || rec.Header().Get("Location") != "/hero/me?done=passive" {
		t.Fatalf("pick: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := anna.do("POST", "/hero/passive", "passive=cleaver"); rec.Header().Get("Location") != "/hero/me?done=picked" {
		t.Errorf("second pick: %s", rec.Header().Get("Location"))
	}
	if d := fightDataOf(t, anna.do("GET", "/hero/fight/0.crypt", "").Body.String()); len(d.Hero.Passives) != 1 || d.Hero.Passives[0] != "iron" {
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

// Two results for one encounter at the same time: one counts.
func TestFightTwoTabs(t *testing.T) {
	e, anna := fightSetup(t)
	anna.do("POST", "/hero/class", "class=bow")
	seed := fightDataOf(t, anna.do("GET", "/hero/fight/0.ford", "").Body.String()).Seed
	codes := make(chan int, 4)
	for range cap(codes) {
		req := e.req("POST", "/hero/fight/0.ford/result", fmt.Sprintf(`{"seed":%d,"win":true}`, seed))
		req.Header.Set("Origin", anna.origin)
		for _, c := range anna.cookies {
			req.AddCookie(c)
		}
		go func() { codes <- e.serve(req).Code }()
	}
	won := 0
	for range cap(codes) {
		if c := <-codes; c == 200 {
			won++
		} else if c != 409 {
			t.Errorf("code %d", c)
		}
	}
	p, _ := e.st.PlayerByName(t.Context(), "anna")
	if h, _ := e.st.HeroState(t.Context(), p.ID); won != 1 || h.XP != 100 {
		t.Errorf("%d results counted, %d XP", won, h.XP)
	}
}

// The conditions' names are written in Go (the map) and in run.js (the fight): keep them equal.
func TestConditionNames(t *testing.T) {
	js, err := fs.ReadFile(fight.Static(), "run.js")
	if err != nil {
		t.Fatal(err)
	}
	for id, c := range condNames {
		if want := fmt.Sprintf(`%s: { name: %q, about: %q`, id, c[0], c[1]); !strings.Contains(string(js), want) {
			t.Errorf("run.js lacks %s", want)
		}
	}
}

// A map saved with nothing found on it must take the next turn's find.
func TestTurnAfterTheFirstFight(t *testing.T) {
	for _, win := range []bool{true, false} {
		e := newEnv(t)
		e.srv.Dev = false
		tok := e.join("anna")
		anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
		anna.do("POST", "/hero/class", "class=bow")
		if rec := anna.result("0.ford", fmt.Sprintf(`"win":%v`, win)); rec.Code != 200 {
			t.Fatalf("ford: %d", rec.Code)
		}
		e.report(tok, "p-1")
		if rec := anna.do("GET", "/hero", ""); rec.Code != 200 || strings.Count(rec.Body.String(), `class="pl found`) != 1 {
			t.Errorf("win %v: %d", win, rec.Code)
		}
	}
	// the same for a hero whose old regions are behind it
	for region := 1; region <= 2; region++ {
		e := newEnv(t)
		e.srv.Dev = false
		tok := e.join("anna")
		anna := e.signedUp(e.github(), "anna", 11, "anna-gh")
		p, _ := e.st.PlayerByName(t.Context(), "anna")
		if err := e.st.ChangeMap(t.Context(), p.ID, func(string, int) (string, *store.FightResult, error) {
			return "", &store.FightResult{XP: 900, Opens: region}, nil
		}); err != nil {
			t.Fatal(err)
		}
		anna.do("GET", "/hero", "")
		e.report(tok, "p-1")
		if rec := anna.do("GET", "/hero", ""); rec.Code != 200 || strings.Count(rec.Body.String(), `class="pl found`) != 1 {
			t.Errorf("region %d: %d", region, rec.Code)
		}
	}
}

// The hook sends each turn again with the next: after a delete it must not scout twice.
func TestDeletedTurnSentAgain(t *testing.T) {
	e, anna := fightSetup(t)
	anna.do("GET", "/hero", "")
	anna.do("POST", "/hero/reports/delete", "")
	before := strings.Count(anna.do("GET", "/hero", "").Body.String(), `class="pl found`)
	e.report(e.tokens["anna"], "p-2")
	if n := strings.Count(anna.do("GET", "/hero", "").Body.String(), `class="pl found`); n != before {
		t.Errorf("%d places found, then %d", before, n)
	}
}

// A reason that no longer fits what stands at a place isn't shown.
func TestReasonFitsTheFind(t *testing.T) {
	hv := heroView{cards: []pageCard{{ID: "x", Fight: "swarm", Twist: "Waves", Reason: "why"}}}
	for f, want := range map[world.Find]string{{Ref: "x", Kind: "swarm", Twist: "waves"}: "why", {Ref: "x", Kind: "boss"}: "", {Ref: "x", Kind: "swarm"}: "", {Kind: "swarm"}: ""} {
		if got := hv.reason(f); got != want {
			t.Errorf("%+v: %q, want %q", f, got, want)
		}
	}
}
