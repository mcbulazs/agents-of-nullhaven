-- A reason to come back (docs/plans/phase-a.md step 7): the top region a hero has opened (an
-- index into internal/fight's regions; 0 is the first) and its passives, one per class and
-- passive level (nth: 0 at level 5, 1 at level 10). No times, like the fight results.
ALTER TABLE players ADD COLUMN region INTEGER NOT NULL DEFAULT 0;

CREATE TABLE hero_passives (
    player_id  INTEGER NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    class      TEXT NOT NULL,
    nth        INTEGER NOT NULL,
    passive    TEXT NOT NULL,
    PRIMARY KEY (player_id, class, nth)
);
