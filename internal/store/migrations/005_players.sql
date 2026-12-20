-- Players of the colleague test (docs/plans/phase-a.md A4.1, A4.2). No accounts yet: a
-- player has a private page link (only its hash is kept) and joins machines with one-time
-- invite codes (hashed too). A machine with a player feeds that player's hero.
CREATE TABLE players (
    id          INTEGER PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    link_hash   BLOB UNIQUE, -- NULL until the first machine joins
    created_at  INTEGER NOT NULL
);

ALTER TABLE machines ADD COLUMN player_id INTEGER REFERENCES players(id);

CREATE TABLE invites (
    id          INTEGER PRIMARY KEY,
    player_id   INTEGER NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    code_hash   BLOB NOT NULL UNIQUE,
    created_at  INTEGER NOT NULL,
    expires_at  INTEGER NOT NULL,
    used_at     INTEGER
);
