// Command playtest runs the real game for one simulated player: a throwaway database, a clock that
// can jump ahead, and made-up Claude work (a number of turns, or whole days with quiet weekends).
// README.md says how to run a playtest with it. Never for a real server: anyone can sign in.
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/guild"
	"github.com/mcbulazs/agents-of-nullhaven/internal/server"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// style is the odds of each action, of a failed one and of a turn without tools, and the turns of a workday.
type style struct {
	look, strike, ally, other, quiet, fail, talk float64
	perDay                                       int
}

var styles = map[string]style{
	"mixed":   {35, 48, 5, 7, 5, .03, .15, 60},
	"reader":  {70, 18, 4, 5, 3, .02, .10, 45},
	"builder": {14, 74, 7, 2, 3, .05, .05, 70},
	"talker":  {30, 15, 0, 5, 50, .02, .50, 15},
	"light":   {30, 30, 0, 5, 35, .02, .40, 3},
	"newbie":  {35, 45, 0, 10, 10, .08, .25, 25},
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8120", "listen address")
	sn := flag.String("style", "mixed", "how the player's Claude works: mixed, reader, builder, talker, light or newbie")
	seed := flag.Uint64("seed", 1, "of the map and the made-up work")
	name := flag.String("name", "player", "the player")
	flag.Parse()
	sty, ok := styles[*sn]
	if !ok {
		log.Fatalf("unknown style %q", *sn)
	}
	dir, _ := os.MkdirTemp("", "play")
	st, err := store.Open(filepath.Join(dir, "p.db"))
	if err != nil {
		log.Fatal(err)
	}
	h, _ := auth.NewHasher(strings.Repeat("d", 32))
	ctx := context.Background()
	var mu sync.Mutex
	offset := -120 * 24 * time.Hour
	day := 0
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return time.Now().Add(offset).UTC() }
	now := clock()
	p, err := st.SignUpGitHub(ctx, 1, *name, now)
	if err != nil {
		log.Fatal(err)
	}
	st.CreateInstallCode(ctx, p.ID, h.Hash("aoc_demo"), now, now.Add(time.Hour))
	if _, err := st.JoinWithInstallCode(ctx, h.Hash("aoc_demo"), h.Hash("tw_demo"), now); err != nil {
		log.Fatal(err)
	}
	st.SetGuildOn(ctx, p.ID, true)
	srv := server.New(st, h, clock)
	rng := rand.New(rand.NewPCG(*seed, 7))
	sess := func() string { return fmt.Sprintf("%016x%016x", rng.Uint64(), rng.Uint64()) }
	pick := func() string {
		r := rng.Float64() * (sty.look + sty.strike + sty.ally + sty.other + sty.quiet)
		for _, k := range []struct {
			k string
			n float64
		}{{guild.Look, sty.look}, {guild.Strike, sty.strike}, {guild.Ally, sty.ally}, {guild.Other, sty.other}} {
			if r -= k.n; r < 0 {
				return k.k
			}
		}
		return guild.Quiet
	}
	// one turn: mostly short, now and then long; after a failure Claude usually gets going again
	turn := func(send func(k string, ok bool)) {
		send(guild.Prompt, true)
		n := 0
		if rng.Float64() >= sty.talk {
			n = 1 + int(math.Exp(rng.NormFloat64()*0.9+1.2))
			n = min(n, 60)
		} else if rng.Float64() < .5 {
			send(guild.Quiet, true)
		}
		for i := 0; i < n; i++ {
			k := pick()
			good := k == guild.Quiet || rng.Float64() >= sty.fail
			send(k, good)
			if !good && rng.Float64() < .85 {
				send(guild.Strike, true)
			}
		}
		send(guild.End, true)
	}
	current := sess()
	var simMu sync.Mutex
	sim := func(turns int) (string, error) {
		var out strings.Builder
		at := clock()
		err := st.ChangeGuild(ctx, p.ID, func(state string, load func() ([]store.GuildChunk, error)) (string, []store.GuildChunk, error) {
			var g guild.State
			if state == "" {
				var b [4]byte
				binary.LittleEndian.PutUint32(b[:], uint32(rng.Uint64()))
				g = *guild.NewState(binary.LittleEndian.Uint32(b[:]))
			} else if err := json.Unmarshal([]byte(state), &g); err != nil {
				return "", nil, err
			}
			if g.Adventurers == nil {
				g.Adventurers = map[string]*guild.Adventurer{}
			}
			if g.Tally.Days == nil {
				g.Tally.Days = map[string]int{}
			}
			g.Renew()
			stored, err := load()
			if err != nil {
				return "", nil, err
			}
			var chunks []*guild.Chunk
			for _, c := range stored {
				ch := &guild.Chunk{CX: c.CX, CY: c.CY}
				if err := json.Unmarshal([]byte(c.Places), &ch.Places); err != nil {
					return "", nil, err
				}
				chunks = append(chunks, ch)
			}
			w := guild.NewWorld(g.Seed, guild.DefaultWorld, chunks)
			world := func() (*guild.World, error) { return w, nil }
			won, lost, l0 := 0, 0, g.Level
			var bad error
			for i := 0; i < turns; i++ {
				if rng.Float64() < .08 {
					current = sess()
				}
				turn(func(k string, ok bool) {
					at = at.Add(3 * time.Second)
					o, err := g.Event(current, k, ok, at, world)
					if err != nil {
						bad = err
						return
					}
					if d := o.Decided; d != nil {
						if d.Won {
							won++
						} else {
							lost++
							fmt.Fprintf(&out, "  lost at %s %s\n", d.Name, d.Why)
						}
						if d.Relic != "" {
							fmt.Fprintf(&out, "  RELIC: %s\n", d.Relic)
						}
					}
				})
				at = at.Add(2 * time.Minute)
			}
			if bad != nil {
				return "", nil, bad
			}
			fmt.Fprintf(&out, "  %d turns of your Claude: %d places won, %d lost; guild level %d -> %d; %d points to spend; %d gold\n", turns, won, lost, l0, g.Level, g.Points(), g.Gold)
			b, err := json.Marshal(&g)
			if err != nil {
				return "", nil, err
			}
			var cs []store.GuildChunk
			for k := range w.Touched {
				b, err := json.Marshal(w.GetChunk(k[0], k[1]).Places)
				if err != nil {
					return "", nil, err
				}
				cs = append(cs, store.GuildChunk{CX: k[0], CY: k[1], Places: string(b)})
			}
			return string(b), cs, nil
		})
		if err == nil {
			mu.Lock()
			if d := at.Sub(time.Now().Add(offset)); d > 0 {
				offset += d
			}
			mu.Unlock()
		}
		return out.String(), err
	}
	num := func(r *http.Request, k string, def int) int {
		if n, err := strconv.Atoi(r.URL.Query().Get(k)); err == nil {
			return n
		}
		return def
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /play/in", func(w http.ResponseWriter, r *http.Request) {
		tok := fmt.Sprintf("ls_play_%016x", rand.Uint64())
		if err := st.CreateLogin(ctx, p.ID, h.Hash(tok), clock(), clock().Add(store.LoginTTL)); err != nil {
			log.Print(err)
		}
		http.SetCookie(w, &http.Cookie{Name: "aon_s", Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
		http.Redirect(w, r, "/guild", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /play/clock", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, clock().UnixMilli()) })
	mux.HandleFunc("POST /play/turns", func(w http.ResponseWriter, r *http.Request) {
		simMu.Lock()
		defer simMu.Unlock()
		s, err := sim(min(num(r, "n", 5), 500))
		fmt.Fprintf(w, "day %d\n%s", day, s)
		if err != nil {
			fmt.Fprintln(w, "ERROR", err)
		}
	})
	mux.HandleFunc("POST /play/days", func(w http.ResponseWriter, r *http.Request) {
		simMu.Lock()
		defer simMu.Unlock()
		for i, n := 0, min(num(r, "n", 1), 30); i < n; i++ {
			mu.Lock() // the next morning
			offset += 14 * time.Hour
			mu.Unlock()
			day++
			t := int(math.Round(float64(sty.perDay) * (.6 + .8*rng.Float64())))
			if day%7 == 6 || day%7 == 0 {
				t /= 6
			}
			s, err := sim(t)
			fmt.Fprintf(w, "day %d\n%s", day, s)
			if err != nil {
				fmt.Fprintln(w, "ERROR", err)
				return
			}
		}
	})
	// turns at a watchable pace through the hook's own route
	mux.HandleFunc("POST /play/live", func(w http.ResponseWriter, r *http.Request) {
		n, ms := min(num(r, "n", 1), 20), num(r, "ms", 1200)
		go func() {
			simMu.Lock()
			defer simMu.Unlock()
			for i := 0; i < n; i++ {
				turn(func(k string, ok bool) {
					time.Sleep(time.Duration(ms) * time.Millisecond)
					b := fmt.Sprintf(`{"k":%q,"ok":%t,"s":%q}`, k, ok, current)
					req, _ := http.NewRequest("POST", "http://"+*addr+"/api/guild/event", bytes.NewBufferString(b))
					req.Header.Set("Authorization", "Bearer tw_demo")
					req.Header.Set("Content-Type", "application/json")
					if resp, err := http.DefaultClient.Do(req); err == nil {
						resp.Body.Close()
						if resp.StatusCode != 200 {
							log.Print(b, resp.StatusCode)
						}
					}
				})
			}
		}()
		fmt.Fprintln(w, "live turns started")
	})
	mux.Handle("/", srv)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
