package server

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mcbulazs/tokenworks/internal/encounter"
	"github.com/mcbulazs/tokenworks/internal/store"
	"github.com/mcbulazs/tokenworks/internal/turns"
)

// The player page (docs/plans/phase-a.md A4.2): a private link per player, no accounts yet.
// It shows only this player's own hero and data, never anyone else's (game-loop.md 7).

var reLink = regexp.MustCompile(`^pl_[a-z0-9]{1,100}$`)

var playerTmpl = template.Must(template.New("player.html").Funcs(template.FuncMap{
	"when": func(t time.Time) string { return t.UTC().Format("Jan 2 15:04") + " UTC" },
	"dotX": func(p encounter.Position) string { return fmt.Sprintf("%.1f", 120+p.X*100) },
	"dotY": func(p encounter.Position) string { return fmt.Sprintf("%.1f", 80+p.Y*60) },
}).ParseFS(templates, "templates/player.html", "templates/style.css.html"))

type pageCard struct {
	Kind, Twist string
	Reason      string
	Helpers     int
	End         time.Time
}

type playerPage struct {
	Name       string
	Link       string // the page's own path
	Position   encounter.Position
	Corner     string
	Tendencies []string
	Cards      []pageCard // newest first
	More       int        // cards not shown
	Reports    []store.Report
	Machines   []store.Machine
	Deleted    string // a notice after a delete
	Operator   string
	ProtoURL   string
	Retention  int // days
}

// maxCards is how many cards the page lists.
const maxCards = 60

// player finds the page's player from the link in the path; on false it has answered.
func (s *Server) player(w http.ResponseWriter, r *http.Request) (store.Player, string, bool) {
	link := r.PathValue("link")
	if !reLink.MatchString(link) {
		http.NotFound(w, r)
		return store.Player{}, "", false
	}
	if !s.allowOpen() {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return store.Player{}, "", false
	}
	p, err := s.store.PlayerByLinkHash(r.Context(), s.hasher.Hash(link))
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return p, "", false
	} else if err != nil {
		s.internal(w, err)
		return p, "", false
	}
	return p, "/p/" + link, true
}

// getPlayer shows the hero, its cards and every stored report of the player.
func (s *Server) getPlayer(w http.ResponseWriter, r *http.Request) {
	p, self, ok := s.player(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	reports, err := s.store.PlayerReports(ctx, p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	machines, err := s.store.PlayerMachines(ctx, p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	// One hero per player: every machine of theirs feeds it.
	var ts []encounter.Turn
	for _, rep := range reports {
		t := turns.FromReport(rep)
		t.Hero = p.Name
		ts = append(ts, t)
	}
	ts = turns.Merge(nil, ts) // in order of their end
	hero := encounter.NewHero(encounter.ClaudeCode)
	page := playerPage{Name: p.Name, Link: self, Operator: s.Operator, ProtoURL: s.ProtoURL,
		Machines: machines, Retention: int(store.ReportRetention.Hours() / 24)}
	for _, t := range ts {
		c := hero.Next(t)
		// The card names its kind; the reason need not say it again.
		reason := strings.TrimPrefix(c.Reason, c.Kind.String()+": ")
		if reason != "" {
			reason = strings.ToUpper(reason[:1]) + reason[1:]
		}
		pc := pageCard{Kind: c.Kind.String(), Reason: reason, Helpers: c.Helpers, End: t.End}
		if c.Twist != encounter.None {
			pc.Twist = c.Twist.String()
		}
		page.Cards = append(page.Cards, pc)
	}
	slices.Reverse(page.Cards)
	if n := len(page.Cards); n > maxCards {
		page.More, page.Cards = n-maxCards, page.Cards[:maxCards]
	}
	page.Position = hero.Position(s.now())
	page.Corner = page.Position.Name()
	page.Tendencies = page.Position.Tendencies()
	slices.Reverse(reports)
	page.Reports = reports
	switch r.URL.Query().Get("done") {
	case "reports":
		page.Deleted = "Your reports are deleted. New turns still make cards; leave the game to stop that."
	}
	s.html(w, playerTmpl, page)
}

// postDeleteReports deletes every report of the player; the hook keeps working.
func (s *Server) postDeleteReports(w http.ResponseWriter, r *http.Request) {
	p, self, ok := s.player(w, r)
	if !ok {
		return
	}
	if _, err := s.store.DeletePlayerReports(r.Context(), p.ID); err != nil {
		s.internal(w, err)
		return
	}
	http.Redirect(w, r, self+"?done=reports", http.StatusSeeOther)
}

// postLeave deletes the player and everything their machines sent; their tokens and page
// link stop working.
func (s *Server) postLeave(w http.ResponseWriter, r *http.Request) {
	p, _, ok := s.player(w, r)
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
	s.html(w, leftTmpl, nil)
}

var leftTmpl = template.Must(template.New("left").Parse(strings.TrimSpace(`
<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Agents of Nullhaven</title>
<style>body{margin:0;background:#14151b;color:#dcdfe6;font:15px/1.5 system-ui,sans-serif}main{max-width:640px;margin:0 auto;padding:28px 18px}code{font:13px ui-monospace,monospace}</style>
</head><body><main>
<h1>Everything is deleted</h1>
<p>Your hero, your reports and this page are gone, and your computers' tokens no longer work.</p>
<p>To remove the hook too, delete the three <code>tw-hook</code> entries from Claude Code's
<code>settings.json</code> (<code>~/.claude/settings.json</code>, or
<code>%USERPROFILE%\.claude\settings.json</code> on Windows), then the files
<code>~/.claude/hooks/tw-hook.*</code> and <code>~/.config/tokenworks</code>
(<code>%APPDATA%\tokenworks</code> on Windows). Until then it sends reports the server
refuses.</p>
</main></body></html>`)))
