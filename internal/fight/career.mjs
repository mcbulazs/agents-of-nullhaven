// Career check (docs/plans/phase-a.md A6.2, A10.3): heroes play turn after turn on Resolve over
// the maps (static/maps.json, then endless Null's Edge maps), level up and keep loot the way the
// game does. Prints win rates for every class × personality corner and checks the targets:
//   on Resolve: levels 1–2 at least 80%; ordinary places at levels 5–14 within 60–80%; hard
//   places 45–65%, each condition's four kinds within ±5 points; one region below at least 85%;
//   region 2 open by level 4–6 and region 3 by 8–11 on average; Null's Edge around depth 10 at
//   least 55%; personality corners no more than 12 points apart within a class; the four kinds
//   (and twisted against plain) within ±5 points in ordinary places at levels 5–14.
//   docker compose run --rm fightcheck            (N careers per cell, default 200)
import { readFileSync } from "node:fs";
import { availableParallelism } from "node:os";
import { Worker, isMainThread, parentPort } from "node:worker_threads";
import { CLASSES, CORNERS, POLICIES, mulberry32 } from "./static/engine.js";
import { simulateRun, PICKS, RUN, CONDS } from "./static/run.js";
import { itemChoices, equip, SLOTS } from "./static/items.js";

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
const CARDS = Number(process.env.CARDS || 160);
const maps = JSON.parse(readFileSync(new URL("./static/maps.json", import.meta.url))).maps;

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
if (process.env.MUL) process.env.MUL.split(",").forEach((m, i) => (rules.regions[i].mul = Number(m)));
// CTUNE=fog:boss:1.1,cold:waves:0.9 tries other condition scales
if (process.env.CTUNE) for (const t of process.env.CTUNE.split(",")) {
  const [c, k, v] = t.split(":");
  CONDS[c].mul[k] = Number(v);
}
// step 7: the enemy level of a region for a hero of this level (loot), and a gatekeeper's difficulty
export const enemyLevel = (region, level) => Math.max(region.lo, region.hi ? Math.min(level, region.hi) : level);
// the enemies' strength level: trailing the hero after a level-up (fight.TrailLevel), held in the band
const trailLevel = (xp) => {
  const { level, into, need } = levelInfo(xp);
  return level - (rules.difficulty.trail || 0) * (0.5 - into / need);
};
const regionLevel = (region, xp) => Math.max(region.lo, region.hi ? Math.min(trailLevel(xp), region.hi) : trailLevel(xp));
const deeper = (region, depth) => 1 + (region.depth?.enemy || 0) * depth;
const regionDifficulty = (cls, region, xp, depth) => difficulty(cls, regionLevel(region, xp)) * (region.mul || 1) * deeper(region, depth);
const gateDifficulty = (cls, region, xp, depth) =>
  (region.hi ? difficulty(cls, region.hi) : regionDifficulty(cls, region, xp, depth)) * region.gate.mul;
const lootLevel = (region, level, depth) => enemyLevel(region, level) + (region.depth?.loot || 0) * depth;

const BANDS = [[1, 2], [3, 4], [5, 8], [9, 14], [15, 99]];
const KINDS = ["boss", "swarm", "explore", "waves"];
const TWIST = Number(process.env.TWIST ?? 0.25); // the share of cards with a twist room
const ONLY = process.env.KINDS ? process.env.KINDS.split(",") : null; // e.g. KINDS=waves to tune one
const band = (l) => BANDS.findIndex(([a, b]) => l >= a && l <= b);

// The way through one Null's Edge map: 7 places and the gatekeeper, with the types and odds of
// internal/world's makeEdge (the lanes don't matter to a player who picks at random).
function edgeWay(r) {
  const way = [];
  const shrine = r() < 0.45 ? 2 + Math.floor(r() * 3) : -1; // the chance the way passes the map's shrine
  for (let k = 0; k < 7; k++) {
    const n = Math.floor(r() * 10);
    if (k === shrine) way.push({ type: "shrine" });
    else if (k > 0 && n < 2) way.push({ type: "hard", cond: Object.keys(CONDS)[Math.floor(r() * 3)] });
    else if (n < 4) way.push({ type: "open" });
    else way.push({ type: "slot", slot: SLOTS[Math.floor(r() * SLOTS.length)] });
  }
  return [...way, { type: "gate" }];
}

const tally = () => ({ win: 0, n: 0, t: 0 });
const count = (o, k, res) => {
  o[k] ??= tally();
  o[k].n++;
  o[k].win += res.win;
  o[k].t += res.t;
};

// A so-so player: fights a random place next to held land (the gatekeeper as soon as it can be
// reached), takes a random loot pick and a random passive. Every fight is one turn. Each fight
// is also simulated one region below (not kept) to measure the easy option.
function career(cls, corner, seed0, policy) {
  const r = mulberry32(seed0);
  const hero = { cls, stance: "steady", ...CORNERS[corner], level: 1, items: [], passives: [] };
  let xp = 0;
  let open = 0; // the top region, an index into rules.regions
  let depth = 0;
  let taken = new Set(["camp"]);
  let way = null; // the current Null's Edge way
  let step = 0;
  const out = BANDS.map(tally);
  const low = tally();
  const unlocked = []; // the hero's level when each gate fell
  const turnsAt = []; // and the turns it took
  const kinds = Object.fromEntries([...KINDS, "twisted", "plain"].map((k) => [k, tally()]));
  const more = {}; // hard places per condition and kind, gatekeepers, the Edge by depth
  const play = (o) => simulateRun(o, POLICIES[policy], PICKS[policy] || PICKS.resolve);
  for (let i = 0; i < CARDS; i++) {
    const kinds4 = ONLY || KINDS;
    const kind = kinds4[i % kinds4.length];
    const seed = Math.floor(r() * 2 ** 32);
    const twist = r() < TWIST ? KINDS.filter((k) => k !== kind)[Math.floor(r() * 3)] : "";
    const region = rules.regions[open];
    let place, blessed;
    if (region.hi) {
      const m = maps[open];
      const can = m.places.filter((p) => !taken.has(p.key) && m.paths.some(([a, b]) => (a === p.key && taken.has(b)) || (b === p.key && taken.has(a))));
      place = can.find((p) => p.type === "gate") || can[Math.floor(r() * can.length)];
      blessed = m.places.some((p) => p.type === "shrine" && taken.has(p.key));
    } else {
      way ??= edgeWay(r);
      place = way[step];
      blessed = way.slice(0, step).some((p) => p.type === "shrine");
    }
    const base = { seed, hero: { ...hero }, blessed };
    let res;
    if (place.type === "gate") {
      res = play({ ...base, kind: "boss", gate: true, difficulty: gateDifficulty(cls, region, xp, depth) });
      count(more, `gate ${open + 1}`, res);
    } else {
      res = play({ ...base, kind, twist, cond: place.cond, difficulty: regionDifficulty(cls, region, xp, depth) });
      if (!region.hi) count(more, `depth ${depth < 3 ? "0-2" : depth < 6 ? "3-5" : depth < 9 ? "6-8" : "9+"}`, res);
      if (place.cond) {
        if (hero.level >= 5) {
          count(more, "hard", res);
          count(more, `${place.cond} ${kind}`, res);
        }
      } else {
        count(out, band(hero.level), res);
        if (hero.level >= 5 && hero.level <= 14) {
          const { into, need } = levelInfo(xp);
          const phase = into < need / 3 ? "fresh" : into >= (2 * need) / 3 ? "late" : null;
          if (phase) count(kinds, phase, res);
          count(kinds, kind, res);
          count(kinds, twist ? "twisted" : "plain", res);
        }
        if (open > 0) count({ low }, "low", play({ ...base, kind, twist, difficulty: regionDifficulty(cls, rules.regions[open - 1], xp, 0) }));
      }
    }
    const loot = lootLevel(region, hero.level, depth);
    xp += res.win ? rules.xp.win : rules.xp.loss;
    if (res.win) {
      if (place.type === "gate" && region.hi) {
        unlocked.push(hero.level);
        turnsAt.push(i + 1);
        open++;
        taken = new Set(["camp"]);
      } else if (place.type === "gate") {
        depth++;
        way = null;
        step = 0;
      } else if (region.hi) taken.add(place.key);
      else step++;
      const choices = itemChoices(seed ^ 0x9e3779b9, cls, loot, place);
      hero.items = equip(hero.items, choices[Math.floor(r() * 3)]);
    }
    hero.level = levelOf(xp);
    rules.passiveLevels.forEach((at, k) => {
      if (hero.level >= at && hero.passives.length === k) hero.passives.push(rules.passives[cls][k][Math.floor(r() * 3)].key);
    });
  }
  return { out, level: hero.level, low, unlocked, turnsAt, kinds, more, depth };
}

// Workers play the careers (a cell at a time, the same seeds as in one thread); one core stays free.
if (!isMainThread) {
  parentPort.on("message", ({ id, cls, corner, policy }) => {
    const list = [];
    for (let k = 0; k < N; k++) list.push(career(cls, corner, 1_000_003 + k * 104729, policy));
    parentPort.postMessage({ id, list });
  });
}

async function playAll(policies) {
  const jobs = policies.flatMap((policy) => Object.keys(CLASSES).flatMap((cls) => Object.keys(CORNERS).map((corner) => ({ id: `${policy} ${cls} ${corner}`, cls, corner, policy }))));
  const done = {};
  await Promise.all(Array.from({ length: Math.max(1, Math.min(8, availableParallelism() - 1)) }, () => new Promise((resolve, reject) => {
    const w = new Worker(new URL(import.meta.url));
    const next = () => {
      const j = jobs.shift();
      if (j) w.postMessage(j);
      else w.terminate().then(resolve);
    };
    w.on("message", ({ id, list }) => { done[id] = list; next(); });
    w.on("error", reject);
    next();
  })));
  return done;
}

if (isMainThread) {
const POLICY = (process.env.POLICIES || "resolve,good").split(",");
const played = await playAll(POLICY);
let ok = true;
const pct = (w, n) => (n ? ((100 * w) / n).toFixed(0) + "%" : "-").padStart(5);
let allKinds;
let allMore;
for (const policy of POLICY) {
  allKinds = Object.fromEntries([...KINDS, "twisted", "plain"].map((k) => [k, { win: 0, n: 0, t: 0 }]));
  allMore = {};
  let deep = 0, cells = 0;
  const took = [[], []];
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
        const c = played[`${policy} ${cls} ${corner}`][k];
        c.out.forEach((b, i) => { sum[i].win += b.win; sum[i].n += b.n; total[i].win += b.win; total[i].n += b.n; });
        lv += c.level;
        deep += c.depth;
        cells++;
        c.turnsAt.forEach((n, g) => took[g].push(n));
        for (const k in c.more) {
          allMore[k] ??= tally();
          for (const f of ["win", "n", "t"]) allMore[k][f] += c.more[k][f];
        }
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
        const want = [[3.5, 5], [8, 11]];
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
  const avg = (l) => (l.length ? (l.reduce((a, b) => a + b, 0) / l.length).toFixed(0) : "-");
  console.log(`region 2 after ${avg(took[0])} turns, region 3 after ${avg(took[1])}; Null's Edge depth ${(deep / cells).toFixed(1)} after ${CARDS}`);
  for (const k of Object.keys(allMore).sort()) console.log("  " + k.padEnd(18) + pct(allMore[k].win, allMore[k].n) + `  n ${allMore[k].n}`);
  if (policy === "resolve") {
    const rate = (k) => (allMore[k]?.n >= 100 ? allMore[k].win / allMore[k].n : null);
    const hard = rate("hard");
    if (hard != null && (hard < 0.45 || hard > 0.65)) { ok = false; console.log("  FAIL hard places outside 45–65%"); }
    for (const c in CONDS) {
      const v = KINDS.map((k) => rate(`${c} ${k}`)).filter((x) => x != null);
      if (v.length > 1 && Math.max(...v) - Math.min(...v) > 0.1) { ok = false; console.log(`  FAIL ${c}: the kinds differ by ${(100 * (Math.max(...v) - Math.min(...v))).toFixed(0)} points (want ±5)`); }
    }
    if (rate("depth 9+") != null && rate("depth 9+") < 0.55) { ok = false; console.log("  FAIL Null's Edge at depth 9+ under 55%"); }
  }
  if (policy === "resolve" && allKinds.twisted.n >= 50 && Math.abs(allKinds.twisted.win / allKinds.twisted.n - allKinds.plain.win / allKinds.plain.n) > 0.05) {
    ok = false;
    console.log("  FAIL twisted and plain cards differ by more than 5 points");
  }
}
console.log(ok ? "\nok" : "\nFAILED");
process.exit(ok ? 0 : 1);
}
