package live

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/time/rate"

	"github.com/mcbulazs/agents-of-nullhaven/internal/factory"
	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

type fixture struct {
	t       *testing.T
	ctx     context.Context
	st      *store.Store
	r       *factory.Runner
	hub     *Hub
	srv     *httptest.Server
	machine int64
	at      time.Time
	stop    func() // stops the runner's loop
}

// newFixture has a store with machine "laptop", a runner (not running yet) and a hub
// served at /ws by a test server whose timeouts are timeout.
func newFixture(t *testing.T, timeout time.Duration) *fixture {
	t.Helper()
	f := &fixture{t: t, ctx: context.Background(), at: time.Now().Add(-time.Hour)}
	st, err := store.Open(filepath.Join(t.TempDir(), "tw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	f.st = st
	if _, err := st.PutMachine(f.ctx, "laptop", []byte("h"), f.at); err != nil {
		t.Fatal(err)
	}
	m, err := st.MachineByTokenHash(f.ctx, []byte("h"))
	if err != nil {
		t.Fatal(err)
	}
	f.machine = m.ID
	if f.r, err = factory.New(f.ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	f.hub = New(f.r, st)
	hubCtx, cancel := context.WithCancel(f.ctx)
	hubDone := make(chan struct{})
	go func() { f.hub.Run(hubCtx); close(hubDone) }()
	mux := http.NewServeMux()
	mux.Handle("GET /ws", f.hub)
	f.srv = httptest.NewUnstartedServer(mux)
	if timeout > 0 {
		f.srv.Config.ReadTimeout, f.srv.Config.WriteTimeout = timeout, timeout
	}
	f.srv.Start()
	t.Cleanup(func() { f.srv.Close(); cancel(); <-hubDone })
	return f
}

// run starts the runner's loop (commands need it).
func (f *fixture) run() {
	ctx, cancel := context.WithCancel(f.ctx)
	done := make(chan struct{})
	go func() { f.r.Run(ctx); close(done) }()
	var once sync.Once
	f.stop = func() { once.Do(func() { cancel(); <-done }) }
	f.t.Cleanup(f.stop)
}

func (f *fixture) rec(session, hook, tool string) {
	f.t.Helper()
	f.at = f.at.Add(time.Second)
	ev := store.Event{MachineID: f.machine, Session: session, Project: "proj", Hook: hook, Tool: tool, OK: true,
		At: f.at, ReceivedAt: f.at}
	if hook == store.HookPostToolUse {
		ev.ToolUseID = "toolu_" + f.at.String()
	}
	if _, err := f.st.RecordEvent(f.ctx, ev); err != nil {
		f.t.Fatal(err)
	}
}

type conn struct {
	t     *testing.T
	c     *websocket.Conn
	early []map[string]any // read while waiting for an ack, not yet handed out
}

func (f *fixture) dial() *conn {
	f.t.Helper()
	ctx, cancel := context.WithTimeout(f.ctx, 3*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(f.srv.URL, "http")+"/ws", nil)
	if err != nil {
		f.t.Fatal(err)
	}
	f.t.Cleanup(func() { c.CloseNow() })
	return &conn{t: f.t, c: c}
}

// get returns the next message.
func (c *conn) get() map[string]any {
	c.t.Helper()
	if len(c.early) > 0 {
		m := c.early[0]
		c.early = c.early[1:]
		return m
	}
	return c.read()
}

func (c *conn) read() map[string]any {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, b, err := c.c.Read(ctx)
	if err != nil {
		c.t.Fatalf("read: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		c.t.Fatalf("%v: %s", err, b)
	}
	return m
}

// until reads messages until one of the type typ and returns it.
func (c *conn) until(typ string) map[string]any {
	c.t.Helper()
	for {
		if m := c.get(); m["type"] == typ {
			return m
		}
	}
}

func (c *conn) send(v any) {
	c.t.Helper()
	b, _ := json.Marshal(v)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := c.c.Write(ctx, websocket.MessageText, b); err != nil {
		c.t.Fatal(err)
	}
}

type m = map[string]any

// cmd sends a command and returns its ack.
func (c *conn) cmd(v m) m {
	c.t.Helper()
	c.send(v)
	for { // the diff may overtake the ack: keep what comes first for get
		a := c.read()
		if a["type"] != "ack" {
			c.early = append(c.early, a)
		} else if fmt.Sprint(a["req"]) == fmt.Sprint(v["req"]) {
			return a
		}
	}
}

func pieceByID(msg map[string]any, id int) map[string]any {
	for _, p := range msg["pieces"].([]any) {
		if pm := p.(map[string]any); int(pm["id"].(float64)) == id {
			return pm
		}
	}
	return nil
}

func TestHelloMatchesWorld(t *testing.T) {
	f := newFixture(t, 0)
	f.rec("A", store.HookUserPromptSubmit, "")
	f.rec("A", store.HookPostToolUse, "Edit")
	if _, err := f.r.Step(f.ctx); err != nil {
		t.Fatal(err)
	}
	c := f.dial()
	h := c.get()
	if h["type"] != "hello" || h["w"] != float64(sim.StartW) || h["h"] != float64(sim.StartH) || h["running"] != true {
		t.Fatalf("hello %v", h)
	}
	var pieces, tick int
	f.r.View(func(w *sim.World, _ bool) { pieces, tick = len(w.Pieces), int(w.Tick) })
	if len(h["pieces"].([]any)) != pieces || pieces == 0 || h["tick"].(float64) < float64(tick) {
		t.Fatalf("pieces %d tick %d: %v", pieces, tick, h)
	}
	ss := h["sessions"].([]any)
	if len(ss) != 1 {
		t.Fatalf("sessions %v", ss)
	}
	s := ss[0].(map[string]any)
	if s["id"] != "A" || s["machine"] != "laptop" || s["project"] != "proj" || s["open"] != true ||
		s["opened_at"].(float64) == 0 || s["queue"].(float64) == 0 {
		t.Fatalf("session %v", s)
	}
	if n := h["counts"].(map[string]any); len(n) == 0 {
		t.Fatalf("counts %v: the queued ore should be counted", n)
	}
	if h["credits"] != float64(sim.StartCredits) || h["rp"] != 0.0 || len(h["feed"].([]any)) != 1 ||
		len(h["orders"].([]any)) != 3 || h["belt_speed"] != float64(sim.BeltSpeed) || h["w"] != 16.0 {
		t.Fatalf("hello %v", h)
	}
	cat := h["catalog"].(map[string]any)
	if cat["costs"].(map[string]any)["smelter"] != float64(sim.Costs[sim.Smelter]) ||
		len(cat["tree"].([]any)) != len(sim.Tree) || len(cat["recipes"].([]any)) != len(sim.AssemblerRecipes) {
		t.Fatalf("catalog %v", cat)
	}
}

// research and filter commands: errors ack and change nothing, successes show in the diff.
func TestResearchAndFilterCommands(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	c := f.dial()
	c.get()
	c.cmd(m{"type": "place", "req": 1, "kind": "splitter", "x": 3, "y": 3, "dir": "E"})
	c.until("diff")
	if a := c.cmd(m{"type": "filter", "req": 2, "id": 1, "out": 0, "item": "iron_ore"}); a["ok"] != false || a["error"] != sim.ErrLocked.Error() {
		t.Fatalf("filter before research: %v", a)
	}
	if a := c.cmd(m{"type": "research", "req": 3, "node": sim.SorterFilters}); a["ok"] != false || a["error"] != sim.ErrNoRP.Error() {
		t.Fatalf("research without RP: %v", a)
	}
	f.r.Do(f.ctx, func(w *sim.World) error { w.RP = 50; return nil })
	if a := c.cmd(m{"type": "research", "req": 4, "node": sim.SorterFilters}); a["ok"] != true {
		t.Fatalf("research: %v", a)
	}
	d := c.until("diff")
	if r := d["research"].([]any); len(r) != 1 || r[0] != sim.SorterFilters || d["rp"] != float64(50-sim.CostSorterFilters) {
		t.Fatalf("diff after research %v", d)
	}
	if a := c.cmd(m{"type": "filter", "req": 5, "id": 1, "out": 2, "item": "copper_ore"}); a["ok"] != true {
		t.Fatalf("filter: %v", a)
	}
	d = c.until("diff")
	if fl := pieceByID(d, 1)["filter"].([]any); len(fl) != 3 || fl[0] != "" || fl[2] != "copper_ore" {
		t.Fatalf("filter in diff %v", d)
	}
}

func TestPlaceWithoutCreditsAcksError(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	c := f.dial()
	c.get()
	f.r.Do(f.ctx, func(w *sim.World) error { w.Credits = 10; return nil })
	if a := c.cmd(m{"type": "place", "req": 1, "kind": "dock", "x": 3, "y": 3, "dir": "E"}); a["ok"] != false || a["error"] != "not enough ₵" {
		t.Fatalf("ack %v", a)
	}
	var n int
	f.r.View(func(w *sim.World, _ bool) { n = len(w.Pieces) })
	if n != 0 {
		t.Fatal("failed place changed the world")
	}
}

// Machines carry whether they have power.
func TestMachinesCarryPower(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	c := f.dial()
	c.get()
	c.cmd(m{"type": "place", "req": 1, "kind": "smelter", "x": 3, "y": 3, "dir": "E"})
	d := c.until("diff")
	if p := pieceByID(d, 1); p["powered"] != false {
		t.Fatalf("smelter %v", p)
	}
	if pw := d["power"].(map[string]any); pw["powered"] != 0.0 || pw["total"] != 1.0 {
		t.Fatalf("power %v", pw)
	}
}

func TestPlaceAcksAndDiffCarriesPiece(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	c := f.dial()
	if h := c.get(); h["type"] != "hello" || len(h["pieces"].([]any)) != 0 {
		t.Fatalf("hello %v", h)
	}
	ack := c.cmd(m{"type": "place", "req": 7, "kind": "conveyor", "x": 3, "y": 3, "dir": "E"})
	if ack["type"] != "ack" || ack["req"] != 7.0 || ack["ok"] != true || ack["id"] != 1.0 {
		t.Fatalf("ack %v", ack)
	}
	d := c.get()
	p := pieceByID(d, 1)
	if d["type"] != "diff" || p == nil || p["kind"] != "conveyor" || p["x"] != 3.0 || p["dir"] != "E" {
		t.Fatalf("diff %v", d)
	}
}

func TestBadCommandsAckErrorAndChangeNothing(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	c := f.dial()
	c.get()
	if a := c.cmd(m{"type": "place", "req": 1, "kind": "conveyor", "x": 3, "y": 3, "dir": "E"}); a["ok"] != true {
		t.Fatal(a)
	}
	c.until("diff")
	for i, bad := range []m{
		{"type": "place", "kind": "conveyor", "x": 3, "y": 3, "dir": "E"},  // overlap
		{"type": "place", "kind": "conveyor", "x": 99, "y": 3, "dir": "E"}, // out of bounds
		{"type": "place", "kind": "intake", "x": 5, "y": 5, "dir": "E"},    // never by the player
		{"type": "place", "kind": "teapot", "x": 5, "y": 5, "dir": "E"},    // unknown kind
		{"type": "place", "kind": "conveyor", "x": 5, "y": 5, "dir": "up"}, // unknown dir
		{"type": "rotate", "id": 42},                                       // no such piece
		{"type": "recipe", "id": 1, "recipe": "gear"},                      // not an assembler
		{"type": "rotate", "id": -1},
		{"type": "remove", "id": 0},
		{"type": "move", "id": 1, "x": 9223372036854775807, "y": -9223372036854775808},
		{"type": "place", "kind": "assembler", "x": 9223372036854775807, "y": 3, "dir": "E", "recipe": "gear"},
		{"type": "place", "kind": "conveyor", "x": -5, "y": 3, "dir": "E"},
	} {
		bad["req"] = 100 + i
		a := c.cmd(bad)
		if a["ok"] != false || a["error"] == "" || a["error"] == nil || a["id"] != nil {
			t.Fatalf("%v: ack %v", bad, a)
		}
	}
	// The first diff after the failures carries only the next good piece.
	if a := c.cmd(m{"type": "place", "req": 2, "kind": "conveyor", "x": 4, "y": 3, "dir": "E"}); a["ok"] != true {
		t.Fatal(a)
	}
	d := c.until("diff")
	if ps := d["pieces"].([]any); len(ps) != 1 || pieceByID(d, 2) == nil {
		t.Fatalf("diff %v", d)
	}
}

func TestRotateMoveRecipeRemove(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	if err := f.r.Do(f.ctx, func(w *sim.World) error {
		w.RP = sim.CostSorterFilters + sim.CostCircuits
		if err := w.Research(sim.SorterFilters); err != nil {
			return err
		}
		return w.Research(sim.Circuits)
	}); err != nil {
		t.Fatal(err)
	}
	c := f.dial()
	c.get()
	c.cmd(m{"type": "place", "req": 1, "kind": "conveyor", "x": 3, "y": 3, "dir": "E"})
	c.until("diff")
	c.cmd(m{"type": "place", "req": 2, "kind": "assembler", "x": 6, "y": 6, "dir": "E", "recipe": "gear"})
	c.until("diff")

	for _, tc := range []struct {
		cmd   m
		check func(d map[string]any) bool
	}{
		{m{"type": "rotate", "id": 1}, func(d map[string]any) bool { return pieceByID(d, 1)["dir"] == "S" }},
		{m{"type": "move", "id": 1, "x": 8, "y": 2}, func(d map[string]any) bool {
			p := pieceByID(d, 1)
			return p["x"] == 8.0 && p["y"] == 2.0
		}},
		{m{"type": "recipe", "id": 2, "recipe": "circuit"}, func(d map[string]any) bool { return pieceByID(d, 2)["recipe"] == "circuit" }},
		{m{"type": "remove", "id": 1}, func(d map[string]any) bool {
			r := d["removed"].([]any)
			return len(r) == 1 && r[0] == 1.0 && pieceByID(d, 1) == nil
		}},
	} {
		tc.cmd["req"] = 50
		if a := c.cmd(tc.cmd); a["ok"] != true {
			t.Fatalf("%v: %v", tc.cmd, a)
		}
		if d := c.until("diff"); !tc.check(d) {
			t.Fatalf("%v: diff %v", tc.cmd, d)
		}
	}
}

func TestFeedAndDone(t *testing.T) {
	f := newFixture(t, 0)
	c := f.dial()
	c.get()
	f.rec("A", store.HookUserPromptSubmit, "")
	f.rec("A", store.HookPostToolUse, "Edit")
	if _, err := f.r.Step(f.ctx); err != nil {
		t.Fatal(err)
	}
	fm := c.until("feed")
	es := fm["entries"].([]any)
	if len(es) != 1 || es[0].(map[string]any)["session"] != "A" || es[0].(map[string]any)["tool"] != "Edit" {
		t.Fatalf("feed %v", fm)
	}
	f.rec("A", store.HookStop, "")
	if _, err := f.r.Step(f.ctx); err != nil {
		t.Fatal(err)
	}
	d := c.until("done")
	if d["session"] != "A" || d["machine"] != "laptop" || d["project"] != "proj" {
		t.Fatalf("done %v", d)
	}
	// The pause is announced at once, with the sessions closed.
	df := c.until("diff")
	if df["running"] != false {
		t.Fatalf("diff after stop %v", df)
	}
}

func TestSlowClientIsDroppedOthersKeepGoing(t *testing.T) {
	f := newFixture(t, 0)
	f.hub.cmdRate = rate.Inf // 260 commands; the limiter has its own test
	f.run()
	slow := newClient(nil) // nobody writes its queue
	j := joinReq{slow, make(chan struct{})}
	f.hub.join <- j
	<-j.done
	if f.hub.Clients() != 1 {
		t.Fatalf("clients %d", f.hub.Clients())
	}
	c := f.dial()
	c.get()
	c.cmd(m{"type": "place", "req": 1, "kind": "conveyor", "x": 3, "y": 3, "dir": "E"})
	c.until("diff")
	for i := 0; i < sendBuf+4; i++ { // every turn is a diff
		if a := c.cmd(m{"type": "rotate", "req": i + 2, "id": 1}); a["ok"] != true {
			t.Fatal(a)
		}
		c.until("diff")
	}
	waitFor(t, func() bool { return f.hub.Clients() == 1 })
	select {
	case <-slow.dead:
	default:
		t.Fatal("slow client not dropped")
	}
}

// A drag of placements sends a run of commands; a client that is a little behind must
// not be dropped for it.
func TestBurstOfCommandsDoesNotDropAClient(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	behind := newClient(nil) // nobody writes its queue
	j := joinReq{behind, make(chan struct{})}
	f.hub.join <- j
	<-j.done
	c := f.dial()
	c.get()
	for i := 0; i < 40; i++ {
		if a := c.cmd(m{"type": "place", "req": i + 1, "kind": "conveyor", "x": 1 + i%10, "y": 1 + i/10, "dir": "E"}); a["ok"] != true {
			t.Fatal(a)
		}
		c.until("diff")
	}
	select {
	case <-behind.dead:
		t.Fatal("client dropped by a burst of 40 diffs")
	default:
	}
	if f.hub.Clients() != 2 {
		t.Fatalf("clients %d", f.hub.Clients())
	}
}

type countingSessions struct{ calls int }

func (s *countingSessions) SessionInfo(ctx context.Context, ids []string) ([]store.Session, error) {
	s.calls++
	return nil, nil // knows nobody
}

// A session the store doesn't know must not be asked for again on every snapshot.
func TestUnknownSessionIsAskedOnce(t *testing.T) {
	cs := &countingSessions{}
	h := New(nil, cs)
	open := map[string]bool{"ghost": true}
	for i := 0; i < 5; i++ {
		h.sessions(context.Background(), []string{"ghost"}, open)
	}
	if cs.calls != 1 {
		t.Fatalf("store asked %d times", cs.calls)
	}
}

func TestConnectionSurvivesServerTimeouts(t *testing.T) {
	f := newFixture(t, 200*time.Millisecond)
	f.run()
	c := f.dial()
	c.get()
	time.Sleep(500 * time.Millisecond)
	if a := c.cmd(m{"type": "place", "req": 1, "kind": "conveyor", "x": 3, "y": 3, "dir": "E"}); a["ok"] != true {
		t.Fatal(a)
	}
	if d := c.until("diff"); pieceByID(d, 1) == nil {
		t.Fatalf("diff %v", d)
	}
}

func TestUnknownTypeAndBadJSONKeepConnection(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	c := f.dial()
	c.get()
	c.send(m{"type": "dance", "req": 9})
	a := c.until("ack")
	if a["ok"] != false || a["req"] != 9.0 || !strings.Contains(a["error"].(string), "dance") {
		t.Fatalf("ack %v", a)
	}
	ctx := context.Background()
	c.c.Write(ctx, websocket.MessageText, []byte(`{"type":"place","req":10,"x":"no"`))
	if a := c.until("ack"); a["ok"] != false {
		t.Fatalf("ack %v", a)
	}
	c.c.Write(ctx, websocket.MessageText, []byte(`{"type":"place","req":11,"kind":5}`))
	if a := c.until("ack"); a["ok"] != false || a["req"] != 11.0 {
		t.Fatalf("ack %v", a)
	}
	if a := c.cmd(m{"type": "place", "req": 12, "kind": "conveyor", "x": 3, "y": 3, "dir": "E"}); a["ok"] != true {
		t.Fatalf("connection should still work: %v", a)
	}
}

func TestLateClientHelloThenDiffsWithoutGap(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	a, b := f.dial(), f.dial()
	a.get()
	b.get()
	a.cmd(m{"type": "place", "req": 1, "kind": "conveyor", "x": 3, "y": 3, "dir": "E"})
	a.until("diff")
	b.until("diff")
	late := f.dial()
	if h := late.get(); h["type"] != "hello" || pieceByID(h, 1) == nil {
		t.Fatalf("hello %v", h)
	}
	a.cmd(m{"type": "place", "req": 2, "kind": "conveyor", "x": 4, "y": 3, "dir": "E"})
	d := late.until("diff")
	if len(d["pieces"].([]any)) != 1 || pieceByID(d, 2) == nil {
		t.Fatalf("diff %v", d)
	}
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatal("timed out")
}

// A client that floods commands is slowed to cmdRate after cmdBurst; it still gets
// every ack.
func TestCommandFloodIsThrottled(t *testing.T) {
	f := newFixture(t, 0)
	f.run()
	c := f.dial()
	c.get()
	n := cmdBurst + cmdRate // about one second past the burst
	start := time.Now()
	for i := 0; i < n; i++ {
		c.send(m{"type": "nope", "req": i + 1})
	}
	for i := 0; i < n; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, b, err := c.c.Read(ctx)
		cancel()
		if err != nil {
			t.Fatalf("ack %d: %v", i, err)
		}
		var a m
		json.Unmarshal(b, &a)
		if a["type"] != "ack" || a["ok"] != false {
			t.Fatalf("got %s", b)
		}
	}
	if d := time.Since(start); d < 700*time.Millisecond {
		t.Fatalf("%d commands answered in %v: not throttled", n, d)
	}
}

func TestThroughputWindow(t *testing.T) {
	h := New(nil, nil)
	const min = 60 * sim.TicksPerSecond
	steps := []struct {
		tick, docked int64
		want         int
	}{
		{0, 0, 0}, {100, 10, 10}, {min, 30, 30}, {min + 100, 40, 30}, {3 * min, 40, 0}, {10, 0, 0},
	}
	for _, s := range steps {
		if got := h.throughput(s.tick, s.docked); got != s.want {
			t.Fatalf("tick %d docked %d: %d, want %d", s.tick, s.docked, got, s.want)
		}
	}
}
