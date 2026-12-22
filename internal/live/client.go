package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/time/rate"

	"github.com/mcbulazs/agents-of-nullhaven/internal/sim"
)

// client is one browser. The hub (and the reader, for acks) queue messages on send;
// a writer goroutine writes them. A full queue means the client is too slow.
type client struct {
	conn *websocket.Conn // nil in tests that only exercise the queue
	h    *Hub
	send chan []byte
	dead chan struct{}
	once sync.Once
}

func newClient(conn *websocket.Conn) *client {
	return &client{conn: conn, send: make(chan []byte, sendBuf), dead: make(chan struct{})}
}

// enqueue reports false if b could not be queued (the client is slow or gone).
func (c *client) enqueue(b []byte) bool {
	select {
	case <-c.dead:
		return false
	default:
	}
	select {
	case c.send <- b:
		return true
	default:
		return false
	}
}

// kill ends the client; safe to call from anywhere, any number of times.
func (c *client) kill(code websocket.StatusCode, reason string) {
	c.once.Do(func() {
		close(c.dead)
		if c.conn != nil {
			go c.conn.Close(code, reason) // the close handshake can wait on a stuck peer
		}
	})
}

func (c *client) write() {
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	for {
		select {
		case <-c.dead:
			return
		case b := <-c.send:
			ctx, cancel := context.WithTimeout(context.Background(), writeWithin)
			err := c.conn.Write(ctx, websocket.MessageText, b)
			cancel()
			if err != nil {
				c.kill(websocket.StatusGoingAway, "write failed")
				return
			}
		case <-ping.C:
			ctx, cancel := context.WithTimeout(context.Background(), writeWithin)
			err := c.conn.Ping(ctx)
			cancel()
			if err != nil {
				c.kill(websocket.StatusGoingAway, "ping failed")
				return
			}
		}
	}
}

// read handles the client's commands until the connection ends. Each command (a paused
// factory saves after every one) is throttled per client: past the burst the reader
// waits, so a flooding client slows down instead of keeping the runner and disk busy.
func (h *Hub) read(c *client) {
	lim := rate.NewLimiter(h.cmdRate, cmdBurst)
	for {
		typ, data, err := c.conn.Read(context.Background())
		if err != nil {
			return
		}
		if err := lim.Wait(context.Background()); err != nil {
			return
		}
		var ack ackMsg
		if typ != websocket.MessageText {
			ack = ackMsg{Type: "ack", Error: "text frames only"}
		} else {
			ack = h.command(data)
		}
		if !c.enqueue(msg(ack)) {
			c.kill(websocket.StatusPolicyViolation, "too slow")
			return
		}
		if ack.OK { // the diff may still reach the client before the ack: the runner told the hub already
			select {
			case h.kick <- struct{}{}:
			default: // one is already waiting
			}
		}
	}
}

// command runs one client message through the runner.
func (h *Hub) command(data []byte) ackMsg {
	var cmd command
	if err := json.Unmarshal(data, &cmd); err != nil {
		var probe struct {
			Req json.RawMessage `json:"req"`
		}
		json.Unmarshal(data, &probe) // keep the req if it is readable
		return ackMsg{Type: "ack", Req: probe.Req, Error: "bad message: " + err.Error()}
	}
	ack := ackMsg{Type: "ack", Req: cmd.Req}
	var fn func(w *sim.World) error
	var newID int // set by fn; read only once Do has returned nil
	switch cmd.Type {
	case "place":
		fn = func(w *sim.World) error {
			id, err := w.Place(cmd.Kind, cmd.X, cmd.Y, cmd.Dir, cmd.Recipe)
			newID = id
			return err
		}
	case "rotate":
		fn = func(w *sim.World) error { return w.Rotate(cmd.ID) }
	case "remove":
		fn = func(w *sim.World) error { return w.Remove(cmd.ID) }
	case "move":
		fn = func(w *sim.World) error { return w.Move(cmd.ID, cmd.X, cmd.Y) }
	case "recipe":
		fn = func(w *sim.World) error { return w.SetRecipe(cmd.ID, cmd.Recipe) }
	case "research":
		fn = func(w *sim.World) error { return w.Research(cmd.Node) }
	case "filter":
		fn = func(w *sim.World) error { return w.SetFilter(cmd.ID, cmd.Out, cmd.Item) }
	default:
		ack.Error = fmt.Sprintf("unknown message type %q", cmd.Type)
		return ack
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.r.Do(ctx, fn); err != nil {
		ack.Error = err.Error()
		if errors.Is(err, context.DeadlineExceeded) {
			ack.Error = "the factory did not answer in time"
		}
		return ack
	}
	ack.OK, ack.ID = true, newID
	return ack
}
