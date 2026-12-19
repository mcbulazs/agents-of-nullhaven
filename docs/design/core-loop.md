# tokenworks · core loop redesign (design pass, 2026-12-19)

> **Shelved (2026-12-19).** After this pass the user dropped the factory game; the new plan is
> [game-loop.md](game-loop.md). Kept for its diagnosis and balance method.

The first real playtest (P4b, task 11) showed that every system works but the game feels flat:
a 5-call turn on a splitter → smelter → dock line made 1 iron plate and ₵2, and the orders asked
for 50 copper wire in 3 turns. This document diagnoses why, with numbers, and redesigns the loop,
the economy and the feedback. No code or tuning changed in this pass.

**Precedence:** for the economy, orders, power, research and feedback this document wins over
`docs/spec.md` and the Penpot file until Penpot is redrawn. Layout, pieces' look and the
protocol conventions stay as they are.

**User's picks (2026-12-19):** starter line, power as an overdrive bonus, yield upgrades as the
endless ₵ sink, Rush orders + Contracts. Everything else below is the designer's call and can be
changed freely.

---

## 1 · Diagnosis

Numbers from `internal/sim/tuning.go` as of `0356b9d`, `tools/day` (12 and 30 turns, seeds 1–3)
and a turn-level model (section 3). A "real" turn is 20–60 tool calls over 1–5 minutes, about 16
calls a minute; a day is 10–30 turns.

### What a turn gives today

| | today |
|---|---|
| Items per call | 2 |
| A 40-call turn (2.5 min) | ~80 raw items: ~36 copper ore, ~20 iron ore, ~16 coal, ~4 crystal, ~6 slag |
| Raw goods when shipped | ₵0 (ore, coal); plate and wire ₵1; gear ₵5; circuit ₵25 |
| Smelter without a boiler | 8 s per plate (25% speed) → ~19 jobs in a 2.5-min turn |
| Best fresh start (₵400: smelter + assembler + dock, ₵50 left, no power, no filters) | the smelter alternates iron and copper: ~9 plates → 4 gears + 9 wire ≈ **₵30 a turn, ₵0.75 a call** |
| The playtest line (splitter → smelter → dock), a 5-call turn | 10 items → 1 plate → ₵2 |
| Next machine (boiler ₵80) | 2–3 turns away; a second smelter ₵80, an assembler ₵120 |
| First gear | turn 1 only if the player builds an assembler and feeds it right away, without knowing the 25% rule; typically turn 3–5 |
| Orders | fixed amounts per turn (gear 5, plate 10, wire 10, slag 6, circuit 2) × 3–6 turns, whatever the factory makes |
| 30-turn day (`tools/day`, pre-built ₵730 powered layout) | orders paid 5–9, **expired 11–15**; 3–5 research nodes; ₵ banked by evening **₵3,400–4,700** with nothing to buy |
| ₵ / RP per hour (15 turns/h, pre-built layout) | ~₵1,800 and ~8 RP; a fresh player ~₵300–700 and 0–6 RP |

### Why it feels lackluster

1. **The first minute punishes instead of rewarding** (principle: *early quick wins*, *teach by
   doing*). A new factory is an empty floor fed by a mixed stream. Sorting, the one verb you need
   from the start, sits behind 6 RP that only come from orders that need a working factory.
   Unsorted coal and crystal clog the first line; machines run at 25% because of a rule the
   player hasn't met. Zero-knowledge play gives a near-zero first payday.
2. **Numbers are too small to feel** (principle: *visible growth*, "number go up"). A whole turn
   pays ₵20–60 against machine prices of ₵80–150. Raw goods pay ₵0, so most of what Claude's work
   produced "vanished" at the dock. The ₵ counter barely moves, the floor shows a few items at a
   time (about 0.5 items a second on the belt).
3. **The next upgrade is never just in reach** (principle: *the next goal is always 1–2 sessions
   away*). Hour 1: one purchase every 2–4 turns, first research around turn 3–4 if an order lands.
   Day 1: research every ~6–8 turns. Then ₵ piles up because input is fixed by Claude and the
   floor is full: there is nothing worth buying.
4. **Orders ignore the factory** (principle: *flow channel*, *no impossible targets*). Sizes are
   fixed per turn, so a small turn can't fill them and a big factory finds them trivial. Three
   orders want three different goods, each needing its own line. More orders expire than get
   paid, and the reward comes only at completion, so most turns have no visible progress toward
   anything.
5. **RP is a single, slow faucet** (principle: *two currencies with distinct roles*). RP only
   comes from completed orders, so research stalls exactly when orders stall. ₵ and RP don't
   trade off against each other: there is no decision between "money now" and "progress".
6. **Claude's work style barely shows** (pillar 2). Edits vs Reads just shifts the ratio of
   plates to wire. Bash (coal) is a chore you must feed a boiler; crystal is stockpiled; failures
   only make clogs.
7. **The payday is quiet** (principle: *juice*, *sequenced reveal*). The dock stock disappears,
   numbers jump, the report lists facts in one block. The moment the whole loop builds toward has
   no build-up and no peak.

Side findings for the build session: `tools/day`'s work-day generator spaces calls 0.3–4 s apart
(~28 calls a minute, twice the real pace), and seeds 2 and 3 give the same day (`seed | 1`).

---

## 2 · The core loop, again

**The frame: each Claude turn is a shift, each Stop is payday.** The pause after a turn belongs to
Claude (read what it did); the play time is the shift itself, 1–5 minutes with half your
attention. Every decision must fit in 10 s – 3 min and the shift must pay something whatever you
did (pillars 1 and 4 stay).

### What the player decides each shift

| Decision | Where | Why it's a real choice |
|---|---|---|
| What to build next with ₵ | palette | more capacity vs a new chain vs saving for a vein |
| Which vein (yield) to buy | Veins panel | matches how *you* use Claude: a reader buys copper, a refactorer iron |
| Where things go | floor | sorting, space, boiler overdrive areas, belt throughput |
| Which order to chase / reroll | sidebar | Rush (quick ₵ now) vs Contract (RP over turns) |
| Crystal → lab (RP) or → lens (₵) | sorter filter | the progress-vs-money trade-off, decided by routing |
| What to research | research screen | new verbs vs speed vs space vs order slots |

### What a shift feels like

- **Minute 1 (fresh factory).** The starter line already runs. Items pop out of the intake
  tagged by the tool that made them ("+4 iron ore · Edit"), iron rolls into the smelter, plates
  and everything else roll into the dock with small "+₵3" floats. A Rush order says "Ship 15 iron
  plates this shift". Payday: the dock flies its goods away, the ₵ counter rolls up to ~₵620, a
  milestone pops ("First plate shipped · +2 RP"), and a hint points at the next step ("Copper
  sells raw for ₵1. A smelter makes it wire for ₵3.").
- **Hour 1.** 5–8 machines, gears flowing, a boiler's overdrive ring speeding up the smelters, a
  lab turning web searches into RP. Something new every shift: a purchase, a research node, a
  milestone or an order paid. The report says "₵ 21 per tool call" and that number is the score.
- **Day 3.** The floor is cramped (Expansion II), lens lines compete with labs for crystal, the
  intake lane is the bottleneck (Intake II), veins at level 3–5. A shift is about one change: a
  new circuit module, rerouting crystal, a rebuild after an expansion. ₵ per call ~80–110.
- **Week 1+.** New site (prestige, later phase): start a fresh map with a different ore mix and
  a permanent bonus, research kept or partly kept (decided when it's built).

### How Claude's work shapes the factory (pillar 2)

Every resource is useful from minute 1, and each has its own job:

| Claude does | Gives | Used for | You feel it as |
|---|---|---|---|
| Edit / Write | iron ore | plates → gears, circuits | "building days build things" |
| Read / Grep / other | copper ore | wire → circuits | the bulk of most days |
| Bash | coal | boiler **overdrive**: machines in range ×2 | "busy terminal = fast factory" |
| Web / agents | crystal | **lab → RP**, or lens (₵100) | "research days advance research" |
| Failed call | slag | recycler (₵2, later ore) or the scrap bin | a debugging day is messy, not ruinous |

The turn report names the shift's style from its biggest group ("Refactor shift · 55% edits",
"Investigation shift", "Debugging shift · 9 failures", "Research shift"). **Rule: the game never
rewards making Claude work worse.** No bonus for more calls, streaks or failures; failures stay
worth less than successes; the per-minute rate cap stays.

---

## 3 · Balance model

### The engine

Input is fixed by Claude, so growth comes from **value per call**: how much ₵ each tool call
becomes. It rises by three levers, each with its own currency:

1. **Conversion** (₵ machines, RP recipes): ore ₵1 → plate ₵3 → gear ₵10 / circuit ₵30 → lens ₵100.
2. **Yield** (₵ veins, the endless sink): more ore per call of a kind.
3. **Speed and space** (RP research): overdrive, Smelter II, belts, intake lanes, expansions.

**₵ per call** is shown in every report and on the stats page: the one number that says the
factory got better.

### Numbers (first guess, all in `tuning.go`)

| | value |
|---|---|
| Items per call | **4** (+1 per vein level of that ore); slag stays 2 per failed call |
| Intake | one item every 5 ticks (2/s); Intake II: two lanes |
| Prices | ore ₵1 · coal ₵1 · crystal ₵4 · plate ₵3 · wire ₵3 · gear ₵10 · circuit ₵30 · lens ₵100 · recycled slag ₵2 |
| Start | ₵300 and the starter line (below) |
| Machines (flat price, full refund) | smelter 100 · assembler 150 · boiler 120 · lab 150 · recycler 120 · storage 80 · dock 200 · scrap bin, belts, sorters, mergers free |
| Power | no power = 100%; a lit boiler: ×2 speed for machines in its 6×6 area; 1 coal per 10 s |
| Lab | 5 crystal → 1 RP, 10 s; Lab II (research): 4 crystal |
| Veins | iron, copper, coal: ₵400 × 2.5^level; crystal: ₵800 × 2.5^level |
| Recipes | unchanged (smelt 2 s; gear 2 plates 3 s; circuit 1 plate + 2 wire 5 s; lens crystal + circuit 8 s) |

Machine prices stay flat on purpose: the layout puzzle needs free rebuilding (full refund), and
veins carry the geometric curve instead.

### Orders (Rush + Contracts)

- **Rush** (1 slot, always): this shift only. Good = one the factory shipped in the last 3 turns
  (or plates at the start). Target = round5(0.5 × average shipped of that good per turn), min 5.
  Pays 1.5 × goods' price in ₵ and 1 RP. Expires at Stop without a trace; a new one each shift.
- **Contracts** (2 slots, +1 and +2 by research): 3–5 turns. Target = round5(1.3 × average per
  turn × turns) from the last 5 turns, or from the forecast for a good the factory can make but
  hasn't shipped. Pays 2 × goods' price in ₵, RP = turns + tier (plate/wire 0, gear 1, circuit 3,
  lens 6). Expiry: gone, no penalty (shipped goods were paid anyway).
- **Next step:** at most one contract may ask for a good that is unlocked but not built yet
  ("Ship 10 gears in 4 turns · needs an assembler"), small and +3 RP.
- **Never** a good that isn't unlocked. **One free reroll** per shift on an order with no progress.

### Milestones ("firsts")

A short quest list that is also the tutorial: first plate, first wire, first gear, first
circuit, first lens, power a machine, recycle 20 slag, ship 1,000 items, reach ₵10 per call,
₵50, ₵100… each +2 to +5 RP and one line in the report. Hour 1 has 6–8 of them; they carry the
early RP before contracts and labs do.

### Research tree v2 (RP)

Tier 1 unlocks verbs one at a time (progressive disclosure); later tiers add speed, space and
slots. Columns are tiers, the research screen lays them out from `needs` as today.

| Tier · cost | Nodes |
|---|---|
| 1 · 5 RP | Assembler (gears) · Boiler · Lab · Recycler |
| 2 · 20 RP | Circuits (Assembler) · Faster belts I · Recycler II (Recycler) · Storage + overflow valve · Expansion I · 3rd contract |
| 3 · 50 RP | Crystal lens (Circuits) · Smelter II (+60%) · Intake II · Faster belts II · Expansion II · Lab II (Lab) |
| 4 · 120 RP | Assembler II (+50%) · 4th contract · Expansion III · Vein discount (−20%) |
| New site | 300 RP + ₵100k lifetime (later phase) |

Starting palette: belt, sorter (splitter with filters, free from the start), merger, smelter,
dock, scrap bin.

### Target curves (average 40-call, 2.5-min turn)

| Point | Turn | ₵ per call | ₵ per turn | Machines | Research | Vein levels |
|---|---|---|---|---|---|---|
| Start | 1 | 6–8 | 250–320 | starter | 0 | 0 |
| End of hour 1 | ~15 | 15–25 | 600–1,000 | 6–8 | 4–5 | 1–2 |
| End of day 1 | ~30 | 30–45 | 1,200–1,800 | 10–12 | 7–9 | 4–6 |
| End of day 3 | ~75 | 70–110 | 3,000–4,500 | 16–20 | 13–15 | 10–14 |
| New site | ~150 (a week) | — | — | — | tree done | — |

RP: ~35 by the end of hour 1 (milestones ~15, rushes ~1 a shift, first contracts), ~90 by the
end of day 1, ~300 by day 3, ~800 in a week.

### Pacing rules (what the simulator checks)

- **P1 next goal in reach:** the cheapest useful purchase costs ≤ 1 turn of income in hour 1,
  ≤ 2 turns after.
- **P2 no hoarding:** a sensible player's bank stays ≤ 3 turns of income at the end of each turn.
- **P3 something new:** a purchase, research, milestone or paid order every shift in hour 1,
  every ≤ 2 shifts on day 1, every ≤ 4 shifts by day 3.
- **P4 winnable orders:** Rush 70–90% filled, Contracts 55–75%, never more expired than paid.
- **P5 research rhythm:** tier 1 done by turn ~8, first tier 2 by ~12, first tier 3 on day 2.
- **P6 vein payback:** each vein level pays for itself in 4–10 turns.

A scratch turn-level model (rough player, not a real sim) lands in these bands for hour 1 and
day 1: turn 1 ₵8 a call, turn 15 ~₵50, turn 30 ~₵120, with veins bought too fast and ₵ banked
past P2 by mid-day. The real check must be the sim: expect vein growth (2.5×) and contract pay to
be the main knobs.

### Simulator: `tools/day` v2

- Realistic turns: 20–60 calls, ~16 calls a minute, 20–90 s gaps; profiles `reader`, `editor`,
  `debugger` (15% failures), `researcher` (15% web/agents).
- Starts from a **fresh world** with the starter line, not a pre-built layout.
- A planner bot that places **modules** (pre-made stamps: copper smelter pair, gear cell, circuit
  cell, lab, boiler, recycler) into free floor, buys veins by payback, rushes/contracts and
  researches by a priority list. It doesn't have to be clever, just not silly.
- Prints the per-turn table plus ₵ per call, bank in turns of income, and **PASS/FAIL for P1–P6**.
  `-turns 15` is the first-hour check, `-turns 75` the three-day check; seeds actually vary.

---

## 4 · First hour script (zero knowledge)

Assumes ~15 shifts of ~40 calls. Each line is what the player sees and the one thing to do.

| Shift | What happens | ₵ after | RP |
|---|---|---|---|
| 0 | Page opens on the starter line: intake → sorter (iron left, slag right to the scrap bin) → smelter → dock. Goal strip: "Send Claude a prompt. Your factory runs while Claude works." | 300 | 0 |
| 1 | Items flow, plates reach the dock. Rush: 15 plates. Payday ~₵320. Milestone "First plate". Hint: build a smelter for copper (the ghost suggests a spot). | ~620 | 3 |
| 2 | Copper smelter making wire. Milestone "First wire". 5 RP → the research screen glows: pick Assembler, Boiler, Lab or Recycler. | ~1,000 | 6 |
| 3 | Assembler researched, built: first gear (milestone). A next-step contract: 10 gears in 4 turns. | ~1,200 | 4 |
| 4–5 | Boiler: the ring lights, machines in it show "×2". Bash-heavy shift visibly faster. First vein affordable: "Reads give 5 copper ore". | ~1,500 | 8 |
| 6–8 | Lab: crystal starts turning into RP. Recycler for the debugging shift. Tier 1 done. | — | ~20 |
| 9–12 | Second assembler, a second vein, the first contract paid with a stamp. ₵ per call ~20. | — | — |
| 13–15 | Circuits researched (20 RP): the first circuit, its milestone, a contract for 15 circuits. The report: "38 tool calls became 12 circuits · ₵24 per call". | — | ~35 |

---

## 5 · Feedback and juice

- **Live:** each item pops out of the intake with a tiny tool tag (+4 · Edit); machines puff
  when they finish a job; the dock shows "+₵3" floats per item and a running total for the
  shift; boiler rings pulse, machines inside show "×2"; a clog flashes once, then stays outlined.
- **Payday (the peak, ≤ 3 s, any key skips):** banner and chime → dock goods fly up as coins →
  the report counts in, in order: calls by group → items → shipped goods → ₵ total → each order's
  bar fills ("Contract complete!" stamp, cash register tick) → milestones → **₵ per call** with
  the change since last shift (▲ ₵3). Sequenced reveal, like a slot machine's or Balatro's
  scoring: each line lands before the next.
- **Report copy:** the headline stays ("38 tool calls became 12 circuits."), plus the shift
  style tag and "carried over: 40 copper ore waiting at the intake · build another smelter" when
  the factory couldn't keep up (cause and effect pointing at the fix).
- **Orders:** the Rush card sits on top in amber with "this shift"; contract bars fill live as
  the dock takes goods; reroll is a small ⟳ on the card.
- **Research:** buying a node flashes its card, the new piece gets a "NEW" badge in the palette
  until first placed, and a milestone may pop.
- **Veins:** a panel off the ₵ counter: "Edits give 4 iron ore → 5 · ₵400", the payback in shifts
  shown under each ("pays back in ~5 shifts").
- **Planning between shifts:** a forecast on each machine ("~38 plates next shift · input-bound")
  from the last 3 turns' mix, so cause and effect can be read before the next prompt.

---

## 6 · Keep and change

**Keep:** canvas floor, palette, inspector, research screen (layout from `needs`, new nodes fall
in place), banner and chime, report popover (re-sequenced), orders sidebar cards, floor status,
boiler area overlay (now "overdrive area"), clogged-belt outline and callout, the screenshot
harness, `tools/day` (rebuilt), the catalog as the one source of truth.

**Change:** prices, costs and items per call; power rule and its copy ("slowed" → "×2 overdrive");
filters free from the start, sorter wording; new world = starter line; scrap bin piece; lab
piece; research tree v2 with machines unlocked by tier 1 (palette tiles dim with "research X");
orders become Rush + Contracts with reroll; milestones; veins panel and protocol; ₵ per call in the
report and top bar; the payday sequence; forecast in the inspector. The live dev factory resets
for v2 (delete only the `factory` row, as before).

---

## 7 · Phased plan

Small phases, each ends playable. Same conventions as P4 (sim pure, Docker, one commit per task,
tests green, catalog drives the UI).

**D1 · First shift that pays** (sim + tuning + simulator)
1. Prices, costs, items per call 4, dock takes everything but slag, flat machine prices.
2. Power as overdrive (no power = 100%, boiler ×2), its tests and inspector/overlay copy.
3. Sorter filters free from the start; scrap bin piece (1×1, free, destroys what it takes).
4. Starter line on a new world (intake → sorter → smelter → dock, slag → scrap bin).
5. `tools/day` v2: realistic turns and profiles, fresh world, module bot, ₵ per call, P1–P6 report;
   fix the seed bug.
Done when: a zero-knowledge first shift pays ~₵250–320 and `tools/day -turns 15` passes P1 and P3.

**D2 · Goals every shift**
1. Rush order: sizing from shipped history, pay, expiry at Stop.
2. Contracts: sizing from history or forecast, next-step contract, slots, RP formula.
3. Reroll command (one free per shift).
4. Milestones: list, RP, report lines, goal strip.
5. Sidebar and report UI for all of it.
Done when: P4 passes over 30 turns and every hour-1 shift shows something new (P3).

**D3 · Research and veins**
1. Lab piece (crystal → RP), inspector.
2. Research tree v2: tier 1 unlocks machines, palette locks, new nodes (Smelter II, Intake II,
   Expansion II/III, Lab II, Assembler II, slots, vein discount).
3. Veins: world state, `vein` command, catalog, panel with payback.
4. Shift style tag and carried-over line in the report.
Done when: `tools/day -turns 75` passes P1–P6 on all four profiles.

**D4 · Juice**
1. Payday sequence (coins, count-in, stamps, ₵ per call delta, skip).
2. Live floats (intake tool tags, dock ₵, machine puffs, ×2 badges).
3. NEW badges, research flash, next-step hints and suggested-spot ghosts.
4. Forecast in the inspector.
5. Harness shots for all of it.
Done when: the screenshot set shows each state; the user plays a day on :8088.

**D5 · Balance and play day** — tune only `tuning.go` against the targets, record before/after
tables here, then the user plays a real day; fixes one commit each.

**Later:** New site (prestige), stats page with ₵ per call over time, Penpot redrawn for v2.
