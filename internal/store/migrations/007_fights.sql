-- Playable cards (docs/plans/phase-a.md step 6): the hero's class and XP, its items, and which
-- cards have been fought. A card is a report's turn (session, turn): it can be fought once.
-- Results carry no time: nobody, the owner included, needs to know when a fight was played.
ALTER TABLE players ADD COLUMN class TEXT;
ALTER TABLE players ADD COLUMN xp INTEGER NOT NULL DEFAULT 0;

-- One item per slot, as the fight page's items.js makes it (JSON).
CREATE TABLE hero_items (
    player_id  INTEGER NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    slot       TEXT NOT NULL,
    item       TEXT NOT NULL,
    PRIMARY KEY (player_id, slot)
);

CREATE TABLE card_results (
    player_id  INTEGER NOT NULL REFERENCES players(id) ON DELETE CASCADE,
    session    TEXT NOT NULL,
    turn       TEXT NOT NULL,
    win        INTEGER NOT NULL,
    PRIMARY KEY (player_id, session, turn)
);
