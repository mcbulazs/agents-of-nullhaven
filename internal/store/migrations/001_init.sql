-- Times are unix milliseconds (UTC).

CREATE TABLE machines (
    id          INTEGER PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    token_hash  BLOB NOT NULL UNIQUE,
    created_at  INTEGER NOT NULL,
    last_seen   INTEGER,
    revoked_at  INTEGER
);

-- One row per Claude Code session. "open" means its intake is open.
-- state_at is the client time of the event that last opened or closed the intake:
-- hooks are sent in the background and can arrive out of order, so an event older
-- than state_at doesn't change the state (a late PostToolUse can't reopen after Stop).
-- last_event_at is server time, used for the 10-minute silence rule.
CREATE TABLE sessions (
    id             TEXT PRIMARY KEY,
    machine_id     INTEGER NOT NULL REFERENCES machines(id),
    project        TEXT,
    open           INTEGER NOT NULL DEFAULT 0,
    state_at       INTEGER NOT NULL DEFAULT 0,
    opened_at      INTEGER,
    last_event_at  INTEGER NOT NULL,
    ended_at       INTEGER
);
CREATE INDEX sessions_open ON sessions(open) WHERE open = 1;

CREATE TABLE events (
    id           INTEGER PRIMARY KEY,
    session_id   TEXT NOT NULL REFERENCES sessions(id),
    hook         TEXT NOT NULL,
    tool         TEXT,
    ok           INTEGER NOT NULL DEFAULT 1,
    tool_use_id  TEXT,
    at           INTEGER NOT NULL,
    received_at  INTEGER NOT NULL,
    UNIQUE (session_id, tool_use_id)
);
CREATE INDEX events_at ON events(at);
