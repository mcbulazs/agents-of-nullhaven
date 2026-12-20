-- Accounts (docs/plans/phase-a.md step 5): a player signs in with GitHub. Times are Unix
-- milliseconds like the other tables. The page links are dropped: link_hash stays as an
-- unused column (SQLite can't drop a UNIQUE column) and is emptied.
ALTER TABLE players ADD COLUMN github_id INTEGER;
ALTER TABLE players ADD COLUMN github_login TEXT;
ALTER TABLE players ADD COLUMN public INTEGER NOT NULL DEFAULT 0;
CREATE UNIQUE INDEX players_github_id ON players(github_id);
UPDATE players SET link_hash = NULL;

-- Signed-in browsers. Only the token hash is kept.
CREATE TABLE logins (
    id            INTEGER PRIMARY KEY,
    token_hash    BLOB NOT NULL UNIQUE,
    player_id     INTEGER NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    created_at    INTEGER NOT NULL,
    expires_at    INTEGER NOT NULL,
    refreshed_at  INTEGER NOT NULL
);

-- One-time codes that turn a computer into a machine of the player.
CREATE TABLE install_codes (
    id          INTEGER PRIMARY KEY,
    player_id   INTEGER NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    code_hash   BLOB NOT NULL UNIQUE,
    created_at  INTEGER NOT NULL,
    expires_at  INTEGER NOT NULL,
    used_at     INTEGER
);
