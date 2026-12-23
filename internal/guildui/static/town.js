// The town page: the map (townmap.js) with the buildings on the plots the player picked, and their
// trees in a window over it (docs/plans/guild-p1.md G8, from the trees test page). Like PoE2: a click plans the chain from your tree to a node (as far as your points
// reach), or plans giving a node back; Undo and Cancel work on the plan; Save sends it to the
// server, which checks it and keeps it. Hover shows a node.
import { TREES, ORDER, NODES, FX, RINGS, RING_AT, held, frontier, canRefund, stats, lines, grown, ringsOpen, settable } from "./trees.js";
import { side, many } from "./side.js";
import { symbols, picture, badge, houseOf } from "./nodeart.js";
import { hint } from "./hints.js";
import { townMap, KINDS, NAMES, ROOM, pic, spent, stage } from "./townmap.js";

const $ = (id) => document.getElementById(id);
const S = 62; // pixels per tree unit
let seen = null; // the server's last view, for the hints
let GOLD = 2; // a point given back (the server's, from its view)
const st = { taken: [], add: [], drop: [], undo: [], tab: "hall", hover: null, level: 1, gold: 0, ready: false, saving: false, town: {}, buildings: {}, levels: {}, relics: [] };
window.trees = st;

const budget = () => st.level - 1;
/** What the guild would hold with the plan saved. */
const planned = () => [...st.taken.filter((id) => !st.drop.includes(id)), ...st.add];
const left = () => budget() - planned().length;
const locked = (t, list = planned()) => t !== "hall" && !held(list).has(TREES[t].nodes[0][0]);
const KIND = { r: "Start", s: "Small", n: "Notable", k: "Keystone", u: "Building", x: "Relic" };
const free = (id) => NODES.get(id).kind === "r";
const ripe = (id) => grown(id, st.levels); // its building has grown enough for its ring
const esc = (t) => t.replace(/&/g, "&amp;").replace(/</g, "&lt;");

/** The cheapest chain of untaken nodes from the guild's tree to id (roots come free with their house). */
function chain(id, list) {
  const h = held(list);
  if (h.has(id)) return [];
  const dist = new Map(), prev = new Map(), dq = [];
  for (const x of h) { dist.set(x, 0); dq.push(x); }
  while (dq.length) {
    const x = dq.shift();
    for (const y of NODES.get(x).links) {
      // a house's root is reached only through its building in the hall
      if (free(y) && NODES.get(x).kind !== "u") continue;
      if (!ripe(y) || !settable(y, list, st.relics)) continue;
      const d = dist.get(x) + (free(y) ? 0 : 1);
      if (dist.has(y) && dist.get(y) <= d) continue;
      dist.set(y, d); prev.set(y, x);
      free(y) ? dq.unshift(y) : dq.push(y);
    }
  }
  if (!dist.has(id)) return null;
  const path = [];
  for (let x = id; !h.has(x); x = prev.get(x)) if (!free(x)) path.unshift(x);
  return path;
}

function remember() { st.undo.push({ add: [...st.add], drop: [...st.drop] }); }
/** Keeps only the planned nodes that still connect, in order. */
function tidy() {
  let list = st.taken.filter((id) => !st.drop.includes(id));
  const keep = [];
  for (const id of st.add) if (frontier(list, st.relics).has(id)) { keep.push(id); list = [...list, id]; }
  st.add = keep;
}

function click(id) {
  const n = NODES.get(id);
  if (n.kind === "r") return;
  remember();
  if (st.add.includes(id)) { st.add = st.add.filter((x) => x !== id); tidy(); }
  else if (st.taken.includes(id) && !st.drop.includes(id)) { if (canRefund(planned(), id)) { st.drop.push(id); tidy(); } else st.undo.pop(); }
  else {
    const c = chain(id, planned());
    if (!c || !c.length || left() <= 0) st.undo.pop();
    else for (const x of c.slice(0, left())) { // the way may lead over nodes about to be given back: those are kept
      if (st.drop.includes(x)) st.drop = st.drop.filter((y) => y !== x); else st.add.push(x);
    }
  }
  draw();
}

function drawTabs() {
  const list = planned(), per = {}, plan = {};
  for (const id of st.taken) per[NODES.get(id).tree] = (per[NODES.get(id).tree] || 0) + 1;
  for (const id of [...st.add, ...st.drop]) plan[NODES.get(id).tree] = true;
  $("tabs").replaceChildren(...ORDER.map((t) => {
    const b = document.createElement("button");
    b.className = "tab" + (t === st.tab ? " on" : "") + (locked(t, list) ? " locked" : "");
    b.title = t === "hall" ? "" : `Level ${st.levels[t] || 0}`;
    b.innerHTML = TREES[t].name + (per[t] ? `<b>${per[t]}</b>` : "") + (plan[t] ? " ✦" : "") + (matches(t) ? `<i class="hits">${matches(t)}</i>` : "") + (locked(t, list) ? " 🔒" : "");
    b.onclick = () => { st.tab = t; draw(); };
    return b;
  }));
}

/** Which way a road leaves node n towards other: along the straightest road that comes into n, or
 *  straight at other when no road carries on (an end, a sharp turn). Returns a unit vector or null. */
function heading(n, other) {
  let best = null, bd = 0.25;
  const ox = other.x - n.x, oy = other.y - n.y, ol = Math.hypot(ox, oy);
  for (const id of n.links) {
    const m = NODES.get(id);
    if (m === other || m.tree !== n.tree) continue;
    const mx = n.x - m.x, my = n.y - m.y, ml = Math.hypot(mx, my), d = (mx * ox + my * oy) / (ml * ol);
    if (d > bd) { bd = d; best = m; }
  }
  if (!best) return null;
  const tx = other.x - best.x, ty = other.y - best.y, tl = Math.hypot(tx, ty);
  return [tx / tl, ty / tl];
}

/** A line between two nodes: a piece of their circle when both sit on the same orbit, else a curve
 *  that carries on from the roads into both ends. */
function link(a, b) {
  const x1 = a.x * S, y1 = a.y * S, x2 = b.x * S, y2 = b.y * S;
  if (a.orbit && b.orbit && a.orbit.name === b.orbit.name) {
    const turn = ((b.orbit.a - a.orbit.a + 540) % 360) - 180;
    return `M${x1} ${y1}A${a.orbit.r * S} ${a.orbit.r * S} 0 0 ${turn > 0 ? 1 : 0} ${x2} ${y2}`;
  }
  const len = Math.hypot(x2 - x1, y2 - y1) * 0.38, ha = heading(a, b), hb = heading(b, a);
  const c1 = ha ? [x1 + ha[0] * len, y1 + ha[1] * len] : [x1 + (x2 - x1) * 0.38, y1 + (y2 - y1) * 0.38];
  const c2 = hb ? [x2 + hb[0] * len, y2 + hb[1] * len] : [x2 + (x1 - x2) * 0.38, y2 + (y1 - y2) * 0.38];
  return `M${x1} ${y1}C${c1[0]} ${c1[1]} ${c2[0]} ${c2[1]} ${x2} ${y2}`;
}

/** The search: every word has to be in a node's name, in what it does, in its kind or in its building's name. */
const says = (n) => (n.kind === "u" ? [`Opens the ${TREES[houseOf(n)].name} and its tree`] : lines(n.fx));
const TEXT = new Map([...NODES.values()].filter((n) => n.kind !== "r").map((n) => [n.id, [n.name, ...says(n), KIND[n.kind], TREES[n.tree].name].join(" ").toLowerCase()]));
const asked = () => (st.find || "").split(/\s+/).filter(Boolean);
const found = (n) => !!st.find && TEXT.has(n.id) && asked().every((w) => TEXT.get(n.id).includes(w));
const matches = (t) => (st.find ? TREES[t].nodes.filter(([id]) => found(NODES.get(id))).length : 0);
/** What was found, nodes with the words in their name first, then the open building's. */
function hits() {
  if (!st.find) return [];
  const named = (n) => asked().every((w) => n.name.toLowerCase().includes(w)), rank = (n) => (named(n) ? 0 : 10) + (n.tree === st.tab ? 0 : 1 + ORDER.indexOf(n.tree));
  return [...NODES.values()].filter(found).sort((a, b) => rank(a) - rank(b));
}
const bold = (t) => { let out = esc(t); const w = asked().map((x) => esc(x).replace(/[.*+?^${}()|[\]\\]/g, "\\$&")); return w.length ? out.replace(new RegExp(`(${w.join("|")})(?![^&]*;)`, "gi"), "<mark>$1</mark>") : out; };
let quiet = 0; // until when a node sliding under a resting pointer shows nothing
let listed = []; // the list keeps its order while you walk through it
function search() {
  st.find = $("find").value.trim().toLowerCase(); st.at = null; st.list = !!st.find; listed = hits();
  $("found").textContent = st.find ? (listed.length ? many(listed.length, "node", "nodes") : "Nothing found") : "";
  draw(); $("results").scrollTop = 0;
}
function drawResults() {
  const box = $("results"), now = planned();
  box.hidden = !st.list || !listed.length; if (box.hidden) return;
  box.innerHTML = listed.map((n) => `<button type="button" data-id="${n.id}"${n.id === st.at ? ' class="on" aria-current="true"' : ""}>${badge(n)}<span><b>${bold(n.name)}</b> <small>${TREES[n.tree].name}${n.kind === "k" ? ", keystone" : ""}${now.includes(n.id) ? ", taken" : !ripe(n.id) ? `, opens at level ${RINGS[n.ring]}` : ""}</small><em>${says(n).map(bold).join("<br>")}</em></span></button>`).join("");
}
$("results").onclick = (e) => { const b = e.target.closest("button"); if (b) go(b.dataset.id); };
/** Shows a node: its building's tree, moved so the node is in the middle of what the list leaves free. */
function go(id) {
  const n = NODES.get(id); st.at = id; st.tab = n.tree; quiet = performance.now() + 500;
  if (innerWidth <= 1000) st.list = false; // there the list would cover the tree
  draw();
  const r = $("tree").getBoundingClientRect(), b = bounds(), v = viewOf(r, b);
  v.z = Math.max(v.z, Math.min(5, 1 / whole(r, b)));
  v.x = n.x * S - (st.list ? $("results").offsetWidth / 2 : 0) / (whole(r, b) * v.z); v.y = n.y * S; look();
  $("results").querySelector(".on")?.scrollIntoView({ block: "nearest" });
  const g = $("tree").querySelector(`g[data-id="${id}"]`); if (g) tip(id, g);
}
/** The next or the previous one in the list. */
function step(d) { if (!listed.length) return; const i = listed.findIndex((n) => n.id === st.at); go(listed[i < 0 ? (d > 0 ? 0 : listed.length - 1) : (i + d + listed.length) % listed.length].id); }

function drawTree() {
  const t = TREES[st.tab], svg = $("tree"), list = planned(), h = held(st.taken.filter((id) => !st.drop.includes(id))), will = held(list), next = frontier(list, st.relics);
  const can = left() > 0;
  let out = symbols;
  const open = st.tab === "hall" ? 3 : ringsOpen(st.levels[st.tab] || 0);
  if (st.tab !== "hall") for (let i = 1; i < RING_AT.length; i++) {
    const R = RING_AT[i] * S, shut = i > open;
    out += `<circle cx="0" cy="0" r="${R}" fill="none" stroke="${shut ? "#c4923a" : "#1d4652"}" stroke-width="2" stroke-dasharray="${shut ? "3 9" : "1 12"}" stroke-linecap="round" opacity=".7"/>`;
    if (shut) out += `<text class="ring" x="0" y="${-R - 9}" text-anchor="middle" fill="#e0b45c">Opens at level ${RINGS[i]}</text>`;
  }
  for (const [id] of t.nodes) {
    const a = NODES.get(id);
    for (const l of a.links) {
      const b = NODES.get(l);
      if (b.tree !== st.tab || l < id) continue;
      const on = h.has(id) && h.has(l), shut = !ripe(id) || !ripe(l), plan = will.has(id) && will.has(l) && !on;
      out += `<path d="${link(a, b)}" fill="none" stroke="${on ? "#f2c66d" : plan ? "#9fd8ff" : "#2c5a66"}" stroke-width="${on || plan ? 5 : 3}" stroke-linecap="round"${shut ? ' opacity=".45"' : ""}/>`;
    }
  }
  for (const [id] of t.nodes) {
    const n = NODES.get(id), x = n.x * S, y = n.y * S;
    const has = h.has(id), add = st.add.includes(id), drop = st.drop.includes(id), shut = !ripe(id), near = can && !shut && next.has(id);
    const fill = drop ? "#5a2018" : has ? "#6b4a1c" : add ? "#2c5a78" : near ? "#3d2f1c" : "#0d2c36";
    const stroke = drop ? "#e8907a" : add ? "#9fd8ff" : id === st.hover ? "#ffffff" : has ? "#ffd982" : near ? "#c4923a" : n.kind === "x" ? "#d0563c" : "#40707b";
    const r = { r: 25, s: 16, n: 23, k: 30, u: 25, x: 29 }[n.kind], empty = n.relic && !st.relics.includes(n.relic);
    const shape = n.kind === "k" ? `<polygon points="${[0, 1, 2, 3, 4, 5].map((i) => `${x + r * Math.cos(i * Math.PI / 3)},${y + r * Math.sin(i * Math.PI / 3)}`).join(" ")}"`
      : n.kind === "x" ? `<path d="M${x} ${y - r}L${x + r} ${y}L${x} ${y + r}L${x - r} ${y}Z"${empty ? ' stroke-dasharray="4 4"' : ""}`
      : n.kind === "u" ? `<rect x="${x - r}" y="${y - r}" width="${2 * r}" height="${2 * r}" rx="3"` : `<circle cx="${x}" cy="${y}" r="${r}"`;
    const hit = found(n);
    if (hit) out += `<circle cx="${x}" cy="${y}" r="${r + 8}" fill="#ffe9a02e" stroke="#ffe9a0" stroke-width="2.5"/>`;
    if (id === st.at) out += `<circle class="here" cx="${x}" cy="${y}" r="${r + 14}" fill="none" stroke="#fff" stroke-width="3"/>`;
    out += `<g data-id="${id}" class="node${has ? " has" : add ? " add" : near ? " near" : ""}${st.find && !hit ? " miss" : ""}" style="cursor:pointer"${shut && !hit ? ' opacity=".5"' : ""}>${shape} fill="${fill}" stroke="${stroke}" stroke-width="${has || add || drop || id === st.hover ? 3 : 2}"/>${empty ? "" : picture(n, x, y, { r: 42, s: 24, n: 34, k: 42, u: 42, x: 32 }[n.kind])}`;
    // a bigger, invisible target so small nodes are easy to hit
    out += `<circle cx="${x}" cy="${y}" r="${Math.max(r, 18)}" fill="transparent" class="hit"/>`;
    if (n.kind !== "s") out += `<text class="name ${n.kind}" x="${x}" y="${y + r + 3}" text-anchor="middle" fill="${has || add || hit ? "#fff2c0" : "#b9cfcb"}">${empty ? "Empty socket" : n.name}</text>`;
    out += `</g>`;
  }
  svg.innerHTML = out;
  look();
  svg.style.opacity = locked(st.tab, list) && !st.find ? 0.5 : 1;
  for (const g of svg.querySelectorAll("g")) {
    g.onclick = () => { if (!moved) click(g.dataset.id); };
    g.onpointerenter = () => { if (performance.now() > quiet) tip(g.dataset.id, g); };
    g.onpointerleave = () => { st.hover = null; $("tip").hidden = true; };
  }
  $("treehint").textContent = locked(st.tab, list) ? `Build the ${t.name} in the Town hall's tree first (you can plan it from here).` : t.text;
  drawGrowth();
}

// --- looking around a tree: drag, wheel or pinch, + and − ---
const views = {}; // tab → { x, y, z } (the middle, in tree pixels, and the zoom; 1 = the whole tree)
let moved = false;
const fingers = new Map();
function bounds() {
  const ns = TREES[st.tab].nodes.map(([id]) => NODES.get(id)), xs = ns.map((n) => n.x * S), ys = ns.map((n) => n.y * S), pad = 60;
  const x0 = Math.min(-200, Math.min(...xs) - pad), x1 = Math.max(200, Math.max(...xs) + pad), y0 = Math.min(...ys) - pad, y1 = Math.max(...ys) + pad;
  return { x0, x1, y0, y1 };
}
/** Pixels of the window per tree pixel with the whole tree in it. */
const whole = (r, b) => Math.min(r.width / (b.x1 - b.x0), r.height / (b.y1 - b.y0)) || 1;
const READ = 0.9; // the zoom from which the pictures on small nodes can be told apart
/** A tree opens at a size that can be read: the rings that are open, or less of it; ⌂ shows the whole. */
function viewOf(r, b) {
  if (views[st.tab]) return views[st.tab];
  if (st.tab === "hall") return (views.hall = { x: (b.x0 + b.x1) / 2, y: (b.y0 + b.y1) / 2, z: Math.max(1, Math.min(1.6, READ / whole(r, b))) });
  const open = ringsOpen(st.levels[st.tab] || 0), reach = ((RING_AT[open + 1] || 13) + 1) * S;
  return (views[st.tab] = { x: 0, y: 0, z: Math.min(5, Math.max(1, READ / whole(r, b), Math.min(2.6, Math.min(r.width, r.height) / (2 * reach) / whole(r, b)))) });
}
function look() {
  const svg = $("tree"), r = svg.getBoundingClientRect(); if (!r.width) return;
  const b = bounds(), v = viewOf(r, b), k = whole(r, b) * v.z, w = r.width / k, h = r.height / k;
  v.x = Math.max(b.x0, Math.min(b.x1, v.x)); v.y = Math.max(b.y0, Math.min(b.y1, v.y));
  svg.setAttribute("viewBox", `${v.x - w / 2} ${v.y - h / 2} ${w} ${h}`);
  // names keep their size on the screen; from far away only the biggest stay
  svg.style.setProperty("--u", 1 / Math.min(1.3, k)); svg.dataset.far = k < 0.5 ? 2 : k < 0.72 ? 1 : 0;
}
/** Zooms by f around a point of the window. */
function zoomTree(f, cx, cy) {
  const r = $("tree").getBoundingClientRect(), b = bounds(), v = viewOf(r, b), was = whole(r, b) * v.z;
  v.z = Math.max(0.9, Math.min(5, v.z * f));
  const now = whole(r, b) * v.z, dx = cx - r.left - r.width / 2, dy = cy - r.top - r.height / 2;
  v.x += dx / was - dx / now; v.y += dy / was - dy / now; look();
}
{
  const svg = $("tree"), middle = () => { const r = svg.getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; };
  svg.addEventListener("wheel", (e) => { e.preventDefault(); zoomTree(Math.exp(-e.deltaY * 0.0012), e.clientX, e.clientY); }, { passive: false });
  svg.addEventListener("pointerdown", (e) => { if (!fingers.size) moved = false; fingers.set(e.pointerId, { x: e.clientX, y: e.clientY, sx: e.clientX, sy: e.clientY }); });
  addEventListener("pointermove", (e) => {
    const f = fingers.get(e.pointerId); if (!f) return;
    if (!moved && Math.hypot(e.clientX - f.sx, e.clientY - f.sy) < 6) return; // still a click
    moved = true; $("tip").hidden = true;
    const other = [...fingers.entries()].find(([id]) => id !== e.pointerId)?.[1];
    if (other) zoomTree(Math.hypot(e.clientX - other.x, e.clientY - other.y) / (Math.hypot(f.x - other.x, f.y - other.y) || 1), (e.clientX + other.x) / 2, (e.clientY + other.y) / 2);
    else { const r = svg.getBoundingClientRect(), b = bounds(), v = viewOf(r, b), k = whole(r, b) * v.z; v.x -= (e.clientX - f.x) / k; v.y -= (e.clientY - f.y) / k; look(); }
    f.x = e.clientX; f.y = e.clientY;
  });
  for (const t of ["pointerup", "pointercancel"]) addEventListener(t, (e) => fingers.delete(e.pointerId));
  $("tin").onclick = () => zoomTree(1.35, ...middle()); $("tout").onclick = () => zoomTree(1 / 1.35, ...middle());
  $("tall").onclick = () => { const b = bounds(); views[st.tab] = { x: (b.x0 + b.x1) / 2, y: (b.y0 + b.y1) / 2, z: 1 }; look(); };
  addEventListener("resize", look);
}

/** How far the open building has grown, and from what. */
const FEEDS = { smithy: "places won that carry its anvil", weapons: "turns that edit, run things or send subagents", scouts: "turns that read and search", infirmary: "turns that get going again after a failure", tower: "turns answered without tools" };
function drawGrowth() {
  const b = st.buildings[st.tab], box = $("growth");
  box.hidden = !b; if (!b) return;
  const next = RINGS.find((l) => l > b.level);
  $("glevel").textContent = `${TREES[st.tab].name}, level ${b.level}`;
  $("gfill").style.width = Math.min(100, 100 * b.have / b.need) + "%";
  $("gtext").textContent = `Grows from ${FEEDS[st.tab]}${st.tab === "smithy" ? "" : ", and from places won that carry its picture"}. ${next ? `Its next ring opens at level ${next}.` : "All its rings are open."}`;
}

/** The tooltip: what a node does and what a click would do. */
function tip(id, g) {
  st.hover = id;
  const n = NODES.get(id), list = planned(), box = $("tip");
  const what = n.kind === "u" ? `Opens the ${TREES[ORDER.find((t) => TREES[t].unlock === n.id)].name} and its tree.` : n.kind === "r" ? "Free." : lines(n.fx).map(esc).join("<br>");
  let how = "";
  if (st.add.includes(id)) how = "Planned. Click to take it out of the plan.";
  else if (st.drop.includes(id)) how = `To be given back (${GOLD} gold). Click to keep it.`;
  else if (st.taken.includes(id)) how = canRefund(list, id) ? `Taken. Click to plan giving it back (${GOLD} gold).` : `<span class="no">Taken. Other nodes hang on it.</span>`;
  else if (n.relic && !st.relics.includes(n.relic)) how = `<span class="no">A stronghold holds this relic. Win it there and it can be set here.</span>`;
  else if (!settable(id, list, st.relics)) how = `<span class="no">Set in the ${TREES[NODES.get(list.find((x) => NODES.get(x).relic === n.relic)).tree].name}. Give it back there to move it.</span>`;
  else if (n.kind !== "r" && !ripe(id)) how = `<span class="no">Opens when the ${TREES[n.tree].name} reaches level ${RINGS[n.ring]} (now ${st.levels[n.tree] || 0}).</span>`;
  else if (n.kind !== "r") {
    const c = chain(id, list);
    how = !c ? `<span class="no">Can't be reached.</span>` : left() <= 0 ? `<span class="no">No points left.</span>`
      : c.length > left() ? `Click to plan ${left()} of the ${c.length} points on the way.` : `Click to plan: ${c.length} point${c.length > 1 ? "s" : ""}.`;
  }
  box.innerHTML = `${badge(n)}<div class="kind">${KIND[n.kind]} · ${TREES[n.tree].name}</div><b>${n.name}</b><div class="what">${what}</div>${how ? `<div class="how">${how}</div>` : ""}`;
  box.hidden = false;
  const r = g.querySelector(".hit").getBoundingClientRect(), p = box.parentElement.getBoundingClientRect();
  // beside the node, or under it where there is no room
  const w = box.offsetWidth, beside = r.right - p.left + 10, fits = beside + w <= p.width;
  const x = fits ? beside : Math.min((r.left + r.right) / 2 - p.left - w / 2, p.width - w - 4), y = fits ? r.top - p.top : r.bottom - p.top + 30;
  box.style.left = Math.max(4, x) + "px"; box.style.top = Math.max(4, y) + "px";
}

function drawSide() {
  const plan = st.add.length || st.drop.length, cost = st.drop.length * GOLD, short = cost > st.gold;
  $("pts").textContent = st.ready ? left() : "…"; $("ptsof").textContent = `of ${budget()} left (level ${st.level})`;
  $("gold").textContent = `You have ${st.gold} gold. Giving a point back costs ${GOLD}.`;
  $("plan").innerHTML = plan ? `Plan: <b>${st.add.length}</b> to take${st.drop.length ? `, <b>${st.drop.length}</b> to give back (${cost} gold${short ? ", more than you have" : ""})` : ""}` : "Click a node to plan the way to it.";
  $("save").disabled = !plan || short || st.saving; $("cancel").disabled = !plan; $("undo").disabled = !st.undo.length;
  $("reset").disabled = !st.taken.length;
  const s = stats(planned()), list = Object.entries(s).filter(([k, v]) => FX[k] && v);
  $("stats").innerHTML = list.length ? lines(Object.fromEntries(list)).map((t) => `<li>${esc(t)}</li>`).join("") : "<li>Nothing yet.</li>";
}

function draw() { drawSpend(); drawTabs(); drawResults(); drawTree(); drawSide(); if (st.hover) { const g = $("tree").querySelector(`g[data-id="${st.hover}"]`); if (g) tip(st.hover, g); else $("tip").hidden = true; } }

function note(text, bad) { $("note").textContent = text; $("note").className = bad ? "bad" : ""; }

function take(v) {
  const g = v.state;
  seen = v; side(v);
  st.town = g.town || {}; st.taken = [...(g.taken || [])]; st.level = g.level; st.gold = g.gold; GOLD = v.refund; st.ready = true;
  st.buildings = v.buildings || {}; st.relics = g.relics || []; st.levels = Object.fromEntries(Object.entries(st.buildings).map(([k, b]) => [k, b.level]));
}

async function save() {
  st.saving = true; drawSide();
  const r = await fetch("/guild/trees", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ taken: planned() }) }).catch(() => null);
  st.saving = false;
  if (!r) { note("That didn't reach the server. Try again.", true); drawSide(); return; }
  if (!r.ok) { const e = await r.json().catch(() => ({})); note(`Not saved: ${e.error || r.status}.`, true); drawSide(); return; }
  take(await r.json());
  const opened = KINDS.filter((k) => TREES[k] && k !== "hall" && !locked(k, st.taken) && !st.town[k]);
  st.add = []; st.drop = []; st.undo = [];
  note("Saved. It counts from the next place." + (opened.length ? ` The ${NAMES[opened[0]]} needs a plot: go back to the town and pick one.` : ""));
  draw(); redraw(); hints();
}

// --- the town ---
let map = null, placing = null, chosen = null;
function say(text, bad) { $("say").textContent = text; $("say").className = bad ? "bad" : ""; }
const opened = (k) => !TREES[k] || !locked(k, st.taken);
const purpose = (k) => (TREES[k] ? TREES[k].text : "It has no use yet.");

function drawSpend() {
  const n = Math.max(0, budget() - st.taken.length), plan = st.add.length || st.drop.length;
  $("spend").textContent = plan ? "Upgrades: plan not saved" : n ? `Upgrades: ${many(n, "point", "points")} to spend` : "Upgrades";
}
/** Draws the map, the list and the sign from the saved guild. */
function redraw() {
  if (!map) return;
  drawSpend();
  const done = map.set({ level: st.level, taken: st.taken, built: st.town, grown: st.levels });
  words();
  return done.catch(() => say("Some of the town's pictures didn't load. Reload the page to try again.", true));
}
function words() {
  const free = map.free(), room = placing ? free.filter((p) => map.fits(placing, p)).length : 0, next = map.next();
  if (placing) say(room ? `Pick a plot for the ${NAMES[placing]}: ${many(room, "has", "have")} room for it.` : `No free plot has room for the ${NAMES[placing]}. It needs a ${ROOM[map.need(placing)]} one.`);
  else say(`${many(free.length, "free plot", "free plots")}. ${next ? `The next opens at level ${next}.` : "The whole town is open."}`);
  const scroll = [$("list").scrollLeft, $("list").scrollTop];
  $("list").replaceChildren(...KINDS.map((k) => {
    const b = document.createElement("button"), i = document.createElement("img"), t = document.createElement("span"), m = document.createElement("small"), here = !!map.plotOf(k), can = opened(k);
    b.type = "button"; b.dataset.kind = k; i.src = pic(k + (here ? stage(k, st.taken, st.level, st.levels) : 1)); i.alt = "";
    m.textContent = placing === k ? "Click again to stop" : here ? (k === "hall" ? many(spent(k, st.taken), "point in it", "points in it") : TREES[k] ? `Level ${st.levels[k] || 0}, ${many(spent(k, st.taken), "point", "points")}` : "No use yet") : !can ? "Opens in the Town hall" : TREES[k] ? "Pick its plot" : `No use yet, ${ROOM[map.need(k)]} plot`;
    b.className = (placing === k ? "on" : "") + (can ? "" : " shut") + (can && !here && TREES[k] ? " wait" : ""); b.setAttribute("aria-pressed", placing === k);
    t.append(NAMES[k], m); b.append(i, t);
    b.onclick = () => { if (placing === k) place(null); else if (here) { place(null); map.look(k); choose(k); } else if (can) place(k); else { place(null); trees("hall"); } };
    return b;
  }));
  $("list").scrollTo(...scroll);
}
/** Starts picking a plot for a building (null: stops). */
function place(k) { if (!k && !placing) return; placing = k; if (k) choose(null); map.place(k).catch(() => {}); words(); }

/** The card of a building on the map. */
function choose(k) {
  chosen = k; $("card").hidden = !k; map?.choose(k);
  if (!k) return;
  const h = document.createElement("h3"), p = document.createElement("p"), d = document.createElement("div"), here = st.town[k] || { plot: map.plotOf(k).id, turned: false };
  h.textContent = NAMES[k]; p.textContent = purpose(k);
  const add = (text, f) => { const b = document.createElement("button"); b.type = "button"; b.textContent = text; b.onclick = f; d.append(b); };
  if (TREES[k]) add("Upgrades", () => trees(k));
  add("Turn", () => send(k, here.plot, !here.turned));
  if (k !== "hall") add("Move", () => place(k));
  if (!TREES[k]) add("Take down", () => send(k, "", false));
  add("Close", () => choose(null));
  $("card").replaceChildren(h, p, d); map.show();
}
const build = (plot) => send(placing, plot, false);
/** Asks the server to put a building somewhere, then shows what it kept. */
async function send(kind, plot, turned) {
  if (st.saving) return;
  st.saving = true;
  const r = await fetch("/guild/town", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ kind, plot, turned }) }).catch(() => null);
  st.saving = false; drawSide();
  if (!r?.ok) { const e = await r?.json().catch(() => null); say(r ? `That didn't work: ${e?.error || r.status}.` : "That didn't reach the server. Try again.", true); return; }
  st.town = (await r.json()).town;
  if (placing) { placing = null; map.place(null).catch(() => {}); }
  redraw(); choose(plot ? kind : null);
}
const hints = () => { if (seen) hint(seen, $("upgrades").hidden ? "town" : "tree", () => trees("hall")); };
/** The window with the trees, open at a building (null: closes it; a plan stays). */
function trees(k) {
  $("upgrades").hidden = !k;
  if (k) { st.tab = k; choose(null); draw(); $("shut").focus(); } else { drawSpend(); $("spend").focus(); }
  hints();
}
$("spend").onclick = () => trees(st.tab); $("shut").onclick = () => trees(null);
addEventListener("keydown", (e) => { if (e.key !== "Escape") return; if (!$("upgrades").hidden) trees(null); else { place(null); choose(null); } });

$("find").oninput = search;
$("find").onfocus = () => { if (st.find && !st.list) { st.list = true; drawResults(); } };
$("find").onkeydown = (e) => {
  if (e.key === "Enter" || e.key === "ArrowDown" || e.key === "ArrowUp") { e.preventDefault(); step(e.key === "ArrowUp" || e.shiftKey ? -1 : 1); }
  else if (e.key === "Escape" && $("find").value) { e.preventDefault(); e.stopPropagation(); $("find").value = ""; search(); } // the first Escape clears, the next closes
};
addEventListener("keydown", (e) => { if ((e.key === "/" || (e.key === "f" && (e.ctrlKey || e.metaKey))) && !$("upgrades").hidden && document.activeElement !== $("find")) { e.preventDefault(); $("find").focus(); $("find").select(); } });
$("undo").onclick = () => { const u = st.undo.pop(); if (u) { st.add = u.add; st.drop = u.drop; } note(""); draw(); };
$("cancel").onclick = () => { remember(); st.add = []; st.drop = []; note(""); draw(); };
$("save").onclick = save;
$("reset").onclick = () => { remember(); st.add = []; st.drop = st.taken.filter((id) => !free(id)); draw(); };
$("tree").onpointerleave = () => { st.hover = null; $("tip").hidden = true; };
try {
  const r = await fetch("/guild/state", { cache: "no-store" });
  if (!r.ok) throw new Error(r.status);
  const first = await r.json();
  take(first);
  draw(); hints();
  if (first.state.returned) note(`The trees are new and much bigger. ${many(first.state.returned, "point has", "points have")} come back to you, free, to spend again.`);
  map = await townMap({ onPick: choose, onPlot: build });
  await redraw();
  if (location.hash === "#upgrades") trees("hall");
} catch { say("Couldn't load your town. Reload the page to try again.", true); }
