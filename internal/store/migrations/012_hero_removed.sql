-- The hero game is gone (docs/plans/hero-removal.md, 2026-12-22): its tables and columns go, and
-- with them the work reports, which only fed it (the hook sends guild actions only now).
DROP TABLE IF EXISTS reports;
DROP TABLE IF EXISTS card_results;
DROP TABLE IF EXISTS hero_items;
DROP TABLE IF EXISTS hero_passives;
DROP TABLE IF EXISTS maps;
DROP TABLE IF EXISTS fight_log;
ALTER TABLE players DROP COLUMN class;
ALTER TABLE players DROP COLUMN xp;
ALTER TABLE players DROP COLUMN region;
ALTER TABLE players DROP COLUMN public;
-- The reports set each computer's last-seen to the minute; from now on only the day is kept.
UPDATE machines SET last_seen = last_seen - (last_seen % 86400000) WHERE last_seen IS NOT NULL;
