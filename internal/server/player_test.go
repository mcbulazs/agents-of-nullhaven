package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/time/rate"

	"github.com/mcbulazs/tokenworks/internal/ghauth"
	"github.com/mcbulazs/tokenworks/internal/store"
)

// fakeGitHub is a GitHub that signs in whoever it is told to.
type fakeGitHub struct {
	id    int64
	login string
	fail  bool
	hits  int // token exchanges
}

func (e *env) github() *fakeGitHub {
	f := &fakeGitHub{}
	e.srv.joins = rate.NewLimiter(rate.Inf, 1) // the test clock never advances
	e.srv.signins = rate.NewLimiter(rate.Inf, 1)
	e.srv.pages = rate.NewLimiter(rate.Inf, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		f.hits++
		if f.fail {
			http.Error(w, "boom secret-detail", 500)
			return
		}
		w.Write([]byte(`{"access_token":"gho_x"}`))
	})
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"id": f.id, "login": f.login})
	})
	ts := httptest.NewServer(mux)
	e.t.Cleanup(ts.Close)
	e.srv.GitHub = &ghauth.Client{ClientID: "cid", ClientSecret: "sec",
		AuthorizeURL: ts.URL + "/authorize", TokenURL: ts.URL + "/token", APIURL: ts.URL}
	return f
}

// browser keeps cookies between requests.
type browser struct {
	e       *env
	cookies map[string]*http.Cookie
	origin  string // sent on POSTs when set
}

func (e *env) browser() *browser {
	return &browser{e: e, cookies: map[string]*http.Cookie{}, origin: "http://example.com"}
}

func (b *browser) do(method, path, body string) *httptest.ResponseRecorder {
	req := b.e.req(method, path, body)
	if method == "POST" {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if b.origin != "" {
			req.Header.Set("Origin", b.origin)
		}
	}
	for _, c := range b.cookies {
		req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}
	return b.take(b.e.serve(req))
}

func (b *browser) take(rec *httptest.ResponseRecorder) *httptest.ResponseRecorder {
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 || c.Value == "" {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c
		}
	}
	return rec
}

// signIn runs the whole flow: optional invite page, /login, GitHub, callback. It returns
// the callback's answer.
func (b *browser) signIn(invite string) *httptest.ResponseRecorder {
	b.e.t.Helper()
	if invite != "" {
		if rec := b.do("GET", "/invite/"+invite, ""); rec.Code != 200 {
			b.e.t.Fatalf("invite page: %d", rec.Code)
		}
	}
	rec := b.do("GET", "/login", "")
	if rec.Code != 302 {
		b.e.t.Fatalf("login: %d %s", rec.Code, rec.Body)
	}
	loc, _ := url.Parse(rec.Header().Get("Location"))
	return b.do("GET", "/auth/github/callback?code=abc&state="+url.QueryEscape(loc.Query().Get("state")), "")
}

// signedUp makes a player with an invite and returns their browser, signed in.
func (e *env) signedUp(gh *fakeGitHub, name string, id int64, login string) *browser {
	e.t.Helper()
	gh.id, gh.login = id, login
	b := e.browser()
	rec := b.signIn(e.invite(name))
	if rec.Code != 303 || rec.Header().Get("Location") != "/hero" {
		e.t.Fatalf("sign up %s: %d %s", name, rec.Code, rec.Body)
	}
	return b
}

// installCode makes an install code for the player (made if new, by an invite) and returns it.
func (e *env) installCode(name string, ttl time.Duration) string {
	e.t.Helper()
	ctx := context.Background()
	find := func() (int64, bool) {
		ps, _ := e.st.Players(ctx)
		for _, p := range ps {
			if p.Name == name {
				return p.ID, true
			}
		}
		return 0, false
	}
	id, ok := find()
	if !ok {
		e.invite(name)
		id, _ = find()
	}
	e.codes++
	code := fmt.Sprintf("aoc_%s%04d", strings.Repeat(name[:1], 20), e.codes)
	if err := e.st.CreateInstallCode(ctx, id, e.srv.hasher.Hash(code), e.now, e.now.Add(ttl)); err != nil {
		e.t.Fatal(err)
	}
	return code
}

// join makes a machine for the player (they must not have a GitHub account yet, unless they
// exist already) and returns its token.
func (e *env) join(name string) string {
	e.t.Helper()
	rec := e.do("POST", "/api/join", `{"code":"`+e.installCode(name, time.Hour)+`"}`)
	var out struct{ Token string }
	json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != 200 {
		e.t.Fatalf("join %s: %d %s", name, rec.Code, rec.Body)
	}
	return out.Token
}

func (e *env) inviteCode(name, code string, ttl time.Duration) {
	e.t.Helper()
	if _, err := e.st.AddInvite(context.Background(), name, e.srv.hasher.Hash(code), e.now, e.now.Add(ttl)); err != nil {
		e.t.Fatal(err)
	}
}

func TestSignUpAndHero(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	e.srv.Operator = "Op Erator"
	e.srv.ProtoURL = "/proto/"
	gh := e.github()
	annaTok := e.join("anna") // her computer exists first; the invite later binds the hero
	bobTok := e.join("bob")
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	bob := e.signedUp(gh, "bob", 22, "bob-gh")

	rec := anna.do("GET", "/hero", "")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Training") || !strings.Contains(body, "@anna-gh") || !strings.Contains(body, `action="/logout"`) {
		t.Fatalf("empty hero page: %d\n%s", rec.Code, body)
	}
	if strings.Contains(body, "/p/") || strings.Contains(body, "pl_") {
		t.Error("hero page still prints a page link")
	}

	for _, turn := range []string{"p-1", "p-2"} {
		if rr := e.postReport(annaTok, strings.Replace(with("machine", `"anna-1"`), `"p-1"`, `"`+turn+`"`, 1)); rr.Code != 200 {
			t.Fatalf("anna report: %d %s", rr.Code, rr.Body)
		}
	}
	if rr := e.postReport(bobTok, strings.Replace(with("machine", `"bob-1"`), `"a50df38e-1111"`, `"b0b5e55"`, 1)); rr.Code != 200 {
		t.Fatalf("bob report: %d %s", rr.Code, rr.Body)
	}

	body = anna.do("GET", "/hero", "").Body.String()
	for _, want := range []string{"anna's hero", "class=\"card k-", "Op Erator", "/proto/", "2 reports", `&#34;turn&#34;:&#34;p-2&#34;`, "anna-1"} {
		if !strings.Contains(body, want) {
			t.Errorf("anna's page lacks %q", want)
		}
	}
	if strings.Contains(body, "b0b5e55") || strings.Contains(body, "bob") {
		t.Error("anna's cookie shows bob's data")
	}
	if b := bob.do("GET", "/hero", "").Body.String(); !strings.Contains(b, "bob's hero") || !strings.Contains(b, "1 reports") || strings.Contains(b, "anna") {
		t.Error("bob's page is wrong")
	}

	// Old page links are gone.
	for _, p := range []string{"/p/pl_nope", "/p/x", "/p/"} {
		if rec := e.do("GET", p, ""); rec.Code != 404 {
			t.Errorf("GET %s: %d, want 404", p, rec.Code)
		}
	}

	// Delete my reports: anna's go, bob's stay, anna can still post.
	rec = anna.do("POST", "/hero/reports/delete", "")
	if rec.Code != 303 || rec.Header().Get("Location") != "/hero?done=reports" {
		t.Fatalf("delete reports: %d %v", rec.Code, rec.Header())
	}
	if body := anna.do("GET", "/hero?done=reports", "").Body.String(); !strings.Contains(body, "0 reports") || !strings.Contains(body, "are deleted") {
		t.Error("reports still listed after delete")
	}
	if body := bob.do("GET", "/hero", "").Body.String(); !strings.Contains(body, "1 reports") {
		t.Error("bob's report went with anna's")
	}

	// Leave: needs the box ticked; then everything, the cookie and the token are gone.
	if rec := anna.do("POST", "/hero/leave", ""); rec.Code != 400 {
		t.Fatalf("leave without confirm: %d", rec.Code)
	}
	old := anna.cookies[cookieLogin].Value
	if rec := anna.do("POST", "/hero/leave", "confirm=yes"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Everything is deleted") {
		t.Fatalf("leave: %d %s", rec.Code, rec.Body)
	}
	if _, ok := anna.cookies[cookieLogin]; ok {
		t.Error("login cookie not cleared on leave")
	}
	stale := e.browser()
	stale.cookies[cookieLogin] = &http.Cookie{Name: cookieLogin, Value: old}
	if rec := stale.do("GET", "/hero", ""); rec.Code != 303 {
		t.Errorf("old cookie after leave: %d", rec.Code)
	}
	if _, err := e.st.PlayerByGitHubID(context.Background(), 11); err == nil {
		t.Error("github id kept after leave")
	}
	if rr := e.postReport(annaTok, with("machine", `"anna-1"`)); rr.Code != 401 {
		t.Errorf("token after leave: %d", rr.Code)
	}
}

func TestReturnVisitAndRename(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	e.signedUp(gh, "anna", 11, "anna-old")
	gh.login = "anna-new"
	again := e.browser() // another browser, no invite
	if rec := again.signIn(""); rec.Code != 303 || rec.Header().Get("Location") != "/hero" {
		t.Fatalf("return visit: %d %s", rec.Code, rec.Body)
	}
	if body := again.do("GET", "/hero", "").Body.String(); !strings.Contains(body, "@anna-new") || !strings.Contains(body, "anna's hero") {
		t.Errorf("hero after rename:\n%s", body)
	}
	p, _ := e.st.PlayerByGitHubID(context.Background(), 11)
	if p.GitHubLogin != "anna-new" {
		t.Errorf("login %q", p.GitHubLogin)
	}
}

func TestInviteOnly(t *testing.T) {
	e := newEnv(t)
	gh := e.github()
	gh.id, gh.login = 99, "stranger"
	b := e.browser()
	rec := b.signIn("")
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "invite-only") {
		t.Fatalf("stranger: %d %s", rec.Code, rec.Body)
	}
	if _, ok := b.cookies[cookieLogin]; ok {
		t.Error("login cookie set for a stranger")
	}
	if ps, _ := e.st.Players(context.Background()); len(ps) != 0 {
		t.Errorf("players created: %v", ps)
	}
	if _, err := e.st.PlayerByGitHubID(context.Background(), 99); err == nil {
		t.Error("stranger stored")
	}
}

func TestBadInvites(t *testing.T) {
	e := newEnv(t)
	gh := e.github()
	code := e.invite("anna")
	e.signedUp(gh, "x", 1, "someone") // unrelated, makes the server non-empty
	e.inviteCode("carl", "aon_"+strings.Repeat("e", 26), time.Hour)

	gh.id, gh.login = 5, "newcomer"
	// Spent: anna's invite was used by signedUp? no: use it once, then again.
	if rec := e.browser().signIn(code); rec.Code != 303 {
		t.Fatalf("first use: %d %s", rec.Code, rec.Body)
	}
	gh.id, gh.login = 6, "second"
	if rec := e.browser().signIn(code); rec.Code != 410 || !strings.Contains(rec.Body.String(), "used or has expired") {
		t.Errorf("spent invite: %d %s", rec.Code, rec.Body)
	}
	// Expired.
	e.now = e.now.Add(2 * time.Hour)
	if rec := e.browser().signIn("aon_" + strings.Repeat("e", 26)); rec.Code != 410 {
		t.Errorf("expired invite: %d", rec.Code)
	}
	// Unknown.
	if rec := e.browser().signIn("aon_" + strings.Repeat("z", 26)); rec.Code != 410 {
		t.Errorf("unknown invite: %d", rec.Code)
	}
	if _, err := e.st.PlayerByGitHubID(context.Background(), 6); err == nil {
		t.Error("account made from a bad invite")
	}
}

func TestInvitePageSpendsNothing(t *testing.T) {
	e := newEnv(t)
	e.srv.PublicURL = "https://aon.example.com"
	code := e.invite("anna")
	rec := e.do("GET", "/invite/"+code, "")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "You're invited to Agents of Nullhaven") || !strings.Contains(body, `href="/login"`) || !strings.Contains(body, "GitHub") {
		t.Fatalf("invite page: %d\n%s", rec.Code, body)
	}
	if !strings.Contains(strings.Join(rec.Header().Values("Set-Cookie"), ";"), cookieInvite+"="+code) {
		t.Error("invite cookie not set")
	}
	if rec := e.do("GET", "/invite/nope", ""); rec.Code != 404 {
		t.Errorf("bad code: %d", rec.Code)
	}
	if rec := e.do("GET", "/invite/aon_"+strings.Repeat("z", 26), ""); rec.Code != 200 {
		t.Errorf("unknown but well-formed code: %d (no oracle)", rec.Code)
	}
	// Still usable.
	gh := e.github()
	gh.id, gh.login = 1, "anna-gh"
	if rec := e.browser().signIn(code); rec.Code != 303 {
		t.Fatalf("invite after the page was opened: %d %s", rec.Code, rec.Body)
	}
}

func TestStateAndGitHubErrors(t *testing.T) {
	e := newEnv(t)
	gh := e.github()
	gh.id, gh.login = 1, "anna-gh"
	e.invite("anna")

	// Missing or wrong state: 400, GitHub never called.
	b := e.browser()
	for _, path := range []string{"/auth/github/callback?code=abc", "/auth/github/callback?code=abc&state=zzz"} {
		if rec := b.do("GET", path, ""); rec.Code != 400 {
			t.Errorf("%s without cookie: %d", path, rec.Code)
		}
	}
	rec := b.do("GET", "/login", "")
	if rec.Code != 302 || !strings.HasPrefix(rec.Header().Get("Location"), e.srv.GitHub.AuthorizeURL) {
		t.Fatalf("login: %d %v", rec.Code, rec.Header())
	}
	loc, _ := url.Parse(rec.Header().Get("Location"))
	if loc.Query().Get("redirect_uri") != "http://example.com/auth/github/callback" {
		t.Errorf("redirect_uri %q", loc.Query().Get("redirect_uri"))
	}
	state := loc.Query().Get("state")
	if rec := b.do("GET", "/auth/github/callback?code=abc&state=other", ""); rec.Code != 400 {
		t.Errorf("wrong state: %d", rec.Code)
	}
	// The state was spent by that try.
	if rec := b.do("GET", "/auth/github/callback?code=abc&state="+state, ""); rec.Code != 400 {
		t.Errorf("reused state: %d", rec.Code)
	}
	if gh.hits != 0 {
		t.Errorf("github called %d times with a bad state", gh.hits)
	}

	// The user cancelled at GitHub.
	b.do("GET", "/login", "")
	rec = b.do("GET", "/auth/github/callback?error=access_denied", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Sign-in cancelled") || gh.hits != 0 {
		t.Errorf("cancel: %d hits %d", rec.Code, gh.hits)
	}

	// GitHub is down: 502, no details.
	gh.fail = true
	rec = b.signIn("")
	if rec.Code != 502 || strings.Contains(rec.Body.String(), "secret-detail") || !strings.Contains(rec.Body.String(), "Couldn&#39;t reach GitHub") {
		t.Errorf("github failure: %d %s", rec.Code, rec.Body)
	}

	// Not configured.
	e.srv.GitHub = nil
	if rec := e.do("GET", "/login", ""); rec.Code != 503 || !strings.Contains(rec.Body.String(), "isn&#39;t set up") {
		t.Errorf("unconfigured: %d", rec.Code)
	}
	e.srv.GitHub = &ghauth.Client{}
	if rec := e.do("GET", "/login", ""); rec.Code != 503 {
		t.Errorf("empty client: %d", rec.Code)
	}
}

func TestLogoutAndExpiry(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	gh := e.github()
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	old := anna.cookies[cookieLogin].Value

	if rec := e.do("GET", "/hero", ""); rec.Code != 303 || rec.Header().Get("Location") != "/" {
		t.Errorf("/hero without cookie: %d %v", rec.Code, rec.Header())
	}
	// Signed in: / goes to the hero (non-dev).
	if rec := anna.do("GET", "/", ""); rec.Code != 303 || rec.Header().Get("Location") != "/hero" {
		t.Errorf("/ signed in: %d %v", rec.Code, rec.Header())
	}
	if rec := e.do("GET", "/", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `href="/login"`) || !strings.Contains(rec.Body.String(), "You need an invite") {
		t.Errorf("/ signed out: %d\n%s", rec.Code, rec.Body)
	}

	if rec := anna.do("POST", "/logout", ""); rec.Code != 303 || rec.Header().Get("Location") != "/" {
		t.Fatalf("logout: %d %v", rec.Code, rec.Header())
	}
	if _, ok := anna.cookies[cookieLogin]; ok {
		t.Error("cookie kept after logout")
	}
	stale := e.browser()
	stale.cookies[cookieLogin] = &http.Cookie{Name: cookieLogin, Value: old}
	if rec := stale.do("GET", "/hero", ""); rec.Code != 303 {
		t.Errorf("old cookie after logout: %d", rec.Code)
	}

	// Expiry.
	anna = e.browser()
	anna.signIn("") // known id, new login
	if rec := anna.do("GET", "/hero", ""); rec.Code != 200 {
		t.Fatalf("hero: %d", rec.Code)
	}
	e.now = e.now.Add(store.LoginTTL + time.Hour)
	if rec := anna.do("GET", "/hero", ""); rec.Code != 303 || rec.Header().Get("Location") != "/" {
		t.Errorf("expired login: %d %v", rec.Code, rec.Header())
	}
}

func TestSameOrigin(t *testing.T) {
	e := newEnv(t)
	gh := e.github()
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	for _, path := range []string{"/logout", "/hero/reports/delete", "/hero/leave"} {
		body := "confirm=yes"
		anna.origin = "https://evil.example"
		if rec := anna.do("POST", path, body); rec.Code != 403 {
			t.Errorf("cross-site %s: %d", path, rec.Code)
		}
		anna.origin = "http://example.com.evil.example"
		if rec := anna.do("POST", path, body); rec.Code != 403 {
			t.Errorf("look-alike origin %s: %d", path, rec.Code)
		}
		anna.origin = ""
		if rec := anna.do("POST", path, body); rec.Code != 403 {
			t.Errorf("no origin, no fetch metadata %s: %d", path, rec.Code)
		}
		req := e.req("POST", path, body)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.AddCookie(anna.cookies[cookieLogin])
		if rec := e.serve(req); rec.Code != 403 {
			t.Errorf("sec-fetch cross-site %s: %d", path, rec.Code)
		}
	}
	// Nothing happened: still signed in with the hero.
	anna.origin = "http://example.com"
	if rec := anna.do("GET", "/hero", ""); rec.Code != 200 {
		t.Fatalf("hero after refused posts: %d", rec.Code)
	}
	// Sec-Fetch-Site same-origin without Origin is accepted.
	req := e.req("POST", "/hero/reports/delete", "")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.AddCookie(anna.cookies[cookieLogin])
	if rec := e.serve(req); rec.Code != 303 {
		t.Errorf("same-origin fetch metadata: %d", rec.Code)
	}
	// "Origin: null" is what Chrome and Firefox send on a same-origin form post from a page
	// with Referrer-Policy no-referrer (all our pages): Sec-Fetch-Site decides.
	for _, c := range []struct {
		site string
		want int
	}{{"same-origin", 303}, {"cross-site", 403}, {"same-site", 403}, {"", 403}} {
		req := e.req("POST", "/hero/public", "public=on")
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", "null")
		if c.site != "" {
			req.Header.Set("Sec-Fetch-Site", c.site)
		}
		req.AddCookie(anna.cookies[cookieLogin])
		if rec := e.serve(req); rec.Code != c.want {
			t.Errorf("Origin null, Sec-Fetch-Site %q: %d, want %d", c.site, rec.Code, c.want)
		}
	}
	// A POST without a login does nothing.
	if rec := e.browser().do("POST", "/hero/leave", "confirm=yes"); rec.Code != 303 {
		t.Errorf("leave without login: %d", rec.Code)
	}
}

func TestCookieFlags(t *testing.T) {
	for _, https := range []bool{false, true} {
		e := newEnv(t)
		if https {
			e.srv.PublicURL = "https://aon.example.com"
		}
		gh := e.github()
		gh.id, gh.login = 1, "anna-gh"
		var all []*http.Cookie
		for _, rec := range []*httptest.ResponseRecorder{e.do("GET", "/invite/"+e.invite("anna"), ""), e.do("GET", "/login", "")} {
			all = append(all, rec.Result().Cookies()...)
		}
		b := e.browser()
		b.origin = e.srv.base(e.req("GET", "/", ""))
		rec := b.signIn(e.invite("bob"))
		all = append(all, rec.Result().Cookies()...)
		seen := map[string]bool{}
		for _, c := range all {
			seen[c.Name] = true
			if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Secure != https {
				t.Errorf("https=%v cookie %s: httponly %v samesite %v path %q secure %v", https, c.Name, c.HttpOnly, c.SameSite, c.Path, c.Secure)
			}
			switch {
			case c.Name == cookieLogin && c.MaxAge != int(store.LoginTTL.Seconds()):
				t.Errorf("login max-age %d", c.MaxAge)
			case (c.Name == cookieState || c.Name == cookieInvite) && c.MaxAge != 600 && c.MaxAge >= 0:
				t.Errorf("%s max-age %d", c.Name, c.MaxAge)
			}
		}
		for _, n := range []string{cookieState, cookieInvite, cookieLogin} {
			if !seen[n] {
				t.Errorf("no %s cookie seen", n)
			}
		}
	}
}

// The login slides in the store, so the cookie must be set again with a fresh Max-Age or
// the browser drops it after the first 30 days.
func TestLoginCookieSlides(t *testing.T) {
	e := newEnv(t)
	gh := e.github()
	anna := e.signedUp(gh, "anna", 11, "anna-gh")
	tok := anna.cookies[cookieLogin].Value
	for _, day := range []int{20, 40, 60} {
		e.now = e.now.Add(20 * 24 * time.Hour)
		rec := anna.do("GET", "/hero", "")
		if rec.Code != 200 {
			t.Fatalf("day %d: hero %d", day, rec.Code)
		}
		var got *http.Cookie
		for _, c := range rec.Result().Cookies() {
			if c.Name == cookieLogin {
				got = c
			}
		}
		if got == nil || got.Value != tok || got.MaxAge != int(store.LoginTTL.Seconds()) ||
			!got.HttpOnly || got.SameSite != http.SameSiteLaxMode || got.Path != "/" {
			t.Fatalf("day %d: login cookie not set again: %+v", day, got)
		}
	}
	// A signed-out visit sets no login cookie.
	for _, c := range e.do("GET", "/hero", "").Result().Cookies() {
		if c.Name == cookieLogin {
			t.Error("login cookie set for a signed-out visitor")
		}
	}
}
