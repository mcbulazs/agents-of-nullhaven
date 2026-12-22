package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"regexp"
	"strings"

	"github.com/mcbulazs/agents-of-nullhaven/hooks"
	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// Prefixes of the secrets a player holds.
const (
	InvitePrefix  = "aon_"
	InstallPrefix = "aoc_" // install codes: one computer, one hour
)

var (
	reCode    = regexp.MustCompile(`^aon_[a-z0-9]{1,100}$`)
	reInstall = regexp.MustCompile(`^aoc_[a-z0-9]{1,100}$`)
	reName    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,23}$`) // a player's name
	// What a base address may look like: it is pasted into shell and PowerShell scripts.
	reBase = regexp.MustCompile(`^https?://[A-Za-z0-9.:\[\]-]{1,253}$`)
)

// base is the server's public address for scripts and links: PublicURL, or the request's
// own host (behind a proxy, its X-Forwarded-Proto).
func (s *Server) base(r *http.Request) string {
	if s.PublicURL != "" {
		return strings.TrimRight(s.PublicURL, "/")
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	if b := scheme + "://" + r.Host; reBase.MatchString(b) {
		return b
	}
	return "http://localhost"
}

// postJoin trades a one-time install code (aoc_..., from the account page) for a machine token
// (shown once; only its hash is kept). Invite codes (aon_...) are for signing up in a
// browser and are refused here with a pointer.
func (s *Server) postJoin(w http.ResponseWriter, r *http.Request) {
	if !s.allowJoin() {
		w.Header().Set("Retry-After", "1")
		httpError(w, http.StatusTooManyRequests, "rate limited")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<10))
	if err != nil {
		httpError(w, http.StatusRequestEntityTooLarge, "body over 1 KiB")
		return
	}
	var in struct {
		Code string `json:"code"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		httpError(w, http.StatusBadRequest, "bad code")
		return
	}
	if !reInstall.MatchString(in.Code) {
		if reCode.MatchString(in.Code) {
			httpError(w, http.StatusBadRequest, "that's an invite: open it in a browser to sign in, then use Add a computer on your account page")
		} else {
			httpError(w, http.StatusBadRequest, "bad code")
		}
		return
	}
	tok := auth.NewToken()
	j, err := s.store.JoinWithInstallCode(r.Context(), s.hasher.Hash(in.Code), s.hasher.Hash(tok), s.now().UTC())
	switch {
	case errors.Is(err, store.ErrNotFound):
		httpError(w, http.StatusNotFound, "unknown install code")
		return
	case errors.Is(err, store.ErrInviteUsed):
		httpError(w, http.StatusGone, "this install code was already used: make a new one on your account page")
		return
	case errors.Is(err, store.ErrInviteExpired):
		httpError(w, http.StatusGone, "this install code has expired: make a new one on your account page")
		return
	case err != nil:
		s.internal(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"machine": j.Machine, "token": tok})
}

// getScript serves a hook script or installer, with the server's address filled in.
func (s *Server) getScript(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := fs.ReadFile(hooks.Files, name)
		if err != nil {
			s.internal(w, err)
			return
		}
		b = bytes.ReplaceAll(b, []byte("__TW_URL__"), []byte(s.base(r)))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(b)
	}
}
