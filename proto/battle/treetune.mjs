// Tree tuner (docs/design/guild.md 3.4): measures what every node is worth and scales its numbers.
//   docker compose run --rm protocheck node treetune.mjs                  (report only)
//   docker compose run --rm -e ROUNDS=5 protocheck node treetune.mjs      (tune; writes tuned.json)
// Guilds to measure in: every made-up Claude with every pair of houses (combos live between two
// houses) at two sizes, each against the enemy it beats half the time. A node's worth is what
// adding it changes, in percent of enemy strength (taking it away, if the guild has it), without the road to it. Two numbers:
// best, the mean of its best tenth of guilds (is it good somewhere?), and all, the mean over all of
// them (is it good everywhere?). A node is scaled until best sits near its kind's target; one that
// is nearly as good everywhere is held lower, so knowing where it fits is what pays.
import { Worker, isMainThread, parentPort } from "node:worker_threads";
import { writeFileSync } from "node:fs";
import { NODES, RULES, stats } from "./js/trees.js";
import { CLAUDES } from "./js/guildfight.js";
import { HOUSES, career, fit, houseOf, rateOf } from "./js/treesearch.js";

const N = Number(process.env.N) || 40, SIZES = [22, 55], ids = [...NODES.values()].filter((n) => "snk".includes(n.kind)).map((n) => n.id);
const orig = new Map([...NODES].map(([id, n]) => [id, { ...n.fx }]));
const scaled = (k, v) => typeof v === "number" && !RULES.has(k);
/** Only the gains are scaled; prices and rules stay. */
function apply(scale) { for (const [id, n] of NODES) for (const [k, v] of Object.entries(orig.get(id))) n.fx[k] = scaled(k, v) && v > 0 ? v * (scale[id] ?? 1) : v; }

if (!isMainThread) {
  parentPort.on("message", ({ scale, c, pair, tiers }) => {
    apply(scale);
    const cl = CLAUDES[c], out = [];
    const full = career(cl, (p) => tiers[0] + tiers[1] * p, SIZES.at(-1), 16, (id) => houseOf(id) === "hall" || pair.includes(houseOf(id)));
    for (const size of SIZES) {
      const build = full.slice(0, size), s = stats(build), tier = fit(build, cl, 0.5), base = rateOf(s, cl, tier, N).margin, worth = {};
      // in percent of enemy strength: what the same guild loses to an enemy 6% stronger and wins from one 6% weaker
      const slope = (rateOf(s, cl, tier / 1.06, N).margin - rateOf(s, cl, tier * 1.06, N).margin) / 12;
      for (const id of ids) {
        const has = build.includes(id), t = { ...s };
        for (const [k, v] of Object.entries(NODES.get(id).fx)) t[k] = (t[k] || 0) + (has ? -v : v);
        worth[id] = (has ? -1 : 1) * (rateOf(t, cl, tier, N).margin - base) / slope;
      }
      out.push({ c, pair, size, build, tier, worth });
    }
    parentPort.postMessage(out);
  });
} else {
  const workers = Array.from({ length: Number(process.env.WORKERS) || 4 }, () => new Worker(new URL(import.meta.url)));
  const pool = (jobs) => new Promise((done) => {
    const out = []; let left = jobs.length; const todo = [...jobs];
    const next = (w) => { const j = todo.shift(); if (!j) return; w.once("message", (m) => { out.push(...m); if (--left === 0) done(out); else next(w); }); w.postMessage(j); };
    workers.forEach(next);
  });
  const pairs = HOUSES.flatMap((a, i) => HOUSES.slice(i + 1).map((b) => [a, b]));
  const mean = (a) => a.reduce((x, y) => x + y, 0) / a.length, med = (a) => [...a].sort((x, y) => x - y)[a.length >> 1];
  const TARGET = { s: 1.2, n: 4, k: 9 };
  let scale = JSON.parse(process.env.SCALE || "{}"), tiers = [0.9, 0.03];
  const rounds = Number(process.env.ROUNDS) || 0, t0 = Date.now();
  for (let round = 0; round <= rounds; round++) {
    const res = await pool(Object.keys(CLAUDES).flatMap((c, i) => pairs.filter((_, j) => round === rounds || (i + j + round) % 2 === 0).map((pair) => ({ scale, c, pair, tiers }))));
    const t22 = med(res.filter((r) => r.size === SIZES[0]).map((r) => r.tier)), t55 = med(res.filter((r) => r.size === SIZES[1]).map((r) => r.tier));
    tiers = [t22 - (t55 - t22) / (SIZES[1] - SIZES[0]) * SIZES[0], (t55 - t22) / (SIZES[1] - SIZES[0])];
    const rows = ids.map((id) => {
      const w = res.map((r) => r.worth[id]).sort((a, b) => b - a), top = w.slice(0, Math.ceil(w.length / 10));
      const where = res.reduce((a, r) => (r.worth[id] > a.worth[id] ? r : a));
      return { id, kind: NODES.get(id).kind, best: mean(top), all: mean(w), where: `${where.c} ${where.pair.join("+")} ${where.size}`, taken: res.filter((r) => r.build.includes(id)).length / res.filter((r) => NODES.get(id).tree === "hall" || r.pair.includes(NODES.get(id).tree)).length };
    });
    const off = rows.map((r) => Math.abs(Math.log(Math.max(0.1, r.best / TARGET[r.kind]))));
    console.log(`[${((Date.now() - t0) / 60000).toFixed(1)}m] round ${round}: enemy ×${t22.toFixed(2)} at ${SIZES[0]} points, ×${t55.toFixed(2)} at ${SIZES[1]}; off target ${mean(off).toFixed(3)}`);
    if (round === rounds || round === 0) {
      for (const kind of "knsb") for (const r of rows.filter((r) => r.kind === kind).sort((a, b) => b.best - a.best))
        if (kind !== "s" || r.best < 0.6 || r.best > 2) console.log(`  ${r.kind} ${r.id.padEnd(10)} ${NODES.get(r.id).name.padEnd(24)} best ${r.best.toFixed(1).padStart(5)}  all ${r.all.toFixed(1).padStart(5)}  taken ${(100 * r.taken).toFixed(0).padStart(3)}%  ×${(scale[r.id] ?? 1).toFixed(2)}  ${r.where}`);
    }
    writeFileSync(new URL("tuned.json", import.meta.url), JSON.stringify({ scale, tiers, rows }, null, 1));
    if (round === rounds) break;
    scale = { ...scale };
    for (const r of rows) {
      // good nearly everywhere: held to two thirds of the target
      const general = Math.max(0, Math.min(1, (r.all / Math.max(0.05, r.best) - 0.45) / 0.35)), want = TARGET[r.kind] * (1 - general / 3);
      const f = Math.max(0.5, Math.min(2, (want / Math.max(0.05, r.best)) ** 0.8));
      scale[r.id] = +Math.max(0.12, Math.min(6, (scale[r.id] ?? 1) * f)).toFixed(3);
    }
  }
  process.exit(0);
}
