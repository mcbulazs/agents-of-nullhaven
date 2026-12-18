package store

import (
	"context"
	"database/sql"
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
