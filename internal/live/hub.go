// Package live is the WebSocket line between the factory runner and the browsers: one
// hub goroutine watches the runner, builds each message once and broadcasts the same
// bytes to every client; clients send build commands that run through the runner.
package live

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sort"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/time/rate"

	"github.com/mcbulazs/agents-of-nullhaven/internal/factory"
	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

const (
	diffEvery   = 200 * time.Millisecond // at most this often while running, commands excepted
	sendBuf     = 256                    // queued messages per client before it is dropped (a drag of placements is an ack and a diff each)
	readLimit   = 4096
	cmdRate     = 30 // commands per second per client, sustained (Hub.cmdRate)
	cmdBurst    = 60 // a dragged belt run (at most 15) and its undo fit easily
	writeWithin = 10 * time.Second
	pingEvery   = 30 * time.Second
	helloFeed   = 20 // feed entries in hello
	infoRefetch = 5 * time.Second
)

// Runner is what the hub needs from factory.Runner.
type Runner interface {
	View(fn func(w *sim.World, running bool))
	Do(ctx context.Context, fn func(w *sim.World) error) error
	Feed(after int64) []factory.FeedEntry
	Subscribe() *factory.Subscription
}

// Sessions gives machine, project and opening time of sessions (store.Store).
type Sessions interface {
	SessionInfo(ctx context.Context, ids []string) ([]store.Session, error)
}

type joinReq struct {
	c    *client
	done chan struct{}
}

// Hub owns the clients. Run it in a goroutine; it is also the http.Handler for /ws.
type Hub struct {
	r  Runner
	st Sessions

	join    chan joinReq
	leave   chan *client
	kick    chan struct{} // a command succeeded: send its diff now
	stopped chan struct{} // closed when Run returns
	nclient atomic.Int64
	cmdRate rate.Limit // per client; tests raise it

	// Below: the hub goroutine only.
	clients  map[*client]struct{}
	sub      *factory.Subscription
	sent     map[int][]byte // piece id -> JSON as last broadcast
	sentMeta []byte         // running, sessions and counts as last broadcast
	dirty    bool           // the world changed since the last diff
	lastDiff time.Time
	lastFeed int64
	info     map[string]sessInfo
	docked   []dockSample // dock counter samples over the last minute of factory time
	catalog  catalog
}

type sessInfo struct {
	store.Session
	simOpen bool
	at      time.Time // fetched
}

// New makes a hub. Run starts it.
func New(r Runner, st Sessions) *Hub {
	return &Hub{r: r, st: st, join: make(chan joinReq), leave: make(chan *client), kick: make(chan struct{}, 1),
		stopped: make(chan struct{}), clients: map[*client]struct{}{}, sent: map[int][]byte{},
		info: map[string]sessInfo{}, cmdRate: cmdRate, catalog: newCatalog()}
}

// Clients is the number of connected clients.
func (h *Hub) Clients() int { return int(h.nclient.Load()) }

// Run serves until ctx is done, then closes every client.
func (h *Hub) Run(ctx context.Context) {
	h.sub = h.r.Subscribe()
	defer h.sub.Close()
	defer close(h.stopped)
	defer func() {
		for c := range h.clients {
			c.kill(websocket.StatusGoingAway, "server stopping")
		}
	}()
	tick := time.NewTicker(diffEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-h.join:
			h.add(ctx, j.c)
			close(j.done)
		case c := <-h.leave:
			h.drop(c)
		case <-h.sub.C:
			h.handle(ctx, h.sub.Take(), false)
		case <-h.kick:
			h.handle(ctx, h.sub.Take(), true)
		case <-tick.C:
			h.handle(ctx, factory.Change{}, false)
		}
	}
}

// handle broadcasts what a Change brings. Done and feed go out at once; the world
// goes out as a diff when forced (a command, a pause or resume) or when diffEvery has passed.
func (h *Hub) handle(ctx context.Context, ch factory.Change, force bool) {
	for _, d := range ch.Done {
		h.sessions(ctx, []string{d.Session})
		in := h.info[d.Session]
		h.broadcast(msg(doneMsg{Type: "done", Session: d.Session, Machine: in.Machine, Project: in.Project, Report: d.Report}))
	}
	if ch.Feed {
		h.sendFeed()
	}
	h.dirty = h.dirty || ch.World || ch.Toggle
	if h.dirty && (force || ch.Toggle || time.Since(h.lastDiff) >= diffEvery) {
		h.flush(ctx)
	}
}

// sendFeed broadcasts feed entries newer than the last one sent.
func (h *Hub) sendFeed() {
	es := h.r.Feed(h.lastFeed)
	if len(es) == 0 {
		return
	}
	h.lastFeed = es[len(es)-1].ID
	h.broadcast(msg(feedMsg{Type: "feed", Entries: es}))
}

// flush sends a diff against what was last broadcast, if anything changed.
func (h *Hub) flush(ctx context.Context) {
	h.dirty = false
	h.lastDiff = time.Now()
	if len(h.clients) == 0 {
		return // the next client's hello is the baseline
	}
	if m := h.diff(ctx); m != nil {
		h.broadcast(m)
	}
}

// add builds the newcomer's hello and starts feeding it. Everything is built from one
// snapshot: what changed since the last diff goes to the others first, so the diffs
// that follow start exactly where the hello ends.
func (h *Hub) add(ctx context.Context, c *client) {
	h.sendFeed()
	snap := h.snapshot(ctx)
	if m := h.diffOf(snap); m != nil {
		h.broadcast(m)
	}
	h.dirty = false
	h.lastDiff = time.Now()
	hello := helloMsg{Type: "hello", Tick: snap.tick, Running: snap.running, Pieces: snap.rawPieces(),
		Sessions: snap.sessions, Counts: snap.counts, gameMsg: snap.game, Catalog: h.catalog, Feed: []factory.FeedEntry{}}
	es := h.r.Feed(0)
	for _, e := range es {
		if e.ID <= h.lastFeed {
			hello.Feed = append(hello.Feed, e)
		}
	}
	if len(hello.Feed) > helloFeed {
		hello.Feed = hello.Feed[len(hello.Feed)-helloFeed:]
	}
	c.enqueue(msg(hello))
	h.clients[c] = struct{}{}
	h.nclient.Store(int64(len(h.clients)))
}

func (h *Hub) drop(c *client) {
	delete(h.clients, c)
	h.nclient.Store(int64(len(h.clients)))
	c.kill(websocket.StatusNormalClosure, "")
}

// broadcast queues b for every client; one whose queue is full is dropped and
// reconnects to a fresh hello.
func (h *Hub) broadcast(b []byte) {
	for c := range h.clients {
		if !c.enqueue(b) {
			slog.Warn("websocket client too slow, dropping it")
			h.drop(c)
		}
	}
}

// ServeHTTP upgrades GET /ws.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// The server's read and write timeouts are for plain requests; make sure they do
	// not end this long-lived connection (net/http clears them on Hijack as well).
	rc := http.NewResponseController(w)
	rc.SetReadDeadline(time.Time{})
	rc.SetWriteDeadline(time.Time{})
	conn, err := websocket.Accept(w, r, nil) // same-origin only
	if err != nil {
		return // Accept has answered
	}
	conn.SetReadLimit(readLimit)
	c := newClient(conn)
	j := joinReq{c, make(chan struct{})}
	select {
	case h.join <- j:
		<-j.done // the hub always finishes a join it took
	case <-h.stopped:
		c.kill(websocket.StatusGoingAway, "server stopping")
		return
	case <-r.Context().Done():
		c.kill(websocket.StatusGoingAway, "")
		return
	}
	writerDone := make(chan struct{})
	go func() { c.write(); close(writerDone) }()
	h.read(c)
	select {
	case h.leave <- c:
	case <-h.stopped:
	}
	c.kill(websocket.StatusNormalClosure, "")
	<-writerDone
}

// diff and snapshot ---------------------------------------------------------------

type sessionMsg struct {
	ID       string     `json:"id"`
	Open     bool       `json:"open"`
	Ended    bool       `json:"ended"`
	Queue    int        `json:"queue"`
	Turn     sim.Counts `json:"turn"`
	Machine  string     `json:"machine"`
	Project  string     `json:"project"`
	OpenedAt int64      `json:"opened_at"` // unix ms, 0 if never
}

type snapshot struct {
	game     gameMsg
	tick     int64
	running  bool
	ids      []int
	pieces   map[int][]byte
	sessions []sessionMsg
	counts   sim.Counts
}

func (s *snapshot) rawPieces() []json.RawMessage {
	out := make([]json.RawMessage, 0, len(s.ids))
	for _, id := range s.ids {
		out = append(out, s.pieces[id])
	}
	return out
}

// snapshot reads the world once.
func (h *Hub) snapshot(ctx context.Context) *snapshot {
	s := &snapshot{pieces: map[int][]byte{}, sessions: []sessionMsg{}}
	var simOpen map[string]bool
	h.r.View(func(w *sim.World, running bool) {
		s.tick, s.running = w.Tick, running
		powered, total := w.Power()
		s.game = gameMsg{W: w.W, H: w.H, Credits: w.Credits, RP: w.RP, Orders: copyOrders(w.Orders),
			Research: append([]string{}, w.Unlocked...), BeltSpeed: w.BeltSpeed(),
			Power: powerMsg{Powered: powered, Total: total}, Throughput: h.throughput(w.Tick, w.Docked)}
		for _, p := range w.Pieces {
			b, err := json.Marshal(pieceOf(w, p))
			if err != nil {
				slog.Error("encode piece", "id", p.ID, "err", err)
				continue
			}
			s.ids = append(s.ids, p.ID)
			s.pieces[p.ID] = b
		}
		floor, dock := w.Contents()
		s.counts = floor
		s.counts.Add(dock)
		simOpen = map[string]bool{}
		for _, ss := range w.Sessions {
			s.counts.Add(countItems(ss.Queue))
			simOpen[ss.ID] = ss.Open
			s.sessions = append(s.sessions, sessionMsg{ID: ss.ID, Open: ss.Open, Ended: ss.Ended,
				Queue: len(ss.Queue), Turn: ss.Turn})
		}
	})
	ids := make([]string, 0, len(s.sessions))
	for _, x := range s.sessions {
		ids = append(ids, x.ID)
	}
	h.sessions(ctx, ids, simOpen)
	for i := range s.sessions {
		in := h.info[s.sessions[i].ID]
		s.sessions[i].Machine, s.sessions[i].Project = in.Machine, in.Project
		if !in.OpenedAt.IsZero() {
			s.sessions[i].OpenedAt = in.OpenedAt.UnixMilli()
		}
	}
	return s
}

// pieceMsg is a piece as the client sees it: its state plus, for machines that need
// power, whether they have it.
type pieceMsg struct {
	*sim.Piece
	Powered *bool `json:"powered,omitempty"`
}

func pieceOf(w *sim.World, p *sim.Piece) pieceMsg {
	m := pieceMsg{Piece: p}
	if sim.NeedsPower(p.Kind) {
		on := w.Powered(p)
		m.Powered = &on
	}
	return m
}

func copyOrders(os []*sim.Order) []*sim.Order {
	out := make([]*sim.Order, 0, len(os))
	for _, o := range os {
		c := *o
		out = append(out, &c)
	}
	return out
}

// throughput is how many items went into docks in the last minute of factory time,
// from samples of the world's dock counter taken at each snapshot.
func (h *Hub) throughput(tick, docked int64) int {
	const window = 60 * sim.TicksPerSecond
	if n := len(h.docked); n > 0 && (tick < h.docked[n-1].tick || docked < h.docked[n-1].docked) {
		h.docked = nil // the world went back (a restore): start over
	}
	h.docked = append(h.docked, dockSample{tick, docked})
	i := 0
	for i < len(h.docked)-1 && h.docked[i+1].tick <= tick-window {
		i++
	}
	h.docked = h.docked[i:]
	return int(docked - h.docked[0].docked)
}

type dockSample struct{ tick, docked int64 }

func countItems(items []sim.Item) (c sim.Counts) {
	for _, it := range items {
		c[it]++
	}
	c[sim.None] = 0
	return c
}

// sessions fills the cache for ids it doesn't know. An entry is fetched again when the
// session's open state in the world differs from when it was fetched (a new turn sets
// opened_at), or, once in a while, while it has no project yet.
func (h *Hub) sessions(ctx context.Context, ids []string, simOpen ...map[string]bool) {
	var want []string
	for _, id := range ids {
		in, ok := h.info[id]
		stale := !ok || in.Project == "" && time.Since(in.at) >= infoRefetch
		if ok && len(simOpen) > 0 {
			stale = stale || simOpen[0][id] != in.simOpen
		}
		if stale {
			want = append(want, id)
		}
	}
	if len(want) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	got, err := h.st.SessionInfo(ctx, want)
	if err != nil {
		slog.Error("session info", "err", err)
	}
	open := func(id string) bool { return len(simOpen) > 0 && simOpen[0][id] }
	now := time.Now()
	if err == nil { // remember the ids the store doesn't know too, or each snapshot asks again
		for _, id := range want {
			h.info[id] = sessInfo{Session: store.Session{ID: id}, simOpen: open(id), at: now}
		}
	}
	for _, s := range got {
		h.info[s.ID] = sessInfo{Session: s, simOpen: open(s.ID), at: now}
	}
}

// diff builds the diff message since the last broadcast, or nil if nothing changed.
func (h *Hub) diff(ctx context.Context) []byte { return h.diffOf(h.snapshot(ctx)) }

func (h *Hub) diffOf(s *snapshot) []byte {
	changed := []json.RawMessage{}
	for _, id := range s.ids {
		if old, ok := h.sent[id]; !ok || !bytes.Equal(old, s.pieces[id]) {
			changed = append(changed, s.pieces[id])
		}
	}
	removed := []int{}
	for id := range h.sent {
		if _, ok := s.pieces[id]; !ok {
			removed = append(removed, id)
		}
	}
	sort.Ints(removed)
	meta, _ := json.Marshal(struct {
		Running  bool         `json:"running"`
		Sessions []sessionMsg `json:"sessions"`
		Counts   sim.Counts   `json:"counts"`
		Game     gameMsg      `json:"game"`
	}{s.running, s.sessions, s.counts, s.game})
	if len(changed) == 0 && len(removed) == 0 && bytes.Equal(meta, h.sentMeta) {
		return nil
	}
	h.sent, h.sentMeta = s.pieces, meta
	return msg(diffMsg{Type: "diff", Tick: s.tick, Running: s.running, Pieces: changed, Removed: removed,
		Sessions: s.sessions, Counts: s.counts, gameMsg: s.game})
}
