// The trees test page (trees.html). Throwaway: nothing outlives a reload.
// Like PoE2: a click plans the chain from your tree to a node (as far as your points reach), or
// plans giving a node back; Undo and Cancel work on the plan; Save makes it real. Hover shows a node.
import { TREES, ORDER, NODES, FX, held, frontier, canRefund, stats, describe } from "./trees.js";
import { CLAUDES, TRAITS, place } from "./guildfight.js";

const $ = (id) => document.getElementById(id);
const S = 62; // pixels per tree unit
const GOLD = 10; // a point given back
const st = { taken: [], add: [], drop: [], undo: [], tab: "hall", refunds: 0, hover: null };
window.trees = st;

const budget = () => Number($("budget").value);
/** What the guild would hold with the plan saved. */
const planned = () => [...st.taken.filter((id) => !st.drop.includes(id)), ...st.add];
const left = () => budget() - planned().length;
const locked = (t, list = planned()) => t !== "hall" && !held(list).has(TREES[t].nodes[0][0]);
const KIND = { r: "Start", s: "Small", n: "Notable", k: "Keystone", u: "Building" };
const free = (id) => NODES.get(id).kind === "r";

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
      if (NODES.get(y).relic) continue; // no relics on this page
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
  for (const id of st.add) if (frontier(list).has(id)) { keep.push(id); list = [...list, id]; }
  st.add = keep;
}

function click(id) {
  const n = NODES.get(id);
  if (n.kind === "r") return;
  remember();
  if (st.add.includes(id)) { st.add = st.add.filter((x) => x !== id); tidy(); }
  else if (st.drop.includes(id)) st.drop = st.drop.filter((x) => x !== id);
  else if (st.taken.includes(id)) { if (canRefund(planned(), id)) { st.drop.push(id); tidy(); } else st.undo.pop(); }
  else {
    const c = chain(id, planned());
    if (!c || !c.length || left() <= 0) st.undo.pop();
    else st.add.push(...c.slice(0, left()));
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
    b.innerHTML = TREES[t].name + (per[t] ? `<b>${per[t]}</b>` : "") + (plan[t] ? " ✦" : "") + (locked(t, list) ? " 🔒" : "");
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
  if (!$("curves").checked) return `M${x1} ${y1}L${x2} ${y2}`;
  if (a.orbit && b.orbit && a.orbit.name === b.orbit.name) {
    const turn = ((b.orbit.a - a.orbit.a + 540) % 360) - 180;
    return `M${x1} ${y1}A${a.orbit.r * S} ${a.orbit.r * S} 0 0 ${turn > 0 ? 1 : 0} ${x2} ${y2}`;
  }
  const len = Math.hypot(x2 - x1, y2 - y1) * 0.38, ha = heading(a, b), hb = heading(b, a);
  const c1 = ha ? [x1 + ha[0] * len, y1 + ha[1] * len] : [x1 + (x2 - x1) * 0.38, y1 + (y2 - y1) * 0.38];
  const c2 = hb ? [x2 + hb[0] * len, y2 + hb[1] * len] : [x2 + (x1 - x2) * 0.38, y2 + (y1 - y2) * 0.38];
  return `M${x1} ${y1}C${c1[0]} ${c1[1]} ${c2[0]} ${c2[1]} ${x2} ${y2}`;
}

function drawTree() {
  const t = TREES[st.tab], svg = $("tree"), list = planned(), h = held(st.taken.filter((id) => !st.drop.includes(id))), will = held(list);
  const can = left() > 0;
  let out = "";
  for (const [id] of t.nodes) {
    const a = NODES.get(id);
    for (const l of a.links) {
      const b = NODES.get(l);
      if (b.tree !== st.tab || l < id) continue;
      const on = h.has(id) && h.has(l), plan = will.has(id) && will.has(l) && !on;
      out += `<path d="${link(a, b)}" fill="none" stroke="${on ? "#f2c66d" : plan ? "#9fd8ff" : "#4a3a5a"}" stroke-width="${on || plan ? 5 : 3}" stroke-linecap="round"/>`;
    }
  }
  for (const [id] of t.nodes) {
    const n = NODES.get(id), x = n.x * S, y = n.y * S;
    const has = h.has(id), add = st.add.includes(id), drop = st.drop.includes(id), near = can && frontier(list).has(id);
    const fill = drop ? "#5a2018" : has ? "#f2c66d" : add ? "#2c5a78" : near ? "#5a4020" : "#241a30";
    const stroke = drop ? "#e8907a" : add ? "#9fd8ff" : id === st.hover ? "#ffffff" : near ? "#f2c66d" : "#6a5a7a";
    const r = { r: 18, s: 10, n: 16, k: 21, u: 15 }[n.kind];
    const shape = n.kind === "k" ? `<polygon points="${[0, 1, 2, 3, 4, 5].map((i) => `${x + r * Math.cos(i * Math.PI / 3)},${y + r * Math.sin(i * Math.PI / 3)}`).join(" ")}"`
      : n.kind === "u" ? `<rect x="${x - r}" y="${y - r}" width="${2 * r}" height="${2 * r}" rx="3"` : `<circle cx="${x}" cy="${y}" r="${r}"`;
    out += `<g data-id="${id}" style="cursor:pointer">${shape} fill="${fill}" stroke="${stroke}" stroke-width="${add || drop || id === st.hover ? 3 : 2}"/>`;
    // a bigger, invisible target so small nodes are easy to hit
    out += `<circle cx="${x}" cy="${y}" r="${Math.max(r, 16)}" fill="transparent"/>`;
    if (n.kind !== "s") out += `<text x="${x}" y="${y + r + 15}" text-anchor="middle" font-size="13" fill="${has || add ? "#fff2c0" : "#b9a47e"}" font-family="Alegreya, serif">${n.name}</text>`;
    out += `</g>`;
  }
  svg.innerHTML = out;
  const ns = t.nodes.map(([id]) => NODES.get(id)), xs = ns.map((n) => n.x * S), ys = ns.map((n) => n.y * S), pad = 70;
  const x0 = Math.min(-200, Math.min(...xs) - pad), x1 = Math.max(200, Math.max(...xs) + pad), y0 = Math.min(...ys) - pad / 2, y1 = Math.max(...ys) + pad;
  svg.setAttribute("viewBox", `${x0} ${y0} ${x1 - x0} ${y1 - y0}`);
  svg.style.opacity = locked(st.tab, list) ? 0.5 : 1;
  for (const g of svg.querySelectorAll("g")) {
    g.onclick = () => click(g.dataset.id);
    g.onpointerenter = () => tip(g.dataset.id, g);
    g.onpointerleave = () => { st.hover = null; $("tip").hidden = true; };
  }
  $("treehint").textContent = locked(st.tab, list) ? `Build the ${t.name} in the Town hall's tree first (you can plan it from here).` : t.text;
}

/** The tooltip: what a node does and what a click would do. */
function tip(id, g) {
  st.hover = id;
  const n = NODES.get(id), list = planned(), box = $("tip");
  const what = n.kind === "u" ? `Opens the ${TREES[ORDER.find((t) => TREES[t].unlock === n.id)].name} and its tree.` : n.kind === "r" ? "Free." : describe(n.fx);
  let how = "";
  if (st.add.includes(id)) how = "Planned. Click to take it out of the plan.";
  else if (st.drop.includes(id)) how = `To be given back (${GOLD} gold). Click to keep it.`;
  else if (st.taken.includes(id)) how = canRefund(list, id) ? `Taken. Click to plan giving it back (${GOLD} gold).` : `<span class="no">Taken. Other nodes hang on it.</span>`;
  else if (n.kind !== "r") {
    const c = chain(id, list);
    how = !c ? `<span class="no">Can't be reached.</span>` : left() <= 0 ? `<span class="no">No points left.</span>`
      : c.length > left() ? `Click to plan ${left()} of the ${c.length} points on the way.` : `Click to plan: ${c.length} point${c.length > 1 ? "s" : ""}.`;
  }
  box.innerHTML = `<div class="kind">${KIND[n.kind]} · ${TREES[n.tree].name}</div><b>${n.name}</b><div class="what">${what}</div>${how ? `<div class="how">${how}</div>` : ""}`;
  box.hidden = false;
  const r = g.getBoundingClientRect(), p = box.parentElement.getBoundingClientRect();
  const x = Math.min(r.right - p.left + 10, p.width - 260), y = r.top - p.top;
  box.style.left = Math.max(4, x) + "px"; box.style.top = Math.max(4, y) + "px";
}

function drawSide() {
  const plan = st.add.length || st.drop.length;
  $("pts").textContent = left(); $("ptsof").textContent = `of ${budget()} left`; $("bv").textContent = budget();
  $("gold").textContent = st.refunds ? `Gold spent on giving points back: ${st.refunds * GOLD}` : `Giving a point back costs ${GOLD} gold.`;
  $("plan").innerHTML = plan ? `Plan: <b>${st.add.length}</b> to take${st.drop.length ? `, <b>${st.drop.length}</b> to give back (${st.drop.length * GOLD} gold)` : ""}` : "Click a node to plan the way to it.";
  $("save").disabled = $("cancel").disabled = !plan; $("undo").disabled = !st.undo.length;
  const s = stats(planned()), list = Object.entries(s).filter(([k]) => FX[k] && k !== "map");
  $("stats").innerHTML = list.length ? list.map(([k, v]) => `<li>${describe({ [k]: Math.round(v * 10) / 10 })}</li>`).join("") : "<li>Nothing yet.</li>";
  $("tv").textContent = "×" + Number($("tier").value).toFixed(2);
}

function draw() { drawTabs(); drawTree(); drawSide(); if (st.hover) { const g = $("tree").querySelector(`g[data-id="${st.hover}"]`); if (g) tip(st.hover, g); else $("tip").hidden = true; } }

function play() {
  const s = stats(planned()), tier = Number($("tier").value), n = 100;
  const rate = (c, traits) => { let w = 0; for (const t of traits) for (let i = 0; i < n; i++) w += place(s, t, tier, c, 1 + i * 7919).won; return Math.round(100 * w / (n * traits.length)); };
  const c = CLAUDES[$("claude").value], all = Object.keys(TRAITS);
  const rows = all.map((t) => `<tr><td>${TRAITS[t].name}</td><td>${rate(c, [t])}%</td></tr>`).join("");
  const others = Object.entries(CLAUDES).map(([k, o]) => `<tr><td>${o.name}</td><td>${rate(o, all)}%</td></tr>`).join("");
  $("result").innerHTML = `<b>${rate(c, all)}%</b> of places won${st.add.length || st.drop.length ? " (with the plan)" : ""}<table>${rows}</table><p class="hint">The same guild, other Claudes:</p><table>${others}</table>`;
}

$("claude").innerHTML = Object.entries(CLAUDES).map(([k, c]) => `<option value="${k}">${c.name}</option>`).join("");
$("budget").oninput = () => { while (planned().length > budget()) { if (st.add.length) st.add.pop(); else st.taken.pop(); } draw(); };
$("tier").oninput = drawSide;
$("play").onclick = play;
$("curves").onchange = draw;
$("undo").onclick = () => { const u = st.undo.pop(); if (u) { st.add = u.add; st.drop = u.drop; } draw(); };
$("cancel").onclick = () => { remember(); st.add = []; st.drop = []; draw(); };
$("save").onclick = () => { st.refunds += st.drop.length; st.taken = planned(); st.add = []; st.drop = []; st.undo = []; draw(); };
$("reset").onclick = () => { remember(); st.add = []; st.drop = st.taken.filter((id) => !free(id)); draw(); };
$("tree").onpointerleave = () => { st.hover = null; $("tip").hidden = true; };
draw();
