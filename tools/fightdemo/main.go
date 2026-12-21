// Command fightdemo runs the game server on a throwaway database with one signed-in player and
// a dozen cards, for the fight page's smoke test (tools/shot/fight.mjs). It prints the login
// cookie to use. Never for a real server: the login is made up and printed.
//
//	go run ./tools/fightdemo                (127.0.0.1:8095)
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mcbulazs/tokenworks/internal/auth"
	"github.com/mcbulazs/tokenworks/internal/server"
	"github.com/mcbulazs/tokenworks/internal/store"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8095", "listen address")
	xp := flag.Int("xp", 0, "start the hero with this much XP (900 = level 5, a passive to pick)")
	region := flag.Int("region", 0, "start the hero with this region open (1 = a region below to fight in)")
	flag.Parse()
	dir, err := os.MkdirTemp("", "fightdemo")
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
	m, _ := st.MachineByTokenHash(ctx, h.Hash("tw_demo"))
	shapes := []store.Calls{
		{Read: 20, Search: 8}, {Edit: 9, ShellDo: 6}, {}, {Read: 2, Edit: 1, Agent: 3},
		{Read: 12, Search: 4, Web: 2}, {}, {Edit: 14, ShellDo: 3, ShellLook: 2}, {Read: 3, Edit: 2},
		{Agent: 2, Other: 5, Read: 1}, {}, {Read: 30}, {Edit: 4, ShellDo: 9},
	}
	for i, c := range shapes {
		start := now.Add(time.Duration(i-len(shapes)) * 20 * time.Minute)
		r := store.Report{MachineID: m.ID, Session: "demo-session", Turn: fmt.Sprintf("turn-%02d", i), V: 1,
			Agent: "claude-code", Start: start, End: start.Add(4 * time.Minute), Calls: c, Failed: i % 3,
			Subagents: c.Agent, Body: "{}", ReceivedAt: start.Add(4 * time.Minute)}
		if _, err := st.RecordReport(ctx, r); err != nil {
			log.Fatal(err)
		}
	}
	if *xp > 0 || *region > 0 {
		if err := st.RecordFight(ctx, p.ID, store.CardKey{Session: "demo", Turn: "start"}, store.FightResult{Win: true, XP: *xp, Opens: *region,
			Slot: "boots", Item: `{"slot":"boots","name":"Old Boots","rarity":"common","stats":{"speed":0.05}}`}); err != nil {
			log.Fatal(err)
		}
	}
	tok := "ls_demo_login_for_the_smoke_test"
	if err := st.CreateLogin(ctx, p.ID, h.Hash(tok), now, now.Add(store.LoginTTL)); err != nil {
		log.Fatal(err)
	}
	srv := server.New(st, h, nil)
	srv.PublicURL = "http://localhost" + *addr
	fmt.Printf("cookie aon_s=%s\n", tok)
	log.Fatal(http.ListenAndServe(*addr, srv))
}
