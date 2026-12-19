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

## P4b · Play — tasks (planned in detail when P4a is done)

1. Top bar ₵ / RP live, sidebar Orders (progress bar, turns left, reward, "ready").
2. Done banner, turn report popover, chime and mute.
3. Research screen and nav (Factory / Research), Research button, "you have" RP.
4. Palette costs and locked kinds, inspector: power line, rates per minute at current power,
   recycler / boiler / storage panels, splitter filter picker, locked recipe cards.
5. Floor: boiler area while placing or selecting a boiler, unpowered mark on machines, the
   locked Expansion strip ("LOCKED · research Expansion I"), floor status power + throughput.
6. Screenshot harness: done screen and research shots; `byhand` researches Circuits first.
7. Balance pass with `tools/day` and a replayed real day.
8. Done check: the user plays a real work day on :8088; fix what isn't fun; README, memory, push.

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
