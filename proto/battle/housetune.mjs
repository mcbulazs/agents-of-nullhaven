// Balances whole buildings after treetune.mjs has balanced their nodes: finds a scale for each so
// that every made-up Claude's own best guild (25 and 50 points) beats about as strong an enemy.
//   docker compose run --rm protocheck node housetune.mjs        (~15 min; prints the scales)
import { Worker, isMainThread, parentPort } from "node:worker_threads";
import { NODES, RULES, ORDER } from "./js/trees.js";
import { CLAUDES } from "./js/guildfight.js";
import { career, fit, houseOf } from "./js/treesearch.js";

const orig = new Map([...NODES].map(([id, n]) => [id, { ...n.fx }])), claudes = Object.keys(CLAUDES);
const apply = (scale) => { for (const [id, n] of NODES) for (const [k, v] of Object.entries(orig.get(id))) n.fx[k] = v > 0 && !RULES.has(k) ? v * (scale[n.tree] ?? 1) : v; };
if (!isMainThread) {
  parentPort.on("message", ({ scale, c }) => {
    apply(scale);
    const b = career(CLAUDES[c], (p) => 0.85 + 0.027 * p, 50, 24), count = {};
    for (const id of b) count[houseOf(id)] = (count[houseOf(id)] || 0) + 1;
    parentPort.postMessage({ c, t: [25, 50].map((k) => fit(b.slice(0, k), CLAUDES[c], 0.6, 60)), count });
  });
} else {
  const workers = Array.from({ length: 4 }, () => new Worker(new URL(import.meta.url)));
  const run = (scale) => new Promise((done) => {
    const out = {}, todo = [...claudes]; let left = todo.length;
    const next = (w) => { const c = todo.shift(); if (!c) return; w.once("message", (m) => { out[c] = m; if (--left === 0) done(out); else next(w); }); w.postMessage({ scale, c }); };
    workers.forEach(next);
  });
  const TARGET = [1.42, 2.2]; // what a guild with 25 and 50 points should beat
  async function score(scale) {
    const r = await run(scale); let cost = 0;
    for (const k of [0, 1]) { const l = claudes.map((c) => Math.log(r[c].t[k] / TARGET[k])); cost += Math.sqrt(l.reduce((a, x) => a + x * x, 0) / l.length); }
    // every house should lead some Claude's guild
    const led = new Set(claudes.map((c) => Object.entries(r[c].count).filter(([h]) => h !== "hall").sort((a, b) => b[1] - a[1])[0][0]));
    return { cost: cost + 0.04 * (5 - led.size), text: claudes.map((c) => `${c} ${r[c].t.map((x) => x.toFixed(2)).join("/")}`).join("  ") + "  led by " + [...led].join(",") };
  }
  const scale = JSON.parse(process.env.SCALE || "{}"); let best = await score(scale);
  console.log("start", best.cost.toFixed(3), best.text);
  for (const step of [1.2, 1.09]) for (const h of ORDER.slice(1)) for (const f of [step, 1 / step]) for (;;) {
    const t = { ...scale, [h]: +((scale[h] ?? 1) * f).toFixed(3) }; if (t[h] < 0.5 || t[h] > 2) break;
    const r = await score(t);
    if (r.cost >= best.cost - 0.005) break;
    best = r; Object.assign(scale, t); console.log("keep ", best.cost.toFixed(3), JSON.stringify(scale), best.text);
  }
  console.log("end", JSON.stringify(scale)); process.exit(0);
}
