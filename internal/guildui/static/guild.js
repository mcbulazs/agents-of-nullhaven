// The guild page (docs/plans/guild-p1.md G7): the open place live on the lane, the map, the places
// decided and the adventurers. The server decides everything; this draws it and sends the one
// choice made here, where the guild goes next.
import * as lane from "./lane.js";
import * as map from "./guildmap.js";

const $ = (id) => document.getElementById(id);
const KEY = "aon-guild-seen"; // the tally's event count when this browser last looked
let view = null, byId = new Map();

const many = (n, one, more) => (n === 1 ? `1 ${one}` : `${n} ${more}`);
const remember = (events) => { try { localStorage.setItem(KEY, String(events)); } catch { /* private window */ } };
const seenBefore = () => { try { return Number(localStorage.getItem(KEY)) || 0; } catch { return 0; } };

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
  view = v;
  byId = new Map(v.places.map((p) => [p.id, p]));
  if (v.state.place) v.state.place = atPlace(v.state.place);
  lane.learn(v.state);
  map.show(v, pick);
  stats();
  past();
  advs();
  going();
}

function stats() {
  const st = view.state;
  $("level").textContent = st.level;
  $("xptext").textContent = `${st.xp} of ${view.need} XP to level ${st.level + 1}`;
  $("xpfill").style.width = Math.min(100, (100 * st.xp) / view.need) + "%";
  $("gold").textContent = st.gold;
  $("points").textContent = view.points ? many(view.points, "point", "points") + " to spend in the buildings" : "";
}

function going() {
  const st = view.state, at = st.place, to = st.target && byId.get(st.target);
  const parts = [];
  if (at) parts.push(`Fighting at ${at.name}`);
  else parts.push("Nowhere to go yet: take the places around you.");
  if (to && (!at || to.id !== at.id)) parts.push(`on the way to ${to.name}`);
  $("going").textContent = parts.join(", ") + ".";
  $("nearest").hidden = !st.target;
}

function past() {
  const recent = [...(view.state.recent || [])].reverse();
  $("past").replaceChildren(...(recent.length ? recent : [null]).map((d) => {
    const li = document.createElement("li");
    if (!d) { li.textContent = "None yet. Five turns of your Claude sessions decide one."; return li; }
    li.className = d.won ? "won" : "lost";
    const b = document.createElement("b"); b.textContent = d.name;
    const small = document.createElement("small");
    small.textContent = `${d.xp} XP, ${d.gold} gold${d.levels ? `, ${many(d.levels, "level", "levels")} up` : ""}`;
    li.append(b, d.won ? `: taken with ${Math.max(1, Math.ceil(d.hp))} health left` : ": beaten back, it stays with the enemy", small);
    return li;
  }));
}

function advs() {
  const list = Object.values(view.state.adventurers || {}).sort((a, b) => (a.last < b.last ? 1 : -1));
  $("advs").replaceChildren(...(list.length ? list : [null]).map((a) => {
    const li = document.createElement("li");
    if (!a) { li.textContent = "Nobody yet. Your next Claude session brings the first."; return li; }
    const small = document.createElement("small");
    small.textContent = many(a.pushes, "push", "pushes") + " finished";
    li.append(a.name, small);
    return li;
  }));
}

// After an absence, what happened since this browser last looked, as a few lines.
function recapSince(v) {
  const before = seenBefore(), st = v.state;
  remember(st.tally.Events);
  if (!before || st.tally.Events <= before) return;
  const lines = [], acts = st.tally.Events - before;
  lines.push(`${many(acts, "action", "actions")} by your Claude sessions.`);
  // the places decided since: those after the last one this browser could know about are not
  // told apart by time here, so the recap names the latest few
  const fresh = (st.recent || []).slice(-Math.min(4, Math.ceil(acts / 10) + 1));
  for (const d of fresh.reverse()) lines.push(d.won ? `${d.name} taken with ${Math.max(1, Math.ceil(d.hp))} health left.` : `Beaten back at ${d.name}.`);
  const f = st.place?.fight;
  if (f) lines.push(`Now: ${st.place.name}, ${f.Opened ? `push ${f.Opened} of ${lane.PUSHES}, ${Math.ceil(f.HP)} health` : "not started"}.`);
  const key = new Set(["out", "fall", "rise", "last", "won", "lost"]);
  lane.recap(lines, (st.place?.beats || []).filter((b) => key.has(b.b)).slice(-10));
}

async function pick(id) {
  $("note").textContent = "";
  const r = await fetch("/guild/target", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ id }) }).catch(() => null);
  if (!r?.ok) { $("note").textContent = r?.status === 400 ? "You can't go there." : "That didn't reach the server. Try again."; return; }
  const was = view.state.place?.id, v = await r.json();
  take(v);
  const now = v.state.place;
  if (now && now.id !== was) lane.arrive(atPlace(now));
  $("note").textContent = !v.state.target ? "Your adventurers go to the nearest open place." : now && now.id === v.state.target
    ? `Your adventurers fight at ${now.name} next.` : `Your adventurers go there place by place, after ${now?.name || "this place"}.`;
}

// ------------------------------------------------------------------ listening
let refetch = null;
function again(ms = 400) {
  clearTimeout(refetch);
  refetch = setTimeout(async () => {
    try {
      const v = await load();
      const was = view?.state.place?.id;
      take(v);
      if (!lane.busy()) lane.sync(v.state);
      else if (v.state.place && v.state.place.id !== was) { /* the arrive beat is already queued */ }
      remember(v.state.tally.Events);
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
    if (n.new || n.decided || n.next) again(); else stats();
    view.state.tally.Events++;
    remember(view.state.tally.Events);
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
    remember(now.tally.Events);
  }
}

// the debug panel played turns faster than the lane can show them
addEventListener("guild-jump", async () => {
  try { const v = await load(); take(v); lane.jump(v.state); remember(v.state.tally.Events); } catch { /* the next news tries again */ }
});
$("sound").onclick = (e) => {
  const on = e.currentTarget.getAttribute("aria-pressed") !== "true";
  e.currentTarget.setAttribute("aria-pressed", on); e.currentTarget.textContent = "Sound: " + (on ? "on" : "off"); lane.setMute(!on);
};
$("home").onclick = () => map.centre(map.hall());
$("here").onclick = () => map.centre(map.fighting() || map.hall());
$("nearest").onclick = () => pick("");

try {
  const v = await load();
  take(v);
  lane.sync(v.state);
  recapSince(v);
} catch {
  $("link").textContent = "Couldn't load your guild. Reload the page to try again.";
}
listen();
