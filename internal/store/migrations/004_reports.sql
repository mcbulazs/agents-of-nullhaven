-- Work reports (docs/design/work-report.md): one row per agent turn, counts only.
-- body is the report exactly as the hook sent it, for the player's "My data" page.
-- Kept about 30 days (by end_at), then deleted. Times are unix milliseconds (UTC).
CREATE TABLE reports (
    id               INTEGER PRIMARY KEY,
    machine_id       INTEGER NOT NULL REFERENCES machines(id),
    session          TEXT NOT NULL,
    turn             TEXT NOT NULL,
    v                INTEGER NOT NULL,
    agent            TEXT NOT NULL,
    start_at         INTEGER NOT NULL,
    end_at           INTEGER NOT NULL,
    c_read           INTEGER NOT NULL,
    c_search         INTEGER NOT NULL,
    c_web            INTEGER NOT NULL,
    c_edit           INTEGER NOT NULL,
    c_shell_look     INTEGER NOT NULL,
    c_shell_do       INTEGER NOT NULL,
    c_agent          INTEGER NOT NULL,
    c_other          INTEGER NOT NULL,
    failed           INTEGER NOT NULL,
    subagents        INTEGER NOT NULL,
    tokens_in        INTEGER,
    tokens_out       INTEGER,
    tokens_thinking  INTEGER,
    interrupted      INTEGER NOT NULL,
    body             TEXT NOT NULL,
    received_at      INTEGER NOT NULL,
    UNIQUE (machine_id, session, turn)
);
CREATE INDEX reports_end ON reports(end_at);
