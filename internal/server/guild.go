package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/mcbulazs/tokenworks/internal/guild"
	"github.com/mcbulazs/tokenworks/internal/store"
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
	var news guildNews
	err = s.changeGuild(r.Context(), pid, func(st *guild.State, world func() (*guild.World, error)) error {
		o, err := st.Event(in.S, in.K, *in.OK, s.now().UTC(), world)
		if err != nil {
			return err
		}
		news = guildNews{Adv: in.S, Name: st.Adventurers[in.S].Name, Beats: o.Beats, New: o.New, Decided: o.Decided,
			Next: o.Next, Level: st.Level, Gold: st.Gold}
		return nil
	})
	if err != nil {
		s.internal(w, err)
		return
	}
	s.guildHub.publish(pid, news)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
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

// guildView is the owner's whole guild for the page: the state and every place seen.
type guildView struct {
	State  *guild.State `json:"state"`
	Need   int          `json:"need"`   // XP to the next level
	Points int          `json:"points"` // tree points to spend
	Places []guildPlace `json:"places"`
}

type guildPlace struct {
	*guild.Place
	Held  bool `json:"held,omitempty"`
	Open  bool `json:"open,omitempty"`
	Steps int  `json:"steps"`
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
		if st.Place == nil {
			if err := st.SetTarget(st.Target, wd); err != nil {
				return err
			}
		}
		rl := st.Realm(wd)
		for _, id := range rl.SeenIDs() {
			pl := wd.Place(id)
			view.Places = append(view.Places, guildPlace{Place: pl, Held: rl.Held[id], Open: rl.Open(pl), Steps: rl.Steps(id)})
		}
		view.State, view.Need, view.Points = st, guild.XPNeeded(st.Level), st.Points()
		return nil
	})
	if err != nil {
		s.internal(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, view)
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
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ": hello\n\n")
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
