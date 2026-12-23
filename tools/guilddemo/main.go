// Command guilddemo runs the game server on a throwaway database with one signed-in player whose
// guild is on, and made-up Claude sessions that send actions to it the way the hook does, so the
// guild page (docs/plans/guild-p1.md G7) can be watched and smoke-tested. It prints the login
// cookie to use. Never for a real server: the login is made up and printed.
//
//	go run ./tools/guilddemo                          (127.0.0.1:8096)
//	go run ./tools/guilddemo -addr 0.0.0.0:8096 -every 0 -gate 25   (before the Shut Gate; play turns from the debug panel)
//	go run ./tools/guilddemo -addr 0.0.0.0:8096 -every 2s   (then open http://<host>:8096/demo)
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/guild"
	"github.com/mcbulazs/agents-of-nullhaven/internal/server"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8096", "listen address")
	every := flag.Duration("every", 1500*time.Millisecond, "time between made-up actions (0: none)")
	turns := flag.Int("turns", 0, "turns played before the server starts (fills the map and the places decided)")
	gate := flag.Int("gate", 0, "start before the Shut Gate with this many points (the first 25 already spent on an ordinary guild), every building grown")
	seed := flag.Uint("seed", 20261222, "the map's seed with -gate")
	flag.Parse()
	dir, err := os.MkdirTemp("", "guilddemo")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	st, err := store.Open(filepath.Join(dir, "demo.db"))
	if err != nil {
		log.Fatal(err)
	}
	h, _ := auth.NewHasher(strings.Repeat("d", 32))
	ctx := context.Background()
	now := time.Now().UTC()
	p, err := st.SignUpGitHub(ctx, 1, "demo", now)
	if err != nil {
		log.Fatal(err)
	}
	st.CreateInstallCode(ctx, p.ID, h.Hash("aoc_demo"), now, now.Add(time.Hour))
	if _, err := st.JoinWithInstallCode(ctx, h.Hash("aoc_demo"), h.Hash("tw_demo"), now); err != nil {
		log.Fatal(err)
	}
	if err := st.SetGuildOn(ctx, p.ID, true); err != nil {
		log.Fatal(err)
	}
	tok := "ls_demo_login_for_the_smoke_test"
	if err := st.CreateLogin(ctx, p.ID, h.Hash(tok), now, now.Add(store.LoginTTL)); err != nil {
		log.Fatal(err)
	}
	if *gate > 0 {
		if err := atTheGate(ctx, st, p.ID, uint32(*seed), *gate); err != nil {
			log.Fatal(err)
		}
	}
	srv := server.New(st, h, nil)
	srv.DebugPlayers = []string{p.Name}
	srv.DebugFixed = *gate > 0 // the gate is made for this many points
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	// /demo signs a browser in as the demo player (to look at the page from another computer)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /demo", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "aon_s", Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/guild", http.StatusSeeOther)
	})
	mux.Handle("/", srv)
	go func() { log.Fatal(http.Serve(ln, mux)) }()
	base := "http://" + ln.Addr().String()
	c := &claude{base: base, rng: rand.New(rand.NewPCG(1, 2))}
	for i := 0; i < *turns; i++ {
		c.turn(60*time.Millisecond, c.rng.IntN(2)) // under the per-machine rate limit
	}
	fmt.Printf("cookie aon_s=%s\nopen %s/demo to sign in\n", tok, base)
	if *every <= 0 {
		select {}
	}
	// two sessions taking turns, now and then at once
	for {
		c.turn(*every, c.rng.IntN(2))
	}
}

// ordinary is a good guild for the places on the way (treesearch.js grew it), not for the gate.
var ordinary = []string{"h4", "u_infirmary", "i13", "i14", "i15", "i16", "iSpite", "iLearn", "iBandages", "i32", "iStub", "i31", "i9", "iWall", "i10", "iStand", "i8", "iTonic", "i1", "i2", "i3", "i4", "iOver", "i11", "iNot"}

// atTheGate stores a guild that has fought its way to the first stronghold and stands next to it.
func atTheGate(ctx context.Context, st *store.Store, player int64, seed uint32, points int) error {
	return st.ChangeGuild(ctx, player, func(string, func() ([]store.GuildChunk, error)) (string, []store.GuildChunk, error) {
		g, w := guild.NewState(seed), guild.NewWorld(seed, guild.DefaultWorld, nil)
		g.Level, g.Gold, g.Growth = points+1, 60, map[string]float64{}
		for t := range g.Buildings() {
			g.Growth[t] = guild.GrowthFor(8)
		}
		if err := g.SaveTrees(ordinary[:min(points, len(ordinary))]); err != nil {
			return "", nil, err
		}
		var to *guild.Place
		for _, p := range w.Chunk(w.First[0], w.First[1]).Places {
			if w.RulesAt(p) != "" {
				to = p
			}
		}
		if to == nil {
			return "", nil, fmt.Errorf("the map of seed %d has no first stronghold", seed)
		}
		for r := g.Realm(w); !r.Open(to); {
			n := r.Toward(to)
			if n == nil || r.Take(n) == nil {
				return "", nil, fmt.Errorf("no way to the gate on the map of seed %d", seed)
			}
			g.Held = append(g.Held, n.ID)
		}
		state, err := json.Marshal(g)
		if err != nil {
			return "", nil, err
		}
		var chunks []store.GuildChunk
		for _, c := range w.Chunks() {
			b, err := json.Marshal(c.Places)
			if err != nil {
				return "", nil, err
			}
			chunks = append(chunks, store.GuildChunk{CX: c.CX, CY: c.CY, Places: string(b)})
		}
		return string(state), chunks, nil
	})
}

type claude struct {
	base string
	rng  *rand.Rand
}

var sessions = []string{"0123456789abcdef0123456789abcdef", "fedcba9876543210fedcba9876543210"}

// turn plays one made-up turn of a session: a prompt, a few actions, sometimes a failure and a
// recovery, sometimes a quiet spell, the end.
func (c *claude) turn(every time.Duration, who int) {
	s := sessions[who]
	c.send(s, "prompt", true)
	for i, n := 0, 2+c.rng.IntN(6); i < n; i++ {
		time.Sleep(every)
		switch r := c.rng.Float64(); {
		case r < 0.35:
			c.send(s, "look", true)
		case r < 0.75:
			c.send(s, "strike", true)
		case r < 0.82:
			c.send(s, "strike", false)
		case r < 0.9:
			c.send(s, "ally", true)
		default:
			c.send(s, "other", true)
		}
	}
	time.Sleep(every)
	c.send(s, "end", true)
	time.Sleep(every * 2)
}

func (c *claude) send(s, k string, ok bool) {
	body := fmt.Sprintf(`{"k":%q,"ok":%t,"s":%q}`, k, ok, s)
	req, _ := http.NewRequest("POST", c.base+"/api/guild/event", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer tw_demo")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Print(err)
		return
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		log.Printf("%s: %d", body, resp.StatusCode)
	}
}
