// Package server wires the HTTP routes.
package server

import "net/http"

// Server holds the dependencies of the HTTP handlers.
type Server struct {
	mux *http.ServeMux
}

// New builds a Server with all routes registered.
func New() *Server {
	s := &Server{mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }
