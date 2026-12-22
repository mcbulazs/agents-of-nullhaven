package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

var t0 = time.Date(2026, 12, 18, 14, 0, 0, 0, time.UTC)

type env struct {
	db      string // the database file
	t       *testing.T
	srv     *Server
	st      *store.Store
	now     time.Time
	tokens  map[string]string // machine -> token
	invites map[string]int    // invites made per player name
	codes   int               // install codes made
}

func newEnv(t *testing.T) *env {
	t.Helper()
	path := filepath.Join(t.TempDir(), "t.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h, _ := auth.NewHasher(strings.Repeat("p", 32))
	e := &env{t: t, db: path, st: st, now: t0, tokens: map[string]string{}}
	for _, name := range []string{"laptop", "pc"} {
		tok := auth.NewToken()
		st.PutMachine(context.Background(), name, h.Hash(tok), t0)
		e.tokens[name] = tok
	}
	e.srv = New(st, h, func() time.Time { return e.now })
	e.srv.Dev = true
	return e
}

func (e *env) post(token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/api/events", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, req)
	return rec
}

func ev(fields string) string {
	return `{"machine":"laptop","session":"a50df38e","at":"2026-12-18T14:00:00Z",` + fields + `}`
}

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	newEnv(t).srv.ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestPostEventStatus(t *testing.T) {
	e := newEnv(t)
	lap := e.tokens["laptop"]
	cases := []struct {
		name, token, body string
		want              int
	}{
		{"prompt", lap, ev(`"hook":"UserPromptSubmit","project":"homelab-dashboard"`), 200},
		{"tool", lap, ev(`"hook":"PostToolUse","tool":"Edit","ok":true,"id":"toolu_01"`), 200},
		{"mcp tool", lap, ev(`"hook":"PostToolUse","tool":"mcp__penpot__execute_code","ok":false,"id":"toolu_02"`), 200},
		{"stop", lap, ev(`"hook":"Stop"`), 200},
		{"no token", "", ev(`"hook":"Stop"`), 401},
		{"wrong token", "tw_nope", ev(`"hook":"Stop"`), 401},
		{"other machine's name", e.tokens["pc"], ev(`"hook":"Stop"`), 400},
		{"unknown field", lap, ev(`"hook":"Stop","prompt":"secret"`), 400},
		{"bad hook", lap, ev(`"hook":"PreToolUse"`), 400},
		{"tool without name", lap, ev(`"hook":"PostToolUse"`), 400},
		{"stop with tool", lap, ev(`"hook":"Stop","tool":"Edit"`), 400},
		{"path as project", lap, ev(`"hook":"Stop","project":"/home/bulazs/x"`), 400},
		{"windows path as project", lap, ev(`"hook":"Stop","project":"C:\\Users\\x"`), 400},
		{"bad session", lap, `{"machine":"laptop","session":"../x","hook":"Stop","at":"2026-12-18T14:00:00Z"}`, 400},
		{"missing at", lap, `{"machine":"laptop","session":"s","hook":"Stop"}`, 400},
		{"trailing", lap, ev(`"hook":"Stop"`) + `{}`, 400},
		{"not json", lap, "hello", 400},
		{"too big", lap, ev(`"hook":"Stop","project":"` + strings.Repeat("x", 5000) + `"`), 413},
	}
	for _, c := range cases {
		if rec := e.post(c.token, c.body); rec.Code != c.want {
			t.Errorf("%s: got %d %s, want %d", c.name, rec.Code, rec.Body, c.want)
		}
	}
}

func TestDuplicateReported(t *testing.T) {
	e := newEnv(t)
	body := ev(`"hook":"PostToolUse","tool":"Edit","id":"toolu_01"`)
	e.post(e.tokens["laptop"], body)
	rec := e.post(e.tokens["laptop"], body)
	var got map[string]bool
	json.NewDecoder(rec.Body).Decode(&got)
	if rec.Code != 200 || !got["duplicate"] {
		t.Fatalf("got %d %v", rec.Code, got)
	}
}

func TestSessionOfOtherMachine(t *testing.T) {
	e := newEnv(t)
	e.post(e.tokens["laptop"], ev(`"hook":"UserPromptSubmit"`))
	body := strings.Replace(ev(`"hook":"Stop"`), `"laptop"`, `"pc"`, 1)
	if rec := e.post(e.tokens["pc"], body); rec.Code != http.StatusConflict {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestRateLimit(t *testing.T) {
	e := newEnv(t)
	codes := map[int]int{}
	for i := 0; i < 70; i++ {
		codes[e.post(e.tokens["laptop"], ev(fmt.Sprintf(`"hook":"PostToolUse","tool":"Read","id":"t%d"`, i))).Code]++
	}
	if codes[200] != 60 || codes[429] != 10 {
		t.Fatalf("codes %v", codes)
	}
	// Other machines have their own bucket; time refills it.
	if c := e.post(e.tokens["pc"], strings.Replace(ev(`"hook":"Stop"`), "a50df38e", "pcsess", 1)); c.Code == 429 {
		t.Fatal("pc limited by laptop's bucket")
	}
	e.now = e.now.Add(time.Second)
	if c := e.post(e.tokens["laptop"], ev(`"hook":"PostToolUse","tool":"Read","id":"later"`)); c.Code != 200 {
		t.Fatalf("after refill: %d", c.Code)
	}
}

func TestServesApp(t *testing.T) {
	e := newEnv(t)
	get := func(p string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		e.srv.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		return w
	}
	for _, p := range []string{"/", "/research"} {
		if w := get(p); w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "text/html") {
			t.Errorf("%s: %d %v", p, w.Code, w.Header())
		}
	}
	if w := get("/assets/missing.js"); w.Code != 404 {
		t.Errorf("missing asset: %d", w.Code)
	}
	if w := get("/healthz"); w.Code != 200 || w.Body.String() != "ok\n" {
		t.Errorf("healthz: %d %q", w.Code, w.Body.String())
	}
	if w := get("/debug"); w.Code != 200 {
		t.Errorf("debug: %d", w.Code)
	}
}
