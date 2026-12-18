package server

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mcbulazs/tokenworks/internal/sim"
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

type fakeFactory struct{ w *sim.World }

func (f fakeFactory) View(fn func(*sim.World, bool)) { fn(f.w, true) }

func TestDebugPageFactory(t *testing.T) {
	e := newEnv(t)
	w := sim.New()
	w.SetOpen([]string{"a50df38e-session"})
	w.Enqueue("a50df38e-session", sim.IronOre, sim.Coal)
	w.Place(sim.Conveyor, 1, 0, sim.E, "")
	w.Place(sim.Dock, 13, 2, sim.N, "")
	w.Step()
	w.Step()
	w.Step()
	w.Step()
	w.Step() // tick 5: the port puts the iron ore out
	e.srv.Factory = fakeFactory{w}

	rec := httptest.NewRecorder()
	e.srv.ServeHTTP(rec, httptest.NewRequest("GET", "/debug", nil))
	body := rec.Body.String()
	for _, want := range []string{"running", "tick 5", "16×12", "I&gt;", "a50df38e", "iron_ore 1", "open</td><td>1</td>"} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing %q", want)
		}
	}
}
