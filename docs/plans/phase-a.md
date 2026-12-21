# Phase A · the cheap test — plan

Source: `docs/design/game-loop.md` draft 2 (sections 1, 2, 3.1, 3.2, 4.1, 10, 11). Goal: in about
two weeks, before building the real game, prove that the agent link feels true and the fights
are fun. **Stop rule** (10): if the card reasons don't feel true, or nobody returns unprompted on
day 5/10, change the core or stop.

Builds nothing from the shelved factory (`core-loop.md`, `internal/sim`, the factory UI, the
"[SHELVED]" Penpot pages) and changes none of it. Conventions carry over: everything runs in
Docker (`docker compose run --rm test`), one commit per task, tests green. Results and the
user's verdicts go into game-loop.md (new section 12 · Phase A results) and memory; one commit
per step at least.

Every task passes the rule check (game-loop.md 7): never reward working differently, never a
productivity tracker, zero agent tokens, trust by design.

## Decisions (made while planning, change freely)

- **Run mode: Native** (user's pick, 2026-12-19): Claude builds each step, then one final
  review per step on the most capable model.

- **The report is built from the transcript at Stop** (Claude Code writes every tool call,
  error, subagent and token count to `~/.claude/projects/<key>/<session>.jsonl`). The hook
  reads the transcript since the turn's prompt and sends one report. This replaces the
  per-tool-call events: fewer hooks (Stop, UserPromptSubmit, SessionEnd), far less sent (no
  tool names, no per-call times), and the same parser serves the history import (step 4) and
  the dry-run/dump. User's OK, 2026-12-19.
- **Report v1 fields** (all counts, nothing else): `v`, `agent` ("claude-code"), `machine`,
  `session`, `turn` (the prompt record's uuid: the dedupe key), `start`, `end`, `calls`
  {`look`, `do`, `other`} split further as `read`, `search`, `web`, `edit`, `shell`, `agent`,
  `other`; `failed`; `subagents` (runs) with their calls folded into `calls`; `tokens` {`in`,
  `out`, `thinking`} or absent; `interrupted`. The **folder name is no longer sent** (the
  game doesn't need it). Tool → group mapping lives in the hook (tool names never leave the
  machine); MCP and unknown tools → `other`.
- **Tokens:** per assistant message, deduplicated by `message.id` (one message is split over
  several records with the same usage). `in` = input + cache creation + cache read.
- **Interrupted turns:** UserPromptSubmit and SessionEnd also send the previous turn's report
  (marked `interrupted` if it had no Stop). The server ignores duplicates by (session, turn),
  so the hook keeps no state.
- **Thinking signal without tokens** (the old event log has none): tool calls per minute of
  turn time, low = thinking; a turn with no tools is all thinking. With tokens: output +
  thinking tokens per tool call.
- **Prototype tech:** one static page (HTML + canvas + plain JS modules) in `proto/battle/`,
  served by an `nginx:alpine` container (compose profile `proto`, port 8089); the fight
  engine is a pure, seeded JS module so the same code runs headless in a `node` container for
  the balance checks.

## Step 1 · Work report v2

Done when: dry-run prints a correct report for a real turn on both machines, the server stores
reports, and a week of dumped reports has the fields checked (failures, subagents, tokens).

- **A1.1** `docs/design/work-report.md`: schema v1, field by field, with what is never sent.
  The page a colleague's security team would read.
- **A1.2** bash: `tw-hook.sh` builds the report with jq. Modes: hook (stdin, silent, async
  send), `--dry-run` (stdin, prints instead of sending), `--report <transcript>` (prints the
  last turn), `--dump [days]` (prints every turn of every local transcript, sends nothing).
  Golden-file test: trimmed real transcripts in `hooks/testdata/` (secrets planted, as today)
  → expected reports; covers subagents, failures, a no-tool turn, an interrupted turn, split
  usage records, a format it doesn't know (must send no tokens rather than wrong ones).
- **A1.3** PowerShell: the same in `tw-hook.ps1`, passing the same golden files.
- **A1.4** Server: `POST /api/reports` (strict schema, 4 KiB, machine token), migration 004
  `reports` table, dedupe by (session, turn), delete after 30 days in the sweeper, reports on
  `/debug`. `/api/events` keeps working until both machines switch.
- **A1.5** Switch the laptop's hooks (settings.json: 3 hooks) and give the user the PC change.
  Run `--dump 7` on the laptop; on the PC the user runs one command that writes the dump to
  `~/claude-sync/aon/dump-pc.jsonl` (Syncthing brings it over). A small summary script prints
  per machine: turns, share with failures / subagents / tokens, odd values. Findings → 12.
- **A1.6** Plugin check: can a Claude Code plugin ship our hooks (all three events, Windows
  too), where does the token go, is it one command? Written up in game-loop.md (open question
  5), no build.

## Step 2 · Encounter generator, text only

Done when: a week of real cards prints with reasons and the personality dot, each kind lands
at 15–35%, and the user says the reasons read as true (or what's off).

- **A2.1** `internal/encounter` (pure, no clock): a `Turn` (the report's numbers) → four signal
  shares → compare with the hero's own last 14 days → kind (furthest above normal), variety
  floor ~10% seeded from the turn's numbers, a blend twist when the second signal is also
  high, helpers from subagents, one-line reason. Table tests.
- **A2.2** Personality: the two axes (Look↔Do, Deliberate↔Quick) as a 14-day moving average,
  corner name (Tactician, Scout, Brawler, Reckless, Balanced), plain-words tendencies.
- **A2.3** Turns from the store: reports when present, else the old event log assembled into
  turns (prompt → Stop, 10-minute silence, subagent calls folded in).
- **A2.4** `tokenworks cards --since 2026-12-18` (read-only on a copy of the db): every card
  with its reason, a share table per machine and per week with the 15–35% check, and an ASCII
  personality chart with the dot's daily trail.
- **A2.5** Run on the real log; the user reads a day of cards against what they remember; tune
  the thresholds once. Verdict → 12.

## Step 3 · Auto-battle prototype (throwaway)

Done when: the user has played the Boss and the Swarm and can say whether the kinds feel
different and whether the choices matter.

- **A3.1** `proto/battle/` + compose service. Fight engine (pure, seeded): hero (3 classes),
  stance, 2 potions, personality sliders (the two axes) that drive when the hero attacks, uses
  its ability and drinks. Plain shapes, damage numbers, side view.
- **A3.2** The Boss: a telegraphed pattern (wind-up, shield, enrage), the player's one real
  choice is when to fire the big ability; a Resolve button that plays the rest with defaults.
- **A3.3** Headless check (node): good timing vs Resolve vs careless timing, win rates per
  class × personality corner. Must hold: good > Resolve ≥ careless.
- **A3.4** Pick 1 of 3 items after a win (stat items, two epic effects, one trait), a short
  run of fights so the build is felt.
- **A3.5** The Swarm: many weak enemies, the choice is when to fire the one area attack. Same
  headless check; win rates of Boss and Swarm within ±5%.
- **A3.6** The user plays both; verdict (kinds differ? choices matter? glance or play?) → 12.

## Step 4 · Prepare the colleague test

Done when: a colleague can run one install command, say yes or no to the history, and open a
page that shows their hero and first cards; the prototype is reachable; the test note exists.

- **A4.1** Installer (`install.sh`, `install.ps1`; or the plugin if A1.6 says yes): writes the
  config, adds the hooks, asks "Send your last few turns so your hero starts with cards?
  [y/N]" and on yes sends the last 3 turns' reports (via `--report`).
- **A4.2** Minimal player page (no accounts yet: a private link per player, made by `grant`):
  the hero's personality dot and tendencies, the cards with reasons, a "My data" list of every
  report as sent, a "delete my data" button, who runs the server.
- **A4.3** Deploy: the game server and the prototype on the homelab behind the tunnel; the
  user runs the server commands (given as a list). Ask about adding it to the dashboard.
- **A4.4** `docs/design/colleague-test.md`: the invite text, the install steps, what to ask on
  day 5 and day 10, what counts as passing the stop rule.

## Step 5 · Accounts: sign in with GitHub
Why (user, 2026-12-20, after deploying): a private link in a config file is no front door for a
page people should come back to on their own. Pulled forward from phase B (game-loop.md 11:
"sign-in by GitHub/Google or an email link"). User's picks: **GitHub sign-in**, **sign in
first** (the invite makes the account, the page adds computers), **page links dropped**.
**Changed 2026-12-21 (user): no invites at all.** The first GitHub sign-in makes the hero; see
game-loop.md 12.

Done when: a colleague opens their invite link, signs in with GitHub, lands on their hero, adds
a computer with the one-time command the page shows, and finds the page again later from
aon.bulazs.com with "Sign in with GitHub". No `/p/` links remain.

Design:
- **GitHub OAuth app** (the user makes it: callback `PUBLIC_URL/auth/github/callback`), keys
  `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET` in `.env`. No scopes: only the public profile. The
  server keeps the GitHub user **id** (the key; logins can be renamed) and **login** (shown as
  "signed in as @x"). The GitHub access token is used once and never stored. GitHub endpoints
  are fields, so tests run against a fake GitHub (httptest).
- **Sign-in flow:** `GET /login` sets a short-lived `aon_state` cookie (random, HttpOnly,
  10 min) and redirects to GitHub; `GET /auth/github/callback` checks state against the
  cookie, exchanges the code, reads `/user`, then: a known GitHub id → signed in; an unknown
  one with a pending invite cookie → the invite is spent, the player gets that GitHub id;
  otherwise "This server is invite-only" (nothing stored).
- **Invites:** `tokenworks invite <name>` prints an invite **link** `PUBLIC_URL/invite/aon_…`
  (7 days, one use). `GET /invite/<code>` only shows the page with "Sign in with GitHub to
  join" and sets an `aon_invite` cookie (10 min); nothing is spent on GET (link previews). An
  invite for an existing player with no GitHub id binds that hero (this is how the operator
  keeps their own hero); an invite for a player who already has one is refused by the CLI.
- **Logins:** table `logins` (the name `sessions` is the agent sessions): token hash, player,
  created, expires (30 days, sliding on use, refreshed at most once a day). Cookie `aon_s`:
  HttpOnly, SameSite=Lax, Secure when the base URL is https. `POST /logout` deletes the row.
- **Pages:** `GET /` shows the home page with "Sign in with GitHub", or redirects a signed-in
  player to `/hero` (in DEV, `/` stays the factory SPA; `/hero` works there too). `/hero` is
  today's player page plus **My computers**: each machine with its last report time and
  "Remove" (revokes its token), and **Add a computer**: a one-time install code
  (`aoc_…`, 1 hour, one use) shown with the bash and PowerShell commands.
- **Public or private hero** (user, 2026-12-20: hiding everything is too much): a checkbox
  on `/hero`, "Show my hero to everyone", **off by default**. A public hero has a page at
  `/h/<name>` and is listed on the home page (alphabetical; no counts, no "last active"). The
  public page shows the hero only: name, class, personality chart and tendencies. Never the
  cards, report counts, dates or computers: those say how much and when someone works
  (game-loop.md 7). Private: `/h/<name>` is a 404, the same as a name that doesn't exist.
- **Every POST from a page** (logout, add/remove a computer, delete reports, leave) needs the
  login cookie and an `Origin` equal to the base URL (`Sec-Fetch-Site: same-origin` also
  accepted); otherwise 403. Leave also deletes the player's logins and invites.
- **Installer:** `/api/join` takes install codes (not invites) and answers `{machine, token}`;
  the installer prints "Your hero: <base> (sign in with GitHub)" instead of a page link; no
  `TW_PAGE` in hook.env. Rate limits: the joins limiter covers `/login`, the callback and
  `/invite/`.
- **Migration 006:** players + `github_id INTEGER UNIQUE`, `github_login TEXT`, `public INTEGER NOT NULL DEFAULT 0`; tables
  `logins` and `install_codes` (player, code hash, created, expires, used); `UPDATE players SET
  link_hash = NULL` (the column stays, unused: SQLite can't drop a UNIQUE column). Pending
  invites stay valid (they become sign-up invites).
- **Rules check (game-loop.md 7):** GitHub sign-in adds an identity but nothing about the work;
  the page says what is kept (GitHub id and login) and Leave deletes it. Nothing about when a
  player signs in or opens the page is logged (the day 5/10 answers stay asked, not logged).

Tasks (commit each, tests green in `docker compose run --rm test`):
- **A5.1** Migration 006 and store: players by GitHub id, bind on invite, logins (create,
  look up and slide, delete), install codes (create, spend into a machine), remove a machine;
  drop the link functions. Store tests.
- **A5.2** GitHub OAuth client (`internal/ghauth`): authorize URL, code exchange, `/user`;
  timeouts; tested against a fake GitHub.
- **A5.3** Server sign-in: `/login`, callback, `/invite/{code}`, `/logout`, the login
  middleware, the Origin check, `/` and `/hero`; `/p/` routes removed. Server tests with the
  fake GitHub: invite → sign up, return visit, invite-only refusal, bad or missing state,
  expired and spent invites, logout, another player's data unreachable, cross-site POST refused.
- **A5.4** Hero page: My computers (remove) and Add a computer (install code + commands);
  the public checkbox, `/h/{name}` and the public list on the home page (tests: private
  is a 404, the public page carries no cards, counts or dates); templates; screenshot check
  desktop and mobile.
- **A5.5** Installer and `/api/join` on install codes, no page link; installer tests (bash and
  pwsh) updated.
- **A5.6** CLI (`invite` prints the link and refuses a bound player, `link` removed, `players`
  shows the GitHub login), serve.go reads the GitHub keys; colleague-test.md (OAuth app setup,
  `.env` keys, new invite text and flow), game-loop.md 12, memory. Then the final review on
  the most capable model, the deploy commands, and the user rebinds their hero with
  `tokenworks invite bulazs`.

## Step 6 · Playable cards
Why (user, 2026-12-21, after the first colleague joined): "they can't play yet". Phase A tested
the cards and the fights apart; nobody comes back for two separate halves. Now each card is a
fight with your own hero, and what you win stays. User's picks: Explore and Waves cards **play
as Boss and Swarm for now**; wins give **XP, levels and loot**; **a very basic lane look**;
**class picked before the first fight**, changeable later.

Done when: on /hero each unplayed card has a **Fight** button; the first press asks for a class;
the fight plays in the lane staging with the player's hero (class, personality, level, items),
stance and potions before, the one choice during, Resolve any time; the end screen gives XP, and
a win offers 1 of 3 items; level, class and items are kept on the server; every card plays once.

Design:
- **Cards → fights:** every card from the player's reports (the ones /hero lists) can be fought
  once. Boss → Boss, Swarm → Swarm, Explore → Boss, Waves → Swarm (the card says "plays as a
  Boss fight until Explore fights exist"). The real Explore and Waves fights are a later step.
  So no work shape gets fewer or worse fights (rule 7).
- **The engine stays JavaScript:** `proto/battle/js/engine.js` and `items.js` move to a
  served folder of the game server (embedded, e.g. `internal/server/static/fight/`), shared by
  the fight page and the node balance check. The browser runs the fight; the server hands out
  the seed and stores the result. **The client is trusted** (no leaderboard, nothing to gain
  but your own hero): the server checks the shape of what it gets (a known card of this player,
  not fought yet, a win or loss, an item within the bounds `items.js` can roll at that level)
  and nothing more.
- **Seed** per card: derived from the card's turn id and the player (stable: a reload replays
  the same fight; the result is only taken once).
- **Hero state** (new): class (blade, bow, spark), XP, level, items by slot (5 slots, one item
  each, JSON as `items.js` makes it). Level curve aimed at game-loop.md 5.0's targets scaled to
  what exists: about 2 cards per level early, slowing gently (exact table: A6.2, checked by the
  node check). A loss gives half XP and no loot (4.1).
- **Difficulty:** enemies scale with the hero's level so a Resolve fight wins about 70% with a
  matching build (the prototype's tuned point); stance (Careful, Steady, All-in) and 2 potions
  picked before each fight; no regions yet.
- **The look, very basic:** the lane staging (hero on the left, enemies out of the null on the
  right) with the sprites already in `proto/battle/art/lane/` (blade, spark, warden, mite,
  backdrop layers), simple hit and damage-number effects, the telegraphs drawn in code (intent
  icon, timing bar, exposed and shield glows). The **Bow** uses a plain stand-in (the blade or
  spark sprite tinted, or a code-drawn figure) until it has art. No sound needed.
- **CSP:** the fight page needs `script-src 'self'` (and `connect-src 'self'` for the result
  POST); only that page gets it, the other pages keep `default-src 'none'`.
- **Rule 7 on the public page:** level, XP, items and fights played grow with how many cards a
  player gets, which is how much their agent works. The public hero page and the home list stay
  as they are: name, class picture allowed, personality, corner, tendencies; **never level, XP,
  items or counts**. "N fights waiting" and the hero's level show only on the owner's /hero.
- **Deleting:** "Delete my reports" also deletes the card results (the fights waiting go with
  them); Leave deletes the hero state. Reports still expire after 30 days, and an unplayed card
  goes with its report.

Tasks (commit each, tests green in `docker compose run --rm test`):
- **A6.1** Migration 007 and store: hero state on players (class, xp, level), `hero_items`
  (player, slot, item JSON), `card_results` (player, session, turn, win; unique per card);
  functions to read the hero, set the class, record a result once (XP and level in the same
  transaction), equip an item; delete with reports and with Leave. Store tests.
- **A6.2** Game rules in Go: XP per win and loss, the level table, item bounds per level (the
  same numbers as `items.js`), the card → fight mapping and the seed. Tests, and the node check
  extended to run whole careers (levels and loot) so the 70% point holds as heroes grow.
- **A6.3** Server: `POST /hero/class`, `GET /hero/fight/{card}` (the page with the hero and
  fight setup as JSON in a data attribute), `POST /hero/fight/{card}/result` (win or loss, the
  chosen item) → new XP, level, items; same-origin and signed-in checks; a card of another
  player or one already fought → 404/409. The engine files served from the embedded folder.
  Tests.
- **A6.4** The fight page: very basic lane view over `engine.js`, class pick on the first
  fight, stance and potions, the one choice, Resolve, the end screen with XP and the 1-of-3
  pick. Playwright smoke test (plays a Boss and a Swarm to the end, no page errors, screenshots
  at desktop and mobile widths).
- **A6.5** Hero page: a Fight button on each unplayed card, the result on fought ones, "N fights
  waiting", class (change it), level and XP bar, equipped items. Public page and home list
  checked unchanged (tests assert no level, XP or item text there).
- **A6.6** Docs (game-loop.md 12, colleague-test.md what to tell players, README), memory, then
  the final review on the most capable model, push, deploy note.

## Step 7 · A reason to come back
Why (user, 2026-12-21, after step 6 went live): "the game is still pretty flat so I don't think
anyone is gonna come back". Every card is the same standalone fight with no goal, and levels
only grow numbers; a "nobody returned" result now couldn't tell a weak agent link from a thin
game. So before the day-5/day-10 count starts, the cheapest pieces of game-loop.md 5.0: a goal
(regions behind gatekeepers), a real choice per card (top region or one below), and something
new at levels 5 and 10. User's picks: **3 regions, each card in the top unlocked one or the one
below**; **class passives, 1 of 3 at levels 5 and 10**; **no nudge** in Claude Code (an async
hook's message would reach the agent, not the player; a sync Stop hook could show it, but the
user said no).

Done when: the hero page shows the region ladder and the next gatekeeper; a card's fight page
offers the top region or the one below, and the gatekeeper; beating a gatekeeper opens the next
region; at levels 5 and 10 the hero page asks for 1 of 3 passives, which change the fight;
the career check holds the targets below.

Design (choices made from game-loop.md 5.0; change freely):
- **Regions** (names and numbers in `rules.json`, shared by Go and the career check), each a
  band of enemy levels: **1 The Green Margin** (levels 1–5), **2 The Deprecated Road** (5–10),
  **3 Null's Edge** (10 and up, no cap until more regions exist). Enemy level = the hero's
  level held inside the region's band, so the top region keeps pace (the step 6 curve, ~65–75%
  on Resolve) until the hero outgrows it; one region below is the easy option (~90%), with
  weaker loot. Loot rolls at the enemy level, so the top region drops better items.
- **Gatekeepers:** a Boss fight at the region's top level plus a margin (one per region:
  Warden of the Margin, the Deprecated Knight; Null's Edge has none yet). Any card can be spent
  on it, whatever its kind (5.0: never gated on a kind); a loss spends the card as usual (half
  XP), try again with another. A win opens the next region and gives loot. The page shows the
  level it's meant for; it's never locked.
- **Passives:** at levels 5 and 10, pick 1 of 3 per class (6 per class, 18 in all; engine
  rules, no new buttons, e.g. Blade: Cleave also hits the next enemy; Bow: the first shot
  crits; Spark: Flare charges faster). Kept per hero; a class change keeps the picks of the
  new class empty until chosen (picks are per class). Not picking doesn't block fighting.
- **Server checks** (client still trusted): the region is unlocked, the gatekeeper is the
  current one, the item fits the enemy level of the region fought, a passive is one of the
  three for that class and level and not already picked.
- **Look:** each region tints the backdrop; each gatekeeper is the Warden sprite recoloured.
- **Rule 7:** regions opened and passives grow with cards, so with work: owner's /hero only;
  public pages and the home list stay unchanged (tested).
- **Deleting:** Leave deletes regions and passives; Delete my reports keeps them (like XP).

Tasks (commit each, tests green):
- **A7.1** Rules: regions, gatekeepers and passives in `rules.json` and the engine (passives in
  `heroStats` and the fight); Go mirror (regions, enemy level, gatekeeper level, passive
  lists); item check at the enemy level. The career check plays the ladder (top region, the
  gatekeeper once at its level, random passives) and checks: top region 60–80% on Resolve,
  one below at least 85%, region 2 open around level 5 and region 3 around level 10,
  corners within 12 points per class. Tests.
- **A7.2** Store: migration 008 (players.region, `hero_passives`); recording a gatekeeper win
  opens the next region in the same transaction; pick a passive once; deleted on Leave. Tests.
- **A7.3** Server: fight data gains the region choices and the gatekeeper; the result body
  gains `region` and `gate`, checked; `POST /hero/passive`; hero page: region ladder, next
  gatekeeper, passive pick, passives shown. Tests (including public pages unchanged).
- **A7.4** Fight page: choose the region or the gatekeeper before Start, tinted backdrop and
  gatekeeper sprite, passives in the hero, "Region opened" on the end screen. Smoke test plays
  a top-region card, a lower-region card and a gatekeeper.
- **A7.5** Docs (game-loop.md 12, colleague-test.md), memory, final review on the most capable
  model, then ask before pushing.

## Step 8 · Explore and Waves fights
Why (2026-12-21, while colleagues test): half the cards still play as a Boss or Swarm fight in
disguise. game-loop.md 3.1 and 4.1 want each kind to ask for a different skill, or a card is
"just a ticket" and the agent link stays cosmetic, which is what the test measures. User's
picks: **Explore = 3 forks, then a guardian**; **Waves = 4 waves, 1 of 3 buffs between**;
**twist rooms now, simply**; **two new enemies** (FLUX), rooms joined by a short fade.

Done when: Explore and Waves cards play their own fights (the "plays as a Boss fight" note is
gone); twists add a room or wave of their kind; Resolve plays any of them with default choices;
the career check holds every kind's win rate within ±5 points of the others for every class
and personality (3.1), and the step 7 targets still hold.

Design (choices made from game-loop.md; change freely):
- **One run, several rooms:** the engine's fight becomes a run of rooms, each a fight of the
  existing kinds (a Boss-like or a Swarm-like room, scaled) or a pause with a choice. HP,
  potions and charge carry over between rooms; a lost room loses the run. The player's input
  grows from "fire" to "fire, or pick option i" at a choice. Gatekeepers stay plain Boss fights.
- **Explore:** the hero walks three forks; each shows two doors and what's behind them:
  **Ambush** (a small fight, then a free Shrine), **Rest** (heal 30%), **Shrine** (a buff for the
  rest of the run), **Shortcut** (skip the next fork). Then the **guardian**, a mid-size boss
  with the Boss's telegraphs (wind-up, exposed, shield) but less HP. Win = the guardian falls.
  The choice is HP now against strength for the guardian. Resolve takes Rest below half HP,
  else Shrine.
- **Waves:** four waves, HP carried over: mites, then mites with **brutes** (a slower, tougher
  Swarm enemy that winds up a heavy blow), the last wave the biggest. After waves 1–3 pick 1 of
  3 buffs for the rest of the run (e.g. +15% damage, heal 25% now, the ability charges 25%
  faster, thorns: blows hurt the attacker). Every wave gets its Nova back: the one choice in a
  wave stays "when". Resolve takes the first buff offered.
- **Twists:** a card's twist adds one room of its kind: in Explore one fork's door becomes a
  Swarm or Boss room (shown on the door); in Waves one wave becomes a swarm pack or a mini-boss;
  a Boss card with a Swarm twist starts with a pack, a Swarm card with a Boss twist ends with a
  mini-boss. The twist never makes a run longer by more than one room.
- **Equal pay (3.1):** every kind gives the same XP and loot as now. No extra items from Explore
  rooms; Shrines and buffs last only for the run.
- **Art:** FLUX + `bake_lane.py`: a null brute (Waves) and an Explore guardian, a campfire (Rest)
  and a shrine prop; doors drawn in code. Between rooms the hero walks off to the right and the
  next room fades in.
- **Seeds:** as now (player + card); room order, doors and buffs come from the seed, so a
  reload replays the same run.

Tasks (commit each, tests green):
- **A8.1** Art: the brute, the guardian, the campfire and the shrine, baked into
  `internal/fight/static/art/` (sheets with frames for the two enemies).
- **A8.2** Engine: runs of rooms; Explore (forks, rooms, guardian), Waves (four waves, brutes,
  buffs), twists; the choice input; Resolve's defaults. Node tests: determinism, every room
  type reachable, Resolve finishes every kind.
- **A8.3** Balance: the career check plays all four kinds (and twists) and checks them within
  ±5 points per class and personality; retune until it and the step 7 checks pass.
- **A8.4** Server: Explore and Waves map to their own fights, the twist goes to the page; the
  result is unchanged. Tests.
- **A8.5** Fight page: door and buff choices (buttons, Resolve picks the default), room
  transitions, the new sprites and props, the brute's wind-up and the guardian's telegraphs.
  Smoke test plays an Explore, a Waves and a twisted card to the end.
- **A8.6** Docs (game-loop.md 12, colleague-test.md), memory, final review, ask before pushing.

## Step 9 · A cosy guild hall (UI)
Why (2026-12-21): the user wants the site to feel like a game: "a better page layout,
multipages, submenus, some art". User's picks: **game tabs + an Account menu**; a **cosy
wooden fantasy look** ("wooden things and notes"); art: **hero portraits, region banners, card
art per kind**; **straight to code**, screenshots after each page.

Done when: the signed-in site is four tabs (Cards, Hero, World, Account) in one wooden frame,
on desktop and phone; the fight page, the home page and the public hero page share the look;
every old link and notice still lands somewhere sensible; tests and the smoke test pass.

Design (choices made from the picks; change freely):
- **Look:** the guild hall. Dark wood planks for the frame and the tab bar, parchment notes for
  content, iron and brass details, warm candle light; serif headings (system fonts: CSP allows
  no outside fonts), the game's rarity colours. Textures are FLUX paintings made tileable
  (`ai-image tile --both`), served versioned like the fight files.
- **Cards** (`/hero`, the default): a **quest board**: each unfought card a parchment note
  pinned to the board with its kind's picture, reason and Fight button; fought cards below as
  smaller notes marked won or lost.
- **Hero** (`/hero/me`): the class portrait, level and XP bar, equipment slots with the items,
  passives (and the pick when due), the personality, the class change.
- **World** (`/hero/world`): the region ladder as banners (cropped from the fight backdrops),
  the open region, the next gatekeeper.
- **Account** (`/hero/account`, a menu with sub-pages): My computers, Public or private, My
  data, Delete and leave, Who runs this.
- Phones: the tabs move to a bottom bar; notes stack in one column.
- Art (about 9 FLUX images): wood and parchment textures, 3 class portraits (the 12 class ×
  personality ones later, from the queue), 4 card pictures (Explore, Waves, Swarm, Boss).

Tasks (commit each, tests green):
- **A9.1** Art: textures, portraits, card pictures, banners; a versioned `/ui/` file route.
- **A9.2** The frame: a shared layout template (header, tabs, Account menu, footer), the wood
  and parchment styles, mobile bottom bar.
- **A9.3** Split the hero page into Cards, Hero, World and Account; redirects and notices go to
  the right tab; tests.
- **A9.4** The fight page, home page and public hero page in the same frame.
- **A9.5** Screenshots (desktop and phone) for the user, docs, memory, final review, ask before
  pushing.

**Step 9 built (2026-12-21).** Routes: `/hero` (the quest board), `/hero/me`, `/hero/world`,
`/hero/account`; notices after an action land on their tab (`?done=`). One template per page,
`{{template "top"}}` (tabs, the ☰ menu) or `{{template "plaintop"}}` (start, public and message
pages) from style.css.html. Art in internal/server/ui, served at `/ui/v/<hash>/`: wood is a
FLUX texture; parchment is made in code (Cloudflare's filter refused every paper prompt as
NSFW); portraits and card pictures are the fight paintings; banners are the fight backdrops.
Checks: `tools/shot/tabs.mjs` (every tab, desktop and phone, the fight and start pages; fails on
page errors or failed requests) after `fight.mjs`.

## Step 10 · The map: the agent explores, the player conquers
Why (2026-12-22): the quest board is a to-do list of finished turns with no sense of getting
anywhere. The design is game-loop.md 4.3; read it first. User's picks: a map instead of the
board; handmade regions 1 and 2 where you can go back; Slay the Spire paths in Null's Edge; the
agent scouts, the player points and fights (cards as "moves" were turned down: "claude is just
fuel").

Done when: `/hero` is the map; a finished turn uncovers a place, following the heading or the
personality; a won place stays taken and a lost one fogs over; both handmade regions and the
endless Null's Edge can be played through; existing heroes keep level, items, passives and
regions; the career check holds the targets below.

Design (choices made from 4.3; change freely):
- **Maps are data:** `internal/fight/static/maps.json`, read by Go and the career check: per
  region its places (key, name, x, y, type, slot or condition) and paths. Null's Edge is
  generated from a seed (player + depth) in Go.
- **`internal/world`, new and pure** (no database, no clock): the graph, reach, what a turn
  uncovers, what can be fought, taking, losing and closing places, generating the Edge. It
  gets turns that already have a kind and gives back the new state.
- **Settling:** the map catches up when the player opens it, points the hero or fights: new
  turns are applied in order of their end. Pointing settles first, so a turn follows the
  heading that was in force when it ended. Each turn is applied once (keyed by session + turn),
  in one transaction; a report re-sent later doesn't change a place already found.
- **Store, migration 010:** each player's map is one JSON document (`maps`), read, changed and
  written in one transaction with the fight's XP and loot. Turns are kept as hashed references,
  never session ids, and no reason text: that comes from the report while it exists.
  `card_results` stays only to know which turns were fought before the map.
- **Existing heroes:** in every region already passed, the shortest path is taken and the rest
  is fogged; the current region starts at its camp. Turns already fought count as applied, the
  newest 10 unfought ones become finds in waiting. Nothing is wiped.
- **Fights:** `/hero/fight/{place}` replaces `/hero/fight/{card}`; the place picker leaves the
  fight page. The result names the place and its seed, so a stale tab can't take a place that
  has changed or been fought (409, reload).
- **Loot:** `itemChoices` takes the place's type; `CheckItem` also checks slot and rarity.
- **The page has no scripts** (the CSP stays): the map is an SVG drawn by the server, places are
  links (`?place=`) that open a parchment note with the reward, what was found and why, and
  **Fight** or **Scout here**. On phones the map scrolls sideways inside its frame.
- **Tabs:** Map, Hero, Account. `/hero/world` redirects to `/hero`.
- **Texts:** My data and Leave say what the map holds; Leave deletes it; Delete my reports keeps
  the map and drops the finds in waiting.
- **Rule 7:** the map grows with work: owner's page only, public pages unchanged (tested).

Tasks (commit each, tests green):
- **A10.1** `internal/world` and the two handmade maps. Tests: every place reachable; path
  lengths as in 4.3; reach; heading and personality choices; loss, re-scouting; the Edge's
  generator (1,000 seeds: always solvable, closing works, finds return to waiting).
- **A10.2** Engine and loot: conditions, the shrine's potion, reward types, Edge depth; Go item
  checks. Node and Go tests.
- **A10.3** Balance: the career check plays the maps with a so-so player and checks: region 2
  opens around level 3.5–5 and region 3 around 8–11; on Resolve 60–80% in the current region;
  hard places 45–65%; the Edge at depth 10 at least 55%; the four kinds within ±5 points, per
  condition too.
- **A10.4** Store: migration 010, settling, existing heroes. Tests on a copy of a step 9
  database, a settle run twice, two tabs at once.
- **A10.5** Server: the map page's data, pointing, fights by place, redirects, texts. Tests,
  public pages included.
- **A10.6** The map page: the SVG map (fog, paths, lit land, kind seals, the hero's marker, the
  gatekeeper), notes, tabs, phone. The region paintings come from FLUX or the nightly stock.
  Screenshots to the user before polishing.
- **A10.7** Fight page: place, condition and reward shown; the end screen says what was taken
  or lost and links back to the map. Smoke test: win, lose, re-scout, a gatekeeper, an Edge
  branch.
- **A10.8** Docs (game-loop.md 12, colleague-test.md), memory, final review on the most capable
  model, ask before pushing.

**Step 10 built (2026-12-22).** `internal/world` holds the rules (no I/O), `internal/server/map.go`
the page and the reading of turns, `maps` (migration 010) one JSON state per player. Routes: `/hero`
(the map; `?region=`, `?place=`), `POST /hero/scout`, `/hero/fight/{place}` and its `/result`, which
names the encounter by its seed so a stale tab gets a 409. `/hero/world` redirects. Checks:
`tools/shot/smoke.sh` plays all three regions in parallel and takes screenshots; `career.mjs` plays
the maps. Results: game-loop.md 12, step 10.

Known gap, not part of this step: the ~10 a day cap (game-loop.md 3.3) was never built. The limit
of 10 finds in waiting only caps what piles up between visits.
