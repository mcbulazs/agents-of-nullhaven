// Tests for the hook scripts: they run each script on real-shaped Claude Code hook
// input (full of things that must never leave the machine) and check what it sends.
package hooks

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// secret is planted in every field that must not be sent.
const secret = "SECRET-7f3a"

var allowed = map[string]bool{"machine": true, "session": true, "project": true, "hook": true,
	"tool": true, "ok": true, "id": true, "at": true}

// inputs are hook payloads shaped like Claude Code's, keyed by name.
var inputs = map[string]string{
	"prompt": `{"session_id":"a50df38e-1111-2222-3333-444455556666","transcript_path":"/home/u/.claude/projects/` + secret + `.jsonl",
		"cwd":"/home/u/` + secret + `/homelab-dashboard","permission_mode":"default","hook_event_name":"UserPromptSubmit",
		"prompt":"deploy with password ` + secret + `"}`,
	"tool": `{"session_id":"a50df38e-1111-2222-3333-444455556666","transcript_path":"/tmp/` + secret + `","cwd":"/home/u/proj",
		"hook_event_name":"PostToolUse","tool_name":"Edit","tool_use_id":"toolu_01ABCdef",
		"tool_input":{"file_path":"/etc/` + secret + `","old_string":"` + secret + `","new_string":"x"},
		"tool_response":{"filePath":"/etc/` + secret + `","success":true}}`,
	"failure": `{"session_id":"a50df38e-1111-2222-3333-444455556666","cwd":"/home/u/proj","hook_event_name":"PostToolUseFailure",
		"tool_name":"Bash","tool_use_id":"toolu_02","tool_input":{"command":"cat ` + secret + `"},"error":"` + secret + `"}`,
	"mcp": `{"session_id":"s1","cwd":"/home/u/proj","hook_event_name":"PostToolUse","tool_name":"mcp__penpot__execute_code",
		"tool_use_id":"toolu_03","tool_input":{"code":"` + secret + `"},"tool_response":"` + secret + `"}`,
	"stop": `{"session_id":"s1","cwd":"/home/u/proj","hook_event_name":"Stop","stop_hook_active":false,
		"last_assistant_message":"` + secret + `"}`,
	"end": `{"session_id":"s1","cwd":"C:\\Users\\u\\` + secret + `\\proj","hook_event_name":"SessionEnd","reason":"exit"}`,
	// Should send nothing:
	"pretool": `{"session_id":"s1","cwd":"/x","hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"` + secret + `"}}`,
	"bad session": `{"session_id":"../` + secret + `","cwd":"/x","hook_event_name":"Stop"}`,
	"injected tool": `{"session_id":"s1","cwd":"/x","hook_event_name":"PostToolUse","tool_name":"Bash ` + secret + `","tool_use_id":"t"}`,
	"not json": `hello ` + secret,
}

// want is the expected payload (without "at") per input; nil = nothing sent.
var want = map[string]map[string]any{
	"prompt":  {"machine": "laptop", "session": "a50df38e-1111-2222-3333-444455556666", "hook": "UserPromptSubmit", "project": "homelab-dashboard"},
	"tool":    {"machine": "laptop", "session": "a50df38e-1111-2222-3333-444455556666", "hook": "PostToolUse", "tool": "Edit", "ok": true, "id": "toolu_01ABCdef", "project": "proj"},
	"failure": {"machine": "laptop", "session": "a50df38e-1111-2222-3333-444455556666", "hook": "PostToolUse", "tool": "Bash", "ok": false, "id": "toolu_02", "project": "proj"},
	"mcp":     {"machine": "laptop", "session": "s1", "hook": "PostToolUse", "tool": "mcp__penpot__execute_code", "ok": true, "id": "toolu_03", "project": "proj"},
	"stop":    {"machine": "laptop", "session": "s1", "hook": "Stop", "project": "proj"},
	"end":     {"machine": "laptop", "session": "s1", "hook": "SessionEnd", "project": "proj"},
}

// script is one hook implementation.
type script struct {
	name string
	cmd  func(conf string) *exec.Cmd
}

func scripts(t *testing.T) []script {
	var out []script
	if _, err := exec.LookPath("bash"); err == nil {
		out = append(out, script{"bash", func(conf string) *exec.Cmd {
			c := exec.Command("bash", "tw-hook.sh")
			c.Env = append(os.Environ(), "TW_CONFIG="+conf)
			return c
		}})
	}
	if _, err := exec.LookPath("pwsh"); err == nil {
		out = append(out, script{"pwsh", func(conf string) *exec.Cmd {
			c := exec.Command("pwsh", "-NoProfile", "-NonInteractive", "-File", "tw-hook.ps1")
			c.Env = append(os.Environ(), "TW_CONFIG="+conf)
			return c
		}})
	}
	if len(out) == 0 {
		t.Skip("no bash or pwsh")
	}
	return out
}

// capture is a server that records request bodies.
type capture struct {
	srv    *httptest.Server
	bodies chan []byte
	auth   chan string
	delay  time.Duration
}

func newCapture(t *testing.T, delay time.Duration) *capture {
	c := &capture{bodies: make(chan []byte, 10), auth: make(chan string, 10), delay: delay}
	c.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		c.auth <- r.Header.Get("Authorization")
		c.bodies <- b
		time.Sleep(c.delay)
	}))
	t.Cleanup(c.srv.CloseClientConnections)
	t.Cleanup(c.srv.Close)
	return c
}

func writeConf(t *testing.T, url, extra string) string {
	p := filepath.Join(t.TempDir(), "hook.env")
	os.WriteFile(p, []byte("TW_URL="+url+"\nTW_TOKEN=tw_testtoken\nTW_MACHINE=laptop\n"+extra), 0o600)
	return p
}

// run runs the script on input and returns how long it took.
func run(t *testing.T, s script, conf, input string) time.Duration {
	t.Helper()
	cmd := s.cmd(conf)
	cmd.Stdin = strings.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	start := time.Now()
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s exited with %v: %s", s.name, err, out.String())
	}
	if out.Len() > 0 {
		t.Errorf("%s printed %q (hooks must be silent)", s.name, out.String())
	}
	return time.Since(start)
}

var reAt = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$`)

func TestPayloads(t *testing.T) {
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			c := newCapture(t, 0)
			conf := writeConf(t, c.srv.URL, "")
			for name, input := range inputs {
				run(t, s, conf, input)
				exp := want[name]
				select {
				case body := <-c.bodies:
					if auth := <-c.auth; auth != "Bearer tw_testtoken" {
						t.Errorf("%s: auth header %q", name, auth)
					}
					if exp == nil {
						t.Errorf("%s: sent %s, want nothing", name, body)
						continue
					}
					if bytes.Contains(body, []byte(secret)) {
						t.Errorf("%s: LEAK: %s", name, body)
					}
					var got map[string]any
					if err := json.Unmarshal(body, &got); err != nil {
						t.Errorf("%s: bad JSON %s", name, body)
						continue
					}
					for k := range got {
						if !allowed[k] {
							t.Errorf("%s: field %q not allowed", name, k)
						}
					}
					at, _ := got["at"].(string)
					if !reAt.MatchString(at) {
						t.Errorf("%s: at = %q", name, at)
					} else if ts, _ := time.Parse(time.RFC3339Nano, at); time.Since(ts).Abs() > 10*time.Second {
						t.Errorf("%s: at %s is not now", name, at)
					}
					delete(got, "at")
					g, _ := json.Marshal(got)
					w, _ := json.Marshal(exp)
					if !bytes.Equal(g, w) {
						t.Errorf("%s:\n got %s\nwant %s", name, g, w)
					}
				case <-time.After(3 * time.Second):
					if exp != nil {
						t.Errorf("%s: nothing sent", name)
					}
				}
			}
		})
	}
}

func TestNoProject(t *testing.T) {
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			c := newCapture(t, 0)
			run(t, s, writeConf(t, c.srv.URL, "TW_SEND_PROJECT=0\n"), inputs["prompt"])
			if body := <-c.bodies; bytes.Contains(body, []byte("project")) {
				t.Fatalf("sent project: %s", body)
			}
		})
	}
}

func TestMissingConfigIsSilent(t *testing.T) {
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			run(t, s, filepath.Join(t.TempDir(), "nope.env"), inputs["tool"])
		})
	}
}

// A hanging server must not hold Claude up.
func TestDoesNotWaitForServer(t *testing.T) {
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			c := newCapture(t, 5*time.Second)
			conf := writeConf(t, c.srv.URL, "")
			run(t, s, conf, inputs["prompt"]) // warm-up (pwsh start-up is slow)
			<-c.bodies
			// Limit: bash returns at once; pwsh gives the request at most 1 s.
			limit := 500 * time.Millisecond
			if s.name == "pwsh" {
				limit = 1500*time.Millisecond + pwshStartup(t)
			}
			if d := run(t, s, conf, inputs["tool"]); d > limit {
				t.Fatalf("took %v with a hanging server (limit %v)", d, limit)
			}
		})
	}
}

// pwshStartup measures a bare pwsh start, to separate it from the hook's own time.
func pwshStartup(t *testing.T) time.Duration {
	start := time.Now()
	exec.Command("pwsh", "-NoProfile", "-NonInteractive", "-Command", "exit 0").Run()
	return time.Since(start)
}
