// The lane stage of the guild page: sprites, sound, layers and digits (from the live fight test's
// proto/battle/js/stage.js). No rules and no state in here. Draws on the canvas #lane.

// One art pixel is a whole number of screen pixels, about 300 art pixels high; how many fit follows
// the window (fit), so W, H and where everyone stands change with it.
let W = 426, H = 300, GROUND = 285, HERO_X = 111, FOE_X = 290;
const view = document.getElementById("lane");
const vg = view.getContext("2d");
const art = document.createElement("canvas");
const g = art.getContext("2d");
/** A lane position (0 the adventurer's own ground, 196 the enemy's) in art pixels. */
const along = (v) => HERO_X + (v * (FOE_X - HERO_X)) / 196;

import { FRAMES, foeArt, foeInfo, sceneArt } from "./foes.js";

// ------------------------------------------------------------------ assets
// Enemies and paintings are fetched when a place needs them; the last few are kept.
const load = (src) => new Promise((ok, no) => { const i = new Image(); i.onload = () => ok(i); i.onerror = no; i.src = src; });
function shelf(keep, fetch) {
  const kept = new Map();
  /** What is asked for, or null while it is on its way; one that fails is asked for again after a while. */
  return (key) => {
    let e = kept.get(key);
    if (!e) {
      e = { got: null, failed: false };
      const ask = () => fetch(key).then((got) => { e.got = got; }).catch(() => { e.failed = true; setTimeout(() => { if (kept.get(key) === e) ask(); }, 5000); });
      ask();
    }
    kept.delete(key); kept.set(key, e); // the latest asked for goes last
    while (kept.size > keep) kept.delete(kept.keys().next().value);
    return e;
  };
}
const foes = shelf(4, async (key) => sheet(await load(foeArt(key)), foeInfo(key), FRAMES));
const paintings = shelf(4, (name) => { const i = name.lastIndexOf("@"); return load(sceneArt(name.slice(0, i), name.slice(i + 1))); });
/** An enemy's frames, or null while they load. */
const foeSheet = (key) => foes(key).got;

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
  bow: () => { tone("triangle", 420, 130, 0.09, 0.12); noise(0.12, 0.08, 7000, 2500, "highpass"); },
  cast: () => { tone("sine", 320, 1250, 0.22, 0.09); noise(0.25, 0.07, 800, 5000); },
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

/** Cut a strip into frame canvases, plus a white edge ("wire") version of each frame. m: w, h and the feet, ax and ay. */
function sheet(strip, m, names) {
  const frames = {}, wires = {}; let front = m.w;
  names.forEach((n, i) => {
    const c = canvasOf(m.w, m.h);
    c.getContext("2d").drawImage(strip, i * m.w, 0, m.w, m.h, 0, 0, m.w, m.h);
    frames[n] = c;
    const d = c.getContext("2d").getImageData(0, 0, m.w, m.h), out = new ImageData(m.w, m.h);
    if (!i) for (let o = 3; o < d.data.length; o += 4) if (d.data[o]) front = Math.min(front, (o >> 2) % m.w); // the standing one's left edge
    const a = (x, y) => (x < 0 || y < 0 || x >= m.w || y >= m.h) ? 0 : d.data[(y * m.w + x) * 4 + 3];
    for (let y = 0; y < m.h; y++) for (let x = 0; x < m.w; x++) {
      if (a(x, y) && (!a(x - 1, y) || !a(x + 1, y) || !a(x, y - 1) || !a(x, y + 1))) {
        const o = (y * m.w + x) * 4; out.data[o] = out.data[o + 1] = out.data[o + 2] = 255; out.data[o + 3] = 255;
      }
    }
    const w = canvasOf(m.w, m.h); w.getContext("2d").putImageData(out, 0, 0); wires[n] = w;
  });
  return { w: m.w, h: m.h, ax: m.ax, ay: m.ay, reach: m.ax - front, frames, wires };
}

// Bayer 4×4 masks: level k (0..16) keeps the pixels whose threshold is below k
const BAYER = [0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5];
const tmp = canvasOf(300, 274), tg = tmp.getContext("2d");
const masks = [];
for (let k = 0; k <= 16; k++) {
  const c = canvasOf(4, 4), cg = c.getContext("2d");
  for (let i = 0; i < 16; i++) if (BAYER[i] < k) { cg.fillStyle = "#000"; cg.fillRect(i % 4, i >> 2, 1, 1); }
  masks.push(tg.createPattern(c, "repeat"));
}
const tintCache = new WeakMap(); // goes with the frame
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

// ------------------------------------------------------------------ the scene
function rng(seed) { let s = seed >>> 0; return () => ((s = (s * 1664525 + 1013904223) >>> 0) / 2 ** 32); }
const FEET = 0.785; // where the painting's path is, as a share of its height

const painting = (key) => paintings(`${key}@${W <= 460 && H <= 460 ? 460 : 720}`);
/** Whether a place can be shown (a painting that can't be had doesn't keep everyone in the dark). */
const ready = (key, foe) => [painting(key), foes(foe)].every((e) => e.got || e.failed);

/** The place's painting, its path under everyone's feet. */
function backdrop(key, flip, light) {
  const img = painting(key).got;
  if (!img) { g.fillStyle = "#2a2230"; g.fillRect(0, 0, W, H); return; }
  const x = Math.round((W - img.width) / 2), y = GROUND - Math.round(img.height * FEET);
  if (!flip) g.drawImage(img, x, y);
  else { g.save(); g.translate(x + img.width, 0); g.scale(-1, 1); g.drawImage(img, 0, y); g.restore(); }
  if (light) { g.fillStyle = light; g.fillRect(0, 0, W, H); }
}

/** Covers the scene in the dark, k of 16 (between two places). */
function cover(k) { g.fillStyle = masks[Math.max(0, Math.min(16, Math.round(k)))]; g.fillRect(0, 0, W, H); }

// the null: dithers in from the right edge, with a faint wire grid deepest in
let nullEdge = canvasOf(1, 1);
function makeNull() {
  nullEdge = canvasOf(W, H);
  const ng = nullEdge.getContext("2d"), r = rng(3), id = ng.createImageData(W, H), wide = Math.min(66, W * 0.15);
  for (let y = 0; y < H; y++) {
    const wob = Math.sin(y / 9) * 5 + Math.sin(y / 23) * 8;
    for (let x = Math.max(0, Math.floor(W - wide * 2.2)); x < W; x++) {
      const t = (x - (W - wide * 1.23) + wob) / wide, b = BAYER[(y % 4) * 4 + (x % 4)] / 16;
      if (t > b) {
        const o = (y * W + x) * 4, wire = x > W - wide * 0.5 && (x % 14 === 0 || y % 14 === 0) && r() < .8;
        const [R, G, B] = wire ? [63, 170, 180] : [22, 13, 40];
        id.data[o] = R; id.data[o + 1] = G; id.data[o + 2] = B; id.data[o + 3] = 255;
      }
    }
  }
  ng.putImageData(id, 0, 0);
}

let scale = 3; // screen pixels per art pixel
function fit() {
  const dpr = devicePixelRatio || 1, w = Math.round(view.clientWidth * dpr), h = Math.round(view.clientHeight * dpr);
  if (!w || !h) return;
  // about 300 art pixels high, but never so big that two fighters don't fit side by side
  scale = Math.max(1, Math.min(Math.round(h / 300), Math.floor(w / 230)));
  // nor so small that the biggest painting can't fill the window
  scale = Math.max(scale, Math.ceil(w / 720), Math.ceil(h / 700));
  view.width = w; view.height = h; W = Math.ceil(w / scale); H = Math.ceil(h / scale);
  art.width = W; art.height = H;
  vg.imageSmoothingEnabled = false; g.imageSmoothingEnabled = false;
  GROUND = Math.min(H - 15, Math.round(FEET * (W <= 460 ? 460 : 720))); HERO_X = Math.round(W * 0.26); FOE_X = Math.round(W * 0.68);
  makeNull();
}
new ResizeObserver(fit).observe(view);
fit();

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
export { W, H, GROUND, HERO_X, FOE_X, along, scale, view, vg, art, g, foeSheet, ready, sfx, mute, canvasOf, sheet, draw, rng, backdrop, cover, nullEdge, digits, icon };
