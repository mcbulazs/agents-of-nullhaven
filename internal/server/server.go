// Package server wires the HTTP routes.
package server

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/mcbulazs/tokenworks/internal/auth"
	"github.com/mcbulazs/tokenworks/internal/store"
	"github.com/mcbulazs/tokenworks/internal/web"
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

	mu       sync.Mutex
	limiters map[int64]*rate.Limiter // per machine id
}

// New builds a Server with all routes registered. now may be nil (time.Now).
func New(st *store.Store, h *auth.Hasher, now func() time.Time) *Server {
	if now == nil {
		now = time.Now
	}
	s := &Server{mux: http.NewServeMux(), store: st, hasher: h, now: now, limiters: map[int64]*rate.Limiter{}}
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	s.mux.HandleFunc("POST /api/events", s.postEvent)
	s.mux.HandleFunc("POST /api/reports", s.postReport)
	s.mux.HandleFunc("GET /debug", s.getDebug)
	s.mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		if s.Live == nil {
			http.NotFound(w, r)
			return
		}
		s.Live.ServeHTTP(w, r)
	})
	// The React app and its SPA fallback; the routes above take precedence.
	s.mux.Handle("/", web.Handler())
	return s
}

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
