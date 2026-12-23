// Failing must never pay, against any one enemy (docs/design/guild.md 7). Averages over the traits
// once hid that it did: Cruel enemies punish falls so hard that the gains elsewhere disappeared.
//   docker compose run --rm protocheck node failcheck.mjs      (~1 min)
// Plays the same turns three ways: as they are, with one failed strike added to every push, and
// with the first strike of every push failing once before it works.
import { CLAUDES, TRAITS, newFight, play, rng, turn } from "./js/guildfight.js";
import { NODES, stats } from "./js/trees.js";
import { career, fitOf, relics } from "./js/treesearch.js";

const N = Number(process.env.N) || 1500, traits = ["", ...Object.keys(TRAITS)];
const WAYS = {
  none: (t) => t,
  added: (t) => { const i = t.findIndex((e) => e !== "prompt" && e !== "end"); return i < 0 ? t : [...t.slice(0, i), "strike!", ...t.slice(i)]; },
  retried: (t) => { const i = t.findIndex((e) => e === "strike"); return i < 0 ? t : [...t.slice(0, i), "strike!", ...t.slice(i)]; },
};
function win(s, trait, tier, c, way) {
  let w = 0;
  for (let i = 0; i < N; i++) {
    const r = rng(1 + i * 7919), f = newFight(s, trait, tier, Math.floor(r() * 2 ** 31)); f.mute = true;
    while (!f.result) for (const e of WAYS[way](turn(c, r))) play(f, e.replace("!", ""), !e.endsWith("!"));
    w += f.result === "won";
  }
  return w / N;
}
const c = CLAUDES.real, falling = [...NODES.values()].filter((n) => Object.keys(n.fx).some((k) => ["rise", "grit", "fallGuard", "riseMark", "fallChain"].includes(k)) && !n.fx.ironWill).map((n) => n.id);
let worst = -1;
relics.push("hinge");
const wounds = career(CLAUDES.talker, (p) => 0.85 + 0.027 * p, 30, 24);
if (!wounds.some((id) => NODES.get(id).relic)) wounds.push("wHinge", "wJagged", "w3", "wKeen");
for (const [name, b] of [["no nodes", []], ["with the Red Hinge", wounds], ["everything about falling", falling], ["25 points, ordinary days", career(c, (p) => 0.85 + 0.027 * p, 25, 24)], ["25 points, fails often", career(CLAUDES.failer, (p) => 0.85 + 0.027 * p, 25, 24)], ["50 points, fails often", career(CLAUDES.failer, (p) => 0.85 + 0.027 * p, 50, 24)]]) {
  const s = stats(b), tier = fitOf(s, c, 0.5, 150);
  console.log(`\n${name} (enemy ×${tier.toFixed(2)})`.padEnd(46) + "as is   one added   one retried");
  for (const t of traits) {
    const [a, x, y] = Object.keys(WAYS).map((w) => win(s, t, tier, c, w)); worst = Math.max(worst, x - a, y - a);
    console.log("  " + (t || "no trait").padEnd(43) + [a, x, y].map((v) => (100 * v).toFixed(0).padStart(4) + "%    ").join("  "));
  }
}
console.log(`\n${worst <= 0.02 ? "ok  " : "FAIL"} failing never wins more places (at most ${(100 * worst).toFixed(1)} points more)`);
process.exit(worst <= 0.02 ? 0 : 1);
