// Headless check of the trees test (docs/design/guild.md 3.1): do different Claudes end up with
// different best builds, and are those builds about equally strong?
//   docker compose run --rm protocheck node treecheck.js          (~10 min)
//   N=100 BUDGETS=16 docker compose run --rm protocheck node treecheck.js   (quick look)
// For each point budget the enemy is fitted so the measured days' best build wins about 80%.
// A greedy search (paths of up to 3 nodes, best gain per point) finds each Claude's best build;
// "one house" builds may spend only in the hall and that house.
import { NODES, ORDER, TREES, frontier, held, stats } from "./js/trees.js";
import { CLAUDES, TRAITS, place } from "./js/guildfight.js";

const N = Number(process.env.N) || 250;
const BUDGETS = (process.env.BUDGETS || "8,16,30").split(",").map(Number);
const TR = Object.keys(TRAITS);
let bad = 0;
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) bad++; };

/** Win rate (0..1) over all three traits, the same seeds every time; score adds a little margin. */
function rate(taken, c, tier, n = N, traits = TR) {
  const s = stats(taken);
  let won = 0, margin = 0;
  for (const t of traits) for (let i = 0; i < n; i++) { const r = place(s, t, tier, c, 1 + i * 7919); won += r.won; margin += r.margin; }
  const k = n * traits.length;
  return { win: won / k, score: won / k + 0.15 * margin / k };
}

/** Paths of 1 to 3 untaken nodes that can be taken in order. */
function paths(taken, allowed) {
  const out = [], walk = (t, p) => {
    for (const id of frontier(t)) {
      if (!allowed(id)) continue;
      const q = [...p, id]; out.push(q);
      if (q.length < 3) walk([...t, id], q);
    }
  };
  walk(taken, []);
  // a longer path is only worth weighing when it reaches something big or opens a house
  return out.filter((p) => p.length === 1 || "nku".includes(NODES.get(p.at(-1)).kind) || p.some((id) => NODES.get(id).kind === "u"));
}

const fit = (build, c = CLAUDES.real) => {
  let lo = 0.5, hi = 4;
  for (let i = 0; i < 14; i++) { const m = (lo + hi) / 2; if (rate(build, c, m, 150).win > 0.8) lo = m; else hi = m; }
  return (lo + hi) / 2;
};

/** A guild's career: one path at a time, the best gain per point against the enemy it will meet then. */
function career(c, tiers, max, allowed = () => true) {
  let taken = [];
  while (taken.length < max) {
    let best = null;
    for (const p of paths(taken, allowed)) {
      const len = taken.length + p.length;
      if (len > max) continue;
      const tier = tiers[len], gain = (rate([...taken, ...p], c, tier).score - rate(taken, c, tier).score) / p.length;
      if (!best || gain > best.gain) best = { p, gain };
    }
    if (!best) break;
    taken = [...taken, ...best.p];
  }
  return taken;
}

const houseOf = (id) => NODES.get(id).tree;
const shape = (taken) => {
  const per = {}; for (const id of taken) per[houseOf(id)] = (per[houseOf(id)] || 0) + 1;
  return ORDER.filter((t) => per[t]).map((t) => `${TREES[t].name} ${per[t]}`).join(", ");
};
const bigs = (taken) => taken.filter((id) => "nk".includes(NODES.get(id).kind)).map((id) => NODES.get(id).name).join(", ");
const topHouse = (taken) => {
  const per = {}; for (const id of taken) if (houseOf(id) !== "hall") per[houseOf(id)] = (per[houseOf(id)] || 0) + 1;
  return Object.entries(per).sort((a, b) => b[1] - a[1])[0]?.[0] || "hall";
};

const claudes = Object.keys(CLAUDES);
const MAX = Math.max(...BUDGETS);
// how fast places get harder: the measured days' guild, grown point by point, keeps winning about 80%
const tiers = [fit([])];
{
  let build = [];
  while (build.length < MAX) {
    const was = build.length, guess = tiers[was] * 1.03;
    let best = null;
    for (const p of paths(build, () => true)) {
      if (was + p.length > MAX) continue;
      const gain = (rate([...build, ...p], CLAUDES.real, guess).score - rate(build, CLAUDES.real, guess).score) / p.length;
      if (!best || gain > best.gain) best = { p, gain };
    }
    build = [...build, ...best.p];
    const t = fit(build);
    for (let k = was + 1; k <= build.length; k++) tiers[k] = tiers[was] + (t - tiers[was]) * (k - was) / (build.length - was);
  }
}
const careers = Object.fromEntries(claudes.map((n) => [n, career(CLAUDES[n], tiers, MAX)]));

// the fight itself must not favour a kind of Claude: no points, the enemy the measured days beat half the time
{
  let lo = 0.5, hi = 4;
  for (let i = 0; i < 14; i++) { const m = (lo + hi) / 2; if (rate([], CLAUDES.real, m, 150).win > 0.5) lo = m; else hi = m; }
  const base = claudes.map((n) => rate([], CLAUDES[n], (lo + hi) / 2, N * 2).win);
  console.log("\n== no points ==\n" + claudes.map((n, i) => `  ${CLAUDES[n].name.padEnd(20)} ${(100 * base[i]).toFixed(0).padStart(3)}%`).join("\n"));
  check(Math.max(...base) - Math.min(...base) <= 0.1, "without points, every kind of Claude within 10 points");
}

for (const B of BUDGETS) {
  // the enemy at this level: the best build found for the measured days wins about 80%
  const realBest = claudes.map((n) => careers[n].slice(0, B)).sort((a, b) => rate(b, CLAUDES.real, tiers[B]).score - rate(a, CLAUDES.real, tiers[B]).score)[0];
  const tier = fit(realBest);
  console.log(`\n== ${B} points (enemy ×${tier.toFixed(2)}; with no points the measured days win ${(100 * rate([], CLAUDES.real, tier).win).toFixed(0)}%) ==`);
  const best = {};
  for (const name of claudes) {
    const c = CLAUDES[name], b = careers[name].slice(0, B), w = rate(b, c, tier, N * 2).win;
    best[name] = { b, w };
    console.log(`  ${c.name.padEnd(20)} ${(100 * w).toFixed(0).padStart(3)}%  ${shape(b)}${bigs(b) ? "  [" + bigs(b) + "]" : ""}`);
  }
  // each Claude's build played by the other Claudes: the diagonal should be the best of its column
  console.log("\n  build of ↓ played by →   " + claudes.map((n) => n.padStart(9)).join(""));
  let own = 0;
  for (const a of claudes) {
    const row = claudes.map((n) => rate(best[a].b, CLAUDES[n], tier).win);
    console.log("  " + CLAUDES[a].name.padEnd(24) + row.map((x) => (100 * x).toFixed(0).padStart(9)).join(""));
  }
  for (const n of claudes) {
    const col = claudes.map((a) => rate(best[a].b, CLAUDES[n], tier).win), mine = col[claudes.indexOf(n)];
    if (mine >= Math.max(...col) - 0.02) own++;
  }
  const tops = new Set(claudes.map((n) => topHouse(best[n].b)));
  const ws = claudes.map((n) => best[n].w);
  check(tops.size >= 3, `different Claudes lean on different houses (${[...tops].map((t) => TREES[t].name).join(", ")})`);
  check(own >= 4, `a Claude's own build suits it better than the others' (${own} of ${claudes.length})`);
  check(Math.max(...ws) - Math.min(...ws) <= 0.12, `every Claude's best is about as strong (${(100 * Math.min(...ws)).toFixed(0)}–${(100 * Math.max(...ws)).toFixed(0)}%)`);
  const plate = claudes.filter((n) => best[n].b.includes("sPlate")).length;
  check(plate <= claudes.length / 2, `Better plate in at most half the best builds (${plate})`);
}

if (!process.env.SHORT) {
  // one house only: can a specialist keep up, and does the right house differ per Claude?
  const B = BUDGETS[Math.floor(BUDGETS.length / 2)], tier = tiers[B];
  console.log(`\n== one house only (the hall and that house), ${B} points, win % ==`);
  console.log("  " + "".padEnd(22) + ORDER.slice(1).map((t) => TREES[t].name.slice(0, 11).padStart(13)).join(""));
  let close = 0;
  for (const name of claudes) {
    const c = CLAUDES[name], all = rate(careers[name].slice(0, B), c, tier).win;
    const row = ORDER.slice(1).map((t) => rate(career(c, tiers, B, (id) => houseOf(id) === "hall" || houseOf(id) === t), c, tier).win);
    console.log("  " + c.name.padEnd(22) + row.map((x) => (100 * x).toFixed(0).padStart(13)).join(""));
    if (Math.max(...row) >= all - 0.15) close++;
  }
  check(close >= 4, "going all in on one house stays a real build (within 15 points of the best)");
}
process.exit(bad ? 1 : 0);
