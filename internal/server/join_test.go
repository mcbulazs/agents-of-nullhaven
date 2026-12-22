package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func (e *env) invite(name string) string {
	e.t.Helper()
	if e.invites == nil {
		e.invites = map[string]int{}
	}
	code := "aon_" + strings.Repeat(name[:1], 26)
	if n := e.invites[name]; n > 0 { // a later invite for the same player
		code = "aon_" + strings.Repeat(name[:1], 20) + strings.Repeat("0", 5) + string(rune('a'+n))
	}
	e.invites[name]++
	if _, err := e.st.AddInvite(context.Background(), name, e.srv.hasher.Hash(code), e.now, e.now.Add(7*24*time.Hour)); err != nil {
		e.t.Fatal(err)
	}
	return code
}

func (e *env) req(method, path, body string) *http.Request {
	return httptest.NewRequest(method, path, strings.NewReader(body))
}

func (e *env) serve(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, req)
	return rec
}

func (e *env) do(method, path, body string) *httptest.ResponseRecorder {
	return e.serve(e.req(method, path, body))
}

func TestJoin(t *testing.T) {
	e := newEnv(t)
	e.srv.PublicURL = "https://aon.example.com/"
	code := e.installCode("anna", time.Hour)

	rec := e.do("POST", "/api/join", `{"code":"`+code+`"}`)
	if rec.Code != 200 {
		t.Fatalf("join: %d %s", rec.Code, rec.Body)
	}
	var raw map[string]any
	json.Unmarshal(rec.Body.Bytes(), &raw)
	if _, has := raw["page"]; has || len(raw) != 2 {
		t.Fatalf("answer has more than machine and token: %v", raw)
	}
	var out struct{ Machine, Token string }
	json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Machine != "anna-1" || !strings.HasPrefix(out.Token, "tw_") {
		t.Fatalf("join answer = %+v", out)
	}
	// The token is known (the guild isn't on for anna: 403, not 401).
	if rr := e.guildEvent(out.Token, gev("prompt", true)); rr.Code != 403 {
		t.Fatalf("an action with the new token: %d %s", rr.Code, rr.Body)
	}

	expired := e.installCode("anna", -time.Minute)
	invite := e.invite("anna")
	for _, c := range []struct {
		name, body string
		want       int
		msg        string
	}{
		{"used", `{"code":"` + code + `"}`, http.StatusGone, "already used"},
		{"expired", `{"code":"` + expired + `"}`, http.StatusGone, "expired"},
		{"unknown", `{"code":"aoc_zzzzzzzzzzzzzzzzzzzzzzzzzz"}`, 404, "unknown"},
		{"invite", `{"code":"` + invite + `"}`, 400, "that's an invite: open it in a browser to sign in, then use Add a computer on your account page"},
		{"nonsense", `{"code":"nope"}`, 400, "bad code"},
		{"extra field", `{"code":"` + code + `","x":1}`, 400, "bad code"},
		{"too big", `{"code":` + strings.Repeat(" ", 2000) + `""}`, 413, ""},
	} {
		rec := e.do("POST", "/api/join", c.body)
		if rec.Code != c.want || !strings.Contains(rec.Body.String(), c.msg) {
			t.Errorf("%s: %d %s, want %d with %q", c.name, rec.Code, rec.Body, c.want, c.msg)
		}
	}
	// The refused invite is still good for signing up.
	if rec := e.do("GET", "/invite/"+invite, ""); rec.Code == 410 || rec.Code == 404 {
		t.Errorf("invite spent by /api/join: %d", rec.Code)
	}

	// A second computer.
	rec = e.do("POST", "/api/join", `{"code":"`+e.installCode("anna", time.Hour)+`"}`)
	json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != 200 || out.Machine != "anna-2" {
		t.Fatalf("second join: %d %+v", rec.Code, out)
	}
}

func TestScriptsServedWithAddress(t *testing.T) {
	e := newEnv(t)
	for _, path := range []string{"/install.sh", "/install.ps1", "/hook/tw-hook.sh", "/hook/tw-hook.ps1"} {
		req := httptest.NewRequest("GET", path, nil)
		req.Host = "aon.example.com"
		req.Header.Set("X-Forwarded-Proto", "https")
		rec := httptest.NewRecorder()
		e.srv.ServeHTTP(rec, req)
		if rec.Code != 200 || strings.Contains(rec.Body.String(), "__TW_URL__") {
			t.Errorf("%s: %d, placeholder left: %v", path, rec.Code, strings.Contains(rec.Body.String(), "__TW_URL__"))
		}
		if strings.HasPrefix(path, "/install") && !strings.Contains(rec.Body.String(), "https://aon.example.com") {
			t.Errorf("%s: address not filled in", path)
		}
	}
	// A host that could break out of a script's quotes is not used.
	req := httptest.NewRequest("GET", "/install.sh", nil)
	req.Host = "x'$(id)"
	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), "$(id)") {
		t.Fatal("hostile Host header pasted into the installer")
	}
}

// A game server (not dev) serves no debug page, no event log, no factory.
func TestGameServerHidesDevRoutes(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	for _, c := range []struct{ method, path string }{
		{"GET", "/debug"}, {"POST", "/api/events"}, {"GET", "/ws"}, {"GET", "/assets/x.js"}, {"GET", "/anything"},
	} {
		if rec := e.do(c.method, c.path, "{}"); rec.Code != 404 {
			t.Errorf("%s %s: %d, want 404", c.method, c.path, rec.Code)
		}
	}
	rec := e.do("GET", "/", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Agents of Nullhaven") {
		t.Fatalf("home: %d", rec.Code)
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("home without a CSP")
	}
}
