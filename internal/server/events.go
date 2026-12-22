package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/mcbulazs/agents-of-nullhaven/internal/auth"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

const (
	maxBody = 4 << 10
	maxSkew = 5 * time.Minute
)

var (
	reSession = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
	reTool    = regexp.MustCompile(`^[A-Za-z0-9_:.-]{1,64}$`)
	reID      = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	// A folder name, never a path.
	reProject = regexp.MustCompile(`^[^/\\\x00-\x1f\x7f]{1,64}$`)
)

// eventIn is the wire format (Penpot 03 Systems, D · Event payload).
type eventIn struct {
	Machine string    `json:"machine"`
	Session string    `json:"session"`
	Project string    `json:"project"`
	Hook    string    `json:"hook"`
	Tool    string    `json:"tool"`
	OK      *bool     `json:"ok"`
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
}

func (e *eventIn) validate() error {
	switch {
	case !reSession.MatchString(e.Session):
		return errors.New("bad session")
	case e.Project != "" && !reProject.MatchString(e.Project):
		return errors.New("bad project")
	case e.Tool != "" && !reTool.MatchString(e.Tool):
		return errors.New("bad tool")
	case e.ID != "" && !reID.MatchString(e.ID):
		return errors.New("bad id")
	case e.At.IsZero():
		return errors.New("missing at")
	}
	switch e.Hook {
	case store.HookPostToolUse:
		if e.Tool == "" {
			return errors.New("PostToolUse needs tool")
		}
	case store.HookUserPromptSubmit, store.HookStop, store.HookSessionEnd:
		if e.Tool != "" || e.ID != "" {
			return fmt.Errorf("%s takes no tool or id", e.Hook)
		}
	default:
		return errors.New("bad hook")
	}
	return nil
}

// machine authenticates the request's machine token and applies the rate limit; on false
// it has written the error.
func (s *Server) machine(w http.ResponseWriter, r *http.Request) (store.Machine, bool) {
	tok := auth.FromHeader(r.Header.Get("Authorization"))
	if tok == "" {
		httpError(w, http.StatusUnauthorized, "missing or malformed bearer token")
		return store.Machine{}, false
	}
	m, err := s.store.MachineByTokenHash(r.Context(), s.hasher.Hash(tok))
	if errors.Is(err, store.ErrNotFound) {
		httpError(w, http.StatusUnauthorized, "unknown token")
		return m, false
	} else if err != nil {
		s.internal(w, err)
		return m, false
	}
	if !s.allow(m.ID) {
		w.Header().Set("Retry-After", "1")
		httpError(w, http.StatusTooManyRequests, "rate limited")
		return m, false
	}
	return m, true
}

func (s *Server) postEvent(w http.ResponseWriter, r *http.Request) {
	m, ok := s.machine(w, r)
	if !ok {
		return
	}

	var in eventIn
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			httpError(w, http.StatusRequestEntityTooLarge, "body over 4 KiB")
			return
		}
		httpError(w, http.StatusBadRequest, "bad JSON: "+err.Error())
		return
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		httpError(w, http.StatusBadRequest, "trailing data after JSON")
		return
	}
	if err := in.validate(); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if in.Machine != m.Name {
		httpError(w, http.StatusBadRequest, "machine does not match token")
		return
	}

	now := s.now().UTC()
	at := in.At.UTC()
	if d := at.Sub(now); d > maxSkew || d < -maxSkew {
		at = now // client clock is off (or the event is stale): trust ours
	}
	ok = in.OK == nil || *in.OK
	res, err := s.store.RecordEvent(r.Context(), store.Event{
		MachineID: m.ID, Session: in.Session, Project: in.Project, Hook: in.Hook,
		Tool: in.Tool, OK: ok, ToolUseID: in.ID, At: at, ReceivedAt: now,
	})
	if errors.Is(err, store.ErrSessionMachine) {
		httpError(w, http.StatusConflict, err.Error())
		return
	} else if err != nil {
		s.internal(w, err)
		return
	}
	if !res.Duplicate && s.OnEvent != nil {
		s.OnEvent()
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true, "duplicate": res.Duplicate})
}

func (s *Server) internal(w http.ResponseWriter, err error) {
	slog.Error("request failed", "err", err)
	httpError(w, http.StatusInternalServerError, "internal error")
}

func httpError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
