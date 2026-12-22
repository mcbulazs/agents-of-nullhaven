package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"

	"github.com/mcbulazs/tokenworks/internal/fight"
	"github.com/mcbulazs/tokenworks/internal/store"
	"github.com/mcbulazs/tokenworks/internal/world"
)

// The fights (docs/plans/phase-a.md steps 6 and 10): one at a place on the map. The browser runs the fight with the engine in
// internal/fight; the server hands out the seed and the difficulty and keeps the result. The
// client is trusted: there is no ranking, so a cheat only changes the cheater's own hero.

// cardID names a turn on the map: a hash, so session ids stay in the reports.
func cardID(session, turn string) string {
	f := fnv.New64a()
	f.Write([]byte(session + "\x00" + turn))
	return fmt.Sprintf("%016x", f.Sum64())
}

// fightCSP lets the fight page run its own scripts and post its result; every other page
// keeps cspHeader (no scripts at all).
const fightCSP = "default-src 'none'; script-src 'self'; connect-src 'self'; style-src 'unsafe-inline'; img-src 'self' data:; font-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

var fightTmpl = template.Must(template.New("fight.html").Funcs(heroFuncs).
	ParseFS(templates, "templates/fight.html", "templates/style.css.html"))

// fightData is what the page's script gets (as JSON in the page).
type fightData struct {
	Kind   string       `json:"kind"`  // Explore, Waves, Swarm or Boss
	Fight  string       `json:"fight"` // run.js's kind
	Twist  string       `json:"twist"` // a twist room's kind ("" for none), run.js's kind
	Reason string       `json:"reason"`
	Seed   uint32       `json:"seed"` // sent back with the result: names the encounter fought
	Place  fightPlace   `json:"place"`
	Hero   fightHero    `json:"hero"`
	XP     fightXP      `json:"xp"`
	Rules  fightXPRules `json:"rules"`
}

type fightHero struct {
	Name     string            `json:"name"`
	Cls      string            `json:"cls"`
	X        float64           `json:"x"`
	Y        float64           `json:"y"`
	Level    int               `json:"level"`
	Items    []json.RawMessage `json:"items"`
	Passives []string          `json:"passives"`
}

// fightPlace is the place fought at.
type fightPlace struct {
	ID         string  `json:"id"` // "0.mill"
	Index      int     `json:"index"`
	Region     string  `json:"region"`
	Name       string  `json:"name"`
	Type       string  `json:"type"` // internal/world's place types
	Slot       string  `json:"slot"`
	Cond       string  `json:"cond"` // run.js CONDS
	CondName   string  `json:"-"`
	CondSays   string  `json:"-"`
	Reward     string  `json:"-"`
	Far        string  `json:"far"` // the backdrop
	Difficulty float64 `json:"difficulty"`
	Level      int     `json:"level"` // the enemies'
	Loot       int     `json:"loot"`  // the level loot rolls at
	Blessed    bool    `json:"blessed"`
	Depth      int     `json:"depth"`
	Sprite     string  `json:"sprite,omitempty"` // a gatekeeper's
}

// placeFor is a place of the map as the fight sees it.
func placeFor(st *world.State, h store.HeroState, region int, p world.Place) fightPlace {
	rg := fight.Regions()[region]
	level, _, _ := fight.Level(h.XP)
	depth := 0
	if region == world.Last {
		depth = st.Depth
	}
	c := condNames[p.Cond]
	fp := fightPlace{ID: spotID(region, p.Key), Index: region, Region: rg.Name, Name: p.Name, Type: p.Type, Slot: p.Slot, Cond: p.Cond,
		CondName: c[0], CondSays: c[1], Reward: rewardOf(p), Far: rg.Far, Difficulty: fight.RegionDifficulty(h.Class, region, h.XP, depth),
		Level: fight.EnemyLevel(region, level), Loot: fight.LootLevel(region, level, depth), Blessed: st.Blessed(region), Depth: depth}
	if p.Type == world.Gate {
		fp.Difficulty, fp.Loot = fight.GateDifficulty(h.Class, region, h.XP, depth)
		fp.Level, fp.Sprite = fp.Loot-depth*rg.Depth.Loot, rg.Gate.Sprite
	}
	return fp
}

// passivesOf lists the hero's passives for its class, in pick order.
func passivesOf(h store.HeroState) []string {
	out := []string{}
	for n := range fight.PassiveLevels() {
		if k, ok := h.Passives[n]; ok {
			out = append(out, k)
		}
	}
	return out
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
	Tab      string // always "map"
	Waiting  int
	Name     string
	Place    fightPlace
	Kind     string
	Twist    string
	Reason   string
	Classes  []classChoice
	Data     template.JS // JSON for the script (json.Marshal escapes <, > and &); empty on the class pick
	Operator string
	Version  string // the fight files' version, in their URL
	GuildOn  bool   // the top bar's tabs (false: the fight pages stay the hero game's; a guild player has no link to them)
}

type classChoice struct{ Key, Name, About string }

var classChoices = []classChoice{
	{"blade", "Blade", "melee: tough, steady hits"},
	{"bow", "Bow", "ranged: fast, light hits"},
	{"spark", "Spark", "caster: slow, heavy hits, quick charge"},
}

// getFight shows a place's fight, or first the class pick.
func (s *Server) getFight(w http.ResponseWriter, r *http.Request) {
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	region, key, ok := spot(r.PathValue("place"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	st, hv, err := s.changeMap(r.Context(), p, nil)
	if err != nil {
		s.internal(w, err)
		return
	}
	if region > st.Top() {
		http.NotFound(w, r)
		return
	}
	place, ok := st.Map(region).Place(key)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !st.CanFight(region, key) {
		http.Redirect(w, r, "/hero?done=gone&place="+spotID(region, key)+"#here", http.StatusSeeOther)
		return
	}
	h, err := s.store.HeroState(r.Context(), p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	f := st.Boards[region].Found[key]
	fp := placeFor(st, h, region, place)
	reason := hv.reason(f)
	if fp.Type == world.Gate {
		reason = "" // its turn only found the way in
	}
	page := fightPage{Tab: "map", Name: p.Name, Place: fp, Kind: title(f.Kind), Twist: title(f.Twist), Reason: reason, Waiting: readyIn(st),
		Classes: classChoices, Operator: s.Operator, Version: fight.Version()}
	if h.Class != "" {
		level, into, need := fight.Level(h.XP)
		d := fightData{Kind: page.Kind, Fight: f.Kind, Twist: f.Twist, Reason: page.Reason, Seed: f.Seed, Place: fp,
			Hero: fightHero{Name: p.Name, Cls: h.Class, X: hv.pos.X, Y: hv.pos.Y, Level: level, Items: []json.RawMessage{},
				Passives: passivesOf(h)},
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

// postClass sets the hero's class (the weapon follows it) and goes on to a place's fight if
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
	if region, key, ok := spot(r.PostFormValue("place")); ok {
		http.Redirect(w, r, "/hero/fight/"+spotID(region, key), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/hero/me?done=class", http.StatusSeeOther)
}

// badResult is a result the server refuses with a 400.
type badResult string

func (e badResult) Error() string { return string(e) }

// postFightResult keeps a fight's result once: the place taken or lost, XP, and on a win the
// item the player picked.
func (s *Server) postFightResult(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	var in struct {
		Seed *uint32         `json:"seed"` // the encounter fought
		Win  bool            `json:"win"`
		Item json.RawMessage `json:"item"`
		Log  json.RawMessage `json:"log"` // the fight log entry (anonymous; see AddFightLog)
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || in.Seed == nil {
		httpError(w, http.StatusBadRequest, "bad result")
		return
	}
	region, key, ok := spot(r.PathValue("place"))
	if !ok {
		httpError(w, http.StatusNotFound, "no such place")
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
	var out world.Outcome
	_, _, err = s.changeMap(r.Context(), p, func(st *world.State, hv heroView) (*store.FightResult, error) {
		if region > st.Top() {
			return nil, world.ErrNotOpen
		}
		place, ok := st.Map(region).Place(key)
		if !ok {
			return nil, world.ErrNotOpen
		}
		fp := placeFor(st, h, region, place) // before the fight changes the map
		res := &store.FightResult{XP: xp}
		if len(in.Item) > 0 && string(in.Item) != "null" {
			if !in.Win {
				return nil, badResult("no loot from a loss")
			}
			raw := in.Item
			if w := fight.Reweapon(string(raw), h.Class); w != "" {
				raw = json.RawMessage(w) // the class may have changed in another tab since the roll
			}
			it, b, err := fight.CheckItem(raw, h.Class, fp.Loot, place.Slot, place.Type == world.Hard)
			if err != nil {
				return nil, badResult("not an item this hero could win here")
			}
			res.Slot, res.Item = it.Slot, string(b)
		}
		var err error
		out, err = st.Fight(region, key, *in.Seed, in.Win, hv.patient())
		res.Opens = out.Opens
		return res, err
	})
	var bad badResult
	switch {
	case errors.As(err, &bad):
		httpError(w, http.StatusBadRequest, bad.Error())
		return
	case errors.Is(err, world.ErrNotOpen):
		httpError(w, http.StatusConflict, "the map changed since this page opened")
		return
	case err != nil:
		s.internal(w, err)
		return
	}
	// the fight log keeps the entry with no player, turn or time (tokenworks fightlog)
	if len(in.Log) > 0 && in.Log[0] == '{' && json.Valid(in.Log) {
		if err := s.store.AddFightLog(r.Context(), string(in.Log)); err != nil {
			slog.Error("fight log", "err", err)
		}
	}
	opened := ""
	if out.Opens > 0 {
		opened = fight.Regions()[out.Opens].Name
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]any{"xp": xp, "level": level, "into": into, "need": need, "levelUp": level > before,
		"opened": opened, "deeper": out.NewDepth > 0})
}

// postPassive keeps the passive the player picked for the hero's class, once per passive
// level, and only once the hero has reached it.
func (s *Server) postPassive(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	h, err := s.store.HeroState(r.Context(), p.ID)
	if err != nil {
		s.internal(w, err)
		return
	}
	ps, nth, ok := fight.FindPassive(h.Class, r.PostFormValue("passive"))
	level, _, _ := fight.Level(h.XP)
	_, before := h.Passives[nth-1]
	if !ok || level < fight.PassiveLevels()[nth] || (nth > 0 && !before) {
		http.Error(w, "not a passive this hero can pick", http.StatusBadRequest)
		return
	}
	switch err := s.store.SetPassive(r.Context(), p.ID, h.Class, nth, ps.Key); {
	case errors.Is(err, store.ErrPicked):
		http.Redirect(w, r, "/hero/me?done=picked", http.StatusSeeOther)
		return
	case err != nil:
		s.internal(w, err)
		return
	}
	http.Redirect(w, r, "/hero/me?done=passive", http.StatusSeeOther)
}

// serveFightFiles serves the engine, loot, rules and art at /fight/, no folder listings. The page
// asks for them at /fight/v/<version>/…: the current version is cached for good (a release
// changes the URL); an old one (a page loaded before the release) gets today's files, uncached.
func (s *Server) serveFightFiles() http.HandlerFunc {
	files := http.StripPrefix("/fight", http.FileServer(http.FS(fight.Static())))
	return func(w http.ResponseWriter, r *http.Request) {
		cache := "no-cache"
		if rest, ok := strings.CutPrefix(r.URL.Path, "/fight/v/"); ok {
			ver, file, _ := strings.Cut(rest, "/")
			cache = "no-store"
			if ver == fight.Version() {
				cache = "public, max-age=31536000, immutable"
			}
			r = r.Clone(r.Context())
			r.URL.Path = "/fight/" + file
			r.URL.RawPath = ""
		}
		ext := path.Ext(r.URL.Path)
		if strings.HasSuffix(r.URL.Path, "/") || (ext != ".js" && ext != ".json" && ext != ".png") {
			http.NotFound(w, r)
			return
		}
		if _, err := fs.Stat(fight.Static(), strings.TrimPrefix(path.Clean(r.URL.Path), "/fight/")); err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", cache)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	}
}

// gameSide adds the hero's class, level, items and passives to the owner's page.
func gameSide(h store.HeroState, page *playerPage) {
	page.Class, page.Classes = h.Class, classChoices
	for _, c := range classChoices {
		if c.Key == h.Class {
			page.ClassName = c.Name
		}
	}
	page.Level, page.Into, page.Need = fight.Level(h.XP)
	for n, at := range fight.PassiveLevels() {
		if key, ok := h.Passives[n]; ok {
			ps, _, _ := fight.FindPassive(h.Class, key)
			page.Passives = append(page.Passives, ps)
		} else if h.Class != "" && page.Level >= at && page.PassivePick == nil {
			page.PassivePick, page.PassiveAt = fight.PassiveChoices(h.Class, n), at
		}
	}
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
}
