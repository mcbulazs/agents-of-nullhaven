// The first stronghold on paper, "The Shut Gate" (docs/design/progression-ideas.md 5): does it make a guild build
// differently? It plays the game's own rules (js/guildfight.js RULESETS.gate) and fails if one of these is not so, at 25 points:
//   1. no usual guild wins over 25% (four for each kind of Claude: grown against weaker and stronger enemies, and one without
//      the Smithy, the easy start that is too weak there with or without the rules)
//   2. every kind of Claude has a guild that wins 45%
//   3. failing never pays there, against any one trait
// It prints 20 and 30 points too, to look at.   docker compose run --rm protocheck node gatecheck.mjs   (~1 min, 3 workers; -e POINTS=25 for only
// those, -e GATE='{"tier":1.5}' for other numbers)
import { Worker, isMainThread, parentPort, workerData } from "node:worker_threads";
import { CLAUDES, RULESETS, TRAITS, newFight, play, rng, turn } from "./js/guildfight.js";
import { NODES, stats } from "./js/trees.js";
import { career, rate } from "./js/treesearch.js";

const { tier = RULESETS.gate.tier, ...over } = JSON.parse(process.env.GATE || "{}"); Object.assign(RULESETS.gate, over);
const names = Object.keys(CLAUDES), pc = (x) => (100 * x).toFixed(0).padStart(3) + "%";
const big = (b) => b.filter((id) => "nk".includes(NODES.get(id).kind)).map((id) => NODES.get(id).name).join(", ");
const shape = (b) => { const o = {}; for (const id of b) o[NODES.get(id).tree] = (o[NODES.get(id).tree] || 0) + 1; return Object.entries(o).map(([k, v]) => `${k} ${v}`).join(", "); };
const ALL = process.env.POINTS ? [25] : [25, 20, 30];
const WAYS = {
  asIs: (t) => t,
  added: (t) => { const i = t.findIndex((e) => e !== "prompt" && e !== "end"); return i < 0 ? t : [...t.slice(0, i), "strike!", ...t.slice(i)]; },
  retried: (t) => { const i = t.findIndex((e) => e === "strike"); return i < 0 ? t : [...t.slice(0, i), "strike!", ...t.slice(i)]; },
};
/** Wins of a guild at the gate when its turns fail more, against one trait. */
function failing(s, c, trait, way, n = 1000) {
  let w = 0;
  for (let i = 0; i < n; i++) {
    const r = rng(500000 + i * 7919), f = newFight(s, trait, tier, Math.floor(r() * 2 ** 31), "gate"); f.mute = true;
    while (!f.result) for (const e of WAYS[way](turn(c, r))) play(f, e.replace("!", ""), !e.endsWith("!"));
    w += f.result === "won";
  }
  return w / n;
}
if (isMainThread) {
  const jobs = []; for (const P of ALL) for (const n of names) jobs.push([P, n]);
  const got = new Map(); let next = 0;
  await Promise.all(Array.from({ length: 3 }, () => new Promise((done, fail) => {
    const w = new Worker(new URL(import.meta.url)); const go = () => { if (next < jobs.length) w.postMessage(jobs[next++]); else { w.terminate(); done(); } };
    w.on("message", ([key, v]) => { got.set(key, v); go(); }); w.on("error", fail); go();
  })));
  let bad = 0; const check = (ok, text) => { console.log(`${ok ? "ok  " : "FAIL"} ${text}`); if (!ok) bad++; };
  for (const P of [...ALL].sort()) {
    console.log(`\n== ${P} points, the gate at ×${tier} ==`);
    for (const n of names) { const v = got.get(P + n);
      console.log(`  ${CLAUDES[n].name.padEnd(19)} usual guilds ${v.usual.map(pc).join(" ")}   built for it ${pc(v.built)}, shares ${pc(v.shared)} of the nodes\n      usual:  ${shape(v.u)} [${big(v.u)}]\n      for it: ${shape(v.b)} [${big(v.b)}]`); }
  }
  const at = names.map((n) => got.get(25 + n)), most = Math.max(...at.flatMap((v) => v.usual)), least = Math.min(...at.map((v) => v.built)), pays = Math.max(...at.map((v) => v.pays));
  console.log("");
  check(most <= 0.25, `no usual guild wins over 25% (at most ${pc(most)})`);
  check(least >= 0.45, `every Claude has a guild that wins 45% (at least ${pc(least)})`);
  check(pays <= 0.02, `failing never wins more, against any one trait (at most ${(100 * pays).toFixed(1)} points)`);
  process.exit(bad ? 1 : 0);
} else parentPort.on("message", ([P, n]) => {
  const c = CLAUDES[n], usuals = [0.85, 0.75, 0.95].map((a) => career(c, (p) => a + 0.027 * p, P, 24)).concat([career(c, (p) => 0.85 + 0.027 * p, P, 24, (id) => NODES.get(id).tree !== "smithy")]), b = career(c, () => tier, P, 24, undefined, undefined, "gate");
  const win = (x) => rate(x, c, tier, 400, undefined, "gate").win; let pays = -1;
  if (P === 25) for (const s of [stats(b), stats(usuals[0])]) for (const t of ["", ...Object.keys(TRAITS)]) { const a = failing(s, c, t, "asIs"); for (const w of ["added", "retried"]) pays = Math.max(pays, failing(s, c, t, w) - a); }
  parentPort.postMessage([P + n, { usual: usuals.map(win), built: win(b), shared: b.filter((id) => usuals[0].includes(id)).length / P, u: usuals[0], b, pays }]);
});
