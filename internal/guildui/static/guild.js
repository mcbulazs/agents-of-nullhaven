// The guild page (docs/plans/guild-p1.md G7), three scenes of one screen: the battle (the open place
// live on the lane), the map and the hall (the places decided, the adventurers). The server decides everything; this draws it and sends the one
// choice made here, where the guild goes next.
import * as lane from "./lane.js";
import * as map from "./guildmap.js";
import { side, many } from "./side.js";
import { SHOWN } from "./trees.js"; // health is shown bigger than the rules count it
import { standing } from "./figures.js";
import { AWAY, totals, summary } from "./away.js";
import { hint, done } from "./hints.js";

const $ = (id) => document.getElementById(id);
const KEY = "aon-guild-away"; // the guild's totals when this browser last looked (away.js), and the last window's lines
let view = null, byId = new Map(), scened = "battle";
let sums = null; // the totals of the last whole view from the server: live news changes only parts of it

const kept = () => { try { return JSON.parse(localStorage.getItem(KEY)) || {}; } catch { return {}; } };
const keep = (o) => { try { localStorage.setItem(KEY, JSON.stringify({ ...kept(), ...o })); } catch { /* private window */ } };
/** This is what the player has seen. A page in a hidden tab is seen by nobody. */
const remember = () => { if (sums && !document.hidden) keep({ was: { ...sums, now: Date.now() } }); };

async function load() {
  const r = await fetch("/guild/state", { cache: "no-store" });
  if (!r.ok) throw new Error("state " + r.status);
  return r.json();
}

// a place as the lane wants it: the server's open place, with its land and kind from the map
function atPlace(at) {
  const p = byId.get(at.id);
  return { ...at, land: p?.land, type: p?.type };
}

function take(v) {
  view = v; sums = totals(v);
  byId = new Map(v.places.map((p) => [p.id, p]));
  if (v.state.place) v.state.place = atPlace(v.state.place);
  lane.learn(v.state);
  map.show(v, pick);
  side(v);
  past();
  advs();
  going();
  hint(v, scened);
}

// a stronghold with rules goes by its own name
const v0 = (p) => view.gates?.[p.id]?.name || p.name;
function going() {
  const st = view.state, at = st.place, to = st.target && byId.get(st.target);
  const parts = [];
  if (at) parts.push(`Fighting at ${at.name}`);
  else parts.push("Nowhere to go yet: take the places around you.");
  if (to && (!at || to.id !== at.id)) parts.push(`on the way to ${v0(to)}`);
  $("going").textContent = parts.join(", ") + ".";
  $("nearest").hidden = !st.target;
  for (const b of $("order").querySelectorAll("button")) b.setAttribute("aria-pressed", b.dataset.order === (st.order || "even"));
}

const el = (tag, text, cls) => { const e = document.createElement(tag); if (text) e.textContent = text; if (cls) e.className = cls; return e; };
const row = (cls, ...kids) => { const li = el("li", "", cls); li.append(...kids); return li; };

function past() {
  const recent = [...(view.state.recent || [])].reverse();
  $("past").replaceChildren(...(recent.length ? recent.map((d) => row(d.won ? "won" : "lost", el("b", d.name),
    el("span", `${d.xp} XP, ${d.gold} gold${d.levels ? (d.levels > 1 ? `. ${d.levels} new levels!` : ". A new level!") : ""}`),
    el("span", d.won ? `${d.hp > 0 ? `Taken with ${Math.ceil(d.hp * SHOWN)} health left` : "Taken with the last blow, as your guild fell"}${d.relic ? `. ${d.relic} is yours: set it in a tree in the town` : ""}` : `${d.hp > 0 ? "It held" : "Beaten back"}${d.why ? `. ${d.why}` : ", it stays with the enemy"}`)))
    : [row("empty", "None yet. Up to five turns of your Claude sessions decide one.")]));
}

function advs() {
  const list = Object.entries(view.state.adventurers || {}).map(([id, a]) => ({ ...a, id })).sort((a, b) => (a.last < b.last ? 1 : -1));
  const doing = (a) => (a.inTurn ? "In the fight" : "By the fire");
  $("advs").replaceChildren(...(list.length ? list.map((a) => row("", el("b", a.name), el("span", many(a.pushes, "push", "pushes"))))
    : [row("empty", "Nobody yet. Your next Claude session brings the first.")]));
  // the ones seen last stand in the hall, as many as the floor has room for
  $("floor").replaceChildren(...list.slice(0, matchMedia("(max-width: 1250px)").matches ? 2 : 3).map((a) => {
    const box = el("div", "", "who1"), img = el("img", "", "i"), slip = el("div", "", "slip");
    img.onload = () => { img.style.setProperty("--w", img.naturalWidth); img.style.setProperty("--h", img.naturalHeight); };
    img.alt = ""; standing(a.id, a.name).then((src) => { img.src = src; }).catch(() => {});
    slip.append(el("b", a.name), el("small", `${doing(a)}, ${many(a.pushes, "push", "pushes")}`));
    box.append(img, slip);
    return box;
  }));
}

/** After an absence: everything that happened since, added up (away.js). It can be opened again in the hall. */
function recapSince(was) {
  const lines = was && summary(was, view), st = view.state;
  remember();
  if (!lines) return;
  const f = st.place?.fight;
  if (f) lines.push(`Now: ${st.place.name}, ${f.Opened ? `push ${f.Opened} of ${st.place.pushes || lane.PUSHES}, ${Math.ceil(f.HP * SHOWN)} health` : "not started"}.`);
  keep({ lines });
  const key = new Set(["out", "fall", "rise", "last", "won", "lost"]);
  tell(lines, (st.place?.beats || []).filter((b) => key.has(b.b)).slice(-10));
}
function tell(lines, beats) {
  $("again").hidden = !kept().lines;
  $("rspend").hidden = !view.points;
  lane.recap(lines, beats);
}
$("again").onclick = () => tell(kept().lines, []);
$("rspend").onclick = () => { location.href = "/guild/town#upgrades"; };

/** Tells the server where the guild goes: a place, or the order it follows on its own. */
async function steer(path, body) {
  $("note").textContent = "";
  const r = await fetch("/guild/" + path, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(body) }).catch(() => null);
  if (!r?.ok) {
    const why = r?.status === 400 ? (await r.json().catch(() => ({}))).error : "";
    $("note").textContent = why ? why[0].toUpperCase() + why.slice(1) + "." : "That didn't reach the server. Try again."; return;
  }
  const was = view.state.place?.id, v = await r.json();
  take(v);
  const now = v.state.place;
  if (now && now.id !== was) lane.arrive(atPlace(now));
  $("note").textContent = !v.state.target && v.state.shy ? `After the loss your adventurers take safe ground once, then ${v.state.order || "even"} fights.` : !v.state.target ? `Your adventurers choose their own ground: ${v.state.order || "even"} fights, near the hall first.` : now && now.id === v.state.target
    ? `Your adventurers fight at ${now.name} next.` : `Your adventurers go there place by place, after ${now?.name || "this place"}.`;
}

const pick = (id) => { if (id) { done("map"); hint(view, scened); } return steer("target", { id }); };
$("order").onclick = (e) => { const o = e.target.closest("button")?.dataset.order; if (o) steer("order", { order: o }); };

// ------------------------------------------------------------------ listening
let refetch = null;
function again(ms = 400, numbers = false) { // numbers: a turn ended, only the totals are wanted
  clearTimeout(refetch);
  refetch = setTimeout(async () => {
    try {
      const v = await load();
      const was = view?.state.place?.id;
      take(v);
      if (numbers) { /* the lane has it already */ }
      else if (!lane.busy()) lane.sync(v.state);
      else if (v.state.place && v.state.place.id !== was) { /* the arrive beat is already queued */ }
      remember();
    } catch { /* the stream's next news tries again */ }
  }, ms);
}

// the guild was reset (the debug panel): nothing on this page is true any more
function startOver() {
  try { localStorage.removeItem(KEY); } catch { /* private window */ }
  location.reload();
}

function news(n) {
  if (n.reset) { startOver(); return; }
  lane.play(n);
  if (n.next) lane.arrive(atPlace(n.next));
  if (view) {
    view.state.level = n.level; view.state.gold = n.gold;
    view.state.tally.Events++; sums.events++;
    if (n.new || n.decided || n.next) again();
    else if (n.beats.some((b) => b.b === "home")) again(400, true);
    else { side(view); remember(); }
  }
}

function listen() {
  const es = new EventSource("/guild/stream");
  let opened = false;
  es.addEventListener("hello", () => { opened = true; $("link").textContent = "Listening to your Claude"; again(0); });
  es.onerror = () => { $("link").textContent = "Lost the server, trying again…"; };
  es.addEventListener("news", (e) => {
    let n;
    try { n = JSON.parse(e.data); } catch { return; }
    news(n);
  });
  // Some proxies hold a stream back (Cloudflare's quick tunnels): then ask for the state now and
  // then, and play the beats added since.
  setTimeout(() => { if (!opened) { es.close(); poll(); } }, 5000);
  // (a stream that reconnects says hello again, which loads the state again)
}

async function poll() {
  $("link").textContent = "Following your Claude (every few seconds)";
  for (;;) {
    await new Promise((ok) => setTimeout(ok, 3000));
    if (document.hidden) continue;
    let v;
    try { v = await load(); } catch { $("link").textContent = "Lost the server, trying again…"; continue; }
    $("link").textContent = "Following your Claude (every few seconds)";
    const was = view.state, now = v.state, beatsWere = was.place?.beats?.length || 0;
    if (now.tally.Events === was.tally.Events) continue;
    if (now.tally.Events < was.tally.Events) { startOver(); return; }
    take(v);
    if (now.place && was.place && now.place.id === was.place.id) {
      // the same place: the beats past the ones already played (the server keeps the last 600)
      const fresh = (now.place.beats || []).slice(Math.min(beatsWere, now.place.beats.length));
      if (fresh.length) lane.play({ adv: fresh[fresh.length - 1].adv, beats: fresh });
    } else if (now.place) {
      lane.arrive(now.place);
      lane.play({ adv: "", beats: now.place.beats || [] });
    }
    remember();
  }
}

// the debug panel played turns faster than the lane can show them
addEventListener("guild-jump", async () => {
  try { const v = await load(); take(v); lane.jump(v.state); remember(); } catch { /* the next news tries again */ }
});
$("sound").onclick = (e) => {
  const on = e.currentTarget.getAttribute("aria-pressed") !== "true";
  e.currentTarget.setAttribute("aria-pressed", on); e.currentTarget.title = "Sound: " + (on ? "on" : "off"); lane.setMute(!on);
};
// ------------------------------------------------------------------ scenes
// a tab left open comes back like a visit: what was missed is added up, not played
let hidden = null;
document.addEventListener("visibilitychange", async () => {
  if (document.hidden) { hidden = sums && { at: Date.now(), was: { ...sums } }; return; }
  const left = hidden; hidden = null;
  if (!left || Date.now() - left.at < AWAY) { remember(); return; }
  try { const v = await load(); take(v); lane.jump(v.state); recapSince(left.was); } catch { /* the stream's next news tries again */ }
});

const SCENES = { battle: "battle", map: "mapscene", hall: "hall" };
function scene() {
  const name = location.hash.slice(1) in SCENES ? location.hash.slice(1) : "battle";
  scened = name;
  if (view) hint(view, name);
  for (const [k, id] of Object.entries(SCENES)) $(id).classList.toggle("on", k === name);
  for (const a of document.querySelectorAll("[data-scene]")) {
    a.classList.toggle("on", a.dataset.scene === name);
    if (a.dataset.scene === name) a.setAttribute("aria-current", "page"); else a.removeAttribute("aria-current");
  }
}
addEventListener("hashchange", scene);
scene();

$("home").onclick = () => map.centre(map.hall());
$("here").onclick = () => map.centre(map.fighting() || map.hall());
$("nearest").onclick = () => pick("");

try {
  const v = await load();
  take(v);
  lane.sync(v.state);
  const { was, lines } = kept();
  $("again").hidden = !lines;
  if (was && Date.now() - was.now >= AWAY) recapSince(was); else remember();
} catch {
  $("link").textContent = "Couldn't load your guild. Reload the page to try again.";
}
listen();
