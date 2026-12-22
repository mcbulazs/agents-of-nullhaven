# Hero removal — plan (2026-12-22)

The user, 2026-12-22: "the hero thingy is completely scrapped", before the guild is deployed (G9
of `guild-p1.md`). Decided: the colleague leaves the test (their account stays, nothing is
played); the hero code goes now; the work reports stop (the guild doesn't read them); Native.

Kept: accounts (GitHub sign-in, computers and tokens, leaving), the guild, the shelved factory
game (dev only, untouched), the prototypes in `proto/` (the guild's JS copies come from there).

Claude's choices (change freely):
- **The hook's only job is the guild now.** Installing it is the opt-in: the installer always
  writes guild mode (`--guild` / `-Guild` still accepted, no longer needed). A hook sends nothing
  without `TW_GUILD=1` and its key, so an old install stays silent. `--report` and `--dump` stay as
  local tools that print and never send.
- **The account page moves to `/account`.** Signed in: `/` and every old `/hero…` address go to
  `/guild` for a guild player, else to `/account`, which says the game is being rebuilt and the
  player isn't in the current test.
- **Dropped by migration 012:** the tables `reports`, `card_results`, `hero_items`,
  `hero_passives`, `maps`, `fight_log`, and the players' `class`, `xp`, `region`, `public`.

Tasks, one commit each, tests green:
- **H1 Hook and installers:** no reports sent; guild mode always on from the installers; golden
  tests and `work-report.md` (becomes "what the hook sends": the actions only) follow.
- **H2 Server:** the hero pages, fights, map, public page and `/api/reports` go; `/account`;
  redirects; `internal/fight`, `encounter`, `world`, `turns` deleted.
- **H3 Store:** migration 012; the hero and report store code goes.
- **H4 CLI, tools, docs:** `bind`, `cards`, `fightlog` go; `tools/fightdemo` and the hero smoke
  tests go; README and `game-loop.md` say what's left.
- Then the final review on the most capable model.

## Results (2026-12-22)

- H1 (f18e97c), H2 (bf06ce8), H3 (9242e68), H4 (this commit): done as planned. Also went: the old
  battle prototype the live site served at `/proto/` (hero material), the installer's "send your
  last turns" question, the debug page's report table. A computer's "last heard from" now comes
  from guild actions, kept to the day only.
- Final review (Opus): nothing serious. Fixed: migration 012 also cuts the computers' old
  last-seen times to the day, a deleted player's machines lose theirs; the installers survive a
  `SessionEnd` entry with no `hooks`; docs that still mentioned `/proto/` and reports.
