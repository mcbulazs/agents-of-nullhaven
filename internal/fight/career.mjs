// Career check (docs/plans/phase-a.md A6.2): heroes play card after card on Resolve, level up
// and keep loot the way the game does, with the difficulty curve from static/rules.json. Prints
// win rates by level band for every class × personality corner and checks the targets:
//   on Resolve: levels 1–2 at least 80%, the top region at levels 5–14 within 60–80%, one
//   region below at least 85%, region 2 open by level 4–7 and region 3 by 9–12 on average, and
//   within each class the personality corners no more than 12 points apart.
//   docker compose run --rm fightcheck            (N careers per cell, default 200)
import { readFileSync } from "node:fs";
import { CLASSES, CORNERS, POLICIES, simulate, mulberry32 } from "./static/engine.js";
import { itemChoices, equip } from "./static/items.js";

const rules = JSON.parse(readFileSync(new URL("./static/rules.json", import.meta.url)));
// START=… PER=… try other curves without editing rules.json; POLICIES=resolve to skip good play
if (process.env.START) rules.difficulty.start = Number(process.env.START);
if (process.env.PER) rules.difficulty.per = Number(process.env.PER);
if (process.env.GATE) process.env.GATE.split(",").forEach((m, i) => (rules.regions[i].gate.mul = Number(m))); // per gate
const N = Number(process.env.N || 200);
const CARDS = Number(process.env.CARDS || 80);

export function levelOf(xp) {
  let level = 1;
  let need = rules.levels.first;
  while (xp >= need) {
    xp -= need;
    level++;
    need = rules.levels.first + rules.levels.step * (level - 1);
  }
  return level;
}
const difficulty = (cls, level) => rules.difficulty.start * (1 + rules.difficulty.per * rules.difficulty.cls[cls] * (level - 1));
// step 7: the enemy level of a region for a hero of this level, and a gatekeeper's difficulty
export const enemyLevel = (region, level) => Math.max(region.lo, region.hi ? Math.min(level, region.hi) : level);
const gateDifficulty = (cls, region) => difficulty(cls, region.hi) * region.gate.mul;

const BANDS = [[1, 2], [3, 4], [5, 8], [9, 14], [15, 99]];
const band = (l) => BANDS.findIndex(([a, b]) => l >= a && l <= b);

// A so-so player: fights every card in the top region, challenges the gatekeeper with the
// first card once at its level, takes a random loot pick and a random passive. Each card is
// also simulated one region below (not kept) to measure the easy option.
function career(cls, corner, seed0, policy) {
  const r = mulberry32(seed0);
  const hero = { cls, stance: "steady", ...CORNERS[corner], level: 1, items: [], passives: [] };
  let xp = 0;
  let open = 0; // the top region unlocked, an index into rules.regions
  const out = BANDS.map(() => ({ win: 0, n: 0 }));
  const low = { win: 0, n: 0 };
  const unlocked = []; // the hero's level when each gate fell
  for (let i = 0; i < CARDS; i++) {
    const kind = i % 2 ? "swarm" : "boss";
    const seed = Math.floor(r() * 2 ** 32);
    const top = rules.regions[open];
    const gate = top.gate && hero.level >= top.hi;
    let res, lootLevel;
    if (gate) {
      res = simulate({ seed, kind: "boss", hero: { ...hero }, difficulty: gateDifficulty(cls, top) }, POLICIES[policy]);
      lootLevel = top.hi;
      if (res.win) {
        open++;
        unlocked.push(hero.level);
      }
    } else {
      const el = enemyLevel(top, hero.level);
      res = simulate({ seed, kind, hero: { ...hero }, difficulty: difficulty(cls, el) }, POLICIES[policy]);
      lootLevel = el;
      const b = out[band(hero.level)];
      b.n++;
      b.win += res.win;
      if (open > 0) {
        const below = rules.regions[open - 1];
        const lr = simulate({ seed, kind, hero: { ...hero }, difficulty: difficulty(cls, enemyLevel(below, hero.level)) }, POLICIES[policy]);
        low.n++;
        low.win += lr.win;
      }
    }
    xp += res.win ? rules.xp.win : rules.xp.loss;
    hero.level = levelOf(xp);
    rules.passiveLevels.forEach((at, k) => {
      if (hero.level >= at && hero.passives.length === k) hero.passives.push(rules.passives[cls][k][Math.floor(r() * 3)].key);
    });
    if (res.win) {
      const choices = itemChoices(seed ^ 0x9e3779b9, cls, lootLevel, hero.items);
      hero.items = equip(hero.items, choices[Math.floor(r() * 3)]);
    }
  }
  return { out, level: hero.level, low, unlocked };
}

let ok = true;
const pct = (w, n) => (n ? ((100 * w) / n).toFixed(0) + "%" : "-").padStart(5);
for (const policy of (process.env.POLICIES || "resolve,good").split(",")) {
  console.log(`\n${policy}: win rate by level band, ${N} careers of ${CARDS} cards per cell`);
  console.log("cell".padEnd(18) + BANDS.map(([a, b]) => `L${a}-${b > 50 ? "" : b}`.padStart(7)).join("") + "  final level");
  const total = BANDS.map(() => ({ win: 0, n: 0 }));
  for (const cls in CLASSES) {
    const rows = [];
    for (const corner in CORNERS) {
      const sum = BANDS.map(() => ({ win: 0, n: 0 }));
      let lv = 0;
      const low = { win: 0, n: 0 };
      const gates = rules.regions.map(() => []);
      for (let k = 0; k < N; k++) {
        const c = career(cls, corner, 1_000_003 + k * 104729, policy);
        c.out.forEach((b, i) => { sum[i].win += b.win; sum[i].n += b.n; total[i].win += b.win; total[i].n += b.n; });
        lv += c.level;
        low.win += c.low.win;
        low.n += c.low.n;
        c.unlocked.forEach((l, g) => gates[g].push(l));
      }
      rows.push(sum);
      const opened = gates.filter((g) => g.length).map((g, i) => `R${i + 2}@L${(g.reduce((a, b) => a + b, 0) / g.length).toFixed(1)} (${Math.round((100 * g.length) / N)}%)`);
      console.log(`${cls}/${corner}`.padEnd(18) + sum.map((b) => pct(b.win, b.n).padStart(7)).join("") +
        `  ${(lv / N).toFixed(1)}   below ${pct(low.win, low.n)}   ${opened.join(" ")}`);
      if (policy === "resolve") {
        if (low.n && low.win / low.n < 0.85) { ok = false; console.log(`  FAIL one region below ${pct(low.win, low.n)} < 85%`); }
        const want = [[4, 7], [9, 12]];
        gates.forEach((g, i) => {
          if (i >= want.length) return;
          const avg = g.length ? g.reduce((a, b) => a + b, 0) / g.length : 99;
          if (g.length < N / 2 || avg < want[i][0] || avg > want[i][1]) {
            ok = false;
            console.log(`  FAIL region ${i + 2} opened by ${g.length}/${N} at level ${avg.toFixed(1)}, want most by ${want[i][0]}–${want[i][1]}`);
          }
        });
      }
      if (policy === "resolve") {
        const early = sum[0].win / sum[0].n;
        if (early < 0.8) { ok = false; console.log(`  FAIL early ${pct(sum[0].win, sum[0].n)} < 80%`); }
        for (const i of [2, 3]) {
          if (sum[i].n < 20) continue;
          const v = sum[i].win / sum[i].n;
          if (v < 0.6 || v > 0.8) { ok = false; console.log(`  FAIL band ${i} ${pct(sum[i].win, sum[i].n)} outside 60–80%`); }
        }
      }
    }
    // Personality comes from the work, so within a class no corner may pull far ahead (rule 7).
    if (policy === "resolve") {
      for (const i of [0, 1, 2, 3]) {
        const vs = rows.filter((r) => r[i].n >= 20).map((r) => r[i].win / r[i].n);
        if (vs.length > 1 && Math.max(...vs) - Math.min(...vs) > 0.12) {
          ok = false;
          console.log(`  FAIL ${cls} band ${i}: corners ${pct(Math.min(...vs) * 100, 100)}–${pct(Math.max(...vs) * 100, 100)} differ by more than 12 points`);
        }
      }
    }
  }
  console.log("all".padEnd(18) + total.map((b) => pct(b.win, b.n).padStart(7)).join(""));
}
console.log(ok ? "\nok" : "\nFAILED");
process.exit(ok ? 0 : 1);
