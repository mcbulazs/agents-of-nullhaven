package server

import (
	"net/http"
	"os"
	"path"
	"strings"
)

// Proto serves the battle prototype (proto/battle, throwaway) from dir at /proto/, never
// cached (it changes while it is tuned), without its dev files.
func (s *Server) Proto(dir string) {
	files := http.StripPrefix("/proto", http.FileServer(http.Dir(dir)))
	s.ProtoURL = "/proto/"
	s.mux.HandleFunc("GET /proto/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") && r.URL.Path != "/proto/" {
			http.NotFound(w, r) // no folder listings
			return
		}
		name := path.Base(path.Clean(r.URL.Path))
		if strings.HasPrefix(name, ".") || name == "check.js" || name == "package.json" ||
			strings.HasSuffix(name, ".md") || strings.HasSuffix(name, ".py") || strings.Contains(r.URL.Path, "/tools/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
	s.mux.HandleFunc("GET /proto", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/proto/", http.StatusMovedPermanently)
	})
}

// ProtoDir is the prototype's folder in the image, if there is one.
func ProtoDir() string {
	dir := os.Getenv("PROTO_DIR")
	if dir == "" {
		dir = "/proto"
	}
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		return dir
	}
	return ""
}
