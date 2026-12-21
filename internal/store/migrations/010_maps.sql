-- The map (docs/plans/phase-a.md step 10): one JSON document per player (internal/world's
-- State): places found and taken, where the hero is sent, the finds in waiting. Turns are in it
-- as hashes only. A player without a row gets one, from players.region and card_results, the
-- first time their map is opened; card_results gets no new rows after that.
CREATE TABLE maps (
    player_id  INTEGER PRIMARY KEY REFERENCES players(id) ON DELETE CASCADE,
    state      TEXT NOT NULL
);
