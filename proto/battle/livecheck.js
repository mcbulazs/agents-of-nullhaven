// Headless check of the live fight test's rules:
//   docker compose run --rm protocheck node livecheck.js
import { newFight, play, PLACES, HOUSES, TRAITS } from "./js/pushes.js";
const N = Number(process.env.N) || 1000;
let bad = 0;
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) bad++; };
function rng(seed) { let s = seed >>> 0; return () => ((s = (s * 1664525 + 1013904223) >>> 0) / 2 ** 32); }

// a turn like the measured ones: mostly tiny, a few very long, failures rare, almost all recovered
function realTurn(r) {
  const n = r() < 0.12 ? 0 : Math.max(1, Math.round(Math.exp(1.1 + 1.25 * (r() + r() + r() - 1.5) * 1.6)));
  const t = ["prompt"];
  for (let i = 0; i < n; i++) {
    if (r() < 0.15) t.push("quiet");
    const x = r(), k = x < 0.28 ? "look" : x < 0.9 ? "strike" : x < 0.98 ? "other" : "ally";
    t.push(r() < 0.02 ? k + "!" : k);
  }
  if (n === 0) t.push("quiet"); t.push("end"); return t;
}
const of = (k, n) => () => ["prompt", ...Array(n).fill(k), "end"];
function rate(place, guild, turn, seed0 = 1) {
  let won = 0;
  for (let s = 0; s < N; s++) {
    const r = rng(seed0 + s * 7919), f = newFight(place, Math.floor(r() * 2 ** 31), guild);
    while (!f.result) for (const e of turn(r)) play(f, e.replace("!", ""), !e.endsWith("!"));
    won += f.result === "won";
  }
  return 100 * won / N;
}
const pairs = (h) => { const k = Object.keys(HOUSES[h].has); return k.flatMap((a, i) => k.slice(i + 1).map((b) => [a, b])); };
const none = { smithy: [], infirmary: [] };
const tops = [];
PLACES.forEach((p, i) => {
  const all = pairs("smithy").flatMap((s) => pairs("infirmary").map((m) => ({ g: { smithy: s, infirmary: m }, w: rate(i, { smithy: s, infirmary: m }, realTurn) }))).sort((a, b) => b.w - a.w);
  const zero = rate(i, none, realTurn);
  console.log(`\n${p.name} (${TRAITS[p.trait].name}): nothing practised ${zero.toFixed(0)}%`);
  for (const x of [...all.slice(0, 3), all[18], ...all.slice(-2)]) console.log("  ", x.w.toFixed(0) + "%", [...x.g.smithy, ...x.g.infirmary].join(" + "));
  check(zero < 40, "without the guild it usually loses");
  check(all[0].w - all.at(-1).w >= 20, "the choices matter (best against worst at least 20 points)");
  check(all[0].w < 99, "even the best guild can lose");
  tops.push([...all[0].g.smithy, ...all[0].g.infirmary].join());
});
check(new Set(tops).size > 1, "one set isn't the best everywhere");

console.log("\nHow Claude works must not matter much (a middling guild, all three places):");
const g = { smithy: ["plate", "edges"], infirmary: ["broth", "bandages"] };
const mean = (turn) => PLACES.reduce((a, _, i) => a + rate(i, g, turn), 0) / PLACES.length;
if (process.env.SHORT) process.exit();
const base = mean(realTurn);
const mix = (n) => (r) => ["prompt", ...Array.from({ length: n }, () => (r() < 0.3 ? "look" : "strike")), "end"];
const fell = (r) => { const t = mix(6)(r); t.splice(3, 0, "strike!"); return t; };
const ways = { "real days": base, "3 actions": mean(mix(3)), "60 actions": mean(mix(60)), "no tools": mean(of("quiet", 1)), "only strikes": mean(of("strike", 6)), "mostly looks": mean((r) => ["prompt", "look", "look", "strike", "look", "look", "strike", "end"]), "6 actions": mean(mix(6)), "6 and a fall every turn": mean(fell) };
for (const [k, v] of Object.entries(ways)) console.log("  ", v.toFixed(0) + "%", k);
check(Math.abs(ways["3 actions"] - ways["60 actions"]) <= 15, "turn size doesn't matter much");
check(Math.abs(ways["only strikes"] - ways["mostly looks"]) <= 20, "reading or striking doesn't matter much");
check(Math.abs(ways["6 actions"] - ways["6 and a fall every turn"]) <= 15, "falling and getting up neither pays nor ruins the place");
process.exit(bad ? 1 : 0);
