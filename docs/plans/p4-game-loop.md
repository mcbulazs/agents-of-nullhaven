# P4 · Game loop — plan

Source: Penpot `tokenworks` → 00 Plan (P4 row), 02 Screens (1 · Claude working: Orders in the
sidebar, floor status; 2 · Claude done: banner + turn report; 3 · inspector: power, rates;
4 · Research), 03 Systems (B turn lifecycle, C recipe chain, E data). Penpot wins over
`docs/spec.md`. Conventions from P2/P3 carry over: `internal/sim` stays pure (integer math,
fixed order, no clock), everything runs in Docker, one commit per task, tests green
(`docker compose run --rm test`, and `webtest` for web tasks).

**Scope:** orders, credits & RP, research tree, slag + recycler, boiler power, done banner,
turn report, chime.

**Done when:** a work day is fun to play through.

P4 is split in two small phases (user's choice, 2026-12-19):

- **P4a · Rules** (sim + protocol). Done when a scripted work-day scenario passes: credits
  earned by shipping, an order filled and paid, research bought, power speeding machines,
  slag recycled; and the hub carries all of it to the browser.
- **P4b · Play** (UI, chime, balance). Done when a real work day plays well on the dev server
  (the user plays it; the numbers get one tuning pass).

## Decisions (made while planning, change freely)

### Credits and prices
- **₵ buy machines** (user's choice): smelter ₵40, assembler ₵60, recycler ₵50, boiler ₵50,
  storage ₵30, dock ₵80; conveyor, splitter, merger are free. Removing refunds in full, so
  undo stays free. A place without enough ₵ fails ("not enough ₵"), the server stays the judge.
  New worlds start with ₵300. Pieces already on the floor in an old snapshot are kept for free
  and that snapshot gets the starting ₵300.
- **Prices** per shipped item: ore and coal ₵1, crystal ₵10, iron plate / copper wire ₵3,
  gear ₵20, circuit ₵90 (Penpot), crystal lens ₵250. Penpot says the lens is "worth 5× a gear"
  (₵100), but that is barely more than the circuit it eats, so it's ₵250 here.
  Shipping pays at once on the shipping Stop.
- **RP come only from orders** (Penpot: "Spend research points from orders").
- `credits` and `rp` move into `World` (snapshot JSON); the `factory` row's columns are written
  from it on save. All numbers in `tuning.go`.

### Power (boiler)
- A boiler (2×2) takes coal from belts (buffer 10) and burns 1 coal per 10 s of factory time
  while it has coal. While lit it powers every machine with a cell within 2 cells of the boiler
  (a 6×6 square: Penpot's "5×5 area" can't be centred on a 2×2 piece).
- Smelters, assemblers and recyclers run at full speed when powered, at 25% otherwise
  (a per-machine counter: the job timer moves every 4th tick). Storage and docks need no power.
- The world reports `powered / total` machines for the floor status ("power 100%",
  "1 machine short on power").

### Recycler and storage
- **Recycler** (2×2) takes only slag (buffer 10), recycles 1 slag per second (powered), pays
  ₵1 per slag at once and counts it for "Recycle" orders. With **Recycler II** every second slag
  also puts 1 iron ore out of its front.
- **Storage** (2×2) takes any item from belts, holds 50 in arrival order, and puts them out of
  its front (a buffer). With **Overflow valve**, a belt whose front item has been stuck for 2 s
  hands it to the nearest storage with room within 6 cells (Manhattan, ties by id).

### Research (Penpot 4 · Research)
Instant, costs RP, needs its parent. New site is shown but not researchable in v1 ("later").

| Node | RP | Needs | Effect |
|---|---|---|---|
| Sorter filters | 6 | — | each splitter output can take one item only |
| Circuits | 8 | Sorter filters | assembler recipe circuit (locked at start, unlike P2/P3) |
| Crystal lens | 20 | Circuits | assembler recipe crystal + circuit → lens (8 s) |
| Faster belts I | 8 | — | belts move 50% faster (BeltSpeed 125 → 188) |
| Recycler II | 12 | Faster belts I | recyclers give iron ore, see above |
| Overflow valve | 16 | Recycler II | stuck belts spill into storage, see above |
| Expansion I | 10 | — | floor grows to 20 × 16 (right and down) |
| 4th order slot | 12 | Expansion I | 4 orders instead of 3 |
| New site | 60 | Crystal lens, Overflow valve | prestige: later |

Penpot gives no cost for the three nodes it shows as unlocked; 6/8/8 are picked here.
Assemblers already set to circuit in an old snapshot keep running; picking a locked recipe fails.

### Orders
- 3 orders are offered at once (4 with research) and all of them count: no "take" step.
  Kinds: **Ship N of a good** (gear, circuit once researched, lens once researched, iron
  plate, copper wire) and **Recycle N slag**. Each has turns left (3–6).
- **A turn** is any shipping Stop (any session). At each one, in order: the dock ships and pays;
  shipped goods count toward ship orders (oldest order first, each item counts once);
  orders at their target are paid (₵ + RP) and replaced; then the others lose a turn and
  those at 0 expire (no penalty) and are replaced. Recycle progress counts live; a recycle
  order at its target shows "ready" and pays at the next turn end, like Penpot's sidebar.
- New orders are drawn by a seeded generator in the world (deterministic), sized from the
  turns they give and what is unlocked; rewards scale with size (Penpot examples: 30 gears in
  3 turns → ₵400 · RP 6, 12 circuits → ₵900 · RP 14, 50 slag → ₵150 · RP 4).
- **Orders and research live in the world snapshot**, not in separate `orders` / `research`
  tables as Penpot E draws them: that keeps the sim pure and saves them atomically with the
  factory. New fields are optional, so snapshots stay version 1 and older ones still decode.

### Turn report, banner, chime
- Each session counts its turn's tool calls by group (Edit/Write, Read/Grep, Bash,
  Web & agents, Other, Failed calls) next to the items they gave. A shipping Stop returns a
  **report**: duration, those counts, shipped goods and their ₵, orders paid / progressed /
  expired, ₵ and RP gained, and a headline ("42 tool calls became 31 gears." — the most valuable
  good shipped; "…but nothing reached a dock." when nothing shipped).
- The `done` message carries the report. The UI shows the green banner ("Claude's done.",
  `machine · project finished its turn. Go read what it did.`), the report popover over the
  dimmed floor, buttons "Back to Claude Esc" and "Keep tidying the floor" (both close it; the
  first also blurs the tab's focus). A second Stop replaces the report with the newest.
- **Chime**: a short two-note sound made with Web Audio (no audio file), on by default, a mute
  toggle next to the status pill remembered in localStorage.

### Protocol (additions)
- `hello` gains `catalog` (costs, prices, research nodes with name, text, cost, needs) so the
  client has one source of truth; `hello` and `diff` gain `credits`, `rp`, `orders`,
  `research` (unlocked ids), `w`/`h` (diff too, for Expansion), `belt_speed`, `power`
  (`powered`, `total`), and `powered` on machine pieces.
- New commands `research {node}` and `filter {id, out, item}` (out 0/1/2 = left/front/right,
  item "" = any). `done` gains `report`.
- Throughput ("32 items/min") = items that entered docks in the last minute of factory time,
  from a counter in the world.

## P4a · Rules — tasks

1. **Economy.** `Credits`, `RP` in `World`; prices and costs in `tuning.go`; `Place` charges,
   `Remove` refunds, `Ship` pays; old snapshots get ₵300; store writes the columns from the
   world. Tests: place without ₵ fails and changes nothing, remove refunds, undo cycle is
   free, shipping pays by price, P3 snapshot decodes with ₵300.
2. **Power.** Boiler coal buffer and burn, lit area, 25% speed counter for machines, power
   counts. Tests: unpowered smelter takes 4× as long, a lit boiler powers a machine 2 cells
   away and not 3, boiler goes out when coal runs out, refuses non-coal.
3. **Recycler and storage.** Behaviour above (Recycler II and overflow come in 4–5). Tests:
   slag unclogs a belt into a recycler, ₵ per slag, storage keeps arrival order and outputs,
   refuses when full.
4. **Research core.** Node table, `World.Research(node)` (RP, parent, once), unlocked set in
   the snapshot; effects: circuit and lens recipes gated (new item `lens`), faster belts,
   Recycler II, Expansion I (grow floor, reindex), order slots. Tests per effect, plus
   "can't skip a parent" and "New site can't be bought".
5. **Sorter filters and overflow valve.** Splitter filters per output (`SetFilter`, only
   once researched; round-robin among outputs the item may take), stuck-belt spill into
   storage. Tests: filter routes ore by type, blocked filtered output waits, spill picks the
   nearest storage, nothing spills without the research.
6. **Orders.** Generator (seeded, scaled to unlocks), progress on shipping and recycling,
   turn-end settlement in the order above, slots from research. Tests: ship order fills over
   two turns and pays once, oldest-first counting, expiry replaces, recycle order "ready" pays
   at turn end, same seed → same orders.
7. **Turn report.** Per-session tool-call groups, `Gave.Report` on a shipping Stop with
   everything above; the runner's done signal carries it. Tests: report numbers for a
   recorded turn, parallel sessions each get their own counts, stale Stop gives none.
8. **Protocol.** Hub and TS types: catalog, new state fields, `research` and `filter`
   commands, `done` with report, `powered` per machine, throughput counter. Hub tests over a
   real WS client: research acks and the diff shows it, filter on an unresearched splitter
   acks an error, place without ₵ acks "not enough ₵".
9. **Work-day scenario (P4a done check).** `testdata/scenarios/workday.json` (two sessions,
   ~12 turns of realistic tool mixes with failures) on a layout with boiler and recycler; test
   asserts ₵ from shipping, an order filled and paid, research bought between turns, power
   on, slag recycled, factory paused between turns. `tools/day` prints a per-turn table
   (₵, RP, orders, shipped) from the same run: the balance tool for P4b. Then README and memory.

## P4b · Play — plan

Source: Penpot 02 Screens, read again on 2026-12-19 (1 · Claude working, 2 · Claude done,
3 · inspecting a machine, 4 · Research). Penpot wins. P3 conventions carry over: canvas for
the floor, React DOM for everything else, pure helpers in `model.ts` files with Vitest,
`docker compose run --rm webtest` and `test` green, one commit per task, the screenshot
harness for checking by eye.

**Done when:** a work day is fun to play through (the user plays one on :8088).

### What Penpot shows (and P4b builds)

- **Sidebar Orders** (between Intakes and Live feed): per order a card with the title
  ("Ship 30 gears", "Recycle 50 slag"), "3 turns left" right-aligned, a progress bar (amber,
  green when ready), `18 / 30` and `₵ 400 · RP 6`. A recycle order at its target gets a green
  border and "ready" in place of turns left.
- **Floor status:** left `Factory running · power 100% · 2 intakes open` (or
  `1 machine short on power`), right `Throughput 32 items/min`.
- **Floor:** a dashed frame around the floor with `LOCKED · research Expansion I` covering the
  cells Expansion I adds (right and down; gone once researched). A lit boiler's 6×6 area is a
  dashed amber box (always shown, brighter while placing or selecting a boiler; the ghost of a
  boiler shows its area). A belt stuck ≥ 2 s gets a red outline, and hovering or selecting it
  shows a small red callout ("Belt clogged · recycler full": what the front item is waiting
  on). Unpowered machines (`powered: false`) get the amber "slowed" look.
- **Done:** a green striped banner across the top of the floor ("Claude's done." + `machine ·
  project finished its turn. Go read what it did.`), the floor dimmed, and the turn report
  popover: `TURN REPORT · mm:ss`, the headline, rows per call group (count, then `+54 iron ore`
  in the item colour; groups with 0 calls left out), a rule, `Shipped  31 gears · 6 circuits →
  ₵ 620` (or "nothing reached a dock"), one `Order` line per order paid or progressed
  (`Ship 30 gears · 18 → 30 · complete!`, expired ones dim), ₵ / RP gained, buttons
  "Back to Claude Esc" (closes and blurs the window) and "Keep tidying the floor" (closes).
- **Chime:** two short notes via Web Audio on each done; a mute toggle (🔔 / 🔕) next to the
  status pill, remembered in localStorage. Browsers only play after a user gesture: the first
  click anywhere unlocks the audio context.
- **Inspector (machines):** chip `working` / `slowed` (unpowered, amber) / `waiting for input` /
  `output blocked`; recipe cards from `catalog.recipes` (gear, circuit, lens), a locked one dim
  with "research Circuits"; rows `Input  plates 24/min · enough` (needed per minute at the
  current speed; "short" when the machine waits for input), `Output  12 gears/min`, `Power
  powered · 100%` or `outside boiler range · 25%` (red) with the tip "Move it next to a boiler,
  or build a second one."
- **Inspector (others), in the same style:** boiler (lit/out, coal n/10, burn left, machines
  powered in its area), recycler (slag n/10, rate, ₵ per slag, Recycler II note), storage
  (n/50, contents by item), dock (shipped stock), splitter (three output rows left/front/right
  with an item picker once Sorter filters is unlocked, "research Sorter filters" otherwise;
  "blocked: no output takes X" when it holds an item no filter takes).
- **Research screen** (nav: Factory / Research; Stats and Setup stay dim): title and line from
  Penpot; node cards in a grid laid out by the tree (column = depth, rows as Penpot: filters →
  circuits → lens, belts → recycler II → overflow, expansion → 4th slot, New site at the end),
  joined by lines. Card states: unlocked (green border, `✓ unlocked`), available (amber border,
  `RP 12` amber), locked (dim), later (dim, "later"), selected (brighter). The right panel
  replaces the sidebar: `SELECTED`, name, text, `Cost RP 12 (you have 27)`, `Needs Faster
  belts I ✓` (red ✗ when missing), the button `Research · RP 12` (disabled with the reason when
  not possible), "Research is instant. No timers." Route by URL hash (`#research`) so reload
  keeps the screen; the top bar's RP is clickable to get there.
- **Palette:** a small `₵40` under each paid tile; a tile you can't afford is dimmed, its ghost
  red with "₵40 needed" (the server stays the judge).

### Decisions

- Node layout on the Research screen is computed from `catalog.tree` (depth from `needs`), not
  hard-coded, so P5 nodes fall in place; the row order follows the catalog order.
- Rates are computed client-side from the recipe and `powered` (same numbers as the sim: ticks
  per job, ×4 when unpowered); no new protocol fields.
- Clogged-belt reasons come from what the belt faces (a full machine, a splitter whose outputs
  are all blocked, the floor edge), computed client-side; nothing new on the wire.
- **Run mode:** Native (user's choice, 2026-12-19), one final review on the most capable model.
- **₵ sink** (user's choice): pricier machines and less pay for raw and in-between goods, so
  orders bring most of the income; more RP per order so a day buys 4–5 nodes.
- P3's "works in P4" notes and the hard-coded recipe lists / prices in `inspect/model.ts` go:
  the catalog is the one source.

## P4b · Play — tasks

1. **Orders and floor status.** Sidebar Orders section (model: title, turns text, progress,
   reward, ready), status bar power and throughput. Vitest on the order card and status
   models (singular/plural, ready, last turn).
2. **Done banner and turn report.** Banner, dimmed floor, report popover (model from `Report`:
   duration, rows, shipped, order lines, gains), Esc and both buttons, a newer done replaces
   it. Vitest on the report model (zero groups hidden, nothing shipped, expired order).
3. **Chime and mute.** Web Audio two-note chime on done, unlock on first gesture, mute toggle
   next to the pill in localStorage. Vitest on the mute store (default on, persisted).
4. **Research screen.** Hash route and nav, tree layout model, cards and connector lines,
   selected panel, `research` command with ack errors as a toast, RP in the top bar links
   here. Vitest on layout (depths, rows) and node states.
5. **Palette costs and recipe cards.** Costs and affordability on tiles and ghosts; assembler
   recipe cards from the catalog with lens and locked states; drop the P3 hard-coded lists.
6. **Machine inspector.** Chip with "slowed", rates per minute at current power, power row and
   tip. Vitest on the rates (powered vs 25%, multi-input recipes).
7. **Other inspectors and filters.** Boiler, recycler, storage, dock panels; splitter filter
   picker (`filter` command, locked state, blocked text). Vitest on the panel rows.
8. **Floor overlays.** Locked Expansion frame and label, boiler areas (and on the boiler
   ghost), clogged-belt outline and callout, slowed look on unpowered machines. Vitest on the
   area and clog-reason helpers; checked by eye.
9. **Harness shots.** New shots: orders sidebar, done screen with a real report, research
   screen (one node selected), inspector with an unpowered machine, boiler area, a filter.
   `byhand` buys Circuits through the Research screen instead of the grant (the grant keeps
   the ₵). Shots side by side with Penpot.
10. **Balance pass.** Targets for `tools/day` (seed 1, 12 turns) set before tuning; change only
    `tuning.go`; record before/after tables here.
    Targets (seed 1, 12 turns, the fixed work-day layout and its simple player): ₵ earned
    over the day ≈ ₵1,000–1,500 (10–15 machines at the new costs, so a day fills the 16×12
    floor about once), orders ≥ about half of it, about 5–7 RP per paid order so a player who
    chases orders (6–8 paid) buys 4–5 nodes.
    Result: starting ₵300 → 400; machines about ×2 (smelter 80, assembler 120, dock 150,
    recycler 100, boiler 80, storage 60); shipping pays ore/coal ₵0, crystal 2, plate and wire 1,
    gear 5, circuit 25, lens 80; orders pay 400% of their goods' price, RP 4 + 1 per ₵25 of goods.
    Day before: ₵300 → 2,866, 3 orders paid, 5 RP (sorter filters only), orders ~10% of income.
    After: ₵400 → 1,840 (earned ~1,440: shipping ~710, orders ~730), 3 orders paid for 18 RP
    (sorter filters, circuits). The simple player never chases orders, so a real day should
    see more of them paid.
11. **Done check: a real work day.** Fresh dev factory (or the live one, the user's call) on
    :8088; the user plays a day of real work; fix what isn't fun (small, one commit each);
    README, memory, push.

## P4a · after the run

- Done check: `TestScenarioWorkday` plays `testdata/scenarios/workday.jsonl` (12 turns, two
  sessions, a debugging turn) on `testdata/layouts/workday.json` through the store and
  runner: shipping pays, orders fill and pay, research is bought, the boiler powers machines,
  the recycler keeps slag off the floor, the factory waits between turns.
- The work-day layout sorts without filters: every machine refuses what it can't use, so a
  splitter skips it, and the line ends in a splitter between the dock (refuses slag) and the
  recycler (takes only slag).
- `tools/day` (seed 1, 12 turns) shows what P4b's balance pass must fix: ₵ pile up
  (300 → ~2,900) with little to spend on, and RP come slowly (3 orders paid, 5 RP: only
  Sorter filters). Most copper ends up as wire in the dock; iron ore often passes the smelters.
- `tokenworks grant` (credits, RP, research; server stopped) seeds test servers: the
  screenshot harness grants ₵1000 and Circuits, since the 02 factory costs ₵310 and switches
  an assembler to circuit.
- The tests' `newPowered` world counts every machine as powered and has circuits and lens
  unlocked, for tests about machines rather than power or research.
- Final review fixes: pieces remember what they cost (`paid`), so removing a piece from
  before credits refunds nothing; undoing a remove restores a splitter's filters; Decode
  rejects negative counters and repeated order ids; stale tool calls don't count in the
  turn report.
- For P4b: a splitter whose three outputs are all filtered holds an item that matches none
  for good (by design, "it waits"); the inspector should show it as blocked. `grant` has no
  guard against a running server (the grant is then silently lost on the next save).

## P4b · after the build

- Tasks 1–10 done 2026-12-19 (Native). The harness buys Circuits on the Research screen
  (`tools/shot/ui.mjs`); new shots 12–16 (boiler, filters, clogged belt, research). `byhand`
  passes (33/33, a gear shipped) at the new prices.
- Final review (Opus; Fable needed usage credits) found six things, all fixed: a closed report
  came back after visiting Research, keys reached the floor behind the report, a slag clog at a
  dock said "dock full", a hook after an early return in the inspector, the locked margin grew on
  wide screens, the mute button had only an emoji for a name.
- Departures from Penpot: the clogged-belt callout shows on hover or selection only; the
  research ack error shows under the button, not as a toast; the locked Expansion I strip is a
  one-cell dashed margin all round (as Penpot draws it), not the real 20×16 shape.
- Play day: the dev factory was reset by deleting only the `factory` row (machine tokens live in
  the same db); the old db is in `data/backup-2026-12-19/`.
