# tokenworks — spec (draft 2, 2026-12-18)

The full visual plan lives in Penpot, file **tokenworks** (Drafts): 00 Plan, 01 Style & pieces,
02 Screens, 03 Systems. When this spec and Penpot disagree, Penpot wins.

A factory game you play while Claude Code is working. Your real Claude activity feeds raw
materials into the factory; the factory only runs while Claude is working; when Claude finishes,
the game tells you to go back to work.

## Design pillars

1. **Downtime-shaped.** Every useful action fits in 10 seconds to 3 minutes. Nothing punishes
   leaving mid-action. No timers that run while you're away.
2. **Your work flavours your factory.** Different kinds of Claude activity give different
   resources, so a refactoring day and a debugging day play differently.
3. **Real decisions while waiting.** Layout, routing, which order to take, what to research. Not
   clicking a cookie.
4. **Pulls you back, not in.** The factory stops when Claude stops. "Claude's done" is the loudest
   thing on screen. There's no reason to keep playing once the turn ends.

## Core loop

1. You send Claude a prompt → a Claude hook tells the server a **turn started**. That session's
   **intake** opens and the factory starts ticking.
2. As Claude works, every tool call drops raw material into that intake.
3. You spend the wait routing materials through machines, filling **orders**, and researching.
4. Claude finishes → hook says **turn ended** → the intake closes. When no intake is open the
   factory pauses. A banner and optional sound say "Claude's done".

Several Claude sessions at once = several open intakes = more throughput (parallel work pays off).

## Claude activity → resources

Only event metadata is sent: tool name, success/failure, session id, machine name. **Never**
prompts, file contents, paths or command text.

| Claude event | Resource | Role |
|---|---|---|
| Edit / Write / NotebookEdit | Iron ore | main building material |
| Read / Grep / Glob | Copper ore | electronics, research |
| Bash | Coal | power for machines |
| Web search / fetch, subagents | Crystal (rare) | advanced parts |
| Tool call that failed | Slag | waste: must be routed to a recycler or it clogs belts |
| Turn finished | Shipment | cashes in finished goods; bonus if an order is filled |

Amounts per event are tuned so a normal turn (~10–40 tool calls) feeds a few minutes of
production. Diminishing returns past ~60 events a minute keep runaway loops from flooding the game.

## Factory

- Grid floor (starts 16×12, expands with research). Top-down, readable, chunky pixel-ish style.
- Pieces: intake port (one per active session, at the edge, 1×2), conveyor, splitter, merger
  (1×1), smelter, assembler (recipe pick), recycler, boiler, storage (2×2), shipping dock (2×3).
- Intakes output a mixed stream; splitters sort it (per-output resource filter is the first research).
- Coal feeds a boiler, which powers machines in its 5×5 area; unpowered machines run at 25%.
- Clicking a machine opens an inspector: recipe, input/output rates, power, rotate/move/remove.
- Edits are instant and free to undo while paused, so you can plan between turns too.

## Goals and progression

- **Orders:** 3 offered at a time, e.g. "Ship 30 circuits within 4 turns". Rewards: credits and
  research points. Expired orders just disappear (no penalty).
- **Research tree:** new machines and recipes, belt speed, more floor, more order slots,
  automation helpers (filters, a smart splitter).
- **Prestige (later):** "New site". Start over on a new map with a permanent bonus and a
  different raw material mix.
- **Stats page:** lifetime work turned into goods ("your factory processed 12,408 edits").

## Not in v1

Multiplayer, mobile layout, sound beyond the done chime, prestige, achievements.

## Tech

- **Backend:** Go. The server owns the simulation and runs it only while at least one intake is
  open, so the result is the same whether the tab is open or not. SQLite for state and the event log.
- **Frontend:** React + a canvas renderer for the grid. Live updates over WebSocket.
- **Hooks:** a small script for Claude Code hooks (`UserPromptSubmit`, `PostToolUse`, `Stop`,
  `SessionEnd`) that POSTs event JSON with a bearer token. A bash version (laptop) and a
  PowerShell version (Windows PC). Fire-and-forget with a short timeout so it never slows Claude down.
- **Hosting:** `ghcr.io/mcbulazs/tokenworks:latest`, stack at `/srv/stacks/games/tokenworks/`,
  routed by Traefik (no published ports), state in `./data` on the SSD, config in `.env`.
  Cloudflare Access protects the UI. The `/api/events` ingest path is exempt from Access and
  needs a bearer token instead.
- **Dev:** everything in Docker (`compose.yaml` for dev); a "fake Claude" script replays event
  streams for testing without real sessions.

## Roadmap

P1 ingest & hooks · P2 simulation core · P3 factory UI · P4 game loop · P5 setup & stats ·
P6 deploy. Details and "done when" for each on the Penpot 00 Plan page.

## v1 milestone

Hooks → ingest → intakes open/close; iron, copper, coal and slag; conveyor, smelter, assembler,
recycler, dock; 3 orders; small research tree (~8 nodes); "Claude's done" banner and chime;
persistent save; deployed at a subdomain behind Access.

## Decisions made (by Claude, change freely)

- Name `tokenworks` is a working title.
- The factory pauses when no intake is open (instead of slowly running all the time).
- Simulation runs on the server (instead of in the browser) so saves stay in sync between the
  laptop and the PC.
- SQLite instead of Postgres (one player, small data).
