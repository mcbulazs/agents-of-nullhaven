package server

import (
	"crypto/subtle"
	"errors"
	"html/template"
	"log/slog"
	"net/http"
	"strings"

	"github.com/mcbulazs/tokenworks/internal/auth"
	"github.com/mcbulazs/tokenworks/internal/store"
)

// Sign-in with GitHub (docs/plans/phase-a.md step 5). The game keeps the GitHub id and
// login of a player, and a login cookie per browser. It logs nothing about who signs in
// or when (game-loop.md 7).

// LoginPrefix starts the cookie token of a login.
const LoginPrefix = "ls_"

// Cookie names.
const (
	cookieState  = "aon_state"
	cookieInvite = "aon_invite"
	cookieLogin  = "aon_s"
)

const shortCookieAge = 600 // seconds: the state and invite cookies

var msgTmpl = template.Must(template.New("msg").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<meta name="robots" content="noindex">
<title>{{.Title}} · Agents of Nullhaven</title>
<style>{{template "css"}}</style>
</head>
<body>
<main>
<h1>{{.Title}}</h1>
{{range .Lines}}<p>{{.}}</p>
{{end}}
<p><a href="/">Back to the start</a></p>
</main>
</body>
</html>`))

var inviteTmpl = template.Must(template.New("invite").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<meta name="robots" content="noindex">
<title>You're invited · Agents of Nullhaven</title>
<style>{{template "css"}}</style>
</head>
<body>
<main>
<h1>You're invited to Agents of Nullhaven</h1>
<p>A small game you play with your coding agent: each turn your agent finishes becomes an
encounter card for your hero.</p>
<h2>What the game keeps</h2>
<p>Your GitHub account's numeric id and user name (nothing else from GitHub: no email, no
repositories, no access token). And the reports your agent's hook sends: counts and kinds of
tool calls, failures, subagents and token counts, never prompts, answers, file paths or
commands. Nobody else sees them. You can delete your reports, or leave and delete everything,
from your hero's page.</p>
<p><a href="/login"><button type="button" class="primary">Sign in with GitHub to join</button></a></p>
<p class="dim">This invite works once and expires. Opening this page spends nothing.</p>
</main>
</body>
</html>`))

func init() {
	for _, t := range []*template.Template{msgTmpl, inviteTmpl} {
		template.Must(t.ParseFS(templates, "templates/style.css.html"))
	}
}

type msgPage struct {
	Title string
	Lines []string
}

// msg answers with a small page.
func (s *Server) msg(w http.ResponseWriter, code int, title string, lines ...string) {
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", cspHeader)
	w.WriteHeader(code)
	msgTmpl.Execute(w, msgPage{Title: title, Lines: lines})
}

// secure says whether cookies get the Secure flag: the base URL is https.
func (s *Server) secure(r *http.Request) bool { return strings.HasPrefix(s.base(r), "https://") }

func (s *Server) setCookie(w http.ResponseWriter, r *http.Request, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.secure(r)})
}

func (s *Server) clearCookie(w http.ResponseWriter, r *http.Request, name string) {
	s.setCookie(w, r, name, "", -1)
}

func cookieValue(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

// signedIn finds the player of the login cookie. The login's expiry slides in the store, so
// the cookie is set again with a fresh Max-Age, or the browser would drop it after the first
// 30 days whatever the store says.
func (s *Server) signedIn(w http.ResponseWriter, r *http.Request) (store.Player, bool) {
	v := cookieValue(r, cookieLogin)
	if !strings.HasPrefix(v, LoginPrefix) || len(v) > 200 {
		return store.Player{}, false
	}
	p, err := s.store.LoginPlayer(r.Context(), s.hasher.Hash(v), s.now().UTC())
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			slog.Error("login lookup failed", "err", err)
		}
		return store.Player{}, false
	}
	s.setCookie(w, r, cookieLogin, v, int(store.LoginTTL.Seconds()))
	return p, true
}

// sameOrigin is the check for every POST from a page: the Origin header is exactly the
// base URL, or without one the browser says the request is same-origin. "Origin: null"
// counts as none: the pages' Referrer-Policy no-referrer makes browsers send exactly that
// on their own same-origin form posts (Fetch spec; Chrome and Firefox do), and
// Sec-Fetch-Site, which a page can't set, still tells them from a cross-site post. On
// false it has answered 403.
func (s *Server) sameOrigin(w http.ResponseWriter, r *http.Request) bool {
	if o := r.Header.Get("Origin"); o != "" && o != "null" {
		if o == s.base(r) {
			return true
		}
	} else if r.Header.Get("Sec-Fetch-Site") == "same-origin" {
		return true
	}
	s.msg(w, http.StatusForbidden, "Refused", "This request did not come from this site, so it was not carried out.")
	return false
}

func (s *Server) githubReady() bool { return s.GitHub != nil && s.GitHub.Configured() }

// getLogin sends the browser to GitHub with a fresh state.
func (s *Server) getLogin(w http.ResponseWriter, r *http.Request) {
	if !s.allowSignin() {
		s.tooMany(w)
		return
	}
	if !s.githubReady() {
		s.msg(w, http.StatusServiceUnavailable, "Sign-in isn't set up", "Sign-in isn't set up on this server.")
		return
	}
	state := auth.NewSecret("", 24)
	s.setCookie(w, r, cookieState, state, shortCookieAge)
	http.Redirect(w, r, s.GitHub.AuthURL(state, s.base(r)+"/auth/github/callback"), http.StatusFound)
}

func (s *Server) tooMany(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "1")
	s.msg(w, http.StatusTooManyRequests, "Slow down", "Too many requests: try again in a moment.")
}

// getInvite shows what the game keeps and a sign-in button. It spends nothing: link
// previews open it too.
func (s *Server) getInvite(w http.ResponseWriter, r *http.Request) {
	if !s.allowSignin() {
		s.tooMany(w)
		return
	}
	code := r.PathValue("code")
	if !reCode.MatchString(code) {
		http.NotFound(w, r)
		return
	}
	s.setCookie(w, r, cookieInvite, code, shortCookieAge)
	s.html(w, inviteTmpl, nil)
}

// getCallback is where GitHub sends the browser back.
func (s *Server) getCallback(w http.ResponseWriter, r *http.Request) {
	if !s.allowSignin() {
		s.tooMany(w)
		return
	}
	if !s.githubReady() {
		s.msg(w, http.StatusServiceUnavailable, "Sign-in isn't set up", "Sign-in isn't set up on this server.")
		return
	}
	q := r.URL.Query()
	want := cookieValue(r, cookieState)
	s.clearCookie(w, r, cookieState)
	if q.Get("error") != "" {
		s.msg(w, http.StatusOK, "Sign-in cancelled", "You didn't sign in. Nothing was stored.")
		return
	}
	got := q.Get("state")
	if want == "" || got == "" || subtle.ConstantTimeCompare([]byte(want), []byte(got)) != 1 {
		s.msg(w, http.StatusBadRequest, "Sign-in failed", "The sign-in didn't match this browser or took too long. Start again.")
		return
	}
	code := q.Get("code")
	if code == "" || len(code) > 512 {
		s.msg(w, http.StatusBadRequest, "Sign-in failed", "GitHub sent no sign-in code. Start again.")
		return
	}
	ctx := r.Context()
	u, err := s.GitHub.User(ctx, code, s.base(r)+"/auth/github/callback")
	if err != nil {
		slog.Warn("github sign-in failed") // no details: nothing about who
		s.msg(w, http.StatusBadGateway, "Couldn't reach GitHub", "Couldn't reach GitHub, try again.")
		return
	}
	p, err := s.store.PlayerByGitHubID(ctx, u.ID)
	switch {
	case err == nil:
		if p.GitHubLogin != u.Login {
			if err := s.store.UpdateGitHubLogin(ctx, p.ID, u.Login); err != nil {
				s.internalPage(w, err)
				return
			}
		}
	case errors.Is(err, store.ErrNotFound):
		invite := cookieValue(r, cookieInvite)
		if !reCode.MatchString(invite) {
			s.msg(w, http.StatusForbidden, "Invite-only", "This server is invite-only. Ask whoever runs it for an invite link.",
				"Have one? Open it again and sign in from there (it works for 10 minutes after opening).")
			return
		}
		p, err = s.store.SignUp(ctx, s.hasher.Hash(invite), u.ID, u.Login, s.now().UTC())
		switch {
		case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrInviteUsed), errors.Is(err, store.ErrInviteExpired):
			s.msg(w, http.StatusGone, "Invite no longer works", "This invite has been used or has expired; ask for a new one.")
			return
		case errors.Is(err, store.ErrGitHubTaken):
			s.msg(w, http.StatusConflict, "Already signed up", "This GitHub account already has a hero here. Sign in from the start page.")
			return
		case errors.Is(err, store.ErrAlreadyBound):
			s.msg(w, http.StatusConflict, "Hero already taken", "This invite is for a hero that's already taken.")
			return
		case err != nil:
			s.internalPage(w, err)
			return
		}
	default:
		s.internalPage(w, err)
		return
	}
	s.clearCookie(w, r, cookieInvite)
	if err := s.startLogin(w, r, p); err != nil {
		s.internalPage(w, err)
		return
	}
	http.Redirect(w, r, "/hero", http.StatusSeeOther)
}

// startLogin makes a login for the player and sets its cookie.
func (s *Server) startLogin(w http.ResponseWriter, r *http.Request, p store.Player) error {
	tok := auth.NewSecret(LoginPrefix, 32)
	now := s.now().UTC()
	if err := s.store.CreateLogin(r.Context(), p.ID, s.hasher.Hash(tok), now, now.Add(store.LoginTTL)); err != nil {
		return err
	}
	s.setCookie(w, r, cookieLogin, tok, int(store.LoginTTL.Seconds()))
	return nil
}

func (s *Server) internalPage(w http.ResponseWriter, err error) {
	slog.Error("request failed", "err", err)
	s.msg(w, http.StatusInternalServerError, "Something went wrong", "Something went wrong on the server. Try again later.")
}

// postLogout ends this browser's login.
func (s *Server) postLogout(w http.ResponseWriter, r *http.Request) {
	if !s.sameOrigin(w, r) {
		return
	}
	if v := cookieValue(r, cookieLogin); v != "" {
		if err := s.store.DeleteLogin(r.Context(), s.hasher.Hash(v)); err != nil {
			s.internalPage(w, err)
			return
		}
	}
	s.clearCookie(w, r, cookieLogin)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
