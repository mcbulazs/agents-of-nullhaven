package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/guild"
	"github.com/mcbulazs/agents-of-nullhaven/internal/guildui"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// The guild core, phase 1 (docs/plans/guild-p1.md): the hook sends each action as it happens, the
// server plays it on the guild's open place, and the owner's page follows along on a stream.

var reAdv = regexp.MustCompile(`^[0-9a-f]{16,64}$`)

// guildEventIn is one action: its kind, whether it worked, and the session's id hashed on the
// machine (the id itself never leaves it).
type guildEventIn struct {
	K  string `json:"k"`
	OK *bool  `json:"ok"`
	S  string `json:"s"`
}

// guildNews is what the stream sends after an event.
type guildNews struct {
	Adv     string         `json:"adv"`
	Name    string         `json:"name"`
	Beats   []guild.Beat   `json:"beats"`
	New     bool           `json:"new,omitempty"`
	Decided *guild.Decided `json:"decided,omitempty"`
	Next    *guild.AtPlace `json:"next,omitempty"`
	Grew    []guild.Grew   `json:"grew,omitempty"` // buildings that gained a level
	Level   int            `json:"level"`
	Gold    int            `json:"gold"`
}

func (s *Server) postGuildEvent(w http.ResponseWriter, r *http.Request) {
	m, ok := s.machine(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
	if err != nil {
		httpError(w, http.StatusRequestEntityTooLarge, "body over 1 KiB")
		return
	}
	var in guildEventIn
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		httpError(w, http.StatusBadRequest, "bad JSON")
		return
	}
	if in.OK == nil || !reAdv.MatchString(in.S) || !guild.ValidKind(in.K) {
		httpError(w, http.StatusBadRequest, "k (a known kind), ok and s (the hashed session) are required")
		return
	}
	if !*in.OK && (in.K == guild.Prompt || in.K == guild.End) {
		httpError(w, http.StatusBadRequest, "a prompt or an end can't fail")
		return
	}
	pid, err := s.store.MachinePlayer(r.Context(), m.ID)
	if errors.Is(err, store.ErrNotFound) {
		httpError(w, http.StatusUnauthorized, "unknown token")
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	if on, err := s.store.GuildOn(r.Context(), pid); err != nil {
		s.internal(w, err)
		return
	} else if !on {
		httpError(w, http.StatusForbidden, "the guild isn't switched on for this player")
		return
	}
	if _, err := s.playGuild(r.Context(), pid, in.S, in.K, *in.OK); err != nil {
		s.internal(w, err)
		return
	}
	if err := s.store.TouchMachine(r.Context(), m.ID, s.now()); err != nil {
		slog.Error("touch machine", "err", err)
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// playGuild plays one action on a player's guild and tells the open pages.
func (s *Server) playGuild(ctx context.Context, pid int64, adv, kind string, ok bool) (guildNews, error) {
	var news guildNews
	err := s.changeGuild(ctx, pid, func(st *guild.State, world func() (*guild.World, error)) error {
		o, err := st.Event(adv, kind, ok, s.now().UTC(), world)
		if err != nil {
			return err
		}
		news = guildNews{Adv: adv, Beats: o.Beats, New: o.New, Decided: o.Decided, Next: o.Next, Grew: o.Grew, Level: st.Level, Gold: st.Gold}
		if a := st.Adventurers[adv]; a != nil { // none: an action outside a turn, before any prompt
			news.Name = a.Name
		}
		return nil
	})
	if news.Beats == nil {
		news.Beats = []guild.Beat{} // the page reads a list
	}
	// an action outside a turn plays nothing: no news, unless the guild moved on
	if err == nil && (len(news.Beats) > 0 || news.Next != nil) {
		s.guildHub.publish(pid, news)
	}
	return news, err
}

// changeGuild loads a guild (a new one the first time), lets fn change it and stores it with the
// chunks of its map that were made or changed, in one transaction.
func (s *Server) changeGuild(ctx context.Context, pid int64, fn func(st *guild.State, world func() (*guild.World, error)) error) error {
	return s.store.ChangeGuild(ctx, pid, func(state string, load func() ([]store.GuildChunk, error)) (string, []store.GuildChunk, error) {
		st, err := loadGuild(state)
		if err != nil {
			return "", nil, err
		}
		var w *guild.World
		world := func() (*guild.World, error) {
			if w == nil {
				stored, err := load()
				if err != nil {
					return nil, err
				}
				if w, err = buildWorld(st.Seed, stored); err != nil {
					return nil, err
				}
			}
			return w, nil
		}
		if err := fn(st, world); err != nil {
			return "", nil, err
		}
		next, err := json.Marshal(st)
		if err != nil {
			return "", nil, err
		}
		var out []store.GuildChunk
		if w != nil {
			for k := range w.Touched {
				b, err := json.Marshal(w.GetChunk(k[0], k[1]).Places)
				if err != nil {
					return "", nil, err
				}
				out = append(out, store.GuildChunk{CX: k[0], CY: k[1], Places: string(b)})
			}
		}
		return string(next), out, nil
	})
}

func loadGuild(state string) (*guild.State, error) {
	if state == "" {
		var b [4]byte
		if _, err := rand.Read(b[:]); err != nil {
			return nil, err
		}
		return guild.NewState(binary.LittleEndian.Uint32(b[:])), nil
	}
	var st guild.State
	if err := json.Unmarshal([]byte(state), &st); err != nil {
		return nil, err
	}
	if st.Adventurers == nil {
		st.Adventurers = map[string]*guild.Adventurer{}
	}
	if st.Tally.Days == nil {
		st.Tally.Days = map[string]int{}
	}
	st.Renew()
	return &st, nil
}

func buildWorld(seed uint32, stored []store.GuildChunk) (*guild.World, error) {
	chunks := make([]*guild.Chunk, 0, len(stored))
	for _, c := range stored {
		ch := &guild.Chunk{CX: c.CX, CY: c.CY}
		if err := json.Unmarshal([]byte(c.Places), &ch.Places); err != nil {
			return nil, err
		}
		chunks = append(chunks, ch)
	}
	return guild.NewWorld(seed, guild.DefaultWorld, chunks), nil
}

// guildPlayer is the signed-in player, if their guild is on.
func (s *Server) guildPlayer(w http.ResponseWriter, r *http.Request) (store.Player, bool) {
	p, ok := s.signedIn(w, r)
	if !ok {
		httpError(w, http.StatusUnauthorized, "sign in first")
		return p, false
	}
	on, err := s.store.GuildOn(r.Context(), p.ID)
	if err != nil {
		s.internal(w, err)
		return p, false
	}
	if !on {
		httpError(w, http.StatusNotFound, "no guild")
		return p, false
	}
	return p, true
}

// guildView is the owner's whole guild for the page: the state, every place seen, and the
// stored map near it (the page draws the land from these chunks and never makes its own: a
// chunk depends on the ones made before it). Places under the fog keep only what the page draws
// there: where they are, their paths, and the shape of a watchtower or stronghold.
type guildView struct {
	State  *guild.State   `json:"state"`
	Need   int            `json:"need"`   // XP to the next level
	Points int            `json:"points"` // tree points to spend
	Refund int            `json:"refund"` // gold for giving one node back
	Places []guildPlace   `json:"places"`
	Chunks []*guild.Chunk `json:"chunks"`

	Buildings map[string]guild.Building `json:"buildings"` // how far each house has grown
	Radius    float64                   `json:"radius"`    // a watchtower's sight
	Sight     int                       `json:"sight"`     // steps seen ahead of held land

	Gates map[string]guildGate `json:"gates,omitempty"` // strongholds with rules, readable from afar
}

// guildGate is what can be read about a stronghold with rules as soon as its shape shows in the fog.
type guildGate struct {
	Name  string   `json:"name"`
	Text  []string `json:"text"`
	Relic string   `json:"relic"`
	Gives string   `json:"gives"` // what the relic does
	Wins  int      `json:"wins"`  // places to win before the next try
	Odds  string   `json:"odds"`  // how it looks for the guild today
}

type guildPlace struct {
	*guild.Place
	Held  bool   `json:"held,omitempty"`
	Open  bool   `json:"open,omitempty"`
	Steps int    `json:"steps"`
	Odds  string `json:"odds,omitempty"` // how it looks for this guild; not for held land
}

// viewOf builds the page's view of a guild (the first look chooses its first place).
func viewOf(st *guild.State, wd *guild.World) (guildView, error) {
	var view guildView
	st.Settle(wd)
	if st.Place == nil {
		if err := st.SetTarget(st.Target, wd); err != nil {
			return view, err
		}
	}
	rl := st.Realm(wd)
	for _, id := range rl.SeenIDs() {
		pl := wd.Place(id)
		gp := guildPlace{Place: pl, Held: rl.Held[id], Open: rl.Open(pl), Steps: rl.Steps(id)}
		if !gp.Held {
			gp.Odds = st.OddsAt(wd, pl)
		}
		view.Places = append(view.Places, gp)
	}
	for _, c := range wd.Chunks() {
		out := &guild.Chunk{CX: c.CX, CY: c.CY, Places: make([]*guild.Place, len(c.Places))}
		for i, p := range c.Places {
			if key := wd.RulesAt(p); key != "" && !rl.Held[p.ID] {
				R := guild.RuleSets[key]
				relic := guild.TheTrees.Relics[R.Relic]
				if view.Gates == nil {
					view.Gates = map[string]guildGate{}
				}
				view.Gates[p.ID] = guildGate{Name: R.Name, Text: R.Text, Relic: relic.Name, Gives: relic.Text, Wins: st.Barred[p.ID], Odds: st.OddsAt(wd, p)}
			}
			if rl.IsSeen(p.ID) {
				out.Places[i] = p
				continue
			}
			typ := p.Type
			if typ != "watchtower" && typ != "stronghold" {
				typ = "place"
			}
			out.Places[i] = &guild.Place{ID: p.ID, X: p.X, Y: p.Y, CX: p.CX, CY: p.CY, Links: p.Links, Type: typ, Land: p.Land}
		}
		view.Chunks = append(view.Chunks, out)
	}
	view.State, view.Need, view.Points, view.Refund = st, guild.XPNeeded(st.Level), st.Points(), guild.RefundGold
	view.Buildings = st.Buildings()
	view.Radius, view.Sight = st.Sees()
	return view, nil
}

func (s *Server) getGuildState(w http.ResponseWriter, r *http.Request) {
	if !s.allowPage() {
		w.Header().Set("Retry-After", "1")
		httpError(w, http.StatusTooManyRequests, "rate limited")
		return
	}
	p, ok := s.guildPlayer(w, r)
	if !ok {
		return
	}
	var view guildView
	// a change, so a new guild is made and stored on the first look, its first place chosen
	err := s.changeGuild(r.Context(), p.ID, func(st *guild.State, world func() (*guild.World, error)) error {
		wd, err := world()
		if err != nil {
			return err
		}
		view, err = viewOf(st, wd)
		return err
	})
	if err != nil {
		s.internal(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, view)
}

// postGuildTarget points the guild at a place the owner can see ({"id": ""} for the standing
// order) and answers with the new view.
func (s *Server) postGuildTarget(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	s.steerGuild(w, r, &in, func(st *guild.State, wd *guild.World) error { return st.SetTarget(in.ID, wd) })
}

// postGuildOrder sets the standing order ({"order": "safe"}, "even" or "risky"): what ground the
// guild takes while no place is pointed at. Answers with the new view.
func (s *Server) postGuildOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Order string `json:"order"`
	}
	s.steerGuild(w, r, &in, func(st *guild.State, wd *guild.World) error { return st.SetOrder(in.Order, wd) })
}

// steerGuild reads a request into in, changes where the guild goes and answers with the new view.
func (s *Server) steerGuild(w http.ResponseWriter, r *http.Request, in any, steer func(*guild.State, *guild.World) error) {
	if !s.sameOrigin(w, r) {
		return
	}
	if !s.allowPage() {
		w.Header().Set("Retry-After", "1")
		httpError(w, http.StatusTooManyRequests, "rate limited")
		return
	}
	p, ok := s.guildPlayer(w, r)
	if !ok || !readJSON(w, r, in) {
		return
	}
	var view guildView
	err := s.changeGuild(r.Context(), p.ID, func(st *guild.State, world func() (*guild.World, error)) error {
		wd, err := world()
		if err != nil {
			return err
		}
		if err := steer(st, wd); err != nil {
			return err
		}
		view, err = viewOf(st, wd)
		return err
	})
	if errors.Is(err, guild.ErrTarget) {
		httpError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), guild.ErrTarget.Error()+": "))
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, view)
}

// postGuildTrees saves the owner's build ({"taken": [node ids]}): it must hang together, fit the
// guild's points, and every node given back costs gold. It counts from the next place.
func (s *Server) postGuildTrees(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	if !s.allowPage() {
		w.Header().Set("Retry-After", "1")
		httpError(w, http.StatusTooManyRequests, "rate limited")
		return
	}
	p, ok := s.guildPlayer(w, r)
	if !ok {
		return
	}
	var in struct {
		Taken []string `json:"taken"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Taken == nil {
		in.Taken = []string{}
	}
	var view guildView
	var refused error
	err := s.changeGuild(r.Context(), p.ID, func(st *guild.State, world func() (*guild.World, error)) error {
		if err := st.SaveTrees(in.Taken); err != nil {
			refused = err
			return err
		}
		wd, err := world()
		if err != nil {
			return err
		}
		view, err = viewOf(st, wd)
		return err
	})
	if refused != nil {
		msg := "that build can't be saved"
		if _, cost, ok := strings.Cut(refused.Error(), ": giving back"); ok {
			msg = "giving back" + cost
		} else if _, why, ok := strings.Cut(refused.Error(), "can't be saved: "); ok {
			msg = why
		}
		httpError(w, http.StatusBadRequest, msg)
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, view)
}

// postGuildTown puts a building on a plot, moves or turns it ({"kind": "smithy", "plot": id,
// "turned": false}); plot "" takes it down. The rules are guild.State.Build's.
func (s *Server) postGuildTown(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	if !s.allowPage() {
		w.Header().Set("Retry-After", "1")
		httpError(w, http.StatusTooManyRequests, "rate limited")
		return
	}
	p, ok := s.guildPlayer(w, r)
	if !ok {
		return
	}
	var in struct {
		Kind   string `json:"kind"`
		Plot   string `json:"plot"`
		Turned bool   `json:"turned"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	var town map[string]guild.Standing
	err := s.changeGuild(r.Context(), p.ID, func(st *guild.State, _ func() (*guild.World, error)) error {
		err := st.Build(in.Kind, in.Plot, in.Turned)
		town = st.Town
		return err
	})
	if errors.Is(err, guild.ErrTown) {
		httpError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), guild.ErrTown.Error()+": "))
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	if town == nil {
		town = map[string]guild.Standing{}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"town": town})
}

// readJSON reads a small, strict JSON body (unknown fields refused) into v.
func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
	if err != nil {
		httpError(w, http.StatusRequestEntityTooLarge, "body over 16 KiB")
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || dec.Decode(&struct{}{}) != io.EOF {
		httpError(w, http.StatusBadRequest, "bad JSON")
		return false
	}
	return true
}

// guildPageCSP: the guild page runs its own scripts, fetches its state and listens to its stream.
const guildPageCSP = "default-src 'none'; script-src 'self'; connect-src 'self'; style-src 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

var guildTmpl = template.Must(template.New("guild.html").Funcs(pageFuncs).
	ParseFS(templates, "templates/guild.html", "templates/game.css.html"))
var townTmpl = template.Must(template.New("town.html").Funcs(pageFuncs).
	ParseFS(templates, "templates/town.html", "templates/game.css.html"))

type guildPage struct {
	Tab      string
	Waiting  int
	Name     string
	GuildOn  bool
	Debug    bool // show the debug panel (guild_debug.go)
	Fixed    bool // without its levels and reset
	Version  string
	Operator string
}

// guildPageOf serves one of the guild's pages (the guild, the town) to its owner.
func (s *Server) guildPageOf(tmpl *template.Template, tab string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.allowPage() {
			s.tooMany(w)
			return
		}
		p, ok := s.signedIn(w, r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		on, err := s.store.GuildOn(r.Context(), p.ID)
		if err != nil {
			s.internal(w, err)
			return
		}
		if !on {
			http.Redirect(w, r, "/account", http.StatusSeeOther)
			return
		}
		s.htmlCSP(w, tmpl, guildPage{Tab: tab, Name: p.Name, GuildOn: true, Debug: s.canDebug(p), Fixed: s.DebugFixed, Version: guildui.Version(), Operator: s.Operator}, guildPageCSP)
	}
}

// serveGuildFiles serves the guild page's scripts and art from /guild/v/<version>/.
func serveGuildFiles() http.HandlerFunc {
	files := http.FileServer(http.FS(guildui.Static()))
	return func(w http.ResponseWriter, r *http.Request) {
		ver, file, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/guild/v/"), "/")
		ext := path.Ext(file)
		if !ok || file == "" || strings.HasSuffix(file, "/") || (ext != ".js" && ext != ".json" && ext != ".png" && ext != ".webp") {
			http.NotFound(w, r)
			return
		}
		if _, err := fs.Stat(guildui.Static(), path.Clean(file)); err != nil {
			http.NotFound(w, r)
			return
		}
		cache := "no-store"
		if ver == guildui.Version() {
			cache = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", cache)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		r = r.Clone(r.Context())
		r.URL.Path = "/" + path.Clean(file)
		r.URL.RawPath = ""
		files.ServeHTTP(w, r)
	}
}

// getGuildStream is a stream of server-sent events: one "news" event per action played.
func (s *Server) getGuildStream(w http.ResponseWriter, r *http.Request) {
	p, ok := s.guildPlayer(w, r)
	if !ok {
		return
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		httpError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	ch, stop := s.guildHub.subscribe(p.ID)
	if ch == nil {
		httpError(w, http.StatusTooManyRequests, "too many guild pages open")
		return
	}
	defer stop()
	// the server's write timeout would cut the stream: this one stays open
	rc := http.NewResponseController(w)
	rc.SetWriteDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store, no-transform")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	// a real event first: the page knows the stream gets through (some proxies hold one back)
	fmt.Fprint(w, "event: hello\ndata: {}\n\n")
	fl.Flush()
	beat := time.NewTicker(25 * time.Second)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case b := <-ch:
			fmt.Fprintf(w, "event: news\ndata: %s\n\n", b)
			fl.Flush()
		case <-beat.C:
			fmt.Fprint(w, ": beat\n\n")
			fl.Flush()
		}
	}
}

// guildHub hands news to the owner's open pages. A slow page misses news, never stalls a hook.
type guildHub struct {
	mu   sync.Mutex
	subs map[int64]map[chan []byte]bool
}

const maxGuildStreams = 8 // per player

func (h *guildHub) subscribe(pid int64) (chan []byte, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs == nil {
		h.subs = map[int64]map[chan []byte]bool{}
	}
	if h.subs[pid] == nil {
		h.subs[pid] = map[chan []byte]bool{}
	}
	if len(h.subs[pid]) >= maxGuildStreams {
		return nil, nil
	}
	ch := make(chan []byte, 64)
	h.subs[pid][ch] = true
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.subs[pid], ch)
		if len(h.subs[pid]) == 0 {
			delete(h.subs, pid)
		}
	}
}

func (h *guildHub) publish(pid int64, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		slog.Error("guild news", "err", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.subs[pid] {
		select {
		case c <- b:
		default:
		}
	}
}
