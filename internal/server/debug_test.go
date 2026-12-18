package server

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDebugPage(t *testing.T) {
	e := newEnv(t)
	lap := e.tokens["laptop"]
	e.post(lap, ev(`"hook":"UserPromptSubmit","project":"<b onclick=x>proj"`))
	e.post(lap, ev(`"hook":"PostToolUse","tool":"Edit","id":"toolu_01"`))
	e.post(lap, ev(`"hook":"PostToolUse","tool":"Bash","ok":false,"id":"toolu_02"`))

	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, httptest.NewRequest("GET", "/debug", nil))
	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("got %d: %s", rec.Code, body)
	}
	for _, want := range []string{"Open intakes (1)", "laptop", "a50df38e", "Edit", "Bash", "✗", "&lt;b onclick=x&gt;proj"} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing %q", want)
		}
	}
	if strings.Contains(body, "<b onclick") {
		t.Error("project not escaped")
	}
}

func TestRootRedirectsToDebug(t *testing.T) {
	rec := httptest.NewRecorder()
	newEnv(t).srv.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 302 || rec.Header().Get("Location") != "/debug" {
		t.Fatalf("got %d %q", rec.Code, rec.Header().Get("Location"))
	}
}
