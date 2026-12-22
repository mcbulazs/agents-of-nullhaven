// Headless check of the endless map: docker compose run --rm protocheck node worldcheck.js
import { World, Realm, W, crosses, landAt } from "./js/worldgen.js";
import { mulberry32 } from "./js/engine.js";
const SEEDS = Number(process.env.SEEDS || 40), R = 4;
let bad = 0;
const fail = (s, m) => { bad++; console.log(`FAIL seed ${s}: ${m}`); };
const avg = (l) => l.reduce((a, b) => a + b, 0) / l.length;
const range = (l) => `${avg(l).toFixed(1)} (${Math.min(...l).toFixed(0)}–${Math.max(...l).toFixed(0)})`;
const steps = (from, w, inside) => {
  const d = new Map([[from, 0]]); let ring = [from];
  while (ring.length) { const nx = []; for (const n of ring) for (const m of n.links) if (!d.has(m) && inside(m)) { d.set(m, d.get(n) + 1); nx.push(m); } ring = nx; }
  return d;
};
const st = { per: [], dead: [], deg: [], tower1: [], hold1: [], between: [], clear: [], border: [], longest: [], patches: [], ms: [] };
for (let s = 1; s <= SEEDS; s++) {
  const r = mulberry32(s);
  const w = new World(s * 7919);
  // make the chunks in a random order: the player may come from anywhere
  const todo = [];
  for (let x = -R; x <= R; x++) for (let y = -R; y <= R; y++) todo.push([x, y]);
  todo.sort(() => r() - 0.5);
  const t = performance.now();
  for (const [x, y] of todo) w.chunk(x, y);
  st.ms.push((performance.now() - t) / todo.length);
  const nodes = [...w.nodes.values()];
  const d = steps(w.hall, w, () => true);
  if (d.size !== nodes.length) fail(s, `${nodes.length - d.size} places can't be reached`);
  for (let i = 0; i < w.edges.length; i++) for (let j = i + 1; j < w.edges.length; j++) if (crosses(...w.edges[i], ...w.edges[j])) fail(s, "paths cross");
  let close = Infinity;
  for (let i = 0; i < nodes.length; i++) for (let j = i + 1; j < nodes.length; j++) close = Math.min(close, Math.hypot(nodes[i].x - nodes[j].x, nodes[i].y - nodes[j].y));
  if (close < 70) fail(s, `two places only ${close.toFixed(0)} apart`);
  const inner = nodes.filter((n) => Math.abs(n.cx) < R && Math.abs(n.cy) < R);
  const across = new Map();
  for (const [a, b] of w.edges) if (a.cx !== b.cx || a.cy !== b.cy) { const k = [a.cx + "," + a.cy, b.cx + "," + b.cy].sort().join("|"); across.set(k, (across.get(k) || 0) + 1); }
  st.border.push(...across.values());
  st.per.push(...[...w.chunks.values()].map((c) => c.nodes.length));
  st.deg.push(avg(inner.map((n) => n.links.length)));
  st.dead.push(100 * inner.filter((n) => n.links.length === 1).length / inner.length);
  st.longest.push(Math.max(...w.edges.map(([a, b]) => Math.hypot(a.x - b.x, a.y - b.y))));
  const towers = nodes.filter((n) => n.type === "watchtower");
  st.tower1.push(Math.min(...towers.map((n) => d.get(n))));
  st.hold1.push(Math.min(...nodes.filter((n) => n.type === "stronghold").map((n) => d.get(n))));
  for (const n of towers.filter((n) => Math.abs(n.cx) < R - 1 && Math.abs(n.cy) < R - 1)) {
    const e = steps(n, w, () => true);
    st.between.push(Math.min(...towers.filter((m) => m !== n).map((m) => e.get(m))));
    st.clear.push(nodes.filter((m) => Math.hypot(m.x - n.x, m.y - n.y) <= 450).length);
  }
  // play: 300 places, seen places always exist and the way to a target is always found
  const realm = new Realm(new World(s * 7919));
  for (let k = 0; k < 300; k++) {
    const open = [...realm.seen.keys()].filter((n) => realm.open(n));
    if (!open.length) { fail(s, "nothing left to take"); break; }
    realm.take(open[Math.floor(r() * open.length)]);
  }
  for (const n of realm.held) for (const m of n.links) if (!realm.seen.has(m)) fail(s, "a neighbour of held land is unseen");
  for (const t of realm.held) if (t.type === "watchtower") for (const n of realm.world.nodes.values()) if (Math.hypot(n.x - t.x, n.y - t.y) <= realm.radius && !realm.seen.has(n)) fail(s, "a tower missed a place in its circle");
  // a closed-in patch never has an unseen place inside
  const seen = new Set(realm.seen.keys());
  const rings = realm.patches(seen);
  st.patches.push(rings.length);
  for (const ring of rings) for (const n of realm.world.nodes.values()) if (!seen.has(n)) {
    let inside = false;
    for (let i = 0, j = ring.length - 1; i < ring.length; j = i++) if ((ring[i].y > n.y) !== (ring[j].y > n.y) && n.x < ((ring[j].x - ring[i].x) * (n.y - ring[i].y)) / (ring[j].y - ring[i].y) + ring[i].x) inside = !inside;
    if (inside) fail(s, "an unseen place inside a cleared patch");
  }
}
console.log(`${SEEDS} worlds of ${(2 * R + 1) ** 2} chunks, made in random order`);
for (const [k, l] of [["places a chunk", st.per], ["paths a place", st.deg], ["dead ends %", st.dead], ["links a border", st.border], ["longest path", st.longest],
  ["steps to 1st tower", st.tower1], ["steps to 1st stronghold", st.hold1], ["steps tower to tower", st.between], ["places a tower clears", st.clear], ["patches after 300", st.patches], ["ms a chunk", st.ms]]) console.log("  " + k.padEnd(24), range(l));
// every land exists at every distance (it once was all Null's Edge far out)
for (const far of [4000, 15000, 60000, 250000]) {
  const n = {}, N = 8000;
  for (let i = 0; i < N; i++) { const t = (i * 2.399963) % (2 * Math.PI), q = far * (0.8 + 0.4 * ((i * 0.618034) % 1)), l = landAt(1 + (i % 40) * 7919, Math.cos(t) * q, Math.sin(t) * q); n[l] = (n[l] || 0) + 1; }
  const share = ["margin", "road", "marsh", "ash", "edge"].map((l) => [l, Math.round((100 * (n[l] || 0)) / N)]);
  console.log(`  lands ${far} out`.padEnd(26), share.map(([l, v]) => `${l} ${v}%`).join("  "));
  if (share.some(([, v]) => v < 7 || v > 45)) fail("all", `lands are lopsided ${far} out`);
}
console.log(bad ? `FAILED (${bad})` : "ok");
process.exit(bad ? 1 : 0);
