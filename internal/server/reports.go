package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/mcbulazs/tokenworks/internal/store"
)

const (
	maxTurn   = 24 * time.Hour
	maxCount  = 1_000_000
	maxTokens = 10_000_000_000
)

var (
	reAgent = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)
	reTurn  = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)
)

// reportIn is the wire format, schema v1 (docs/design/work-report.md). Every field but
// tokens is required; pointers tell a missing field from a zero.
type reportIn struct {
	V           *int       `json:"v"`
	Agent       string     `json:"agent"`
	Machine     string     `json:"machine"`
	Session     string     `json:"session"`
	Turn        string     `json:"turn"`
	Start       *time.Time `json:"start"`
	End         *time.Time `json:"end"`
	Calls       *callsIn   `json:"calls"`
	Failed      *int       `json:"failed"`
	Subagents   *int       `json:"subagents"`
	Tokens      *tokensIn  `json:"tokens"`
	Interrupted *bool      `json:"interrupted"`
}

type callsIn struct {
	Read      *int `json:"read"`
	Search    *int `json:"search"`
	Web       *int `json:"web"`
	Edit      *int `json:"edit"`
	ShellLook *int `json:"shell_look"`
	ShellDo   *int `json:"shell_do"`
	Agent     *int `json:"agent"`
	Other     *int `json:"other"`
}

type tokensIn struct {
	In       *int64 `json:"in"`
	Out      *int64 `json:"out"`
	Thinking *int64 `json:"thinking"`
}

// reportOut is the report as stored and shown to the player: built from the checked values
// only, so nothing the checks didn't see (a repeated key, a key in another case) is kept.
type reportOut struct {
	V           int        `json:"v"`
	Agent       string     `json:"agent"`
	Machine     string     `json:"machine"`
	Session     string     `json:"session"`
	Turn        string     `json:"turn"`
	Start       string     `json:"start"`
	End         string     `json:"end"`
	Calls       callsOut   `json:"calls"`
	Failed      int        `json:"failed"`
	Subagents   int        `json:"subagents"`
	Tokens      *tokensOut `json:"tokens,omitempty"`
	Interrupted bool       `json:"interrupted"`
}

type callsOut struct {
	Read      int `json:"read"`
	Search    int `json:"search"`
	Web       int `json:"web"`
	Edit      int `json:"edit"`
	ShellLook int `json:"shell_look"`
	ShellDo   int `json:"shell_do"`
	Agent     int `json:"agent"`
	Other     int `json:"other"`
}

type tokensOut struct {
	In       int64 `json:"in"`
	Out      int64 `json:"out"`
	Thinking int64 `json:"thinking"`
}

const timeMs = "2006-01-02T15:04:05.000Z"

// canonical is the stored body of a checked report.
func canonical(r store.Report, machine string) string {
	c := r.Calls
	out := reportOut{V: r.V, Agent: r.Agent, Machine: machine, Session: r.Session, Turn: r.Turn,
		Start: r.Start.UTC().Format(timeMs), End: r.End.UTC().Format(timeMs),
		Calls:  callsOut{c.Read, c.Search, c.Web, c.Edit, c.ShellLook, c.ShellDo, c.Agent, c.Other},
		Failed: r.Failed, Subagents: r.Subagents, Interrupted: r.Interrupted}
	if t := r.Tokens; t != nil {
		out.Tokens = &tokensOut{t.In, t.Out, t.Thinking}
	}
	b, _ := json.Marshal(out)
	return string(b)
}

func count(p *int) bool { return p != nil && *p >= 0 && *p <= maxCount }

func tokens(p *int64) bool { return p != nil && *p >= 0 && *p <= maxTokens }

// toReport checks a report against schema v1 and the server's clock.
func (in *reportIn) toReport(now time.Time) (store.Report, error) {
	var r store.Report
	switch {
	case in.V == nil || *in.V != 1:
		return r, errors.New("unsupported version")
	case !reAgent.MatchString(in.Agent):
		return r, errors.New("bad agent")
	case !reSession.MatchString(in.Session):
		return r, errors.New("bad session")
	case !reTurn.MatchString(in.Turn):
		return r, errors.New("bad turn")
	case in.Start == nil || in.End == nil:
		return r, errors.New("missing start or end")
	case in.Calls == nil:
		return r, errors.New("missing calls")
	case in.Interrupted == nil:
		return r, errors.New("missing interrupted")
	case !count(in.Failed) || !count(in.Subagents):
		return r, errors.New("bad failed or subagents")
	}
	c := in.Calls
	for _, p := range []*int{c.Read, c.Search, c.Web, c.Edit, c.ShellLook, c.ShellDo, c.Agent, c.Other} {
		if !count(p) {
			return r, errors.New("bad calls")
		}
	}
	start, end := in.Start.UTC(), in.End.UTC()
	switch {
	case end.Before(start) || end.Sub(start) > maxTurn:
		return r, errors.New("bad start or end")
	case end.After(now.Add(maxSkew)):
		return r, errors.New("end is in the future")
	case end.Before(now.Add(-store.ReportRetention)):
		return r, errors.New("older than the retention")
	}
	r = store.Report{Session: in.Session, Turn: in.Turn, V: *in.V, Agent: in.Agent, Start: start, End: end,
		Calls: store.Calls{Read: *c.Read, Search: *c.Search, Web: *c.Web, Edit: *c.Edit,
			ShellLook: *c.ShellLook, ShellDo: *c.ShellDo, Agent: *c.Agent, Other: *c.Other},
		Failed: *in.Failed, Subagents: *in.Subagents, Interrupted: *in.Interrupted, ReceivedAt: now}
	if t := in.Tokens; t != nil {
		if !tokens(t.In) || !tokens(t.Out) || !tokens(t.Thinking) || *t.Thinking > *t.Out {
			return r, errors.New("bad tokens")
		}
		r.Tokens = &store.Tokens{In: *t.In, Out: *t.Out, Thinking: *t.Thinking}
	}
	return r, nil
}

// postReport stores one work report.
func (s *Server) postReport(w http.ResponseWriter, r *http.Request) {
	m, ok := s.machine(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		httpError(w, http.StatusRequestEntityTooLarge, "body over 4 KiB")
		return
	}
	var in reportIn
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		httpError(w, http.StatusBadRequest, "bad JSON: "+err.Error())
		return
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		httpError(w, http.StatusBadRequest, "trailing data after JSON")
		return
	}
	if in.Machine != m.Name {
		httpError(w, http.StatusBadRequest, "machine does not match token")
		return
	}
	rep, err := in.toReport(s.now().UTC())
	if err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	rep.MachineID = m.ID
	rep.Body = canonical(rep, m.Name)
	dup, err := s.store.RecordReport(r.Context(), rep)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true, "duplicate": dup})
}
