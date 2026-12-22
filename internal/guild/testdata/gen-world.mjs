// Writes world.json: the map test's generator (proto/battle/js/worldgen.js) and its player side,
// played from three seeds, for the Go port's test. Rerun after changing worldgen.js:
//   docker compose run --rm protocheck node ../../internal/guild/testdata/gen-world.mjs
import { writeFileSync } from "node:fs";
import { Realm, World } from "../../../proto/battle/js/worldgen.js";

const r4 = (x) => Math.round(x * 1e4) / 1e4, out = [];
for (const seed of [1, 20261222, 3735928559]) {
  const world = new World(seed), realm = new Realm(world, 450, 2), steps = [];
  for (let i = 0; i < 60; i++) {
    // now and then aim far into what is seen, else take the nearest open place
    let target = null;
    if (i % 7 === 3) for (const n of realm.seen.keys()) if (!realm.held.has(n) && (!target || Math.hypot(n.x, n.y) > Math.hypot(target.x, target.y))) target = n;
    const n = (target && realm.toward(target)) || realm.nearest();
    if (!n) break;
    const fresh = realm.take(n);
    steps.push({ target: target?.id ?? "", took: n.id, fresh: fresh.map(([m, k]) => [m.id, r4(k)]) });
  }
  const chunks = [...world.chunks.values()].map((c) => ({ cx: c.cx, cy: c.cy, places: c.nodes.map((n) => ({
    id: n.id, x: r4(n.x), y: r4(n.y), type: n.type, land: n.land, name: n.name, house: n.house, trait: n.trait || "", danger: n.danger, links: n.links.map((m) => m.id) })) }));
  out.push({ seed, first: [world.first.cx, world.first.cy], steps, chunks, seen: [...realm.seen].map(([n, k]) => [n.id, k]) });
}
writeFileSync(new URL("world.json", import.meta.url), JSON.stringify(out));
console.log(out.map((w) => `${w.seed}: ${w.steps.length} taken, ${w.chunks.length} chunks, ${w.chunks.reduce((a, c) => a + c.places.length, 0)} places`).join("; "));
