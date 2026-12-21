package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/mcbulazs/tokenworks/internal/store"
)

// playerName leaves room for "-<n>" in a machine name (32).
var playerName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,23}$`)

// githubLogin is GitHub's rule for user names, loosely.
var githubLogin = regexp.MustCompile(`^[A-Za-z0-9-]{1,39}$`)

// bindCmd keeps a hero made before sign-in existed for a GitHub account: that account's first
// sign-in gets this hero instead of a new one. Everyone else just signs in.
func bindCmd(args []string) error {
	if len(args) != 2 {
		fail(errors.New("bind: give a player name and a GitHub user name"))
	}
	name, login := args[0], strings.TrimPrefix(args[1], "@")
	if !playerName.MatchString(name) {
		return fmt.Errorf("player name %q: use lowercase letters, digits and dashes (max 24)", name)
	}
	if !githubLogin.MatchString(login) {
		return fmt.Errorf("GitHub user name %q doesn't look right", login)
	}
	st, _, err := open()
	if err != nil {
		return err
	}
	defer st.Close()
	switch err := st.ReserveForGitHub(context.Background(), name, login); {
	case errors.Is(err, store.ErrNotFound):
		return fmt.Errorf("no player %q", name)
	case errors.Is(err, store.ErrAlreadyBound):
		return fmt.Errorf("%s already has a GitHub account", name)
	case err != nil:
		return err
	}
	fmt.Printf("%s is kept for @%s: their first GitHub sign-in gets this hero.\n", name, login)
	return nil
}

// playersCmd lists players: name, GitHub login, public or private, creation date and the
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
	fmt.Fprintln(w, "PLAYER\tGITHUB\tHERO\tCREATED\tCOMPUTERS")
	for _, p := range ps {
		ms, err := st.PlayerMachines(ctx, p.ID)
		if err != nil {
			return err
		}
		gh := "not signed in yet"
		if p.GitHubID == 0 && p.GitHubLogin != "" {
			gh = "kept for @" + p.GitHubLogin
		} else if p.GitHubLogin != "" {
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
