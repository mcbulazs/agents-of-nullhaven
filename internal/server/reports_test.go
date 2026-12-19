package server

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func (e *env) postReport(token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/api/reports", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, req)
	return rec
}

const goodReport = `{"v":1,"agent":"claude-code","machine":"laptop","session":"a50df38e-1111","turn":"p-1",` +
	`"start":"2026-12-18T13:00:00.000Z","end":"2026-12-18T13:05:00.000Z",` +
	`"calls":{"read":1,"search":2,"web":0,"edit":3,"shell_look":4,"shell_do":5,"agent":1,"other":6},` +
	`"failed":1,"subagents":1,"tokens":{"in":1000,"out":200,"thinking":50},"interrupted":false}`

// with replaces one "key":value in goodReport (value as JSON), or removes it when value is "".
func with(key, value string) string {
	var m map[string]json.RawMessage
	json.Unmarshal([]byte(goodReport), &m)
	if value == "" {
		delete(m, key)
	} else {
		m[key] = json.RawMessage(value)
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func TestReportStored(t *testing.T) {
	e := newEnv(t)
	rec := e.postReport(e.tokens["laptop"], goodReport)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"duplicate":false`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rs, err := e.st.Reports(context.Background(), 0, t0.Add(-time.Hour))
	if err != nil || len(rs) != 1 {
		t.Fatalf("%v %v", rs, err)
	}
	r := rs[0]
	if r.Machine != "laptop" || r.Turn != "p-1" || r.Calls.ShellDo != 5 || r.Calls.Other != 6 || r.Failed != 1 ||
		r.Tokens == nil || r.Tokens.Thinking != 50 || r.Body != goodReport || !r.End.Equal(t0.Add(-55*time.Minute)) {
		t.Errorf("stored %+v", r)
	}

	// The hook sends a turn again at the next prompt: a copy with the same end changes nothing.
	rec = e.postReport(e.tokens["laptop"], with("interrupted", "true"))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"duplicate":true`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rs, _ := e.st.Reports(context.Background(), 0, time.Time{}); len(rs) != 1 || rs[0].Interrupted {
		t.Errorf("after repeat: %+v", rs)
	}
	// A copy with a later end (written after more of the transcript was flushed) replaces it.
	later := strings.Replace(with("interrupted", "true"), "13:05:00", "13:06:00", 1)
	if rec := e.postReport(e.tokens["laptop"], later); !strings.Contains(rec.Body.String(), `"duplicate":false`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rs, _ := e.st.Reports(context.Background(), 0, time.Time{}); len(rs) != 1 || !rs[0].Interrupted || !strings.Contains(rs[0].Body, `"end":"2026-12-18T13:06:00.000Z"`) {
		t.Errorf("after a later copy: %+v", rs)
	}
	// Tokens are optional.
	rec = e.postReport(e.tokens["laptop"], strings.Replace(with("tokens", ""), `"p-1"`, `"p-2"`, 1))
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rs, _ = e.st.Reports(context.Background(), 0, time.Time{})
	if len(rs) != 2 || rs[0].Turn != "p-2" || rs[0].Tokens != nil {
		t.Errorf("without tokens: %+v", rs)
	}
}

// Go's decoder takes repeated keys (the last wins) and keys in another case; the stored body
// is rebuilt from the checked values, so neither can smuggle text into it.
func TestReportStoresOnlyCheckedValues(t *testing.T) {
	e := newEnv(t)
	body := strings.Replace(goodReport, `{"v":1,`, `{"machine":"secret text","Session":"other text","v":1,`, 1)
	if rec := e.postReport(e.tokens["laptop"], body); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rs, _ := e.st.Reports(context.Background(), 0, time.Time{})
	if len(rs) != 1 || rs[0].Body != goodReport {
		t.Errorf("stored body %s", rs[0].Body)
	}
}

func TestReportRejected(t *testing.T) {
	e := newEnv(t)
	cases := map[string]string{
		"unknown field":   with("project", `"homelab"`),
		"tool name":       with("calls", `{"read":1,"search":0,"web":0,"edit":0,"shell_look":0,"shell_do":0,"agent":0,"other":0,"Bash":3}`),
		"missing calls":   with("calls", ""),
		"missing a group": with("calls", `{"read":1,"search":0,"web":0,"edit":0,"shell_look":0,"shell_do":0,"agent":0}`),
		"negative":        with("failed", "-1"),
		"string count":    with("failed", `"1"`),
		"missing v":       with("v", ""),
		"version 2":       with("v", "2"),
		"bad session":     with("session", `"../x"`),
		"bad turn":        with("turn", `"a b"`),
		"bad agent":       with("agent", `"Claude Code"`),
		"end before":      with("end", `"2026-12-18T12:00:00Z"`),
		"future":          with("end", `"2026-12-18T14:10:00Z"`),
		"too old":         strings.ReplaceAll(goodReport, "2026-12-18T13:0", "2026-11-01T10:0"),
		"thinking > out":  with("tokens", `{"in":1,"out":2,"thinking":3}`),
		"tokens partial":  with("tokens", `{"in":1,"out":2}`),
		"other machine":   with("machine", `"pc"`),
		"trailing":        goodReport + `{}`,
	}
	for name, body := range cases {
		if rec := e.postReport(e.tokens["laptop"], body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec := e.postReport("", goodReport); rec.Code != http.StatusUnauthorized {
		t.Errorf("no token: %d", rec.Code)
	}
	if rs, _ := e.st.Reports(context.Background(), 0, time.Time{}); len(rs) != 0 {
		t.Errorf("stored %d reports", len(rs))
	}
}

// What the hook scripts send (their golden file) is what the server accepts.
func TestReportAcceptsHookGolden(t *testing.T) {
	e := newEnv(t)
	f, err := os.Open("../../hooks/testdata/golden/report.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		if rec := e.postReport(e.tokens["laptop"], sc.Text()); rec.Code != 200 {
			t.Errorf("%s: %d %s", sc.Text(), rec.Code, rec.Body)
		}
	}
	if rs, _ := e.st.Reports(context.Background(), 0, time.Time{}); len(rs) != n || n == 0 {
		t.Errorf("stored %d of %d", len(rs), n)
	}
}

func TestPruneReports(t *testing.T) {
	e := newEnv(t)
	e.postReport(e.tokens["laptop"], goodReport)
	ctx := context.Background()
	if n, _ := e.st.PruneReports(ctx, t0.Add(-2*time.Hour)); n != 0 {
		t.Errorf("pruned %d fresh reports", n)
	}
	if n, _ := e.st.PruneReports(ctx, t0); n != 1 {
		t.Errorf("pruned %d, want 1", n)
	}
}
