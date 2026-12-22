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
