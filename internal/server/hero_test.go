package server

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mcbulazs/tokenworks/internal/auth"
)

var reInstallIn = regexp.MustCompile(`aoc_[a-z0-9]+`)

func TestAddComputer(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	e.srv.PublicURL = "http://example.com"
	gh := e.github()
	anna := e.signedUp(gh, "anna", 11, "anna-gh")

	body := anna.do("GET", "/hero/account", "").Body.String()
	if !strings.Contains(body, "add the computer you code on") || strings.Contains(body, "aoc_") {
		t.Errorf("empty page:\n%s", body)
	}
	rec := anna.do("POST", "/hero/machines/new", "")
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("add: %d %v", rec.Code, rec.Header())
	}
	body = rec.Body.String()
	code := reInstallIn.FindString(body)
	if code == "" {
		t.Fatalf("no code:\n%s", body)
	}
	for _, want := range []string{
		"curl -fsSL http://example.com/install.sh | bash -s -- " + code,
		"&amp; ([scriptblock]::Create((irm http://example.com/install.ps1))) " + code,
		"works once", "1 hour"} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	// A reload shows no code: it is kept only as a hash.
	if strings.Contains(anna.do("GET", "/hero/account", "").Body.String(), "aoc_") {
		t.Error("code shown again")
	}
	ctx := context.Background()
	h := e.srv.hasher
	j, err := e.st.JoinWithInstallCode(ctx, h.Hash(code), h.Hash(auth.NewToken()), e.now.Add(59*time.Minute))
	if err != nil || j.Player.Name != "anna" || j.Machine != "anna-1" {
		t.Fatalf("join: %+v %v", j, err)
	}
	if body := anna.do("GET", "/hero/account", "").Body.String(); !strings.Contains(body, "anna-1") || !strings.Contains(body, "/hero/machines/") {
		t.Error("new computer not listed with Remove")
	}
	// A second code expires after an hour.
	code2 := reInstallIn.FindString(anna.do("POST", "/hero/machines/new", "").Body.String())
	if _, err := e.st.JoinWithInstallCode(ctx, h.Hash(code2), h.Hash(auth.NewToken()), e.now.Add(time.Hour)); err == nil {
		t.Error("code worked at 1h")
	}
}

func TestRemoveComputer(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	annaTok := e.join("anna")
	bobTok := e.join("bob")
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	e.signedUp(gh, "bob", 22, "bob-gh")
	ctx := context.Background()
	ap, _ := e.st.PlayerByGitHubID(ctx, 11)
	bp, _ := e.st.PlayerByGitHubID(ctx, 22)
	am, _ := e.st.PlayerMachines(ctx, ap.ID)
	bm, _ := e.st.PlayerMachines(ctx, bp.ID)
	if len(am) != 1 || len(bm) != 1 {
		t.Fatalf("machines %v %v", am, bm)
	}
	idPath := func(id int64) string { return "/hero/machines/" + strings.TrimSpace(string(rune('0'+id))) + "/remove" }
	if am[0].ID > 9 || bm[0].ID > 9 {
		t.Fatal("test assumes single-digit ids")
	}
	if rec := anna.do("POST", idPath(bm[0].ID), ""); rec.Code != 404 {
		t.Errorf("bob's machine: %d", rec.Code)
	}
	if rr := e.postReport(bobTok, with("machine", `"bob-1"`)); rr.Code != 200 {
		t.Errorf("bob's token after anna's attempt: %d", rr.Code)
	}
	if rec := anna.do("POST", "/hero/machines/x/remove", ""); rec.Code != 404 {
		t.Errorf("bad id: %d", rec.Code)
	}
	rec := anna.do("POST", idPath(am[0].ID), "")
	if rec.Code != 303 || rec.Header().Get("Location") != "/hero/account?done=removed" {
		t.Fatalf("remove: %d %v", rec.Code, rec.Header())
	}
	body := anna.do("GET", "/hero/account?done=removed", "").Body.String()
	if strings.Contains(body, "anna-1") || !strings.Contains(body, "stays on your map") {
		t.Errorf("after remove:\n%s", body)
	}
	if rr := e.postReport(annaTok, with("machine", `"anna-1"`)); rr.Code != 401 {
		t.Errorf("revoked token: %d", rr.Code)
	}
	if rec := anna.do("POST", idPath(am[0].ID), ""); rec.Code != 404 {
		t.Errorf("remove twice: %d", rec.Code)
	}
}

func TestPublicHero(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	annaTok := e.join("anna")
	e.join("bob")
	zed := e.signedUp(gh, "zed", 33, "zed-gh-login")
	anna := e.signedUp(gh, "anna", 11, "anna-gh-login")
	bob := e.signedUp(gh, "bob", 22, "bob-gh-login")
	if rr := e.postReport(annaTok, with("machine", `"anna-1"`)); rr.Code != 200 {
		t.Fatal(rr.Body)
	}
	_ = bob

	// Everyone is private at first: the same 404 as for a name that doesn't exist.
	priv, none := e.do("GET", "/h/anna", ""), e.do("GET", "/h/nobody", "")
	if priv.Code != 404 || none.Code != 404 || priv.Body.String() != none.Body.String() || priv.Header().Get("Content-Type") != none.Header().Get("Content-Type") {
		t.Fatalf("private vs unknown: %d %q / %d %q", priv.Code, priv.Body, none.Code, none.Body)
	}
	if rec := e.do("GET", "/h/Bad..Name", ""); rec.Code != 404 {
		t.Errorf("bad name: %d", rec.Code)
	}
	if strings.Contains(e.do("GET", "/", "").Body.String(), "Heroes") {
		t.Error("heroes section with no public hero")
	}

	// Toggle on (zed and anna), look at the public page.
	for _, b := range []*browser{zed, anna} {
		if rec := b.do("POST", "/hero/public", "public=on"); rec.Code != 303 || rec.Header().Get("Location") != "/hero/account?done=public" {
			t.Fatalf("public on: %d %v", rec.Code, rec.Header())
		}
	}
	if body := anna.do("GET", "/hero/account", "").Body.String(); !strings.Contains(body, "checked") || !strings.Contains(body, "/h/anna") {
		t.Error("checkbox not checked")
	}
	rec := e.do("GET", "/h/anna", "")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "<h1>anna</h1>") || !strings.Contains(body, "<svg") || !strings.Contains(body, "<ul>") {
		t.Fatalf("public page: %d\n%s", rec.Code, body)
	}
	// Nothing of the work, the machines or the account (in the page, not its stylesheet).
	_, body, _ = strings.Cut(body, "</head>")
	for _, bad := range []string{"anna-1", "anna-gh-login", "p-1", "2026", "UTC", `class="card`, "report", "Training", "computer", "Remove", "11", "tokens", "a50df38e", "Reason"} {
		if strings.Contains(body, bad) {
			t.Errorf("public page contains %q", bad)
		}
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("cache header")
	}
	// Home: public ones only, alphabetical, plain links.
	home := e.do("GET", "/", "").Body.String()
	ia, iz := strings.Index(home, `<a href="/h/anna">`), strings.Index(home, `<a href="/h/zed">`)
	if ia < 0 || iz < 0 || ia > iz || strings.Contains(home, "/h/bob") {
		t.Errorf("home heroes:\n%s", home)
	}
	if strings.Contains(home, "gh-login") {
		t.Error("home shows a GitHub login")
	}

	// Toggle off: back to 404 and off the list.
	if rec := anna.do("POST", "/hero/public", ""); rec.Code != 303 {
		t.Fatal(rec.Code)
	}
	if rec := e.do("GET", "/h/anna", ""); rec.Code != 404 {
		t.Errorf("after off: %d", rec.Code)
	}
	if strings.Contains(e.do("GET", "/", "").Body.String(), "/h/anna") {
		t.Error("still listed")
	}
}

func TestHeroPostsGuarded(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	e.join("anna")
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	paths := []string{"/hero/machines/new", "/hero/machines/1/remove", "/hero/public"}
	for _, p := range paths {
		anna.origin = "https://evil.example"
		if rec := anna.do("POST", p, "public=on"); rec.Code != 403 {
			t.Errorf("cross-site %s: %d", p, rec.Code)
		}
		anna.origin = "http://example.com"
		out := e.browser() // not signed in
		if rec := out.do("POST", p, "public=on"); rec.Code != 303 || rec.Header().Get("Location") != "/" {
			t.Errorf("signed out %s: %d %v", p, rec.Code, rec.Header())
		}
	}
	ap, _ := e.st.PlayerByGitHubID(context.Background(), 11)
	if ap.Public {
		t.Error("cross-site or signed-out POST changed the hero")
	}
}

// A public hero must not drift to the middle while its owner is away: the personality
// window ends at the latest turn, so the page is the same a day or 20 days later.
func TestPublicHeroDoesNotDrift(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	tok := e.join("anna")
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	anna.do("POST", "/hero/public", "public=on")
	e.join("bob")
	bob := e.signedUp(gh, "bob", 22, "bob-gh")
	bob.do("POST", "/hero/public", "public=on")

	// No reports at all: still forming.
	if body := e.do("GET", "/h/bob", "").Body.String(); !strings.Contains(body, "Still forming") {
		t.Errorf("no reports:\n%s", body)
	}
	for i := 0; i < 30; i++ {
		end := e.now.Add(-time.Hour - time.Duration(i)*time.Minute).UTC()
		b := with("turn", fmt.Sprintf(`"p-%d"`, i))
		b = withKV(b, "machine", `"anna-1"`)
		b = withKV(b, "end", `"`+end.Format(time.RFC3339)+`"`)
		b = withKV(b, "start", `"`+end.Add(-time.Minute).Format(time.RFC3339)+`"`)
		b = withKV(b, "calls", `{"read":0,"search":0,"web":0,"edit":12,"shell_look":0,"shell_do":12,"agent":0,"other":0}`)
		b = withKV(b, "failed", "0")
		if rr := e.postReport(tok, b); rr.Code != 200 {
			t.Fatal(rr.Body)
		}
	}
	e.now = e.now.Add(7 * 24 * time.Hour) // into next week: the public page shows last week's turns
	day1 := e.do("GET", "/h/anna", "").Body.String()
	if strings.Contains(day1, "<b>Balanced</b>") || strings.Contains(day1, "Still forming") {
		t.Fatalf("fresh hero should have a corner:\n%s", day1)
	}
	e.now = e.now.Add(20 * 24 * time.Hour)
	day20 := e.do("GET", "/h/anna", "").Body.String()
	if day1 != day20 {
		t.Errorf("public page changed with time:\n%s\n---\n%s", day1, day20)
	}
}

// The public page moves at most once a week (turns before Monday 00:00 UTC), so reloading
// /h/<name> can't show when its owner works.
func TestPublicHeroWeekly(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	tok := e.join("anna")
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	anna.do("POST", "/hero/public", "public=on")
	send := func(first int, calls string) {
		t.Helper()
		for i := first; i < first+30; i++ {
			end := e.now.Add(-time.Hour - time.Duration(i-first)*time.Minute).UTC()
			b := with("turn", fmt.Sprintf(`"p-%d"`, i))
			b = withKV(b, "machine", `"anna-1"`)
			b = withKV(b, "end", `"`+end.Format(time.RFC3339)+`"`)
			b = withKV(b, "start", `"`+end.Add(-time.Minute).Format(time.RFC3339)+`"`)
			b = withKV(b, "calls", calls)
			b = withKV(b, "failed", "0")
			if rr := e.postReport(tok, b); rr.Code != 200 {
				t.Fatal(rr.Body)
			}
		}
	}
	doer := `{"read":0,"search":0,"web":0,"edit":12,"shell_look":0,"shell_do":12,"agent":0,"other":0}`
	looker := `{"read":12,"search":12,"web":0,"edit":0,"shell_look":12,"shell_do":0,"agent":0,"other":0}`
	e.now = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC) // a Wednesday
	send(0, doer)
	if own := anna.do("GET", "/hero/me", "").Body.String(); strings.Contains(own, "Still forming") {
		t.Fatal("the owner's page should show this week's turns")
	}
	pub := func() string { return e.do("GET", "/h/anna", "").Body.String() }
	if body := pub(); !strings.Contains(body, "Still forming") {
		t.Errorf("this week's turns on the public page:\n%s", body)
	}
	e.now = time.Date(2026, 12, 20, 23, 59, 0, 0, time.UTC) // Sunday night: still the same week
	if body := pub(); !strings.Contains(body, "Still forming") {
		t.Errorf("Sunday:\n%s", body)
	}
	e.now = time.Date(2026, 12, 21, 0, 30, 0, 0, time.UTC) // Monday
	monday := pub()
	if strings.Contains(monday, "Still forming") {
		t.Fatalf("Monday should show last week's turns:\n%s", monday)
	}
	// New turns of the opposite kind this week leave the public page as it was.
	e.now = e.now.Add(3 * time.Hour)
	send(100, looker)
	if body := pub(); body != monday {
		t.Errorf("public page moved with this week's turns:\n%s\n---\n%s", monday, body)
	}
	if own := anna.do("GET", "/hero/me", "").Body.String(); strings.Contains(own, "Still forming") {
		t.Fatal("owner page")
	}
}

func TestPublicCut(t *testing.T) {
	for _, c := range []struct{ now, want string }{
		{"2026-12-21T00:00:00Z", "2026-12-21T00:00:00Z"}, // Monday midnight is the cut itself
		{"2026-12-20T23:59:59Z", "2026-12-14T00:00:00Z"}, // Sunday
		{"2026-12-16T12:00:00Z", "2026-12-14T00:00:00Z"}, // Wednesday
		{"2027-01-02T08:00:00Z", "2026-12-28T00:00:00Z"}, // over the new year
	} {
		now, _ := time.Parse(time.RFC3339, c.now)
		if got := publicCut(now).Format(time.RFC3339); got != c.want {
			t.Errorf("publicCut(%s) = %s, want %s", c.now, got, c.want)
		}
	}
}

func withKV(body, key, value string) string {
	var m map[string]json.RawMessage
	json.Unmarshal([]byte(body), &m)
	m[key] = json.RawMessage(value)
	b, _ := json.Marshal(m)
	return string(b)
}
