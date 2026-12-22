// Command tokenworks is the tokenworks server and its admin tools.
package main

import (
	"fmt"
	"os"

	"github.com/mcbulazs/tokenworks/internal/auth"
	"github.com/mcbulazs/tokenworks/internal/store"
)

const usage = `usage: tokenworks <command> [args]

commands:
  serve                  run the HTTP server
  token add <machine>    create a machine's token, or replace it (prints it once)
  token list             list machines (the last report time only with DEV=1)
  token revoke <machine> stop a machine's token from working
  replay <file.jsonl>... fake Claude: play scripted hook events (see testdata/scenarios)
  bind <player> <github-user>
                         keep a hero made before sign-in for a GitHub account (its first
                         sign-in gets it); everyone else just signs in with GitHub
  players                list players: GitHub login, public or private hero, computers
  guild <player> [on|off]
                         show or switch whether a player plays the guild instead of the hero;
                         on DELETES the player's hero (class, XP, items, map). Their hook needs
                         the installer's --guild too (docs/plans/guild-p1.md)
  cards [-since DAY] [-db PATH] [-reports FILE]...
                         print encounter cards, kind shares and personality (db read-only;
                         -db only with DEV=1: it lists every player's turns)
  fightlog [-json] [-last N]
                         the anonymous fight log: a summary per kind, place and level band,
                         or the entries as JSON lines (to paste into a balancing session)
  grant [-credits N] [-rp N] [-research a,b]
                         add ₵ and RP to the saved factory, unlock research (server stopped)

environment: ADDR (:8080), DB_PATH (/data/tokenworks.db), TOKEN_PEPPER (required),
  PUBLIC_URL (the server's address: installers, GitHub callback), OPERATOR (who
  runs it, on the pages), GITHUB_CLIENT_ID and GITHUB_CLIENT_SECRET (sign-in with GitHub; unset = off),
  DEV=1 (debug page, the shelved factory, token list's last report time and cards -db: never
  on a server with players)
`

func main() {
	if len(os.Args) < 2 {
		fail(nil)
	}
	var err error
	switch os.Args[1] {
	case "serve":
		err = serve()
	case "token":
		err = tokenCmd(os.Args[2:])
	case "replay":
		err = replayCmd(os.Args[2:])
	case "bind":
		err = bindCmd(os.Args[2:])
	case "players":
		err = playersCmd(os.Args[2:])
	case "guild":
		err = guildCmd(os.Args[2:])
	case "cards":
		err = cardsCmd(os.Args[2:])
	case "grant":
		err = grantCmd(os.Args[2:])
	case "fightlog":
		err = fightlogCmd(os.Args[2:])
	default:
		fail(nil)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "tokenworks:", err)
		os.Exit(1)
	}
}

// fail prints the usage (and err, if any) and exits with status 2.
func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "tokenworks:", err)
	}
	fmt.Fprint(os.Stderr, usage)
	os.Exit(2)
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// open opens the database and the token hasher from the environment.
func open() (*store.Store, *auth.Hasher, error) {
	h, err := auth.NewHasher(os.Getenv("TOKEN_PEPPER"))
	if err != nil {
		return nil, nil, err
	}
	s, err := store.Open(env("DB_PATH", "/data/tokenworks.db"))
	if err != nil {
		return nil, nil, err
	}
	return s, h, nil
}
