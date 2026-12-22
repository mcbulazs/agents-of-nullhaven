package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"text/tabwriter"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// MachineName is the allowed shape of a machine name (also checked on ingest).
var machineName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

func tokenCmd(args []string) error {
	if len(args) == 0 {
		fail(errors.New("token: missing subcommand"))
	}
	st, h, err := open()
	if err != nil {
		return err
	}
	defer st.Close()
	ctx := context.Background()
	now := time.Now()

	switch {
	case args[0] == "add" && len(args) == 2:
		name := args[1]
		if !machineName.MatchString(name) {
			return fmt.Errorf("machine name %q: use lowercase letters, digits and dashes (max 32)", name)
		}
		tok := auth.NewToken()
		existed, err := st.PutMachine(ctx, name, h.Hash(tok), now)
		if err != nil {
			return err
		}
		if existed {
			fmt.Fprintf(os.Stderr, "replaced the token of %q; its old token no longer works\n", name)
		}
		fmt.Println(tok)
		return nil
	case args[0] == "revoke" && len(args) == 2:
		err := st.RevokeMachine(ctx, args[1], now)
		if errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("no active machine %q", args[1])
		}
		return err
	case args[0] == "list" && len(args) == 1:
		ms, err := st.Machines(ctx)
		if err != nil {
			return err
		}
		return listMachines(os.Stdout, ms, os.Getenv("DEV") == "1")
	}
	fail(fmt.Errorf("token: bad arguments %q", args))
	return nil
}

// listMachines prints the machines. The last report time only on a dev server (DEV=1): on
// a server with players it would tell the operator when each colleague last worked
// (game-loop.md 7).
func listMachines(out io.Writer, ms []store.Machine, dev bool) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if dev {
		fmt.Fprintln(w, "MACHINE\tCREATED\tLAST SEEN\tSTATUS")
	} else {
		fmt.Fprintln(w, "MACHINE\tCREATED\tSTATUS")
	}
	for _, m := range ms {
		seen, status := "never", "active"
		if !m.LastSeen.IsZero() {
			seen = m.LastSeen.Format(time.DateTime)
		}
		if m.Revoked {
			status = "revoked"
		}
		if dev {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", m.Name, m.CreatedAt.Format(time.DateTime), seen, status)
		} else {
			fmt.Fprintf(w, "%s\t%s\t%s\n", m.Name, m.CreatedAt.Format(time.DateTime), status)
		}
	}
	return w.Flush()
}
