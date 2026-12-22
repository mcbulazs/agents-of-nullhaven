package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

// playersCmd lists players: name, GitHub login, guild on or off, creation date and the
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
	fmt.Fprintln(w, "PLAYER\tGITHUB\tGUILD\tCREATED\tCOMPUTERS")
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
		on, err := st.GuildOn(ctx, p.ID)
		if err != nil {
			return err
		}
		vis := "off"
		if on {
			vis = "on"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\n", p.Name, gh, vis, p.CreatedAt.Format(time.DateOnly), len(ms))
	}
	return w.Flush()
}
