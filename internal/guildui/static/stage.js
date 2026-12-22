// The lane stage of the guild page: sprites, sound, layers and digits (from the live fight test's
// proto/battle/js/stage.js). No rules and no state in here. Draws on the canvas #lane.

const W = 480, H = 270, GROUND = 236, HERO_X = 104;
const view = document.getElementById("lane");
const vg = view.getContext("2d");
const art = document.createElement("canvas");
art.width = W; art.height = H;
const g = art.getContext("2d");
vg.imageSmoothingEnabled = false;
g.imageSmoothingEnabled = false;

// ------------------------------------------------------------------ assets
const load = (src) => new Promise((ok) => { const i = new Image(); i.onload = () => ok(i); i.src = src; });
const at = (f) => new URL("./art/lane/" + f, import.meta.url).href;
const meta = await (await fetch(at("sheets.json"))).json();
const imgs = {};
for (const k of ["blade", "guardian", "gate-knight", "brute", "far", "far-road", "far-edge", "tree", "fence", "ruin", "grass", "fg", "treeline", "campfire"]) imgs[k] = await load(at(k + ".png"));

// ------------------------------------------------------------------ sound: tiny synth, no files
let ac = null, muted = true;
const lastPlayed = {};
const unlock = () => { if (!ac) ac = new AudioContext(); if (ac.state === "suspended") ac.resume(); };
addEventListener("pointerdown", unlock); addEventListener("keydown", unlock);
function tone(type, f0, f1, dur, vol, delay = 0) {
  const t = ac.currentTime + delay, o = ac.createOscillator(), v = ac.createGain();
  o.type = type; o.frequency.setValueAtTime(f0, t); o.frequency.exponentialRampToValueAtTime(Math.max(20, f1), t + dur);
  v.gain.setValueAtTime(vol, t); v.gain.exponentialRampToValueAtTime(0.001, t + dur);
  o.connect(v).connect(ac.destination); o.start(t); o.stop(t + dur + 0.02);
  return o;
}
let noiseBuf = null;
function noise(dur, vol, f0, f1, kind = "bandpass", delay = 0) {
  if (!noiseBuf) { noiseBuf = ac.createBuffer(1, ac.sampleRate, ac.sampleRate); const d = noiseBuf.getChannelData(0); for (let i = 0; i < d.length; i++) d[i] = Math.random() * 2 - 1; }
  const t = ac.currentTime + delay, s = ac.createBufferSource(), f = ac.createBiquadFilter(), v = ac.createGain();
  s.buffer = noiseBuf; f.type = kind; f.frequency.setValueAtTime(f0, t); f.frequency.exponentialRampToValueAtTime(f1, t + dur);
  v.gain.setValueAtTime(vol, t); v.gain.exponentialRampToValueAtTime(0.001, t + dur);
  s.connect(f).connect(v).connect(ac.destination); s.start(t); s.stop(t + dur + 0.02);
}
const SFX = {
  step: () => noise(0.04, 0.05, 900, 500, "lowpass"),
  swing: () => noise(0.1, 0.14, 5000, 900),
  hit: () => { tone("square", 220, 80, 0.08, 0.1); noise(0.06, 0.18, 3000, 800); },
  crit: () => { tone("square", 520, 1040, 0.05, 0.09); tone("square", 780, 200, 0.16, 0.1, 0.05); noise(0.12, 0.22, 4000, 600); },
  pop: () => { tone("sine", 300, 1400, 0.08, 0.1); noise(0.05, 0.06, 6000, 3000, "highpass"); },
  bolt: () => tone("sawtooth", 1400, 250, 0.12, 0.06),
  hurt: () => tone("square", 320, 110, 0.16, 0.09),
  slam: () => { tone("sine", 130, 35, 0.45, 0.45); noise(0.35, 0.35, 900, 80, "lowpass"); },
  windup: (dur) => tone("triangle", 90, 360, dur, 0.07),
  interrupt: () => { tone("square", 900, 300, 0.14, 0.1); noise(0.1, 0.2, 5000, 1500); },
  nova: () => { noise(0.6, 0.25, 200, 7000); tone("sine", 180, 900, 0.45, 0.12); },
  emerge: () => tone("sine", 1600, 600, 0.25, 0.025),
  bossEmerge: () => { tone("triangle", 55, 160, 1.3, 0.12); noise(1.2, 0.06, 300, 3000); },
  victory: () => [523, 659, 784, 1046].forEach((f, i) => tone("square", f, f, 0.16, 0.08, i * 0.11)),
  defeat: () => [392, 330, 262, 196].forEach((f, i) => tone("square", f, f * 0.98, 0.22, 0.08, i * 0.16)),
};
let windSound = null;
function sfx(name, arg) {
  if (!ac || muted || ac.state !== "running") return null;
  const now = performance.now();
  if (now - (lastPlayed[name] || 0) < 45) return null;
  lastPlayed[name] = now;
  return SFX[name](arg) || null;
}

const canvasOf = (w, h) => { const c = document.createElement("canvas"); c.width = w; c.height = h; return c; };

/** Cut a sheet into frame canvases, plus a white edge ("wire") version of each frame. */
function sheet(key) {
  const m = meta[key], names = meta._frames[key] || meta._frames.hero;
  const frames = {}, wires = {};
  names.forEach((n, i) => {
    const c = canvasOf(m.w, m.h);
    c.getContext("2d").drawImage(imgs[key], i * m.w, 0, m.w, m.h, 0, 0, m.w, m.h);
    frames[n] = c;
    const d = c.getContext("2d").getImageData(0, 0, m.w, m.h), out = new ImageData(m.w, m.h);
    const a = (x, y) => (x < 0 || y < 0 || x >= m.w || y >= m.h) ? 0 : d.data[(y * m.w + x) * 4 + 3];
    for (let y = 0; y < m.h; y++) for (let x = 0; x < m.w; x++) {
      if (a(x, y) && (!a(x - 1, y) || !a(x + 1, y) || !a(x, y - 1) || !a(x, y + 1))) {
        const o = (y * m.w + x) * 4; out.data[o] = out.data[o + 1] = out.data[o + 2] = 255; out.data[o + 3] = 255;
      }
    }
    const w = canvasOf(m.w, m.h); w.getContext("2d").putImageData(out, 0, 0); wires[n] = w;
  });
  return { ...m, frames, wires };
}
const S = { blade: sheet("blade"), guardian: sheet("guardian"), "gate-knight": sheet("gate-knight"), brute: sheet("brute") };

// Bayer 4×4 masks: level k (0..16) keeps the pixels whose threshold is below k
const BAYER = [0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5];
const tmp = canvasOf(160, 140), tg = tmp.getContext("2d");
const masks = [];
for (let k = 0; k <= 16; k++) {
  const c = canvasOf(4, 4), cg = c.getContext("2d");
  for (let i = 0; i < 16; i++) if (BAYER[i] < k) { cg.fillStyle = "#000"; cg.fillRect(i % 4, i >> 2, 1, 1); }
  masks.push(tg.createPattern(c, "repeat"));
}
const tintCache = new Map();
function tinted(c, colour) {
  const key = c; let m = tintCache.get(key);
  if (!m) { m = new Map(); tintCache.set(key, m); }
  if (!m.has(colour)) {
    const t = canvasOf(c.width, c.height), tc = t.getContext("2d");
    tc.drawImage(c, 0, 0); tc.globalCompositeOperation = "source-in"; tc.fillStyle = colour; tc.fillRect(0, 0, c.width, c.height);
    m.set(colour, t);
  }
  return m.get(colour);
}

/** Draw a frame with its feet at (x, y). k < 16 dithers it (rendering in or unmaking). */
function draw(sh, frame, x, y, o = {}) {
  const c = sh.frames[frame], dx = Math.round(x - sh.ax), dy = Math.round(y - sh.ay);
  const k = o.k ?? 16;
  if (k >= 16) g.drawImage(c, dx, dy);
  else {
    tg.clearRect(0, 0, tmp.width, tmp.height);
    tg.globalCompositeOperation = "source-over"; tg.drawImage(c, 0, 0);
    tg.globalCompositeOperation = "destination-in"; tg.fillStyle = masks[Math.max(0, Math.round(k))];
    tg.fillRect(0, 0, c.width, c.height); tg.globalCompositeOperation = "source-over";
    g.drawImage(tmp, 0, 0, c.width, c.height, dx, dy, c.width, c.height);
  }
  if (o.wire) {
    g.globalAlpha = o.wire.a;
    g.drawImage(tinted(sh.wires[frame], o.wire.c), dx, dy);
    g.globalAlpha = 1;
  }
}

// ------------------------------------------------------------------ the static layers
function rng(seed) { let s = seed >>> 0; return () => ((s = (s * 1664525 + 1013904223) >>> 0) / 2 ** 32); }

// near ground strip (tiles every 160 px): grass lip, dirt road with pebbles, dark grass in front
const ground = canvasOf(160, H - 196);
{
  const gg = ground.getContext("2d"), r = rng(7), px = (c, x, y, w = 1, h = 1) => { gg.fillStyle = c; gg.fillRect(x, y, w, h); };
  px("#4f8a2e", 0, 0, 160, 18); px("#3f7426", 0, 10, 160, 8);
  for (let x = 0; x < 160; x++) { const h = 2 + Math.floor(r() * 5); px(r() < .5 ? "#6aa33a" : "#8bc34a", x, 6 - h, 1, h); }
  px("#8a5a32", 0, 18, 160, 30); px("#6e4526", 0, 18, 160, 2); px("#a87040", 0, 30, 160, 1);
  for (let i = 0; i < 40; i++) { const x = Math.floor(r() * 158), y = 21 + Math.floor(r() * 24); px("#5c4a52", x, y, 2, 1); px("#7d6a6e", x, y - 1, 1, 1); }
  for (let i = 0; i < 90; i++) px(r() < .5 ? "#a87040" : "#76492a", Math.floor(r() * 160), 20 + Math.floor(r() * 27));
  px("#2f5a1e", 0, 48, 160, H - 196 - 48);
  for (let x = 0; x < 160; x++) { const h = 2 + Math.floor(r() * 6); px(r() < .5 ? "#3f7426" : "#4f8a2e", x, 48 - h + 2, 1, h); }
  for (let i = 0; i < 12; i++) { const x = Math.floor(r() * 156), y = 52 + Math.floor(r() * 16); px("#e8d36a", x, y); px("#f0f0e0", x + 2, y + 1); }
}

// scenery on two more planes: a middle row (tree, fence, ruin, grass) and dark grass passing in front
const DISTANT = 0.42, MID = 0.6, FRONT = 1.5;
const midProps = [], fgProps = [];
{
  const r = rng(11), kinds = ["tree", "fence", "grass", "ruin", "fence", "grass", "grass"];
  let prev = "";
  for (let x = 30; x < 20000; x += 60 + Math.floor(r() * 120)) {
    let k = kinds[Math.floor(r() * kinds.length)];
    if (k === prev) k = k === "tree" ? "fence" : "tree";   // never two of a kind side by side
    midProps.push({ k, x, flip: r() < .5 }); prev = k;
    if (k === "tree" || k === "ruin") x += 60;
  }
  for (let x = 60; x < 30000; x += 180 + Math.floor(r() * 260)) fgProps.push({ x, flip: r() < .5, dy: Math.floor(r() * 10) });
}
function drawProp(img, x, bottom, flip) {
  x = Math.round(x); if (x > W || x + img.width < 0) return;
  if (!flip) { g.drawImage(img, x, bottom - img.height); return; }
  g.save(); g.translate(x + img.width, 0); g.scale(-1, 1); g.drawImage(img, 0, bottom - img.height); g.restore();
}

// the null: dithers in from the right edge, with a faint wire grid deepest in
const nullEdge = canvasOf(W, H);
{
  const ng = nullEdge.getContext("2d"), r = rng(3);
  const id = ng.createImageData(W, H);
  for (let y = 0; y < H; y++) {
    const wob = Math.sin(y / 9) * 6 + Math.sin(y / 23) * 9;
    for (let x = 360; x < W; x++) {
      const t = (x - 380 + wob) / 80, b = BAYER[(y % 4) * 4 + (x % 4)] / 16;
      if (t > b + (r() - .5) * .15) {
        const o = (y * W + x) * 4;
        const wire = x > 425 && (((x + 3) % 12 === 0) || (y % 12 === 0)) && r() < .8;
        const [R, G, B, A] = wire ? [63, 200, 208, 130] : [16, 10, 30, 255];
        id.data[o] = R; id.data[o + 1] = G; id.data[o + 2] = B; id.data[o + 3] = A;
      }
    }
  }
  ng.putImageData(id, 0, 0);
}

// ------------------------------------------------------------------ pixel digits and icons
const DIG = {
  0: "111101101101111", 1: "010110010010111", 2: "111001111100111", 3: "111001111001111", 4: "101101111001001",
  5: "111100111001111", 6: "111100111101111", 7: "111001010010010", 8: "111101111101111", 9: "111101111001111",
  "!": "010010010000010", "x": "000101010101000",
};
function digits(text, x, y, colour, s = 2) {
  const w = text.length * 4 * s;
  x = Math.round(x - w / 2); y = Math.round(y);
  for (const pass of [0, 1]) [...text].forEach((ch, i) => {
    const bits = DIG[ch]; if (!bits) return;
    for (let p = 0; p < 15; p++) if (bits[p] === "1") {
      const px = x + i * 4 * s + (p % 3) * s, py = y + Math.floor(p / 3) * s;
      if (pass === 0) { g.fillStyle = "#2a1408"; g.fillRect(px - 1, py - 1, s + 2, s + 2); }
      else { g.fillStyle = colour; g.fillRect(px, py, s, s); }
    }
  });
}
const ICONS = {
  hammer: ["kkkkkkk..", "kgggggk..", "kgwgggk..", "kkkbkkk..", "...bk....", "...bk....", "...bk....", "...bk....", "...kk...."],
  open: ["...kk...", "..kyyk..", "..kyyk..", "..kyyk..", "..kyyk..", "...kk...", "..kyyk..", "...kk..."],
};
const IC = { k: "#2a1408", g: "#9aa3b5", w: "#e8eef8", b: "#8a5a32", y: "#ffe066" };
function icon(name, x, y, s = 2) {
  ICONS[name].forEach((row, j) => [...row].forEach((ch, i) => {
    if (ch !== ".") { g.fillStyle = IC[ch]; g.fillRect(Math.round(x) + i * s, Math.round(y) + j * s, s, s); }
  }));
}

const mute = (m) => (muted = m);
export { W, H, GROUND, HERO_X, view, vg, art, g, imgs, S, sfx, mute, canvasOf, draw, rng, ground, DISTANT, MID, FRONT, midProps, fgProps, drawProp, nullEdge, digits, icon };
