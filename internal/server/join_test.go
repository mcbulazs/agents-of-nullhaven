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
	code := e.invite("anna")

	rec := e.do("POST", "/api/join", `{"code":"`+code+`"}`)
	if rec.Code != 200 {
		t.Fatalf("join: %d %s", rec.Code, rec.Body)
	}
	var out struct{ Machine, Token, Page string }
	json.Unmarshal(rec.Body.Bytes(), &out)
	if out.Machine != "anna-1" || !strings.HasPrefix(out.Token, "tw_") || out.Page != "" {
		t.Fatalf("join answer = %+v", out)
	}
	// The token works for reports.
	if rr := e.postReport(out.Token, with("machine", `"anna-1"`)); rr.Code != 200 {
		t.Fatalf("report with the new token: %d %s", rr.Code, rr.Body)
	}

	for _, c := range []struct {
		body string
		want int
	}{
		{`{"code":"` + code + `"}`, http.StatusGone},       // used
		{`{"code":"aon_zzzzzzzzzzzzzzzzzzzzzzzzzz"}`, 404}, // unknown
		{`{"code":"nope"}`, 400},
		{`{"code":"` + code + `","x":1}`, 400},
		{`{"code":` + strings.Repeat(" ", 2000) + `""}`, 413},
	} {
		if rec := e.do("POST", "/api/join", c.body); rec.Code != c.want {
			t.Errorf("join %.40q: %d, want %d", c.body, rec.Code, c.want)
		}
	}

	// A second computer.
	code2 := "aon_" + strings.Repeat("q", 26)
	e.st.AddInvite(context.Background(), "anna", e.srv.hasher.Hash(code2), e.now, e.now.Add(time.Hour))
	rec = e.do("POST", "/api/join", `{"code":"`+code2+`"}`)
	json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != 200 || out.Machine != "anna-2" || out.Page != "" {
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
