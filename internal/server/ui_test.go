package server

import (
	"net/http/httptest"
	"testing"
)

func TestServeUI(t *testing.T) {
	h := serveUI()
	for path, want := range map[string]int{
		uiURL("wood.jpg"): 200, uiURL("portrait-bow.png"): 200, "/ui/v/old/wood.jpg": 200,
		"/ui/v/x/nope.png": 404, "/ui/v/x/": 404, "/ui/v/x/a/b.png": 404, "/ui/v/x/ui.go": 404,
		uiURL("font-cinzel.woff2"): 200, uiURL("fonts-OFL.txt"): 404,
	} {
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", path, rec.Code, want)
		}
	}
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest("GET", uiURL("wood.jpg"), nil))
	if rec.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Errorf("cache %q", rec.Header().Get("Cache-Control"))
	}
	rec = httptest.NewRecorder()
	h(rec, httptest.NewRequest("GET", uiURL("font-alegreya.woff2"), nil))
	if ct := rec.Header().Get("Content-Type"); ct != "font/woff2" {
		t.Errorf("font type %q", ct)
	}
}
