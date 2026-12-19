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
