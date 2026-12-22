// The live fight test's page. The receiver (live/server.js) decides everything; this plays the
// beats it sends, one after another, on the lane. After an absence it sums up instead.
import { PLACES, TRAITS, HOUSES, SLOTS, PUSHES } from "./pushes.js";
import { W, H, GROUND, HERO_X, view, vg, art, g, imgs, S, sfx, mute, canvasOf, draw, ground, DISTANT, MID, FRONT, midProps, fgProps, drawProp, nullEdge, digits, icon } from "./stage.js";

const $ = (id) => document.getElementById(id), rand = Math.random, FOE_X = 300, KEY = "aon-live-seen";
let state = null, seen = Number(localStorage.getItem(KEY)) || 0, queue = [], missed = [], replaying = false;
let cur = { place: 0, push: 0, hp: 100, max: 100, foe: 100, open: false };
const fx = { nums: [], sparks: [], bits: [], arcs: [], shake: 0, freeze: 0, flash: 0, scroll: 0, walk: 0, aura: 0, weak: false };
const hero = { anim: "idle", at: 0, x: 0, down: 0, wantDown: false, back: 0, glow: 0 };
const foe = { anim: "idle", at: 0, lunge: 0, kb: 0, k: 16, want: 16, flash: 0, dead: false };

// ------------------------------------------------------------------ beats
const SAY = {
  arrive: () => `Maren reaches ${PLACES[cur.place].name}.`,
  out: (b) => `Push ${b.push} of ${PUSHES}: Maren goes in.`,
  look: () => "Looks for a weak spot.", other: () => "Circles, shield up.", quiet: () => "Gathers strength.",
  strike: () => "Strikes.", ally: () => "An ally strikes beside Maren.", blow: () => "The enemy hits back.",
  fall: () => "Knocked down!", stumble: () => "Tries to get up, and slips.", rise: () => "Back up, and angry.",
  last: () => "The last blow of this push.", rest: () => "Hot broth by the fire.", home: () => "Back at the fire until your Claude's next turn.",
  won: () => `${PLACES[cur.place].name} is taken!`, lost: () => "Beaten back. The place stays with the enemy.",
};
const TIME = { arrive: 2600, out: 700, look: 800, other: 500, quiet: 900, strike: 650, ally: 750, blow: 750, fall: 1500, stumble: 700, rise: 1000, last: 1300, rest: 800, home: 700, won: 3000, lost: 3000 };

const sparks = (x, y, n, c, dir = -1) => { for (let i = 0; i < n; i++) { const a = rand() * 2 - 1, v = 60 + rand() * 140; fx.sparks.push({ x, y, vx: dir * v * (0.4 + rand() * 0.6), vy: a * v - 40, t: 0, life: 0.2 + rand() * 0.25, c: c[i % c.length] }); } };
const num = (n, x, y, colour, s = 3) => { if (Math.round(n) > 0) fx.nums.push({ text: String(Math.round(n)), x: x + (rand() - 0.5) * 12, y, t: 0, colour, s }); };
const anim = (o, a) => { o.anim = a; o.at = 0; };
const later = []; // {t, f}: small delays inside a beat, on the fight's own clock
const after = (t, f) => later.push({ t, f });

function banner(text, ms = 1300) { const b = $("banner"); b.textContent = text; b.classList.add("on"); clearTimeout(banner.t); banner.t = setTimeout(() => b.classList.remove("on"), ms); }

function swing(b, big) {
  fx.weak = false;
  after(0.14, () => {
    anim(hero, "strike"); hero.x = big ? 150 : 128; fx.arcs.push({ x: HERO_X + hero.x + 22, y: GROUND - 34, t: 0 }); sfx("swing");
    anim(foe, "hurt"); foe.kb += big ? 14 : 5; fx.freeze = big ? 0.14 : 0.05; if (big) { fx.flash = 0.08; fx.shake = 0.25; }
    sparks(FOE_X - 14, GROUND - 48, big ? 22 : 9, ["#fff6c8", "#ffe066", "#ffffff"]);
    num(b.n, FOE_X, GROUND - 92, big ? "#ffc53a" : "#fff2c0", big ? 5 : 3); sfx(big ? "crit" : "hit"); show(b);
  });
  after(big ? 0.4 : 0.3, () => anim(hero, "follow"));
  after(big ? 0.6 : 0.45, () => { anim(hero, "idle"); hero.x = 70; });
  anim(hero, "windup"); hero.x = 90; hero.glow = 0;
}

const DO = {
  arrive() { foe.dead = false; foe.k = 0; foe.want = 0; fx.walk = 1.8; hero.x = 0; hero.wantDown = false; hero.glow = 0; after(1.7, () => { foe.want = 16; sfx("bossEmerge"); }); banner(PLACES[cur.place].name, 2000); },
  out(b) { hero.x = 70; banner(`Push ${b.push} of ${PUSHES}`, 900); },
  look() { fx.weak = true; hero.x = 50; sfx("emerge"); },
  other() { hero.x = 60; },
  quiet() { hero.glow = 1; fx.aura = 0.9; },
  strike(b) { swing(b, false); },
  ally(b) { swing(b, false); fx.bits.push({ x: 0, y: GROUND - 50, vx: 620, vy: 0, t: 0.75, c: "#9ff6ff", bolt: true }); sfx("bolt"); },
  last(b) { swing(b, true); },
  blow(b) {
    anim(foe, "windup");
    after(0.22, () => { anim(foe, "slam"); foe.lunge = 60; });
    after(0.3, () => { if (!hero.wantDown) anim(hero, "hurt"); num(b.n, HERO_X + hero.x, GROUND - 84, "#ff8070"); sparks(HERO_X + hero.x + 8, GROUND - 38, 6, ["#ff8070", "#ffffff"], 1); fx.shake = 0.12; sfx("hurt"); show(b); });
    after(0.5, () => { anim(foe, "idle"); foe.lunge = 0; if (hero.anim === "hurt") anim(hero, "idle"); });
  },
  fall(b) {
    anim(foe, "windup"); sfx("windup", 0.4);
    after(0.4, () => { anim(foe, "slam"); foe.lunge = 100; });
    after(0.5, () => { hero.wantDown = true; hero.x = 20; fx.shake = 0.5; fx.freeze = 0.12; fx.flash = 0.06; num(b.n, HERO_X + 40, GROUND - 60, "#ff5040", 5); sparks(HERO_X + 50, GROUND - 20, 24, ["#ff8070", "#ffffff", "#a87040"], 1); sfx("slam"); banner("Knocked down!"); show(b); });
    after(0.8, () => { anim(foe, "idle"); foe.lunge = 0; });
  },
  stumble() { fx.shake = 0.15; sfx("hurt"); },
  rise(b) { hero.wantDown = false; hero.x = 60; fx.aura = 0.9; hero.glow = 1; num(b.n, HERO_X + 60, GROUND - 84, "#9fe67a"); sfx("nova"); banner("Back up!"); },
  rest(b) { num(b.n, HERO_X, GROUND - 84, "#9fe67a"); sfx("pop"); },
  home() { hero.x = 0; hero.wantDown = false; hero.glow = 0; fx.weak = false; },
  won() { foe.want = 0; foe.dead = true; sparks(FOE_X, GROUND - 40, 40, ["#6ff0f0", "#5a3d8a", "#ffc53a"], 1); banner("Place taken!", 2600); sfx("victory"); },
  lost() { hero.wantDown = true; banner("Beaten back", 2600); sfx("defeat"); },
};

function show(b) { Object.assign(cur, { place: b.place, push: b.push, hp: b.hp, max: b.max, foe: b.foe }); plates(); }

let wait = 0, idleSaid = false;
function nextBeat() {
  const b = queue.shift();
  if (!b) { if (replaying) { replaying = false; sync(); } return; }
  const hold = ["strike", "ally", "last", "blow", "fall"].includes(b.b);  // these change the bars when they land
  if (hold) { cur.place = b.place; cur.push = b.push; } else show(b);
  cur.open = !["home", "won", "lost", "arrive", "rest"].includes(b.b);
  DO[b.b]?.(b); if (SAY[b.b]) $("say").textContent = SAY[b.b](b);
  plates();
  wait = TIME[b.b] / 1000;
}

function plates() {
  const p = PLACES[cur.place], hp = Math.ceil(cur.hp);
  $("hsub").textContent = `${hp} of ${cur.max} health`; $("hhp").style.width = 100 * cur.hp / cur.max + "%"; $("hhp").classList.toggle("low", cur.hp < 40);
  $("fname").textContent = p.enemy; $("fsub").textContent = cur.foe <= 2 && cur.foe > 0 ? "On its last legs" : `${TRAITS[p.trait].name}: ${TRAITS[p.trait].text[0].toLowerCase()}${TRAITS[p.trait].text.slice(1, -1)}`;
  $("fhp").style.width = Math.max(0, cur.foe) + "%";
  [...$("pips").children].forEach((e, i) => { e.className = i < cur.push - (cur.open ? 1 : 0) ? "done" : i === cur.push - 1 ? "now" : ""; });
}

/** Jump straight to what is true now, with nothing left to play. */
function sync() {
  const f = state.fight;
  Object.assign(cur, { place: f.place, push: f.push, hp: f.hp, max: f.max, foe: f.foe, open: f.open });
  hero.wantDown = f.down; hero.x = f.open ? 70 : 0; fx.weak = f.weak; foe.want = 16; foe.k = Math.max(foe.k, 1); foe.dead = false; fx.walk = 0;
  $("say").textContent = f.open ? (f.down ? "Down, waiting for something to work." : "In the fight.") : f.push ? SAY.home() : `At ${PLACES[f.place].name}. The first push starts with your Claude's next turn.`;
  plates();
}

// ------------------------------------------------------------------ the recap
const many = (n, one, more) => (n === 1 ? `1 ${one}` : `${n} ${more}`);
const KEYBEATS = new Set(["arrive", "fall", "rise", "last", "won", "lost"]);
function recap(beats) {
  const count = (k) => beats.filter((b) => b.b === k).length, lines = [];
  const ends = beats.filter((b) => b.b === "won" || b.b === "lost");
  for (const e of ends.slice(-4)) lines.push(e.b === "won" ? `${PLACES[e.place].name} taken with ${Math.ceil(e.hp)} health left.` : `Beaten back at ${PLACES[e.place].name} in push ${e.push}.`);
  if (ends.length > 4) lines.unshift(`${ends.length} places decided. The latest:`);
  if (count("last")) lines.push(`${many(count("last"), "push", "pushes")} finished.`);
  if (count("fall")) lines.push(`Knocked down ${count("fall") === 1 ? "once" : count("fall") + " times"}, got back up ${count("rise") === 1 ? "once" : count("rise") + " times"}.`);
  const big = beats.filter((b) => b.b === "last").sort((a, b) => b.n - a.n)[0];
  if (big) lines.push(`Biggest blow: ${Math.round(big.n)}.`);
  const f = state.fight;
  lines.push(`Now: ${PLACES[f.place].name}, ${f.push ? `push ${f.push} of ${PUSHES}, ${Math.ceil(f.hp)} health` : "not started"}.`);
  $("rlist").replaceChildren(...lines.map((t) => Object.assign(document.createElement("li"), { textContent: t })));
  missed = beats.filter((b) => KEYBEATS.has(b.b)).slice(-10);
  $("rplay").hidden = !missed.length; $("recap").hidden = false; $(missed.length ? "rplay" : "rclose").focus();
}
$("rclose").onclick = () => { $("recap").hidden = true; };
$("rplay").onclick = () => { $("recap").hidden = true; queue = [...missed, ...queue]; replaying = true; hero.wantDown = false; hero.x = 70; };

// ------------------------------------------------------------------ the guild
function houses() {
  const f = state.fight;
  $("houses").replaceChildren(...Object.entries(HOUSES).map(([h, house]) => {
    const box = document.createElement("section"); box.className = "box";
    const picked = state.guild[h];
    box.innerHTML = `<h2>${house.name}<span>${picked.length} of ${SLOTS} practised</span></h2><p>${house.text}</p>`;
    for (const [id, d] of Object.entries(house.has)) {
      const on = picked.includes(id), b = document.createElement("button"), n = f.on.includes(id) && f.helped[id];
      b.className = "disc"; b.setAttribute("aria-pressed", on);
      b.innerHTML = `${n ? `<em>${helped(id, n)} here</em>` : ""}${d.name}<small>${d.text}</small>`;
      b.onclick = () => choose(h, id);
      box.append(b);
    }
    return box;
  }));
}
const DEALS = new Set(["edges", "spikes"]);
const helped = (id, n) => (DEALS.has(id) ? `${Math.round(n)} damage` : `${Math.round(n)} health`);
let noteText = "";
async function choose(h, id) {
  const g2 = structuredClone(state.guild), i = g2[h].indexOf(id);
  if (i >= 0) g2[h].splice(i, 1); else if (g2[h].length < SLOTS) g2[h].push(id);
  else { noteText = `The ${HOUSES[h].name} can only practise ${SLOTS}. Put one away first.`; $("note").textContent = noteText; return; }
  const r = await fetch("/live/guild", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(g2) }).catch(() => null);
  if (!r?.ok) { $("note").textContent = "That didn't save. Is the receiver running?"; return; }
  const v = await r.json();
  state = { ...v, id: state.id, beats: [] };
  const same = [...v.guild.smithy, ...v.guild.infirmary].sort().join() === [...v.fight.on].sort().join();
  noteText = same ? "" : "This counts from the next place.";
  const last = v.past[0];
  if (last && v.whatif) noteText += ` The same turns at ${PLACES[last.place].name} with these: ${outcome(v.whatif)}.`;
  $("note").textContent = noteText.trim(); if (!queue.length && !replaying) sync(); houses();
}
const outcome = (r) => (r.result === "won" ? `taken with ${Math.max(1, r.hp)} health left` : r.result === "lost" ? `beaten back in push ${r.push}` : `still standing in push ${r.push} with ${r.hp} health`);

function past() {
  $("past").replaceChildren(...(state.past.length ? state.past : [null]).map((p) => {
    const li = document.createElement("li");
    if (!p) { li.textContent = "None yet. Five turns of your Claude decide one."; return li; }
    li.className = p.result;
    const names = { ...HOUSES.smithy.has, ...HOUSES.infirmary.has };
    const did = p.on.map((id) => `${names[id].name}: ${helped(id, p.helped[id] || 0)}`).join(" · ") || "Nothing practised";
    li.innerHTML = `<b>${PLACES[p.place].name}</b>: ${outcome(p)}${p.falls ? `, knocked down ${p.falls === 1 ? "once" : p.falls + " times"}` : ""}<small>${did}</small><small>Without your guild: ${outcome(p.without)}</small>`;
    return li;
  }));
}

// ------------------------------------------------------------------ listening
let polling = false;
async function listen() {
  if (polling) return; polling = true;
  let first = true;
  while (!document.hidden) {
    try {
      const r = await fetch(`/live/state?after=${state ? state.id : seen}${first ? "" : "&wait"}`);
      if (!r.ok) throw new Error(r.status);
      const v = await r.json();
      if (v.id < seen) seen = 0; // the receiver started over
      const fresh = v.beats; state = v; $("link").textContent = "Listening to your Claude";
      if (first) {
        // a page opened for the first time has missed nothing
        const known = seen > 0; queue = []; replaying = false; wait = 0; sync();
        if (known && (fresh.length > 8 || fresh.some((b) => b.b === "won" || b.b === "lost"))) recap(fresh);
      } else queue.push(...fresh);
      seen = v.id; localStorage.setItem(KEY, seen); first = false;
      houses(); past();
    } catch { $("link").textContent = "Lost the receiver, trying again…"; await new Promise((ok) => setTimeout(ok, 3000)); }
  }
  polling = false;
}
document.addEventListener("visibilitychange", () => { if (!document.hidden) listen(); });
$("sound").onclick = (e) => { const on = e.target.getAttribute("aria-pressed") !== "true"; e.target.setAttribute("aria-pressed", on); e.target.textContent = "Sound: " + (on ? "on" : "off"); mute(!on); };

// ------------------------------------------------------------------ drawing
const lying = new Map();
function lieDown(sh) { // the recoil frame on its back
  if (!lying.has(sh)) { const c = canvasOf(sh.h, sh.w), x = c.getContext("2d"); x.translate(0, sh.w); x.rotate(-Math.PI / 2); x.drawImage(sh.frames.recoil, 0, 0); lying.set(sh, c); }
  return lying.get(sh);
}
const near = (a, b, dt, v) => (Math.abs(a - b) <= v * dt ? b : a + Math.sign(b - a) * v * dt);
let heroX = 0, lunge = 0;

function step(dt) {
  fx.flash = Math.max(0, fx.flash - dt); fx.shake = Math.max(0, fx.shake - dt);
  if (fx.freeze > 0) { fx.freeze -= dt; return; }
  for (const l of [...later]) if ((l.t -= dt) <= 0) { later.splice(later.indexOf(l), 1); l.f(); }
  wait -= dt; if (wait <= 0 && !later.length && $("recap").hidden) nextBeat();
  hero.at += dt; foe.at += dt; fx.aura = Math.max(0, fx.aura - dt);
  heroX = near(heroX, hero.x, dt, 420); lunge = near(lunge, foe.lunge, dt, 900); foe.kb *= Math.exp(-dt * 10);
  if (foe.anim === "hurt" && foe.at > 0.12) anim(foe, "idle");
  foe.k = near(foe.k, foe.want, dt, 14); hero.down = near(hero.down, hero.wantDown ? 1 : 0, dt, 6);
  if (fx.walk > 0) { fx.walk -= dt; fx.scroll += dt * 90; }
  if ((hero.glow || fx.aura > 0) && rand() < dt * 30) fx.bits.push({ x: HERO_X + heroX + (rand() - 0.5) * 34, y: GROUND - rand() * 12, vx: 0, vy: -50 - rand() * 40, t: 0.4, c: rand() < 0.5 ? "#ffe066" : "#fff6c8" });
  for (const n of fx.nums) n.t += dt; fx.nums = fx.nums.filter((n) => n.t < 0.9);
  for (const p of fx.sparks) { p.t += dt; p.x += p.vx * dt; p.y += p.vy * dt; p.vy += 400 * dt; } fx.sparks = fx.sparks.filter((p) => p.t < p.life);
  for (const p of fx.bits) { p.t += dt; p.x += p.vx * dt; p.y += p.vy * dt; } fx.bits = fx.bits.filter((p) => p.t < 1.2);
  for (const a of fx.arcs) a.t += dt; fx.arcs = fx.arcs.filter((a) => a.t < 0.2);
}

function render(t) {
  const far = imgs[PLACES[cur.place].far], fs = Math.floor(fx.scroll * 0.3) % far.width;
  for (let x = -fs; x < W; x += far.width) g.drawImage(far, x, -4);
  if (PLACES[cur.place].far === "far") { const tl = imgs.treeline, ds = Math.floor(fx.scroll * DISTANT) % tl.width; for (let x = -ds; x < W; x += tl.width) g.drawImage(tl, x, 199 - tl.height); }
  const ms = Math.floor(fx.scroll * MID);
  for (const p of midProps) drawProp(imgs[p.k], p.x - ms, p.k === "tree" ? 204 : 206, p.flip);
  const ns = Math.floor(fx.scroll) % ground.width;
  for (let x = -ns; x < W; x += ground.width) g.drawImage(ground, x, 196);
  if (cur.place) { g.fillStyle = cur.place === 1 ? "rgba(70,40,20,.28)" : "rgba(40,24,64,.42)"; g.fillRect(0, 0, W, H); }
  const shadow = (x, w) => { g.fillStyle = "rgba(20,16,30,.35)"; g.fillRect(Math.round(x - w / 2), GROUND - 1, w, 3); };

  // the fire Maren waits at between pushes
  g.drawImage(imgs.campfire, 34, GROUND - 26);
  if (Math.floor(t * 8) % 2) { g.fillStyle = "#ffe066"; g.fillRect(50 + Math.floor(t * 5) % 8, GROUND - 30 - Math.floor(t * 9) % 8, 1, 2); }

  const x = HERO_X + heroX, sh = S.blade;
  if (hero.down > 0.5) { const c = lieDown(sh); shadow(x, 50); g.drawImage(c, Math.round(x - c.width / 2), GROUND - 46); }
  else {
    const moving = fx.walk > 0 || Math.abs(heroX - hero.x) > 2, hop = moving && Math.floor(t * 9) % 2 ? 2 : 0;
    shadow(x, 26);
    draw(sh, hero.anim === "idle" ? (Math.floor(t * 2.2) % 2 ? "idle2" : "idle") : hero.anim, x, GROUND - hop, { wire: hero.glow ? { c: "#ffe066", a: 0.35 + 0.3 * Math.sin(t * 8) } : null });
  }

  const fsh = S[PLACES[cur.place].art];
  if (foe.k > 0) {
    const bx = FOE_X - lunge + Math.round(foe.kb), low = cur.foe <= 2 && !foe.dead;
    shadow(bx, 54);
    const wire = foe.k < 16 ? { c: "#6ff0f0", a: 1 - foe.k / 16 } : foe.anim === "windup" ? { c: "#ff5040", a: 0.6 } : fx.weak ? { c: "#ffe066", a: 0.5 + 0.3 * Math.sin(t * 10) } : low ? { c: "#f04ae0", a: 0.4 } : null;
    draw(fsh, foe.anim === "idle" ? (low ? "exposed" : Math.floor(t * 2) % 2 ? "idle2" : "idle") : foe.anim, bx, GROUND, { k: foe.k, wire });
    if (fx.weak && foe.k >= 16) icon("open", bx - 8, GROUND - fsh.h - 20);
  }
  for (const p of fx.bits) { g.fillStyle = p.c; g.fillRect(Math.round(p.x), Math.round(p.y), p.bolt ? 8 : 2, 2); }
  for (const a of fx.arcs) {
    const p = Math.min(1, a.t / 0.08), fade = a.t > 0.08 ? 1 - (a.t - 0.08) / 0.12 : 1, to = -1.9 + 2.55 * p;
    for (let ang = Math.max(-1.9, to - 1.6); ang <= to; ang += 0.04) {
      const tail = (ang - (to - 1.6)) / 1.6, thick = Math.round(2 + 6 * tail * fade);
      for (let r = 0; r < thick; r++) if (tail * fade > 0.15) { g.fillStyle = r === 0 ? "#ffffff" : tail > 0.6 ? "#fff6c8" : "#ffe066"; g.fillRect(Math.round(a.x + Math.cos(ang) * (36 - r)), Math.round(a.y + Math.sin(ang) * (36 - r) * 0.9), 2, 2); }
    }
  }
  for (const p of fx.sparks) { g.fillStyle = p.c; const s = p.t < p.life * 0.5 ? 2 : 1; g.fillRect(Math.round(p.x), Math.round(p.y), s, s); }
  g.drawImage(nullEdge, 0, 0);
  const fsx = Math.floor(fx.scroll * FRONT);
  for (const p of fgProps) drawProp(imgs.fg, p.x - fsx, H + 26 + p.dy, p.flip);
  for (const n of fx.nums) digits(n.text, n.x, n.y - n.t * 34, n.colour, n.t < 0.08 ? n.s + 1 : n.s);
  if (fx.flash > 0) { g.fillStyle = "rgba(255,250,235,.35)"; g.fillRect(0, 0, W, H); }
  const amp = Math.min(1, fx.shake * 3), sx = Math.round((rand() - 0.5) * 10 * amp), sy = Math.round((rand() - 0.5) * 7 * amp);
  vg.fillStyle = "#000"; vg.fillRect(0, 0, view.width, view.height);
  vg.drawImage(art, sx * 2, sy * 2, W * 2, H * 2);
}

let last = performance.now();
function loop(now) {
  const dt = Math.min(0.05, (now - last) / 1000); last = now;
  // far behind (a burst of quick actions): play faster until caught up
  const speed = queue.length > 25 ? 4 : queue.length > 10 ? 2.5 : queue.length > 4 ? 1.5 : 1;
  for (let left = dt * speed; left > 0; left -= 0.05) step(Math.min(0.05, left));
  render(now / 1000);
  requestAnimationFrame(loop);
}
window.live = { cur, fx, hero, foe, get queue() { return queue; }, get state() { return state; } };
plates(); listen(); requestAnimationFrame(loop);
