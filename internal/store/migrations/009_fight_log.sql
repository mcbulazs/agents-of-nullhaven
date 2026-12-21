-- The fight log: one anonymous entry per fought card for balancing (what the hero brought,
-- the choices, how each room went, the result), JSON from the fight page. No player, no card,
-- no time. Read with `tokenworks fightlog`.
CREATE TABLE fight_log (
    id    INTEGER PRIMARY KEY,
    entry TEXT NOT NULL
);
