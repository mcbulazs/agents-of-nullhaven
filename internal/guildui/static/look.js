// Random adventurers from rendered parts (art/parts, made by proto/town3d/people.sh and build.py). A seed (the session's
// id and the adventurer's name) decides everything, so the same adventurer always looks the same. Every part is a strip of seven frames holding, per pixel, which material it is
// (red / 16), how light (green) and how far away (blue); dress() stacks the parts by distance and colours them.
export const FRAMES = ["idle", "idle2", "windup", "strike", "follow", "hurt", "recoil"];
export const CLASSES = ["fighter", "archer", "mage"];
const W = 176, H = 176, N = FRAMES.length;

// ---- what there is to choose from
const HAVE = {
  fighter: { body: ["plate", "plate", "mail", "mail", "travel"], s: ["s_long", "s_tail", "s_tail", "s_bun", "s_helm", "x_knight"], b: ["b_short", "b_beard", "b_bald", "b_helm", "b_helm", "x_knight"], back: ["", "cloak", "cape", "cape", "fur"], weapon: ["sword", "sword", "axe", "hammer", "spear"], left: ["", "round", "kite"] },
  archer: { body: ["scout", "scout", "travel"], s: ["s_long", "s_tail", "s_bob", "s_hood", "s_hood"], b: ["b_short", "b_long", "b_hood", "b_hood"], back: ["", "cloak", "cape"], weapon: ["bow", "longbow"], gear: ["quiver"] },
  mage: { body: ["robe", "robe", "robe", "travel"], s: ["s_long", "s_bun", "s_bob", "s_hood", "s_hat", "s_hat"], b: ["b_bald", "b_long", "b_hood", "b_hat", "b_hat"], back: ["", "cape", "cloak"], weapon: ["staff", "moon"], left: ["", "book", "lantern"] },
};
// cloak, cloth, legs, leather, accent: sets that go together
const SETS = `22606a d8c096 62503e 7a5236 b04a32|8c2a28 d2c4a8 54443e 6a4632 e0b050|2e3e7c c8ccd2 4c4a56 5e4438 d8a848|4c6a34 d6bc84 5a4a36 84583a b8582e|9c6826 8a9aa0 4a4448 6e4a34 7c2a2a|5c3670 cbb898 4e4654 5a4038 d6b45a|5e646e a03a34 3e4048 54423a d8d0bc|6e4430 b8a478 465044 7c5438 3e7a74|34323c 7e8894 3a3840 4e3e38 b8322e|b8a888 4a6a7c 5c5248 80583c 943c2c|2a5a40 b49a68 4c4236 64462f d49a3a|74303e 9aa694 443c40 5c4034 c8b48c|3a5a86 e0d2b0 6a5a48 8a6242 c84a34|886a3a 5a6a48 40443c 60462f d8c48a|466c70 7a4a5c 443e48 6a4a3a e0c070|7a7466 34566a 4a4642 5a4236 c87a34`.split("|").map((s) => s.split(" ").map(hex));
const HAIR = "3a2a24 6c4226 b08040 a84a22 c8bcae 26242a 8a623e d2ac62 7e2e1e 8c8a8c".split(" ").map(hex), SKIN = "f0c4a2 e2ac84 c68c60 9a6644 74482f eab892".split(" ").map(hex);
const STEEL = "b4c0cc b4c0cc a8acb4 767c8c c09868".split(" ").map(hex), TRIM = "e6b044 e6b044 c4ccd2 c87c48".split(" ").map(hex), WOOD = "7e5230 5c3a26 9c7044 6c6058".split(" ").map(hex), FUR = "8c7458 5c5048 c0b4a0 4a3a34".split(" ").map(hex), GLOW = "62e6f0 ffc254 8cf07a d08cff ff7e5c".split(" ").map(hex);
const light = (c) => c[0] * 0.3 + c[1] * 0.59 + c[2] * 0.11;
function hex(s) { return [0, 2, 4].map((i) => parseInt(s.slice(i, i + 2), 16)); }

// the game's first names (internal/guild AdventurerName): which build a name gets; the rest can be either
const SLIGHT = "Maren Elske Brida Dagny Fenna Hilde Jorun Liesel Nell Pella Roswitha Sigrun Tamsin Vesna Ysolde Berit".split(" "), BROAD = "Tobin Rurik Ansel Corwin Edric Garrick Ivo Matthis Osric Ulf Wendel Alard Cael Doran".split(" ");

/** A small random generator that always gives the same numbers for the same text. */
export function dice(text) {
  let h = 2166136261; for (const c of String(text)) h = Math.imul(h ^ c.codePointAt(0), 16777619);
  return () => { h = (h + 0x6d2b79f5) | 0; let t = Math.imul(h ^ (h >>> 15), 1 | h); t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t; return ((t ^ (t >>> 14)) >>> 0) / 4294967296; };
}
/** What an adventurer looks like. The class is part of the roll unless given; the name alone is the seed unless one is given. */
export function lookFor(name, klass, seed = name) {
  const r = dice(seed), pick = (a) => a[Math.floor(r() * a.length)], rolled = pick(CLASSES), first = String(name).split(" ")[0], coin = r() < 0.5 ? "s" : "b";
  const k = klass || rolled, h = HAVE[k], build = SLIGHT.includes(first) ? "s" : BROAD.includes(first) ? "b" : coin, weapon = pick(h.weapon), left = h.left ? pick(h.left) : "";
  const [cloak, cloth, legs, leather, accent] = pick(SETS), glow = pick(GLOW);
  const parts = [`body-${build}_${pick(h.body)}`, `head-${pick(h[build])}`, pick(h.back), weapon, left, h.gear ? "quiver" : ""];
  ["", "", "back-", "weapon-", "left-", "gear-"].forEach((p, i) => { parts[i] = parts[i] && p + parts[i]; });
  const steel = pick(STEEL), skin = pick(SKIN), far = (a) => Math.abs(light(a) - light(skin)) > 34;
  let hair = Math.floor(r() * HAIR.length); while (!far(HAIR[hair])) hair = (hair + 1) % HAIR.length; // hair like the skin would wipe out the face
  return { klass: k, build, parts: parts.filter(Boolean).map((p) => `${k}.${p}`), glow, colours: [null, cloak, cloth, legs, leather, HAIR[hair], skin, steel, pick(TRIM), pick(WOOD), [244, 240, 228], [44, 34, 48], glow, accent, leather.map((v) => v * 0.62), pick(FUR)] };
}

// ---- putting it together
const REF = [1, 150, 150, 140, 145, 92, 176, 132, 124, 138, 190, 60, 200, 130, 105, 82]; // how light each material is in plain sunlight
const STEPS = [0.2, 0.46, 0.76, 1.06, 1.36], MUL = [0.2, 0.4, 0.66, 0.93, 1.13, 1.32], COOL = [0.42, 0.28, 0.12, 0, 0, 0], WARM = [0, 0, 0, 0, 0.1, 0.26], INK = [28, 16, 14];
const ramp = (c) => MUL.map((m, i) => c.map((v, j) => Math.max(0, Math.min(255, (v * m) * (1 - COOL[i] - WARM[i]) + [34, 24, 58][j] * COOL[i] + [255, 240, 200][j] * WARM[i]))));

/** layers: pixel data of the strips, body first. Gives the finished strip's pixels, with a one-pixel ink edge. */
export function compose(layers, colours) {
  const w = W * N, n = w * H, who = new Int8Array(n).fill(-1), dep = new Int16Array(n).fill(999), out = new Uint8ClampedArray(n * 4), ramps = colours.map((c) => c && ramp(c));
  layers.forEach((d, l) => { for (let i = 0; i < n; i++) if (d[i * 4 + 3] && d[i * 4 + 2] - (l ? 1 : 0) < dep[i]) { dep[i] = d[i * 4 + 2] - (l ? 1 : 0); who[i] = l; } });
  for (let i = 0; i < n; i++) {
    const x = i % w % W, l = who[i];
    if (l < 0) { if ((x && who[i - 1] >= 0) || (x < W - 1 && who[i + 1] >= 0) || (i >= w && who[i - w] >= 0) || (i < n - w && who[i + w] >= 0)) out.set([...INK, 255], i * 4); continue; }
    const d = layers[l], part = Math.round(d[i * 4] / 16), t = d[i * 4 + 1] / REF[part]; let s = 0; while (s < 5 && t > STEPS[s]) s++;
    // the sun is at the upper left: what stands clearly in front there throws a shadow, and an edge in front gets a dark line
    const up = x > 1 && i >= 2 * w ? i - 2 - 2 * w : -1;
    if (part !== 12 && ((up >= 0 && who[up] >= 0 && who[up] !== l && dep[i] - dep[up] > 4) || (x < W - 1 && who[i + 1] >= 0 && dep[i] - dep[i + 1] > 12) || (i < n - w && who[i + w] >= 0 && dep[i] - dep[i + w] > 12))) s = Math.max(part === 6 ? 1 : 0, s - 1);
    out.set([...ramps[part][s], 255], i * 4);
  }
  return out;
}

const strips = new Map();
/** The pixels of one part's strip, loaded once. */
function strip(base, part) {
  if (!strips.has(part)) strips.set(part, (async () => {
    const im = new Image(); im.src = `${base}${part}.png`; await im.decode();
    const c = Object.assign(document.createElement("canvas"), { width: W * N, height: H }), g = c.getContext("2d", { willReadFrequently: true }); g.drawImage(im, 0, 0); return g.getImageData(0, 0, W * N, H).data;
  })());
  return strips.get(part);
}
/** A finished adventurer: a canvas strip of seven frames, with w, h, n and the point between the feet (ax, ay), as the lane wants it. */
export async function dress(look, base = new URL("./art/parts/", import.meta.url).href) {
  const px = compose(await Promise.all(look.parts.map((p) => strip(base, p))), look.colours), sheet = Object.assign(document.createElement("canvas"), { width: W * N, height: H });
  sheet.getContext("2d").putImageData(new ImageData(px, W * N, H), 0, 0); return { sheet, w: W, h: H, n: N, ax: 80, ay: 172, look };
}
