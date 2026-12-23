// Three short hints for a new player, one at a time, each where it counts: Claude works and they fight (battle),
// pick where they go (map), spend your point (from there to the town's trees). Closed ones stay closed in this browser.
const KEY = "aon-guild-hints", NEW = 5; // from this guild level on nobody needs them
const $ = (id) => document.getElementById(id);
const closed = () => { try { return JSON.parse(localStorage.getItem(KEY)) || []; } catch { return []; } };
const mem = new Set(closed());
export const isNew = (view) => view.state.level < NEW;

/** Puts a hint away for good. */
export function done(id) {
  mem.add(id);
  try { localStorage.setItem(KEY, JSON.stringify([...mem])); } catch { /* private window: for this visit */ }
}

const HINTS = {
  work: { title: "Your Claude works, your adventurers fight", text: "Just work as usual. Each turn of your Claude is one push: a go at the enemy. A place is decided in five pushes or fewer.", go: ["Show me the map", () => { location.hash = "map"; }] },
  map: { title: "You pick where they go", text: "Click a place to read about it, then send them there. Its ring shows your chances, from green (safe) to red (hopeless)." },
  point: { title: "You have a point to spend", text: "It makes every adventurer stronger, in every fight.", go: ["Spend it", () => { location.href = "/guild/town#upgrades"; }] },
  town: { title: "You have a point to spend", text: "It makes every adventurer stronger, in every fight.", go: ["Open the upgrades", null] },
  tree: { title: "Spend your point here", text: "Click a node with a golden rim, then Save. Each one says what it does." },
};

/** Which hint a scene shows now: battle, map, town or tree (the hall has none). */
export function pick(view, scene, gone = mem) {
  const st = view.state, point = view.points > 0 && !(st.taken || []).length;
  if (!isNew(view) || scene === "hall") return "";
  if (scene === "tree") return point ? "tree" : "";
  if (scene === "town") return point && !gone.has("town") ? "town" : "";
  if (scene === "map" && !gone.has("map")) return "map";
  if (point) return gone.has("point") ? "" : "point";
  return scene === "battle" && !gone.has("work") && st.tally.Won + st.tally.Lost < 3 ? "work" : "";
}

/** Draws the scene's hint into #hint, or hides it. open: what the town's button does. */
export function hint(view, scene, open) {
  const box = $("hint"), id = pick(view, scene), again = () => hint(view, scene, open);
  if (box.dataset.id === id && box.dataset.scene === scene) return;
  box.dataset.id = id; box.dataset.scene = scene; box.hidden = !id;
  if (!id) { box.replaceChildren(); return; }
  const h = HINTS[id], b = document.createElement("b"), p = document.createElement("p"), row = document.createElement("div");
  b.textContent = h.title; p.textContent = h.text; row.className = "row";
  const add = (text, f) => { const e = document.createElement("button"); e.type = "button"; e.textContent = text; e.onclick = f; row.append(e); };
  if (h.go) add(h.go[0], () => { if (id === "work") done(id); (h.go[1] || open)(); });
  if (id !== "tree") add("Got it", () => { done(id); again(); });
  box.replaceChildren(b, p, ...(row.children.length ? [row] : []));
}
