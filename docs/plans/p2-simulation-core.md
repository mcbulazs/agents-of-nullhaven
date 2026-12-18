# P2 · Simulation core — plan

Source: Penpot `tokenworks` → 00 Plan (P2 row), 01 Style & pieces (sizes), 03 Systems (A sim loop,
B turn lifecycle, C recipe chain, E data). Penpot wins over `docs/spec.md`.

**Scope:** grid, belts, items, splitter/merger, smelter, assembler, dock, intake ports. Ticks
(10/s) only while an intake is open. Tool events become resources. Snapshots in SQLite.

**Done when:** tests drive a factory with recorded events (the `testdata/scenarios` replays).

## Decisions (made while planning, change freely)

- **Package `internal/sim` is pure:** no clock, no I/O, no goroutines. `World.Tick()` advances
  100 ms. Integer math only and a fixed update order (never map iteration), so the same events
  and layout always give the same result: that is what makes the scenario tests exact.
- **Grid** starts 16×12, `(x, y)` from the top-left, rotation N/E/S/W. Footprints from Penpot 01:
  conveyor, splitter, merger 1×1; smelter, assembler 2×2; dock 2×3; intake 1×2. Column 0 is
  reserved for intake ports; players can't build there.
- **Edits** (`Place`, `Rotate`, `Remove`) are sim methods that work paused or running, and fail
  cleanly on overlap or out of bounds. Removing a piece drops the items on it. No HTTP/WS edit
  API yet (P3); tests and fixtures build factories from layout JSON (`testdata/layouts/`).
- **Belts:** each belt tile carries items at a progress 0–999; speed and minimum spacing are
  constants in one `tuning.go` (start: 8 ticks per tile, items at least a quarter tile apart, so up to 5 on a stalled tile). An item that can't
  move waits (backpressure); belts are updated downstream-first so a full chain moves as one.
  A belt feeds whatever its front faces: another belt (any side, so corners work), a splitter,
  merger, machine or dock.
- **Splitter:** input at its back, outputs left / front / right, round-robin, skipping blocked
  or missing outputs. No filters (the per-output filter is research, P4).
  **Merger:** inputs left / back / right, output front, round-robin over inputs that have an item.
- **Smelter:** iron ore → iron plate, copper ore → copper wire, 2 s each; picks the recipe from
  the input. **Assembler:** recipe set on the piece: gear (2 iron plate, 3 s) or circuit
  (1 iron plate + 2 copper wire, 5 s). Circuit is unlocked from the start until research
  exists (P4). Machines take items from any belt pointing into them, buffer up to 2× a recipe
  per input, and output from their front edge. Anything not in the recipe (slag, crystal,
  coal) is refused and blocks the belt: that's how slag clogs until the recycler (P4).
- **No power yet:** boiler and power areas are P4, so machines run at full speed and coal is
  just an item.
- **Dock** (2×3) accepts every item except slag into its hold. On a session's `Stop` (turn
  finished) the hold is shipped: counts move to `shipped` totals. Prices, credits, orders and
  the 5% trickle question are P4; the snapshot already has the `credits`/`rp` fields at 0.
- **Events → resources** (`sim/resources.go`): Edit, Write, NotebookEdit → iron ore; Read,
  Grep, Glob → copper ore; Bash → coal; WebSearch, WebFetch, Task, Agent → crystal; failed
  (`ok: false`) → slag; any other tool (MCP etc.) → copper ore. 2 items per event; per session,
  events past 60 in the trailing minute give half (rounded by a carry), past 120 nothing. All in
  `tuning.go` since these numbers are settled by playtesting.
- **Intake ports:** one per session, placed on column 0 at the first free 2-row slot when its
  intake first opens, output alternating the two cells to its right, 1 item per 5 ticks from its queue.
  A closed intake keeps its port and queue but doesn't output (the factory is paused anyway
  unless another intake is open); `SessionEnd` removes the port, and the queue is kept with the
  session in case it comes back.
- **Events reach the sim from the event log**, not in-process: the runner reads `events` with
  `id > cursor` in id order and the cursor is saved in the snapshot, so a restart never
  double-counts or skips. Intake open/close stays where P1 put it (`sessions.open`); the runner
  only reads it.
- **Runner** (`internal/factory`, so `sim` stays pure): one goroutine owns the world. Every 100 ms, if any intake
  is open: apply new events, `Tick()`. Otherwise it sleeps until the next ingest (a wake channel
  from the server) or 1 s. Injectable ticker and clock for tests. Reads of the world (debug page)
  take a mutex-guarded copy.
- **Snapshot:** migration `002_factory.sql` adds `factory` (single row: `version`, `tick`,
  `event_cursor`, `grid` JSON, `inventory` JSON, `credits`, `rp`, `saved_at`), per Penpot E.
  Saved every 30 s while running, when the factory pauses, and on shutdown; loaded at start.
  `version` is the snapshot format version, for later migrations.

## Tasks

Each task ends with tests passing in Docker (`docker compose run --rm test`) and a commit.

1. **Grid & pieces.** `internal/sim`: items, directions, piece kinds with footprints, `World`
   with `Place` / `Rotate` / `Remove`, reserved column 0, layout JSON load/save. Tests for
   bounds, overlap, rotation of 2×2 and 2×3 pieces, round-trip.
2. **Belts.** Item progress, spacing, backpressure, corners, downstream-first order (cycles get
   a stable order). Tests: straight run timing, full-belt stall, corner, loop doesn't deadlock.
3. **Splitter & merger.** Round-robin and skipping blocked outputs/inputs. Tests.
4. **Smelter & assembler.** Input buffers, recipe timers, output to front, refusing unknown
   items. Tests: ore → plate timing, gear and circuit, slag blocks the input belt.
5. **Intake ports & dock.** Port placement on column 0, queue output, removal on SessionEnd;
   dock hold and shipment on Stop. Tests.
6. **Events → resources.** Tool mapping, amounts, failures → slag, diminishing returns with
   carry; session lifecycle inside the world (open, close, end). Tests per rule.
7. **Snapshot in SQLite.** Migration 002, world ↔ snapshot encode/decode, `Store.LoadFactory` /
   `SaveFactory`. Test: N ticks, save, load, M ticks equals N+M ticks straight through.
8. **Runner.** Event cursor, tick only while an intake is open, wake on ingest, save policy,
   graceful shutdown; wired into `serve`. Tests on a fake ticker: no ticks while closed, ticks
   resume on prompt, pause and save on Stop, restart resumes from cursor without double-counting.
9. **Scenario tests (done check).** A starter layout (`testdata/layouts/starter.json`: intake →
   splitter → smelters → assembler → dock), and a harness that turns scenario `wait`s into ticks
   and feeds events through the store and runner. One test per scenario: normal-turn ships
   gears/circuits; failures puts slag on the floor that blocks; parallel has two ports at once and keeps
   running after B finishes; killed pauses after the 10 min sweep; out-of-order doesn't reopen after Stop.
   Plus one end-to-end run: server + replayer over HTTP, then the snapshot in the DB is checked.
10. **Debug page.** Factory section on `/debug`: running/paused, tick, items on the floor by
    type, intake ports and queue sizes, dock hold, shipped totals. Render test.

Then update the README and the project memory, and push.

## After the final review

- Event pruning always keeps the newest event (SQLite ids are max+1, so an empty table
  would restart them below the factory's cursor); the runner also resets a cursor that is
  ahead of the log.
- `events.stale` (migration 003): set when an event arrives after a newer open/close of its
  session. Stale tool calls still give resources; a stale Stop doesn't ship and a stale
  SessionEnd doesn't remove the port.
- `Decode` rejects runtime state the sim can't handle (floor over 256, bad merger slots,
  negative round-robin or machine state, empty items, misplaced belt items).
- Left as is: sessions killed without SessionEnd stay in the world (their ports get
  reclaimed when the column fills); revisit with the turn report in P4.
