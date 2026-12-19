// Package web serves the built React app.
//
// Vite builds into internal/web/dist/app, which is git-ignored (only dist/.gitkeep is
// tracked, so the embed pattern always matches and emptyOutDir never touches a tracked
// file). A committed placeholder page in internal/web/placeholder is served when dist/app has
// no index.html, so `go build` and `go test` work in a clean checkout without a web build.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

//go:embed placeholder
var placeholderFS embed.FS

// Files returns the built app, or the placeholder when there is no build.
func Files() fs.FS {
	if sub, err := fs.Sub(distFS, "dist/app"); err == nil {
		if _, err := fs.Stat(sub, "index.html"); err == nil {
			return sub
		}
	}
	sub, _ := fs.Sub(placeholderFS, "placeholder")
	return sub
}

// Handler serves Files(). Existing files are served as they are; a missing path under
// /assets/ or with a file extension is a 404; any other unknown path gets index.html (SPA).
func Handler() http.Handler { return handler(Files()) }

func handler(files fs.FS) http.Handler {
	fileServer := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		// Backend namespaces and the assets directory never fall back to the SPA page:
		// an unknown /api/x must not answer 200 with HTML.
		if name == "assets" || name == "api" || name == "ws" || strings.HasPrefix(name, "api/") || strings.HasPrefix(name, "ws/") {
			http.NotFound(w, r)
			return
		}
		if name != "" {
			if st, err := fs.Stat(files, name); err == nil && !st.IsDir() {
				if strings.HasPrefix(name, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else if name != "index.html" {
					w.Header().Set("Cache-Control", "no-cache")
				}
				if name == "index.html" {
					serveIndex(w, r, files)
					return
				}
				fileServer.ServeHTTP(w, r)
				return
			}
			if strings.HasPrefix(name, "assets/") || path.Ext(name) != "" {
				http.NotFound(w, r)
				return
			}
		}
		serveIndex(w, r, files)
	})
}

func serveIndex(w http.ResponseWriter, r *http.Request, files fs.FS) {
	b, err := fs.ReadFile(files, "index.html")
	if err != nil {
		http.Error(w, "no index.html", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if r.Method == http.MethodGet {
		w.Write(b)
	}
}
