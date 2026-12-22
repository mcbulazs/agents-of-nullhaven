// Tests for the hook scripts: they run each script on a transcript shaped like Claude Code's
// (testdata/make_fixture.py, full of things that must never leave the machine) and check the
// work reports it prints or sends against one golden file, the same for bash and PowerShell.
//
// The golden file is the schema's guard: when Claude Code's transcript format changes, a fresh
// fixture from a real transcript stops matching it. Regenerate it (from bash) with
//
//	docker compose run --rm test go test ./hooks/ -update
package hooks

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

var update = flag.Bool("update", false, "rewrite testdata/golden/report.jsonl from the bash script")

// secret is planted in every field of the fixture that must not be sent.
const secret = "SECRET-7f3a"

const (
	session    = "a50df38e-1111-2222-3333-444455556666"
	transcript = "testdata/transcripts/" + session + ".jsonl"
	golden     = "testdata/golden/report.jsonl"
)

// The only fields a report may have (docs/design/work-report.md).
var allowed = map[string]bool{"v": true, "agent": true, "machine": true, "session": true, "turn": true,
	"start": true, "end": true, "calls": true, "failed": true, "subagents": true, "tokens": true, "interrupted": true}

// script is one hook implementation; args are given in bash's spelling and translated.
type script struct {
	name string
	cmd  func(conf string, args ...string) *exec.Cmd
}

func scripts(t *testing.T) []script {
	var out []script
	if _, err := exec.LookPath("bash"); err == nil {
		out = append(out, script{"bash", func(conf string, args ...string) *exec.Cmd {
			c := exec.Command("bash", append([]string{"tw-hook.sh"}, args...)...)
			c.Env = append(os.Environ(), "TW_CONFIG="+conf)
			return c
		}})
	}
	if _, err := exec.LookPath("pwsh"); err == nil {
		out = append(out, script{"pwsh", func(conf string, args ...string) *exec.Cmd {
			ps := []string{"-NoProfile", "-NonInteractive", "-File", "tw-hook.ps1"}
			for i := 0; i < len(args); i++ {
				switch args[i] {
				case "--dry-run":
					ps = append(ps, "-DryRun")
				case "--report":
					ps = append(ps, "-Report", args[i+1])
					if i+2 < len(args) {
						ps = append(ps, "-Turns", args[i+2])
					}
					i = len(args)
				case "--dump":
					ps = append(ps, "-Dump", "-Days", args[i+1])
					i++
				}
			}
			c := exec.Command("pwsh", ps...)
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
	paths  chan string
	delay  time.Duration
}

func newCapture(t *testing.T, delay time.Duration) *capture {
	c := &capture{bodies: make(chan []byte, 10), auth: make(chan string, 10), paths: make(chan string, 10), delay: delay}
	c.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		c.auth <- r.Header.Get("Authorization")
		c.paths <- r.URL.Path
		c.bodies <- b
		time.Sleep(c.delay)
	}))
	t.Cleanup(c.srv.CloseClientConnections)
	t.Cleanup(c.srv.Close)
	return c
}

func writeConf(t *testing.T, url string) string {
	p := filepath.Join(t.TempDir(), "hook.env")
	os.WriteFile(p, []byte("TW_URL="+url+"\nTW_TOKEN=tw_testtoken\nTW_MACHINE=laptop\nTW_PAGE=http://x/p/pl_old\n"), 0o600)
	return p
}

// hookInput is Claude Code's hook JSON for event on the fixture transcript.
func hookInput(t *testing.T, event string) string {
	abs, err := filepath.Abs(transcript)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(map[string]any{"session_id": session, "transcript_path": abs, "cwd": "/home/u/" + secret,
		"hook_event_name": event, "stop_hook_active": false, "last_assistant_message": secret})
	return string(b)
}

// run runs the script and returns its output and how long it took.
func run(t *testing.T, s script, conf, input string, args ...string) (string, time.Duration) {
	t.Helper()
	cmd := s.cmd(conf, args...)
	cmd.Stdin = strings.NewReader(input)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	start := time.Now()
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s %v exited with %v: %s", s.name, args, err, errOut.String())
	}
	if errOut.Len() > 0 {
		t.Errorf("%s %v wrote to stderr: %q", s.name, args, errOut.String())
	}
	return out.String(), time.Since(start)
}

// reports parses one report per line and checks each for leaks and unknown fields.
func reports(t *testing.T, name, out string) []map[string]any {
	t.Helper()
	if strings.Contains(out, secret) {
		t.Errorf("%s: LEAK: %s", name, out)
	}
	var rs []map[string]any
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var r map[string]any
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatalf("%s: bad JSON line %q", name, sc.Text())
		}
		for k := range r {
			if !allowed[k] {
				t.Errorf("%s: field %q not allowed", name, k)
			}
		}
		rs = append(rs, r)
	}
	return rs
}

func readGolden(t *testing.T) []map[string]any {
	b, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	return reports(t, "golden", string(b))
}

func TestReportGolden(t *testing.T) {
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			out, _ := run(t, s, writeConf(t, "http://unused"), "", "--report", transcript, "100")
			if *update && s.name == "bash" {
				os.MkdirAll(filepath.Dir(golden), 0o755)
				os.WriteFile(golden, []byte(out), 0o644)
			}
			got, want := reports(t, s.name, out), readGolden(t)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("reports differ from %s\n got %v\nwant %v", golden, got, want)
			}
			// The default is the last turn only.
			out, _ = run(t, s, writeConf(t, "http://unused"), "", "--report", transcript)
			if got := reports(t, s.name, out); len(got) != 1 || !reflect.DeepEqual(got[0], want[len(want)-1]) {
				t.Errorf("--report without a count: %v", got)
			}
		})
	}
}

// The hook reads the last two turns: the last one here is a prompt the agent never answered,
// so it sends the turn before it (the case of an interrupted turn seen at the next prompt).
func TestDryRunPrintsLastTurns(t *testing.T) {
	want := readGolden(t)
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			for _, ev := range []string{"Stop", "UserPromptSubmit", "SessionEnd"} {
				out, _ := run(t, s, writeConf(t, "http://unused"), hookInput(t, ev), "--dry-run")
				if got := reports(t, s.name, out); len(got) != 1 || !reflect.DeepEqual(got[0], want[len(want)-1]) {
					t.Errorf("%s: %v", ev, got)
				}
			}
		})
	}
}

func TestHookSendsReport(t *testing.T) {
	want := readGolden(t)
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			c := newCapture(t, 0)
			if out, _ := run(t, s, writeConf(t, c.srv.URL), hookInput(t, "Stop")); out != "" {
				t.Errorf("hook printed %q (hooks must be silent)", out)
			}
			select {
			case body := <-c.bodies:
				if auth := <-c.auth; auth != "Bearer tw_testtoken" {
					t.Errorf("auth header %q", auth)
				}
				if p := <-c.paths; p != "/api/reports" {
					t.Errorf("posted to %s", p)
				}
				if got := reports(t, s.name, string(body)); len(got) != 1 || !reflect.DeepEqual(got[0], want[len(want)-1]) {
					t.Errorf("sent %s", body)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("nothing sent")
			}
			select {
			case body := <-c.bodies:
				t.Errorf("sent a second report: %s", body)
			case <-time.After(500 * time.Millisecond):
			}
		})
	}
}

func TestIgnoredInputsSendNothing(t *testing.T) {
	abs, _ := filepath.Abs(transcript)
	inputs := map[string]string{
		"tool call":   `{"session_id":"` + session + `","transcript_path":"` + abs + `","hook_event_name":"PostToolUse","tool_name":"Bash"}`,
		"pre tool":    `{"session_id":"` + session + `","transcript_path":"` + abs + `","hook_event_name":"PreToolUse"}`,
		"bad session": `{"session_id":"../` + secret + `","transcript_path":"` + abs + `","hook_event_name":"Stop"}`,
		"not jsonl":   `{"session_id":"` + session + `","transcript_path":"/etc/passwd","hook_event_name":"Stop"}`,
		"missing":     `{"session_id":"` + session + `","transcript_path":"/nope/x.jsonl","hook_event_name":"Stop"}`,
		"not json":    `hello ` + secret,
	}
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			c := newCapture(t, 0)
			conf := writeConf(t, c.srv.URL)
			for name, in := range inputs {
				if out, _ := run(t, s, conf, in); out != "" {
					t.Errorf("%s: printed %q", name, out)
				}
			}
			select {
			case body := <-c.bodies:
				t.Errorf("sent %s", body)
			case <-time.After(2 * time.Second):
			}
		})
	}
}

func TestDump(t *testing.T) {
	home := t.TempDir()
	proj := filepath.Join(home, ".claude", "projects", "-home-u-proj")
	os.MkdirAll(proj, 0o755)
	if err := os.CopyFS(proj, os.DirFS("testdata/transcripts")); err != nil {
		t.Fatal(err)
	}
	// A copy of another machine's session (the desktop app keeps those): not dumped.
	other := filepath.Join(home, ".claude", "projects", "C--Users-u-proj")
	os.MkdirAll(other, 0o755)
	if err := os.CopyFS(other, os.DirFS("testdata/transcripts")); err != nil {
		t.Fatal(err)
	}
	want := readGolden(t)
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			cmd := s.cmd(filepath.Join(home, "no-config.env"), "--dump", "100000")
			cmd.Env = append(cmd.Env, "HOME="+home, "USERPROFILE="+home)
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			got := reports(t, s.name, string(out))
			if len(got) != len(want) {
				t.Fatalf("dumped %d reports, want %d: %s", len(got), len(want), out)
			}
			for i := range got {
				if got[i]["machine"] != "local" { // no config: nothing to send, machine unknown
					t.Errorf("machine %v", got[i]["machine"])
				}
				got[i]["machine"] = want[i]["machine"]
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("dump differs from golden:\n%s", out)
			}
		})
	}
}

func TestMissingConfigIsSilent(t *testing.T) {
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			if out, _ := run(t, s, filepath.Join(t.TempDir(), "nope.env"), hookInput(t, "Stop")); out != "" {
				t.Errorf("printed %q", out)
			}
		})
	}
}

// A hanging server must not hold Claude up.
func TestDoesNotWaitForServer(t *testing.T) {
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			c := newCapture(t, 5*time.Second)
			conf := writeConf(t, c.srv.URL)
			run(t, s, conf, hookInput(t, "Stop")) // warm-up (pwsh start-up is slow)
			select {
			case <-c.bodies:
			case <-time.After(10 * time.Second):
				t.Fatal("warm-up sent nothing")
			}
			// bash hands everything to a background job. pwsh (registered async, so Claude Code
			// doesn't wait for it either) waits 1.5 s for the transcript, builds the report, then
			// gives the requests at most 2 s.
			limit := 500 * time.Millisecond
			if s.name == "pwsh" {
				limit = 5500*time.Millisecond + pwshStartup(t)
			}
			if _, d := run(t, s, conf, hookInput(t, "Stop")); d > limit {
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

// Guild mode (docs/design/work-report.md, "Guild mode"): each hook input becomes at most one
// action, {"k","ok","s"}, the same from bash and PowerShell (testdata/golden/guild.jsonl).

const guildGolden = "testdata/golden/guild.jsonl"

const salt = "0123456789abcdef0123456789abcdef"

func writeGuildConf(t *testing.T, url string) string {
	p := filepath.Join(t.TempDir(), "hook.env")
	os.WriteFile(p, []byte("TW_URL="+url+"\nTW_TOKEN=tw_testtoken\nTW_MACHINE=laptop\nTW_GUILD=1\nTW_SALT="+salt+"\n"), 0o600)
	return p
}

// guildInputs are hook inputs in order; every one carries the secret where Claude Code puts
// the things that must stay on the machine.
func guildInputs(t *testing.T) []string {
	abs, _ := filepath.Abs(transcript)
	base := map[string]any{"session_id": session, "transcript_path": abs, "cwd": "/home/u/" + secret}
	tool := func(event, name string, input map[string]any, extra map[string]any) string {
		m := map[string]any{"hook_event_name": event, "tool_name": name, "tool_input": input,
			"tool_response": map[string]any{"output": secret}, "tool_use_id": "toolu_" + secret}
		for k, v := range base {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		b, _ := json.Marshal(m)
		return string(b)
	}
	other := func(event string, extra map[string]any) string {
		m := map[string]any{"hook_event_name": event}
		for k, v := range base {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		b, _ := json.Marshal(m)
		return string(b)
	}
	return []string{
		other("UserPromptSubmit", map[string]any{"prompt": secret}),
		tool("PostToolUse", "Read", map[string]any{"file_path": "/" + secret}, nil),
		tool("PostToolUse", "Grep", map[string]any{"pattern": secret}, nil),
		tool("PostToolUse", "WebSearch", map[string]any{"query": secret}, nil),
		tool("PostToolUse", "Bash", map[string]any{"command": "git status && cat " + secret + " | grep x"}, nil),
		tool("PostToolUse", "Bash", map[string]any{"command": "echo " + secret + " > out.txt"}, nil),
		tool("PostToolUse", "Edit", map[string]any{"file_path": "/" + secret}, nil),
		tool("PostToolUseFailure", "Bash", map[string]any{"command": "make " + secret}, map[string]any{"error": secret}),
		tool("PostToolUseFailure", "Edit", map[string]any{"file_path": "/" + secret}, map[string]any{"error": secret, "is_interrupt": true}),
		tool("PostToolUse", "Agent", map[string]any{"prompt": secret}, nil),
		tool("PostToolUse", "mcp__"+secret+"__do", map[string]any{"x": secret}, nil),
		tool("PreToolUse", "Bash", map[string]any{"command": secret}, nil),
		other("Notification", map[string]any{"message": secret}),
		other("Stop", map[string]any{"last_assistant_message": secret}),
	}
}

var guildAllowed = map[string]bool{"k": true, "ok": true, "s": true}

// actions parses guild actions out of a hook's output (reports, if any, are skipped).
func actions(t *testing.T, name, out string) []map[string]any {
	t.Helper()
	if strings.Contains(out, secret) || strings.Contains(out, salt) {
		t.Errorf("%s: LEAK: %s", name, out)
	}
	var as []map[string]any
	for _, line := range strings.Split(out, "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(line), &m) != nil || m["k"] == nil {
			continue
		}
		if strings.Contains(line, session) {
			t.Errorf("%s: an action carries the session id: %s", name, line)
		}
		for k := range m {
			if !guildAllowed[k] {
				t.Errorf("%s: field %q not allowed", name, k)
			}
		}
		as = append(as, m)
	}
	return as
}

func TestGuildGolden(t *testing.T) {
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			conf := writeGuildConf(t, "http://unused")
			var all strings.Builder
			for _, in := range guildInputs(t) {
				out, _ := run(t, s, conf, in, "--dry-run")
				for _, a := range actions(t, s.name, out) {
					b, _ := json.Marshal(a)
					all.Write(append(b, '\n'))
				}
			}
			if *update && s.name == "bash" {
				os.WriteFile(guildGolden, []byte(all.String()), 0o644)
			}
			want, err := os.ReadFile(guildGolden)
			if err != nil {
				t.Fatal(err)
			}
			if all.String() != string(want) {
				t.Errorf("actions differ from %s\n got %s\nwant %s", guildGolden, all.String(), want)
			}
		})
	}
}

// Without TW_GUILD=1 (or without a key) no action is printed or sent: only the reports.
func TestGuildOffByDefault(t *testing.T) {
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "hook.env")
			os.WriteFile(p, []byte("TW_URL=http://unused\nTW_TOKEN=tw_testtoken\nTW_MACHINE=laptop\nTW_GUILD=1\nTW_SALT=short\n"), 0o600)
			for _, conf := range []string{writeConf(t, "http://unused"), p} {
				for _, in := range guildInputs(t) {
					out, _ := run(t, s, conf, in, "--dry-run")
					if as := actions(t, s.name, out); len(as) > 0 {
						t.Errorf("guild off, printed %v", as)
					}
				}
			}
		})
	}
}

// A tool call sends its action at once to /api/guild/event, and no report; Stop sends both.
func TestGuildSends(t *testing.T) {
	inputs := guildInputs(t)
	for _, s := range scripts(t) {
		t.Run(s.name, func(t *testing.T) {
			c := newCapture(t, 0)
			conf := writeGuildConf(t, c.srv.URL)
			if out, _ := run(t, s, conf, inputs[1]); out != "" {
				t.Errorf("hook printed %q", out)
			}
			select {
			case body := <-c.bodies:
				if p := <-c.paths; p != "/api/guild/event" {
					t.Errorf("posted to %s", p)
				}
				if auth := <-c.auth; auth != "Bearer tw_testtoken" {
					t.Errorf("auth header %q", auth)
				}
				if as := actions(t, s.name, string(body)); len(as) != 1 || as[0]["k"] != "look" {
					t.Errorf("sent %s", body)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("nothing sent")
			}
			select {
			case body := <-c.bodies:
				t.Errorf("a tool call sent more: %s", body)
			case <-time.After(3 * time.Second):
			}
			run(t, s, conf, inputs[len(inputs)-1])
			got := map[string]int{}
			for i := 0; i < 2; i++ {
				select {
				case <-c.bodies:
					<-c.auth
					got[<-c.paths]++
				case <-time.After(10 * time.Second):
					t.Fatalf("Stop sent only %v", got)
				}
			}
			if got["/api/guild/event"] != 1 || got["/api/reports"] != 1 {
				t.Errorf("Stop sent %v", got)
			}
		})
	}
}
