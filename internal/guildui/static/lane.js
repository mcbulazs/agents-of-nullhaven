// The guild page's lane (docs/plans/guild-p1.md G7), from the live fight test's page
// (proto/battle/js/live.js): the server decides everything and sends beats; this plays them one
// after another. One party: the adventurers share the guild's health, and each line names the one
// acting, who is also the one drawn.
import { W, H, GROUND, HERO_X, FOE_X, along, scale, view, vg, art, g, foeSheet, ready, sfx, mute, canvasOf, sheet, draw, backdrop, cover, nullEdge, digits, icon } from "./stage.js";
import { classOf, faceOf, figure, lookOf, picture } from "./figures.js";
import { foeFor, foeInfo, sceneFor } from "./foes.js";
import { FRAMES } from "./look.js";
import { SHOWN } from "./trees.js"; // health is shown bigger than the rules count it

const $ = (id) => document.getElementById(id), rand = Math.random;
export const PUSHES = 5; // unless the place says otherwise
const TRAITS = { relentless: "Hits more often", cruel: "Being knocked down hurts more", hide: "Blows do little until a weak spot is found" };
let queue = [], missed = [], replaying = false, place = null, names = {};
// what the plates show: the place, the latest push, the party's and the enemy's health
const cur = { id: "", name: "", land: "margin", type: "place", trait: "", push: 0, ended: 0, opened: 0, hp: 100, max: 100, foe: 100, foeMax: 100, open: false, adv: "", pushes: PUSHES, rules: "" };
let shells = {}; // adventurer → what is left of a stronghold's shell in their push

const fx = { nums: [], sparks: [], bits: [], arcs: [], shots: [], shake: 0, freeze: 0, flash: 0, walk: 0, aura: 0, weak: false, dome: 0, ring: 0, cracks: false };
const hero = { anim: "idle", at: 0, x: 0, down: 0, wantDown: false, back: 0, glow: 0 };
const foe = { anim: "idle", at: 0, lunge: 0, kb: 0, k: 16, want: 16, flash: 0, dead: false };

// how a place looks on the lane: its land's paintings and enemies (foes.js)
const scene = { key: "", flip: false, light: "", foe: "", dark: 16, want: 0 };
const setFoe = () => { scene.foe = foeFor(cur); };
const setScene = () => { Object.assign(scene, sceneFor(cur)); };
const foeName = () => foeInfo(scene.foe)?.name || "The enemy";

// ------------------------------------------------------------------ beats
const who = () => names[cur.adv] || "An adventurer";
// a stronghold holds if it still stands after the last push: says so when the guild is behind
const left = (b) => { const n = cur.pushes - b.push + 1; return n === 1 ? "The last push" : `${n} pushes`; };
const late = (b) => cur.rules && b.push > 3 && b.foe / cur.foeMax > (cur.pushes - b.push + 1) / cur.pushes;
const SAY = {
  arrive: () => `The guild reaches ${cur.name}. ${foeName()} is waiting.`,
  out: (b) => `Push ${b.push} of ${cur.pushes}: ${who()} goes in.${late(b) ? ` ${left(b)}${b.push === cur.pushes ? "" : " left"}, and it still has ${Math.ceil(100 * b.foe / cur.foeMax)}% of its health.` : ""}`,
  look: () => `${who()} looks for a weak spot.`, other: () => `${who()} circles, looking for an opening.`, quiet: () => `${who()} gathers strength.`,
  strike: () => `${who()} ${{ fighter: "strikes", archer: "shoots", mage: "casts" }[cls()]}.`, ally: () => `An ally strikes beside ${who()}.`, blow: () => `${foeName()} hits back.`,
  fall: () => `${who()} is knocked down!`, stumble: () => `${who()} tries to get up, and slips.`, rise: () => `${who()} is back up, and angry.`,
  second: () => "A second wind.", last: () => `${who()} lands the last blow of this push.`, rest: () => "A short rest.",
  echo: () => "The blow rings on.", bleed: () => "The enemy bleeds from its wounds.", shatter: () => "The barrier bursts in the enemy's face.",
  home: () => `${who()} rests until that Claude's next turn.`,
  shell: () => "The shell closes over the gate.", mend: () => "What heals you mends the gate.",
  won: (b) => `${cur.name} is taken!${b.hp > 0 ? "" : " The enemy fell to the last blow, and your guild with it."}${b.relic ? ` ${b.relic} is yours: set it in a tree in the town.` : ""}`,
  lost: (b) => `${b.hp > 0 ? "It held." : "Beaten back."} ${b.why || `${cur.name} stays with the enemy.`}`,
};
const TIME = { arrive: 2600, out: 700, look: 800, other: 500, quiet: 900, strike: 650, ally: 750, blow: 750, fall: 1500, stumble: 700, rise: 1000, second: 1000, last: 1300, rest: 800, echo: 600, bleed: 700, shatter: 600, home: 700, won: 3000, lost: 3000, shell: 700, crack: 1, mend: 500 };

const sparks = (x, y, n, c, dir = -1) => { for (let i = 0; i < n; i++) { const a = rand() * 2 - 1, v = 60 + rand() * 140; fx.sparks.push({ x, y, vx: dir * v * (0.4 + rand() * 0.6), vy: a * v - 40, t: 0, life: 0.2 + rand() * 0.25, c: c[i % c.length] }); } };
const num = (n, x, y, colour, s = 3) => { if (Math.round(n * SHOWN) > 0) fx.nums.push({ text: String(Math.round(n * SHOWN)), x: x + (rand() - 0.5) * 12, y, t: 0, colour, s }); };
const anim = (o, a) => { o.anim = a; o.at = 0; };
const later = []; // {t, f}: small delays inside a beat, on the fight's own clock
const after = (t, f) => later.push({ t, f });

function banner(text, ms = 1300) { const b = $("banner"); b.textContent = text; b.classList.add("on"); clearTimeout(banner.t); banner.t = setTimeout(() => b.classList.remove("on"), ms); }

// Archers and mages fight from a distance: they never go further than FAR.
const FAR = 16, cls = () => classOf(cur.adv, names[cur.adv]), spot = () => (cls() === "fighter" ? hero.x : Math.min(hero.x, FAR));

/** What of a blow got past the shell. */
const past = (b) => b.n - Math.max(0, Math.min(b.n, (shells[b.adv] || 0) - (b.shell || 0)));

/** The blow of the one acting: a fighter runs in and swings, an archer shoots, a mage throws a glowing orb. */
function attack(b, big) {
  fx.weak = false;
  const cracks = fx.cracks; fx.cracks = false;
  const land = () => {
    const kept = cracks ? 0 : b.n - past(b); // what the shell took of it
    if (cracks) { fx.shake = 0.5; sparks(FOE_X - 40, GROUND - 100, 50, SHELL); banner("The shell cracks!"); sfx("slam"); }
    if (kept >= b.n / 2) { // it glances off: the enemy doesn't even flinch
      fx.ring = 0.25; fx.freeze = 0.04; sparks(FOE_X - 92, GROUND - 84, big ? 16 : 7, SHELL); num(b.n - kept, FOE_X - 10, GROUND - 112, "#c8d4e0"); sfx("interrupt"); show(b); return;
    }
    anim(foe, "hurt"); foe.kb += big ? 14 : 5; fx.freeze = big ? 0.14 : 0.05; if (big) { fx.flash = 0.08; fx.shake = 0.25; }
    sparks(FOE_X - 22, GROUND - 84, big ? 22 : 9, ["#fff6c8", "#ffe066", "#ffffff"]);
    num(b.n - kept, FOE_X - 10, GROUND - 112, big ? "#ffc53a" : "#fff2c0", big ? 4 : 3); sfx(big ? "crit" : "hit"); show(b);
  };
  anim(hero, "windup"); hero.glow = 0;
  if (cls() === "fighter") {
    const spear = lookOf(cur.adv, names[cur.adv]).parts.includes("fighter.weapon-spear"); // thrusts, so no arc
    hero.x = 90;
    after(0.14, () => { anim(hero, "strike"); hero.x = big ? 150 : 128; if (!spear) fx.arcs.push({ x: along(hero.x) + 30, y: GROUND - 66, t: 0 }); sfx("swing"); land(); });
    after(big ? 0.4 : 0.3, () => anim(hero, "follow"));
    after(big ? 0.6 : 0.45, () => { anim(hero, "idle"); hero.x = 70; });
    return;
  }
  const bow = cls() === "archer", go = (bow ? 0.3 : 0.38) + (big ? 0.2 : 0), glow = `rgb(${lookOf(cur.adv, names[cur.adv]).glow})`;
  if (!bow) fx.gather = { t: go, c: glow };
  after(go, () => {
    anim(hero, "strike"); sfx(bow ? "bow" : "cast");
    const x = along(heroX) + (bow ? 40 : 52), to = FOE_X - 20, v = bow ? 760 : 460;
    fx.shots.push({ x, to, y: GROUND - (bow ? 101 : 116), v, c: glow, r: big ? 13 : 9, bow });
    after(Math.max(0.05, (to - x) / v), land);
  });
  after(go + 0.3, () => anim(hero, "follow"));
  after(go + 0.5, () => { anim(hero, "idle"); hero.x = 70; });
}

const DO = {
  arrive() {
    foe.dead = false; foe.k = 0; foe.want = 0; hero.x = 0; hero.wantDown = false; hero.glow = 0; scene.want = 16;
    after(0.55, () => { setScene(); scene.want = 0; heroX = -150; fx.walk = 1.3; });
    after(1.75, () => { foe.want = 16; sfx("bossEmerge"); }); banner(cur.name, 2000);
  },
  out(b) { hero.x = 70; banner(late(b) ? (b.push === cur.pushes ? "The last push!" : `Too slow: ${left(b)} left`) : `Push ${b.push} of ${cur.pushes}`, late(b) ? 1600 : 900); },
  shell() { sfx("windup", 0.3); },
  crack() { fx.cracks = true; }, // seen when the blow that did it lands, in the next beat
  mend(b) { num(b.n, FOE_X, GROUND - 130, "#9fe67a"); sfx("pop"); },
  look() { fx.weak = true; hero.x = 50; sfx("emerge"); },
  other() { hero.x = 60; },
  quiet() { hero.glow = 1; fx.aura = 0.9; },
  strike(b) { attack(b, false); },
  ally(b) { attack(b, false); fx.bits.push({ x: 0, y: GROUND - 80, vx: 620, vy: 0, t: 0.75, c: "#9ff6ff", bolt: true }); sfx("bolt"); },
  last(b) { attack(b, true); },
  blow(b) {
    anim(foe, "windup");
    after(0.22, () => { anim(foe, "slam"); foe.lunge = 130 - spot(); });
    after(0.3, () => { if (!hero.wantDown) anim(hero, "hurt"); num(b.n, along(spot()), GROUND - 122, "#ff8070"); sparks(along(spot()) + 12, GROUND - 66, 6, ["#ff8070", "#ffffff"], 1); fx.shake = 0.12; sfx("hurt"); show(b); });
    after(0.5, () => { anim(foe, "idle"); foe.lunge = 0; if (hero.anim === "hurt") anim(hero, "idle"); });
  },
  fall(b) {
    anim(foe, "windup"); sfx("windup", 0.4);
    after(0.4, () => { anim(foe, "slam"); foe.lunge = 100; });
    after(0.5, () => { hero.wantDown = true; hero.x = 20; fx.shake = 0.5; fx.freeze = 0.12; fx.flash = 0.06; num(b.n, along(spot()), GROUND - 90, "#ff5040", 4); sparks(along(spot() + 10), GROUND - 24, 24, ["#ff8070", "#ffffff", "#a87040"], 1); sfx("slam"); banner("Knocked down!"); show(b); });
    after(0.8, () => { anim(foe, "idle"); foe.lunge = 0; });
  },
  stumble() { fx.shake = 0.15; sfx("hurt"); },
  rise(b) { hero.wantDown = false; hero.x = 60; fx.aura = 0.9; hero.glow = 1; num(b.n, along(60), GROUND - 122, "#9fe67a"); sfx("nova"); banner("Back up!"); },
  second(b) { hero.wantDown = false; hero.x = 60; fx.aura = 0.9; hero.glow = 1; num(b.n, along(60), GROUND - 122, "#9fe67a"); sfx("nova"); banner("Second wind!"); show(b); },
  rest(b) { num(b.n, along(0), GROUND - 122, "#9fe67a"); sfx("pop"); },
  echo(b) { const n = past(b); anim(foe, "hurt"); foe.kb += 6; sparks(FOE_X - 22, GROUND - 84, 12, ["#bfe8ff", "#ffffff"]); num(n, FOE_X + 8, GROUND - 124, "#bfe8ff"); sfx("hit"); show(b); },
  bleed(b) { anim(foe, "hurt"); sparks(FOE_X - 10, GROUND - 70, 10, ["#c8302a", "#ff8070"], 1); num(b.n, FOE_X - 4, GROUND - 100, "#ff8070"); sfx("hurt"); show(b); },
  shatter(b) { const n = past(b); anim(foe, "hurt"); foe.kb += 5; sparks(along(spot()) + 40, GROUND - 70, 18, ["#ffe066", "#c4923a", "#ffffff"], 1); num(n, FOE_X - 10, GROUND - 112, "#ffe066"); sfx("slam"); show(b); },
  home() { hero.x = 0; hero.wantDown = false; hero.glow = 0; fx.weak = false; },
  won(b) { hero.wantDown = !(b.hp > 0); if (b.relic) setTimeout(() => banner(`${b.relic} is yours`, 3000), 2700); foe.want = 0; foe.dead = true; sparks(FOE_X, GROUND - 70, 60, ["#6ff0f0", "#5a3d8a", "#ffc53a"], 1); banner("Place taken!", 2600); sfx("victory"); },
  lost(b) { hero.wantDown = !(b.hp > 0); if (b.hp > 0) hero.x = 0; banner(b.hp > 0 ? "Out of pushes: it held" : "Beaten back", 4000); sfx("defeat"); },
};

const SHELL = ["#dfe8f2", "#9fb0c4", "#5f7188"];
function show(b) { if (b.adv) shells[b.adv] = b.shell || 0; if (b.hp !== undefined) Object.assign(cur, { hp: b.hp, max: b.max, foe: b.foe }); plates(); }

/** Puts the one acting on their feet or on their back, as the server says; false while they still have to get up for a blow. */
function standing(b) {
  if (b.adv !== cur.adv) { // someone else steps in: how the last one lay is not theirs
    cur.adv = b.adv; hero.wantDown = !!b.down && b.b !== "fall"; hero.down = hero.wantDown ? 1 : 0; hero.anim = "idle"; hero.glow = 0;
  } else if (hero.wantDown && !b.down && ["strike", "ally", "last"].includes(b.b)) { // a push's last blow comes without a "rise"
    hero.wantDown = false; hero.x = 60; return false;
  }
  return true;
}

let wait = 0;
function nextBeat() {
  const b = queue.shift();
  if (!b) { if (replaying) { replaying = false; sync(); } return; }
  if (b.adv && !standing(b)) { queue.unshift(b); wait = 0.35; return; }
  if (b.b === "arrive") shells = {};
  if (b.b === "arrive") Object.assign(cur, b.place, { push: 0, ended: 0, opened: 0, foe: b.place.foeMax, foeMax: b.place.foeMax, hp: b.place.hp ?? cur.hp, max: b.place.max ?? cur.max });
  if (b.b === "arrive") setFoe();
  if (b.b === "out") cur.opened = Math.max(cur.opened, b.push);
  if (b.b === "home" || b.b === "won" || b.b === "lost") cur.ended++;
  if (b.push) cur.push = b.push;
  const hold = ["strike", "ally", "last", "blow", "fall", "crack"].includes(b.b); // these change the bars when they land
  if (!hold) show(b);
  DO[b.b]?.(b); if (SAY[b.b]) $("say").textContent = SAY[b.b](b);
  plates();
  wait = (b.why || b.relic ? 7000 : TIME[b.b] || 500) / 1000;
}

const text = (id, t) => { const e = $(id); if (e.textContent !== t) e.textContent = t; };
let shown = "";
function portrait() { // drawn once per adventurer
  const id = cur.adv, name = names[id], key = `${id} ${name}`;
  if (key === shown) return;
  shown = key;
  faceOf(id, name).then((src) => { if (key === shown) $("pface").src = src; }).catch(() => { shown = ""; });
}
const face = (id, file) => { const src = picture("face-" + file); if ($(id).src !== src) $(id).src = src; };
function plates() {
  text("pname", names[cur.adv] || "Your adventurers"); portrait();
  text("hsub", `${Math.ceil(cur.hp * SHOWN)} / ${Math.round(cur.max * SHOWN)}`); $("hhp").style.width = (100 * cur.hp) / cur.max + "%"; $("hhp").classList.toggle("low", cur.hp < cur.max / 2);
  text("fname", cur.name || "…"); text("ename", scene.foe ? foeName() : "…"); if (scene.foe) face("fface", scene.foe);
  text("fsub", cur.foe > 0 && cur.foe <= cur.foeMax * 0.02 ? "On its last legs" : cur.rules && shells[cur.adv] > 0 ? "Behind its shell" : cur.rules && shells[cur.adv] === 0 ? "Its shell is broken" : TRAITS[cur.trait] || "No trait");
  $("fhp").style.width = Math.max(0, (100 * cur.foe) / cur.foeMax) + "%";
  if ($("pips").children.length !== cur.pushes) $("pips").replaceChildren(...Array.from({ length: cur.pushes }, () => document.createElement("i")));
  $("pips").classList.toggle("many", cur.pushes > 5);
  [...$("pips").children].forEach((e, i) => { e.className = i < cur.ended ? "done" : i < cur.opened ? "now" : ""; });
  $("pips").setAttribute("aria-label", cur.opened ? `Push ${cur.opened} of ${cur.pushes}` : "No push yet");
}

/** The place being fought, from the server's state: jump straight to it, nothing left to play. */
export function sync(st) {
  if (st) {
    place = st.place;
    for (const [id, a] of Object.entries(st.adventurers || {})) names[id] = a.name;
  }
  if (!place) { $("say").textContent = "Nowhere to go yet."; return; }
  const f = place.fight, open = Object.keys(f.open || {}).length > 0;
  Object.assign(cur, { id: place.id, name: place.name, trait: place.trait, land: place.land || cur.land, type: place.type || cur.type,
    hp: f.HP, max: f.Max, foe: f.Foe, foeMax: f.FoeMax, ended: f.Ended, opened: f.Opened, push: f.Opened, open, pushes: place.pushes || PUSHES, rules: f.Rules || "" });
  shells = Object.fromEntries(Object.entries(f.open || {}).map(([id, p]) => [id, p.Shell || 0]));
  shells.most = place.shell || 0;
  if (!names[cur.adv]) cur.adv = Object.keys(f.open || {})[0] || Object.entries(st?.adventurers || {}).sort(([, a], [, b]) => (a.last < b.last ? 1 : -1))[0]?.[0] || "";
  const was = scene.key; setScene(); setFoe(); scene.want = 0;
  scene.dark = was === scene.key && scene.dark < 16 || ready(scene.key, scene.foe) ? 0 : 16; // in the dark until it is there
  const down = !!f.open?.[cur.adv]?.Down; // only the one drawn
  hero.wantDown = down; hero.x = open ? 70 : 0; foe.want = 16; foe.k = Math.max(foe.k, 1); foe.dead = false; fx.walk = 0;
  $("say").textContent = open ? (down ? "Down, waiting for something to work." : "In the fight.")
    : f.Opened ? "Resting until your Claude's next turn." : `At ${place.name}. Your Claude's next turn is the first push; ${cur.pushes === PUSHES ? "up to five" : cur.pushes} decide the place.`;
  plates();
}

/** Learns the adventurers' names from the server's state. */
export function learn(st) { for (const [id, a] of Object.entries(st.adventurers || {})) names[id] = a.name; }

/** Plays what an action did. */
export function play(news) {
  if (news.name) names[news.adv] = news.name;
  if (names[news.adv]) figure(news.adv, names[news.adv]).catch(() => {}); // ready before the beats play
  const d = news.decided, end = d && [...news.beats].reverse().find((b) => b.b === "won" || b.b === "lost");
  if (end) Object.assign(end, { why: d.why, relic: d.relic });
  queue.push(...news.beats);
}

/** The guild moved on: walk to the next place. */
export function arrive(at) {
  place = at;
  const p = { id: at.id, land: at.land, type: at.type, trait: at.trait, rules: at.fight.Rules };
  ready(sceneFor(p).key, foeFor(p)); // fetched while the last fight plays out
  queue.push({ b: "arrive", place: { id: at.id, name: at.name, trait: at.trait, land: at.land || "margin", type: at.type || "place", pushes: at.pushes || PUSHES, rules: at.fight.Rules || "", foeMax: at.fight.FoeMax, hp: at.fight.HP, max: at.fight.Max } });
}

/** Drop what is still to be played and stand where the state says (the debug panel's fast turns). */
export function jump(st) { queue = []; replaying = false; later.length = 0; wait = 0; sync(st); }

/** After an absence: a summary of what happened instead of playing it all. */
export function recap(lines, beats) {
  $("rlist").replaceChildren(...lines.map((t) => Object.assign(document.createElement("li"), { textContent: t })));
  missed = beats;
  $("rplay").hidden = !missed.length; $("recap").hidden = false; $(missed.length ? "rplay" : "rclose").focus();
}
$("rclose").onclick = () => { $("recap").hidden = true; };
$("rplay").onclick = () => { $("recap").hidden = true; location.hash = "battle"; queue = [...missed, ...queue]; replaying = true; hero.wantDown = false; hero.x = 70; };
export const busy = () => queue.length > 0 || replaying;
export const setMute = mute;

// ------------------------------------------------------------------ drawing
// the one acting; whoever acted before stays until the new one is put together
const cutUp = { key: "", sh: null, asked: "" };
function acting() {
  const id = cur.adv, name = names[id], key = `${id} ${name}`;
  if (cutUp.key !== key && cutUp.asked !== key) {
    cutUp.asked = key;
    figure(id, name).then((d) => { if (cutUp.asked === key) { cutUp.key = key; cutUp.sh = sheet(d.sheet, d, FRAMES); } }).catch(() => { if (cutUp.asked === key) setTimeout(() => { cutUp.asked = ""; }, 3000); });
  }
  return cutUp.sh;
}
const lying = new WeakMap();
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
  heroX = near(heroX, spot(), dt, fx.walk > 0 ? 130 : 420); scene.dark = near(scene.dark, !scene.key || ready(scene.key, scene.foe) ? scene.want : 16, dt, 36); lunge = near(lunge, foe.lunge, dt, 900); foe.kb *= Math.exp(-dt * 10);
  if (foe.anim === "hurt" && foe.at > 0.12) anim(foe, "idle");
  foe.k = near(foe.k, foe.want, dt, 14); hero.down = near(hero.down, hero.wantDown ? 1 : 0, dt, 6);
  if (fx.walk > 0) fx.walk -= dt;
  // the shell is as whole as what is left of it in the push of the one acting
  const full = Math.max(shells.most || 0, shells[cur.adv] || 0); if (full) shells.most = full;
  fx.dome = near(fx.dome, !foe.dead && shells[cur.adv] > 0 ? 0.35 + 0.65 * shells[cur.adv] / full : 0, dt, 3); fx.ring = Math.max(0, fx.ring - dt);
  if ((hero.glow || fx.aura > 0) && rand() < dt * 30) fx.bits.push({ x: along(heroX) + (rand() - 0.5) * 50, y: GROUND - rand() * 20, vx: 0, vy: -50 - rand() * 40, t: 0.4, c: rand() < 0.5 ? "#ffe066" : "#fff6c8" });
  if (fx.gather) { // light runs together at the head of the staff
    const a = rand() * 6.3, r = 26; fx.bits.push({ x: along(heroX) - 8 + Math.cos(a) * r, y: GROUND - 150 + Math.sin(a) * r, vx: -Math.cos(a) * 60, vy: -Math.sin(a) * 60, t: 0.8, c: fx.gather.c });
    if ((fx.gather.t -= dt) <= 0) fx.gather = null;
  }
  for (const s of fx.shots) { s.x += s.v * dt; if (!s.bow) fx.bits.push({ x: s.x - s.r, y: s.y + (rand() - 0.5) * s.r, vx: -30, vy: (rand() - 0.5) * 30, t: 0.9, c: s.c }); } fx.shots = fx.shots.filter((s) => s.x < s.to);
  for (const n of fx.nums) n.t += dt; fx.nums = fx.nums.filter((n) => n.t < 0.9);
  for (const p of fx.sparks) { p.t += dt; p.x += p.vx * dt; p.y += p.vy * dt; p.vy += 400 * dt; } fx.sparks = fx.sparks.filter((p) => p.t < p.life);
  for (const p of fx.bits) { p.t += dt; p.x += p.vx * dt; p.y += p.vy * dt; } fx.bits = fx.bits.filter((p) => p.t < 1.2);
  for (const a of fx.arcs) a.t += dt; fx.arcs = fx.arcs.filter((a) => a.t < 0.2);
}

/** The shell over the gate: plates in a dome, fewer of them the more it has taken. */
function dome() {
  if (fx.dome <= 0.02) return;
  const rx = 128 * (1.15 - 0.15 * fx.dome), ry = 212, X = FOE_X - 4 + Math.round(foe.kb);
  for (let ring = 0; ring < 5; ring++) for (let i = 0; i < 18; i++) {
    const a = Math.PI * ((i + 0.5 * (ring % 2)) / 18), k = 1 - ring * 0.19;
    if (((i * 7 + ring * 5) % 18) / 18 > fx.dome * 1.05) continue; // this plate has gone
    const px = X - Math.cos(a) * rx * k, py = GROUND - Math.sin(a) * ry * (1 - ring * 0.03) * (0.35 + 0.65 * k), w = 13 - ring, h = 9;
    if (py > GROUND - 4) continue;
    g.globalAlpha = (ring ? 0.2 : 0.85) + (fx.ring > 0 ? 0.35 : 0) * (i < 9 ? 1 : 0.3); if (g.globalAlpha > 1) g.globalAlpha = 1;
    g.fillStyle = SHELL[2]; g.fillRect(Math.round(px - w / 2), Math.round(py - h / 2), w, h);
    g.fillStyle = fx.ring > 0 && i < 9 ? "#ffffff" : SHELL[1]; g.fillRect(Math.round(px - w / 2) + 1, Math.round(py - h / 2) + 1, w - 2, h - 3);
    g.fillStyle = SHELL[0]; g.fillRect(Math.round(px - w / 2) + 1, Math.round(py - h / 2) + 1, w - 2, 1);
  }
  g.globalAlpha = 1;
}

function render(t) {
  if (!scene.key) { vg.fillStyle = "#000"; vg.fillRect(0, 0, view.width, view.height); return; } // nowhere yet
  backdrop(scene.key, scene.flip, scene.light);
  const shadow = (x, w) => { g.fillStyle = "rgba(16,10,12,.42)"; for (let i = -3; i <= 3; i++) { const half = Math.round((w / 2) * Math.sqrt(1 - (i / 3.6) ** 2)); g.fillRect(Math.round(x) - half, GROUND + i, half * 2, 1); } };

  const x = along(heroX), sh = acting();
  if (!sh) { /* still being put together */ }
  else if (hero.down > 0.5) { const c = lieDown(sh); shadow(x, 110); g.drawImage(c, Math.round(x - 108), GROUND - 27 - (sh.w - sh.ax)); }
  else {
    const moving = fx.walk > 0 || Math.abs(heroX - spot()) > 2, hop = moving && Math.floor(t * 9) % 2 ? 2 : 0;
    shadow(x, 58);
    draw(sh, hero.anim === "idle" ? (Math.floor(t * 2.2) % 2 ? "idle2" : "idle") : hero.anim, x, GROUND - hop, { wire: hero.glow ? { c: "#ffe066", a: 0.35 + 0.3 * Math.sin(t * 8) } : null });
  }

  const fsh = foeSheet(scene.foe);
  if (fsh && foe.k > 0) {
    // a big one stands further back, so it isn't on top of the adventurer in a narrow window
    const stand = Math.max(FOE_X, Math.min(Math.round(W * 0.86), Math.round(HERO_X + 34 + fsh.reach)));
    const bx = stand - (lunge * (FOE_X - HERO_X)) / 196 + Math.round(foe.kb), low = cur.foe > 0 && cur.foe <= cur.foeMax * 0.02 && !foe.dead;
    if (foe.k > 6) shadow(bx, Math.max(60, Math.round(fsh.w * 0.5)));
    const wire = foe.k < 16 ? { c: "#6ff0f0", a: 1 - foe.k / 16 } : foe.anim === "windup" ? { c: "#ff5040", a: 0.6 } : fx.weak ? { c: "#ffe066", a: 0.5 + 0.3 * Math.sin(t * 10) } : low ? { c: "#f04ae0", a: 0.4 } : null;
    draw(fsh, foe.anim === "idle" ? (low ? "exposed" : Math.floor(t * 2) % 2 ? "idle2" : "idle") : foe.anim, bx, GROUND, { k: foe.k, wire });
    if (fx.weak && foe.k >= 16) icon("open", bx - 8, Math.max(4, GROUND - fsh.ay - 20));
  }
  if (foe.k >= 16) dome();
  for (const s of fx.shots) {
    const X = Math.round(s.x), Y = Math.round(s.y);
    if (s.bow) for (const [c, dx, dy, w, h] of [["#3a2416", -30, 0, 30, 2], ["#e8eef2", 0, -1, 5, 4], ["#b8322e", -32, -2, 6, 2], ["#b8322e", -32, 2, 6, 2]]) { g.fillStyle = c; g.fillRect(X + dx, Y + dy, w, h); }
    else for (const [r, c, a] of [[s.r + 4, s.c, 0.25], [s.r, s.c, 0.6], [s.r >> 1, "#fff", 1]]) {
      g.globalAlpha = a; g.fillStyle = c;
      for (let i = -r; i <= r; i++) { const half = Math.round(Math.sqrt(r * r - i * i)); g.fillRect(X - half, Y + i, half * 2, 1); }
      g.globalAlpha = 1;
    }
  }
  for (const p of fx.bits) { g.fillStyle = p.c; g.fillRect(Math.round(p.x), Math.round(p.y), p.bolt ? 8 : 2, 2); }
  for (const a of fx.arcs) {
    const p = Math.min(1, a.t / 0.08), fade = a.t > 0.08 ? 1 - (a.t - 0.08) / 0.12 : 1, to = -1.9 + 2.55 * p;
    for (let ang = Math.max(-1.9, to - 1.6); ang <= to; ang += 0.04) {
      const tail = (ang - (to - 1.6)) / 1.6, thick = Math.round(2 + 8 * tail * fade);
      for (let r = 0; r < thick; r++) if (tail * fade > 0.15) { g.fillStyle = r === 0 ? "#ffffff" : tail > 0.6 ? "#fff6c8" : "#ffe066"; g.fillRect(Math.round(a.x + Math.cos(ang) * (54 - r)), Math.round(a.y + Math.sin(ang) * (54 - r) * 0.9), 2, 2); }
    }
  }
  for (const p of fx.sparks) { g.fillStyle = p.c; const s = p.t < p.life * 0.5 ? 2 : 1; g.fillRect(Math.round(p.x), Math.round(p.y), s, s); }
  g.drawImage(nullEdge, 0, 0);
  for (const n of fx.nums) digits(n.text, n.x, n.y - n.t * 34, n.colour, n.t < 0.08 ? n.s + 1 : n.s);
  if (scene.dark > 0) cover(scene.dark);
  if (fx.flash > 0) { g.fillStyle = "rgba(255,250,235,.35)"; g.fillRect(0, 0, W, H); }
  const amp = Math.min(1, fx.shake * 3), sx = Math.round((rand() - 0.5) * 10 * amp), sy = Math.round((rand() - 0.5) * 7 * amp);
  vg.fillStyle = "#000"; vg.fillRect(0, 0, view.width, view.height);
  vg.imageSmoothingEnabled = false; vg.drawImage(art, sx * scale, sy * scale, W * scale, H * scale);
}

let last = performance.now();
function loop(now) {
  const dt = Math.min(0.05, (now - last) / 1000); last = now;
  // far behind (a burst of quick actions): play faster until caught up
  const speed = queue.length > 25 ? 4 : queue.length > 10 ? 2.5 : queue.length > 4 ? 1.5 : 1;
  for (let left = dt * speed; left > 0; left -= 0.05) step(Math.min(0.05, left));
  if ($("battle").classList.contains("on")) render(now / 1000); // another scene shows: the fight goes on undrawn
  requestAnimationFrame(loop);
}
window.lane = { cur, scene, fx, hero, foe, get queue() { return queue; } };
plates(); requestAnimationFrame(loop);
