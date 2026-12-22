// The trees test (docs/design/guild.md 3.1): a passive tree per building, PoE2-like. Throwaway.
// You start with the town hall; its tree unlocks the houses. Every node costs one point and can be
// taken only next to a node you hold. Nothing is exclusive: points are the only limit.
//
// A node: [id, position, kind, name, effects, links]. kind: r root (free), s small, n notable,
// k keystone, u unlock (opens a house; its root then comes free).
// Effects are numbers the fight reads (js/guildfight.js, FX); "map" ones do nothing in this test.

export const FX = {
  hp: "{} health",
  armour: "{%} less damage taken",
  guard: "{%} less damage while looking or gathering",
  thorns: "{%} of every blow taken goes back",
  power: "Blows {%} harder",
  strike: "Strikes {%} harder",
  chain: "Each strike in a row in a push +{%} (up to 5)",
  first: "The first strike of each push {%}",
  mark: "A strike after a look {%} harder",
  stack: "Looks stack: up to {} weak spots at once",
  lookCost: "Looking draws {%} less of an answer",
  hide: "Thick hide ignored by {%}",
  regen: "{} health after each push",
  low: "Below 40 health, {%} less damage taken",
  fallGuard: "Falls hurt {%} less",
  rise: "Getting back up heals {} more",
  grit: "Getting back up: the next blow {%} harder",
  gather: "The blow after a quiet spell {%} harder",
  last: "The last blow {%} harder",
  still: "{%} less damage while gathering strength",
  ally: "Allies strike {%} harder",
  allyGuard: "Allies take {%} of the answer",
  second: "Once a place, at 0 health get back up with {}",
  berserk: "No healing between pushes or on getting up",
  bulwark: "Blows 20% weaker",
  hunter: "A strike without a weak spot 35% weaker",
  storm: "Strikes 50% weaker; what they lose goes into the last blow, half again",
  ironWill: "No healing between pushes",
  map: "Map: {} (does nothing in this test)",
};

// Layout: nodes are placed by hand, [x, y] (y grows downwards), so every house has its own shape.
// The page draws each link as a curve that leaves a node the way the road was already going, so
// curves flow into each other. A few nodes sit on an orbit ["o", name, angle°] (0° right, 90° down);
// two linked nodes on the same orbit are joined by a piece of its circle.
const P = (r, a) => [r * Math.cos(a * Math.PI / 180), r * Math.sin(a * Math.PI / 180)];
const T = (o) => o;
export const TREES = {
  hall: T({
    name: "Town hall", text: "Where every guild starts. Opens the other buildings.", orbits: { inner: [0, 0, 1.4] },
    nodes: [
      ["hall", [0, 0], "r", "The hall", {}, ["h1", "h2", "h3", "h4", "h5", "h6"]],
      ["h2", ["o", "inner", 270], "s", "Drill ground", { power: 2 }, ["h3", "u_weapons", "h8"]],
      ["h3", ["o", "inner", 330], "s", "Lookout", { mark: 6 }, ["h4", "u_scouts", "h9"]],
      ["h4", ["o", "inner", 30], "s", "Kitchens", { regen: 1 }, ["h5", "u_infirmary", "h10"]],
      ["h5", ["o", "inner", 90], "s", "Reading room", { gather: 8 }, ["h6", "u_tower", "h11"]],
      ["h6", ["o", "inner", 150], "s", "Map room", { map: "+1 sight" }, ["h1", "h12"]],
      ["h1", ["o", "inner", 210], "s", "Mustering yard", { hp: 4 }, ["h2", "u_smithy", "h7"]],
      ["u_weapons", P(3.1, 270), "u", "Build the Weapon hall", {}, []],
      ["u_scouts", P(3.1, 330), "u", "Build the Scouts' lodge", {}, []],
      ["u_infirmary", P(3.1, 30), "u", "Build the Infirmary", {}, []],
      ["u_tower", P(3.1, 90), "u", "Build the Quiet tower", {}, []],
      ["u_smithy", P(3.1, 210), "u", "Build the Smithy", {}, []],
      ["h8", P(2.6, 302), "n", "Mercenaries", { ally: 40 }, []],
      ["h9", P(2.6, 2), "s", "Sharp eyes", { mark: 8 }, []],
      ["h10", P(2.6, 62), "s", "Bedrolls", { regen: 1 }, []],
      ["h11", P(2.6, 122), "s", "Steady breath", { last: 6 }, []],
      ["h12", P(2.6, 182), "n", "Cartographers", { map: "watchtowers see further" }, []],
      ["h7", P(2.6, 242), "n", "Muster roll", { hp: 6 }, []],
    ],
  }),
  smithy: T({
    name: "Smithy", unlock: "u_smithy", text: "Helps in every fight: enemies always hit back.",
    nodes: [
      ["smithy", [0, 0], "r", "Forge", {}, ["s1", "s5"]],
      ["s1", [-0.9, -0.8], "s", "Riveted mail", { hp: 5 }, ["s2"]],
      ["s2", [-1.4, -1.9], "s", "Tempered rings", { armour: 3 }, ["s3", "sPlate"]],
      ["sPlate", [-2.7, -1.7], "n", "Better plate", { hp: 10, first: -30 }, []],
      ["s3", [-1.2, -3.0], "s", "Padded coats", { hp: 5 }, ["s4"]],
      ["s4", [-0.6, -3.9], "s", "Layered steel", { armour: 3 }, ["sBulwark"]],
      ["sBulwark", [-0.2, -5.1], "k", "Bulwark", { armour: 20, bulwark: 1 }, []],
      ["s5", [1.0, -0.7], "s", "Round shields", { guard: 6 }, ["s6"]],
      ["s6", [1.7, -1.6], "s", "Studded leather", { thorns: 3 }, ["sShields", "s7"]],
      ["sShields", [3.0, -1.4], "n", "Tower shields", { guard: 22 }, []],
      ["s7", [1.9, -2.8], "s", "Barbed rims", { thorns: 3 }, ["sSpikes"]],
      ["sSpikes", [2.3, -4.0], "n", "Spiked pauldrons", { thorns: 10 }, []],
    ],
  }),
  weapons: T({
    name: "Weapon hall", unlock: "u_weapons", text: "Helps when your Claude edits and runs things: strikes.",
    nodes: [
      ["weapons", [0, 0], "r", "Racks", {}, ["w1", "w4"]],
      ["w1", [-0.8, -0.9], "s", "Whetstones", { strike: 9 }, ["w2"]],
      ["w2", [-0.8, -2.0], "s", "Balanced hafts", { strike: 9 }, ["w3", "wKeen"]],
      ["wKeen", [-2.1, -2.4], "n", "Keen edges", { strike: 23 }, []],
      ["w3", [-0.2, -2.9], "s", "Drills", { chain: 4 }, ["w8", "wMomentum"]],
      ["wMomentum", [-1.2, -3.9], "n", "Momentum", { chain: 8 }, []],
      ["w8", [0.7, -3.6], "s", "Sparring", { strike: 5 }, ["wBerserk"]],
      ["wBerserk", [1.2, -4.8], "k", "Berserker", { strike: 52, berserk: 1 }, []],
      ["w4", [0.9, -0.6], "s", "Opening cut", { first: 26 }, ["w5", "w6"]],
      ["w5", [1.0, -1.9], "n", "Heavier heads", { first: 52, strike: 10 }, []],
      ["w6", [2.0, -0.8], "s", "Hired blades", { ally: 20 }, ["w9"]],
      ["w9", [2.8, -1.7], "s", "Bannermen", { ally: 13 }, ["w7"]],
      ["w7", [2.9, -3.0], "n", "Shield-brothers", { ally: 52, allyGuard: 65 }, []],
    ],
  }),
  scouts: T({
    name: "Scouts' lodge", unlock: "u_scouts", text: "Helps when your Claude reads and searches: weak spots.",
    orbits: { camp: [-1.5, -3.4, 1.0] },
    nodes: [
      ["scouts", [0, 0], "r", "Lodge", {}, ["c1", "c4"]],
      ["c1", [-0.6, -1.0], "s", "Sketch maps", { mark: 12 }, ["c2"]],
      ["c2", [-0.6, -2.1], "s", "Quiet steps", { lookCost: 15 }, ["c3"]],
      // a small camp: a ring with two notables on it, the one loop in these trees (with Snares)
      ["c3", ["o", "camp", 60], "s", "Field notes", { mark: 12 }, ["c6", "cMarked"]],
      ["c6", ["o", "camp", 320], "s", "Watch fires", { mark: 6 }, ["cHunter"]],
      ["cMarked", ["o", "camp", 150], "n", "Marked weak spots", { mark: 35 }, ["cEyes"]],
      ["cEyes", ["o", "camp", 235], "n", "Many eyes", { stack: 3 }, []],
      ["cHunter", [-0.4, -5.4], "k", "Patient hunter", { mark: 70, hunter: 1 }, []],
      ["c4", [1.0, -0.8], "s", "Trackers", { hide: 40 }, ["c5"]],
      ["c5", [1.5, -1.9], "s", "Camouflage", { lookCost: 15 }, ["cGaps", "c7"]],
      ["cGaps", [2.8, -1.8], "n", "Gaps in the hide", { hide: 60, mark: 10 }, []],
      ["c7", [1.0, -3.2], "s", "Snares", { hide: 20 }, ["c6"]],
    ],
  }),
  infirmary: T({
    name: "Infirmary", unlock: "u_infirmary", text: "Helps between pushes, and when your Claude fails and recovers.",
    nodes: [
      ["infirmary", [0, 0], "r", "Ward", {}, ["i1", "i8"]],
      ["i1", [-1.1, -0.5], "s", "Warm stew", { regen: 0.9 }, ["i2", "iBroth"]],
      ["iBroth", [-2.2, 0.1], "n", "Hot broth", { regen: 1.8 }, []],
      ["i2", [-1.7, -1.5], "s", "Herb garden", { low: 7 }, ["i7", "iTonic"]],
      ["iTonic", [-3.0, -1.6], "n", "Bitter tonic", { low: 18 }, []],
      ["i7", [-1.6, -2.7], "s", "Cots", { hp: 4 }, ["i6", "iStand"]],
      ["iStand", [-2.8, -3.3], "n", "Last stand", { second: 13 }, []],
      ["i6", [-1.0, -3.7], "s", "Grit", { grit: 9 }, ["iWill"]],
      ["iWill", [-0.4, -4.9], "k", "Iron will", { fallGuard: 89, grit: 36, ironWill: 1 }, []],
      // the failure discoveries always do a little, and more on a failure (guild.md 10.1)
      ["i8", [1.0, -0.7], "s", "Clean water", { regen: 0.4 }, ["i4"]],
      ["i4", [1.5, -1.7], "s", "Splints", { rise: 1.8, regen: 0.4 }, ["i5", "iBandages"]],
      ["iBandages", [2.8, -1.5], "n", "Field bandages", { regen: 0.9, rise: 5 }, []],
      ["i5", [1.7, -2.9], "s", "Stretchers", { fallGuard: 18, armour: 0.9 }, ["iSalts"]],
      ["iSalts", [2.2, -4.1], "n", "Smelling salts", { fallGuard: 54, armour: 3 }, []],
    ],
  }),
  tower: T({
    name: "Quiet tower", unlock: "u_tower", text: "Helps when your Claude thinks or answers without tools.",
    nodes: [
      ["tower", [0, 0], "r", "Stair", {}, ["t1", "t7"]],
      ["t1", [-0.9, -0.7], "s", "Meditation", { gather: 15 }, ["t2"]],
      ["t2", [-1.3, -1.8], "s", "Long breath", { gather: 15 }, ["t3", "tStill"]],
      ["tStill", [-2.6, -1.9], "n", "Stillness", { still: 40 }, []],
      ["t3", [-0.9, -2.9], "s", "Focus", { last: 7 }, ["t6"]],
      ["t6", [-0.6, -3.9], "s", "Silence", { still: 10 }, ["tStorm"]],
      ["tStorm", [0.1, -5.0], "k", "Storm", { storm: 1 }, []],
      ["t7", [1.1, -0.5], "s", "Candles", { gather: 10 }, ["t4"]],
      ["t4", [1.9, -1.4], "s", "Final word", { last: 7 }, ["t5"]],
      ["t5", [2.0, -2.6], "s", "Closing stance", { last: 7 }, ["tGathered"]],
      ["tGathered", [2.2, -3.8], "n", "Gathered strength", { last: 18 }, []],
    ],
  }),
};

export const ORDER = ["hall", "smithy", "weapons", "scouts", "infirmary", "tower"];

/** id → {tree, id, x, y, kind, name, fx, links (both ways)} */
export const NODES = new Map();
for (const t of ORDER) {
  const orbits = TREES[t].orbits || {};
  for (const [id, pos, kind, name, fx, to] of TREES[t].nodes) {
    let x, y, orbit = null;
    if (pos[0] === "o") {
      const [cx, cy, r] = orbits[pos[1]];
      x = cx + r * Math.cos(pos[2] * Math.PI / 180); y = cy + r * Math.sin(pos[2] * Math.PI / 180);
      orbit = { name: pos[1], r, a: pos[2] };
    } else [x, y] = pos;
    NODES.set(id, { tree: t, id, x, y, orbit, kind, name, fx, links: new Set(to) });
  }
}
for (const n of NODES.values()) for (const l of n.links) NODES.get(l).links.add(n.id);
// a house's root is the first node of its tree; its unlock in the hall leads to it
const UNLOCKS = Object.fromEntries(ORDER.slice(1).map((t) => [TREES[t].unlock, TREES[t].nodes[0][0]]));
for (const [u, r] of Object.entries(UNLOCKS)) { NODES.get(u).links.add(r); NODES.get(r).links.add(u); }

/** The nodes you hold, the free ones included: the hall and the root of every house unlocked. */
export function held(taken) {
  const h = new Set(["hall", ...taken]);
  for (const [u, r] of Object.entries(UNLOCKS)) if (h.has(u)) h.add(r);
  return h;
}
/** Nodes that can be taken next. */
export function frontier(taken) {
  const h = held(taken), out = new Set();
  for (const id of h) for (const l of NODES.get(id).links) if (!h.has(l) && NODES.get(l).kind !== "r") out.add(l);
  return out;
}
/** A node can be given back only if everything else stays connected to the hall. */
export function canRefund(taken, id) {
  const rest = taken.filter((x) => x !== id), h = held(rest), seen = new Set(["hall"]), q = ["hall"];
  while (q.length) for (const l of NODES.get(q.pop()).links) if (h.has(l) && !seen.has(l)) { seen.add(l); q.push(l); }
  return [...h].every((x) => seen.has(x));
}
/** All effects of the taken nodes, added up. */
export function stats(taken) {
  const s = {};
  for (const id of held(taken)) for (const [k, v] of Object.entries(NODES.get(id).fx)) if (typeof v === "number") s[k] = (s[k] || 0) + v;
  return s;
}
export const describe = (fx) => Object.entries(fx).map(([k, v]) => FX[k].replace("{%}", (v > 0 ? "" : "") + v + "%").replace("{}", v)).join("; ");
