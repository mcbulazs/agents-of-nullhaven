// The town's map (docs/design/guild.md 3.1): one big picture that is put together on a hidden canvas after every
// change and shown through a window you drag. It only draws and says what was clicked; town.js decides the rest.
// art/town/ is written by proto/town3d/to_game.py.
import { TREES, NODES, RINGS } from "./trees.js";

const ART = new URL("./art/town/", import.meta.url), $ = (id) => document.getElementById(id);
export const ROOM = { S: "small", M: "medium", L: "large" };
export const NAMES = { ...Object.fromEntries(Object.entries(TREES).map(([k, t]) => [k, t.name])),
  tavern: "Tavern", trading: "Trading post", mill: "Windmill", stables: "Stables", carpenter: "Carpenter", chapel: "Chapel", library: "Library", alchemist: "Alchemist", treasury: "Treasury", observatory: "Observatory" };
export const KINDS = Object.keys(NAMES);
export const pic = (name) => new URL(name + ".png", ART).href;

/** Points spent in a building's own tree. */
export const spent = (kind, taken) => taken.filter((id) => NODES.get(id)?.tree === kind).length;
/** Which of its three pictures a building wears (1, 3 or 5): a house by how far it has grown (as its second and third
 *  ring open), the hall by the points in its tree, one without a tree by the guild's level. */
export function stage(kind, taken, level, grown = {}) {
  const [n, two, three] = kind === "hall" ? [spent(kind, taken), 5, 10] : TREES[kind] ? [grown[kind] || 0, RINGS[1], RINGS[2]] : [level, 10, 20];
  return n >= three ? 5 : n >= two ? 3 : 1;
}

/** town: { level, taken, built: {kind: {plot, turned}}, grown: {kind: level} }. onPick(kind or null), onPlot(plot id). */
export async function townMap({ onPick, onPlot }) {
  const res = await fetch(new URL("town.json", ART)); if (!res.ok) throw new Error(res.status);
  const T = await res.json(), scene = $("town"), map = $("tmap"), marks = $("marks"), card = $("card"), view = map.getContext("2d");
  const world = document.createElement("canvas"), shade = document.createElement("canvas");
  for (const c of [world, shade]) { c.width = T.w; c.height = T.h; }
  const g = world.getContext("2d"), s = shade.getContext("2d"), art = new Map();
  const hall = T.plots.find((p) => p.hall), byID = new Map(T.plots.map((p) => [p.id, p]));
  let town = { level: 1, taken: [], built: {}, grown: {} }, placing = null, chosen = null, zoom = 0, asked = 0, turn = 0;
  // on a wide window the list covers the left of the map: the middle is what's left beside it
  const covered = () => (innerWidth > 760 ? $("side").offsetWidth + $("side").offsetLeft : 0), centre = (x, y) => ({ x: x - covered() / 2 / zoom, y });
  let cam = { x: T.c[0], y: T.c[1] - 40 };

  const load = (file) => art.get(file) || art.set(file, new Promise((ok, no) => { const i = new Image(); i.onload = () => ok(i); i.onerror = () => { art.delete(file); no(new Error("no picture " + file)); }; i.src = new URL(file, ART).href; })).get(file);
  const open = (p) => p.level <= town.level, fits = (kind, p) => "SML".indexOf(T.need[kind].size) <= "SML".indexOf(p.size);
  const standing = () => KINDS.flatMap((kind) => { const b = town.built[kind], p = kind === "hall" ? hall : byID.get(b?.plot); return p && open(p) ? [{ kind, p, turned: !!b?.turned }] : []; });
  const free = () => { const used = new Set(standing().map((b) => b.p)); return T.plots.filter((p) => open(p) && !p.hall && !used.has(p)); };
  // which way a building looks: as its plot does, unless it was turned
  const side = (b) => (b.p.side === "b") !== b.turned ? "b" : "a", sprite = (b) => b.kind + stage(b.kind, town.taken, town.level, town.grown) + (side(b) === "b" ? "b" : "");
  const stands = (b) => { const q = T.need[b.kind][side(b)]; return [Math.round(b.p.x - (q[0] + q[2]) / 2), Math.round(b.p.y - q[3])]; };

  // --- the picture ---
  function oval(r) { // how far the town reaches: an oval with a ragged edge
    const o = new Path2D();
    for (let i = 0; i <= 90; i++) { const a = i / 90 * Math.PI * 2, q = r * (1 + .03 * Math.sin(a * 7 + 1) + .02 * Math.sin(a * 17)); o[i ? "lineTo" : "moveTo"](T.c[0] + Math.cos(a) * q * 1.5, T.c[1] + Math.sin(a) * q); }
    return o;
  }
  function pegs(p) { // a free plot: four pegs and a rope
    const c = T.ground[T.plots.indexOf(p)], good = placing && fits(placing, p);
    if (good) { g.fillStyle = "#ffd97038"; g.beginPath(); c.forEach(([x, y]) => g.lineTo(x, y)); g.fill(); }
    g.fillStyle = good ? "#ffe08a" : "#d8c08c";
    c.forEach(([x, y], i) => { const [X, Y] = c[(i + 1) % 4], n = Math.max(Math.abs(X - x), Math.abs(Y - y)); for (let q = 0; q < n; q++) g.fillRect(Math.round(x + (X - x) * q / n), Math.round(y + (Y - y) * q / n - 7 + 3 * Math.sin(q / n * Math.PI)), 1, 1); });
    c.forEach(([x, y]) => { g.fillStyle = "#1c100e"; g.fillRect(x - 2, y - 10, 5, 12); g.fillStyle = "#a9794a"; g.fillRect(x - 1, y - 9, 3, 10); });
  }
  /** Draws the town again, once its pictures are here. */
  async function draw() {
    const mine = ++turn, L = Math.min(30, town.level), B = standing(), all = [];
    for (const [n, x, y, l] of T.trees) if (l > L) all.push([n, x, y]);
    for (const [n, x, y, l] of T.things) if (l <= L) all.push([n, x, y]);
    for (const b of B) all.push([sprite(b), ...stands(b)]);
    const files = new Set(["grass.webp", "dirt.webp", "cobble.webp", "yardS.png", "yardM.png", "yardL.png"]);
    for (const [n] of all) { files.add(n + ".png"); files.add(n + "-shadow.png"); }
    const I = Object.fromEntries(await Promise.all([...files].map(async (f) => [f, await load(f)])));
    if (mine !== turn) return; // something changed meanwhile: that draw does it
    g.drawImage(I["grass.webp"], 0, 0);
    for (const [f, r] of [["dirt.webp", T.r0 + (L - 1) * T.step], ["cobble.webp", (L - 3) * 30]]) if (r > 0) { g.save(); g.clip(oval(r)); g.drawImage(I[f], 0, 0); g.restore(); }
    for (const p of T.plots) if (open(p)) { const y = I[`yard${p.size}.png`]; g.drawImage(y, Math.round(p.x - y.width / 2), p.y - 84); }
    s.clearRect(0, 0, T.w, T.h);
    for (const [n, x, y] of all) { const q = T.sprites[n].shade; s.drawImage(I[n + "-shadow.png"], x - q[0], y - q[1]); }
    g.globalCompositeOperation = "multiply"; g.drawImage(shade, 0, 0); g.globalCompositeOperation = "source-over";
    free().forEach(pegs);
    all.sort((a, b) => a[2] - b[2]);
    for (const [n, x, y] of all) { const q = T.sprites[n].at; g.drawImage(I[n + ".png"], x - q[0], y - q[1]); }
    signs(); show(); scene.dataset.ready = "1";
  }
  function signs() {
    marks.replaceChildren(...(placing ? free().filter((p) => fits(placing, p)) : []).map((p) => {
      const b = document.createElement("button"); b.type = "button"; b.textContent = "Build here"; b.dataset.x = p.x; b.dataset.y = p.y - 46;
      b.setAttribute("aria-label", `Build the ${NAMES[placing]} on this ${ROOM[p.size]} plot`); b.onclick = () => onPlot(p.id); return b;
    }));
  }

  // --- the window on it ---
  const size = () => [scene.clientWidth, scene.clientHeight];
  const at = (x, y) => { const [w, h] = size(); return [(x - cam.x) * zoom + w / 2, (y - cam.y) * zoom + h / 2]; };
  const back = (x, y) => { const [w, h] = size(); return [(x - w / 2) / zoom + cam.x, (y - h / 2) / zoom + cam.y]; };
  function show() {
    if (asked || !zoom) return;
    asked = requestAnimationFrame(() => {
      asked = 0; const [W, H] = size(), a = W / zoom / 2, b = H / zoom / 2, d = devicePixelRatio || 1, w = Math.round(W * d), h = Math.round(H * d), k = zoom * d;
      cam.x = a * 2 >= T.w ? T.w / 2 : Math.min(T.w - a, Math.max(a, cam.x)); cam.y = b * 2 >= T.h ? T.h / 2 : Math.min(T.h - b, Math.max(b, cam.y));
      if (map.width !== w || map.height !== h) { map.width = w; map.height = h; }
      view.imageSmoothingEnabled = k < 1; view.fillStyle = "#3b3a1a"; view.fillRect(0, 0, w, h);
      view.drawImage(world, Math.round(w / 2 - cam.x * k), Math.round(h / 2 - cam.y * k), Math.round(T.w * k), Math.round(T.h * k));
      for (const m of marks.children) { const [x, y] = at(+m.dataset.x, +m.dataset.y); m.style.left = x + "px"; m.style.top = y + "px"; }
      const c = chosen && standing().find((q) => q.kind === chosen);
      if (c && !card.hidden) { // over the building, but always whole
        const [x, y] = at(c.p.x, c.p.y - 100), cw = card.offsetWidth / 2 + 6, left = covered();
        card.style.left = Math.min(W - cw, Math.max(left + cw, x)) + "px"; card.style.top = Math.min(H - 60, Math.max(card.offsetHeight + 6, y)) + "px";
      }
    });
  }
  const steps = [.5, 1, 2, 3];
  /** The town opens as close as the whole of it still fits, so it's seen to grow. */
  function whole() {
    const r = T.r0 + (Math.min(30, town.level) - 1) * T.step, [w, h] = size();
    zoom = [1, .5].find((k) => 3 * r * k <= w - covered() && 2 * r * k <= h) || .5;
    cam = centre(T.c[0], T.c[1] - 40); $("out").disabled = zoom === .5;
  }
  function closer(d, x = size()[0] / 2, y = size()[1] / 2) {
    const i = steps.indexOf(zoom) + d; if (!steps[i]) return;
    const [a, b] = back(x, y), [w, h] = size(); zoom = steps[i]; cam = { x: a - (x - w / 2) / zoom, y: b - (y - h / 2) / zoom };
    $("in").disabled = zoom === 3; $("out").disabled = zoom === .5; show();
  }
  $("in").onclick = () => closer(1); $("out").onclick = () => closer(-1); $("home").onclick = () => { cam = centre(T.c[0], T.c[1] - 40); show(); };
  const here = (e) => { const r = map.getBoundingClientRect(); return [e.clientX - r.left, e.clientY - r.top]; };
  let from = null, wheel = 0;
  map.addEventListener("pointerdown", (e) => { from = { x: e.clientX, y: e.clientY, cx: cam.x, cy: cam.y, id: e.pointerId, far: false }; map.setPointerCapture(e.pointerId); });
  map.addEventListener("pointermove", (e) => {
    if (!from) { map.classList.toggle("over", e.pointerType === "mouse" && !placing && !!hit(...back(...here(e)))); return; }
    if (e.pointerId !== from.id) return;
    const x = e.clientX - from.x, y = e.clientY - from.y;
    if (Math.hypot(x, y) > 6) { from.far = true; map.classList.add("drag"); }
    if (from.far) { cam = { x: from.cx - x / zoom, y: from.cy - y / zoom }; show(); }
  });
  map.addEventListener("pointercancel", () => { from = null; map.classList.remove("drag"); });
  const hit = (x, y) => standing().filter((b) => { const [u, v] = stands(b), q = T.sprites[sprite(b)].box; return x > u + q[0] && x < u + q[2] && y > v + q[1] && y < v + q[3]; }).sort((a, b) => b.p.y - a.p.y)[0];
  map.addEventListener("pointerup", (e) => {
    const tap = from && !from.far; from = null; map.classList.remove("drag"); if (!tap) return;
    const [x, y] = back(...here(e));
    if (placing) { const p = free().find((p) => fits(placing, p) && Math.abs(x - p.x) < T.size[p.size] / 2 && y < p.y + 8 && y > p.y - 110); if (p) onPlot(p.id); }
    else onPick(hit(x, y)?.kind || null);
  });
  map.addEventListener("wheel", (e) => { e.preventDefault(); if (Date.now() - wheel < 180 || Math.abs(e.deltaY) < 4) return; wheel = Date.now(); closer(e.deltaY < 0 ? 1 : -1, ...here(e)); }, { passive: false });
  map.addEventListener("keydown", (e) => { const d = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key]; if (d) { e.preventDefault(); cam.x += d[0] * 60; cam.y += d[1] * 60; show(); } });
  new ResizeObserver(show).observe(scene);

  const look = (p) => { cam = centre(p.x, p.y - 60); show(); };
  return {
    free, fits, show,
    need: (kind) => T.need[kind].size,
    plotOf: (kind) => standing().find((b) => b.kind === kind)?.p,
    /** The level the next plot opens at, or 0 when all are open. */
    next: () => { const l = T.plots.filter((p) => !open(p)).map((p) => p.level); return l.length ? Math.min(...l) : 0; },
    set(t) { town = t; if (!zoom) whole(); return draw(); },
    look: (kind) => { const b = standing().find((q) => q.kind === kind); if (b) look(b.p); },
    choose(kind) { chosen = kind; show(); },
    /** Shows the plots with room for a building (null: stops), the closest one in view. */
    place(kind) {
      placing = kind; const l = kind ? free().filter((p) => fits(kind, p)) : [], d = (p) => Math.hypot(p.x - cam.x, p.y - 46 - cam.y);
      if (l.length) { const p = l.reduce((a, b) => (d(b) < d(a) ? b : a)), [x, y] = at(p.x, p.y - 46), [w, h] = size(), m = covered() + 70; if (x < m || x > w - 80 || y < 150 || y > h - (w < 760 ? 150 : 60)) look(p); }
      return draw();
    },
  };
}
