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
	days := fs.Int("days", 7, "days the link works")
	url := fs.String("url", env("PUBLIC_URL", ""), "the server's public address, for the printed link")
	fs.Parse(args)
	if fs.NArg() != 1 || *days < 1 {
		fail(errors.New("invite: give one player name"))
	}
	name := fs.Arg(0)
	if !playerName.MatchString(name) {
		return fmt.Errorf("player name %q: use lowercase letters, digits and dashes (max 24)", name)
	}
	base := strings.TrimRight(*url, "/")
	if base == "" {
		return errors.New("invite: no server address: set PUBLIC_URL or pass -url https://your-server")
	}
	st, h, err := open()
	if err != nil {
		return err
	}
	defer st.Close()
	now := time.Now().UTC()
	code := auth.NewSecret(server.InvitePrefix, 16)
	created, err := st.AddInvite(context.Background(), name, h.Hash(code), now, now.AddDate(0, 0, *days))
	if errors.Is(err, store.ErrAlreadyBound) {
		return fmt.Errorf("%s already has a GitHub account bound", name)
	}
	if err != nil {
		return err
	}
	if created {
		fmt.Fprintf(os.Stderr, "new player %q\n", name)
	}
	fmt.Printf("%s/invite/%s\n", base, code)
	fmt.Printf("Open it in a browser and sign in with GitHub; it works once, for %d days.\n", *days)
	return nil
}

// playersCmd lists players: name, GitHub login, public or private, first invite date and the
// number of computers. Never report counts or times: that would show how much or when
// someone works (game-loop.md 7).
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
	fmt.Fprintln(w, "PLAYER\tGITHUB\tHERO\tINVITED\tCOMPUTERS")
	for _, p := range ps {
		ms, err := st.PlayerMachines(ctx, p.ID)
		if err != nil {
			return err
		}
		gh := "not signed up yet"
		if p.GitHubLogin != "" {
			gh = "@" + p.GitHubLogin
		}
		vis := "private"
		if p.Public {
			vis = "public"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\n", p.Name, gh, vis, p.CreatedAt.Format(time.DateOnly), len(ms))
	}
	return w.Flush()
}
