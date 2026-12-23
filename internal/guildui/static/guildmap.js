// The guild page's map (docs/plans/guild-p1.md G7), from the map test (proto/battle/js/worldmap.js,
// approved 2026-12-22): its look and drawing are kept as they were. What changed: the land comes
// from the server's stored chunks (a chunk depends on the ones made before it, so the page never
// makes its own), what is held and where the guild goes come from the server, and a button
// on a clicked place's card asks the server to send the guild there. Drawn in its box, not the whole window.
import { TREES } from "./trees.js";
import { isNew } from "./hints.js";
import { Realm, W, LANDS, VOID, voidAt, landAt, noise, hash } from "./worldgen.js";

const $ = (id) => document.getElementById(id);
const cv = $("map"), screen = cv.getContext("2d");
let g = screen; // what is being drawn on: the screen, or one chunk's picture
const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
const TRAIT = { hide: "Thick hide: strikes do little until a weak spot is found", relentless: "Relentless: hits more often", cruel: "Cruel: being knocked down hurts more" };
const COLOUR = { smithy: "#e0813c", weapons: "#c9cdd6", scouts: "#8fc46a", infirmary: "#e2696a", tower: "#9a8df0" };
// how a place looks for this guild, in the server's words (guild/odds.go)
const ODDS = { safe: ["#8fc46a", "Safe: your guild wins here at least four times in five."], even: ["#ffe3a0", "Even: it can go either way."], risky: ["#e8903c", "Risky: your guild mostly loses here."], hopeless: ["#c8402e", "Hopeless as your guild is now."] };
const STEP = 200; // ms per step when a tower clears the fog
const RADIUS = 450, SIGHT = 2; // before the server says what the guild sees (guild.State.Sees)

let patched = null; // the closed-in patches, worked out again after each change
let world = null, realm = null, target = null, fight = null, hover = null, pinned = null, onPick = () => {};
let grown = {}, fresh = false; // how far each building has grown; a new player, who gets words explained
let odds = new Map(), gates = {}, recent = []; // place id → a word; strongholds with rules; the places decided last
const born = new Map(); // place id → when it came out of the fog
const won = new Map(); // place id → when it was taken
const cam = { x: 0, y: 0, z: 1 };
let vw = 0, vh = 0, dpr = 1, dirty = true, busyUntil = 0;

const sprites = {};
for (const k of ["tree", "ruin", "grass", "fence", "shrine", "campfire"]) {
  sprites[k] = new Image();
  sprites[k].onload = () => { inks.clear(); pixels = 0; dirty = true; };
  sprites[k].src = new URL(`./art/lane/${k}.png`, import.meta.url).href;
}

// The server's stored land. A chunk it never made stays empty here (has() is false).
class StoredWorld {
  constructor(seed, chunks) {
    this.seed = seed >>> 0;
    this.chunks = new Map();
    this.nodes = new Map();
    this.empty = new Map();
    for (const c of chunks) {
      const nodes = c.places.map((p) => ({ ...p, trait: p.trait || null, links: p.links || [] }));
      for (const n of nodes) this.nodes.set(n.id, n);
      this.chunks.set(c.cx + "," + c.cy, { cx: c.cx, cy: c.cy, nodes });
    }
    for (const n of this.nodes.values()) n.links = n.links.map((id) => this.nodes.get(id)).filter(Boolean);
    this.hall = this.nodes.get("0,0,0");
  }
  has(cx, cy) { return this.chunks.has(cx + "," + cy); }
  chunk(cx, cy) {
    const key = cx + "," + cy;
    const c = this.chunks.get(key);
    if (c) return c;
    if (!this.empty.has(key)) this.empty.set(key, { cx, cy, nodes: [] });
    return this.empty.get(key);
  }
  known(n) { return n.links; }
}

// Maps keyed by place: the drawing code asks with nodes, the state is kept by id.
const ids = (m) => ({ get: (n) => m.get(n.id), has: (n) => m.has(n.id) });
const bornOf = ids(born), wonOf = ids(won);

/** Shows the server's view of the guild: its land, what is held, where it goes. */
export function show(view, pick) {
  if (pick) onPick = pick;
  const st = view.state, now = performance.now(), first = !world;
  world = new StoredWorld(st.seed, view.chunks);
  if (!world.hall) return;
  realm = new Realm(world, view.radius || RADIUS, view.sight || SIGHT);
  for (const id of st.held || []) { const n = world.nodes.get(id); if (n) realm.take(n); }
  let last = 0;
  for (const n of realm.held) if (!won.has(n.id)) won.set(n.id, first || still ? 0 : now);
  for (const [n, k] of realm.seen) if (!born.has(n.id)) { born.set(n.id, first || still ? 0 : now + k * STEP); last = Math.max(last, k); }
  busyUntil = Math.max(busyUntil, now + last * STEP + 900);
  target = st.target ? world.nodes.get(st.target) || null : null;
  fight = st.place ? world.nodes.get(st.place.id) || null : null;
  if (hover) hover = world.nodes.get(hover.id) || null;
  if (pinned) pinned = world.nodes.get(pinned.id) || null;
  odds = new Map(view.places.map((p) => [p.id, p.odds])); gates = view.gates || {}; recent = st.recent || []; grown = st.growth || {}; fresh = isNew(view);
  patched = null; inks.clear(); scenery.clear(); pixels = 0; dirty = true;
  if (first) centre(fight || world.hall, 0.9);
  card(pinned || hover);
}

/** Moves the view to a place. */
export function centre(n, z) {
  if (!n) return;
  if (typeof n === "string") n = world?.nodes.get(n);
  if (!n) return;
  cam.x = n.x; cam.y = n.y;
  if (z) cam.z = z;
  dirty = true;
}
export const hall = () => world?.hall;
export const fighting = () => fight;
export const going = () => target;

// ---------- the ground: one small pixel painting per chunk ----------

const PALETTE = {
  margin: [[58, 82, 44], [70, 97, 50], [84, 111, 57]], road: [[96, 82, 54], [112, 96, 62], [127, 110, 73]],
  marsh: [[38, 66, 62], [47, 79, 70], [60, 93, 78]], ash: [[72, 58, 56], [88, 68, 62], [106, 79, 68]], edge: [[62, 58, 84], [76, 70, 102], [92, 85, 120]],
};
// Zoomed out, the ground is painted coarser (so it's quick), and trees and emblems are left out.
const tiles = new Map(), scenery = new Map();
const FAR = 0.42; // below this zoom: no scenery, places are plain dots
const grain0 = () => (cam.z < 0.24 ? 32 : cam.z < 0.6 ? 16 : 8);
let until = 0; // painting new ground stops here for this frame
function tile(cx, cy) {
  const PX = grain0(), at = cx + "," + cy, key = at + "," + PX;
  if (tiles.has(key)) return tiles.get(key);
  if (performance.now() > until) {
    dirty = true; // the rest comes in the next frames; until then another size will do
    return tiles.get(at + ",8") || tiles.get(at + ",16") || tiles.get(at + ",32") || null;
  }
  const size = W / PX, c = new OffscreenCanvas(size, size), q = c.getContext("2d"), img = q.createImageData(size, size);
  for (let j = 0; j < size; j++) for (let i = 0; i < size; i++) {
    const x = (cx - 0.5) * W + i * PX, y = (cy - 0.5) * W + j * PX;
    const gi = Math.round(x / PX), gj = Math.round(y / PX);
    const grain = hash(world.seed, gi, gj) / 4294967296;
    // lands meet in a ragged, dithered edge
    const land = landAt(world.seed, x + (grain - 0.5) * 60, y + (hash(3, gi, gj) / 4294967296 - 0.5) * 60);
    const v = noise(world.seed + 41, x, y, 150) * 0.65 + noise(world.seed + 42, x, y, 46) * 0.35 + (grain - 0.5) * 0.16;
    let [r, b2, b] = PALETTE[land][v < 0.42 ? 0 : v < 0.6 ? 1 : 2];
    const hole = voidAt(world.seed, x, y) - VOID;
    if (hole > 0.009) { const s = grain > 0.985 ? 70 : 0; [r, b2, b] = [10 + s, 9 + s, 20 + s * 1.4]; }
    else if (hole > 0) [r, b2, b] = [92, 150, 176];
    else if (hole > -0.035 && grain > 0.45) [r, b2, b] = [r * 0.55, b2 * 0.55, b * 0.7];
    img.data.set([r, b2, b, 255], (j * size + i) * 4);
  }
  q.putImageData(img, 0, 0);
  tiles.set(key, c);
  if (tiles.size > 700) tiles.delete(tiles.keys().next().value);
  return c;
}
const LOOKS = { margin: ["tree", "tree", "grass", "grass"], road: ["fence", "grass", "ruin"], marsh: ["grass", "grass", "tree"], ash: ["ruin", "fence"], edge: ["ruin"] };
function props(cx, cy) {
  const key = cx + "," + cy;
  if (scenery.has(key)) return scenery.get(key);
  const out = [], near = [];
  for (let i = -1; i <= 1; i++) for (let j = -1; j <= 1; j++) if (world.has(cx + i, cy + j)) near.push(...world.chunk(cx + i, cy + j).nodes);
  const lines = [], done = new Set(near);
  for (const n of near) for (const m of n.links) if (n.id < m.id || !done.has(m)) lines.push([n, m]);
  for (let k = 0; k < 70; k++) {
    const h = (s) => hash(world.seed, cx, cy, k, s) / 4294967296;
    const x = (cx - 0.5 + h(1)) * W, y = (cy - 0.5 + h(2)) * W;
    if (voidAt(world.seed, x, y) > VOID - 0.05 || near.some((n) => Math.hypot(n.x - x, n.y + 18 - y) < 58)) continue;
    let clear = true;
    for (const [n, m] of lines) {
      if (x < Math.min(n.x, m.x) - 24 || x > Math.max(n.x, m.x) + 24 || y < Math.min(n.y, m.y) - 24 || y > Math.max(n.y, m.y) + 24) continue;
      const t = Math.max(0, Math.min(1, ((x - n.x) * (m.x - n.x) + (y - n.y) * (m.y - n.y)) / ((m.x - n.x) ** 2 + (m.y - n.y) ** 2)));
      if (Math.hypot(x - n.x - t * (m.x - n.x), y - n.y - t * (m.y - n.y)) < 24) clear = false;
    }
    if (!clear) continue;
    const list = LOOKS[landAt(world.seed, x, y)];
    out.push({ x, y, s: list[Math.floor(h(3) * list.length)], z: 0.42 + h(4) * 0.22 });
  }
  out.sort((a, b) => a.y - b.y);
  scenery.set(key, out);
  return out;
}

// ---------- drawing ----------

const clouds = (() => {
  const c = document.createElement("canvas"); c.width = c.height = 128;
  const q = c.getContext("2d"), img = q.createImageData(128, 128);
  const wrap = (x, y, s) => { const u = x / 128, v = y / 128, n = (a, b) => noise(5, a, b, s);
    return (n(x, y) * (1 - u) + n(x - 128, y) * u) * (1 - v) + (n(x, y - 128) * (1 - u) + n(x - 128, y - 128) * u) * v; };
  for (let j = 0; j < 128; j++) for (let i = 0; i < 128; i++) {
    const v = Math.floor((wrap(i, j, 40) * 0.6 + wrap(i, j, 17) * 0.4) * 7) / 7;
    img.data.set([16 + v * 26, 15 + v * 24, 27 + v * 38, 255], (j * 128 + i) * 4);
  }
  q.putImageData(img, 0, 0);
  return c;
})();

const sx = (x) => (x - cam.x) * cam.z + vw / 2, sy = (y) => (y - cam.y) * cam.z + vh / 2;
const wx = (x) => (x - vw / 2) / cam.z + cam.x, wy = (y) => (y - vh / 2) / cam.z + cam.y;
const ease = (t) => 1 - (1 - Math.max(0, Math.min(1, t))) ** 3;

function bend(a, b) { // a road is never quite straight; the same both ways
  const [p, q] = a.id < b.id ? [a, b] : [b, a];
  const k = (hash(p.x | 0, p.y | 0, q.x | 0, q.y | 0) / 4294967296 - 0.5) * 0.18;
  return [(p.x + q.x) / 2 - (q.y - p.y) * k, (p.y + q.y) / 2 + (q.x - p.x) * k];
}
function road(a, b, colour, width, dash) {
  const [mx, my] = bend(a, b);
  g.beginPath(); g.moveTo(a.x, a.y); g.quadraticCurveTo(mx, my, b.x, b.y);
  g.strokeStyle = colour; g.lineWidth = width; g.setLineDash(dash || []); g.stroke();
}

// zoomed out: all roads of a kind in one stroke, and places as dots in their house's colour
function farRoads(lines) {
  const kinds = [["#1c120a", 15, () => true], ["#8f7a5c", 7, (a, b) => !(realm.held.has(a) && realm.held.has(b))], ["#f0bd58", 9, (a, b) => realm.held.has(a) && realm.held.has(b)]];
  g.setLineDash([]);
  for (const [colour, width, is] of kinds) {
    g.beginPath();
    for (const [a, b] of lines) if (is(a, b)) { const [mx, my] = bend(a, b); g.moveTo(a.x, a.y); g.quadraticCurveTo(mx, my, b.x, b.y); }
    g.strokeStyle = colour; g.lineWidth = width; g.stroke();
  }
}
function farPlaces(nodes, shown, grow) {
  const groups = new Map();
  for (const n of nodes) {
    if (n.type !== "place" && shown(n)) continue;
    const c = realm.held.has(n) ? "#f0bd58" : shown(n) ? COLOUR[n.house] : "#3a3344";
    if (!groups.has(c)) groups.set(c, []);
    groups.get(c).push(n);
  }
  for (const [c, list] of groups) {
    g.beginPath();
    for (const n of list) { const r = 15 * grow; g.moveTo(n.x + r, n.y); g.arc(n.x, n.y, r, 0, 7); }
    g.fillStyle = c; g.fill(); g.strokeStyle = "#1c120a"; g.lineWidth = 5; g.stroke();
  }
  for (const n of nodes) if (n.type !== "place" && shown(n)) place(n, true, grow); // landmarks keep their picture
}

// Zoomed out, each chunk's roads and dots are one small picture, like the tiles of an online map:
// painted once, then only moved; painted again when a place in or beside it is taken or seen.
const inks = new Map(), stamps = new Map();
function touched(list) {
  for (const n of list) for (let i = -1; i <= 1; i++) for (let j = -1; j <= 1; j++) {
    const k = n.cx + i + "," + (n.cy + j);
    stamps.set(k, (stamps.get(k) || 0) + 1);
  }
}
// The sizes a chunk is painted in, by zoom; closer than the last one everything is drawn live.
// Far ones hold roads and dots; near ones have two pictures: roads and scenery (under the dusk),
// and the places (over it).
const SIZES = [{ z: 0.24, grow: 1.7 }, { z: FAR, grow: 1.35 }, { z: 0.6, grow: 1.1, near: true }, { z: 0.85, grow: 1, near: true }];
const sizeNow = () => SIZES.findIndex((q) => cam.z < q.z);
let movedAt = 0, later = false, last = ""; // when the view last moved; land left to prepare once it rests
let pixels = 0; // in all kept pictures; 60 million is 240 MB
function ink(cx, cy, lift, layer = "over") {
  const at = cx + "," + cy, level = sizeNow(), stamp = stamps.get(at) || 0;
  const name = (l) => at + "," + l + (lift ? "l" : "") + (SIZES[l].near ? layer : "");
  const key = name(level), old = inks.get(key);
  if (old && old.stamp === stamp) return old.c;
  if (performance.now() > until) {
    dirty = true; // later; until then the old one, or another size
    if (old) return old.c;
    const others = SIZES.map((q, l) => l).sort((a, b) => Math.abs(a - level) - Math.abs(b - level));
    for (const l of others) if (layer === "over" || SIZES[l].near) { const o = inks.get(name(l)); if (o) return o.c; }
    return null;
  }
  const S = SIZES[level], size = Math.round(W * S.z * dpr), c = old ? old.c : document.createElement("canvas");
  if (!old) pixels += size * size;
  c.width = c.height = size;
  const near = [], x0 = (cx - 0.5) * W, y0 = (cy - 0.5) * W;
  const hits = (ax, ay, bx, by, m) => Math.max(ax, bx) > x0 - m && Math.min(ax, bx) < x0 + W + m && Math.max(ay, by) > y0 - m && Math.min(ay, by) < y0 + W + m;
  for (let i = -1; i <= 1; i++) for (let j = -1; j <= 1; j++) near.push(...world.chunk(cx + i, cy + j).nodes);
  const shown = (n) => lift || realm.seen.has(n), lines = [], here = new Set(near);
  if (!S.near || layer === "under") for (const n of near) for (const m of n.links) if ((n.id < m.id || !here.has(m)) && hits(n.x, n.y, m.x, m.y, 60)) lines.push([n, m]);
  const mine = near.filter((n) => hits(n.x, n.y, n.x, n.y, 75));
  g = c.getContext("2d");
  const k = size / W;
  g.setTransform(k, 0, 0, k, -x0 * k, -y0 * k);
  if (!S.near) {
    farRoads(lines);
    farPlaces(mine, shown, S.grow);
  } else if (layer === "under") {
    roads(lines);
    const all = [];
    for (let i = -1; i <= 1; i++) for (let j = -1; j <= 1; j++) all.push(...props(cx + i, cy + j).filter((p) => hits(p.x, p.y, p.x, p.y, 70)));
    g.imageSmoothingEnabled = false;
    trees(all.sort((a, b) => a.y - b.y));
  } else for (const n of mine) place(n, shown(n), S.grow);
  g = screen;
  inks.delete(key); // the newest last, so the oldest go first
  inks.set(key, { c, stamp });
  for (const [k2, o] of inks) { if (pixels < 60e6 || k2 === key) break; inks.delete(k2); pixels -= o.c.width ** 2; }
  return c;
}
function roads(lines) {
  g.lineCap = "round";
  for (const [a, b] of lines) road(a, b, "#1c120acc", 13);
  for (const [a, b] of lines) {
    const both = realm.held.has(a) && realm.held.has(b), one = realm.held.has(a) || realm.held.has(b);
    if (both) { road(a, b, "#d9a441", 7); road(a, b, "#ffe3a0", 2.5); }
    else if (one) road(a, b, "#d8c19c", 5, [3, 12]);
    else road(a, b, "#8f7a5c", 4);
  }
  g.setLineDash([]);
}
function trees(list) {
  for (const p of list) {
    const im = sprites[p.s];
    if (im.complete && im.width) g.drawImage(im, p.x - (im.width * p.z) / 2, p.y - im.height * p.z, im.width * p.z, im.height * p.z);
  }
}

function draw(now) {
  until = performance.now() + 9;
  const view = cam.x + "," + cam.y + "," + cam.z;
  if (view !== last) { last = view; movedAt = now; }
  const far = cam.z < FAR, painted = sizeNow() >= 0;
  const lift = false;
  const x0 = wx(0) - 120, x1 = wx(vw) + 120, y0 = wy(0) - 120, y1 = wy(vh) + 120;
  const inView = (n) => n.x > x0 && n.x < x1 && n.y > y0 && n.y < y1;
  const c0 = Math.round(x0 / W), c1 = Math.round(x1 / W), d0 = Math.round(y0 / W), d1 = Math.round(y1 / W);
  // land in view is only made close to what is seen (or when the fog is lifted)
  const shown = (n) => lift || (realm.seen.has(n) && now >= (bornOf.get(n) ?? 0));
  if (!patched) {
    const near = new Set(), mine = new Set([...realm.seen.keys()].map((n) => n.cx + "," + n.cy));
    for (const k of mine) { const [x, y] = k.split(",").map(Number); for (let i = -2; i <= 2; i++) for (let j = -2; j <= 2; j++) near.add(x + i + "," + (y + j)); }
    // the chunks whose ground shows somewhere: around seen places, along seen paths, in towers' circles
    const ground = new Set(), c = (v) => Math.round(v / W);
    const box = (x, y, r) => { for (let i = c(x - r); i <= c(x + r); i++) for (let j = c(y - r); j <= c(y + r); j++) ground.add(i + "," + j); };
    for (const n of realm.seen.keys()) {
      box(n.x, n.y, 200);
      for (const m of n.links) if (realm.seen.has(m)) for (const t of [0.25, 0.5, 0.75]) box(n.x + (m.x - n.x) * t, n.y + (m.y - n.y) * t, 170);
    }
    for (const n of realm.held) if (n.type === "watchtower") box(n.x, n.y, realm.radius * 1.15);
    for (const k of ground) near.add(k);
    patched = { near, ground,  held: realm.patches(realm.held), seen: realm.patches(new Set(realm.seen.keys())) };
  }
  const { near, ground } = patched;

  g.setTransform(dpr, 0, 0, dpr, 0, 0);
  g.fillStyle = "#0e0d18"; g.fillRect(0, 0, vw, vh);
  g.setTransform(dpr * cam.z, 0, 0, dpr * cam.z, dpr * (vw / 2 - cam.x * cam.z), dpr * (vh / 2 - cam.y * cam.z));
  g.imageSmoothingEnabled = false;
  const nodes = [], drawn = [], chunksIn = [];
  for (let cx = c0; cx <= c1; cx++) for (let cy = d0; cy <= d1; cy++) {
    if (!lift && !near.has(cx + "," + cy)) continue;
    // far out a lot of land comes into view at once: make it over a few frames
    if (!world.has(cx, cy)) { // land the server hasn't made has no places, but its ground can show at the fog's rim
      const t = ground.has(cx + "," + cy) && tile(cx, cy);
      if (t) g.drawImage(t, (cx - 0.5) * W, (cy - 0.5) * W, W + 1, W + 1);
      continue;
    }
    const c = world.chunk(cx, cy);
    chunksIn.push([cx, cy]);
    if (painted) { nodes.push(...(c.marks ??= c.nodes.filter((n) => n.type === "watchtower" || n.type === "stronghold"))); }
    else nodes.push(...c.nodes);
    if (!lift && !ground.has(cx + "," + cy)) continue; // nobody can see this land
    const t = tile(cx, cy);
    if (!t) continue;
    g.drawImage(t, (cx - 0.5) * W, (cy - 0.5) * W, W + 1, W + 1);
    if (!painted) drawn.push(...props(cx, cy).filter((p) => p.x > x0 && p.x < x1 && p.y > y0 && p.y < y1));
  }
  const lay = (layer) => {
    g.imageSmoothingEnabled = true;
    for (const [cx, cy] of chunksIn) { const c = ink(cx, cy, lift, layer); if (c) g.drawImage(c, (cx - 0.5) * W, (cy - 0.5) * W, W, W); }
  };
  if (!painted) {
    const lines = [], here = new Set(nodes);
    for (const n of nodes) for (const m of n.links) if (n.id < m.id || !here.has(m)) lines.push([n, m]);
    roads(lines);
    trees(drawn);
  } else if (!far) lay("under");
  // everything is always there; the dusk lies on the ground, the fog over all of it
  const toWorld = () => { g.setTransform(dpr * cam.z, 0, 0, dpr * cam.z, dpr * (vw / 2 - cam.x * cam.z), dpr * (vh / 2 - cam.y * cam.z)); g.setLineDash([]); };
  if (!lift) veil(duskVeil, now, dusk);
  toWorld();
  if (painted) {
    lay("over");
    if (hover && shown(hover)) place(hover, true);
    // time left: paint the land just outside the view, so dragging finds it ready
    if (now - movedAt < 250) later = true;
    else if (!dirty) for (let cx = c0 - 1; cx <= c1 + 1; cx++) for (let cy = d0 - 1; cy <= d1 + 1; cy++) {
      if ((cx >= c0 && cx <= c1 && cy >= d0 && cy <= d1) || !(lift || near.has(cx + "," + cy)) || performance.now() > until) continue;
      if (!world.has(cx, cy)) continue;
      if (lift || ground.has(cx + "," + cy)) tile(cx, cy);
      if (!far) ink(cx, cy, lift, "under");
      ink(cx, cy, lift);
    }
  } else for (const n of nodes) if (inView(n)) place(n, shown(n));
  if (!lift) veil(fogVeil, now, drawFog);
  g.setTransform(dpr * cam.z, 0, 0, dpr * cam.z, dpr * (vw / 2 - cam.x * cam.z), dpr * (vh / 2 - cam.y * cam.z));
  route(shown);
  // landmarks in the fog: a shape, nothing more
  for (const n of nodes) if (!shown(n) && (n.type === "watchtower" || n.type === "stronghold") && inView(n)) shadow(n);
  fightMark(now);
}

// Dusk and fog are soft, so each is painted once, coarse and somewhat larger than the screen, and
// then only moved and scaled; it's painted again when the view leaves it or a place comes out.
const coarse = () => (cam.z < FAR ? 6 : 3); // screen pixels per veil pixel
const makeVeil = () => { const c = document.createElement("canvas"); return { c, q: c.getContext("2d"), s: 0, x: 0, y: 0, of: null }; };
const duskVeil = makeVeil(), fogVeil = makeVeil();
let v, fg; // the veil being painted
function veil(which, now, paint) {
  const s = cam.z / coarse(), w = vw / cam.z, h = vh / cam.z, x = cam.x - w / 2, y = cam.y - h / 2;
  const moving = now < busyUntil;
  const good = which.of === patched && !which.moving && which.s > s * 0.55 && which.s < s * 5 &&
    x >= which.x && y >= which.y && x + w <= which.x + which.c.width / which.s && y + h <= which.y + which.c.height / which.s;
  if (!good) {
    const extra = moving ? 0 : cam.z < FAR ? 0.7 : 0.35; // while the fog is clearing it is painted every frame anyway
    v = which; fg = v.q;
    Object.assign(v, { s, x: x - w * extra, y: y - h * extra, of: patched, moving });
    const cw = Math.ceil(w * (1 + 2 * extra) * s) + 1, ch = Math.ceil(h * (1 + 2 * extra) * s) + 1;
    if (v.c.width !== cw || v.c.height !== ch) { v.c.width = cw; v.c.height = ch; }
    paint(now);
  }
  g.imageSmoothingEnabled = true;
  g.drawImage(which.c, which.x, which.y, which.c.width / which.s, which.c.height / which.s);
}
const puff = (() => {
  const c = document.createElement("canvas"); c.width = c.height = 128;
  const q = c.getContext("2d"), d = q.createRadialGradient(64, 64, 29, 64, 64, 64);
  d.addColorStop(0, "#000"); d.addColorStop(1, "#0000");
  q.fillStyle = d; q.fillRect(0, 0, 128, 128);
  return c;
})();
function punch(x, y, r) {
  const X = (x - v.x) * v.s, Y = (y - v.y) * v.s, R = r * v.s;
  if (R > 0.5 && X > -R && Y > -R && X < v.c.width + R && Y < v.c.height + R) fg.drawImage(puff, X - R, Y - R, 2 * R, 2 * R);
}
function punchAlong(n, m, r) {
  const steps = Math.ceil(Math.hypot(n.x - m.x, n.y - m.y) / (cam.z < FAR ? 120 : 80));
  for (let k = 1; k < steps; k++) punch(n.x + ((m.x - n.x) * k) / steps, n.y + ((m.y - n.y) * k) / steps, r);
}
// a closed-in patch clears as a whole, once its last place has come out
function clearPatch(ring, at, now) {
  fg.globalAlpha = ease((now - Math.max(...ring.map((n) => at.get(n) ?? 0))) / 900);
  if (!fg.globalAlpha) return;
  fg.beginPath();
  for (const n of ring) fg.lineTo((n.x - v.x) * v.s, (n.y - v.y) * v.s);
  fg.closePath(); fg.fillStyle = "#000"; fg.fill();
  fg.globalAlpha = 1;
}
function layer(fill) {
  fg.globalCompositeOperation = "source-over"; fg.globalAlpha = 1;
  fg.clearRect(0, 0, v.c.width, v.c.height);
  fg.fillStyle = fill; fg.fillRect(0, 0, v.c.width, v.c.height);
  fg.globalCompositeOperation = "destination-out";
}
// seen but not held: dusk
function dusk(now) {
  layer("rgba(14,12,30,.56)");
  for (const n of realm.held) {
    const r = 190 * ease((now - wonOf.get(n)) / 700);
    punch(n.x, n.y, r);
    for (const m of n.links) if (n.id < m.id && realm.held.has(m)) punchAlong(n, m, r * 0.8);
  }
  for (const ring of patched.held) clearPatch(ring, wonOf, now);
}
// never seen: the fog
function drawFog(now) {
  const pat = fg.createPattern(clouds, "repeat"), k = 6 * v.s;
  pat.setTransform(new DOMMatrix([k, 0, 0, k, -v.x * v.s, -v.y * v.s]));
  layer(pat);
  const out = (n) => realm.seen.has(n) && now >= (bornOf.get(n) ?? 0);
  for (const n of realm.seen.keys()) if (out(n)) {
    const r = 175 * ease((now - bornOf.get(n)) / 900);
    punch(n.x, n.y, r);
    for (const m of n.links) if (out(m) && (n.id < m.id || r < 140)) punchAlong(n, m, Math.min(r, 140));
  }
  for (const n of realm.held) if (n.type === "watchtower") {
    // the circle opens outward from the tower, with a soft rim
    const r = realm.radius * ease((now - wonOf.get(n)) / (5 * STEP)), X = (n.x - v.x) * v.s, Y = (n.y - v.y) * v.s, R = r * 1.15 * v.s;
    if (R < 1 || X < -R || Y < -R || X > v.c.width + R || Y > v.c.height + R) continue;
    const d = fg.createRadialGradient(X, Y, R * 0.86, X, Y, R);
    d.addColorStop(0, "#000"); d.addColorStop(1, "#0000");
    fg.fillStyle = d; fg.beginPath(); fg.arc(X, Y, R, 0, 7); fg.fill();
  }
  for (const ring of patched.seen) clearPatch(ring, bornOf, now);
}

function route(shown) {
  if (!target) return;
  g.lineWidth = 3 / cam.z; g.strokeStyle = "#ffd98a"; g.setLineDash([8 / cam.z, 7 / cam.z]);
  const r = (shown(target) ? 34 : 44) + 6;
  g.beginPath(); g.arc(target.x, target.y, r, 0, 7); g.stroke(); g.setLineDash([]);
}

function shadow(n) {
  g.save(); g.translate(n.x, n.y); g.scale(n.type === "stronghold" ? 2.3 : 1.5, n.type === "stronghold" ? 2.3 : 1.5);
  if (cam.z < 0.5) g.scale(0.5 / cam.z, 0.5 / cam.z);
  g.globalAlpha = hover === n ? 0.95 : 0.6;
  shape(n.type, "#6c6794", "#0d0c16");
  g.restore();
}

const SIZE = { hall: 34, stronghold: 32, watchtower: 25, shrine: 22, place: 19 };
function place(n, known, grow) {
  const held = realm.held.has(n), open = known && realm.open(n);
  const r = SIZE[n.type] * (hover === n && g === screen ? 1.12 : 1);
  g.save(); g.translate(n.x, n.y);
  grow ??= Math.min(1.7, Math.max(1, 0.55 / cam.z));
  g.scale(grow, grow);
  g.fillStyle = "#0008"; g.beginPath(); g.ellipse(0, r * 0.75, r * 1.05, r * 0.55, 0, 0, 7); g.fill();
  if (open) { g.strokeStyle = (ODDS[odds.get(n.id)] || ODDS.even)[0]; g.lineWidth = 3; g.globalAlpha = 0.9; g.beginPath(); g.arc(0, 0, r + 6, 0, 7); g.stroke(); g.globalAlpha = 1; }
  g.beginPath(); g.arc(0, 0, r, 0, 7);
  g.fillStyle = held ? "#c08a33" : open ? "#3b2a1c" : "#2a2230"; g.fill();
  g.lineWidth = 3; g.strokeStyle = held ? "#ffe3a0" : open ? "#d9a441" : "#75654f"; g.stroke();
  g.beginPath(); g.arc(0, 0, r - 4, 0, 7); g.lineWidth = 1; g.strokeStyle = "#0006"; g.stroke();
  const s = r / 17; g.scale(s, s);
  // at the rim of the fog you can tell that something stands there, not what
  if (known) shape(n.type === "place" ? n.house : n.type, held ? "#2b1607" : n.type === "place" ? COLOUR[n.house] : "#f2c66d", held ? "#c08a33" : "#1c1210");
  g.restore();
  // an enemy with a trait wears a red mark
  if (n.trait && !held && known) { g.fillStyle = "#c33a2c"; g.strokeStyle = "#1a0705"; g.lineWidth = 2; g.beginPath(); g.moveTo(n.x + r * 0.72, n.y - r - 4); g.lineTo(n.x + r * 0.72 + 7, n.y - r + 3); g.lineTo(n.x + r * 0.72, n.y - r + 10); g.lineTo(n.x + r * 0.72 - 7, n.y - r + 3); g.closePath(); g.fill(); g.stroke(); }
}

// small emblems, drawn in a box of about ±10
const P = {
  smithy: "M-9-5H9V-2C5-2 4 0 4 2L7 7H-7L-4 2C-4-1-7-1-9-5Z",
  weapons: "M-1.6-10L0-12 1.6-10V2H5V4.6H1.6V10H-1.6V4.6H-5V2H-1.6Z",
  scouts: "M-11 0C-6-7 6-7 11 0C6 7-6 7-11 0ZM0-3.6A3.6 3.6 0 1 0 .01-3.6Z",
  infirmary: "M-3-9H3V-3H9V3H3V9H-3V3H-9V-3H-3Z",
  tower: "M0-11L2.6-3.2 10-3 4.2 1.8 6.2 9 0 4.8-6.2 9-4.2 1.8-10-3-2.6-3.2Z",
  watchtower: "M-7-11H-4V-8H-1.5V-11H1.5V-8H4V-11H7V-4H5L6.5 11H-6.5L-5-4H-7ZM-1.6 0H1.6V4H-1.6Z",
  stronghold: "M-12-8H-9V-5H-7V-8H-4V-3H-2.5V-11L0-13 2.5-11V-3H4V-8H7V-5H9V-8H12V10H3V5A3 3 0 0 0-3 5V10H-12Z",
  shrine: "M0-12L3-7H1.5V-3H8V0H6V7H9V10H-9V7H-6V0H-8V-3H-1.5V-7H-3ZM-2.5 1H2.5V7H-2.5Z",
  hall: "M0-12L12-3H9V10H3V3H-3V10H-9V-3H-12Z",
};
for (const k in P) P[k] = new Path2D(P[k]);
function shape(k, fill, ink) { g.lineJoin = "round"; g.lineWidth = 2.4; g.strokeStyle = ink; g.stroke(P[k]); g.fillStyle = fill; g.fill(P[k], "evenodd"); }


// the open place: where the adventurers are fighting
function fightMark(now) {
  if (!fight) return;
  const pulse = still ? 0.5 : 0.5 + 0.5 * Math.sin(now / 300);
  g.lineWidth = 4 / cam.z; g.strokeStyle = `rgba(236, 246, 255, ${0.55 + 0.4 * pulse})`; g.setLineDash([]);
  const grow = Math.min(1.7, Math.max(1, 0.55 / cam.z));
  g.beginPath(); g.arc(fight.x, fight.y, (SIZE[fight.type] + 12) * grow + 4 * pulse / cam.z, 0, 7); g.stroke();
  if (!still) busyUntil = Math.max(busyUntil, now + 100);
}

// ---------- the card ----------

function card(n) {
  const c = $("card");
  c.replaceChildren();
  c.hidden = !n;
  if (!n) return;
  const line = (text, tag = "div", cls = "") => { const e = document.createElement(tag); e.textContent = text; e.className = cls; c.append(e); return e; };
  c.classList.toggle("pinned", n === pinned);
  if (gates[n.id]) return gateCard(n, gates[n.id], line);
  if (!realm.seen.has(n)) {
    line(n.type === "stronghold" ? "Something huge in the fog" : "A tall shape in the fog", "b");
    line("Take the places around it to see what it is.");
    if (n === pinned) buttons(n);
    return;
  }
  line(n.name, "b");
  if (n.type === "hall") { line("Everything starts here."); if (n === pinned) buttons(n); return; }
  line(`${LANDS[n.land].name} · danger ${n.danger}`);
  if (n.type === "watchtower") line("Taking it clears the fog in a wide circle around it.");
  if (n.type === "stronghold") line("A stronghold: a castle with a gatekeeper. Your adventurers storm it only when you send them.");
  if (realm.held.has(n)) { line("Yours.", "div", "do"); if (n === pinned) buttons(n); return; }
  if (fresh) line("Danger is how strong its enemy is. It grows with the distance from your hall, and so does the XP.", "div", "why");
  line(n.type === "shrine" ? `A shrine: taking it helps the building that has grown least, now the ${TREES[least()].name}.` : `Taking it helps the ${TREES[n.house].name} grow.`);
  if (n.trait) line("Enemy: " + TRAIT[n.trait]);
  const [colour, words] = ODDS[odds.get(n.id)] || [];
  if (words) line(words, "div", "odds").style.setProperty("--odds", colour);
  const last = [...recent].reverse().find((d) => d.id === n.id && d.why);
  if (last) line("Last time: " + last.why);
  const going = n === fight ? "Your adventurers are fighting here." : n === target ? "Your adventurers are on their way here." : "";
  if (going) line(going, "div", "do");
  if (n === pinned) buttons(n, going ? "" : realm.open(n) ? "Fight here next" : "Go there, place by place");
  else if (!going) line("Click to decide.", "div", "do");
}

const least = () => Object.keys(COLOUR).reduce((a, b) => ((grown[b] || 0) < (grown[a] || 0) ? b : a));

function buttons(n, go) {
  const row = document.createElement("div"); row.className = "row";
  const add = (text, f) => { const b = document.createElement("button"); b.type = "button"; b.textContent = text; b.onclick = f; row.append(b); };
  if (go) add(go, () => { pin(null); onPick(n.id); });
  add("Close", () => pin(null));
  $("card").append(row);
}
function pin(n) { pinned = n; card(n); }

/** A stronghold with rules: they and its relic can be read from as far as its shape shows. */
function gateCard(n, gate, line) {
  line(gate.name, "b");
  if (realm.held.has(n)) { line("Yours.", "div", "do"); if (n === pinned) buttons(n); return; }
  line("A stronghold with rules of its own:");
  const list = document.createElement("ul"); $("card").append(list);
  for (const t of gate.text) { const li = document.createElement("li"); li.textContent = t; list.append(li); }
  line(`It holds a relic, ${gate.relic}: ${gate.gives[0].toLowerCase()}${gate.gives.slice(1)}`);
  const [colour, words] = ODDS[gate.odds] || [];
  if (words) line(words, "div", "odds").style.setProperty("--odds", colour);
  const last = [...recent].reverse().find((d) => d.id === n.id && d.why);
  if (last) line("Last time: " + last.why);
  const can = realm.seen.has(n) && !gate.wins && n !== fight && n !== target;
  if (n === fight) line("Your adventurers are fighting here.", "div", "do");
  else if (n === target) line("Your adventurers are on their way here.", "div", "do");
  else if (gate.wins) line(`You lost here. Win ${gate.wins === 1 ? "one more place" : gate.wins + " more places"} before the next try.`, "div", "do");
  else if (!realm.seen.has(n)) line("Still in the fog: take the places on the way to reach it.", "div", "do");
  else if (n !== pinned) line("Nobody goes there unless you say so. Click to decide.", "div", "do");
  if (n === pinned) buttons(n, can ? (realm.open(n) ? "Storm the gate" : "March there and storm it") : "");
}

function under(x, y) {
  let best = null, bd = Infinity;
  if (!world) return null;
  const px = wx(x), py = wy(y), cx = Math.round(px / W), cy = Math.round(py / W);
  for (let i = -1; i <= 1; i++) for (let j = -1; j <= 1; j++) {
    if (!world.has(cx + i, cy + j)) continue;
    for (const n of world.chunk(cx + i, cy + j).nodes) {
      const big = n.type === "watchtower" || n.type === "stronghold";
      if (!realm.seen.has(n) && !big) continue;
      const d = Math.hypot(n.x - px, n.y - py);
      if (d < Math.max(30, 20 / cam.z, big ? 38 : 0) && d < bd) { best = n; bd = d; }
    }
  }
  return best;
}

/** A click only reads: the card stays, and a button on it sends the guild. */
function click(n) { pin(n || null); }

// ---------- input ----------

const fingers = new Map();
let moved = 0;
const local = (e) => { const r = cv.getBoundingClientRect(); return [e.clientX - r.left, e.clientY - r.top]; };
cv.tabIndex = 0;
cv.addEventListener("pointerdown", (e) => { cv.setPointerCapture(e.pointerId); fingers.set(e.pointerId, local(e)); if (fingers.size === 1) moved = 0; else moved = 99; });
cv.addEventListener("pointermove", (e) => {
  const was = fingers.get(e.pointerId), now = local(e);
  if (!was) { const n = under(...now); if (n !== hover) { hover = n; if (!pinned) card(n); cv.classList.toggle("point", !!n); dirty = true; } return; }
  if (fingers.size === 1) {
    moved += Math.hypot(now[0] - was[0], now[1] - was[1]);
    if (moved > 5) { cam.x -= (now[0] - was[0]) / cam.z; cam.y -= (now[1] - was[1]) / cam.z; cv.classList.add("drag"); }
  } else {
    const o = [...fingers].find(([id]) => id !== e.pointerId)[1];
    const a = Math.hypot(was[0] - o[0], was[1] - o[1]), b = Math.hypot(now[0] - o[0], now[1] - o[1]);
    if (a > 1) zoom(b / a, (now[0] + o[0]) / 2, (now[1] + o[1]) / 2);
    cam.x -= (now[0] - was[0]) / 2 / cam.z; cam.y -= (now[1] - was[1]) / 2 / cam.z;
  }
  fingers.set(e.pointerId, now);
  dirty = true;
});
const up = (e) => {
  if (!fingers.delete(e.pointerId)) return;
  cv.classList.remove("drag");
  if (e.type === "pointerup" && moved <= 5) { const n = under(...local(e)); hover = n; click(n); card(pinned || n); }
};
cv.addEventListener("pointerup", up); cv.addEventListener("pointercancel", up);
cv.addEventListener("pointerleave", () => { if (!fingers.size && hover) { hover = null; if (!pinned) card(null); dirty = true; } });
addEventListener("keydown", (e) => { if (e.key === "Escape" && pinned) pin(null); });
cv.addEventListener("wheel", (e) => { e.preventDefault(); const [x, y] = local(e); zoom(Math.exp(-e.deltaY * (e.deltaMode ? 0.05 : 0.0012)), x, y); }, { passive: false });
function zoom(f, x, y) {
  const px = wx(x), py = wy(y);
  cam.z = Math.max(0.16, Math.min(2.2, cam.z * f));
  cam.x = px - (x - vw / 2) / cam.z; cam.y = py - (y - vh / 2) / cam.z;
  dirty = true;
}
cv.addEventListener("keydown", (e) => {
  const d = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key];
  if (d) { cam.x += (d[0] * 80) / cam.z; cam.y += (d[1] * 80) / cam.z; dirty = true; e.preventDefault(); }
  if (e.key === "+" || e.key === "-") { zoom(e.key === "+" ? 1.2 : 1 / 1.2, vw / 2, vh / 2); e.preventDefault(); }
});

function size() {
  inks.clear(); pixels = 0; dpr = Math.min(2, devicePixelRatio || 1);
  vw = cv.clientWidth; vh = cv.clientHeight; cv.width = Math.max(1, vw * dpr); cv.height = Math.max(1, vh * dpr); dirty = true;
}
new ResizeObserver(size).observe(cv);

function frame(now) {
  if (later && now - movedAt > 250) { later = false; dirty = true; }
  if (world && vw && (dirty || now < busyUntil)) { dirty = false; draw(now); }
  requestAnimationFrame(frame);
}
size();
requestAnimationFrame(frame);
window.guildmap = { zoomTo: (z) => zoom(z / cam.z, vw / 2, vh / 2), get world() { return world; }, get realm() { return realm; }, cam, sx, sy, click, redraw: () => (dirty = true) };
