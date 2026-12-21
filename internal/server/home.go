package server

import (
	"html/template"
	"net/http"
)

const cspHeader = "default-src 'none'; style-src 'unsafe-inline'; img-src 'self' data:; font-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

var homeTmpl = template.Must(template.New("home.html").Funcs(heroFuncs).ParseFS(templates, "templates/home.html", "templates/style.css.html"))

// getHome is the public front page of a game server (not a dev server): what the game is,
// what it knows about players, and who runs it. Anything else is a 404.
func (s *Server) getHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := s.signedIn(w, r); ok {
		http.Redirect(w, r, "/hero", http.StatusSeeOther)
		return
	}
	// Public heroes by name; nothing else about them.
	ps, err := s.store.PublicPlayers(r.Context())
	if err != nil {
		s.internal(w, err)
		return
	}
	pg := struct {
		Operator string
		Heroes   []string
	}{Operator: s.Operator}
	for _, p := range ps {
		pg.Heroes = append(pg.Heroes, p.Name)
	}
	s.html(w, homeTmpl, pg)
}

// html renders a page with the headers every game page gets.
func (s *Server) html(w http.ResponseWriter, t *template.Template, data any) {
	s.htmlCSP(w, t, data, cspHeader)
}

// htmlCSP is html with another Content-Security-Policy (the fight page runs scripts).
func (s *Server) htmlCSP(w http.ResponseWriter, t *template.Template, data any, csp string) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", csp)
	if err := t.Execute(w, data); err != nil {
		s.internal(w, err)
	}
}
