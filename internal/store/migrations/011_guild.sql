-- The guild core, phase 1 (docs/plans/guild-p1.md): side by side with the hero game, switched on
-- per player. One JSON document per guild (internal/guild's State) and its map, chunk by chunk:
-- a chunk depends on the chunks that existed when it was made, so it is stored once and never
-- made again (only its places' links grow when a neighbour is made).
ALTER TABLE players ADD COLUMN guild INTEGER NOT NULL DEFAULT 0;

CREATE TABLE guilds (
    player_id  INTEGER PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    state      TEXT NOT NULL
);

CREATE TABLE guild_chunks (
    player_id  INTEGER NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    cx         INTEGER NOT NULL,
    cy         INTEGER NOT NULL,
    places     TEXT NOT NULL,
    PRIMARY KEY (player_id, cx, cy)
);
