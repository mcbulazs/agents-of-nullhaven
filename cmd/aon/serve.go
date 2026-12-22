package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/factory"
	"github.com/mcbulazs/agents-of-nullhaven/internal/ghauth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/intake"
	"github.com/mcbulazs/agents-of-nullhaven/internal/live"
	"github.com/mcbulazs/agents-of-nullhaven/internal/server"
)

func serve() error {
	st, h, err := open()
	if err != nil {
		return err
	}
	defer st.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go (&intake.Sweeper{Store: st, Now: time.Now}).Run(ctx)

	handler := server.New(st, h, nil)
	handler.PublicURL = os.Getenv("PUBLIC_URL")
	handler.Operator = os.Getenv("OPERATOR")
	// DEBUG_PLAYERS=name,name: who gets the guild's debug panel, on their own guild
	handler.DebugPlayers = strings.FieldsFunc(os.Getenv("DEBUG_PLAYERS"), func(r rune) bool { return r == ',' || r == ' ' })
	if id, secret := os.Getenv("GITHUB_CLIENT_ID"), os.Getenv("GITHUB_CLIENT_SECRET"); id != "" && secret != "" {
		handler.GitHub = &ghauth.Client{ClientID: id, ClientSecret: secret}
	}
	signin := "off"
	if handler.GitHub != nil {
		signin = "github"
		if handler.PublicURL == "" {
			slog.Warn("PUBLIC_URL is not set: the GitHub callback address follows the request host; set PUBLIC_URL")
		}
	}
	slog.Info("sign-in", "signin", signin)
	// DEV=1: the operator's own dev server, with the debug page and the shelved factory.
	// Never on a server with players: /debug lists every machine's turns.
	if os.Getenv("DEV") == "1" {
		handler.Dev = true
		run, err := factory.New(ctx, st, nil)
		if err != nil {
			return err
		}
		runDone := make(chan struct{})
		go func() { run.Run(ctx); close(runDone) }()
		defer func() { stop(); <-runDone }() // the runner saves on shutdown, before the store closes

		hub := live.New(run, st)
		hubDone := make(chan struct{})
		go func() { hub.Run(ctx); close(hubDone) }()
		defer func() { stop(); <-hubDone }()

		handler.OnEvent = run.Wake
		handler.Factory = run
		handler.Live = hub
	}
	srv := &http.Server{
		Addr:              env("ADDR", ":8080"),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	slog.Info("listening", "addr", srv.Addr, "dev", handler.Dev)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
