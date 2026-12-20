package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProto(t *testing.T) {
	e := newEnv(t)
	e.srv.Dev = false
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<p>fight</p>"), 0o644)
	os.WriteFile(filepath.Join(dir, "check.js"), []byte("x"), 0o644)
	os.MkdirAll(filepath.Join(dir, "tools"), 0o755)
	os.WriteFile(filepath.Join(dir, "tools", "a.txt"), []byte("x"), 0o644)
	e.srv.Proto(dir)
	for path, want := range map[string]int{"/proto/": 200, "/proto/index.html": 301, "/proto": 301,
		"/proto/check.js": 404, "/proto/tools/a.txt": 404, "/proto/missing.png": 404} {
		if rec := e.do("GET", path, ""); rec.Code != want {
			t.Errorf("GET %s: %d, want %d", path, rec.Code, want)
		} else if want == 200 && rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s cached", path)
		}
	}
}
