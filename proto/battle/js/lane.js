// Lane test (art take 4): the hero walks toward the null; enemies render in out of it.
// Throwaway: simplified fight rules, only here to judge the staging and the pixelated FLUX art.
// Everything is drawn at 480×270 art pixels and blown up 2× with no smoothing.

const W = 480, H = 270, GROUND = 236, HERO_X = 104;
const view = document.getElementById("c");
const vg = view.getContext("2d");
const art = document.createElement("canvas");
art.width = W; art.height = H;
const g = art.getContext("2d");
vg.imageSmoothingEnabled = false;
g.imageSmoothingEnabled = false;
const $ = (id) => document.getElementById(id);

// ------------------------------------------------------------------ assets
const load = (src) => new Promise((ok) => { const i = new Image(); i.onload = () => ok(i); i.src = src; });
const meta = await (await fetch("art/lane/sheets.json")).json();
const imgs = {};
for (const k of ["blade", "spark", "warden", "mite", "far", "tree", "fence", "ruin", "grass", "fg", "treeline"]) imgs[k] = await load(`art/lane/${k}.png`);

// ------------------------------------------------------------------ sound: tiny synth, no files
let ac = null, muted = false;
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
const S = { blade: sheet("blade"), spark: sheet("spark"), warden: sheet("warden"), mite: sheet("mite") };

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

// ------------------------------------------------------------------ state
let st, speed = 1, cls = "blade", last = performance.now();
const rand = Math.random;

function reset() {
  st = {
    phase: "walk", pt: 0, scroll: 0, depth: 0, next: ["pack", "horde", "walk", "boss"],
    hero: { hp: 100, max: 100, anim: "idle", at: 0, swing: 0.4, cd: 0, lunge: 0 },
    mites: [], boss: null, nums: [], bits: [], shots: [], shake: 0, nova: true, over: false,
    sparks: [], arcs: [], cracks: [], freeze: 0, flash: 0,
  };
  windSound?.stop?.(); windSound = null;
  speed = 1; $("resolve").classList.remove("hot");
  banner("");
  ui();
}

function banner(text, ms = 1400) {
  const b = $("banner"); b.textContent = text; b.classList.toggle("on", !!text);
  if (text && ms) setTimeout(() => { if (b.textContent === text) b.classList.remove("on"); }, ms);
}

function ui() {
  const h = st.hero;
  $("hname").textContent = cls === "blade" ? "Bram" : "Wisp";
  $("hsub").textContent = (cls === "blade" ? "Blade" : "Spark") + " · lv 4";
  $("hhp").style.width = (100 * h.hp / h.max) + "%";
  const b = st.boss, inSwarm = st.phase === "pack" || st.phase === "horde";
  $("pr").hidden = !(b || inSwarm);
  if (b) { $("fname").textContent = "The Null Warden"; $("fsub").textContent = b.state === "windup" ? "winding up" : b.state === "exposed" ? "open!" : "gatekeeper"; $("fhp").style.width = (100 * b.hp / b.max) + "%"; }
  else if (inSwarm) { const n = st.mites.filter((m) => m.state !== "die").length + st.spawnLeft; $("fname").textContent = "Null mites"; $("fsub").textContent = `${n} left`; $("fhp").style.width = (100 * n / st.packSize) + "%"; }
  $("nova").disabled = !st.nova || !inSwarm;
  $("ability").disabled = !b || st.hero.cd > 0 || b.state === "die";
  $("ability").textContent = (cls === "blade" ? "Shield bash" : "Arc bolt") + (st.hero.cd > 0 ? ` ${Math.ceil(st.hero.cd)}s` : "");
}

function startPhase(p) {
  st.phase = p; st.pt = 0;
  if (p === "pack" || p === "horde") {
    st.spawnLeft = st.packSize = p === "pack" ? 6 : 11; st.spawnT = 0;
    banner(p === "pack" ? "Null mites!" : "A horde!");
  }
  if (p === "boss") {
    st.boss = { x: 400, hp: 170, max: 170, state: "render", t: 0, k: 0, anim: "idle", lunge: 0, flash: 0, kb: 0 };
    sfx("bossEmerge");
    banner("The Null Warden");
  }
}

function hit(target, n, crit, x, y) {
  target.hp = Math.max(0, target.hp - n); target.flash = crit ? 0.14 : 0.1;
  target.kb = (target.kb || 0) + (target === st.boss ? (crit ? 7 : 3) : (crit ? 14 : 7));
  st.freeze = Math.max(st.freeze, crit ? 0.12 : 0.055);
  if (crit) st.flash = 0.07;
  sparkBurst(x - 6, y + 14, crit ? 16 : 9, cls === "spark" ? ["#9ff6ff", "#ffffff", "#6ff0f0"] : ["#fff6c8", "#ffe066", "#ffffff"]);
  st.nums.push({ text: String(n), x: x + (rand() - .5) * 14, y, t: 0, colour: crit ? "#ffc53a" : "#fff2c0", s: crit ? 4 : 3 });
  sfx(crit ? "crit" : "hit");
}

function sparkBurst(x, y, n, colours) {
  for (let i = 0; i < n; i++) {
    const a = Math.PI * (0.55 + rand() * 0.9), v = 60 + rand() * 140;
    st.sparks.push({ x, y, vx: Math.cos(a) * v * -1, vy: -Math.abs(Math.sin(a) * v) * (rand() < .7 ? 1 : -0.4), t: 0, life: 0.18 + rand() * 0.22, c: colours[i % colours.length] });
  }
}

function shards(x, y, n, colours) {
  for (let i = 0; i < n; i++) st.bits.push({ x: x + (rand() - .5) * 16, y: y - rand() * 20, vx: 30 + rand() * 90, vy: -40 + rand() * 30, t: 0, c: colours[i % colours.length] });
}

// hero swings: windup → strike (damage lands) → follow → idle
function swing(onHit) {
  const h = st.hero; h.anim = "windup"; h.at = 0; h.onHit = onHit;
}

function heroStep(dt) {
  const h = st.hero;
  h.at += dt; h.cd = Math.max(0, h.cd - dt); h.flash = Math.max(0, (h.flash || 0) - dt);
  if (h.anim === "windup" && h.at > 0.14) {
    h.anim = "strike"; h.at = 0; h.lunge = cls === "blade" ? 10 : 0;
    if (cls === "blade") { st.arcs.push({ x: HERO_X + 24, y: GROUND - 34, t: 0 }); sfx("swing"); } else sfx("bolt");
    h.onHit?.();
  }
  else if (h.anim === "strike" && h.at > 0.1) { h.anim = "follow"; h.at = 0; }
  else if (h.anim === "follow" && h.at > 0.16) { h.anim = "idle"; h.at = 0; h.lunge = 0; }
  else if (h.anim === "hurt" && h.at > 0.12) { h.anim = "recoil"; h.at = 0; }
  else if (h.anim === "recoil" && h.at > 0.2) { h.anim = "idle"; h.at = 0; }
}

function heroHurt(n) {
  const h = st.hero; h.hp = Math.max(0, h.hp - n); h.anim = "hurt"; h.at = 0;
  h.kb = (h.kb || 0) - (n > 10 ? 12 : 4);
  sparkBurst(HERO_X + 10, GROUND - 40, n > 10 ? 12 : 4, ["#ff8070", "#ffffff"]);
  st.nums.push({ text: String(n), x: HERO_X, y: GROUND - 90, t: 0, colour: "#ff8070", s: 3 });
  sfx("hurt");
  if (h.hp === 0 && !st.over) { st.over = true; banner("Defeated", 0); sfx("defeat"); }
}

/** Spark shoots a bolt; Blade hits in reach. Damage lands when the bolt arrives. */
function attack(target, n, crit) {
  const tx = target.x, ty = GROUND - (target === st.boss ? 60 : 10);
  if (cls === "spark") st.shots.push({ x: HERO_X + 26, y: GROUND - 56, tx, ty, t: 0, done: () => hit(target, n, crit, tx, ty - 20), crit });
  else hit(target, n, crit, tx, ty - 20);
}

function swarmStep(dt) {
  st.spawnT -= dt;
  if (st.spawnLeft > 0 && st.spawnT <= 0) {
    st.spawnLeft--; st.spawnT = st.phase === "horde" ? 0.35 : 0.6;
    st.mites.push({ x: 430 + rand() * 30, y: GROUND + Math.round(rand() * 6 - 3), hp: 8, max: 8, state: "render", k: 0, t: rand(), atk: 1 + rand(), anim: "idle", flash: 0 });
    sfx("emerge");
  }
  const alive = st.mites.filter((m) => m.state !== "die").sort((a, b) => a.x - b.x);
  alive.forEach((m, i) => {
    m.flash = Math.max(0, m.flash - dt); m.t += dt;
    if (m.state === "render") { m.k += dt * 22; if (m.k >= 16) { m.k = 16; m.state = "walk"; } return; }
    const slot = HERO_X + 40 + i * 15;
    if (m.x > slot) { m.x = Math.max(slot, m.x - dt * 55); m.anim = (Math.floor(m.t * 8) % 2) ? "idle2" : "idle"; }
    else if (i < 4) {
      m.atk -= dt; m.anim = m.atk < 0.15 ? "lunge" : "idle";
      if (m.atk <= 0) { m.atk = 1.3 + rand() * 0.8; heroHurt(2); }
    }
    if (m.kb) { m.x += m.kb; m.kb = 0; }
    if (m.hp <= 0) { m.state = "die"; m.k = 16; shards(m.x, m.y, 8, ["#3a2563", "#6ff0f0", "#5a3d8a"]); sfx("pop"); }
  });
  st.mites.forEach((m) => { if (m.state === "die") m.k -= dt * 30; });
  st.mites = st.mites.filter((m) => m.state !== "die" || m.k > 0);

  const front = alive.filter((m) => m.state === "walk" && m.x <= HERO_X + 46 + 15);
  const h = st.hero;
  h.swing -= dt;
  if (front.length && h.swing <= 0 && h.anim === "idle") {
    h.swing = cls === "blade" ? 0.75 : 0.7;
    swing(() => {
      const targets = cls === "blade" ? front.slice(0, 2) : [front[0]];
      targets.forEach((m) => attack(m, 7 + Math.floor(rand() * 5), false));
    });
  }
  // Resolve: use the Nova on a big group, as a deliberate hero would
  if (speed > 1 && st.nova && alive.length >= 7) nova();
  if (st.spawnLeft === 0 && !st.mites.length) startPhase(st.next.shift());
}

function nova() {
  if (!st.nova || !(st.phase === "pack" || st.phase === "horde")) return;
  st.nova = false; st.novaT = 0; st.shake = 0.25; sfx("nova");
  st.mites.forEach((m) => { if (m.state !== "die") hit(m, 12 + Math.floor(rand() * 4), true, m.x, m.y - 26); });
}

function bossStep(dt) {
  const b = st.boss, h = st.hero;
  b.t += dt; b.flash = Math.max(0, b.flash - dt); b.kb *= Math.exp(-dt * 10);
  if (b.state === "render") { b.k += dt * 12; if (b.k >= 16) { b.k = 16; b.state = "walk"; } return; }
  if (b.state === "walk") { b.x -= dt * 40; b.anim = (Math.floor(b.t * 3) % 2) ? "idle2" : "idle"; if (b.x <= 330) { b.state = "idle"; b.t = 0; } return; }
  if (b.state === "die") { b.k -= dt * 10; if (b.k <= 0 && !st.over) { st.over = true; st.boss = null; banner("Victory", 0); sfx("victory"); } return; }
  if (b.hp <= 0) { b.state = "die"; b.k = 16; shards(b.x, GROUND - 40, 40, ["#3a2563", "#6ff0f0", "#5a3d8a", "#14101e"]); banner("Gate open!", 0); return; }
  const enraged = b.hp < b.max * 0.3, wind = enraged ? 1.4 : 2.1;
  if (b.state === "idle") { b.anim = (Math.floor(b.t * 2) % 2) ? "idle2" : "idle"; if (b.t > (enraged ? 1.6 : 2.4)) { b.state = "windup"; b.t = 0; windSound = speed === 1 ? sfx("windup", wind) : null; } }
  else if (b.state === "windup") {
    b.anim = "windup"; b.wind = b.t / wind;
    if (speed > 1 && h.cd === 0 && b.t > wind * 0.6) ability();   // Resolve interrupts late
    if (b.t >= wind) { b.state = "slam"; b.t = 0; }
  } else if (b.state === "slam") {
    b.anim = "slam"; b.lunge = Math.sin(Math.min(1, b.t / 0.3) * Math.PI) * 150;
    if (!b.landed && b.t > 0.15) {
      b.landed = true; heroHurt(enraged ? 20 : 15); st.shake = 0.4; st.freeze = 0.09; sfx("slam");
      st.cracks.push({ x: HERO_X + 30, t: 0, seed: Math.floor(rand() * 1e6) });
      shards(HERO_X + 30, GROUND + 2, 14, ["#8a5a32", "#a87040", "#6e4526"]);
    }
    if (b.t > 0.3) { b.state = "exposed"; b.t = 0; b.landed = false; b.lunge = 0; }
  } else if (b.state === "exposed") {
    b.anim = "exposed";
    if (speed > 1 && h.cd === 0) ability();
    if (b.t > 1.7) { b.state = "idle"; b.t = 0; }
  }
  h.swing -= dt;
  if (h.swing <= 0 && h.anim === "idle" && b.state !== "slam") {
    h.swing = 1.0;
    swing(() => attack(b, (b.state === "exposed" ? 2 : 1) * (6 + Math.floor(rand() * 4)), b.state === "exposed"));
  }
}

function ability() {
  const b = st.boss, h = st.hero;
  if (!b || h.cd > 0 || b.state === "die" || b.state === "render" || b.state === "walk") return;
  h.cd = 6;
  if (b.state === "windup") {
    b.state = "exposed"; b.t = 0; banner("Interrupted!", 900);
    windSound?.stop?.(); windSound = null; sfx("interrupt"); st.freeze = 0.1;
    swing(() => attack(b, 16, false));
  } else if (b.state === "exposed") {
    swing(() => attack(b, Math.round(20 * 2.6), true));
  } else swing(() => attack(b, 20, false));
}

function step(dt) {
  st.flash = Math.max(0, st.flash - dt);
  if (st.freeze > 0) { st.freeze -= dt; return; }   // hit-stop: the world holds for a beat
  st.hero.kb = (st.hero.kb || 0) * Math.exp(-dt * 12);
  st.sparks.forEach((p) => { p.t += dt; p.x += p.vx * dt; p.y += p.vy * dt; p.vy += 400 * dt; });
  st.sparks = st.sparks.filter((p) => p.t < p.life);
  st.arcs.forEach((a) => (a.t += dt)); st.arcs = st.arcs.filter((a) => a.t < 0.2);
  st.cracks.forEach((c) => (c.t += dt)); st.cracks = st.cracks.filter((c) => c.t < 1.6);
  if (st.over) { st.pt += dt; return; }
  st.pt += dt;
  heroStep(dt);
  if (st.phase === "walk") {
    st.scroll += dt * 55; st.depth = Math.min(1, st.depth + dt * 0.02);
    if (st.pt > 2.6) startPhase(st.next.shift());
  } else if (st.phase === "pack" || st.phase === "horde") swarmStep(dt);
  else if (st.phase === "boss") bossStep(dt);
  st.nums.forEach((n) => (n.t += dt)); st.nums = st.nums.filter((n) => n.t < 0.9);
  st.bits.forEach((p) => { p.t += dt; p.x += p.vx * dt; p.y += p.vy * dt; p.vy += 60 * dt; p.vx += 120 * dt; });
  st.bits = st.bits.filter((p) => p.t < 1.4 && p.x < W);
  st.shots.forEach((s) => { s.t += dt * 3.2; if (s.t >= 1 && !s.hit) { s.hit = true; s.done(); } });
  st.shots = st.shots.filter((s) => !s.hit);
  st.shake = Math.max(0, st.shake - dt);
  if (st.novaT !== undefined) { st.novaT += dt; if (st.novaT > 0.5) st.novaT = undefined; }
}

// ------------------------------------------------------------------ render
function render(t) {
  const far = imgs.far, fs = Math.floor(st.scroll * 0.3) % far.width;
  for (let x = -fs; x < W; x += far.width) g.drawImage(far, x, -4);
  // the distant treeline: one seamless band whose base hides behind the ground strip, so it never floats
  const tl = imgs.treeline, ds = Math.floor(st.scroll * DISTANT) % tl.width;
  for (let x = -ds; x < W; x += tl.width) g.drawImage(tl, x, 199 - tl.height);
  const ms = Math.floor(st.scroll * MID);
  for (const p of midProps) drawProp(imgs[p.k], p.x - ms, p.k === "tree" ? 204 : 206, p.flip);
  const ns = Math.floor(st.scroll) % ground.width;
  for (let x = -ns; x < W; x += ground.width) g.drawImage(ground, x, 196);
  // ground cracks from the Warden's slam
  for (const c of st.cracks) {
    const cr = rng(c.seed); g.fillStyle = `rgba(42,20,8,${Math.min(1, 2 - c.t * 1.25)})`;
    for (let arm = 0; arm < 5; arm++) {
      let x = c.x, y = GROUND + 1; const dir = arm < 2 ? -1 : 1;
      for (let i = 0; i < 8 + cr() * 8; i++) { x += dir * (1 + Math.floor(cr() * 2)); y += Math.floor(cr() * 3) - 1; g.fillRect(x, Math.min(GROUND + 12, Math.max(GROUND - 3, y)), 2, 1); }
    }
  }
  // the deeper the walk, the more the colour drains (the null's pull)
  if (st.depth > 0) { g.fillStyle = `rgba(40,24,64,${st.depth * 0.25})`; g.fillRect(0, 0, W, H); }

  // shadows
  g.fillStyle = "rgba(20,16,30,.35)";
  const shadow = (x, w) => g.fillRect(Math.round(x - w / 2), GROUND - 1, w, 3);

  // hero (walk = a hop every step, dust at the feet)
  const h = st.hero, sh = S[cls];
  let hx = HERO_X + (h.lunge || 0) + Math.round(h.kb || 0), hy = GROUND, frame = h.anim;
  if (st.phase === "walk" && h.anim === "idle" && !st.over) {
    const stepN = Math.floor(t * 4.5), up = stepN % 2;
    hy -= up * 2; frame = up ? (sh.frames.walk ? "walk" : "idle2") : "idle";
    if (stepN !== st.lastStep) { st.lastStep = stepN; if (!up) sfx("step"); }
    if (Math.floor(t * 4.5 * 2) % 4 === 0 && rand() < .3) st.bits.push({ x: hx - 6, y: GROUND - 1, vx: -50, vy: -10, t: 0.9, c: "#a87040" });
  } else if (h.anim === "idle") frame = (Math.floor(t * 2.2) % 2) ? "idle2" : "idle";
  if (h.hp === 0) frame = "recoil";
  shadow(hx, 26);
  draw(sh, frame, hx, hy);

  // swarm
  for (const m of [...st.mites].sort((a, b) => a.y - b.y)) {
    shadow(m.x, 14);
    const wire = m.state === "render" ? { c: "#6ff0f0", a: 1 - m.k / 16 } : null;
    draw(S.mite, m.flash > 0 ? "hurt" : m.anim, m.x - (m.anim === "lunge" ? 4 : 0), m.y, { k: m.k, wire });
  }

  // boss, its telegraph (intent icon + timing bar) and its opening
  const b = st.boss;
  if (b) {
    const bx = b.x - (b.lunge || 0) + Math.round(b.kb || 0);
    shadow(bx, 60);
    let wire = null;
    if (b.state === "render") wire = { c: "#6ff0f0", a: 1 - b.k / 16 };
    else if (b.state === "exposed") wire = { c: "#ffe066", a: 0.75 + 0.25 * Math.sin(t * 18) };
    else if (b.state === "windup") wire = { c: "#ff5040", a: 0.3 + 0.3 * Math.sin(t * 14) };
    else if (b.hp < b.max * 0.3 && b.state !== "die") wire = { c: "#f04ae0", a: 0.35 };
    const jitter = b.state === "windup" && b.wind > 0.7 ? Math.round(Math.sin(t * 60)) : 0;
    draw(S.warden, b.flash > 0 ? "hurt" : b.anim, bx + jitter, GROUND, { k: b.k, wire });
    const top = GROUND - S.warden.h - 22;
    if (b.state === "windup") {
      icon("hammer", b.x - 9, top - 4);
      g.fillStyle = "#2a1408"; g.fillRect(b.x - 22, top + 16, 44, 6);
      g.fillStyle = "#5a1c14"; g.fillRect(b.x - 21, top + 17, 42, 4);
      g.fillStyle = b.wind > 0.75 ? "#ff8040" : "#e8402e"; g.fillRect(b.x - 21, top + 17, Math.round(42 * b.wind), 4);
    } else if (b.state === "exposed") icon("open", b.x - 8, top);
  }

  // shots, shards, nova ring, damage numbers
  for (const s of st.shots) {
    const x = s.x + (s.tx - s.x) * s.t, y = s.y + (s.ty - s.y) * s.t - Math.sin(s.t * Math.PI) * 14;
    g.fillStyle = "#2a1408"; g.fillRect(Math.round(x) - 3, Math.round(y) - 2, 7, 5);
    g.fillStyle = s.crit ? "#ffc53a" : "#9ff6ff"; g.fillRect(Math.round(x) - 2, Math.round(y) - 1, 5, 3);
  }
  for (const p of st.bits) { g.fillStyle = p.c; g.fillRect(Math.round(p.x), Math.round(p.y), 2, 2); }
  // sword arc: a crescent sweeping from over the head down to the front, its tail fading
  for (const a of st.arcs) {
    const p = Math.min(1, a.t / 0.08), fade = a.t > 0.08 ? 1 - (a.t - 0.08) / 0.12 : 1;
    const from = -1.9, to = from + (0.65 + 1.9) * p;
    for (let ang = Math.max(from, to - 1.6); ang <= to; ang += 0.04) {
      const tail = (ang - (to - 1.6)) / 1.6, thick = Math.round(2 + 6 * tail * fade);
      for (let r = 0; r < thick; r++) {
        const rr = 36 - r, x = a.x + Math.cos(ang) * rr, y = a.y + Math.sin(ang) * rr * 0.9;
        g.fillStyle = r === 0 ? "#ffffff" : tail > 0.6 ? "#fff6c8" : "#ffe066";
        if (tail * fade > 0.15) g.fillRect(Math.round(x), Math.round(y), 2, 2);
      }
    }
  }
  for (const p of st.sparks) {
    g.fillStyle = p.c; const s = p.t < p.life * 0.5 ? 2 : 1;
    g.fillRect(Math.round(p.x), Math.round(p.y), s, s);
    if (p.t < 0.08) g.fillRect(Math.round(p.x - p.vx * 0.02), Math.round(p.y - p.vy * 0.02), 1, 1);
  }
  if (st.novaT !== undefined) {
    const r = st.novaT * 700;
    g.strokeStyle = "#fff2c0"; g.lineWidth = 3; g.globalAlpha = 1 - st.novaT * 2;
    g.beginPath(); g.ellipse(HERO_X, GROUND - 20, r, r * 0.35, 0, 0, Math.PI * 2); g.stroke(); g.globalAlpha = 1;
  }

  // the null sits on top of everything that walks out of it
  g.drawImage(nullEdge, 0, 0);
  for (let i = 0; i < 5; i++) {
    const y = Math.floor((t * 40 + i * 57) % H), x = 430 + ((i * 37 + Math.floor(t * 3)) % 50);
    g.fillStyle = "rgba(111,240,240,.5)"; g.fillRect(x, y, 1, 6);
  }
  // dark grass passing in front of everything (the fastest plane)
  const fsx = Math.floor(st.scroll * FRONT);
  for (const p of fgProps) drawProp(imgs.fg, p.x - fsx, H + 6 + p.dy, p.flip);
  for (const n of st.nums) digits(n.text, n.x, n.y - n.t * 34, n.colour, n.t < 0.08 ? n.s + 1 : n.s);
  if (st.flash > 0) { g.fillStyle = "rgba(255,250,235,.35)"; g.fillRect(0, 0, W, H); }

  // blow up 2× (with a shake on the slam)
  const amp = Math.min(1, st.shake * 3);
  const sx = st.shake > 0 ? Math.round((rand() - .5) * 10 * amp) : 0, sy = st.shake > 0 ? Math.round((rand() - .5) * 7 * amp) : 0;
  vg.fillStyle = "#000"; vg.fillRect(0, 0, view.width, view.height);
  vg.drawImage(art, sx * 2, sy * 2, W * 2, H * 2);
}

function loop(now) {
  const dt = Math.min(0.05, (now - last) / 1000); last = now;
  for (let i = 0; i < speed; i++) step(dt);
  render(now / 1000);
  ui();
  requestAnimationFrame(loop);
}

// ------------------------------------------------------------------ controls
$("ability").onclick = ability;
$("nova").onclick = nova;
$("resolve").onclick = () => { speed = speed > 1 ? 1 : 6; $("resolve").classList.toggle("hot", speed > 1); };
$("restart").onclick = reset;
$("mute").onclick = () => { muted = !muted; $("mute").textContent = "Sound: " + (muted ? "off" : "on"); };
const pick = (c) => { cls = c; $("cblade").classList.toggle("hot", c === "blade"); $("cspark").classList.toggle("hot", c === "spark"); reset(); };
$("cblade").onclick = () => pick("blade");
$("cspark").onclick = () => pick("spark");
addEventListener("keydown", (e) => {
  if (e.code === "Space") { e.preventDefault(); ability(); }
  if (e.code === "KeyN") nova();
});

// for the screenshot harness
window.lane = { get st() { return st; }, startPhase, ability, nova, setSpeed: (s) => (speed = s) };

reset();
requestAnimationFrame(loop);
