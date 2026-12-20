package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/mcbulazs/tokenworks/internal/encounter"
	"github.com/mcbulazs/tokenworks/internal/store"
	"github.com/mcbulazs/tokenworks/internal/turns"
)

// files is a repeatable flag.
type files []string

func (f *files) String() string     { return strings.Join(*f, ",") }
func (f *files) Set(v string) error { *f = append(*f, v); return nil }

func cardsCmd(args []string) error {
	fs := flag.NewFlagSet("cards", flag.ExitOnError)
	since := fs.String("since", "", "print cards of turns that ended on or after this day (YYYY-MM-DD); earlier turns still make the hero's normal")
	// No default: this is the operator's look at their own turns, on a copy of the dev db.
	// It lists every connection's turns, so it must never run on a server with players
	// (game-loop.md 7: nobody sees how much or when a colleague works).
	db := fs.String("db", "", "database, opened read-only (use a copy); empty: none")
	tz := fs.String("tz", "Europe/Budapest", "time zone for days and weeks")
	var dumps files
	fs.Var(&dumps, "reports", "work reports, one JSON a line (tw-hook --dump); repeatable")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: tokenworks cards [flags]\n\nPrints every encounter card with its reason, the kinds' share per week, and the hero's personality.")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	if *db != "" && os.Getenv("DEV") != "1" {
		return errors.New("cards: -db only with DEV=1 (the operator's own dev data): it lists every player's turns, never run it on a server with players")
	}
	loc, err := time.LoadLocation(*tz)
	if err != nil {
		return err
	}
	from := time.Time{}
	if *since != "" {
		if from, err = time.ParseInLocation("2006-01-02", *since, loc); err != nil {
			return fmt.Errorf("-since: %w", err)
		}
	}
	all, err := loadTurns(*db, dumps)
	if err != nil {
		return err
	}
	if *db == "" && len(dumps) == 0 {
		fs.Usage()
		os.Exit(2)
	}
	if len(all) == 0 {
		return fmt.Errorf("no turns found")
	}
	printCards(os.Stdout, all, from, loc)
	return nil
}

// loadTurns reads reports and the event log from the db (read-only) and reports from dumps.
func loadTurns(db string, dumps []string) ([]encounter.Turn, error) {
	var reports []store.Report
	var events []encounter.Turn
	if db != "" {
		s, err := store.OpenReadOnly(db)
		if err != nil {
			return nil, err
		}
		defer s.Close()
		ctx := context.Background()
		if reports, err = s.Reports(ctx, 0, time.Time{}); err != nil {
			return nil, err
		}
		evs, err := s.EventsSince(ctx, time.Time{})
		if err != nil {
			return nil, err
		}
		events = turns.FromEvents(evs)
	}
	for _, path := range dumps {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		rs, err := turns.ReadDump(f)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		reports = append(reports, rs...)
	}
	return turns.Merge(reports, events), nil
}

// heroRun is one hero's cards and the daily trail of its personality.
type heroRun struct {
	name  string
	cards []encounter.Card
	trail []dayPos // end of each day that had turns, from the first printed day
	now   encounter.Position
	turns int // all turns read, history included
}

type dayPos struct {
	day time.Time // local midnight
	pos encounter.Position
}

func runHeroes(all []encounter.Turn, from time.Time, loc *time.Location) []*heroRun {
	byHero := map[string]*heroRun{}
	heroes := map[string]*encounter.Hero{}
	var order []string
	lastDay := map[string]time.Time{}
	for _, t := range all {
		r, ok := byHero[t.Hero]
		if !ok {
			r = &heroRun{name: t.Hero}
			byHero[t.Hero], heroes[t.Hero] = r, encounter.NewHero(encounter.ClaudeCode)
			order = append(order, t.Hero)
		}
		h := heroes[t.Hero]
		day := midnight(t.End, loc)
		// Record the day that just ended before this turn changes the hero.
		if d, ok := lastDay[t.Hero]; ok && !d.Equal(day) && !d.Before(midnight(from, loc)) {
			r.trail = append(r.trail, dayPos{d, h.Position(d.AddDate(0, 0, 1))})
		}
		lastDay[t.Hero] = day
		c := h.Next(t)
		r.turns++
		if !t.End.Before(from) {
			r.cards = append(r.cards, c)
		}
	}
	var out []*heroRun
	for _, name := range order {
		r := byHero[name]
		if d := lastDay[name]; !d.Before(midnight(from, loc)) {
			r.trail = append(r.trail, dayPos{d, heroes[name].Position(d.AddDate(0, 0, 1))})
		}
		if n := len(r.trail); n > 0 {
			r.now = r.trail[n-1].pos
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b *heroRun) int { return strings.Compare(a.name, b.name) })
	return out
}

func midnight(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

func printCards(w io.Writer, all []encounter.Turn, from time.Time, loc *time.Location) {
	for _, r := range runHeroes(all, from, loc) {
		fmt.Fprintf(w, "######## %s: %d cards (%d turns read, history included)\n", r.name, len(r.cards), r.turns)
		printCardList(w, r, loc)
		printShares(w, r, loc)
		printPersonality(w, r)
		fmt.Fprintln(w)
	}
}

func printCardList(w io.Writer, r *heroRun, loc *time.Location) {
	var day time.Time
	for _, c := range r.cards {
		t := c.Turn
		if d := midnight(t.End, loc); !d.Equal(day) {
			day = d
			fmt.Fprintf(w, "\n== %s\n", d.Format("2006-01-02 Mon"))
		}
		src := ""
		if t.ID == "" {
			src = " (from events)"
		}
		fmt.Fprintf(w, "%s %3s calls %4s  %s%s\n", t.End.In(loc).Format("15:04"), num(t.Calls()),
			dur(t.End.Sub(t.Start)), c.Reason, src)
	}
}

func num(x float64) string {
	if x == math.Trunc(x) {
		return fmt.Sprintf("%d", int(x))
	}
	return fmt.Sprintf("%.1f", x)
}

func dur(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%.1fh", d.Hours())
}

// share check (game-loop.md 3.1): over a week, each kind 15–35% of cards.
const shareLow, shareHigh = 0.15, 0.35

func printShares(w io.Writer, r *heroRun, loc *time.Location) {
	type row struct {
		label string
		n     [encounter.NumKinds]int
		total int
		twist int
		var_  int
	}
	var rows []*row
	weeks := map[time.Time]*row{}
	all := &row{label: "all"}
	for _, c := range r.cards {
		d := midnight(c.Turn.End, loc)
		wk := d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7)) // Monday
		x, ok := weeks[wk]
		if !ok {
			x = &row{label: "week of " + wk.Format("01-02")}
			weeks[wk] = x
			rows = append(rows, x)
		}
		for _, y := range []*row{x, all} {
			y.n[c.Kind]++
			y.total++
			if c.Twist != encounter.None {
				y.twist++
			}
			if c.Variety {
				y.var_++
			}
		}
	}
	if len(rows) > 1 {
		rows = append(rows, all)
	}
	fmt.Fprintf(w, "\n== kinds per week (check: each %d–%d%%)\n", int(shareLow*100), int(shareHigh*100))
	fmt.Fprintf(w, "%-14s %5s", "", "cards")
	for k := range encounter.NumKinds {
		fmt.Fprintf(w, " %8s", k)
	}
	fmt.Fprintf(w, " %6s %7s  check\n", "twist", "variety")
	for _, x := range rows {
		fmt.Fprintf(w, "%-14s %5d", x.label, x.total)
		var off []string
		for k := range encounter.NumKinds {
			s := float64(x.n[k]) / float64(x.total)
			fmt.Fprintf(w, " %7.0f%%", s*100)
			if s < shareLow || s > shareHigh {
				off = append(off, k.String())
			}
		}
		check := "ok"
		if len(off) > 0 {
			check = "OFF: " + strings.Join(off, ", ")
		}
		fmt.Fprintf(w, " %5.0f%% %6.0f%%  %s\n", 100*float64(x.twist)/float64(x.total),
			100*float64(x.var_)/float64(x.total), check)
	}
}

func printPersonality(w io.Writer, r *heroRun) {
	fmt.Fprintf(w, "\n== personality: %s (x %+.2f patient↔direct, y %+.2f deliberate↔quick)\n", r.now.Name(), r.now.X, r.now.Y)
	fmt.Fprintf(w, "   %s\n", strings.Join(r.now.Tendencies(), ", "))
	if n := len(r.trail); n >= 2 {
		// The last day at least a week back (days without turns have no trail point).
		weekAgo := r.trail[n-1].day.AddDate(0, 0, -7)
		i := 0
		for j, d := range r.trail {
			if !d.day.After(weekAgo) {
				i = j
			}
		}
		label := "this week"
		if r.trail[i].day.After(weekAgo) {
			label = "since " + r.trail[i].day.Format("01-02")
		}
		fmt.Fprintf(w, "   %s: %s\n", label, encounter.Drift(r.trail[i].pos, r.now))
	}
	fmt.Fprintln(w)
	for _, line := range chart(r.trail) {
		fmt.Fprintln(w, "   "+line)
	}
	fmt.Fprint(w, "   trail:")
	for i, d := range r.trail {
		fmt.Fprintf(w, " %c=%s", mark(i, len(r.trail)), d.day.Format("01-02"))
	}
	fmt.Fprintln(w)
}

// mark is a day's letter on the chart; the last day is @.
func mark(i, n int) rune {
	if i == n-1 {
		return '@'
	}
	return rune('a' + i%26)
}

// chart draws the two axes: patient (left) to direct (right), deliberate (top) to quick
// (bottom), with the corners named and the daily trail.
func chart(trail []dayPos) []string {
	const wd, ht = 41, 15
	g := make([][]rune, ht)
	for y := range g {
		g[y] = []rune(strings.Repeat(" ", wd))
		g[y][wd/2] = '│'
	}
	for x := range wd {
		g[ht/2][x] = '─'
	}
	g[ht/2][wd/2] = '┼'
	label := func(y, x int, s string) { copy(g[y][x:], []rune(s)) }
	label(0, 0, "Tactician")
	label(0, wd-7, "Brawler")
	label(ht-1, 0, "Scout")
	label(ht-1, wd-8, "Reckless")
	for i, d := range trail {
		x := int(math.Round((d.pos.X + 1) / 2 * float64(wd-1)))
		y := int(math.Round((d.pos.Y + 1) / 2 * float64(ht-1)))
		g[y][x] = mark(i, len(trail))
	}
	out := []string{"           deliberate", "┌" + strings.Repeat("─", wd) + "┐"}
	for _, row := range g {
		out = append(out, "│"+string(row)+"│")
	}
	out = append(out, "└"+strings.Repeat("─", wd)+"┘", "patient              quick               direct")
	return out
}
