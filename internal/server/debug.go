package server

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/mcbulazs/tokenworks/internal/sim"
	"github.com/mcbulazs/tokenworks/internal/store"
)

//go:embed templates/*.html
var templates embed.FS

var debugTmpl = template.Must(template.New("debug.html").Funcs(template.FuncMap{
	"short": func(id string) string {
		if len(id) > 8 {
			return id[:8]
		}
		return id
	},
	"minutes": func(start, end time.Time) string {
		return fmt.Sprintf("%.1f", end.Sub(start).Minutes())
	},
	"ago": func(now, t time.Time) string {
		d := now.Sub(t).Round(time.Second)
		switch {
		case d < time.Minute:
			return fmt.Sprintf("%ds ago", int(d.Seconds()))
		case d < time.Hour:
			return fmt.Sprintf("%dm ago", int(d.Minutes()))
		default:
			return t.Format("Jan 2 15:04")
		}
	},
}).ParseFS(templates, "templates/debug.html"))

// getDebug lists machines, open intakes, the factory, recent work reports and events.
func (s *Server) getDebug(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	data := struct {
		Now      time.Time
		Machines []store.Machine
		Open     []store.Session
		Events   []store.Event
		Reports  []store.Report
		Factory  *factoryView
	}{Now: s.now().UTC()}
	if s.Factory != nil {
		s.Factory.View(func(w *sim.World, running bool) {
			v := viewFactory(w, running)
			data.Factory = &v
		})
	}
	var err error
	if data.Machines, err = s.store.Machines(ctx); err == nil {
		if data.Open, err = s.store.OpenSessions(ctx); err == nil {
			if data.Events, err = s.store.RecentEvents(ctx, 200); err == nil {
				data.Reports, err = s.store.RecentReports(ctx, 100)
			}
		}
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := debugTmpl.Execute(w, data); err != nil {
		s.internal(w, err)
	}
}
