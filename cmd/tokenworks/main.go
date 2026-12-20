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
  token list             list machines
  token revoke <machine> stop a machine's token from working
  replay <file.jsonl>... fake Claude: play scripted hook events (see testdata/scenarios)
  invite [-days N] <player>
                         make a one-time install code for a player (new or not) and print
                         the install commands; each code joins one computer
  link <player>          give a player a new page link (the old one stops working); for a
                         player who hasn't joined yet, their install then prints no link
  players                list players and their machines
  cards [-since DAY] [-db PATH] [-reports FILE]...
                         print encounter cards, kind shares and personality (db read-only)
  grant [-credits N] [-rp N] [-research a,b]
                         add ₵ and RP to the saved factory, unlock research (server stopped)

environment: ADDR (:8080), DB_PATH (/data/tokenworks.db), TOKEN_PEPPER (required),
  PUBLIC_URL (address in installers and page links), OPERATOR (who runs it, on the pages),
  DEV=1 (debug page and the shelved factory: never on a server with players)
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
	case "invite":
		err = inviteCmd(os.Args[2:])
	case "link":
		err = linkCmd(os.Args[2:])
	case "players":
		err = playersCmd(os.Args[2:])
	case "cards":
		err = cardsCmd(os.Args[2:])
	case "grant":
		err = grantCmd(os.Args[2:])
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
