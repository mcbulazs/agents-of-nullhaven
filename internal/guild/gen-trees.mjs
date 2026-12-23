// Writes trees.json (the buildings' trees, embedded by the server) from the trees test's
// proto/battle/js/trees.js, and testdata/trees-check.json (what the JS says about random builds,
// for the Go test). Rerun after changing the trees:
//   docker compose run --rm protocheck node ../../internal/guild/gen-trees.mjs
import { writeFileSync } from "node:fs";
import { FX, NODES, ORDER, RELICS, TREES, canRefund, frontier, held, stats } from "../../proto/battle/js/trees.js";
import { rng } from "../../proto/battle/js/guildfight.js";

const r4 = (x) => Math.round(x * 1e4) / 1e4;
const out = {
  fx: FX, order: ORDER,
  trees: Object.fromEntries(ORDER.map((t) => [t, { name: TREES[t].name, text: TREES[t].text, unlock: TREES[t].unlock || "" }])),
  relics: Object.fromEntries(Object.entries(RELICS).map(([k, r]) => [k, { name: r.name, text: r.text }])),
  nodes: [...NODES.values()].map((n) => ({ id: n.id, tree: n.tree, kind: n.kind, name: n.name, fx: n.fx, x: r4(n.x), y: r4(n.y), orbit: n.orbit, ring: n.ring, ...(n.relic && { relic: n.relic }), links: [...n.links].sort() })),
};
writeFileSync(new URL("trees.json", import.meta.url), JSON.stringify(out, null, 1) + "\n");

const r = rng(7), check = [];
for (let i = 0; i < 60; i++) {
  let taken = [];
  const pts = Math.floor(r() * 90);
  while (taken.length < pts) { const fr = [...frontier(taken)]; if (!fr.length) break; taken = [...taken, fr[Math.floor(r() * fr.length)]]; }
  const s = stats(taken);
  for (const k in s) s[k] = r4(s[k]);
  check.push({ taken, held: [...held(taken)].sort(), frontier: [...frontier(taken)].sort(), stats: s, refund: taken.filter((id) => canRefund(taken, id)).sort() });
}
writeFileSync(new URL("testdata/trees-check.json", import.meta.url), JSON.stringify(check));
console.log(out.nodes.length, "nodes,", check.length, "builds");
