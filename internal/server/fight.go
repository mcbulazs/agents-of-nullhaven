package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"

	"github.com/mcbulazs/tokenworks/internal/encounter"
	"github.com/mcbulazs/tokenworks/internal/fight"
	"github.com/mcbulazs/tokenworks/internal/store"
)

// Playable cards (docs/plans/phase-a.md step 6). The browser runs the fight with the engine in
// internal/fight; the server hands out the seed and the difficulty and keeps the result. The
// client is trusted: there is no ranking, so a cheat only changes the cheater's own hero.

var reCard = regexp.MustCompile(`^[0-9a-f]{16}$`)

// cardID names a card in URLs: a hash of its turn, so session ids don't show in the address.
func cardID(session, turn string) string {
	f := fnv.New64a()
	f.Write([]byte(session + "\x00" + turn))
	return fmt.Sprintf("%016x", f.Sum64())
}

// fightCSP lets the fight page run its own scripts and post its result; every other page
// keeps cspHeader (no scripts at all).
const fightCSP = "default-src 'none'; script-src 'self'; connect-src 'self'; style-src 'unsafe-inline'; img-src 'self' data:; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

var fightTmpl = template.Must(template.New("fight.html").Funcs(heroFuncs).
	ParseFS(templates, "templates/fight.html", "templates/style.css.html"))

// fightData is what the page's script gets (as JSON in the page).
type fightData struct {
	Card       string       `json:"card"`
	Kind       string       `json:"kind"` // the card's kind (Explore, Waves, Swarm, Boss)
	Fight      string       `json:"fight"`
	Reason     string       `json:"reason"`
	Seed       uint32       `json:"seed"`
	Difficulty float64      `json:"difficulty"`
	Hero       fightHero    `json:"hero"`
	XP         fightXP      `json:"xp"`
	Rules      fightXPRules `json:"rules"`
}

type fightHero struct {
	Name  string            `json:"name"`
	Cls   string            `json:"cls"`
	X     float64           `json:"x"`
	Y     float64           `json:"y"`
	Level int               `json:"level"`
	Items []json.RawMessage `json:"items"`
}

type fightXP struct {
	Level int `json:"level"`
	Into  int `json:"into"`
	Need  int `json:"need"`
}

type fightXPRules struct {
	Win  int `json:"win"`
	Loss int `json:"loss"`
}

type fightPage struct {
	Name     string
	Card     pageCard
	Classes  []classChoice
	Data     template.JS // JSON for the script (json.Marshal escapes <, > and &); empty on the class pick
	Operator string
}

type classChoice struct{ Key, Name, About string }

var classChoices = []classChoice{
	{"blade", "Blade", "melee: tough, steady hits"},
	{"bow", "Bow", "ranged: fast, light hits"},
	{"spark", "Spark", "caster: slow, heavy hits, quick charge"},
}

// findCard finds one of the player's cards by id, with the hero's position.
func (s *Server) findCard(r *http.Request, p store.Player, id string) (pageCard, encounter.Position, bool, error) {
	if !reCard.MatchString(id) {
		return pageCard{}, encounter.Position{}, false, nil
	}
	reports, err := s.store.PlayerReports(r.Context(), p.ID)
	if err != nil {
		return pageCard{}, encounter.Position{}, false, err
	}
	pos, cards := s.heroOf(p.Name, reports)
	for _, c := range cards {
		if c.ID == id {
			return c, pos, true, nil
		}
	}
	return pageCard{}, encounter.Position{}, false, nil
}

// getFight shows a card's fight, or first the class pick.
func (s *Server) getFight(w http.ResponseWriter, r *http.Request) {
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	c, pos, found, err := s.findCard(r, p, r.PathValue("card"))
	if err != nil {
		s.internal(w, err)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	fought, err := s.store.FoughtCards(r.Context(), p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	if _, done := fought[c.Key]; done {
		http.Redirect(w, r, "/hero?done=fought", http.StatusSeeOther)
		return
	}
	h, err := s.store.HeroState(r.Context(), p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	page := fightPage{Name: p.Name, Card: c, Classes: classChoices, Operator: s.Operator}
	if h.Class != "" {
		level, into, need := fight.Level(h.XP)
		d := fightData{Card: c.ID, Kind: c.Kind, Fight: c.Fight, Reason: c.Reason,
			Seed: fight.Seed(p.ID, c.Key.Session, c.Key.Turn), Difficulty: fight.Difficulty(h.Class, level),
			Hero:  fightHero{Name: p.Name, Cls: h.Class, X: pos.X, Y: pos.Y, Level: level, Items: []json.RawMessage{}},
			XP:    fightXP{Level: level, Into: into, Need: need},
			Rules: fightXPRules{Win: fight.XPFor(true), Loss: fight.XPFor(false)}}
		for _, slot := range fight.Slots {
			if it, ok := h.Items[slot]; ok {
				d.Hero.Items = append(d.Hero.Items, json.RawMessage(it))
			}
		}
		b, _ := json.Marshal(d)
		page.Data = template.JS(b)
	}
	s.htmlCSP(w, fightTmpl, page, fightCSP)
}

// postClass sets the hero's class (the weapon follows it) and goes on to the card's fight if
// one is named.
func (s *Server) postClass(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	class := r.PostFormValue("class")
	if !fight.ValidClass(class) {
		http.Error(w, "pick a class", http.StatusBadRequest)
		return
	}
	h, err := s.store.HeroState(r.Context(), p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	weapon := ""
	if old, ok := h.Items["weapon"]; ok && h.Class != class {
		weapon = fight.Reweapon(old, class)
	}
	if err := s.store.SetClass(r.Context(), p.ID, class, weapon); err != nil {
		s.internal(w, err)
		return
	}
	if card := r.PostFormValue("card"); reCard.MatchString(card) {
		http.Redirect(w, r, "/hero/fight/"+card, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/hero?done=class", http.StatusSeeOther)
}

// postFightResult keeps a fight's result once: XP, and on a win the item the player picked.
func (s *Server) postFightResult(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	var in struct {
		Win  bool            `json:"win"`
		Item json.RawMessage `json:"item"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		httpError(w, http.StatusBadRequest, "bad result")
		return
	}
	c, _, found, err := s.findCard(r, p, r.PathValue("card"))
	if err != nil {
		s.internal(w, err)
		return
	}
	if !found {
		httpError(w, http.StatusNotFound, "no such card")
		return
	}
	h, err := s.store.HeroState(r.Context(), p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	if h.Class == "" {
		httpError(w, http.StatusConflict, "pick a class first")
		return
	}
	xp := fight.XPFor(in.Win)
	before, _, _ := fight.Level(h.XP)
	level, into, need := fight.Level(h.XP + xp)
	slot, item := "", ""
	if len(in.Item) > 0 && string(in.Item) != "null" {
		if !in.Win {
			httpError(w, http.StatusBadRequest, "no loot from a loss")
			return
		}
		raw := in.Item
		if w := fight.Reweapon(string(raw), h.Class); w != "" {
			raw = json.RawMessage(w) // the class may have changed in another tab since the roll
		}
		it, b, err := fight.CheckItem(raw, h.Class, level)
		if err != nil {
			httpError(w, http.StatusBadRequest, "not an item this hero could win")
			return
		}
		slot, item = it.Slot, string(b)
	}
	switch err := s.store.RecordFight(r.Context(), p.ID, c.Key, store.FightResult{Win: in.Win, XP: xp, Slot: slot, Item: item}); {
	case errors.Is(err, store.ErrFought):
		httpError(w, http.StatusConflict, "this card has been fought")
		return
	case err != nil:
		s.internal(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]any{"xp": xp, "level": level, "into": into, "need": need, "levelUp": level > before})
}

// serveFightFiles serves the engine, loot, rules and art at /fight/, no folder listings.
func (s *Server) serveFightFiles() http.HandlerFunc {
	files := http.StripPrefix("/fight", http.FileServer(http.FS(fight.Static())))
	return func(w http.ResponseWriter, r *http.Request) {
		ext := path.Ext(r.URL.Path)
		if strings.HasSuffix(r.URL.Path, "/") || (ext != ".js" && ext != ".json" && ext != ".png") {
			http.NotFound(w, r)
			return
		}
		if _, err := fs.Stat(fight.Static(), strings.TrimPrefix(path.Clean(r.URL.Path), "/fight/")); err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	}
}

// gameSide adds the hero's class, level, items and fight results to the owner's page.
func (s *Server) gameSide(ctx context.Context, p store.Player, page *playerPage) error {
	h, err := s.store.HeroState(ctx, p.ID)
	if err != nil {
		return err
	}
	fought, err := s.store.FoughtCards(ctx, p.ID)
	if err != nil {
		return err
	}
	page.Class, page.Classes = h.Class, classChoices
	for _, c := range classChoices {
		if c.Key == h.Class {
			page.ClassName = c.Name
		}
	}
	page.Level, page.Into, page.Need = fight.Level(h.XP)
	for _, slot := range fight.Slots {
		raw, ok := h.Items[slot]
		if !ok {
			continue
		}
		var it fight.Item
		if json.Unmarshal([]byte(raw), &it) == nil {
			page.Items = append(page.Items, heroItem{Slot: slot, Name: it.Name, Rarity: it.Rarity, Says: it.Says()})
		}
	}
	for i := range page.Cards {
		c := &page.Cards[i]
		c.Won, c.Fought = fought[c.Key]
		if !c.Fought {
			page.Waiting++
		}
	}
	return nil
}
