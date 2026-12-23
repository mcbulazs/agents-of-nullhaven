// Writes fight.json: places played by the JS rules (proto/battle/js/guildfight.js), for the Go
// port's test. Rerun after changing the JS rules:
//   docker compose run --rm protocheck node ../../internal/guild/testdata/gen-fight.mjs
import { writeFileSync } from "node:fs";
import { CLAUDES, TRAITS, newFight, play, turn, rng } from "../../../proto/battle/js/guildfight.js";
import { FX, NODES, frontier, stats } from "../../../proto/battle/js/trees.js";

const r = rng(20261222), out = [];
const claudes = Object.values(CLAUDES), traits = Object.keys(TRAITS);
const r6 = (x) => Math.round(x * 1e6) / 1e6;
for (let i = 0; i < 240; i++) {
  // a random build of 0 to 80 points, keystones and all
  let taken = [];
  const pts = Math.floor(r() * 81);
  while (taken.length < pts) { const fr = [...frontier(taken)]; if (!fr.length) break; taken = [...taken, fr[Math.floor(r() * fr.length)]]; }
  // every third place instead holds a handful of nodes from anywhere, so each effect and every odd
  // pair of them is played (the random builds alone rarely reach the outer rings)
  if (i % 3 === 2) { const all = [...NODES.keys()]; taken = Array.from({ length: 5 + Math.floor(r() * 25) }, () => all[Math.floor(r() * all.length)]); taken = [...new Set(taken)]; }
  const s = stats(taken), trait = traits[i % 3], seed = Math.floor(r() * 2 ** 31);
  let tier = 0.7 + r() * 1.2 + pts * 0.012;
  // every tenth place: thorns against a weak enemy, so the last blow often kills (review, 2026-12-22)
  if (i % 10 === 0) { s.thorns = (s.thorns || 0) + 10; tier = 0.6; }
  const c = claudes[i % claudes.length], f = newFight(s, trait, tier, seed), events = [], beats = [];
  const tr = rng(seed ^ 0x5bd1e995);
  while (!f.result) for (const e of turn(c, tr)) {
    const k = e.replace("!", ""), ok = !e.endsWith("!");
    events.push(ok ? k : k + "!");
    for (const b of play(f, k, ok)) beats.push([b.b, r6(b.n || 0), b.push, r6(b.hp), r6(b.max), r6(b.foe), b.down ? 1 : 0, b.marks]);
  }
  out.push({ stats: s, trait, tier, seed, events, beats, result: f.result });
}
writeFileSync(new URL("fight.json", import.meta.url), JSON.stringify(out));
const missing = Object.keys(FX).filter((k) => !out.some((p) => p.stats[k]));
if (missing.length) { console.error("no place plays these effects:", missing.join(", ")); process.exit(1); }
if (out.filter((p) => Object.keys(p.stats).length > 5).length < out.length / 2) { console.error("most guilds are empty"); process.exit(1); }
console.log(out.length, "places,", out.reduce((a, p) => a + p.beats.length, 0), "beats,", out.filter((p) => p.result === "won").length, "won");
