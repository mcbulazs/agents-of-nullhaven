// The endless map's generator (docs/design/guild.md 4.1 and 4.2, a throwaway test). Pure: no DOM.
// The world is made chunk by chunk. Chunks are invisible squares for making and storing land;
// the places in them are scattered at random and joined to their neighbours.
import { mulberry32 } from "./engine.js";

export const W = 800; // a chunk's side
export const DEFAULTS = { density: 1, paths: 0.3, links: 3 };

export const HOUSES = ["smithy", "weapons", "scouts", "infirmary", "tower"];
export const LANDS = {
  margin: { name: "The Green Margin", houses: ["smithy", "weapons"] },
  road: { name: "The Old Roads", houses: ["weapons", "scouts"] },
  marsh: { name: "The Drowned Marsh", houses: ["infirmary", "scouts"] },
  ash: { name: "The Ashlands", houses: ["smithy", "tower"] },
  edge: { name: "Null's Edge", houses: ["tower", "infirmary"] },
};
const TRAITS = ["hide", "relentless", "cruel"];
const NAMES = {
  margin: [["Old", "Green", "Miller's", "Quiet", "Hollow", "Sunken"], ["Mill", "Orchard", "Ford", "Farm", "Copse", "Barrow"]],
  road: [["Broken", "Toll", "King's", "Long", "Beggar's", "Lost"], ["Milestone", "Bridge", "Inn", "Crossing", "Causeway", "Gate"]],
  marsh: [["Drowned", "Weeping", "Black", "Reed", "Leech", "Sinking"], ["Chapel", "Pool", "Hut", "Landing", "Mire", "Isle"]],
  ash: [["Burnt", "Cinder", "Red", "Smoking", "Iron", "Scorched"], ["Forge", "Pit", "Village", "Kiln", "Ridge", "Field"]],
  edge: [["Unmade", "Pale", "Silent", "Last", "Nameless", "Fading"], ["Stair", "Door", "Spire", "Shore", "Hall", "Arch"]],
};

export function hash(...n) {
  let h = 2166136261;
  for (const v of n) {
    h = Math.imul(h ^ (v | 0), 16777619);
    h = Math.imul(h ^ (h >>> 15), 2246822507);
  }
  return (h ^ (h >>> 13)) >>> 0;
}

// smooth noise 0..1 over a lattice of `size`
export function noise(seed, x, y, size) {
  const gx = Math.floor(x / size), gy = Math.floor(y / size);
  const s = (t) => t * t * (3 - 2 * t);
  const fx = s(x / size - gx), fy = s(y / size - gy);
  const v = (i, j) => hash(seed, i, j) / 4294967296;
  return (v(gx, gy) * (1 - fx) + v(gx + 1, gy) * fx) * (1 - fy) + (v(gx, gy + 1) * (1 - fx) + v(gx + 1, gy + 1) * fx) * fy;
}

// Where the null has eaten the ground: no places there. Never near the hall.
export function voidAt(seed, x, y) {
  const r = Math.hypot(x, y);
  return noise(seed + 11, x, y, 520) * 0.7 + noise(seed + 12, x, y, 190) * 0.3 - Math.max(0, 1 - r / 700);
}
export const VOID = 0.69;

export function landAt(seed, x, y) {
  const wx = x + (noise(seed + 21, x, y, 420) - 0.5) * 700, wy = y + (noise(seed + 22, x, y, 420) - 0.5) * 700;
  const r = Math.hypot(wx, wy);
  if (r < 900) return "margin";
  // the null's edge gets more common on the way out, up to about a third of the land
  if (noise(seed + 23, wx, wy, 1900) + Math.min(0.2, r / 45000) > 0.8) return "edge";
  const a = noise(seed + 24, wx, wy, 1500), b = noise(seed + 25, wx, wy, 1500);
  return Math.abs(a - 0.5) > Math.abs(b - 0.5) ? (a > 0.5 ? "marsh" : "road") : b > 0.5 ? "ash" : "margin";
}

const dist = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);
export function crosses(a, b, c, d) {
  if (a === c || a === d || b === c || b === d) return false;
  const o = (p, q, r) => (q.x - p.x) * (r.y - p.y) - (q.y - p.y) * (r.x - p.x);
  return o(a, b, c) * o(a, b, d) < 0 && o(c, d, a) * o(c, d, b) < 0;
}
function fromSegment(p, a, b) {
  const dx = b.x - a.x, dy = b.y - a.y;
  const t = Math.max(0, Math.min(1, ((p.x - a.x) * dx + (p.y - a.y) * dy) / (dx * dx + dy * dy)));
  return Math.hypot(p.x - a.x - t * dx, p.y - a.y - t * dy);
}

export class World {
  constructor(seed, opts = {}) {
    this.seed = seed >>> 0;
    this.opts = { ...DEFAULTS, ...opts };
    this.chunks = new Map();
    this.nodes = new Map();
    this.edges = [];
    // one stronghold is always about a work week away, in a direction of the seed's choosing
    const a = (hash(this.seed, 77) / 4294967296) * Math.PI * 2;
    this.first = { cx: Math.round((Math.cos(a) * 2100) / W), cy: Math.round((Math.sin(a) * 2100) / W) };
    this.hall = this.chunk(0, 0).nodes[0];
  }

  has(cx, cy) { return this.chunks.has(cx + "," + cy); }

  // the chunk, made now if it doesn't exist (the game would store it here and never make it again)
  chunk(cx, cy) {
    const key = cx + "," + cy;
    let c = this.chunks.get(key);
    if (c) return c;
    c = { cx, cy, nodes: [] };
    this.chunks.set(key, c);
    const rng = mulberry32(hash(this.seed, cx, cy, 1));
    const around = [];
    for (let i = -1; i <= 1; i++) for (let j = -1; j <= 1; j++) {
      const n = this.chunks.get(cx + i + "," + (cy + j));
      if (n && n !== c) around.push(...n.nodes);
    }
    this.scatter(c, around, rng);
    this.join(c, rng);
    for (const [i, j] of [[1, 0], [-1, 0], [0, 1], [0, -1]]) {
      const n = this.chunks.get(cx + i + "," + (cy + j));
      if (n) this.border(c, n);
    }
    this.settle(c, around, rng);
    return c;
  }

  // Everything a place links to is known once the four chunks beside its own exist.
  known(node) {
    const { cx, cy } = node;
    this.chunk(cx + 1, cy); this.chunk(cx - 1, cy); this.chunk(cx, cy + 1); this.chunk(cx, cy - 1);
    return node.links;
  }

  scatter(c, around, rng) {
    const x0 = c.cx * W - W / 2, y0 = c.cy * W - W / 2;
    const add = (x, y) => {
      const n = { id: `${c.cx},${c.cy},${c.nodes.length}`, x, y, cx: c.cx, cy: c.cy, links: [], type: "place" };
      c.nodes.push(n);
      this.nodes.set(n.id, n);
    };
    if (c.cx === 0 && c.cy === 0) add(0, 0);
    for (let k = 0; k < 900; k++) {
      const x = x0 + rng() * W, y = y0 + rng() * W;
      // the null's holes stay empty, unless the chunk would have nearly no land
      if (voidAt(this.seed, x, y) > VOID && !(k > 700 && c.nodes.length < 6)) continue;
      // crowded here, thin there
      const thin = Math.min(1, 1.25 * noise(this.seed + 31, x, y, 300));
      const d = (72 + 190 * thin * thin * thin) / this.opts.density;
      if (c.nodes.every((n) => dist(n, { x, y }) > d) && around.every((n) => dist(n, { x, y }) > d)) add(x, y);
    }
  }

  link(a, b) {
    a.links.push(b);
    b.links.push(a);
    this.edges.push([a, b]);
  }

  // Inside a chunk: the shortest net that joins every place, plus some of the other short links.
  // Both come from the Gabriel graph, whose links never cross or brush past a third place.
  join(c, rng) {
    const pairs = [];
    for (let i = 0; i < c.nodes.length; i++) for (let j = i + 1; j < c.nodes.length; j++) {
      const a = c.nodes[i], b = c.nodes[j], d = dist(a, b);
      const mid = { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
      if (c.nodes.every((n) => n === a || n === b || dist(n, mid) >= d / 2)) pairs.push({ a, b, d });
    }
    pairs.sort((p, q) => p.d - q.d);
    const root = new Map(c.nodes.map((n) => [n, n]));
    const find = (n) => { while (root.get(n) !== n) n = root.get(n); return n; };
    const rest = [];
    for (const p of pairs) {
      const a = find(p.a), b = find(p.b);
      if (a === b) { rest.push(p); continue; }
      root.set(a, b);
      this.link(p.a, p.b);
    }
    for (const p of rest) {
      const hall = p.a === this.hall || p.a === c.nodes[0] && c.cx === 0 && c.cy === 0;
      if (hall ? p.a.links.length < 5 : p.d < 260 && rng() < this.opts.paths && p.a.links.length < 4 && p.b.links.length < 4) this.link(p.a, p.b);
    }
  }

  // Across a border: join the nearest places on both sides, a few pairs apart from each other.
  border(c, n) {
    const pairs = [];
    for (const a of c.nodes) for (const b of n.nodes) pairs.push({ a, b, d: dist(a, b) });
    pairs.sort((p, q) => p.d - q.d);
    const near = [...c.nodes, ...n.nodes];
    const lines = [];
    for (const x of near) for (const y of x.links) lines.push([x, y]);
    const made = [];
    const fits = (p, strict) => lines.every(([x, y]) => !crosses(p.a, p.b, x, y)) &&
      (!strict || near.every((q) => q === p.a || q === p.b || fromSegment(q, p.a, p.b) > 26));
    for (const strict of [true, false]) {
      for (const p of pairs) {
        if (made.length >= (strict ? this.opts.links : 1)) break;
        if (made.length && p.d > 240) break;
        const mid = { x: (p.a.x + p.b.x) / 2, y: (p.a.y + p.b.y) / 2 };
        if (made.some((m) => dist(m, mid) < W / 5) || !fits(p, strict)) continue;
        this.link(p.a, p.b);
        lines.push([p.a, p.b]);
        made.push(mid);
      }
    }
  }

  // What stands at each place.
  settle(c, around, rng) {
    const pick = (l) => l[Math.floor(rng() * l.length)];
    const free = () => c.nodes.filter((n) => n.type === "place" && n !== c.nodes[c.cx || c.cy ? -1 : 0]);
    const at = { x: c.cx * W + (rng() - 0.5) * W * 0.4, y: c.cy * W + (rng() - 0.5) * W * 0.4 };
    const apart = (n, type, d) => [...around, ...c.nodes].every((m) => m.type !== type || dist(m, n) > d);
    const tower = free().filter((n) => Math.hypot(n.x, n.y) > 260 && apart(n, "watchtower", 560)).sort((p, q) => dist(p, at) - dist(q, at))[0];
    if (tower) tower.type = "watchtower";
    const far = Math.hypot(c.cx, c.cy) * W;
    if ((c.cx === this.first.cx && c.cy === this.first.cy) || (far > 2600 && rng() < 0.14 && apart(c.nodes[0], "stronghold", 1500))) {
      const n = pick(free());
      if (n) n.type = "stronghold";
    }
    if (rng() < 0.4) { const n = pick(free()); if (n) n.type = "shrine"; }
    for (const n of c.nodes) {
      n.land = landAt(this.seed, n.x, n.y);
      n.name = n.type === "watchtower" ? `${pick(NAMES[n.land][0])} Watch` : n.type === "stronghold" ? `${pick(NAMES[n.land][0])} Stronghold`
        : n.type === "shrine" ? `${pick(NAMES[n.land][0])} Shrine` : `${pick(NAMES[n.land][0])} ${pick(NAMES[n.land][1])}`;
      n.house = rng() < 0.6 ? pick(LANDS[n.land].houses) : pick(HOUSES);
      n.trait = n.type === "stronghold" || rng() < 0.5 ? pick(TRAITS) : null;
      n.danger = 1 + Math.floor(Math.hypot(n.x, n.y) / 260);
    }
    if (!c.cx && !c.cy) Object.assign(c.nodes[0], { type: "hall", name: "Your guild hall", land: "margin", trait: null });
  }
}

// ---------- the player's side: what is held and what is seen ----------

export class Realm {
  constructor(world, radius = 450, sight = 2) {
    this.world = world;
    this.radius = radius; // how far a watchtower sees, as the crow flies
    this.sight = sight; // steps seen ahead of held land
    this.held = new Set([world.hall]);
    this.seen = new Map(); // node → steps from what revealed it
    this.look(world.hall, sight);
  }
  // a watchtower sees everything in a circle, whether a path leads there or not
  survey(tower) {
    const fresh = [], R = this.radius, c = (v) => Math.round(v / W);
    for (let i = c(tower.x - R); i <= c(tower.x + R); i++) for (let j = c(tower.y - R); j <= c(tower.y + R); j++) {
      for (const n of this.world.chunk(i, j).nodes) {
        const d = dist(n, tower);
        if (d > R || this.seen.has(n)) continue;
        this.world.known(n);
        this.seen.set(n, 1);
        fresh.push([n, (4 * d) / R]);
      }
    }
    return fresh;
  }
  // what is seen, worked out again from what is held (the sight or the radius changed)
  again() {
    this.seen.clear();
    for (const n of this.held) this.look(n, this.sight);
    for (const n of this.held) if (n.type === "watchtower") this.survey(n);
  }
  look(from, steps) {
    const fresh = [];
    const done = new Map([[from, 0]]);
    let ring = [from];
    for (let k = 0; ring.length; k++) {
      const next = [];
      for (const n of ring) {
        if (!this.seen.has(n)) fresh.push(n);
        this.seen.set(n, Math.min(k, this.seen.get(n) ?? 99));
        if (k === steps) continue;
        for (const m of this.world.known(n)) if (!done.has(m)) { done.set(m, k + 1); next.push(m); }
      }
      ring = next;
    }
    return fresh.map((n) => [n, done.get(n)]);
  }
  open(n) { return !this.held.has(n) && n.links.some((m) => this.held.has(m)); }
  take(n) {
    if (!this.open(n)) return null;
    this.held.add(n);
    const fresh = this.look(n, this.sight);
    return n.type === "watchtower" ? [...fresh, ...this.survey(n)] : fresh;
  }
  // The patches of land closed in by paths whose places are all in `set` (held, or seen): no fog
  // belongs inside. Paths never cross, so walking along them and always turning the same way
  // goes round one patch.
  patches(set) {
    const out = [], done = new Set();
    for (const a of set) for (const b of a.links) {
      if (!set.has(b) || done.has(a.id + ">" + b.id)) continue;
      const ring = [];
      let p = a, q = b, whole = true;
      do {
        done.add(p.id + ">" + q.id);
        ring.push(p);
        const back = Math.atan2(p.y - q.y, p.x - q.x);
        let next = null, least = Infinity;
        for (const m of q.links) {
          let turn = Math.atan2(m.y - q.y, m.x - q.x) - back;
          while (turn <= 1e-9) turn += Math.PI * 2;
          if (m === p) turn = Math.PI * 2;
          if (turn < least) { least = turn; next = m; }
        }
        if (!set.has(next)) { whole = false; break; }
        p = q; q = next;
      } while (p !== a || q !== b);
      if (!whole) continue;
      const area = ring.reduce((s, n, i) => { const m = ring[(i + 1) % ring.length]; return s + n.x * m.y - m.x * n.y; }, 0);
      if (area < 0) out.push(ring); // the other way round is the outside
    }
    return out;
  }
  // the next place to take on the way to `to`: the server knows the paths under the fog; never through another
  // stronghold, which is only fought when the player says so
  toward(to, limit = 6000) {
    if (this.held.has(to)) return null;
    const from = new Set([to]);
    let ring = [to];
    while (ring.length && from.size < limit) {
      const next = [];
      for (const n of ring) {
        if (n.type === "stronghold" && n !== to) continue;
        const links = this.world.known(n);
        if (this.open(n)) return n;
        for (const m of links) if (!from.has(m)) { from.add(m); next.push(m); }
      }
      ring = next;
    }
    return null;
  }
  nearest() {
    let best = null;
    for (const n of this.seen.keys()) if (n.type !== "stronghold" && this.open(n) && (!best || Math.hypot(n.x, n.y) < Math.hypot(best.x, best.y))) best = n;
    return best;
  }
}
