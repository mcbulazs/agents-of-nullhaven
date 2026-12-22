# Guild core · phase 1 — plan (2026-12-22)

Source: `docs/design/guild.md` (2, 3.1, 3.2, 4, 4.1–4.3, 7, 9, 10.1). Goal: the user's own Claude
sessions play the guild for real, on the live site, side by side with the hero game. What a real
day looks like (places per day, how often failures matter, which trees get picked) is measured
here, before limits, loot and staff are designed.

Conventions as in `phase-a.md`: everything runs in Docker (`docker compose run --rm test`), one
commit per task, tests green, results and the user's verdicts into guild.md and memory. Every task
passes the rule check (guild.md 7): never reward working differently, never a tracker, zero agent
tokens, trust by design. The live fight test (`live` container, the laptop's temporary hooks) keeps
running untouched until the user ends it.

## Decided before planning (the user, 2026-12-22)

- Only the user's account, by a per-player switch; the hero game, the colleague and their hook are
  untouched. ~~Old heroes are kept.~~ Changed (the user, 2026-12-22, before G9): switching a
  player to the guild deletes their hero (class, XP, region, items, passives, map); reports stay.
- No daily place limit yet (measure first). Seasons refused. No retiring.
- Trees: one per building, PoE2-like; guild level-ups give points (XP per level grows, no cap); you
  start with the town hall, whose tree unlocks the houses; nothing exclusive; respec costs gold.
- Most places give only XP; loot is rare (phase 1 has none besides XP and gold).
- Places of five pushes on the endless map of the map test (its look and defaults kept).
- The two 10.1 fixes: Infirmary failure nodes work always and more on a failure; Better plate
  smaller, with a cost. Both are already in the test trees and carry over.
- The fight is the fair one of 3.2 (commit 034c40a).

- **Two halves** (the user, 2026-12-22): 1a the engine, then the user's review, then 1b.
- **Run mode: Native** for 1a (the user's pick): Claude builds each task, then one final review on
  the most capable model.
- **Run mode: Native** for 1b too (the user, 2026-12-22).
- **Laptop and Windows** both drive the guild (the user): `tw-hook.sh` and `tw-hook.ps1` get the
  guild mode in 1b.

## Claude's choices (change freely)

- **One health for the whole party at a place.** Each adventurer having its own health would make
  more sessions stronger (guild.md 2: opening more sessions gains nothing).
- **Sessions running at once each fight their own push**, side by side on the lane, each weighing
  one push; the fifth push to finish decides the place. An adventurer is the session's id hashed on
  the machine, never the id itself; its name comes from that hash.
- **The player picks the next place on the map;** with nothing picked, a push goes to the nearest
  open place next to held land.
- **Everything runs on the server in Go:** fight, trees, map generation (ported from the JS with
  parity tests against fixtures the JS writes). The pages draw and send choices; they decide nothing.
- **Starting numbers** (to be measured, not tuned up front): XP for a won place 10, +1 per land out,
  half for a lost one; level n needs 20 + 10·n XP; one point per level; gold 3 per won place, 1 per
  lost one; giving a node back costs 2 gold. The enemy's strength follows distance from home, fitted
  so the measured days' best build wins about 80% at that distance's expected points.
- **No catch-up from past turns, Claude Code only, staff and deeds wait for phase 2** (said before).

## Phase 1a · the engine (server only, nothing visible yet)

Done when: replayed event streams (made-up Claudes, and the live test's real state) play through
the server into stored places, XP, levels and points, with the same results as the JS rules.

- **G1 Fight in Go** (`internal/guild/fight.go`): a port of `guildfight.js`. A node script writes
  fixtures (event streams, stats, traits, seeds → every beat and the result); the Go test matches
  them exactly. `fairtune.mjs` stays the tuner; the JS stays the reference until phase 1 ends.
- **G2 Trees, retuned.** Tree data moves to `trees.json` (written by the test's JS, embedded by Go):
  stats, frontier, refund. A tree tuner (node, on the fast fight) scales node values so every made-up
  Claude's best build at 8/16/24 points is within ~10 points of the others and their builds lean on
  different houses; `treecheck.js` green or the misses written down. Time-boxed: what's still off
  is listed for the user.
- **G3 Map in Go** (`internal/guild/worldgen.go`): a port of `worldgen.js` (chunks, places, links,
  five lands, sight, watchtowers). Parity fixtures like G1. Chunks are made when first seen and
  stored, never regenerated.
- **G4 Store and engine:** migration (guild per player: XP, level, points, gold, nodes; adventurers;
  stored chunks and held places; the open place with its push log). The engine takes one event
  (adventurer, kind, ok), runs it through the fight, ends places, gives XP and gold, levels up,
  moves on. Replay tests.
- **G5 Event endpoint:** `POST /api/guild/event` with the player's existing machine token, only for
  players with the switch on; rate limited; a stream (SSE) of what happened for the page.

## Phase 1b · the hook and the pages

Done when: the user's real sessions move adventurers on the live site, the user picks places and
spends points, and has played a few days.

- **G6 Hook live mode:** `tw-hook.sh` and `tw-hook.ps1` gets an opt-in
  guild mode, set by the installer (`--guild`): per action only its kind, whether it worked and the
  hashed session go out. `work-report.md` and the privacy page say so before it's switched on.
  Golden tests like the report's.
- **G7 Guild page:** the map (from `worldmap.js`), the open place live on the lane (from `live.js`),
  the recap of a decided place, picking the next place.
- **G8 Buildings page:** the town hall and the houses' trees (from `treepage.js`): plan, save,
  give back for gold, through the server.
- **G9 Switch on, deploy, measure:** the user's account switched, the public page hidden for guild
  players, deployed; a few real days; numbers (places a day, pushes, falls, picked nodes) into
  guild.md for the limit and loot design of phase 2.

## Phase 1a results (2026-12-22)

- **G1** (0702d9f): the fight in Go, matched beat for beat against 90 places the JS played; a fight
  stored between any two events plays on the same.
- **Gathering strength changed** (e4fcc0c): it used to grow only a quiet spell's own share (8% of a
  push), so the Quiet tower's main nodes were worth about 1% of a push. Now "the blow after a quiet
  spell X% harder". With no points nothing changes (every Claude still 51–56%).
- **G3** (4e85096): the map in Go, matched against three seeds of 60 places taken each (every
  choice, every reveal, every chunk in the order made). Stored and loaded again it goes on the same.
- **G4** (ab09868), choices made while building:
  - *Sessions at once:* each fights its own push (its own share left, gathered strength, marks,
    fall) against the shared enemy and health. A place is decided when the fifth push **ends**; the
    enemy falls only to that push's last blow. A push still open then is cut, and the rest of that
    turn is a push at the next place (every finished turn is still one push).
  - *Moving on* happens right after a decision, so the page always shows where the guild is going.
    Pointing at a place turns the guild at once if no push has begun at the current one.
  - *The map is loaded only when the guild moves on;* fighting reads only the stored state.
  - *Kept small:* the last 600 beats of the open place, the last 20 decided places, 60 days of the
    tally (places a day, pushes, falls, events: the numbers G9 measures).
  - *Enemy strength:* 0.9 next to the hall, +0.05 per danger step (one step per 260 out). A
    placeholder until real days are measured.
- **G5** (988d11c): `POST /api/guild/event` takes `{"k","ok","s"}` only (unknown fields refused; `s`
  must look like a hash, so a raw session id is refused), the machine's existing token and rate
  limit, only for players with the guild on. `GET /guild/state` (the owner only) and
  `GET /guild/stream` (server-sent events; a slow page misses news, never stalls a hook).
- **Final review (Opus), fixed in ae9e2cd:** thorns stood a beaten enemy up again in the answer to
  the last blow, turning wins into losses (in the JS too; the tree tests had been run with it);
  the stream was cut every 10 s by the server's write timeout; the state could grow without end
  (now: adventurers gone a month give way, at most 200; at most 16 pushes open); "nowhere to go"
  froze the guild; a failed prompt or end is refused; a ninth stream is refused instead of bumping
  another. Left as known: news can reach the page out of order when two events land at once (the
  page reloads the state after a decided place); the guild page rebuilds the map's sight on every
  load (rate limited; cache it if a big guild makes it slow).
- **G2 tuned** (time-boxed): `treetune.mjs` scaled the Weapon hall ×1.3 and the Infirmary ×0.89
  (written into `js/trees.js`, rounded; `trees.json` regenerated). `treecheck.js` after it:
  - no points: every Claude 48–53%;
  - 24 points: all checks pass (every best build 80–90%, Claudes lean on different houses, a
    Claude's own build suits it best, Better plate in 2 of 6);
  - 8 and 16 points: **still off.** The measured days and the failer, growing node by node, walk
    into the Infirmary (Hot broth, Bitter tonic: good per point early, nothing after) and win only
    32–43% where the others win 76–90%. With the best build anyone found they'd be fine (the tuner's
    score), so it's a trap in the tree's shape, not in the numbers: early Infirmary nodes need a
    road onward, or less pull. To fix in the real, bigger trees; a real player also sees the tree,
    unlike the greedy search.

## Phase 1b results (2026-12-22)

- **G6** (hook guild mode): `TW_GUILD=1` and `TW_SALT` (a random key made by the installer,
  kept across installs) in `hook.env`; `install.sh --guild` / `install.ps1 -Guild` also hook
  `PostToolUse` and `PostToolUseFailure`. Each action goes out at once, before the report's
  2 s wait; a tool call sends no report. Choices made while building:
  - *A shell command that only reads is a look*, judged the way the report judges it (the live
    test counted every shell command as a strike). Closer to the design table in guild.md 4.
  - *The session is hashed with a key that never leaves the machine*, not plainly: reports still
    carry the raw session id, and a plain hash of it could be matched on the server.
  - *Quiet comes from the server:* no hook fires while Claude thinks, so before each action the
    engine plays the silence since that adventurer's last one as quiet beats (12 s, then slower,
    at most 8, as in the live test). They arrive with the next action; the page can show a
    gathering adventurer in the meantime.
  - *An interrupted tool call sends nothing*, as in the live test.
  - Golden file `hooks/testdata/golden/guild.jsonl`, the same for bash and PowerShell; the secret
    planted in every input never shows up, and no action carries the session id.
- **G7** (guild page, `/guild`): the lane on top (the live test's drawing, playing the Go engine's
  beats from `/guild/stream`), level, XP, gold and points, the map (the map test's drawing), the
  places decided and the adventurers. Files in `internal/guildui/static` (embedded, served from
  `/guild/v/<version>/`); `worldgen.js` and `engine.js` are byte copies of the map test's (a test
  keeps `worldgen.js` equal, so the Go parity fixtures still cover it). `POST /guild/target`
  (same-origin, strict JSON) points the guild; a guild player's top bar shows the guild's tab.
  Choices made while building:
  - *The page never makes land:* a chunk depends on the chunks made before it, so the page could
    draw a different map than the server's. `/guild/state` now sends the stored chunks; places
    under the fog keep only position, paths, land and a tower's or stronghold's shape.
  - *One party on the lane:* the sessions share the guild's health, so one hero stands for them
    and each line names the adventurer acting. Several heroes on the lane is for later.
  - *Recap after an absence:* the number of actions since this browser last looked, the latest
    places decided, the open place, and a playback of its key beats.
  - *Clicking a place in the fog's shapes does nothing yet* (the server only takes seen places).
  - `tools/guilddemo` (a throwaway server with two made-up sessions, `/demo` signs in) and
    `tools/shot/guild.mjs` (desktop and phone smoke test) — both pass.
  - Seen: place names repeat a lot ("Sunken Ford" twice in view). worldgen's name lists are
    short; to widen in the real game (changing them changes the parity fixtures).
- **G8** (buildings page, `/guild/buildings`): the trees test page's tree (tabs, chain planning,
  undo, cancel, hover tips), with the guild's real level, points and gold; Save sends the build to
  `POST /guild/trees` (same-origin, strict JSON), where `SaveTrees` checks it (hangs together, fits
  the points, gold for each node given back: 2). `trees.js` is a byte copy of the test's (kept
  equal by a test, like `worldgen.js`). Dropped from the test page: the points slider, the enemy
  slider and "Play 300 places" (real places decide now). Seen: gold piles up (36 after 60 made-up
  turns) with only giving back to spend it on; its use is still open (guild.md 3.1). On a phone
  the tree's labels are small.
- **G9, the code** : `tokenworks guild <player> [on|off]` switches a player; a guild player's
  `/hero` and `/hero/me` lead to `/guild` (the hero is kept, the account page stays), their public
  page is a 404 and they're left off the start page's list, the account page drops "Public or
  private", and its install commands carry `--guild` / `-Guild` with a line on what that sends.
  Still to do by the user: deploy, switch the account on, install the hook with the switch on the
  laptop and the PC, then a few real days measured.
- **Final review (Opus), fixed:** the privacy text said less was kept than is (each session's
  first and last time, when places were decided; and a hashed session could be paired with its
  report by arrival time); now said plainly in work-report.md and on the account page. An action
  arriving after its turn's end (hook calls race) opened a push that never happened: outside a
  turn only a prompt counts now. **Quiet is capped at 2 beats before a tool's action** (the gap
  holds the tool's own run and any wait for a permission prompt or a question: how fast you answer
  mustn't count, rule 7); up to 8 before an end. A re-created adventurer starts with its last
  time set. A plain reinstall takes the hook off the tool events. Left as known: hero fight URLs
  still open for guild players by direct link; the fog's places can be worked out from the seed
  in the browser (a spoiler on one's own map, not a leak).
