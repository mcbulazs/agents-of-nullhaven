# P3 · Factory UI — plan

Source: Penpot `tokenworks` → 00 Plan (P3 row), 01 Style & pieces (palette, type, piece and
item drawings, 1 cell = 48 px, items 16 px), 02 Screens (1 · Claude working, 3 · inspecting a
machine; 2 · Claude done only for the paused look), 03 Systems (A: the WebSocket line).
Penpot wins over `docs/spec.md`. Conventions from P2 carry over (pure `sim`, integer math,
everything in Docker, one commit per task).

**Scope:** React + canvas floor, build palette, place / rotate / remove, inspector, top bar,
live feed over WebSocket (state diffs, events, done signal; commands place / rotate / recipe).
Edits go through the runner's goroutine.

**Done when:** you can build the 02 Screens factory by hand.

## The 02 Screens factory (what the done check builds)

16×12 floor. Ports at (0,2) and (0,7) come from two sessions. Top line: belts (1,3) (2,3) →
splitter (3,3) E; left output up (3,2) N, (3,1) E (a belt facing N there would point off the floor), (4..9,1) E, (10,1) S into the assembler;
front output (4,3) (5,3) → smelter (6,2) → (8,3) (9,3) → assembler (10,2) → (12,3) → dock
(13,2); right output down (3,4) (3,5) S → boiler (3,6). Bottom line: (1..5,8) E → recycler
(6,7) → (8,8) (9,8) → storage (10,7) → (12,8). The game places intake ports itself at the
first free 2-row slots of column 0 (rows 0–1 and 2–3 for the first two sessions), so the
check accepts ports where they land rather than at Penpot's rows 2 and 7.

## Decisions (made while planning, change freely)

- **Recycler, boiler, storage:** the 02 factory has all three, but their behaviour is P4. They
  go into `sim` now as placeable 2×2 kinds that accept nothing (belts into them back up, as
  slag does today), so the factory can be built by hand and P4 only adds behaviour. The
  inspector says "works in P4".
- **Move and undo:** `sim.Move` (keeps the piece's state, fails like Place) and a client-side
  undo stack of inverse commands (undoing a remove places a fresh piece; items on it are gone).
- **Snapshots stay version 1:** new kinds are stored by name and new fields are optional, so a
  P2 snapshot decodes unchanged (tested). Intakes stay out of the player's reach: `sim`
  already refuses to place, rotate or remove them, and `Move` and `SetRecipe` refuse too.
- **Run mode:** subagent-driven (user's choice): a Sonnet builder and reviewer per task, one
  final review on the most capable model.
- **Frontend:** `web/`: Vite + React + TypeScript, no UI kit. Fonts from 01: Chakra Petch 700,
  Inter 400/600, JetBrains Mono, self-hosted (no CDN behind Access). Colours from 01 as CSS
  variables. Built in a `node` stage of the Dockerfile and embedded in the Go binary
  (`internal/web`, `go:embed`), served at `/` with `/debug` kept. Vite builds into `internal/web/dist`, which is
  git-ignored except a committed placeholder `index.html`, so `go test` works without a web
  build. Dev: a compose `web` service
  runs the Vite dev server on :5173 and proxies `/ws` and `/api` to `app`; `webtest` runs
  `tsc --noEmit` and Vitest. No Node on the host.
- **Canvas:** one `<canvas>` for the floor (grid, pieces, items, ghost, selection), DPR-aware,
  48 px cells at 1×; everything else (palette, bars, sidebar, inspector) is React DOM. Pieces and
  items are drawn in code after the 01 components (no image assets). Belt items are interpolated
  between diffs using `BeltSpeed`, so 5 diffs/s look smooth at 60 fps.
- **WebSocket** `GET /ws`, `github.com/coder/websocket`, JSON text frames, same origin (Access
  covers it in P6; the Vite proxy uses `changeOrigin` so the origin check passes in dev). The server's 10 s write timeout is cleared on the hijacked connection.
  - Server → client: `hello` (full state), `diff` (header + pieces whose JSON changed + removed
    ids + sessions), `feed` (new events: tool, ok, item, amount, session), `done` (a session's
    turn finished: session, machine, project), `ack` (per command: `req`, ok, error, new id).
  - Client → server: `place {kind,x,y,dir,recipe}`, `rotate {id}`, `remove {id}`,
    `recipe {id,recipe}`, `move {id,x,y}`, each with a client `req` number.
  - A hub owns the clients: it diffs against the last broadcast state (per piece, by encoded
    JSON) every 200 ms while running, right after any command, and on pause/resume. A slow
    client is dropped and reconnects to a fresh `hello`.
- **Commands go through the runner:** `Runner.Do(ctx, fn func(*sim.World) error) error` hands
  the closure to the `Run` goroutine (a channel next to `wake`), which runs it under the mutex,
  marks the world dirty and replies. Works paused (saved at once, as P2 already saves when
  paused and dirty) and running.
- **Feed and done come from the runner:** `World.Apply` returns what an event gave (item,
  amount; a Stop that ships returns the shipment), the runner keeps the last 50 in a ring and
  tells subscribers (the hub) after each step. Sessions get a `Turn Counts` tally (reset when
  the intake opens) for the sidebar's "+38 iron +21 copper +9 coal".
- **Top bar:** status pill (`CLAUDE WORKING · n sessions` amber / `CLAUDE DONE · factory paused`
  green / idle dim), raw counts = iron, copper, coal, crystal, slag currently in the factory
  (queues + floor + buffers), ₵ and RP from the world (0 until P4). Nav: Factory active;
  Research, Stats, Setup shown dim (P4/P5).
- **Sidebar:** Intakes (`machine · project`, working mm:ss or idle, turn tally; machine and
  project joined from the `sessions` table by a new `Store.SessionInfo(ids)` query, cached in the hub), Live feed (last 7, fading). Orders is P4, so the
  section is left out.
- **Floor status:** `Factory running · n intakes open` / `Factory paused · waiting for your next
  prompt`. Power and throughput are P4. The done banner, turn report and chime are P4; P3 only
  turns the pill green and dims the floor as in screen 2.
- **Inspector** (screen 3): popover next to the selected piece: name, state chip (working /
  waiting for input / blocked output / idle — derived from the machine state), recipe cards for
  the assembler (Gear · ₵20, Circuit · ₵90 as labels), input buffer and output, Rotate R,
  Move M, Remove X. Rates per minute and power are P4.
- **Building:** palette keys 1–8 pick a piece (unbuildable ones greyed), the ghost follows the
  mouse (green valid / red invalid, checked client-side with the same footprint rules, the
  server stays the judge), R rotates the ghost or the selection, click places, dragging a
  conveyor lays a straight run facing the drag, X or Delete removes, Esc / right-click cancels.

## Tasks

Each task ends with tests passing in Docker (`docker compose run --rm test`, and from task 3 on
`docker compose run --rm webtest`) and a commit.

1. **Sim edits.** `SetRecipe`, recycler / boiler / storage kinds, `Move`,
   `Apply` returns what it gave, per-session turn tally. Tests: recipe change keeps buffers
   valid, move keeps state and fails on overlap, new kinds refuse items, tally resets on open,
   snapshot round-trip, a P2 snapshot still decodes.
2. **Runner commands and feed.** `Do` through the run loop, feed ring, subscribe/notify, done
   signal on a shipping Stop. Tests on the fake ticker: a command while paused saves, a command
   while running lands between ticks, feed order, done fires once per turn.
3. **Web scaffold.** `web/` (Vite, React, TS, Vitest), fonts and colour variables, compose
   `web` and `webtest`, Dockerfile node stage, `internal/web` embed with SPA fallback, `/`
   serves the app instead of redirecting. Test: server serves `index.html` and an asset.
4. **WebSocket hub.** `/ws`, protocol types in Go, hello / diff / feed / done / ack, commands to
   `runner.Do`, `Store.SessionInfo`, write deadline, slow-client drop. Tests over httptest with a real WS client:
   hello matches the world, a place command acks and the diff carries the piece, a bad place
   acks an error and changes nothing.
5. **Client state.** WS client with reconnect and backoff, protocol types in TS, a reducer
   that applies hello and diffs, footprint/rotation helpers mirroring `sim`. Vitest on the
   reducer and helpers.
6. **Canvas floor.** Grid, all piece drawings, items on belts and in splitters, interpolation,
   intake labels, paused dim, hover cell. Checked by eye against the 02 screenshot.
7. **Palette and placement.** Palette column with keys, ghost and validity, rotate, place,
   drag belts, remove, Esc, Z undo, errors from acks shown briefly on the floor.
   Vitest on the drag-line and validity helpers.
8. **Inspector.** Select by click, popover per screen 3, recipe switch, rotate / move / remove
   buttons and keys.
9. **Top bar, sidebar, floor status.** Per the decisions above, from hello/diff/feed/done.
10. **Done check.** On the dev server, with the replayer feeding two sessions, build the 02
    factory by hand in the browser, watch items flow to the dock and the top line ship on Stop;
    screenshot next to the Penpot screen. Then README, project memory, push.

## Done check

`tools/shot/run.sh byhand` builds the whole 02 factory in the real UI with Playwright keyboard and
mouse events only (tool keys, R, Esc, Z, X, M, drags for the straight belt runs, clicks for single
pieces, inspector recipe cards), no WebSocket commands. It also does a mistaken smelter fixed with
Z, a storage moved with M, the assembler switched to circuit and back, and the boiler removed
with X then restored with Z. A hello from a second page must list exactly the 33 expected pieces
(same layout as the screenshot harness) plus two intakes (they land at (0,0) and (0,2)). Then the
session whose port touches row 3 gets 16 iron-ore events (Edit), and after Stop the /debug page's
shipped total must contain a gear. Result: layout PASS (33/33), 1 gear shipped. Copper events are
left out on purpose: copper wire would jam the gear assembler. Differences from Penpot: the ports
sit at rows 0-1 and 2-3 instead of 2 and 7, the dock is placed with key 9 (Penpot's palette has none),
and the corner at (3,1) faces E.
