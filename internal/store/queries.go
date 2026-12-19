package store

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// Session is a Claude Code session with its intake state.
type Session struct {
	ID          string
	Machine     string
	Project     string
	Open        bool
	OpenedAt    time.Time // zero if never opened
	LastEventAt time.Time
	Ended       bool
	Events      int // events stored for this session
}

// OpenSessions lists sessions whose intake is open, most recently active first.
func (s *Store) OpenSessions(ctx context.Context) ([]Session, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT s.id, m.name, coalesce(s.project, ''), s.open,
			s.opened_at, s.last_event_at, s.ended_at IS NOT NULL,
			(SELECT count(*) FROM events e WHERE e.session_id = s.id)
		FROM sessions s JOIN machines m ON m.id = s.machine_id
		WHERE s.open = 1 ORDER BY s.last_event_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var x Session
		var opened sql.NullInt64
		var last int64
		if err := rows.Scan(&x.ID, &x.Machine, &x.Project, &x.Open, &opened, &last, &x.Ended, &x.Events); err != nil {
			return nil, err
		}
		if opened.Valid {
			x.OpenedAt = time.UnixMilli(opened.Int64).UTC()
		}
		x.LastEventAt = time.UnixMilli(last).UTC()
		out = append(out, x)
	}
	return out, rows.Err()
}

// RecentEvents lists the newest events (by arrival), at most limit.
func (s *Store) RecentEvents(ctx context.Context, limit int) ([]Event, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT e.id, m.id, m.name, e.session_id, coalesce(se.project, ''),
			e.hook, coalesce(e.tool, ''), e.ok, coalesce(e.tool_use_id, ''), e.at, e.received_at
		FROM events e JOIN sessions se ON se.id = e.session_id JOIN machines m ON m.id = se.machine_id
		ORDER BY e.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		var at, recv int64
		if err := rows.Scan(&e.ID, &e.MachineID, &e.Machine, &e.Session, &e.Project, &e.Hook, &e.Tool,
			&e.OK, &e.ToolUseID, &at, &recv); err != nil {
			return nil, err
		}
		e.At, e.ReceivedAt = time.UnixMilli(at).UTC(), time.UnixMilli(recv).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

// EventsAfter lists events with id > cursor in id order, at most limit.
func (s *Store) EventsAfter(ctx context.Context, cursor int64, limit int) ([]Event, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, session_id, hook, coalesce(tool, ''), ok, at, stale
		FROM events WHERE id > ? ORDER BY id LIMIT ?`, cursor, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		var at int64
		if err := rows.Scan(&e.ID, &e.Session, &e.Hook, &e.Tool, &e.OK, &at, &e.Stale); err != nil {
			return nil, err
		}
		e.At = time.UnixMilli(at).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

// LastEventID is the highest event id, 0 if there are none.
func (s *Store) LastEventID(ctx context.Context) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, "SELECT coalesce(max(id), 0) FROM events").Scan(&id)
	return id, err
}

// OpenSessionIDs lists the sessions whose intake is open, oldest opening first.
func (s *Store) OpenSessionIDs(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id FROM sessions WHERE open = 1 ORDER BY opened_at, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// SessionInfo returns the sessions with the given ids (unknown ids are left out), with
// machine, project, open state and opening time. Events and LastEventAt are not filled.
func (s *Store) SessionInfo(ctx context.Context, ids []string) ([]Session, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.QueryContext(ctx, `SELECT s.id, m.name, coalesce(s.project, ''), s.open, s.opened_at,
			s.ended_at IS NOT NULL
		FROM sessions s JOIN machines m ON m.id = s.machine_id
		WHERE s.id IN (?`+strings.Repeat(",?", len(ids)-1)+`) ORDER BY s.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Session
	for rows.Next() {
		var x Session
		var opened sql.NullInt64
		if err := rows.Scan(&x.ID, &x.Machine, &x.Project, &x.Open, &opened, &x.Ended); err != nil {
			return nil, err
		}
		if opened.Valid {
			x.OpenedAt = time.UnixMilli(opened.Int64).UTC()
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// EventsSince lists the events at or after since (client time), with their machine, in
// order of session and time: the old per-tool-call log, read to rebuild turns.
func (s *Store) EventsSince(ctx context.Context, since time.Time) ([]Event, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT e.id, m.id, m.name, e.session_id, e.hook, coalesce(e.tool, ''),
			e.ok, e.at, e.stale
		FROM events e JOIN sessions se ON se.id = e.session_id JOIN machines m ON m.id = se.machine_id
		WHERE e.at >= ? ORDER BY e.session_id, e.at, e.id`, since.UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Event
	for rows.Next() {
		var e Event
		var at int64
		if err := rows.Scan(&e.ID, &e.MachineID, &e.Machine, &e.Session, &e.Hook, &e.Tool, &e.OK, &at,
			&e.Stale); err != nil {
			return nil, err
		}
		e.At = time.UnixMilli(at).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}
