package store

import (
	"context"
	"database/sql"
	"time"
)

// ReportRetention is how long work reports are kept, by the turn's end
// (docs/design/work-report.md); the server rejects older reports.
const ReportRetention = 30 * 24 * time.Hour

// Calls are a turn's tool calls by group (docs/design/work-report.md).
type Calls struct {
	Read, Search, Web, Edit, ShellLook, ShellDo, Agent, Other int
}

// Tokens are a turn's token counts; Thinking is part of Out.
type Tokens struct {
	In, Out, Thinking int64
}

// Report is one work report: one agent turn.
type Report struct {
	ID          int64
	MachineID   int64
	Machine     string // filled by queries only
	Session     string
	Turn        string
	V           int
	Agent       string
	Start, End  time.Time
	Calls       Calls
	Failed      int
	Subagents   int
	Tokens      *Tokens // nil when the agent didn't report them
	Interrupted bool
	Body        string // as sent
	ReceivedAt  time.Time
}

// RecordReport stores a report. Hooks send a turn again at the next prompt (in case it was
// interrupted), and Claude Code writes its transcript a little late, so an early copy can
// miss the turn's last records: of several copies of a turn the one with the latest end
// stays. A copy that changes nothing returns duplicate = true.
func (s *Store) RecordReport(ctx context.Context, r Report) (duplicate bool, err error) {
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var tin, tout, tth any
		if r.Tokens != nil {
			tin, tout, tth = r.Tokens.In, r.Tokens.Out, r.Tokens.Thinking
		}
		c := r.Calls
		res, err := tx.ExecContext(ctx, `INSERT INTO reports (machine_id, session, turn, v, agent, start_at, end_at,
				c_read, c_search, c_web, c_edit, c_shell_look, c_shell_do, c_agent, c_other, failed, subagents,
				tokens_in, tokens_out, tokens_thinking, interrupted, body, received_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (machine_id, session, turn) DO UPDATE SET
				start_at = excluded.start_at, end_at = excluded.end_at, c_read = excluded.c_read,
				c_search = excluded.c_search, c_web = excluded.c_web, c_edit = excluded.c_edit,
				c_shell_look = excluded.c_shell_look, c_shell_do = excluded.c_shell_do, c_agent = excluded.c_agent,
				c_other = excluded.c_other, failed = excluded.failed, subagents = excluded.subagents,
				tokens_in = excluded.tokens_in, tokens_out = excluded.tokens_out,
				tokens_thinking = excluded.tokens_thinking, interrupted = excluded.interrupted,
				body = excluded.body, received_at = excluded.received_at
			WHERE excluded.end_at > reports.end_at`,
			r.MachineID, r.Session, r.Turn, r.V, r.Agent, r.Start.UnixMilli(), r.End.UnixMilli(),
			c.Read, c.Search, c.Web, c.Edit, c.ShellLook, c.ShellDo, c.Agent, c.Other, r.Failed, r.Subagents,
			tin, tout, tth, r.Interrupted, r.Body, r.ReceivedAt.UnixMilli())
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		duplicate = n == 0
		_, err = tx.ExecContext(ctx, "UPDATE machines SET last_seen = ? WHERE id = ?", r.ReceivedAt.UnixMilli(), r.MachineID)
		return err
	})
	return duplicate, err
}

// Reports lists reports of turns that ended at or after since, oldest first; machineID 0
// means every machine.
func (s *Store) Reports(ctx context.Context, machineID int64, since time.Time) ([]Report, error) {
	return s.reports(ctx, `WHERE r.end_at >= ? AND (? = 0 OR r.machine_id = ?) ORDER BY r.end_at, r.id`,
		since.UnixMilli(), machineID, machineID)
}

// RecentReports lists the newest reports (by arrival), at most limit.
func (s *Store) RecentReports(ctx context.Context, limit int) ([]Report, error) {
	return s.reports(ctx, `ORDER BY r.id DESC LIMIT ?`, limit)
}

func (s *Store) reports(ctx context.Context, tail string, args ...any) ([]Report, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT r.id, r.machine_id, m.name, r.session, r.turn, r.v, r.agent,
			r.start_at, r.end_at, r.c_read, r.c_search, r.c_web, r.c_edit, r.c_shell_look, r.c_shell_do,
			r.c_agent, r.c_other, r.failed, r.subagents, r.tokens_in, r.tokens_out, r.tokens_thinking,
			r.interrupted, r.body, r.received_at
		FROM reports r JOIN machines m ON m.id = r.machine_id `+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Report
	for rows.Next() {
		var r Report
		var start, end, recv int64
		var tin, tout, tth sql.NullInt64
		c := &r.Calls
		if err := rows.Scan(&r.ID, &r.MachineID, &r.Machine, &r.Session, &r.Turn, &r.V, &r.Agent, &start, &end,
			&c.Read, &c.Search, &c.Web, &c.Edit, &c.ShellLook, &c.ShellDo, &c.Agent, &c.Other, &r.Failed,
			&r.Subagents, &tin, &tout, &tth, &r.Interrupted, &r.Body, &recv); err != nil {
			return nil, err
		}
		r.Start, r.End, r.ReceivedAt = time.UnixMilli(start).UTC(), time.UnixMilli(end).UTC(), time.UnixMilli(recv).UTC()
		if tin.Valid {
			r.Tokens = &Tokens{In: tin.Int64, Out: tout.Int64, Thinking: tth.Int64}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// PruneReports deletes reports of turns that ended before cutoff and returns how many.
func (s *Store) PruneReports(ctx context.Context, cutoff time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, "DELETE FROM reports WHERE end_at < ?", cutoff.UnixMilli())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
