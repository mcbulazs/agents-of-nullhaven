package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"text/tabwriter"
)

// logEntry is the part of a fight log entry the summary reads (the page sends more: items,
// passives, each room, the picks; -json prints all of it).
type logEntry struct {
	Kind     string          `json:"kind"`
	Twist    string          `json:"twist"`
	Place    string          `json:"place"` // v 2: the place's type; before the map top, below or gate
	Cond     string          `json:"cond"`
	Cls      string          `json:"cls"`
	Level    int             `json:"level"`
	Win      bool            `json:"win"`
	HPEnd    float64         `json:"hpEnd"`
	T        float64         `json:"t"`
	Resolved json.RawMessage `json:"resolved"`
}

// fightlogCmd prints the anonymous fight log: a summary per kind, place and level band, or
// every entry as JSON lines (-json, -last N) to paste into a balancing session.
func fightlogCmd(args []string) error {
	fs := flag.NewFlagSet("fightlog", flag.ExitOnError)
	raw := fs.Bool("json", false, "print the entries as JSON lines instead of the summary")
	last := fs.Int("last", 0, "only the last N entries (0 = all)")
	fs.Parse(args)
	st, _, err := open()
	if err != nil {
		return err
	}
	defer st.Close()
	entries, err := st.FightLog(context.Background())
	if err != nil {
		return err
	}
	if *last > 0 && len(entries) > *last {
		entries = entries[len(entries)-*last:]
	}
	if *raw {
		for _, e := range entries {
			fmt.Println(e)
		}
		return nil
	}
	return summarize(os.Stdout, entries)
}

func band(level int) string {
	switch {
	case level <= 2:
		return "L1-2"
	case level <= 4:
		return "L3-4"
	case level <= 8:
		return "L5-8"
	case level <= 14:
		return "L9-14"
	}
	return "L15+"
}

// summarize prints fights, win rate, HP left on a win, Resolve use and run time per group.
func summarize(w io.Writer, entries []string) error {
	type acc struct {
		n, wins, resolved int
		hp, t             float64
	}
	groups := map[string]*acc{}
	for _, s := range entries {
		var e logEntry
		if json.Unmarshal([]byte(s), &e) != nil {
			continue
		}
		kind := e.Kind
		if e.Twist != "" {
			kind += "+" + e.Twist
		}
		if e.Cond != "" {
			e.Place += " " + e.Cond
		}
		for _, key := range []string{"all\t\t", kind + "\t" + e.Place + "\t" + band(e.Level), "class " + e.Cls + "\t\t"} {
			a := groups[key]
			if a == nil {
				a = &acc{}
				groups[key] = a
			}
			a.n++
			a.t += e.T
			if e.Win {
				a.wins++
				a.hp += e.HPEnd
			}
			if len(e.Resolved) > 0 && string(e.Resolved) != "null" {
				a.resolved++
			}
		}
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "KIND\tPLACE\tLEVELS\tFIGHTS\tWON\tHP LEFT (WINS)\tRESOLVED\tAVG RUN")
	for _, k := range keys {
		a := groups[k]
		hp := "-"
		if a.wins > 0 {
			hp = fmt.Sprintf("%.0f%%", 100*a.hp/float64(a.wins))
		}
		fmt.Fprintf(tw, "%s\t%d\t%.0f%%\t%s\t%.0f%%\t%.0fs\n", k, a.n, 100*float64(a.wins)/float64(a.n), hp,
			100*float64(a.resolved)/float64(a.n), a.t/float64(a.n))
	}
	return tw.Flush()
}
