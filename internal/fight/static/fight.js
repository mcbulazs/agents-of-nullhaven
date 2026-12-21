// The fight page (docs/plans/phase-a.md steps 6 and 8): one card's run with the player's own
// hero, in a very basic lane look (the sprites from the art test, art/). The run (run.js) and
// the engine decide everything; this file only draws them, asks the choices and sends the
// result once. `fight` is the room being fought (null at a choice).
import { DT, CLASSES, POLICIES, canFire, alive, nextSurge, cornerName } from "./engine.js";
import { createRun, runStep, choiceOptions, PICKS } from "./run.js";
import { EPICS, describe, itemChoices } from "./items.js";

const $ = (id) => document.getElementById(id);
const data = JSON.parse($("fight-data").textContent);

// ------------------------------------------------------------------ the stage
// Drawn at 480×270 art pixels, blown up 2× without smoothing; text goes on the big canvas.
const W = 480, H = 270, GROUND = 236, HERO_X = 104, BOSS_X = 372, SCALE = 2;
const view = $("stage");
const vg = view.getContext("2d");
const art = document.createElement("canvas");
art.width = W;
art.height = H;
const g = art.getContext("2d");
vg.imageSmoothingEnabled = false;
g.imageSmoothingEnabled = false;

const load = (src) => new Promise((ok, fail) => { const i = new Image(); i.onload = () => ok(i); i.onerror = fail; i.src = src; });
// relative to this file: its URL carries the version (fight.Version), so a release reloads all
const meta = await (await fetch(new URL("./art/sheets.json", import.meta.url))).json();
const imgs = {};
const wanted = new Set(["blade", "spark", "bow", "warden", "mite", "far", "treeline", "brute", "guardian", "campfire", "shrine"]);
for (const pl of data.places) {
  wanted.add(pl.far);
  if (pl.sprite) wanted.add(pl.sprite);
}
for (const k of wanted) imgs[k] = await load(new URL(`./art/${k}.png`, import.meta.url).href);

const canvasOf = (w, h) => { const c = document.createElement("canvas"); c.width = w; c.height = h; return c; };

function sheet(key) {
  const m = meta[key], names = meta._frames[key] || meta._frames.hero;
  const frames = {};
  names.forEach((n, i) => {
    const c = canvasOf(m.w, m.h);
    const cg = c.getContext("2d");
    cg.drawImage(imgs[key], i * m.w, 0, m.w, m.h, 0, 0, m.w, m.h);
    frames[n] = c;
  });
  return { ...m, frames };
}
const SHEETS = { blade: sheet("blade"), spark: sheet("spark"), bow: sheet("bow"), warden: sheet("warden"), mite: sheet("mite"),
  brute: sheet("brute"), guardian: sheet("guardian") };
for (const pl of data.places) if (pl.sprite && !SHEETS[pl.sprite]) SHEETS[pl.sprite] = sheet(pl.sprite);

function sprite(sh, frame, x, y, o = {}) {
  const c = sh.frames[frame] || sh.frames.idle;
  g.save();
  g.globalAlpha = o.alpha ?? 1;
  if (o.flip) {
    g.translate(Math.round(x), 0);
    g.scale(-1, 1);
    g.drawImage(c, Math.round(-sh.ax), Math.round(y - sh.ay));
  } else g.drawImage(c, Math.round(x - sh.ax), Math.round(y - sh.ay));
  g.restore();
}

// the ground strip from the art test: grass, a dirt path (the lane), darker grass in front
function rng(seed) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}
const ground = canvasOf(160, H - 196);
{
  const gg = ground.getContext("2d"), r = rng(7), px = (c, x, y, w = 1, h = 1) => { gg.fillStyle = c; gg.fillRect(x, y, w, h); };
  px("#4f8a2e", 0, 0, 160, 18); px("#3f7426", 0, 10, 160, 8);
  for (let x = 0; x < 160; x++) { const h = 2 + Math.floor(r() * 5); px(r() < 0.5 ? "#6aa33a" : "#8bc34a", x, 6 - h, 1, h); }
  px("#8a5a32", 0, 18, 160, 30); px("#6e4526", 0, 18, 160, 2); px("#a87040", 0, 30, 160, 1);
  for (let i = 0; i < 40; i++) { const x = Math.floor(r() * 158), y = 21 + Math.floor(r() * 24); px("#5c4a52", x, y, 2, 1); px("#7d6a6e", x, y - 1, 1, 1); }
  for (let i = 0; i < 90; i++) px(r() < 0.5 ? "#a87040" : "#76492a", Math.floor(r() * 160), 20 + Math.floor(r() * 27));
  px("#2f5a1e", 0, 48, 160, H - 196 - 48);
  for (let x = 0; x < 160; x++) { const h = 2 + Math.floor(r() * 6); px(r() < 0.5 ? "#3f7426" : "#4f8a2e", x, 48 - h + 2, 1, h); }
  for (let i = 0; i < 12; i++) { const x = Math.floor(r() * 156), y = 52 + Math.floor(r() * 16); px("#e8d36a", x, y); px("#f0f0e0", x + 2, y + 1); }
}

function backdrop() {
  const far = imgs[place.far] || imgs.far;
  for (let x = 0; x < W; x += far.width) g.drawImage(far, x, -4);
  // the green treeline belongs to the meadow; the other regions' paintings have their own
  if (place.far === "far") for (let x = 0; x < W; x += imgs.treeline.width) g.drawImage(imgs.treeline, x, 199 - imgs.treeline.height);
  for (let x = 0; x < W; x += ground.width) g.drawImage(ground, x, 196);
  // the null: the right edge dithers into nothing
  const nul = g.createLinearGradient(W - 90, 0, W, 0);
  nul.addColorStop(0, "rgba(10,8,16,0)");
  nul.addColorStop(1, "rgba(10,8,16,0.92)");
  g.fillStyle = nul;
  g.fillRect(W - 90, 0, 90, H);
}

// ------------------------------------------------------------------ the fight
let run = null;
let fight = null;
let fadeAt = 0; // a new room fades in
let roomLabel = "";
// the fight log entry, sent with the result: what the hero brought, each room, the choices
// and the result; no name, no card, no time of day (the server keeps it anonymously)
let entry = null;
const frac = (h) => Math.round((100 * Math.max(0, h.hp)) / h.maxHp) / 100;
let auto = false;
let pendingFire = false;
let acc = 0;
let lastTs = 0;
let endAt = 0;
let sent = false;
let fx = []; // floating texts, in art pixels: {text, x, y, color, size, born, life}
let banner = null;
const flash = new Map();
const anim = { attack: 0, ability: 0, hurt: 0, slam: 0, bossDead: 0 };
const RESOLVE_SPEED = 12;

const hero = { ...data.hero, stance: "steady", items: data.hero.items, passives: data.hero.passives || [] };
const cls = CLASSES[hero.cls];
let place = data.places[0];
let maxPotions = 2;

// Where to fight: the top region, the one below (easier, weaker loot) or the gatekeeper.
const LABEL = { top: (p) => p.region, below: (p) => `${p.region} (easier)`, gate: (p) => `Challenge ${p.gate}` };
const TWIST = { swarm: "a pack on the way", boss: "a sentinel on the way", explore: "a fork on the way", waves: "an extra wave" };
function choosePlace(p) {
  place = p;
  for (const b of $("places").querySelectorAll("button")) b.classList.toggle("primary", b.dataset.place === p.place);
  $("hint").textContent = hintFor(p);
}
function hintFor(p) {
  if (p.place === "gate") return `The gatekeeper of ${p.region}, a Boss at level ${p.level}: beat it and the next region opens. Losing only spends the card.`;
  const fresh = data.xp.into < data.xp.need / 3;
  const lvl = `Enemies at level ${p.level}${p.place === "below" ? ", loot to match" : ""}` +
    (fresh ? " (still weak: you just levelled up). " : data.xp.into >= (2 * data.xp.need) / 3 ? " (they've caught up: level up soon). " : ". ");
  const twist = data.twist ? ` Twist: ${TWIST[data.twist]}.` : "";
  const how = {
    boss: `One real choice: when to fire ${cls.ability}. Into the wind-up it interrupts the slam; into the exposed boss it hits hard; into the shield it's wasted.`,
    swarm: "One real choice: when to use the Nova (once a fight). Packs are announced; the horde comes last.",
    explore: `Three forks: pick a door at each (rest, a shrine's blessing, an ambush, a shortcut), then the guardian. HP carries over; fire ${cls.ability} against the guardian as against a boss.`,
    waves: "Four waves, HP carried over; the brutes wind up heavy blows. Between waves pick 1 of 3 buffs. The Nova comes back each wave.",
  };
  return lvl + how[p.fight] + twist;
}
for (const p of data.places) {
  const b = document.createElement("button");
  b.type = "button";
  b.className = "plain";
  b.dataset.place = p.place;
  b.textContent = LABEL[p.place](p);
  b.onclick = () => choosePlace(p);
  $("places").appendChild(b);
}

choosePlace(place);

$("start").onclick = () => {
  hero.stance = document.querySelector('input[name="stance"]:checked')?.value || "steady";
  const gate = place.place === "gate";
  run = createRun({ seed: data.seed, kind: place.fight, twist: gate ? "" : data.twist, gate, hero: { ...hero, level: data.xp.level },
    difficulty: place.difficulty, sprite: place.sprite, name: place.gate });
  maxPotions = run.carry.potions;
  entry = {
    v: 1, kind: place.fight, twist: run.twist, place: place.place, region: place.index, enemyLevel: place.level,
    cls: hero.cls, level: data.xp.level, corner: cornerName(hero.x, hero.y), stance: hero.stance,
    passives: hero.passives, items: (hero.items || []).map((it) => ({ slot: it.slot, rarity: it.rarity, effect: it.effect, stats: it.stats })),
    rooms: [], picks: [], resolved: null,
  };
  handleEvents(run.events);
  enter();
  $("places").hidden = true;
  $("setup").hidden = true;
  $("controls").hidden = false;
};
$("fire").onclick = () => (pendingFire = true);
$("resolve").onclick = resolveNow;
for (const id of ["fire", "resolve"]) {
  $(id).tabIndex = -1;
  $(id).addEventListener("mouseup", () => $(id).blur());
}
document.addEventListener("keydown", (e) => {
  if (!run || run.over || e.repeat) return;
  if (e.code === "Space" && fight) {
    e.preventDefault();
    pendingFire = true;
  } else if (e.key === "r" || e.key === "R") resolveNow();
});

function resolveNow() {
  if (!run || run.over) return;
  auto = true;
  if (entry && entry.resolved === null) entry.resolved = { room: entry.rooms.length, t: Math.round(run.t) };
  $("resolve").disabled = true;
  banner = { text: "Resolving…", color: "#8b91a1", born: performance.now() };
}

function addFx(text, x, y, color, size = 8, life = 900) {
  fx.push({ text, x: x + (Math.random() - 0.5) * 10, y, color, size, born: performance.now(), life });
}

function enemyPos(e, i) {
  const col = Math.floor(i / 4), row = i % 4;
  let x = 168 + col * 24 + (row % 2) * 10 + row * 4;
  const y = GROUND - row * 7;
  const age = fight.t - e.born;
  if (age < 1) x += (1 - age) * 250; // out of the null
  return { x, y };
}

function targetPos(id) {
  if (id === "boss") return { x: BOSS_X - 10, y: GROUND - 60 };
  if (!fight?.swarm) return { x: 200, y: GROUND - 15 };
  const list = fight.swarm.enemies.filter((e) => !e.dead || e.id === id);
  const i = list.findIndex((e) => e.id === id);
  if (i < 0) return { x: 200, y: GROUND - 15 };
  const p = enemyPos(list[i], i);
  return { x: p.x, y: p.y - 12 };
}

function handleEvents(events) {
  const now = performance.now();
  for (const e of events) {
    switch (e.type) {
      case "hit": {
        const p = targetPos(e.target);
        const color = e.ability || e.skill ? "#f0b429" : e.crit ? "#ffd27a" : "#e4e6ec";
        addFx(String(e.amount) + (e.crit ? "!" : ""), p.x, p.y - 14, color, e.ability ? 12 : 8);
        flash.set(e.target, now);
        if (e.ability || e.skill) anim.ability = now;
        else anim.attack = now;
        break;
      }
      case "hurt":
        addFx("−" + e.amount, HERO_X, GROUND - 80, "#e05656", e.from === "slam" ? 13 : 8);
        anim.hurt = now;
        if (e.from === "slam") anim.slam = now;
        break;
      case "dodge":
        addFx("dodge", HERO_X, GROUND - 80, "#8b91a1", 7);
        break;
      case "heal":
        addFx(`+${e.amount} ${e.why}`, HERO_X, GROUND - 90, "#4caf7d", 8, 1300);
        break;
      case "ability":
        if (e.tag) banner = { text: e.tag, color: e.tag === "Blocked" ? "#4fc3d9" : "#f0b429", born: now };
        break;
      case "skill":
        addFx(cls.ability, HERO_X + 30, GROUND - 95, "#f0b429", 7);
        break;
      case "say":
        banner = { text: e.text, color: e.who === "boss" ? "#e05656" : "#f0b429", born: now };
        break;
      case "phase":
        if (e.phase === "windup") addFx("winding up…", BOSS_X, GROUND - 125, "#ff8c42", 8, 1200);
        if (e.phase === "shield") addFx("shield", BOSS_X, GROUND - 125, "#4fc3d9", 8, 1200);
        if (e.phase === "exposed") addFx("open!", BOSS_X, GROUND - 125, "#f0d264", 8, 1200);
        break;
      case "kill":
        if (e.target === "boss") anim.bossDead = now;
        break;
      case "end":
        // a won run ends twice (its last room, then the run): the room is logged once
        if (fight && entry?.rooms.length && entry.rooms[entry.rooms.length - 1].fired0 !== undefined) {
          const r = entry.rooms[entry.rooms.length - 1];
          Object.assign(r, { hpOut: frac(fight.hero), t: Math.round(fight.t), fired: fight.hero.fired - r.fired0, win: !!e.win,
            potionsLeft: fight.hero.potions });
          delete r.fired0;
        }
        if (!run.over) { // a room of the run is cleared; the next one comes
          addFx("cleared", HERO_X, GROUND - 100, "#4caf7d", 9, 1200);
          break;
        }
        if (endAt) break;
        banner = { text: e.win ? "Victory" : e.why === "time" ? "Out of time" : "Defeated", color: e.win ? "#4caf7d" : "#e05656", born: now };
        endAt = now;
        break;
      case "door":
        entry?.picks.push(`door:${e.kind}`);
        break;
      case "room":
        entry?.rooms.push({ label: e.label, kind: e.kind, hpIn: frac(run.room.hero), fired0: run.room.hero.fired });
        roomLabel = e.label;
        fadeAt = now;
        if (e.label) banner = { text: e.label, color: "#c9ccd6", born: now };
        break;
      case "buff":
        entry?.picks.push(`${e.why.toLowerCase()}:${e.key}`);
        addFx(`${e.name}!`, HERO_X, GROUND - 105, "#c58cff", 9, 1500);
        break;
    }
  }
}

const since = (t0, now, dur) => (t0 && now - t0 < dur ? (now - t0) / dur : -1);

function drawHero(now) {
  const h = fight.hero;
  let frame = Math.floor(now / 500) % 2 ? "idle2" : "idle";
  const at = since(anim.attack, now, 260), ab = since(anim.ability, now, 420), hu = since(anim.hurt, now, 240);
  if (h.hp <= 0) frame = "hurt";
  else if (ab >= 0) frame = ab < 0.35 ? "windup" : ab < 0.7 ? "strike" : "follow";
  else if (at >= 0) frame = at < 0.5 ? "strike" : "follow";
  else if (hu >= 0) frame = hu < 0.4 ? "hurt" : "recoil";
  const lean = at >= 0 ? Math.sin(at * Math.PI) * 6 : 0;
  sprite(SHEETS[hero.cls], frame, HERO_X + lean, GROUND, { alpha: h.hp <= 0 ? 0.5 : 1 });
}

const bossSheet = () => SHEETS[fight?.sprite] || SHEETS.warden;
const bossName = () => fight?.name || "Null Warden";

function drawBoss(now) {
  const b = fight.boss;
  const dead = b.hp <= 0;
  const k = dead ? Math.min(1, (now - (anim.bossDead || now)) / 1200) : 0;
  let frame = Math.floor(now / 600) % 2 ? "idle2" : "idle";
  if (b.phase === "windup") frame = "windup";
  else if (b.phase === "exposed") frame = "exposed";
  if (since(anim.slam, now, 500) >= 0) frame = "slam";
  if (since(flash.get("boss") || 0, now, 70) >= 0) frame = "hurt"; // the sheet's flash frame
  if (b.phase === "exposed" && !dead) { // a yellow crack glow
    g.fillStyle = "rgba(240, 210, 100, 0.18)";
    g.beginPath();
    g.ellipse(BOSS_X, GROUND - 55, 60, 62, 0, 0, Math.PI * 2);
    g.fill();
  }
  sprite(bossSheet(), frame, BOSS_X, GROUND, { alpha: 1 - k });
  if (b.phase === "shield" && !dead) { // a cyan hex shield
    g.strokeStyle = "rgba(79, 195, 217, 0.8)";
    g.lineWidth = 2;
    g.beginPath();
    for (let i = 0; i <= 6; i++) {
      const a = (Math.PI / 3) * i + Math.PI / 6;
      const x = BOSS_X + Math.cos(a) * 62, y = GROUND - 56 + Math.sin(a) * 62;
      if (i) g.lineTo(x, y); else g.moveTo(x, y);
    }
    g.stroke();
  }
}

function drawSwarm(now) {
  const list = fight.swarm.enemies.filter((e) => !e.dead);
  const items = list.map((e, i) => ({ e, i, p: enemyPos(e, i) })).sort((a, b) => a.p.y - b.p.y);
  for (const { e, i, p } of items) {
    const hit = since(flash.get(e.id) || 0, now, 70) >= 0;
    if (e.brute) { // a brute: winds up (shown), then slams
      const bf = hit ? "hurt" : e.recover > 0 ? "slam" : e.winding ? "windup" : (Math.floor(now / 500) + i) % 2 ? "idle2" : "idle";
      sprite(SHEETS.brute, bf, p.x + 8, p.y);
      continue;
    }
    const frame = hit ? "hurt" : e.recover > 0 ? "lunge" : (Math.floor(now / 400) + i) % 2 ? "idle2" : "idle";
    sprite(SHEETS.mite, frame, p.x, p.y);
  }
}

// ------------------------------------------------------------------ text and bars (big canvas)
function outlined(text, x, y, color, size = 14, align = "center") {
  vg.font = `bold ${size}px system-ui, sans-serif`;
  vg.textAlign = align;
  vg.lineWidth = 4;
  vg.lineJoin = "round";
  vg.strokeStyle = "#0e1016";
  vg.strokeText(text, x, y);
  vg.fillStyle = color;
  vg.fillText(text, x, y);
}

function bar(x, y, w, h, frac, color, back = "#2a2f3b") {
  vg.fillStyle = back;
  vg.fillRect(x, y, w, h);
  vg.fillStyle = color;
  vg.fillRect(x, y, w * Math.max(0, Math.min(1, frac)), h);
}

function overlay(now) {
  const h = fight ? fight.hero : run.carry;
  const hx = HERO_X * SCALE, gy = GROUND * SCALE;
  bar(hx - 50, gy - 170, 100, 9, h.hp / h.maxHp, h.hp < 0.3 * h.maxHp ? "#e05656" : "#4caf7d");
  outlined(`${Math.max(0, Math.ceil(h.hp))} / ${h.maxHp}`, hx, gy - 176, "#e4e6ec", 12);
  for (let i = 0; i < maxPotions; i++) {
    vg.fillStyle = i < h.potions ? "#4caf7d" : "#2a2f3b";
    vg.beginPath();
    vg.arc(hx + 64 + i * 14, gy - 165, 5, 0, Math.PI * 2);
    vg.fill();
  }
  if (run.kind !== "boss" && run.kind !== "swarm" || run.twist) {
    outlined(`${roomLabel || "On the way"}`, view.width / 2, 22, "#8b91a1", 12);
  }
  if (!fight) {
    // a choice: the doors (or the shrine) wait on the right
    outlined(run.choice?.type === "buff" ? "Pick a buff for the rest of the run" : "A fork: pick a door", view.width / 2, 70, "#e4e6ec", 16);
  } else {
    const charge = fight.kind === "swarm" && fight.swarm.novaUsed ? 0 : h.charge;
    bar(hx - 50, gy + 10, 100, 7, charge, canFire(fight) ? "#f0b429" : "#a07a20");
  }
  for (const e of fight?.swarm?.enemies || []) {
    if (!e.brute || e.dead || !e.winding) continue;
    const list = fight.swarm.enemies.filter((x) => !x.dead);
    const p = enemyPos(e, list.indexOf(e));
    outlined("!", (p.x + 8) * SCALE, (p.y - 70) * SCALE, "#ff8c42", 26);
  }

  if (!fight) {
    // nothing to fight here
  } else if (fight.kind === "boss") {
    const b = fight.boss, bx = BOSS_X * SCALE;
    bar(bx - 150, 18, 300, 12, b.hp / b.maxHp, b.enraged ? "#e05656" : "#c0392b");
    outlined(`${bossName()} · ${Math.max(0, Math.ceil(b.hp))} / ${b.maxHp}${b.enraged ? " · ENRAGED" : ""}`, bx, 48, "#e4e6ec", 12);
    if (b.phase === "windup" && b.hp > 0) {
      const k = 1 - b.timer / b.phaseLen;
      outlined("!", bx, gy - 270, "#ff8c42", 40);
      bar(bx - 60, gy - 258, 120, 6, k, "#ff8c42");
      outlined(`fire now to interrupt?`, bx, gy - 300, "#ffb27a", 13);
    }
  } else {
    const sw = fight.swarm;
    const left = sw.spawns.length - sw.next + alive(fight);
    const size = (k) => sw.spawns.filter((p) => p.surge === k).length;
    const s = nextSurge(fight);
    // the announced groups still to come: packs, and the horde last (in a full Swarm)
    const name = (k) => (k === sw.surges.length - 1 && sw.surges.length > 1 ? "horde" : "pack");
    const future = sw.surges.map((t, k) => ({ t, k })).filter((f) => f.t > fight.t);
    vg.fillStyle = "rgba(14,16,22,0.7)";
    vg.fillRect(0, 0, 320, 64);
    outlined(`${left} enemies left`, 12, 22, "#c9ccd6", 13, "left");
    if (sw.surges.length) {
      outlined(future.length ? `still to come: ${future.map((f) => `a ${name(f.k)} of ${size(f.k + 1)}`).join(", then ")}` : `the ${name(sw.surges.length - 1)} is here`,
        12, 40, "#8b91a1", 12, "left");
    }
    if (s !== null && s < 8 && future.length) outlined(`${name(future[0].k) === "horde" ? "Horde" : "Pack"} in ${Math.ceil(s)}s`, 12, 58, "#f0b429", 13, "left");
  }

  fx = fx.filter((f) => now - f.born < f.life);
  for (const f of fx) {
    const k = (now - f.born) / f.life;
    vg.globalAlpha = 1 - k * k;
    outlined(f.text, f.x * SCALE, (f.y - k * 20) * SCALE, f.color, f.size * SCALE);
  }
  vg.globalAlpha = 1;
  if (fadeAt && now - fadeAt < 500) { // the next room fades in
    vg.fillStyle = `rgba(10,8,16,${1 - (now - fadeAt) / 500})`;
    vg.fillRect(0, 0, view.width, view.height);
  }
  if (banner && now - banner.born < 1600) {
    const k = (now - banner.born) / 1600;
    vg.globalAlpha = 1 - k * k;
    outlined(banner.text, view.width / 2, 110, banner.color, 30);
    vg.globalAlpha = 1;
  }
}

function hud() {
  const b = $("fire");
  $("status").textContent = `${run.t.toFixed(0)}s`;
  if (!fight) {
    b.textContent = "…";
    b.disabled = true;
    return;
  }
  const h = fight.hero;
  const ready = canFire(fight) && !auto;
  if (fight.kind === "boss") b.textContent = ready ? `${cls.ability} (Space)` : `${cls.ability} ${Math.floor(h.charge * 100)}%`;
  else b.textContent = fight.swarm.novaUsed ? "Nova used" : ready ? "Nova (Space)" : `Nova ${Math.floor(h.charge * 100)}%`;
  b.disabled = !ready;
}

// After each step: a new room is drawn, a choice shows its doors or buffs.
function enter() {
  if (run.room !== fight) fight = run.room;
  const c = run.choice;
  $("choice").hidden = !c || auto || run.over;
  if (!c || auto) return;
  if ($("options").dataset.at === String(run.i)) return; // already showing
  $("options").dataset.at = String(run.i);
  $("choicetext").textContent = c.type === "buff" ? "Pick one buff (it lasts for the rest of the run):" : "A fork in the way. Pick a door:";
  $("options").replaceChildren(...choiceOptions(run).map((o, k) => {
    const b = document.createElement("button");
    b.type = "button";
    const name = document.createElement("b");
    name.textContent = o.name;
    const what = document.createElement("span");
    what.textContent = o.about;
    b.append(name, what);
    b.onclick = () => pick(k);
    return b;
  }));
}

function pick(k) {
  if (!run.choice) return;
  runStep(run, { pick: k });
  handleEvents(run.events);
  enter();
}

// the scene while a choice waits: two doors with what is behind them, or a shrine
function drawChoice(now) {
  const c = run.choice;
  if (!c) return;
  if (c.type === "buff") {
    g.drawImage(imgs.shrine, 300 - imgs.shrine.width / 2, GROUND - imgs.shrine.height + 4);
    return;
  }
  c.doors.forEach((d, k) => {
    const x = 290 + k * 90;
    g.fillStyle = "#1a1622";
    g.fillRect(x - 22, GROUND - 74, 44, 74);
    g.beginPath();
    g.arc(x, GROUND - 74, 22, Math.PI, 0);
    g.fill();
    g.strokeStyle = "#6b5a46";
    g.lineWidth = 3;
    g.strokeRect(x - 22, GROUND - 74, 44, 74);
    if (d.kind === "rest") g.drawImage(imgs.campfire, x - imgs.campfire.width / 2, GROUND - imgs.campfire.height);
    if (d.kind === "shrine") g.drawImage(imgs.shrine, x - 18, GROUND - 40, 36, 36);
    if (d.kind === "ambush") for (let i = 0; i < 3; i++) sprite(SHEETS.mite, (Math.floor(now / 400) + i) % 2 ? "idle2" : "idle", x - 12 + i * 12, GROUND - (i % 2) * 4, { alpha: 0.85 });
    if (d.kind === "shortcut") {
      g.fillStyle = "#f0d264";
      g.fillRect(x - 12, GROUND - 40, 18, 6);
      g.beginPath();
      g.moveTo(x + 6, GROUND - 46);
      g.lineTo(x + 16, GROUND - 37);
      g.lineTo(x + 6, GROUND - 28);
      g.fill();
    }
  });
}

function render(now) {
  backdrop();
  if (run) {
    if (fight?.kind === "boss") drawBoss(now);
    else if (fight) drawSwarm(now);
    else drawChoice(now);
    if (fight) drawHero(now);
    else sprite(SHEETS[hero.cls], Math.floor(now / 500) % 2 ? "idle2" : "idle", HERO_X, GROUND);
  } else {
    // before the fight: the hero waits, the enemy shows at the null's edge
    sprite(SHEETS[hero.cls], Math.floor(now / 500) % 2 ? "idle2" : "idle", HERO_X, GROUND);
    if (place.fight === "boss") sprite(SHEETS[place.sprite] || SHEETS.warden, "idle", BOSS_X, GROUND, { alpha: place.place === "gate" ? 0.85 : 0.5 });
    else if (place.fight === "explore") sprite(SHEETS.guardian, "idle", BOSS_X + 20, GROUND, { alpha: 0.45 });
    else {
      for (let i = 0; i < 3; i++) sprite(SHEETS.mite, "idle", 400 + i * 18, GROUND - (i % 2) * 6, { alpha: 0.5 });
      if (place.fight === "waves") sprite(SHEETS.brute, "idle", 440, GROUND, { alpha: 0.45 });
    }
  }
  vg.clearRect(0, 0, view.width, view.height);
  vg.drawImage(art, 0, 0, W * SCALE, H * SCALE);
  if (run) overlay(now);
  else outlined(`${data.hero.name}'s ${cls.name} · level ${data.xp.level}`, HERO_X * SCALE, 40, "#e4e6ec", 14);
}

function frame(ts) {
  const dt = Math.min(0.1, (ts - lastTs) / 1000 || 0);
  lastTs = ts;
  if (run && !run.over) {
    if (run.choice) {
      acc = 0;
      if (auto) pick(PICKS.resolve(run)); // Resolve takes the hero's own default
    } else {
      acc += dt * (auto ? RESOLVE_SPEED : 1);
      while (acc >= DT && !run.over && !run.choice) {
        acc -= DT;
        const fire = auto ? POLICIES.resolve(fight) : pendingFire;
        pendingFire = false;
        runStep(run, { fire });
        handleEvents(run.events);
        enter();
      }
    }
  }
  render(ts);
  if (run) hud();
  if (run && run.over && endAt && ts - endAt > 1200 && !sent) {
    sent = true;
    afterFight();
  }
  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);

// ------------------------------------------------------------------ after the fight
async function send(win, item) {
  const res = await fetch(`/hero/fight/${data.card}/result`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ win, item: item || null, place: place.place, index: place.index, log: logEntry(win, item) }),
  });
  if (res.redirected) throw new Error("you were signed out: sign in again"); // the login ran out
  if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || `error ${res.status}`);
  return res.json();
}

// the entry as sent: the result, and on a win the loot taken (or "keep")
function logEntry(win, item) {
  if (!entry) return null;
  return { ...entry, win, t: Math.round(run.t), hpEnd: frac(run.carry), rooms: entry.rooms.map(({ fired0, ...r }) => r),
    loot: win ? (item ? { slot: item.slot, rarity: item.rarity, effect: item.effect } : "keep") : null };
}

function saved(r) {
  $("saved").textContent = (r.opened ? `Region opened: ${r.opened}! ` : "") +
    (r.levelUp ? `Level up: your hero is level ${r.level}!` : `+${r.xp} XP · level ${r.level} (${r.into} / ${r.need} to the next)`);
  $("back").hidden = false;
}

function failed(err) {
  $("saved").textContent = `Couldn't save the result (${err.message}). Reload the page to fight this card again.`;
  $("back").hidden = false;
}

function afterFight() {
  const win = run.win;
  $("controls").hidden = true;
  $("choice").hidden = true;
  $("after").hidden = false;
  if (!win) {
    $("aftertext").textContent = `Defeated. The card is spent: half XP (+${data.rules.loss}), no loot. Nothing else is lost.`;
    send(false).then(saved, failed);
    return;
  }
  // loot rolls at the enemies' level: better in the top region and from a gatekeeper
  $("aftertext").textContent = `Victory in ${run.t.toFixed(0)}s: +${data.rules.win} XP` +
    (place.place === "gate" ? `, and ${place.gate} is beaten.` : ".") + " Pick one item to keep:";
  const choices = itemChoices((data.seed ^ 0x9e3779b9) >>> 0, hero.cls, place.level);
  const loot = $("loot");
  for (const it of choices) {
    const b = document.createElement("button");
    b.type = "button";
    const old = (hero.items || []).find((o) => o.slot === it.slot);
    const tag = document.createElement("span");
    tag.className = `r-${it.rarity}`;
    tag.textContent = `${it.rarity}${it.effect ? " · " + EPICS[it.effect].kind : ""} · ${it.slot}`;
    const name = document.createElement("b");
    name.textContent = it.name;
    const what = document.createElement("span");
    const dup = it.effect && (hero.items || []).some((o) => o.effect === it.effect && o.slot !== it.slot);
    what.textContent = describe(it).join(", ") + (dup ? ` · stacks with your other ${EPICS[it.effect].name}` : "");
    // what the hero wears in that slot now: on hover (always shown on touch screens)
    const now = document.createElement("span");
    now.className = "now";
    if (old) {
      const on = document.createElement("span");
      on.className = `r-${old.rarity}`;
      on.textContent = old.name;
      now.append("Now: ", on, ` · ${old.rarity} · ${describe(old).join(", ")}`);
    } else now.textContent = `Now: nothing in the ${it.slot} slot`;
    b.append(tag, name, what, now);
    b.onclick = () => {
      for (const x of loot.querySelectorAll("button")) x.disabled = true;
      b.classList.add("primary");
      send(true, it).then(saved, failed);
    };
    loot.appendChild(b);
  }
  // or keep what the hero has: the win and its XP count all the same
  const skip = document.createElement("button");
  skip.type = "button";
  skip.className = "plain";
  const sb = document.createElement("b");
  sb.textContent = "Keep my items";
  const ss = document.createElement("span");
  ss.textContent = "take no new item; the win and its XP count all the same";
  skip.append(sb, ss);
  skip.onclick = () => {
    for (const x of loot.querySelectorAll("button")) x.disabled = true;
    send(true, null).then(saved, failed);
  };
  loot.appendChild(skip);
}
