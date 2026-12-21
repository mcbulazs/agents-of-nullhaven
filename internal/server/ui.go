package server

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
)

// The guild hall's pictures and textures (docs/plans/phase-a.md step 9): portraits, card
// pictures, region banners, wood and parchment, and the two fonts (Cinzel, Alegreya; OFL, see fonts-OFL.txt). Pages ask for them at /ui/v/<version>/<file>,
// so a release changes their URLs (Cloudflare rewrites cache headers, see fight.Version).
//
//go:embed ui
var uiFiles embed.FS

var uiVersion = sync.OnceValue(func() string {
	h := sha256.New()
	err := fs.WalkDir(uiFiles, "ui", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := uiFiles.ReadFile(p)
		h.Write([]byte(p))
		h.Write(b)
		return err
	})
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
})

// uiURL is a picture's address for the templates: {{ui "wood.jpg"}}.
func uiURL(name string) string { return "/ui/v/" + uiVersion() + "/" + name }

// serveUI serves the pictures: the current version cached for good, an old one uncached.
func serveUI() http.HandlerFunc {
	sub, _ := fs.Sub(uiFiles, "ui")
	files := http.FileServer(http.FS(sub))
	return func(w http.ResponseWriter, r *http.Request) {
		ver, file, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/ui/v/"), "/")
		ext := path.Ext(file)
		if !ok || file == "" || strings.Contains(file, "/") || (ext != ".png" && ext != ".jpg" && ext != ".woff2") {
			http.NotFound(w, r)
			return
		}
		if _, err := fs.Stat(sub, file); err != nil {
			http.NotFound(w, r)
			return
		}
		cache := "no-store"
		if ver == uiVersion() {
			cache = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", cache)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if ext == ".woff2" {
			w.Header().Set("Content-Type", "font/woff2")
		}
		r = r.Clone(r.Context())
		r.URL.Path = "/" + file
		r.URL.RawPath = ""
		files.ServeHTTP(w, r)
	}
}
