package ghauth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type fake struct {
	tokenStatus int
	tokenBody   string
	userStatus  int
	userBody    string
	tokenForm   url.Values
	tokenAccept string
	userAuth    string
	userHdr     http.Header
	delay       time.Duration
}

func newFake(t *testing.T, f *fake) *Client {
	t.Helper()
	if f.tokenStatus == 0 {
		f.tokenStatus = 200
	}
	if f.userStatus == 0 {
		f.userStatus = 200
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		f.tokenForm = r.PostForm
		f.tokenAccept = r.Header.Get("Accept")
		if f.delay > 0 {
			select {
			case <-time.After(f.delay):
			case <-r.Context().Done():
				return
			}
		}
		w.WriteHeader(f.tokenStatus)
		w.Write([]byte(f.tokenBody))
	})
	mux.HandleFunc("GET /user", func(w http.ResponseWriter, r *http.Request) {
		f.userAuth = r.Header.Get("Authorization")
		f.userHdr = r.Header
		w.WriteHeader(f.userStatus)
		w.Write([]byte(f.userBody))
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return &Client{ClientID: "cid", ClientSecret: "s3cret", TokenURL: s.URL + "/token", APIURL: s.URL}
}

const okToken = `{"access_token":"tok123","token_type":"bearer"}`

func TestHappyPath(t *testing.T) {
	f := &fake{tokenBody: okToken, userBody: `{"id":42,"login":"octo-cat","extra":1}`}
	c := newFake(t, f)
	u, err := c.User(context.Background(), "thecode", "https://aon.example/auth/github/callback")
	if err != nil {
		t.Fatal(err)
	}
	if u != (User{ID: 42, Login: "octo-cat"}) {
		t.Fatalf("user = %+v", u)
	}
	want := map[string]string{"client_id": "cid", "client_secret": "s3cret", "code": "thecode", "redirect_uri": "https://aon.example/auth/github/callback"}
	for k, v := range want {
		if f.tokenForm.Get(k) != v {
			t.Errorf("form %s = %q, want %q", k, f.tokenForm.Get(k), v)
		}
	}
	if f.tokenAccept != "application/json" {
		t.Errorf("accept = %q", f.tokenAccept)
	}
	if f.userAuth != "Bearer tok123" {
		t.Errorf("auth = %q", f.userAuth)
	}
	if f.userHdr.Get("Accept") != "application/vnd.github+json" || f.userHdr.Get("X-GitHub-Api-Version") != "2022-11-28" || f.userHdr.Get("User-Agent") == "" {
		t.Errorf("headers = %v", f.userHdr)
	}
}

func TestFailures(t *testing.T) {
	big := `{"id":1,"login":"a","pad":"` + strings.Repeat("x", 70<<10) + `"}`
	cases := []struct {
		name string
		f    fake
	}{
		{"error on 200", fake{tokenBody: `{"error":"bad_verification_code","error_description":"The code passed is incorrect"}`}},
		{"no token", fake{tokenBody: `{}`}},
		{"token 500", fake{tokenStatus: 500, tokenBody: okToken}},
		{"token bad json", fake{tokenBody: `nope`}},
		{"token too big", fake{tokenBody: `{"access_token":"` + strings.Repeat("x", 70<<10) + `"}`}},
		{"user 401", fake{tokenBody: okToken, userStatus: 401, userBody: `{"id":1,"login":"a"}`}},
		{"user bad json", fake{tokenBody: okToken, userBody: `<html>`}},
		{"id zero", fake{tokenBody: okToken, userBody: `{"id":0,"login":"a"}`}},
		{"id negative", fake{tokenBody: okToken, userBody: `{"id":-3,"login":"a"}`}},
		{"empty login", fake{tokenBody: okToken, userBody: `{"id":1,"login":""}`}},
		{"bad login", fake{tokenBody: okToken, userBody: `{"id":1,"login":"a/b"}`}},
		{"long login", fake{tokenBody: okToken, userBody: `{"id":1,"login":"` + strings.Repeat("a", 40) + `"}`}},
		{"user too big", fake{tokenBody: okToken, userBody: big}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.f
			c := newFake(t, &f)
			u, err := c.User(context.Background(), "c", "r")
			if err == nil {
				t.Fatalf("want error, got %+v", u)
			}
			for _, secret := range []string{"s3cret", "tok123"} {
				if strings.Contains(err.Error(), secret) {
					t.Errorf("error leaks %q: %v", secret, err)
				}
			}
		})
	}
}

func TestContext(t *testing.T) {
	f := &fake{tokenBody: okToken, userBody: `{"id":1,"login":"a"}`, delay: 2 * time.Second}
	c := newFake(t, f)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.User(ctx, "c", "r")
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("did not stop at the deadline")
	}
}

func TestClientTimeout(t *testing.T) {
	f := &fake{tokenBody: okToken, delay: 2 * time.Second}
	c := newFake(t, f)
	c.HTTP = &http.Client{Timeout: 50 * time.Millisecond}
	if _, err := c.User(context.Background(), "c", "r"); err == nil {
		t.Fatal("want timeout")
	}
}

func TestAuthURL(t *testing.T) {
	c := &Client{ClientID: "a b&c"}
	raw := c.AuthURL("st&ate=1", "https://x/cb?a=b&c=d")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if u.Host != "github.com" || u.Path != "/login/oauth/authorize" {
		t.Errorf("url = %s", raw)
	}
	q := u.Query()
	if q.Get("client_id") != "a b&c" || q.Get("state") != "st&ate=1" || q.Get("redirect_uri") != "https://x/cb?a=b&c=d" || q.Get("allow_signup") != "true" {
		t.Errorf("query = %v", q)
	}
	if _, ok := q["scope"]; ok {
		t.Error("scope must not be set")
	}
	if strings.Contains(raw, "st&ate") {
		t.Error("state not escaped")
	}
}

func TestConfigured(t *testing.T) {
	if (&Client{}).Configured() || (&Client{ClientID: "a"}).Configured() || (&Client{ClientSecret: "b"}).Configured() {
		t.Error("partial config reported configured")
	}
	if !(&Client{ClientID: "a", ClientSecret: "b"}).Configured() {
		t.Error("full config not configured")
	}
}

func TestNoRedirects(t *testing.T) {
	var hits int
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		r.ParseForm()
		w.Write([]byte(`{"access_token":"tok123","id":1,"login":"a"}`))
	}))
	defer other.Close()
	redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/x", http.StatusTemporaryRedirect)
	}))
	defer redir.Close()
	for _, h := range []*http.Client{nil, {Timeout: time.Second}} {
		c := &Client{ClientID: "cid", ClientSecret: "s3cret", TokenURL: redir.URL, APIURL: redir.URL, HTTP: h}
		if _, err := c.User(context.Background(), "c", "r"); err == nil {
			t.Fatal("want error on redirect")
		}
		if _, err := c.fetchUser(context.Background(), "tok123"); err == nil {
			t.Fatal("want error on redirect")
		}
	}
	if hits != 0 {
		t.Fatalf("redirect was followed %d times", hits)
	}
}
