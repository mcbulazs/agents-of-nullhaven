package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/mcbulazs/tokenworks/internal/encounter"
	"github.com/mcbulazs/tokenworks/internal/fight"
	"github.com/mcbulazs/tokenworks/internal/store"
	"github.com/mcbulazs/tokenworks/internal/world"
)

// The map (docs/plans/phase-a.md step 10, game-loop.md 4.3): the agent's turns uncover places,
// the player points the hero and fights. The rules are in internal/world; this file feeds it
// the player's turns, stores it and draws it. Owner's page only (rule 7).

// heroView is what the map needs from the player's reports.
type heroView struct {
	pos     encounter.Position
	cards   []pageCard // every turn's encounter, newest first
	reports []store.Report
}

// patient says whether the hero looks around before it goes for the gatekeeper.
func (h heroView) patient() bool { return h.pos.X < 0 && h.pos.Name() != "Balanced" }

// reason is the line about the turn behind a find, while its report exists and still reads the
// same (a fuller copy of the turn, or older turns gone, can change what it would make).
func (h heroView) reason(f world.Find) string {
	for _, c := range h.cards {
		if f.Ref != "" && c.ID == f.Ref {
			if c.Fight == f.Kind && strings.EqualFold(c.Twist, f.Twist) {
				return c.Reason
			}
			return ""
		}
	}
	return ""
}

func findOf(playerID int64, c pageCard) world.Find {
	return world.Find{Ref: c.ID, Kind: c.Fight, Twist: strings.ToLower(c.Twist), Seed: fight.Seed(playerID, c.Key.Session, c.Key.Turn)}
}

// changeMap brings the player's map up to date with their turns, lets fn (may be nil) make a
// move on it and stores both. One at a time for the whole server: the turns are read before the
// map, and an older reading must never be applied after a newer one.
func (s *Server) changeMap(ctx context.Context, p store.Player, fn func(*world.State, heroView) (*store.FightResult, error)) (*world.State, heroView, error) {
	s.mapMu.Lock()
	defer s.mapMu.Unlock()
	var hv heroView
	var err error
	if hv.reports, err = s.store.PlayerReports(ctx, p.ID); err != nil {
		return nil, hv, err
	}
	hv.pos, hv.cards = s.heroOf(p.Name, hv.reports)
	fought, err := s.store.FoughtCards(ctx, p.ID) // before the map; empty for anyone newer
	if err != nil {
		return nil, hv, err
	}
	var st *world.State
	err = s.store.ChangeMap(ctx, p.ID, func(state string, region int) (string, *store.FightResult, error) {
		live := map[string]bool{}
		var finds []world.Find
		if state == "" {
			st = world.New(uint64(fight.Seed(p.ID, "map", "edge")), region,
				world.Find{Kind: "boss", Seed: fight.Seed(p.ID, "map", "first")})
			// turns from before the map: the newest unfought ones become finds, the rest are done
			for _, c := range hv.cards {
				if _, done := fought[c.Key]; done || len(finds) >= world.MaxWaiting {
					st.Used = append(st.Used, c.ID)
				} else {
					finds = append([]world.Find{findOf(p.ID, c)}, finds...)
				}
			}
		} else {
			st = &world.State{}
			if err := json.Unmarshal([]byte(state), st); err != nil {
				return "", nil, fmt.Errorf("player %d's map: %w", p.ID, err)
			}
			for i := len(hv.cards) - 1; i >= 0; i-- {
				finds = append(finds, findOf(p.ID, hv.cards[i]))
			}
		}
		for _, c := range hv.cards {
			live[c.ID] = true
		}
		st.Apply(finds, hv.patient(), func(ref string) bool { return live[ref] })
		var r *store.FightResult
		if fn != nil {
			var err error
			if r, err = fn(st, hv); err != nil {
				return "", nil, err
			}
		}
		b, err := json.Marshal(st)
		return string(b), r, err
	})
	return st, hv, err
}

var reSpot = regexp.MustCompile(`^([0-9])\.([a-z0-9]{1,20})$`)

// spot reads a place from a URL or form: "0.mill" is the mill in the first region. Whether it's
// on the player's map is the map's to say.
func spot(id string) (region int, key string, ok bool) {
	m := reSpot.FindStringSubmatch(id)
	if m == nil {
		return 0, "", false
	}
	region, _ = strconv.Atoi(m[1])
	return region, m[2], region <= world.Last
}

func spotID(region int, key string) string { return fmt.Sprintf("%d.%s", region, key) }

// The map's page.

type mapPage struct {
	Region   int
	Name     string
	Levels   string
	Far      string
	Depth    int // Null's Edge: which map this is, from 1
	Width    float64
	Camp     world.Point
	Hero     world.Point // where the hero stands: the last place taken
	Places   []mapPlace
	Paths    []mapPath
	Tabs     []mapTab
	Sel      *mapPlace
	Scouting string // where the next turn goes, "" when there's no fog in reach
	Ordered  bool   // by the player, not the hero's own idea
	Head     string // the player's order
	Waiting  int
	Ready    int // places to fight in every region
	Blessed  bool
}

type mapTab struct {
	Region    int
	Name      string
	Open, On  bool
	Ready     int
	Lo, Hi    int
	GateTaken bool
}

type mapPath struct {
	X1, Y1, X2, Y2 float64
	State          string // lit, open, dim or closed
}

type mapPlace struct {
	world.Place
	ID, Status string
	Kind       string // Boss, Swarm, Explore or Waves when found
	Twist      string
	Reason     string
	CanFight   bool
	Sel, Next  bool // selected; the next turn's place
	Head       bool
	Level      int
	CondName   string
	CondSays   string
	Reward     string
}

var condNames = map[string][2]string{
	"fog":      {"Fog", "enemies strike sooner and can't be dodged"},
	"withered": {"Withered", "one potion fewer"},
	"cold":     {"Bitter cold", "the ability and the Nova charge 20% slower"},
}

func rewardOf(p world.Place) string {
	switch p.Type {
	case world.Slot:
		return map[string]string{"weapon": "a weapon", "armour": "armour", "helmet": "a helmet", "boots": "boots", "trinket": "a trinket"}[p.Slot]
	case world.Hard:
		return "two epics and a rare to pick from"
	case world.Shrine:
		return "any item, and a third potion here until the gatekeeper falls"
	}
	return "any item"
}

func title(kind string) string {
	if kind == "" {
		return ""
	}
	return strings.ToUpper(kind[:1]) + kind[1:]
}

// mapView draws one region (-1: the newest) with one place selected ("" for none).
func mapView(st *world.State, hv heroView, h store.HeroState, region int, sel string) *mapPage {
	if region < 0 || region > st.Top() {
		region = st.Top()
	}
	level, _, _ := fight.Level(h.XP)
	m, rg := st.Map(region), fight.Regions()[region]
	pg := &mapPage{Region: region, Name: rg.Name, Far: rg.Far, Width: m.Width, Camp: m.Camp, Hero: m.Camp,
		Waiting: len(st.Waiting), Blessed: st.Blessed(region)}
	if region == world.Last {
		pg.Depth = st.Depth + 1
	}
	next, scouting := st.Next(hv.patient())
	for r, g := range fight.Regions() {
		t := mapTab{Region: r, Name: g.Name, Open: r <= st.Top(), On: r == region, Lo: g.Lo, Hi: g.Hi}
		if t.Open {
			for _, p := range st.Map(r).Places {
				if st.CanFight(r, p.Key) {
					t.Ready++
				}
			}
			t.GateTaken = st.Status(r, world.GateKey) == world.Taken
		}
		pg.Ready += t.Ready
		pg.Tabs = append(pg.Tabs, t)
	}
	at := map[string]world.Point{world.Camp: m.Camp}
	status := map[string]string{world.Camp: world.Taken}
	for _, p := range m.Places {
		mp := mapPlace{Place: p, ID: spotID(region, p.Key), Status: st.Status(region, p.Key), CanFight: st.CanFight(region, p.Key),
			Sel: p.Key == sel, Next: scouting && next == (world.Spot{Region: region, Key: p.Key}), Reward: rewardOf(p),
			Head: st.Head != nil && *st.Head == (world.Spot{Region: region, Key: p.Key}), Level: fight.EnemyLevel(region, level)}
		if p.Type == world.Gate {
			_, mp.Level = fight.GateDifficulty(h.Class, region, h.XP, 0)
		}
		c := condNames[p.Cond]
		mp.CondName, mp.CondSays = c[0], c[1]
		if f, ok := st.Boards[region].Found[p.Key]; ok {
			mp.Kind, mp.Twist, mp.Reason = title(f.Kind), title(f.Twist), hv.reason(f)
			if p.Type == world.Gate {
				mp.Reason = "" // its turn only found the way in
			}
		}
		at[p.Key], status[p.Key] = world.Point{X: p.X, Y: p.Y}, mp.Status
		pg.Places = append(pg.Places, mp)
	}
	for i := range pg.Places {
		if pg.Places[i].Sel {
			pg.Sel = &pg.Places[i]
		}
	}
	if taken := st.Boards[region].Taken; len(taken) > 0 {
		pg.Hero = at[taken[len(taken)-1]]
	}
	for _, p := range m.Paths {
		a, b := status[p[0]], status[p[1]]
		mp := mapPath{X1: at[p[0]].X, Y1: at[p[0]].Y, X2: at[p[1]].X, Y2: at[p[1]].Y, State: "dim"}
		switch {
		case a == world.Taken && b == world.Taken:
			mp.State = "lit"
		case a == world.Closed || b == world.Closed:
			mp.State = "closed"
		case a == world.Taken || (b == world.Taken && !m.OneWay):
			mp.State = "open"
		}
		// on a one-way map only the last place taken leads on
		if m.OneWay && mp.State == "open" && at[p[0]] != pg.Hero {
			mp.State = "closed"
		}
		pg.Paths = append(pg.Paths, mp)
	}
	if scouting {
		p, _ := st.Map(next.Region).Place(next.Key)
		pg.Scouting = p.Name
		if next.Region != region {
			pg.Scouting += " (" + fight.Regions()[next.Region].Name + ")"
		}
	}
	if st.Head != nil {
		p, _ := st.Map(st.Head.Region).Place(st.Head.Key)
		pg.Head, pg.Ordered = p.Name, scouting && next.Region == st.Head.Region
	}
	return pg
}

// readyIn counts the places to fight, for the tab's badge.
func readyIn(st *world.State) (n int) {
	for r := range st.Boards {
		for _, p := range st.Map(r).Places {
			if st.CanFight(r, p.Key) {
				n++
			}
		}
	}
	return n
}

// postScout points the hero at a place, or takes the order back (an empty place).
func (s *Server) postScout(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	p, ok := s.hero(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10)
	id := r.PostFormValue("place")
	region, key := 0, ""
	if id != "" {
		if region, key, ok = spot(id); !ok {
			http.Error(w, "no such place", http.StatusBadRequest)
			return
		}
	}
	_, _, err := s.changeMap(r.Context(), p, func(st *world.State, _ heroView) (*store.FightResult, error) {
		return nil, st.Point(region, key)
	})
	q := url.Values{"done": {"scout"}}
	switch {
	case errors.Is(err, world.ErrNoPlace), errors.Is(err, world.ErrNoScout): // the map moved on
		q.Set("done", "noscout")
	case err != nil:
		s.internal(w, err)
		return
	case id == "":
		q.Set("done", "unscout")
	}
	if id != "" {
		q.Set("place", id)
	}
	http.Redirect(w, r, "/hero?"+q.Encode()+"#here", http.StatusSeeOther)
}
