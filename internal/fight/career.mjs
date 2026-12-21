// Career check (docs/plans/phase-a.md A6.2): heroes play card after card on Resolve, level up
// and keep loot the way the game does, with the difficulty curve from static/rules.json. Prints
// win rates by level band for every class × personality corner and checks the targets:
//   on Resolve: levels 1–2 at least 80%, the top region at levels 5–14 within 60–80%, one
//   region below at least 85%, region 2 open by level 4–7 and region 3 by 9–12 on average, and
//   within each class the personality corners no more than 12 points apart; step 8: cards cycle
//   Boss, Swarm, Explore, Waves (a quarter with a twist room), and in the top region at levels
//   5–14 the four kinds (and twisted against plain cards) stay within ±5 points of each other.
//   docker compose run --rm fightcheck            (N careers per cell, default 200)
import { readFileSync } from "node:fs";
import { CLASSES, CORNERS, POLICIES, mulberry32 } from "./static/engine.js";
import { simulateRun, PICKS, RUN } from "./static/run.js";
import { itemChoices, equip } from "./static/items.js";

const rules = JSON.parse(readFileSync(new URL("./static/rules.json", import.meta.url)));
// START=… PER=… try other curves without editing rules.json; POLICIES=resolve to skip good play
if (process.env.START) rules.difficulty.start = Number(process.env.START);
if (process.env.PER) rules.difficulty.per = Number(process.env.PER);
if (process.env.GATE) process.env.GATE.split(",").forEach((m, i) => (rules.regions[i].gate.mul = Number(m))); // per gate
// KTUNE=boss:0.9:-0.02,swarm:… tries other kind scales (run.js RUN.kinds) without editing
if (process.env.KTUNE) for (const t of process.env.KTUNE.split(",")) {
  const [k, at1, per] = t.split(":");
  RUN.kinds[k] = { ...RUN.kinds[k], at1: Number(at1), per: Number(per) };
}
const N = Number(process.env.N || 200);
const CARDS = Number(process.env.CARDS || 80);

if (process.env.TRAIL) rules.difficulty.trail = Number(process.env.TRAIL);

export function levelOf(xp) {
  return levelInfo(xp).level;
}
function levelInfo(xp) {
  let level = 1;
  let need = rules.levels.first;
  while (xp >= need) {
    xp -= need;
    level++;
    need = rules.levels.first + rules.levels.step * (level - 1);
  }
  return { level, into: xp, need };
}
const difficulty = (cls, level) => rules.difficulty.start * (1 + rules.difficulty.per * rules.difficulty.cls[cls] * (level - 1));
// step 7: the enemy level of a region for a hero of this level (loot), and a gatekeeper's difficulty
export const enemyLevel = (region, level) => Math.max(region.lo, region.hi ? Math.min(level, region.hi) : level);
// the enemies' strength level: trailing the hero after a level-up (fight.TrailLevel), held in the band
const trailLevel = (xp) => {
  const { level, into, need } = levelInfo(xp);
  return level - (rules.difficulty.trail || 0) * (0.5 - into / need);
};
const regionLevel = (region, xp) => Math.max(region.lo, region.hi ? Math.min(trailLevel(xp), region.hi) : trailLevel(xp));
const gateDifficulty = (cls, region) => difficulty(cls, region.hi) * region.gate.mul;

const BANDS = [[1, 2], [3, 4], [5, 8], [9, 14], [15, 99]];
const KINDS = ["boss", "swarm", "explore", "waves"];
const TWIST = Number(process.env.TWIST ?? 0.25); // the share of cards with a twist room
const ONLY = process.env.KINDS ? process.env.KINDS.split(",") : null; // e.g. KINDS=waves to tune one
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
  const kinds = Object.fromEntries([...KINDS, "twisted", "plain"].map((k) => [k, { win: 0, n: 0, t: 0 }]));
  const play = (o) => simulateRun(o, POLICIES[policy], PICKS[policy] || PICKS.resolve);
  for (let i = 0; i < CARDS; i++) {
    const kinds4 = ONLY || KINDS;
    const kind = kinds4[i % kinds4.length];
    const seed = Math.floor(r() * 2 ** 32);
    const twist = r() < TWIST ? KINDS.filter((k) => k !== kind)[Math.floor(r() * 3)] : "";
    const top = rules.regions[open];
    const gate = top.gate && hero.level >= top.hi;
    let res, lootLevel;
    if (gate) {
      res = play({ seed, kind: "boss", gate: true, hero: { ...hero }, difficulty: gateDifficulty(cls, top) });
      lootLevel = top.hi;
      if (res.win) {
        open++;
        unlocked.push(hero.level);
      }
    } else {
      const el = enemyLevel(top, hero.level);
      res = play({ seed, kind, twist, hero: { ...hero }, difficulty: difficulty(cls, regionLevel(top, xp)) });
      lootLevel = el;
      const b = out[band(hero.level)];
      b.n++;
      b.win += res.win;
      if (process.env.KBAND) {
        // tuning aid: win rates per kind and level band (KBAND=1)
        const k = `${kind[0]}${band(hero.level)}`;
        kinds[k] ??= { win: 0, n: 0, t: 0 };
        kinds[k].n++;
        kinds[k].win += res.win;
      }
      if (hero.level >= 5 && hero.level <= 14) {
        const { into, need } = levelInfo(xp);
        const phase = into < need / 3 ? "fresh" : into >= (2 * need) / 3 ? "late" : null;
        if (phase) {
          kinds[phase] ??= { win: 0, n: 0, t: 0 };
          kinds[phase].n++;
          kinds[phase].win += res.win;
        }
        for (const k of [kind, twist ? "twisted" : "plain"]) {
          kinds[k].n++;
          kinds[k].win += res.win;
          kinds[k].t += res.t;
        }
      }
      if (open > 0) {
        const below = rules.regions[open - 1];
        const lr = play({ seed, kind, twist, hero: { ...hero }, difficulty: difficulty(cls, regionLevel(below, xp)) });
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
      const choices = itemChoices(seed ^ 0x9e3779b9, cls, lootLevel);
      hero.items = equip(hero.items, choices[Math.floor(r() * 3)]);
    }
  }
  return { out, level: hero.level, low, unlocked, kinds };
}

let ok = true;
const pct = (w, n) => (n ? ((100 * w) / n).toFixed(0) + "%" : "-").padStart(5);
let allKinds;
for (const policy of (process.env.POLICIES || "resolve,good").split(",")) {
  allKinds = Object.fromEntries([...KINDS, "twisted", "plain"].map((k) => [k, { win: 0, n: 0, t: 0 }]));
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
      const kinds = Object.fromEntries([...KINDS, "twisted", "plain"].map((k) => [k, { win: 0, n: 0, t: 0 }]));
      for (let k = 0; k < N; k++) {
        const c = career(cls, corner, 1_000_003 + k * 104729, policy);
        c.out.forEach((b, i) => { sum[i].win += b.win; sum[i].n += b.n; total[i].win += b.win; total[i].n += b.n; });
        lv += c.level;
        low.win += c.low.win;
        low.n += c.low.n;
        c.unlocked.forEach((l, g) => gates[g].push(l));
        for (const k in c.kinds) {
          kinds[k] ??= { win: 0, n: 0, t: 0 };
          allKinds[k] ??= { win: 0, n: 0, t: 0 };
          for (const f of ["win", "n", "t"]) { kinds[k][f] += c.kinds[k][f]; allKinds[k][f] += c.kinds[k][f]; }
        }
      }
      rows.push(sum);
      const opened = gates.filter((g) => g.length).map((g, i) => `R${i + 2}@L${(g.reduce((a, b) => a + b, 0) / g.length).toFixed(1)} (${Math.round((100 * g.length) / N)}%)`);
      console.log(`${cls}/${corner}`.padEnd(18) + sum.map((b) => pct(b.win, b.n).padStart(7)).join("") +
        `  ${(lv / N).toFixed(1)}   below ${pct(low.win, low.n)}   ${opened.join(" ")}`);
      const kr = Object.entries(kinds).filter(([, v]) => v.n >= 20);
      console.log("".padEnd(18) + kr.map(([k, v]) => `${k} ${pct(v.win, v.n).trim()}`).join("  "));
      if (policy === "resolve") {
        const four = kr.filter(([k]) => KINDS.includes(k)).map(([, v]) => v.win / v.n);
        if (four.length > 1 && Math.max(...four) - Math.min(...four) > 0.1) {
          ok = false;
          console.log(`  FAIL the kinds differ by ${(100 * (Math.max(...four) - Math.min(...four))).toFixed(0)} points (want ±5)`);
        }
      }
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
  console.log("kinds (L5-14)".padEnd(18) + Object.entries(allKinds).filter(([, v]) => v.n).map(([k, v]) => `${k} ${pct(v.win, v.n).trim()} ${(v.t / v.n).toFixed(0)}s`).join("  "));
  if (policy === "resolve" && allKinds.twisted.n >= 50 && Math.abs(allKinds.twisted.win / allKinds.twisted.n - allKinds.plain.win / allKinds.plain.n) > 0.05) {
    ok = false;
    console.log("  FAIL twisted and plain cards differ by more than 5 points");
  }
}
console.log(ok ? "\nok" : "\nFAILED");
process.exit(ok ? 0 : 1);
