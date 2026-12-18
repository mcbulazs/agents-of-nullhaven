-- stale = 1: the event arrived after a newer open or close of its session (hooks are
-- sent in the background and can arrive out of order). It still counts as work, but
-- the factory ignores its lifecycle effects (a late Stop doesn't ship, a late
-- SessionEnd doesn't remove the port).
ALTER TABLE events ADD COLUMN stale INTEGER NOT NULL DEFAULT 0;
