package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/mcbulazs/tokenworks/internal/auth"
	"github.com/mcbulazs/tokenworks/internal/server"
	"github.com/mcbulazs/tokenworks/internal/store"
)

// playerName leaves room for "-<n>" in a machine name (32).
var playerName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,23}$`)

func inviteCmd(args []string) error {
	fs := flag.NewFlagSet("invite", flag.ExitOnError)
	days := fs.Int("days", 7, "days the code works")
	url := fs.String("url", env("PUBLIC_URL", ""), "the server's public address, for the printed commands")
	fs.Parse(args)
	if fs.NArg() != 1 || *days < 1 {
		fail(errors.New("invite: give one player name"))
	}
	name := fs.Arg(0)
	if !playerName.MatchString(name) {
		return fmt.Errorf("player name %q: use lowercase letters, digits and dashes (max 24)", name)
	}
	st, h, err := open()
	if err != nil {
		return err
	}
	defer st.Close()
	now := time.Now().UTC()
	code := auth.NewSecret(server.InvitePrefix, 16)
	created, err := st.AddInvite(context.Background(), name, h.Hash(code), now, now.AddDate(0, 0, *days))
	if err != nil {
		return err
	}
	if created {
		fmt.Fprintf(os.Stderr, "new player %q\n", name)
	}
	base := strings.TrimRight(*url, "/")
	if base == "" {
		base = "https://YOUR-SERVER"
	}
	fmt.Printf("invite code for %s (one computer, %d days): %s\n\n", name, *days, code)
	fmt.Printf("Linux / macOS (needs jq and curl):\n  curl -fsSL %s/install.sh | bash -s -- %s\n\n", base, code)
	fmt.Printf("Windows (PowerShell):\n  & ([scriptblock]::Create((irm %s/install.ps1))) %s\n", base, code)
	return nil
}

func linkCmd(args []string) error {
	if len(args) != 1 {
		fail(errors.New("link: give one player name"))
	}
	st, h, err := open()
	if err != nil {
		return err
	}
	defer st.Close()
	link := auth.NewSecret("pl_", 32) // A5.6 removes this command
	if err := st.SetPlayerLink(context.Background(), args[0], h.Hash(link)); errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no player %q", args[0])
	} else if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "the old link no longer works; send this one privately:")
	fmt.Printf("%s/p/%s\n", strings.TrimRight(env("PUBLIC_URL", "https://YOUR-SERVER"), "/"), link)
	return nil
}

// playersCmd lists players and machines: names and dates only, never their turns.
func playersCmd(args []string) error {
	if len(args) != 0 {
		fail(errors.New("players takes no arguments"))
	}
	st, _, err := open()
	if err != nil {
		return err
	}
	defer st.Close()
	ctx := context.Background()
	ps, err := st.Players(ctx)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PLAYER\tJOINED\tMACHINES")
	for _, p := range ps {
		ms, err := st.PlayerMachines(ctx, p.ID)
		if err != nil {
			return err
		}
		var names []string
		for _, m := range ms {
			n := m.Name
			if m.Revoked {
				n += " (revoked)"
			}
			names = append(names, n)
		}
		joined := "not yet"
		if p.HasLink {
			joined = p.CreatedAt.Format(time.DateOnly)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", p.Name, joined, strings.Join(names, ", "))
	}
	return w.Flush()
}
