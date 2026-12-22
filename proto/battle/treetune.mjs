// Tree tuner (docs/plans/guild-p1.md G2): scales each house's effects so every made-up Claude's
// own best build is about as strong, and different Claudes lean on different houses.
//   docker compose run --rm protocheck node treetune.mjs          (~1 h on the laptop; prints scales)
//   SCALES='{"tower":1.25}' ... node treetune.mjs                 (start from these)
// A scale multiplies a house's positive numbers; flags (Berserker...) and costs (negative numbers)
// stay. Careers grow in worker threads against a fixed enemy schedule; the score refits the enemy
// per budget so the measured days' best wins about 80%, like treecheck.js. Check the result with
// treecheck.js, then write the scaled numbers into js/trees.js.
import { Worker, isMainThread, parentPort, workerData } from "node:worker_threads";
import { NODES, ORDER } from "./js/trees.js";
import { CLAUDES } from "./js/guildfight.js";
import { career, fit, rate } from "./js/treesearch.js";

const FLAGS = new Set(["berserk", "bulwark", "hunter", "storm", "ironWill", "stack"]);
const orig = new Map([...NODES].map(([id, n]) => [id, { ...n.fx }]));
export function apply(scales) {
  for (const [id, n] of NODES) for (const [k, v] of Object.entries(orig.get(id)))
    n.fx[k] = typeof v === "number" && v > 0 && !FLAGS.has(k) ? v * (scales[n.tree] ?? 1) : v;
}
const N = Number(process.env.N) || 60, BUDGETS = [8, 16, 24], MAX = 24;
const tiers = Array.from({ length: MAX + 1 }, (_, k) => 0.98 + 0.0167 * k);

if (!isMainThread) {
  parentPort.on("message", ({ scales, claude }) => {
    apply(scales);
    parentPort.postMessage(career(CLAUDES[claude], tiers, MAX, N));
  });
} else {
  const claudes = Object.keys(CLAUDES);
  const workers = Array.from({ length: Number(process.env.WORKERS) || 3 }, () => new Worker(new URL(import.meta.url)));
  const careers = (scales) => {
    const todo = [...claudes], out = {};
    return new Promise((done) => {
      const next = (w) => {
        const c = todo.shift();
        if (!c) { if (Object.keys(out).length === claudes.length) done(out); return; }
        w.once("message", (b) => { out[c] = b; next(w); });
        w.postMessage({ scales, claude: c });
      };
      workers.forEach(next);
    });
  };
  const house = (b) => { const per = {}; for (const id of b) { const t = NODES.get(id).tree; if (t !== "hall") per[t] = (per[t] || 0) + 1; } return Object.entries(per).sort((a, b) => b[1] - a[1])[0]?.[0] || "hall"; };
  async function score(scales) {
    const cs = await careers(scales);
    apply(scales);
    let cost = 0; const rows = [];
    for (const B of BUDGETS) {
      const realBest = claudes.map((n) => cs[n].slice(0, B)).sort((a, b) => rate(b, CLAUDES.real, tiers[B], N).score - rate(a, CLAUDES.real, tiers[B], N).score)[0];
      const tier = fit(realBest, CLAUDES.real, 0.8, 100);
      // each Claude's best of the builds found (its own greedy career can miss one another found)
      const ws = claudes.map((n) => Math.max(...claudes.map((a) => rate(cs[a].slice(0, B), CLAUDES[n], tier, 2 * N).win)));
      const tops = new Set(claudes.map((n) => house(cs[n].slice(0, B))));
      cost += (Math.max(...ws) - Math.min(...ws)) + (tops.size < 3 ? 0.1 : 0);
      rows.push(`${B}: ${ws.map((w) => (100 * w).toFixed(0)).join("/")} ${[...tops].join(",")}`);
    }
    return { cost: cost / BUDGETS.length, rows };
  }
  const scales = JSON.parse(process.env.SCALES || "{}");
  const t0 = Date.now(), log = (...a) => console.log(`[${((Date.now() - t0) / 60000).toFixed(1)}m]`, ...a);
  let best = await score(scales);
  log("start", best.cost.toFixed(3), JSON.stringify(scales), "|", best.rows.join(" | "));
  const knobs = ORDER.slice(1);
  for (const step of [1.3, 1.12]) for (const k of knobs) for (const d of [step, 1 / step]) {
    for (;;) {
      const was = scales[k] ?? 1, v = +(was * d).toFixed(3);
      if (v < 0.4 || v > 2.5) break;
      const tryS = { ...scales, [k]: v }, r = await score(tryS);
      log(" try", k, v, r.cost.toFixed(3), "|", r.rows.join(" | "));
      if (r.cost < best.cost - 0.01) { best = r; Object.assign(scales, tryS); log("  keep", JSON.stringify(scales)); } else break;
    }
  }
  log("end", best.cost.toFixed(3), JSON.stringify(scales), "|", best.rows.join(" | "));
  process.exit(0);
}
