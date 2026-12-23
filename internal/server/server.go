// Package server wires the HTTP routes.
package server

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/ghauth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
	"github.com/mcbulazs/agents-of-nullhaven/internal/web"
)

// Server holds the dependencies of the HTTP handlers.
type Server struct {
	mux    *http.ServeMux
	store  *store.Store
	hasher *auth.Hasher
	now    func() time.Time

	// OnEvent, if set, is called after an event is stored (the factory runner's Wake).
	OnEvent func()
	// Factory, if set, adds the factory to the debug page.
	Factory FactoryViewer
	// Live, if set, serves the factory's WebSocket at GET /ws (live.Hub).
	Live http.Handler
	// Dev turns on what only the operator's own dev server may serve: /debug (every
	// machine's turns), the old /api/events and the shelved factory UI. Off on a server with
	// players (game-loop.md 7: nobody sees how much or when a colleague works).
	Dev bool
	// DebugPlayers names the players who get the guild's debug panel (reset, made-up Claude
	// turns), on their own guild only. On a dev server everyone has it.
	DebugPlayers []string
	// DebugFixed leaves the levels and the reset out of the panel, for trying out a prepared guild.
	DebugFixed bool
	// PublicURL is the address players reach the server at (installers and sign-in links);
	// empty: the request's host.
	PublicURL string
	// Operator names who runs the server, on the public pages.
	Operator string
	// GitHub, if set and configured, is the sign-in; without it /login answers 503.
	GitHub                *ghauth.Client
	joins, signins, pages *rate.Limiter // routes without a token, all clients together

	guildHub guildHub

	mu       sync.Mutex
	limiters map[int64]*rate.Limiter // per machine id
}

// New builds a Server with all routes registered. now may be nil (time.Now).
func New(st *store.Store, h *auth.Hasher, now func() time.Time) *Server {
	if now == nil {
		now = time.Now
	}
	s := &Server{mux: http.NewServeMux(), store: st, hasher: h, now: now, limiters: map[int64]*rate.Limiter{},
		joins: rate.NewLimiter(2, 10), signins: rate.NewLimiter(5, 30), pages: rate.NewLimiter(20, 60)}
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	s.mux.HandleFunc("POST /api/join", s.postJoin)
	s.mux.HandleFunc("POST /api/guild/event", s.postGuildEvent)
	s.mux.HandleFunc("GET /guild/state", s.getGuildState)
	s.mux.HandleFunc("GET /guild/stream", s.getGuildStream)
	s.mux.HandleFunc("GET /guild", s.guildPageOf(guildTmpl, "guild"))
	s.mux.HandleFunc("GET /guild/town", s.guildPageOf(townTmpl, "town"))
	s.mux.Handle("GET /guild/buildings", http.RedirectHandler("/guild/town", http.StatusMovedPermanently)) // its name until 2026-12-22
	s.mux.HandleFunc("POST /guild/trees", s.postGuildTrees)
	s.mux.HandleFunc("POST /guild/town", s.postGuildTown)
	s.mux.HandleFunc("GET /guild/v/", serveGuildFiles())
	s.mux.HandleFunc("POST /guild/target", s.postGuildTarget)
	s.mux.HandleFunc("POST /guild/order", s.postGuildOrder)
	s.mux.HandleFunc("POST /guild/debug/reset", s.postGuildDebugReset)
	s.mux.HandleFunc("POST /guild/debug/event", s.postGuildDebugEvent)
	s.mux.HandleFunc("POST /guild/debug/levels", s.postGuildDebugLevels)
	for _, name := range []string{"install.sh", "install.ps1"} {
		s.mux.HandleFunc("GET /"+name, s.getScript(name))
	}
	for _, name := range []string{"tw-hook.sh", "tw-hook.ps1"} {
		s.mux.HandleFunc("GET /hook/"+name, s.getScript(name))
	}
	s.mux.HandleFunc("GET /login", s.getLogin)
	s.mux.HandleFunc("GET /auth/github/callback", s.getCallback)
	s.mux.HandleFunc("POST /logout", s.postLogout)
	s.mux.HandleFunc("GET /account", s.getAccount)
	s.mux.HandleFunc("POST /account/machines/new", s.postNewMachine)
	s.mux.HandleFunc("POST /account/machines/{id}/remove", s.postRemoveMachine)
	s.mux.HandleFunc("POST /account/leave", s.postLeave)
	// the hero game's old addresses (gone, docs/plans/hero-removal.md) lead to the guild or the account
	s.mux.HandleFunc("GET /hero", s.getOld)
	s.mux.HandleFunc("GET /hero/", s.getOld)
	s.mux.HandleFunc("GET /ui/v/", serveUI())
	s.mux.HandleFunc("POST /api/events", s.dev(s.postEvent))
	s.mux.HandleFunc("GET /debug", s.dev(s.getDebug))
	s.mux.HandleFunc("GET /ws", s.dev(func(w http.ResponseWriter, r *http.Request) {
		if s.Live == nil {
			http.NotFound(w, r)
			return
		}
		s.Live.ServeHTTP(w, r)
	}))
	// The React app and its SPA fallback; the routes above take precedence.
	app := web.Handler()
	s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if s.Dev {
			app.ServeHTTP(w, r)
			return
		}
		s.getHome(w, r)
	})
	return s
}

// dev serves h only on a dev server.
func (s *Server) dev(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.Dev {
			http.NotFound(w, r)
			return
		}
		h(w, r)
	}
}

// allowJoin, allowSignin and allowPage apply the shared limits of the routes that need no
// token (a flood of junk joins doesn't lock players out of signing in or their pages).
func (s *Server) allowJoin() bool   { return s.joins.AllowN(s.now(), 1) }
func (s *Server) allowSignin() bool { return s.signins.AllowN(s.now(), 1) }
func (s *Server) allowPage() bool   { return s.pages.AllowN(s.now(), 1) }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

// allow applies the per-machine rate limit: 20 events/s, bursts of 60.
func (s *Server) allow(machineID int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.limiters[machineID]
	if !ok {
		l = rate.NewLimiter(20, 60)
		s.limiters[machineID] = l
	}
	return l.AllowN(s.now(), 1)
}
