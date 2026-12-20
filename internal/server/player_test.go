package server

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"
)

// join makes a player with one machine and returns its token and page path.
func (e *env) join(name string) (token, page string) {
	e.t.Helper()
	rec := e.do("POST", "/api/join", `{"code":"`+e.invite(name)+`"}`)
	var out struct{ Token, Page string }
	json.Unmarshal(rec.Body.Bytes(), &out)
	u, err := url.Parse(out.Page)
	if rec.Code != 200 || err != nil {
		e.t.Fatalf("join %s: %d %s", name, rec.Code, rec.Body)
	}
	return out.Token, u.Path
}

func TestPlayerPage(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	e.srv.Operator = "Op Erator"
	e.srv.ProtoURL = "/proto/"
	annaTok, annaPage := e.join("anna")
	bobTok, bobPage := e.join("bob")

	// No reports yet: a training card.
	rec := e.do("GET", annaPage, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Training") {
		t.Fatalf("empty page: %d\n%s", rec.Code, rec.Body)
	}

	for _, turn := range []string{"p-1", "p-2"} {
		if rr := e.postReport(annaTok, strings.Replace(with("machine", `"anna-1"`), `"p-1"`, `"`+turn+`"`, 1)); rr.Code != 200 {
			t.Fatalf("anna report: %d %s", rr.Code, rr.Body)
		}
	}
	if rr := e.postReport(bobTok, strings.Replace(with("machine", `"bob-1"`), `"a50df38e-1111"`, `"b0b5e55"`, 1)); rr.Code != 200 {
		t.Fatalf("bob report: %d %s", rr.Code, rr.Body)
	}

	body := e.do("GET", annaPage, "").Body.String()
	for _, want := range []string{"anna's hero", "class=\"card k-", "Op Erator", "/proto/", "2 reports", `&#34;turn&#34;:&#34;p-2&#34;`, "anna-1"} {
		if !strings.Contains(body, want) {
			t.Errorf("anna's page lacks %q", want)
		}
	}
	if strings.Contains(body, "b0b5e55") || strings.Contains(body, "bob") {
		t.Error("anna's page shows bob's data")
	}
	if strings.Contains(body, "Training") {
		t.Error("training card shown next to real cards")
	}

	for _, p := range []string{"/p/pl_nope", "/p/x", "/p/"} {
		if rec := e.do("GET", p, ""); rec.Code != 404 {
			t.Errorf("GET %s: %d, want 404", p, rec.Code)
		}
	}

	// Delete my reports: anna's go, bob's stay, anna can still post.
	rec = e.do("POST", annaPage+"/reports/delete", "")
	if rec.Code != 303 || rec.Header().Get("Location") != annaPage+"?done=reports" {
		t.Fatalf("delete reports: %d %v", rec.Code, rec.Header())
	}
	if body := e.do("GET", annaPage+"?done=reports", "").Body.String(); !strings.Contains(body, "0 reports") || !strings.Contains(body, "are deleted") {
		t.Error("reports still listed after delete")
	}
	if body := e.do("GET", bobPage, "").Body.String(); !strings.Contains(body, "1 reports") {
		t.Error("bob's report went with anna's")
	}

	// Leave: needs the box ticked; then the page, token and reports are gone.
	if rec := e.do("POST", annaPage+"/leave", ""); rec.Code != 400 {
		t.Fatalf("leave without confirm: %d", rec.Code)
	}
	req := e.req("POST", annaPage+"/leave", "confirm=yes")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if rec := e.serve(req); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Everything is deleted") {
		t.Fatalf("leave: %d %s", rec.Code, rec.Body)
	}
	if rec := e.do("GET", annaPage, ""); rec.Code != 404 {
		t.Errorf("page after leave: %d", rec.Code)
	}
	if rr := e.postReport(annaTok, with("machine", `"anna-1"`)); rr.Code != 401 {
		t.Errorf("token after leave: %d", rr.Code)
	}
}
