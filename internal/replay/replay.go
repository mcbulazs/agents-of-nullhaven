// Package replay is "fake Claude": it plays scripted hook events against a server,
// for testing without real Claude sessions.
//
// A scenario is JSON lines, one event each:
//
//		{"wait": 800, "session": "A", "hook": "PostToolUse", "tool": "Edit", "ok": true}
//
//	  - wait: milliseconds to sleep before sending (scaled by Speed)
//	  - session: a label; each label gets a fresh random session id per run
//	  - id: optional tool_use_id label (same label = same id, to test dedupe);
//	    PostToolUse without one gets a unique id
//	  - late: milliseconds to backdate "at" by (to test out-of-order arrival)
//	  - project, hook, tool, ok: sent as is
package replay

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Step is one scenario line.
type Step struct {
	Wait    int    `json:"wait,omitempty"`
	Session string `json:"session"`
	Project string `json:"project,omitempty"`
	Hook    string `json:"hook"`
	Tool    string `json:"tool,omitempty"`
	OK      *bool  `json:"ok,omitempty"`
	ID      string `json:"id,omitempty"`
	Late    int    `json:"late,omitempty"`
}

// Config says where and how to replay.
type Config struct {
	URL     string  // server base URL
	Token   string  // bearer token
	Machine string  // machine name matching the token
	Speed   float64 // 1 = real time, 10 = ten times faster, 0 = no waiting
	Client  *http.Client
	Log     io.Writer // one line per event; may be nil
}

// Result counts responses by HTTP status, plus duplicates reported by the server.
type Result struct {
	Status     map[int]int
	Duplicates int
}

// Parse reads a scenario.
func Parse(r io.Reader) ([]Step, error) {
	var steps []Step
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var s Step
		dec := json.NewDecoder(strings.NewReader(line))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&s); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		steps = append(steps, s)
	}
	return steps, sc.Err()
}

// Run sends the steps in order.
func Run(ctx context.Context, cfg Config, steps []Step) (Result, error) {
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: 5 * time.Second}
	}
	res := Result{Status: map[int]int{}}
	run := randHex(4) // keeps ids unique across runs
	sessions := map[string]string{}
	for i, s := range steps {
		if s.Wait > 0 && cfg.Speed > 0 {
			select {
			case <-time.After(time.Duration(float64(s.Wait)/cfg.Speed) * time.Millisecond):
			case <-ctx.Done():
				return res, ctx.Err()
			}
		}
		sid, ok := sessions[s.Session]
		if !ok {
			sid = "replay-" + run + "-" + randHex(8)
			sessions[s.Session] = sid
		}
		body := map[string]any{
			"machine": cfg.Machine, "session": sid, "hook": s.Hook,
			"at": time.Now().UTC().Add(-time.Duration(s.Late) * time.Millisecond).Format(time.RFC3339Nano),
		}
		if s.Project != "" {
			body["project"] = s.Project
		}
		if s.Tool != "" {
			body["tool"] = s.Tool
		}
		if s.OK != nil {
			body["ok"] = *s.OK
		}
		switch {
		case s.ID != "":
			body["id"] = "toolu_" + run + "_" + s.ID
		case s.Hook == "PostToolUse":
			body["id"] = "toolu_" + run + "_" + randHex(8)
		}
		code, dup, err := post(ctx, cfg, body)
		if err != nil {
			return res, fmt.Errorf("step %d: %w", i+1, err)
		}
		res.Status[code]++
		if dup {
			res.Duplicates++
		}
		if cfg.Log != nil {
			fmt.Fprintf(cfg.Log, "%3d  %s  %-16s %-12s %d%s\n", i+1, s.Session, s.Hook, s.Tool, code,
				map[bool]string{true: " duplicate"}[dup])
		}
	}
	return res, nil
}

func post(ctx context.Context, cfg Config, body map[string]any) (int, bool, error) {
	b, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(cfg.URL, "/")+"/api/events", bytes.NewReader(b))
	if err != nil {
		return 0, false, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := cfg.Client.Do(req)
	if err != nil {
		return 0, false, err
	}
	defer resp.Body.Close()
	var out struct {
		Duplicate bool `json:"duplicate"`
	}
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out.Duplicate, nil
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
