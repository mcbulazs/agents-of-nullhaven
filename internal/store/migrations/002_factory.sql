-- The factory: one row. world is the simulation state as JSON (grid, pieces, items,
-- sessions, shipped totals). event_cursor is the last events.id the factory has
-- applied, so a restart never counts an event twice or skips one.
-- inventory, credits and rp belong to the game loop (P4) and start empty.
CREATE TABLE factory (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    version       INTEGER NOT NULL,
    tick          INTEGER NOT NULL,
    event_cursor  INTEGER NOT NULL,
    world         TEXT NOT NULL,
    inventory     TEXT NOT NULL DEFAULT '{}',
    credits       INTEGER NOT NULL DEFAULT 0,
    rp            INTEGER NOT NULL DEFAULT 0,
    saved_at      INTEGER NOT NULL
);
