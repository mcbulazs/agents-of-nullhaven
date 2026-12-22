package server

import (
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mcbulazs/tokenworks/internal/auth"
	"github.com/mcbulazs/tokenworks/internal/encounter"
	"github.com/mcbulazs/tokenworks/internal/fight"
	"github.com/mcbulazs/tokenworks/internal/store"
	"github.com/mcbulazs/tokenworks/internal/turns"
)

// The player page (/hero): shown to the signed-in player only.
// It shows only this player's own hero and data, never anyone else's (game-loop.md 7).

var heroFuncs = template.FuncMap{
	"when":    func(t time.Time) string { return t.UTC().Format("Jan 2 15:04") + " UTC" },
	"ui":      uiURL,
	"cardArt": func(kind string) string { return uiURL("card-" + strings.ToLower(kind) + ".png") },
	"mapArt":  func(far string) string { return uiURL("map-" + far + ".jpg") },
	"mid":     func(a, b float64) float64 { return (a + b) / 2 },
	"dotX":    func(p encounter.Position) string { return fmt.Sprintf("%.1f", 120+p.X*100) },
	"dotY":    func(p encounter.Position) string { return fmt.Sprintf("%.1f", 80+p.Y*60) },
	"pct": func(a, b int) int {
		if b <= 0 {
			return 0
		}
		return min(100, a*100/b)
	},
}

var playerTmpl = template.Must(template.New("player.html").Funcs(heroFuncs).
	ParseFS(templates, "templates/player.html", "templates/personality.html", "templates/style.css.html"))

// InstallCodeTTL is how long an install code works (once).
const InstallCodeTTL = time.Hour

// pageCard is a turn's encounter (internal/encounter), which the map's places are made of.
type pageCard struct {
	Kind, Twist string
	Reason      string
	End         time.Time
	ID, Fight   string // the turn's hash; run.js's kind
	Key         store.CardKey
}

type playerPage struct {
	Tab        string // map, hero or account (steps 9 and 10)
	Name       string
	Login      string // GitHub login, shown as "signed in as"
	Position   encounter.Position
	Corner     string
	Tendencies []string
	Reports    []store.Report
	Machines   []store.Machine
	Notice     string // a notice after an action
	Public     bool
	Base       string // the server's address, for the install commands
	Install    string // a fresh install code, shown once; empty otherwise
	Operator   string
	ProtoURL   string
	Retention  int  // days
	GuildOn    bool // the player plays the guild (guild-p1): its data is listed too
	// The game side (step 6): only on the owner's page, never on the public one (rule 7).
	Class             string // "" before the first fight
	ClassName         string
	Classes           []classChoice
	Level, Into, Need int
	Items             []heroItem
	Waiting           int // places to fight now, on the tab
	Map               *mapPage
	Passives          []fight.Passive // picked, for the current class
	PassivePick       []fight.Passive // the three to pick from now, if a passive level is reached
	PassiveAt         int
	Slots             []heroItem // every slot, empty ones with no Name
}

type heroItem struct{ Slot, Name, Rarity, Says string }

// hero finds the signed-in player; on false it has answered (a redirect to the start page).
func (s *Server) hero(w http.ResponseWriter, r *http.Request) (store.Player, bool) {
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

// heroOf replays the reports through a hero, one hero per player: every machine of theirs
// feeds it. cards is newest first and is for the owner's page only.
func (s *Server) heroOf(name string, reports []store.Report) (pos encounter.Position, cards []pageCard) {
	var ts []encounter.Turn
	for _, rep := range reports {
		t := turns.FromReport(rep)
		t.Hero = name
		ts = append(ts, t)
	}
	ts = turns.Merge(nil, ts) // in order of their end
	hero := encounter.NewHero(encounter.ClaudeCode)
	for _, t := range ts {
		c := hero.Next(t)
		// The card names its kind; the reason need not say it again.
		reason := strings.TrimPrefix(c.Reason, c.Kind.String()+": ")
		if reason != "" {
			reason = strings.ToUpper(reason[:1]) + reason[1:]
		}
		pc := pageCard{Kind: c.Kind.String(), Reason: reason, End: t.End,
			ID: cardID(t.Session, t.ID), Fight: fight.Kind(c.Kind), Key: store.CardKey{Session: t.Session, Turn: t.ID}}
		if c.Twist != encounter.None {
			pc.Twist = c.Twist.String()
		}
		cards = append(cards, pc)
	}
	slices.Reverse(cards)
	if len(ts) == 0 {
		return encounter.Position{}, cards
	}
	// The window ends at the latest turn, not at now: a hero must not drift to the middle
	// while its owner is away (that would tell others they haven't worked lately).
	return hero.Position(ts[len(ts)-1].End), cards
}

// describe names a position; a hero with no reports at all is still forming.
func describe(p encounter.Position, reports int) (corner string, tendencies []string) {
	if reports == 0 {
		return "Still forming", nil
	}
	return p.Name(), p.Tendencies()
}

// heroTab shows one tab of the signed-in player's guild hall: the map, the hero, or the account
// with every stored report.
func (s *Server) heroTab(tab string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.hero(w, r)
		if !ok {
			return
		}
		// a guild player's game is the guild; the hero is kept, but only the account is shown
		if tab != "account" {
			if on, err := s.store.GuildOn(r.Context(), p.ID); err != nil {
				s.internal(w, err)
				return
			} else if on {
				http.Redirect(w, r, "/guild", http.StatusSeeOther)
				return
			}
		}
		s.renderHero(w, r, p, tab, func(pg *playerPage) { pg.Notice = doneNotice(r.URL.Query().Get("done")) })
	}
}

// doneNotice is the notice after an action, which redirects to its tab with ?done=.
func doneNotice(done string) string {
	switch done {
	case "reports":
		return "Your reports are deleted. New turns still scout the map; leave the game to stop that."
	case "removed":
		return "Removed a computer: it can't send reports any more. What it scouted stays on your map."
	case "public":
		return "Saved."
	case "gone":
		return "There's no fight there now: the map has moved on."
	case "scout":
		return "Order given: your agent's next turns scout that way."
	case "unscout":
		return "Order taken back: the hero scouts by its own nature."
	case "noscout":
		return "The hero can't scout there: nothing hides in the fog there any more."
	case "passive":
		return "Passive learned. It works from your next fight on."
	case "picked":
		return "Your hero already has a passive for that level."
	case "class":
		return "Class changed. Your level and items stay; your weapon follows the new class."
	}
	return ""
}

// renderHero builds the owner's page; tweak may add a notice or an install code.
func (s *Server) renderHero(w http.ResponseWriter, r *http.Request, p store.Player, tab string, tweak func(*playerPage)) {
	ctx := r.Context()
	st, hv, err := s.changeMap(ctx, p, nil)
	if err != nil {
		s.internal(w, err)
		return
	}
	machines, err := s.store.PlayerMachines(ctx, p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	h, err := s.store.HeroState(ctx, p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	page := playerPage{Tab: tab, Name: p.Name, Login: p.GitHubLogin, Operator: s.Operator, ProtoURL: s.ProtoURL, Position: hv.pos,
		Machines: machines, Public: p.Public, Base: s.base(r), Retention: int(store.ReportRetention.Hours() / 24), Waiting: readyIn(st)}
	if page.GuildOn, err = s.store.GuildOn(ctx, p.ID); err != nil {
		s.internal(w, err)
		return
	}
	page.Corner, page.Tendencies = describe(page.Position, len(hv.reports))
	gameSide(h, &page)
	if tab == "map" {
		region, key, ok := spot(r.URL.Query().Get("place"))
		if !ok {
			region = -1
			if n, err := strconv.Atoi(r.URL.Query().Get("region")); err == nil {
				region = n
			}
		}
		page.Map = mapView(st, hv, h, region, key)
	}
	for _, slot := range fight.Slots {
		it := heroItem{Slot: slot}
		for _, have := range page.Items {
			if have.Slot == slot {
				it = have
			}
		}
		page.Slots = append(page.Slots, it)
	}
	slices.Reverse(hv.reports)
	page.Reports = hv.reports
	if tweak != nil {
		tweak(&page)
	}
	s.html(w, playerTmpl, page)
}

// postNewMachine makes a one-time install code and shows it in the answer itself: it is
// kept nowhere in the clear, so the page can't be shown again.
func (s *Server) postNewMachine(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	code := auth.NewSecret(InstallPrefix, 16)
	now := s.now().UTC()
	if err := s.store.CreateInstallCode(r.Context(), p.ID, s.hasher.Hash(code), now, now.Add(InstallCodeTTL)); err != nil {
		s.internal(w, err)
		return
	}
	s.renderHero(w, r, p, "account", func(pg *playerPage) { pg.Install = code })
}

// postRemoveMachine revokes one of the player's own computers; anyone else's id is a 404.
func (s *Server) postRemoveMachine(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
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
	http.Redirect(w, r, "/hero/account?done=removed", http.StatusSeeOther)
}

// postPublic saves the "show my hero to everyone" checkbox (absent = off).
func (s *Server) postPublic(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	if err := s.store.SetPublic(r.Context(), p.ID, r.PostFormValue("public") == "on"); err != nil {
		s.internal(w, err)
		return
	}
	http.Redirect(w, r, "/hero/account?done=public", http.StatusSeeOther)
}

// publicPage is what everyone may see of a public hero: nothing but the hero itself. No
// cards, counts, dates, computers or GitHub login (game-loop.md 7).
type publicPage struct {
	Name       string
	Position   encounter.Position
	Corner     string
	Tendencies []string
	Operator   string
}

// publicCut is where a public hero's turns stop: Monday 00:00 UTC of the current week.
// Turns after it wait for next week. Built from every turn, the dot would move a little
// with each one, and anyone reloading /h/<name> would see when its owner works
// (game-loop.md 7); this way it changes at most once a week.
func publicCut(now time.Time) time.Time {
	now = now.UTC()
	d := (int(now.Weekday()) + 6) % 7 // days since Monday
	return time.Date(now.Year(), now.Month(), now.Day()-d, 0, 0, 0, 0, time.UTC)
}

// beforePublicCut keeps the reports (oldest first) whose turn ended before publicCut.
func beforePublicCut(reports []store.Report, now time.Time) []store.Report {
	cut := publicCut(now)
	var out []store.Report
	for _, r := range reports {
		if r.End.Before(cut) {
			out = append(out, r)
		}
	}
	return out
}

var publicTmpl = template.Must(template.New("public.html").Funcs(heroFuncs).
	ParseFS(templates, "templates/public.html", "templates/personality.html", "templates/style.css.html"))

// getPublicHero shows a public hero. A private hero and a name nobody has answer the same.
func (s *Server) getPublicHero(w http.ResponseWriter, r *http.Request) {
	if !s.allowPage() {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return
	}
	name := r.PathValue("name")
	if !reName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	p, err := s.store.PlayerByName(r.Context(), name)
	if err == nil && p.Public {
		// a guild player has no public page (guild-p1: never a tracker)
		var on bool
		if on, err = s.store.GuildOn(r.Context(), p.ID); err == nil && on {
			err = store.ErrNotFound
		}
	}
	if err != nil || !p.Public {
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			slog.Error("public hero lookup failed", "err", err)
		}
		http.NotFound(w, r)
		return
	}
	reports, err := s.store.PlayerReports(r.Context(), p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	reports = beforePublicCut(reports, s.now())
	pg := publicPage{Name: p.Name, Operator: s.Operator}
	pg.Position, _ = s.heroOf(p.Name, reports)
	pg.Corner, pg.Tendencies = describe(pg.Position, len(reports))
	s.html(w, publicTmpl, pg)
}

// postDeleteReports deletes every report of the player; the hook keeps working.
func (s *Server) postDeleteReports(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	s.mapMu.Lock() // an open map must not bring the deleted turns back
	_, err := s.store.DeletePlayerReports(r.Context(), p.ID)
	s.mapMu.Unlock()
	if err != nil {
		s.internal(w, err)
		return
	}
	http.Redirect(w, r, "/hero/account?done=reports", http.StatusSeeOther)
}

// postLeave deletes the player and everything their machines sent; their tokens
// stop working.
func (s *Server) postLeave(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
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
<p>Your hero, your reports and your sign-in are gone, and your computers' tokens no longer work.</p>
<p>To remove the hook too, delete the three <code>tw-hook</code> entries from Claude Code's
<code>settings.json</code> (<code>~/.claude/settings.json</code>, or
<code>%USERPROFILE%\.claude\settings.json</code> on Windows), then the files
<code>~/.claude/hooks/tw-hook.*</code> and <code>~/.config/tokenworks</code>
(<code>%APPDATA%\tokenworks</code> on Windows). Until then it sends reports the server
refuses.</p>
</main></body></html>`)))
