// The growing town: one big map, drawn once per change onto a hidden canvas and shown through a window you drag.
{
const T = window.TOWN, $ = (i) => document.getElementById(i), map = $("map"), view = map.getContext("2d"), marks = $("marks"), card = $("card");
const NAMES = { hall: "Town hall", smithy: "Smithy", weapons: "Weapon hall", scouts: "Scouts' lodge", infirmary: "Infirmary", tower: "Quiet tower", tavern: "Tavern", trading: "Trading post", mill: "Windmill", stables: "Stables", carpenter: "Carpenter", chapel: "Chapel", library: "Library", alchemist: "Alchemist", treasury: "Treasury", observatory: "Observatory" }, KINDS = Object.keys(NAMES), ORDER = "SML", ROOM = { S: "small", M: "medium", L: "large" };
const world = document.createElement("canvas"), shade = document.createElement("canvas"); for (const c of [world, shade]) { c.width = T.w; c.height = T.h; } const g = world.getContext("2d"), s = shade.getContext("2d");
const art = {}, load = (n, f) => new Promise((ok, no) => { const i = new Image(); i.onload = () => ok(art[n] = i); i.onerror = () => no(new Error("missing picture " + f)); i.src = window.ART[f]; });

// what is kept: the guild's level, and which building stands on which plot at which level
let town = { v: 2, level: 7, fill: false, built: { hall: { plot: 0, level: 3 }, smithy: { plot: T.plots.findIndex((p) => p.level === 1 && !p.hall), level: 1 } } };
try { const old = JSON.parse(localStorage.getItem("growing-town")); if (old && old.v === 2 && old.built.hall) town = old; } catch {}
const keep = () => { try { localStorage.setItem("growing-town", JSON.stringify(town)); } catch {} };
let placing = null, chosen = null, timer = 0, zoom = innerWidth < 760 ? 1 : 2, cam = { x: T.c[0], y: T.c[1] - 40 }, asked = 0;

const fits = (kind, plot) => ORDER.indexOf(T.need[kind].size) <= ORDER.indexOf(plot.size), open = (p) => p.level <= town.level, own = (i) => KINDS.find((k) => town.built[k]?.plot === i);
// which way a building looks: as its plot does, unless it was turned
const side = (b) => (b.p.side === "b") !== !!b.turned ? "b" : "a", sprite = (b) => b.kind + b.level + (side(b) === "b" ? "b" : "");
const stands = (b) => { const q = T.need[b.kind][side(b)]; return [Math.round(b.p.x - (q[0] + q[2]) / 2), Math.round(b.p.y - q[3])]; };
// for a look at a full town: every kind once, then all over again; older plots at a higher level
const guests = (() => { const seen = {}, out = []; T.plots.map((p, i) => [p, i]).sort((a, b) => a[0].level - b[0].level).forEach(([p, i]) => { let can = KINDS.filter((k) => k !== "hall" && T.need[k].size === p.size); if (!can.length) can = KINDS.filter((k) => k !== "hall" && fits(k, p)); const k = can.reduce((a, b) => (seen[b] || 0) < (seen[a] || 0) ? b : a); seen[k] = (seen[k] || 0) + 1; out[i] = k; }); return out; })();
function standIn(p, i) { const age = town.level - p.level; return { kind: guests[i], level: age < 5 ? 1 : age < 12 ? 3 : 5 }; }
function buildings() {
  return T.plots.flatMap((p, i) => { if (!open(p)) return []; const k = own(i); if (k) return [{ kind: k, level: town.built[k].level, turned: town.built[k].turned, p, i }]; return town.fill && !placing ? [{ ...standIn(p, i), p, i, extra: true }] : []; });
}

// --- the picture ----------------------------------------------------------------------------------------------
function frontier(r) {                                             // how far the town reaches: an oval with a ragged edge
  const o = new Path2D(); for (let i = 0; i <= 90; i++) { const a = i / 90 * Math.PI * 2, q = r * (1 + .03 * Math.sin(a * 7 + 1) + .02 * Math.sin(a * 17)); o[i ? "lineTo" : "moveTo"](T.c[0] + Math.cos(a) * q * 1.5, T.c[1] + Math.sin(a) * q); } return o;
}
function ground(img, r) { if (r <= 0) return; g.save(); g.clip(frontier(r)); g.drawImage(img, 0, 0); g.restore(); }
function pegs(p) {                                                 // a free plot: trodden earth, four pegs and a rope
  const c = T.ground[T.plots.indexOf(p)];
  const good = placing && fits(placing, p); if (good) { g.fillStyle = "#ffd97038"; g.beginPath(); c.forEach(([x, y]) => g.lineTo(x, y)); g.fill(); }
  c.forEach(([x, y], i) => { const [X, Y] = c[(i + 1) % 4], n = Math.max(Math.abs(X - x), Math.abs(Y - y)); g.fillStyle = good ? "#ffe08a" : "#d8c08c"; for (let q = 0; q < n; q++) g.fillRect(Math.round(x + (X - x) * q / n), Math.round(y + (Y - y) * q / n - 7 + 3 * Math.sin(q / n * Math.PI)), 1, 1); });
  c.forEach(([x, y]) => { g.fillStyle = "#1c100e"; g.fillRect(x - 2, y - 10, 5, 12); g.fillStyle = "#a9794a"; g.fillRect(x - 1, y - 9, 3, 10); });
}
function draw() {
  const L = town.level, B = buildings(), busy = new Set(B.map((b) => b.i)), all = [];
  g.drawImage(art.grass, 0, 0); ground(art.dirt, T.r0 + (L - 1) * T.step); ground(art.cobble, (L - 3) * 30);
  for (const p of T.plots) if (open(p)) { const y = art["yard" + p.size]; g.drawImage(y, Math.round(p.x - y.width / 2), p.y - 84); }
  for (const t of T.trees) if (t[3] > L) all.push([t[0], t[1], t[2]]);
  for (const t of T.things) if (t[3] <= L) all.push([t[0], t[1], t[2]]);
  for (const b of B) all.push([sprite(b), ...stands(b)]);
  s.clearRect(0, 0, T.w, T.h); for (const [n, x, y] of all) { const q = T.sprites[n].shade; s.drawImage(art[n + "-shadow"], x - q[0], y - q[1]); }
  g.globalCompositeOperation = "multiply"; g.drawImage(shade, 0, 0); g.globalCompositeOperation = "source-over";
  T.plots.forEach((p, i) => { if (open(p) && !busy.has(i)) pegs(p); });
  all.sort((a, b) => a[2] - b[2]); for (const [n, x, y] of all) { const q = T.sprites[n].at; g.drawImage(art[n], x - q[0], y - q[1]); }
  labels(); show();
}
function clamp() { const w = innerWidth / zoom / 2, h = innerHeight / zoom / 2; cam.x = w * 2 >= T.w ? T.w / 2 : Math.min(T.w - w, Math.max(w, cam.x)); cam.y = h * 2 >= T.h ? T.h / 2 : Math.min(T.h - h, Math.max(h, cam.y)); }
const at = (x, y) => [(x - cam.x) * zoom + innerWidth / 2, (y - cam.y) * zoom + innerHeight / 2], back = (x, y) => [(x - innerWidth / 2) / zoom + cam.x, (y - innerHeight / 2) / zoom + cam.y];
function show() {
  if (asked) return; asked = requestAnimationFrame(() => {
    asked = 0; clamp(); const d = devicePixelRatio || 1, w = Math.round(innerWidth * d), h = Math.round(innerHeight * d); if (map.width !== w || map.height !== h) { map.width = w; map.height = h; }
    view.imageSmoothingEnabled = zoom * d < 1; view.fillStyle = "#3b3a1a"; view.fillRect(0, 0, w, h); const k = zoom * d; view.drawImage(world, Math.round(w / 2 - cam.x * k), Math.round(h / 2 - cam.y * k), Math.round(T.w * k), Math.round(T.h * k));
    for (const m of marks.children) { const [x, y] = at(+m.dataset.x, +m.dataset.y); m.style.left = x + "px"; m.style.top = y + "px"; }
    if (chosen) { const b = town.built[chosen], p = T.plots[b.plot], [x, y] = at(p.x, p.y - 100); card.style.left = Math.min(innerWidth - 135, Math.max(135, x)) + "px"; card.style.top = Math.min(innerHeight - 130, Math.max(180, y)) + "px"; }
  });
}

// --- words and buttons ------------------------------------------------------------------------------------------
function labels() {
  marks.replaceChildren(); if (placing) T.plots.forEach((p, i) => {
    if (!open(p) || own(i) || !fits(placing, p)) return; const b = document.createElement("button"); b.textContent = "Build here"; b.setAttribute("aria-label", `Build the ${NAMES[placing]} on this ${ROOM[p.size]} plot`); b.dataset.x = p.x; b.dataset.y = p.y - 46; b.onclick = () => place(i); marks.append(b);
  });
  $("n").textContent = "Guild level " + town.level; $("level").value = town.level; $("fill").checked = town.fill;
  const free = T.plots.filter((p, i) => open(p) && !own(i)), can = placing ? free.filter((p) => fits(placing, p)).length : 0, next = Math.min(...T.plots.filter((p) => !open(p)).map((p) => p.level));
  $("say").textContent = placing ? (can ? `Choose a plot for the ${NAMES[placing]}. ${can} ${can === 1 ? "plot has" : "plots have"} enough room.` : `No free plot has room for the ${NAMES[placing]} yet: it needs a ${ROOM[T.need[placing].size]} one.`) : `${free.length} free ${free.length === 1 ? "plot" : "plots"}. ` + (next < 99 ? `The next opens at guild level ${next}.` : "The whole town is open.");
  $("list").replaceChildren(...KINDS.map((k) => {
    const b = document.createElement("button"), i = document.createElement("i"), t = document.createElement("span"), m = document.createElement("small"), here = town.built[k]; i.style.backgroundImage = `url(${window.ART[`${k}${here ? here.level : 1}.png`]})`; t.textContent = NAMES[k]; m.textContent = placing === k ? "Tap again to stop" : here ? (open(T.plots[here.plot]) ? "Level " + here.level : "Not reached yet") : `Needs a ${ROOM[T.need[k].size]} plot`; t.append(m); b.append(i, t); b.dataset.kind = k; b.setAttribute("aria-pressed", placing === k);
    b.onclick = () => { stop(); if (placing === k) placing = null; else if (here && !placing) { if (open(T.plots[here.plot])) { look(T.plots[here.plot]); choose(k); } return; } else if (here) { placing = null; } else { placing = k; choose(null); nearest(); } draw(); }; return b;
  }));
}
// brings the closest plot with room into view, unless one is there already
function nearest() { const l = T.plots.filter((p, i) => open(p) && !own(i) && fits(placing, p)), d = (p) => Math.hypot(p.x - cam.x, p.y - 46 - cam.y); if (!l.length) return; const p = l.reduce((a, b) => d(b) < d(a) ? b : a), [x, y] = at(p.x, p.y - 46), side = innerWidth < 760 ? 60 : 320; if (x < side || x > innerWidth - 80 || y < 150 || y > innerHeight - (innerWidth < 760 ? 260 : 130)) look(p); }
function look(p) { cam = { x: p.x, y: p.y - 60 }; show(); }
function place(i) { const was = town.built[placing]; town.built[placing] = { plot: i, level: was ? was.level : 1 }; const k = placing; placing = null; keep(); draw(); choose(k); }
function choose(k) {
  chosen = k; card.style.display = k ? "block" : "none"; if (!k) return; const h = document.createElement("h2"), d = document.createElement("div"), b = town.built[k]; h.textContent = NAMES[k];
  const add = (text, f, on) => { const q = document.createElement("button"); q.textContent = text; q.onclick = f; if (on !== undefined) q.setAttribute("aria-pressed", on); d.append(q); };
  for (const l of [1, 3, 5]) add("Level " + l, () => { b.level = l; keep(); draw(); choose(k); }, b.level === l);
  if (k !== "hall") { add("Turn", () => { b.turned = !b.turned; keep(); draw(); choose(k); }); add("Move", () => { placing = k; choose(null); nearest(); draw(); }); add("Remove", () => { delete town.built[k]; choose(null); keep(); draw(); }); } add("Close", () => choose(null)); card.replaceChildren(h, d); show();
}
function setLevel(l) { town.level = Math.min(30, Math.max(1, l)); if (chosen && !open(T.plots[town.built[chosen].plot])) choose(null); keep(); draw(); }
function stop() { clearInterval(timer); timer = 0; $("play").textContent = "Watch it grow"; }
$("level").oninput = (e) => { stop(); setLevel(+e.target.value); }; $("fill").onchange = (e) => { town.fill = e.target.checked; keep(); draw(); };
$("play").onclick = () => { if (timer) return stop(); placing = null; choose(null); town.fill = true; $("play").textContent = "Stop"; if (town.level >= 30) setLevel(1); else draw(); timer = setInterval(() => { setLevel(town.level + 1); if (town.level >= 30) stop(); }, 800); };

// --- moving about -----------------------------------------------------------------------------------------------
const steps = [.5, 1, 2, 3]; function closer(d, x = innerWidth / 2, y = innerHeight / 2) { const i = steps.indexOf(zoom) + d; if (!steps[i]) return; const [a, b] = back(x, y); zoom = steps[i]; cam = { x: a - (x - innerWidth / 2) / zoom, y: b - (y - innerHeight / 2) / zoom }; $("in").disabled = zoom === 3; $("out").disabled = zoom === .5; show(); }
$("in").onclick = () => closer(1); $("out").onclick = () => closer(-1); $("home").onclick = () => { cam = { x: T.c[0], y: T.c[1] - 40 }; show(); };
let from = null, wheel = 0; map.addEventListener("pointerdown", (e) => { from = { x: e.clientX, y: e.clientY, cx: cam.x, cy: cam.y, id: e.pointerId, far: false }; map.setPointerCapture(e.pointerId); });
map.addEventListener("pointermove", (e) => { if (!from || e.pointerId !== from.id) return; const x = e.clientX - from.x, y = e.clientY - from.y; if (Math.hypot(x, y) > 6) { from.far = true; map.classList.add("drag"); } if (from.far) { cam = { x: from.cx - x / zoom, y: from.cy - y / zoom }; show(); } });
map.addEventListener("pointercancel", () => { from = null; map.classList.remove("drag"); });
map.addEventListener("pointerup", (e) => {
  const tap = from && !from.far; from = null; map.classList.remove("drag"); if (!tap) return; const [x, y] = back(e.clientX, e.clientY);
  if (placing) { const i = T.plots.findIndex((p, i) => open(p) && !own(i) && fits(placing, p) && Math.abs(x - p.x) < T.size[p.size] / 2 && y < p.y + 8 && y > p.y - 110); if (i >= 0) place(i); return; }
  const hit = buildings().filter((b) => { const [u, v] = stands(b), q = T.sprites[sprite(b)].box; return !b.extra && x > u + q[0] && x < u + q[2] && y > v + q[1] && y < v + q[3]; }).sort((a, b) => b.p.y - a.p.y)[0]; choose(hit ? hit.kind : null);
});
map.addEventListener("wheel", (e) => { e.preventDefault(); if (Date.now() - wheel < 180 || Math.abs(e.deltaY) < 4) return; wheel = Date.now(); closer(e.deltaY < 0 ? 1 : -1, e.clientX, e.clientY); }, { passive: false });
map.addEventListener("keydown", (e) => { const d = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key]; if (d) { e.preventDefault(); cam.x += d[0] * 60; cam.y += d[1] * 60; show(); } });
addEventListener("keydown", (e) => { if (e.key === "Escape") { placing = null; choose(null); draw(); } }); addEventListener("resize", show);

const files = [["grass", "grass.webp"], ["dirt", "dirt.webp"], ["cobble", "cobble.webp"], ...["S", "M", "L"].map((z) => ["yard" + z, `yard${z}.png`]), ...Object.keys(T.sprites).flatMap((n) => [[n, n + ".png"], [n + "-shadow", n + "-shadow.png"]])]; let got = 0;
Promise.all(files.map(([n, f]) => load(n, f).then(() => { $("say").textContent = `Loading the town… ${Math.round(++got / files.length * 100)}%`; }))).then(() => { draw(); document.body.dataset.ready = "1"; }, (e) => { $("say").textContent = "The town could not load: " + e.message; });
}
