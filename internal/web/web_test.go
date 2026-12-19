package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(h http.Handler, p string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
	return w
}

func TestHandler(t *testing.T) {
	h := handler(fstest.MapFS{
		"index.html":    {Data: []byte("<html>app</html>")},
		"assets/a-1.js": {Data: []byte("x")},
		"favicon.svg":   {Data: []byte("<svg/>")},
	})
	for _, p := range []string{"/", "/index.html", "/research", "/a/b"} {
		w := get(h, p)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "app") || w.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s: %d %q %v", p, w.Code, w.Body.String(), w.Header())
		}
	}
	w := get(h, "/assets/a-1.js")
	if w.Code != 200 || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("asset: %d %v", w.Code, w.Header())
	}
	if w := get(h, "/favicon.svg"); w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("favicon: %d %v", w.Code, w.Header())
	}
	for _, p := range []string{"/assets/missing.js", "/nope.png"} {
		if w := get(h, p); w.Code != 404 {
			t.Errorf("%s: %d", p, w.Code)
		}
	}
}

func TestFilesAlwaysHasIndex(t *testing.T) {
	// Built or placeholder, a clean checkout must serve something.
	if w := get(Handler(), "/"); w.Code != 200 || !strings.Contains(w.Body.String(), "<") {
		t.Fatalf("%d %q", w.Code, w.Body.String())
	}
}
