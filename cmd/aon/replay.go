package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/mcbulazs/agents-of-nullhaven/internal/replay"
)

func replayCmd(args []string) error {
	fs := flag.NewFlagSet("replay", flag.ExitOnError)
	url := fs.String("url", env("TW_URL", "http://localhost:8080"), "server URL")
	machine := fs.String("machine", env("TW_MACHINE", "laptop"), "machine name of the token")
	speed := fs.Float64("speed", 1, "playback speed (0 = as fast as possible)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: aon replay [flags] <scenario.jsonl>...\n\nThe token comes from TW_TOKEN.")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	token := os.Getenv("TW_TOKEN")
	if fs.NArg() == 0 || token == "" {
		fs.Usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for _, path := range fs.Args() {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		steps, err := replay.Parse(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		fmt.Printf("== %s (%d events)\n", path, len(steps))
		res, err := replay.Run(ctx, replay.Config{URL: *url, Token: token, Machine: *machine, Speed: *speed, Log: os.Stdout}, steps)
		if err != nil {
			return err
		}
		fmt.Printf("statuses %v, duplicates %d\n", res.Status, res.Duplicates)
	}
	return nil
}
