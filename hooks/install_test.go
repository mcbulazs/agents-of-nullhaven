package hooks_test

// The installers, end to end: a fake home with a Claude Code history, the real game server
// (internal/server) on a test port, the install command as a colleague would paste it.

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mcbulazs/tokenworks/internal/auth"
	"github.com/mcbulazs/tokenworks/internal/server"
	"github.com/mcbulazs/tokenworks/internal/store"
)

const fixtureSession = "a50df38e-1111-2222-3333-444455556666"

type game struct {
	st  *store.Store
	h   *auth.Hasher
	url string
	n   int
}

func newGame(t *testing.T) *game {
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	h, _ := auth.NewHasher(strings.Repeat("p", 32))
	// The fixture's turns end on 2026-12-18 by 10:45 UTC.
	ts := httptest.NewServer(server.New(st, h, func() time.Time { return gameNow }))
	t.Cleanup(ts.Close)
	return &game{st: st, h: h, url: ts.URL}
}

var gameNow = time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

// invite makes a sign-up invite (aon_) for the player: not accepted by the installers.
func (g *game) invite(t *testing.T, player string) string {
	code := auth.NewSecret(server.InvitePrefix, 16)
	if _, err := g.st.AddInvite(context.Background(), player, g.h.Hash(code), gameNow, gameNow.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	return code
}

// install makes an install code (aoc_) for the player, as the hero page does; a new player
// is made through an invite first.
func (g *game) install(t *testing.T, player string) string {
	return g.installFor(t, player, time.Hour)
}

func (g *game) installFor(t *testing.T, player string, ttl time.Duration) string {
	ctx := context.Background()
	find := func() (int64, bool) {
		ps, _ := g.st.Players(ctx)
		for _, p := range ps {
			if p.Name == player {
				return p.ID, true
			}
		}
		return 0, false
	}
	id, ok := find()
	if !ok {
		g.invite(t, player)
		id, _ = find()
	}
	code := auth.NewSecret(server.InstallPrefix, 16)
	if err := g.st.CreateInstallCode(ctx, id, g.h.Hash(code), gameNow, gameNow.Add(ttl)); err != nil {
		t.Fatal(err)
	}
	return code
}

// codeState says whether an install code is still unspent.
func (g *game) unspent(t *testing.T, code string) bool {
	_, err := g.st.JoinWithInstallCode(context.Background(), g.h.Hash(code), g.h.Hash("probe"), gameNow)
	return err == nil
}

// fakeHome is a home folder with Claude Code settings (another hook already in it) and the
// fixture transcript as this machine's own session.
func fakeHome(t *testing.T) string {
	home := t.TempDir()
	proj := filepath.Join(home, ".claude", "projects", "-home-u-proj")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	cp := exec.Command("cp", "-r", "testdata/transcripts/"+fixtureSession+".jsonl", "testdata/transcripts/"+fixtureSession, proj)
	if out, err := cp.CombinedOutput(); err != nil {
		t.Fatalf("cp: %v %s", err, out)
	}
	os.WriteFile(filepath.Join(home, ".claude", "settings.json"),
		[]byte(`{"theme":"dark","hooks":{"Stop":[{"hooks":[{"type":"command","command":"~/other.sh"}]}]}}`), 0o644)
	return home
}

type installer struct {
	name string
	cmd  func(g *game, home, code string) *exec.Cmd
	conf func(home string) string
}

func installers(t *testing.T) []installer {
	var out []installer
	if _, err := exec.LookPath("bash"); err == nil {
		out = append(out, installer{"bash",
			func(g *game, home, code string) *exec.Cmd {
				// As a colleague pastes it: the server fills in its own address.
				c := exec.Command("bash", "-c", "curl -fsSL "+g.url+"/install.sh | bash -s -- "+code)
				c.Env = append(os.Environ(), "HOME="+home)
				return c
			},
			func(home string) string { return filepath.Join(home, ".config", "tokenworks", "hook.env") }})
	}
	if _, err := exec.LookPath("pwsh"); err == nil {
		out = append(out, installer{"pwsh",
			func(g *game, home, code string) *exec.Cmd {
				c := exec.Command("pwsh", "-NoProfile", "-NonInteractive", "-Command",
					"& ([scriptblock]::Create((irm "+g.url+"/install.ps1))) "+code)
				c.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home, "APPDATA="+filepath.Join(home, "appdata"))
				return c
			},
			func(home string) string { return filepath.Join(home, "appdata", "tokenworks", "hook.env") }})
	}
	if len(out) == 0 {
		t.Skip("no bash or pwsh")
	}
	return out
}

func runInstall(t *testing.T, cmd *exec.Cmd, history string) string {
	t.Helper()
	cmd.Env = append(cmd.Env, "TW_HISTORY="+history)
	out, err := cmd.CombinedOutput()
	if err != nil || strings.Contains(string(out), "install: ") {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	return string(out)
}

func twHooks(t *testing.T, home string) (map[string]int, map[string]any) {
	b, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatalf("settings.json no longer JSON: %v\n%s", err, b)
	}
	n := map[string]int{}
	hooks, _ := cfg["hooks"].(map[string]any)
	for ev, groups := range hooks {
		gs, _ := groups.([]any)
		for _, g := range gs {
			hs, _ := g.(map[string]any)["hooks"].([]any)
			for _, h := range hs {
				hm := h.(map[string]any)
				if strings.Contains(hm["command"].(string), "tw-hook") {
					if hm["async"] != true {
						t.Errorf("%s hook not async: %v", ev, hm)
					}
					n[ev]++
				} else {
					n[ev+" other"]++
				}
			}
		}
	}
	return n, cfg
}

func TestInstall(t *testing.T) {
	for _, in := range installers(t) {
		t.Run(in.name, func(t *testing.T) {
			g := newGame(t)
			home := fakeHome(t)
			out := runInstall(t, in.cmd(g, home, g.install(t, "anna")), "yes")

			n, cfg := twHooks(t, home)
			if n["Stop"] != 1 || n["UserPromptSubmit"] != 1 || n["SessionEnd"] != 1 || n["Stop other"] != 1 || cfg["theme"] != "dark" {
				t.Fatalf("settings after install: %v %v", n, cfg)
			}
			backups, _ := filepath.Glob(filepath.Join(home, ".claude", "settings.json.bak-aon-*"))
			if len(backups) != 1 {
				t.Errorf("backups: %v", backups)
			}
			conf, err := os.ReadFile(in.conf(home))
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"TW_URL=" + g.url, "TW_TOKEN=tw_", "TW_MACHINE=anna-1"} {
				if !strings.Contains(string(conf), want) {
					t.Errorf("config lacks %q:\n%s", want, conf)
				}
			}
			if in.name == "bash" {
				if st, _ := os.Stat(in.conf(home)); st.Mode().Perm() != 0o600 {
					t.Errorf("config mode %v", st.Mode().Perm())
				}
			}
			// No page links any more: the player signs in with GitHub.
			if !strings.Contains(out, "Your hero: "+g.url+" (sign in with GitHub)") {
				t.Errorf("no sign-in pointer:\n%s", out)
			}
			if strings.Contains(string(conf), "TW_PAGE") || strings.Contains(out, "/p/") {
				t.Errorf("page link still handed out:\n%s", out)
			}

			// History: the last three turns of the fixture, as the hook would send them.
			p, _ := g.st.Players(context.Background())
			rs, _ := g.st.PlayerReports(context.Background(), p[0].ID)
			var turns []string
			for _, r := range rs {
				turns = append(turns, r.Turn)
			}
			if strings.Join(turns, ",") != "p-turn-6,p-turn-7,p-turn-8" {
				t.Fatalf("history sent %v, want the last three turns\n%s", turns, out)
			}

			// A second computer of the same player, history declined: hooks not doubled,
			// named anna-2.
			out = runInstall(t, in.cmd(g, home, g.install(t, "anna")), "no")
			if n, _ := twHooks(t, home); n["Stop"] != 1 || n["SessionEnd"] != 1 {
				t.Fatalf("hooks doubled: %v", n)
			}
			conf, _ = os.ReadFile(in.conf(home))
			if !strings.Contains(string(conf), "TW_MACHINE=anna-2") || strings.Contains(string(conf), "TW_PAGE") ||
				strings.Contains(out, "/p/") || !strings.Contains(out, "Your hero: "+g.url) {
				t.Errorf("second install config:\n%s\n%s", conf, out)
			}
			if rs, _ := g.st.PlayerReports(context.Background(), p[0].ID); len(rs) != 3 {
				t.Errorf("declined history still sent: %d reports", len(rs))
			}
		})
	}
}

func TestInstallRefusesBadSettings(t *testing.T) {
	for _, in := range installers(t) {
		t.Run(in.name, func(t *testing.T) {
			g := newGame(t)
			home := fakeHome(t)
			settings := filepath.Join(home, ".claude", "settings.json")
			os.WriteFile(settings, []byte("{ not json"), 0o644)
			code := g.install(t, "bob")
			cmd := in.cmd(g, home, code)
			cmd.Env = append(cmd.Env, "TW_HISTORY=no")
			out, _ := cmd.CombinedOutput()
			if !strings.Contains(string(out), "not a JSON object") {
				t.Fatalf("no refusal:\n%s", out)
			}
			if b, _ := os.ReadFile(settings); string(b) != "{ not json" {
				t.Fatal("bad settings.json was changed")
			}
			// The code was not used up.
			if !g.unspent(t, code) {
				t.Fatal("code used up although nothing was installed")
			}
		})
	}
}

func TestInstallBadCode(t *testing.T) {
	for _, in := range installers(t) {
		t.Run(in.name, func(t *testing.T) {
			g := newGame(t)
			used := g.install(t, "anna")
			runInstall(t, in.cmd(g, fakeHome(t), used), "no")
			expired := g.installFor(t, "anna", -time.Minute)
			invite := g.invite(t, "anna")
			for _, c := range []struct{ name, code, want string }{
				{"unknown", "aoc_unknowncode", "unknown install code"},
				{"used", used, "already used"},
				{"expired", expired, "expired"},
				{"nonsense", "hello", "doesn't look like an install code"},
			} {
				home := fakeHome(t)
				before, _ := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
				cmd := in.cmd(g, home, c.code)
				cmd.Env = append(cmd.Env, "TW_HISTORY=no")
				out, _ := cmd.CombinedOutput()
				if !strings.Contains(string(out), "install: ") || !strings.Contains(string(out), c.want) {
					t.Errorf("%s: no clear error:\n%s", c.name, out)
				}
				after, _ := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
				if string(before) != string(after) {
					t.Errorf("%s: settings.json changed", c.name)
				}
				if _, err := os.Stat(in.conf(home)); err == nil {
					t.Errorf("%s: hook.env written", c.name)
				}
			}

			// An invite is refused before any network call, with a pointer to the browser.
			home := fakeHome(t)
			before, _ := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
			cmd := in.cmd(g, home, invite)
			cmd.Env = append(cmd.Env, "TW_HISTORY=no")
			out, _ := cmd.CombinedOutput()
			if !strings.Contains(string(out), "That's an invite code: open your invite link in a browser, sign in with GitHub, then use Add a computer on your hero page.") {
				t.Fatalf("invite not refused with the pointer:\n%s", out)
			}
			if strings.Contains(string(out), "Joining") {
				t.Errorf("network call before refusing:\n%s", out)
			}
			after, _ := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
			if string(before) != string(after) {
				t.Error("settings.json changed by a refused invite")
			}
			if _, err := os.Stat(in.conf(home)); err == nil {
				t.Error("hook.env written for an invite")
			}
			// The invite is still good for signing up.
			if _, err := g.st.SignUp(context.Background(), g.h.Hash(invite), 5, "anna-gh", gameNow); err != nil {
				t.Errorf("invite spent by the installer: %v", err)
			}
		})
	}
}

// Review findings: history "yes" with no transcripts, or with many (ls hit by SIGPIPE), must
// not end the install before the page link; odd but valid settings survive.
func TestInstallEdgeCases(t *testing.T) {
	for _, in := range installers(t) {
		t.Run(in.name+"/no transcripts", func(t *testing.T) {
			g := newGame(t)
			home := fakeHome(t)
			os.RemoveAll(filepath.Join(home, ".claude", "projects"))
			out := runInstall(t, in.cmd(g, home, g.install(t, "anna")), "yes")
			if !strings.Contains(out, "first place on the map") {
				t.Fatalf("output:\n%s", out)
			}
		})
		t.Run(in.name+"/many transcripts", func(t *testing.T) {
			g := newGame(t)
			home := fakeHome(t)
			proj := filepath.Join(home, ".claude", "projects", "-home-u-many")
			os.MkdirAll(proj, 0o755)
			for i := range 3000 {
				os.WriteFile(filepath.Join(proj, strings.Repeat("0", 4)+string(rune('a'+i%26))+strings.Repeat("x", i%40)+string(rune('A'+i/26%26))+string(rune('a'+i/676))+".jsonl"), nil, 0o644)
			}
			out := runInstall(t, in.cmd(g, home, g.install(t, "anna")), "yes")
			if !strings.Contains(out, "Your hero") { // A5.5: the new sign-in text
				t.Fatalf("no closing text:\n%s", out)
			}
		})
		t.Run(in.name+"/odd settings", func(t *testing.T) {
			g := newGame(t)
			home := fakeHome(t)
			real := filepath.Join(home, "dotfiles-settings.json")
			os.WriteFile(real, []byte(`{"hooks":null,"permissions":{"allow":["Bash(ls)"],"deny":[]},"x":{"y":[1]}}`), 0o644)
			link := filepath.Join(home, ".claude", "settings.json")
			os.Remove(link)
			if err := os.Symlink(real, link); err != nil {
				t.Fatal(err)
			}
			runInstall(t, in.cmd(g, home, g.install(t, "anna")), "no")
			if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("settings.json is no longer a link: %v", err)
			}
			n, cfg := twHooks(t, home)
			if n["Stop"] != 1 || n["SessionEnd"] != 1 {
				t.Fatalf("hooks: %v", n)
			}
			b, _ := json.Marshal(cfg["permissions"])
			if string(b) != `{"allow":["Bash(ls)"],"deny":[]}` {
				t.Errorf("permissions changed: %s", b)
			}
			if b, _ := json.Marshal(cfg["x"]); string(b) != `{"y":[1]}` {
				t.Errorf("one-element array changed: %s", b)
			}
		})
	}
}

// --guild (-Guild): guild mode in the config with a random key, the hook on the tool events too;
// installing again keeps the key (the same sessions keep their adventurers).
func TestInstallGuild(t *testing.T) {
	for _, in := range installers(t) {
		t.Run(in.name, func(t *testing.T) {
			g := newGame(t)
			home := fakeHome(t)
			flag := " --guild"
			if in.name == "pwsh" {
				flag = " -Guild"
			}
			guildCmd := func() *exec.Cmd {
				c := in.cmd(g, home, g.install(t, "anna")+flag)
				return c
			}
			runInstall(t, guildCmd(), "no")
			n, _ := twHooks(t, home)
			for _, ev := range []string{"Stop", "UserPromptSubmit", "SessionEnd", "PostToolUse", "PostToolUseFailure"} {
				if n[ev] != 1 {
					t.Errorf("%s: %d tw-hook entries (%v)", ev, n[ev], n)
				}
			}
			conf, _ := os.ReadFile(in.conf(home))
			m := regexp.MustCompile(`(?m)^TW_SALT=([0-9a-f]{32})\r?$`).FindStringSubmatch(string(conf))
			if !strings.Contains(string(conf), "TW_GUILD=1") || m == nil {
				t.Fatalf("guild config:\n%s", conf)
			}
			runInstall(t, guildCmd(), "no")
			conf2, _ := os.ReadFile(in.conf(home))
			if !strings.Contains(string(conf2), "TW_SALT="+m[1]) {
				t.Errorf("key changed on a second install:\n%s\n%s", conf, conf2)
			}
			if n, _ := twHooks(t, home); n["PostToolUse"] != 1 {
				t.Errorf("hooks doubled: %v", n)
			}
			// A plain install leaves guild mode off.
			runInstall(t, in.cmd(g, home, g.install(t, "anna")), "no")
			if conf3, _ := os.ReadFile(in.conf(home)); strings.Contains(string(conf3), "TW_GUILD") {
				t.Errorf("guild mode left on:\n%s", conf3)
			}
			if n, _ := twHooks(t, home); n["PostToolUse"] != 0 || n["PostToolUseFailure"] != 0 || n["Stop"] != 1 {
				t.Errorf("the tool events kept the hook without --guild: %v", n)
			}
		})
	}
}
