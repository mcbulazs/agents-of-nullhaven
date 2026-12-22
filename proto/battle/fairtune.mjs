// Fairness tuner for the guild fight (js/guildfight.js, docs/design/guild.md 3.2): with no points,
// every made-up Claude should win about as often. Coordinate descent over T's knobs, seconds a run.
//   docker compose run --rm protocheck node fairtune.mjs                       (report only)
//   docker compose run --rm -e TUNE=1 protocheck node fairtune.mjs             (search, prints new knobs)
//   docker compose run --rm -e TUNE=1 -e KNOBS=fall,fury protocheck node fairtune.mjs
// Constraints keep failure a setback: a fall costs at least 5 health and getting up gives back less.
import { CLAUDES, TRAITS, newFight, play, turn, rng, T } from "./js/guildfight.js";
const N = Number(process.env.N) || 500, TR = Object.keys(TRAITS), cl = Object.keys(CLAUDES);
function won(trait, tier, c, seed) {
  const r = rng(seed), f = newFight({}, trait, tier, Math.floor(r() * 2 ** 31));
  while (!f.result) for (const e of turn(c, r)) play(f, e.replace("!", ""), !e.endsWith("!"));
  return f.result === "won";
}
const rate = (c, tier, traits = TR, n = N) => { let w = 0; for (const t of traits) for (let i = 0; i < n; i++) w += won(t, tier, c, 1 + i * 7919); return w / (n * traits.length); };
function table() {
  let lo = 0.5, hi = 4; for (let i = 0; i < 12; i++) { const m = (lo + hi) / 2; if (rate(CLAUDES.real, m, TR, 120) > 0.5) lo = m; else hi = m; }
  const tier = (lo + hi) / 2;
  return cl.map((n) => TR.map((t) => rate(CLAUDES[n], tier, [t])));
}
// cost: spread of overall rates, plus a lighter push against any one trait being lopsided
function cost(tb) {
  const all = tb.map((r) => r.reduce((a, b) => a + b) / r.length);
  const per = TR.map((_, j) => { const c = tb.map((r) => r[j]); return Math.max(...c) - Math.min(...c); });
  return Math.max(...all) - Math.min(...all) + 0.25 * per.reduce((a, b) => a + b) / per.length;
}
const KN = (process.env.KNOBS || "fall,riseHeal,fury,cruel,hide,weak").split(",");
const step = { fall: 1.5, riseHeal: 1.5, fury: 0.05, cruel: 0.4, hide: 0.03, weak: 0.03, exposed: 0.03 };
const lim = { fall: [5, 12], riseHeal: [0, 9], fury: [0, 0.6], cruel: [1.5, 4], hide: [0.03, 0.2], weak: [1, 1.2], exposed: [1, 1.2] };
let best = cost(table());
if (!process.env.TUNE) KN.length = 0;
else console.log("start", best.toFixed(3), JSON.stringify(Object.fromEntries(KN.map((k) => [k, T[k]]))));
for (let round = 0; round < 4; round++) {
  for (const k of KN) for (const d of [1, -1]) {
    for (;;) {
      const was = T[k], v = +(was + d * step[k]).toFixed(3);
      if (v < lim[k][0] || v > lim[k][1]) break;
      if ((k === "riseHeal" && v > T.fall * 0.6) || (k === "fall" && T.riseHeal > v * 0.6)) break; // getting up gives back less than the fall took
      T[k] = v; const c = cost(table());
      if (c < best - 0.004) { best = c; console.log(" ", k, v, c.toFixed(3)); } else { T[k] = was; break; }
    }
  }
  for (const k of KN) step[k] /= 2;
}
const tb = table();
if (process.env.TUNE) console.log("end", best.toFixed(3), JSON.stringify(Object.fromEntries(KN.map((k) => [k, T[k]]))));
console.log("win % with no points".padEnd(22) + "all" + TR.map((t) => TRAITS[t].name.slice(0, 10).padStart(12)).join(""));
cl.forEach((n, i) => console.log(CLAUDES[n].name.padEnd(20), (100 * tb[i].reduce((a, b) => a + b) / 3).toFixed(0).padStart(4), tb[i].map((x) => (100 * x).toFixed(0).padStart(11) + "%").join("")));
const all = tb.map((r) => r.reduce((a, b) => a + b) / r.length);
const ok = Math.max(...all) - Math.min(...all) <= 0.1;
console.log(ok ? "ok  " : "FAIL", "every kind of Claude within 10 points");
process.exit(ok ? 0 : 1);
