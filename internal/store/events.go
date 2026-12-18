package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Hook names the server knows. Hook scripts send PostToolUseFailure as PostToolUse with OK false.
const (
	HookUserPromptSubmit = "UserPromptSubmit"
	HookPostToolUse      = "PostToolUse"
	HookStop             = "Stop"
	HookSessionEnd       = "SessionEnd"
)

// ErrSessionMachine means the session id already belongs to another machine.
var ErrSessionMachine = errors.New("session belongs to another machine")

// errDuplicate rolls back the transaction of a duplicate event.
var errDuplicate = errors.New("duplicate")

// Event is one hook call, as stored.
type Event struct {
	ID         int64
	MachineID  int64
	Machine    string // filled by queries only
	Session    string
	Project    string // optional
	Hook       string
	Tool       string // optional
	OK         bool
	ToolUseID  string // optional dedupe key
	Stale      bool   // arrived after a newer open/close of its session (set by RecordEvent)
	At         time.Time
	ReceivedAt time.Time
}

// Recorded says what RecordEvent did.
type Recorded struct {
	Duplicate bool // same (session, tool_use_id) seen before: nothing stored
	Opened    bool // the session's intake opened
	Closed    bool // the session's intake closed
}

// RecordEvent stores an event and applies the intake rules to its session, in one transaction:
//
//   - UserPromptSubmit and PostToolUse open the intake (PostToolUse covers resumed
//     sessions and a missed prompt hook);
//   - Stop closes it; SessionEnd closes it and marks the session ended;
//   - an event older (client time) than the session's last open/close changes nothing
//     (an opening event must be strictly newer),
//     since hooks can arrive out of order.
func (s *Store) RecordEvent(ctx context.Context, ev Event) (Recorded, error) {
	var r Recorded
	err := s.tx(ctx, func(tx *sql.Tx) error {
		at, now := ev.At.UnixMilli(), ev.ReceivedAt.UnixMilli()

		if _, err := tx.ExecContext(ctx, `INSERT INTO sessions (id, machine_id, project, last_event_at)
			VALUES (?, ?, ?, ?) ON CONFLICT (id) DO NOTHING`,
			ev.Session, ev.MachineID, nullStr(ev.Project), now); err != nil {
			return err
		}
		var owner, stateAt int64
		var open bool
		if err := tx.QueryRowContext(ctx, "SELECT machine_id, open, state_at FROM sessions WHERE id = ?",
			ev.Session).Scan(&owner, &open, &stateAt); err != nil {
			return err
		}
		if owner != ev.MachineID {
			return ErrSessionMachine
		}

		res, err := tx.ExecContext(ctx, `INSERT INTO events (session_id, hook, tool, ok, tool_use_id, at, received_at, stale)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (session_id, tool_use_id) DO NOTHING`,
			ev.Session, ev.Hook, nullStr(ev.Tool), ev.OK, nullStr(ev.ToolUseID), at, now, at < stateAt)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			r.Duplicate = true
			return errDuplicate
		}

		if _, err := tx.ExecContext(ctx, `UPDATE sessions SET last_event_at = max(last_event_at, ?),
			project = coalesce(?, project) WHERE id = ?`, now, nullStr(ev.Project), ev.Session); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE machines SET last_seen = ? WHERE id = ?", now, ev.MachineID); err != nil {
			return err
		}

		if at < stateAt {
			return nil // stale: arrived after a newer open/close
		}
		switch ev.Hook {
		case HookUserPromptSubmit, HookPostToolUse:
			// A tie with the last close counts as stale: don't reopen.
			if !open && at > stateAt {
				r.Opened = true
				_, err = tx.ExecContext(ctx, `UPDATE sessions SET open = 1, state_at = ?, opened_at = ?,
					ended_at = NULL WHERE id = ?`, at, now, ev.Session)
			}
		case HookStop:
			r.Closed = open
			_, err = tx.ExecContext(ctx, "UPDATE sessions SET open = 0, state_at = ? WHERE id = ?", at, ev.Session)
		case HookSessionEnd:
			r.Closed = open
			_, err = tx.ExecContext(ctx, "UPDATE sessions SET open = 0, state_at = ?, ended_at = ? WHERE id = ?",
				at, now, ev.Session)
		}
		return err
	})
	if errors.Is(err, errDuplicate) {
		err = nil
	}
	return r, err
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
