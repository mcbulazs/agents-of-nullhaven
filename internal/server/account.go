package server

import (
	"errors"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/guildui"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// The account page (/account): the signed-in player's computers, data and leaving. Shown to
// that player only. The game itself is the guild (/guild); the hero game is gone
// (docs/plans/hero-removal.md).

var pageFuncs = template.FuncMap{
	"when": func(t time.Time) string { return t.UTC().Format("Jan 2 15:04") + " UTC" },
	"day":  func(t time.Time) string { return t.UTC().Format("Jan 2") },
	"ui":   uiURL,
	"pct": func(a, b int) int {
		if b <= 0 {
			return 0
		}
		return min(100, a*100/b)
	},
}

var accountTmpl = template.Must(template.New("account.html").Funcs(pageFuncs).
	ParseFS(templates, "templates/account.html", "templates/game.css.html"))

// InstallCodeTTL is how long an install code works (once).
const InstallCodeTTL = time.Hour

type accountPage struct {
	Tab      string // "account" (the menu)
	Name     string
	Login    string // GitHub login, shown as "signed in as"
	Machines []store.Machine
	Notice   string // a notice after an action
	Base     string // the server's address, for the install commands
	Install  string // a fresh install code, shown once; empty otherwise
	Operator string
	GuildOn  bool // the player is in the guild test
	Version  string
}

// player is the signed-in player for a page; signed out goes to the front page.
func (s *Server) player(w http.ResponseWriter, r *http.Request) (store.Player, bool) {
	if !s.allowPage() {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return store.Player{}, false
	}
	p, ok := s.signedIn(w, r)
	if !ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
	return p, ok
}

// landing is where a signed-in player belongs: the guild, or (not in the test) the account.
func (s *Server) landing(r *http.Request, p store.Player) string {
	if on, err := s.store.GuildOn(r.Context(), p.ID); err == nil && on {
		return "/guild"
	}
	return "/account"
}

// getOld sends every old /hero address to where the player belongs now.
func (s *Server) getOld(w http.ResponseWriter, r *http.Request) {
	p, ok := s.player(w, r)
	if !ok {
		return
	}
	http.Redirect(w, r, s.landing(r, p), http.StatusSeeOther)
}

func (s *Server) getAccount(w http.ResponseWriter, r *http.Request) {
	p, ok := s.player(w, r)
	if !ok {
		return
	}
	s.renderAccount(w, r, p, func(pg *accountPage) { pg.Notice = doneNotice(r.URL.Query().Get("done")) })
}

// doneNotice is the notice after an action, which redirects to the page with ?done=.
func doneNotice(done string) string {
	if done == "removed" {
		return "Removed a computer: it can't send anything any more."
	}
	return ""
}

func (s *Server) renderAccount(w http.ResponseWriter, r *http.Request, p store.Player, tweak func(*accountPage)) {
	ctx := r.Context()
	machines, err := s.store.PlayerMachines(ctx, p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	page := accountPage{Tab: "account", Name: p.Name, Login: p.GitHubLogin, Operator: s.Operator, Machines: machines, Base: s.base(r), Version: guildui.Version()}
	if page.GuildOn, err = s.store.GuildOn(ctx, p.ID); err != nil {
		s.internal(w, err)
		return
	}
	if tweak != nil {
		tweak(&page)
	}
	s.htmlCSP(w, accountTmpl, page, guildPageCSP)
}

// postNewMachine makes a one-time install code and shows it in the answer itself: it is
// kept nowhere in the clear, so the page can't be shown again.
func (s *Server) postNewMachine(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.player(w, r)
	if !ok {
		return
	}
	code := auth.NewSecret(InstallPrefix, 16)
	now := s.now().UTC()
	if err := s.store.CreateInstallCode(r.Context(), p.ID, s.hasher.Hash(code), now, now.Add(InstallCodeTTL)); err != nil {
		s.internal(w, err)
		return
	}
	s.renderAccount(w, r, p, func(pg *accountPage) { pg.Install = code })
}

// postRemoveMachine revokes one of the player's own computers; anyone else's id is a 404.
func (s *Server) postRemoveMachine(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.player(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch err := s.store.RemoveMachine(r.Context(), p.ID, id, s.now().UTC()); {
	case errors.Is(err, store.ErrNotFound):
		http.NotFound(w, r)
		return
	case err != nil:
		s.internal(w, err)
		return
	}
	http.Redirect(w, r, "/account?done=removed", http.StatusSeeOther)
}

// postLeave deletes the player and everything their machines sent; their tokens
// stop working.
func (s *Server) postLeave(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.player(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	if r.PostFormValue("confirm") != "yes" {
		http.Error(w, "tick the box to confirm, then press the button again", http.StatusBadRequest)
		return
	}
	if err := s.store.DeletePlayer(r.Context(), p.ID, s.now().UTC()); err != nil {
		s.internal(w, err)
		return
	}
	s.clearCookie(w, r, cookieLogin)
	s.html(w, leftTmpl, nil)
}

var leftTmpl = template.Must(template.New("left").Parse(strings.TrimSpace(`
<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Agents of Nullhaven</title>
<style>body{margin:0;background:#14151b;color:#dcdfe6;font:15px/1.5 system-ui,sans-serif}main{max-width:640px;margin:0 auto;padding:28px 18px}code{font:13px ui-monospace,monospace}</style>
</head><body><main>
<h1>Everything is deleted</h1>
<p>Your guild, your sign-in and your computers are gone, and your computers' tokens no longer work.</p>
<p>To remove the hook too, delete the <code>tw-hook</code> entries from Claude Code's
<code>settings.json</code> (<code>~/.claude/settings.json</code>, or
<code>%USERPROFILE%\.claude\settings.json</code> on Windows), then the files
<code>~/.claude/hooks/tw-hook.*</code> and <code>~/.config/agents-of-nullhaven</code>
(<code>%APPDATA%\agents-of-nullhaven</code> on Windows). Until then it sends actions the server
refuses.</p>
</main></body></html>`)))
