// The guild's trees (docs/design/guild.md 3.4): a passive tree per building, PoE2-like.
// You start with the town hall; its tree unlocks the houses. Every node costs one point and can be
// taken only next to a node you hold. Nothing is exclusive: points are the only limit. A house's
// tree has four rings; the outer ones open as the building grows from what Claude does (RINGS).
//
// Combos: the fight (js/guildfight.js) has a few shared things that one node makes and another
// spends: weak spots, a row of strikes, the calm after a quiet spell, the barrier, the enemy's
// wounds, low or full health, allies, the riposte. Most big nodes make one, spend one or turn one
// into another, so what's good depends on what else you hold.
//
// Kinds: r root (free), s small, n notable, k keystone (strong, with a price), u unlock (opens a
// house; its root then comes free), x a relic's socket (RELICS). This file is copied byte for byte into the game
// (internal/guildui/static) and written out for the server (internal/guild/gen-trees.mjs).

/** The building level each ring opens at. */
export const RINGS = [0, 3, 8, 15];

// What an effect says. {} the number, {%} the number with a percent sign; "a|b" are the words for
// a gain and for a price (a negative number, shown without its sign).
export const FX = {
  hp: "+{} health|−{} health",
  armour: "{%} less damage taken (at most 60%)|{%} more damage taken",
  temper: "{%} less damage taken for every push already made at the place",
  guard: "{%} less damage while looking or gathering",
  still: "{%} less damage while gathering",
  low: "Below half health: {%} less damage taken",
  lastGuard: "The answer to the last blow is {%} weaker",
  barrier: "Every push starts behind a barrier that stops {} damage",
  keepBarrier: "Barriers add up from push to push",
  barrierBlow: "Blows {%} harder while a barrier stands",
  shatter: "A barrier that breaks does {} damage to the enemy",
  soak: "{%} of the damage your armour and barriers stop hits the enemy",
  thorns: "{%} of every blow taken goes back",
  thornsMark: "Thorns {%} stronger while a weak spot is known",
  riposte: "After a blow taken, your next blow is {%} harder",
  armourBlow: "Blows {%} harder for every 1% less damage you take from armour",
  hpBlow: "Blows {%} harder for every 100 health the guild has gained",
  power: "Blows {%} harder|Blows {%} weaker",
  strike: "Strikes {%} harder|Strikes {%} weaker",
  first: "The first strike of a push {%} harder|The first strike of a push {%} weaker",
  chain: "Strikes {%} harder for every strike before them in the row (up to 5)",
  chainMax: "A row counts {} more strikes",
  chainLook: "Looking doesn't break a row of strikes",
  chainQuiet: "A quiet spell doesn't break a row of strikes",
  chainKeep: "A row of strikes goes on into the next push",
  chainLast: "The last blow {%} harder for every strike in the row",
  execute: "Blows {%} harder while the enemy is below half health",
  crescendo: "Blows {%} harder for every push already made at the place",
  wound: "Strikes leave wounds: {%} of their damage again at the end of every push",
  woundMark: "Strikes on a weak spot wound {%} deeper",
  woundHit: "The last blow {%} harder against a wounded enemy",
  ally: "Allies strike {%} harder",
  allyGuard: "While an ally strikes, half of the answer is {%} weaker",
  warband: "The first strike of every push counts as an ally's, at a quarter of the ally's strength",
  allyChain: "An ally's strike counts as three in the row",
  allyMark: "An ally's strike shows a weak spot",
  allyHeal: "The first ally's strike of a push heals {}",
  mark: "Blows on a weak spot {%} harder|Blows on a weak spot {%} weaker",
  stack: "Weak spots known at once: {} more",
  volley: "Blows on a weak spot {%} harder for every other one known",
  ambush: "The first blow on a weak spot in a push {%} harder",
  firstMark: "Every other push starts with a weak spot known, beginning with the first",
  everyMark: "Every push starts with a weak spot known",
  keepMarks: "Weak spots not used stay known for the next push",
  lastMarks: "The last blow uses up every weak spot, {%} harder for each",
  markHeal: "The first blow on a weak spot in a push heals {}",
  lookCost: "The enemy's extra answer to a look {%} weaker",
  hide: "Thick hide counts {%} less",
  study: "Blows {%} harder for every push at the place in which someone looked",
  regen: "{} health after every push",
  rise: "Getting back up heals {} more (at most three fifths of the fall)",
  fallGuard: "Falls hurt {%} less",
  fallChain: "A fall doesn't break a row of strikes",
  unbroken: "In a push without a fall, the last blow {%} harder",
  second: "Once a place, at 0 health, get back up with {}",
  secondBlow: "After getting back up from 0 health, blows {%} harder",
  lowBlow: "Below half health: blows {%} harder",
  fullBlow: "Above 80% health: blows {%} harder",
  overheal: "Healing past full health becomes a barrier",
  healHit: "{%} of all healing also hits the enemy",
  leech: "The last blow heals {%} of what it does",
  gather: "The blow after a quiet spell {%} harder",
  startCalm: "Every push starts calm, as after a quiet spell",
  keepFocus: "Only the last blow uses up the calm of a quiet spell",
  quietMark: "The first quiet spell of a push shows a weak spot",
  quietBarrier: "The first quiet spell of a push raises a barrier of {}",
  quietHeal: "The first quiet spell of a push heals {}",
  last: "The last blow {%} harder|The last blow {%} weaker",
  peace: "In a push without a strike, the last blow {%} harder",
  echo: "The last blow lands again at {%} of its strength",
  berserk: "No healing at all",
  ironWill: "No healing at all",
  bulwark: "All blows 20% weaker",
  hunter: "Strikes without a weak spot 35% weaker",
  storm: "Strikes 50% weaker; what they lose goes into the last blow, half again",
  martyr: "Nothing heals you; {%} of what would have hits the enemy (getting back up doesn't count)",
  door: "Health can't rise above half, and always counts as below half",
  thornWound: "{%} of what your thorns do stays as a wound",
  barrierThorns: "Thorns also answer what a barrier stops",
  calmBlow: "A blow taken leaves you calm, as after a quiet spell",
  rowBarrier: "Three strikes in a row raise a barrier of {} (once a push)",
  markChain: "A strike on a weak spot counts as two in the row",
  allyWound: "{%} of an ally's strike stays as a wound",
  bleedMark: "Against a wounded enemy every push starts with a weak spot known",
  studyMark: "Blows on a weak spot {%} harder for every push at the place in which someone looked",
  lowMark: "Below half health, every push starts with a weak spot known",
  echoWound: "{%} of the echo stays as a wound",
  lastWound: "The last blow leaves wounds, as strikes do",
  sight: "The guild sees {} step further on the map",
  towers: "Watchtowers see {%} further",
};
/** Effects that are a rule, not an amount: they are never scaled by the tuner. */
export const RULES = new Set(["keepBarrier", "chainMax", "chainLook", "chainQuiet", "chainKeep", "warband", "allyChain", "allyMark", "stack", "firstMark", "everyMark", "keepMarks",
  "fallChain", "overheal", "startCalm", "keepFocus", "quietMark", "berserk", "ironWill", "bulwark", "hunter", "storm", "door", "sight", "towers", "barrierThorns", "calmBlow", "markChain", "bleedMark", "lowMark", "lastWound"]);

// ---- layout ----
// The hall is placed by hand. A house grows from its root along roads: a road is a list of nodes
// [id, kind, name, effects, side]; without a side a node carries the road on, with 1 or -1 it hangs
// off the last road node to that side. "|" begins the next ring. Each house's roads wander in
// their own way (sway), so no two trees have the same outline. A bridge joins two roads.
const P = (r, a) => [r * Math.cos(a * Math.PI / 180), r * Math.sin(a * Math.PI / 180)];
/** Where rings begin, in tree units from the root; the page draws their edges there. */
export const RING_AT = [0, 3.95, 7.15, 10.35];
const STEP = 1.2;

function grow(house) {
  const out = [], at = new Map([[house.root[0], [0, 0]]]), ringOf = new Map(), links = [];
  const n = house.roads.length, turn = 360 / n;
  const put = (id, r, a, ring, spec) => { at.set(id, P(r, a)); ringOf.set(id, ring); out.push([id, at.get(id), spec[1], spec[2], spec[3], [], ring]); };
  house.roads.forEach((road, i) => {
    let ring = 0, r = 0.25, prev = house.root[0], ang = 0, pr = 0;
    const base = house.turn + turn * i;
    for (const spec of road) {
      if (spec === "|") { ring++; r = Math.max(r, RING_AT[ring] + 0.45 - STEP); continue; }
      const side = spec[4];
      if (side) {
        // a twig: a step outwards and to the side of the road node it hangs on
        const [x, y] = P(pr, ang), [dx, dy] = P(STEP, ang + side * 62);
        const tr = Math.hypot(x + dx, y + dy), ta = Math.atan2(y + dy, x + dx) * 180 / Math.PI;
        put(spec[0], tr, ta, ring, spec); links.push([prev, spec[0]]);
        continue;
      }
      r += STEP;
      ang = base + house.sway(r, i); pr = r;
      put(spec[0], r, ang, ring, spec); links.push([prev, spec[0]]); prev = spec[0];
    }
  });
  for (const [a, b, nodes, bow = 0] of house.bridges) {
    const [ax, ay] = at.get(a), [bx, by] = at.get(b), ra = Math.hypot(ax, ay), rb = Math.hypot(bx, by), aa = Math.atan2(ay, ax) * 180 / Math.PI;
    const d = ((Math.atan2(by, bx) * 180 / Math.PI - aa + 540) % 360) - 180, ring = Math.max(ringOf.get(a), ringOf.get(b));
    let prev = a;
    nodes.forEach((spec, j) => {
      const t = (j + 1) / (nodes.length + 1);
      put(spec[0], ra + (rb - ra) * t + bow * Math.sin(t * Math.PI), aa + d * t, ring, spec);
      links.push([prev, spec[0]]); prev = spec[0];
    });
    links.push([prev, b]);
  }
  relax(out, links);
  const byId = new Map(out.map((o) => [o[0], o]));
  const root = [house.root[0], [0, 0], "r", house.root[1], {}, [], 0];
  for (const [a, b] of links) (a === root[0] ? root : byId.get(a))[5].push(b);
  return { name: house.name, unlock: house.unlock, text: house.text, nodes: [root, ...out] };
}
/** Nudges nodes that sit too close to each other or to a road, a little at a time; each stays in its ring. */
function relax(out, links) {
  const byId = new Map(out.map((o) => [o[0], o])), GAP = 1.12, ROAD = 0.62, lim = [...RING_AT, 99];
  const roads = links.filter(([a]) => byId.has(a)).map(([a, b]) => [byId.get(a), byId.get(b)]);
  for (let i = 0; i < 160; i++) {
    const push = new Map(out.map((o) => [o, [0, 0]])), add = (o, x, y) => { const v = push.get(o); v[0] += x; v[1] += y; };
    for (let a = 0; a < out.length; a++) for (let b = a + 1; b < out.length; b++) {
      const dx = out[b][1][0] - out[a][1][0], dy = out[b][1][1] - out[a][1][1], d = Math.hypot(dx, dy) || 0.01;
      if (d < GAP) { const k = (GAP - d) / d / 4; add(out[a], -dx * k, -dy * k); add(out[b], dx * k, dy * k); }
    }
    for (const [a, b] of roads) for (const c of out) {
      if (c === a || c === b) continue;
      const [ax, ay] = a[1], dx = b[1][0] - ax, dy = b[1][1] - ay, u = Math.max(0, Math.min(1, ((c[1][0] - ax) * dx + (c[1][1] - ay) * dy) / (dx * dx + dy * dy)));
      let ox = c[1][0] - ax - u * dx, oy = c[1][1] - ay - u * dy, d = Math.hypot(ox, oy);
      if (d >= ROAD) continue;
      if (d < 0.05) { ox = -dy; oy = dx; d = Math.hypot(ox, oy); }
      const k = (ROAD - Math.min(d, ROAD)) / d / 3; add(c, ox * k, oy * k); add(a, -ox * k / 2, -oy * k / 2); add(b, -ox * k / 2, -oy * k / 2);
    }
    for (const [o, [x, y]] of push) {
      const nx = o[1][0] + x, ny = o[1][1] + y, r = Math.hypot(nx, ny), lo = o[6] ? lim[o[6]] + 0.3 : 1, hi = lim[o[6] + 1] - 0.3, q = Math.max(lo, Math.min(hi, r)) / r;
      o[1][0] = nx * q; o[1][1] = ny * q;
    }
  }
}
const wave = (deg, len, shift = 0) => (r, i) => deg * Math.sin((r / len + i * shift) * Math.PI);

export const TREES = {
  hall: {
    name: "Town hall", text: "Where every guild starts. Opens the other buildings.", orbits: { inner: [0, 0, 1.4] },
    nodes: [
      ["hall", [0, 0], "r", "The hall", {}, ["h1", "h2", "h3", "h4", "h5", "h6"], 0],
      ["h2", ["o", "inner", 270], "s", "Drill ground", { power: 1.9 }, ["h3", "u_weapons", "h8"], 0],
      ["h3", ["o", "inner", 330], "s", "Lookout", { mark: 3.4 }, ["h4", "u_scouts", "h9"], 0],
      ["h4", ["o", "inner", 30], "s", "Kitchens", { regen: 0.2 }, ["h5", "u_infirmary", "h10"], 0],
      ["h5", ["o", "inner", 90], "s", "Reading room", { gather: 3 }, ["h6", "u_tower", "h11"], 0],
      ["h6", ["o", "inner", 150], "s", "Map room", { study: 2.9 }, ["h1", "h12"], 0],
      ["h1", ["o", "inner", 210], "s", "Mustering yard", { hp: 1.5 }, ["h2", "u_smithy", "h7"], 0],
      ["u_weapons", P(3.1, 270), "u", "Build the Weapon hall", {}, [], 0],
      ["u_scouts", P(3.1, 330), "u", "Build the Scouts' lodge", {}, [], 0],
      ["u_infirmary", P(3.1, 30), "u", "Build the Infirmary", {}, [], 0],
      ["u_tower", P(3.1, 90), "u", "Build the Quiet tower", {}, [], 0],
      ["u_smithy", P(3.1, 210), "u", "Build the Smithy", {}, [], 0],
      ["h8", P(2.7, 300), "s", "Hiring board", { ally: 18 }, ["h13"], 0],
      ["h9", P(2.7, 0), "s", "Sharp eyes", { ambush: 3.7 }, ["h15"], 0],
      ["h10", P(2.7, 60), "s", "Bedrolls", { fullBlow: 4.3 }, ["h17"], 0],
      ["h11", P(2.7, 120), "s", "Steady breath", { last: 2.7 }, ["h19"], 0],
      ["h12", P(2.7, 180), "n", "Cartographers", { towers: 25, power: 2.5 }, ["h21"], 0],
      ["h7", P(2.7, 240), "s", "Muster roll", { unbroken: 2.9 }, ["h23"], 0],
      // the outer hall: customs of the whole guild
      ["h13", P(4.0, 296), "s", "Shared fires", { ally: 18 }, ["h14"], 0],
      ["h14", P(5.1, 304), "n", "Signal fires", { allyMark: 1, ally: 23 }, [], 0],
      ["h15", P(4.0, 356), "s", "Runners", { ambush: 3.7 }, ["h16"], 0],
      ["h16", P(5.1, 4), "n", "Far riders", { sight: 1, study: 10 }, [], 0],
      ["h17", P(4.0, 56), "s", "Clean linen", { fullBlow: 4.3 }, ["h18"], 0],
      ["h18", P(5.1, 64), "n", "Warm beds", { overheal: 1, regen: 0.7 }, [], 0],
      ["h19", P(4.0, 116), "s", "Evening bell", { last: 2.7 }, ["h20"], 0],
      ["h20", P(5.1, 124), "n", "Council of war", { study: 3.4, last: 6.5 }, [], 0],
      ["h21", P(4.0, 176), "s", "Supply carts", { crescendo: 3.7 }, ["h22"], 0],
      ["h22", P(5.1, 184), "n", "The long campaign", { crescendo: 3.4, temper: 2.2 }, [], 0],
      ["h23", P(4.0, 236), "s", "Shared table", { unbroken: 2.9 }, ["h24"], 0],
      ["h24", P(5.1, 244), "n", "Old comrades", { unbroken: 3.7, hp: 1.6 }, [], 0],
    ],
  },
  smithy: grow({
    name: "Smithy", unlock: "u_smithy", text: "Armour, barriers, thorns. The enemy always hits back: make it regret that.",
    root: ["smithy", "Forge"], turn: -90, sway: wave(9, 5.5, 0.5),
    roads: [
      [ // plate: being hard to hurt, and then making that a weapon
        ["s1", "s", "Riveted mail", { hp: 1.2 }], ["s2", "s", "Tempered rings", { armour: 0.7 }], ["sPlate", "n", "Better plate", { hp: 5.4, first: -25 }, -1], "|",
        ["s3", "s", "Padded coats", { hp: 1.2 }], ["sTemper", "n", "Tempered in battle", { temper: 4.1 }, 1], ["s4", "s", "Layered steel", { armour: 0.7 }], "|",
        ["sWeight", "n", "Weight of iron", { armourBlow: 1.1 }], ["s6", "s", "Broad buckles", { hp: 1.2 }], ["sGiant", "n", "Giant's harness", { hpBlow: 0.5, hp: 3.5 }, 1], "|",
        ["s7", "s", "Masterwork rings", { armour: 0.8 }], ["sBulwark", "k", "Bulwark", { armour: 18, bulwark: 1 }],
      ],
      [ // riposte: the blow after the blow
        ["s17", "s", "Quick buckler", { riposte: 2.6 }], ["s18", "s", "Weighted pommel", { riposte: 2.6 }], ["sRiposte", "n", "Answer in kind", { calmBlow: 1, riposte: 6.8 }, 1], "|",
        ["s19", "s", "Loose straps", { riposte: 2.6 }], ["s20", "s", "Round shields", { guard: 5.9 }], ["sTower", "n", "Tower shields", { guard: 14, barrier: 0.5 }, -1], "|",
        ["sCounter", "n", "Counterweight", { riposte: 8.5, chain: 2.8 }], ["s21", "s", "Spring steel", { riposte: 2.6 }], "|",
        ["s27", "s", "Polished face", { riposte: 2.6 }], ["sMirror", "k", "Mirror shield", { riposte: 142, hp: -25 }],
      ],
      [ // barriers
        ["s8", "s", "Oak boards", { barrier: 0.4 }], ["s9", "s", "Iron rims", { barrier: 0.4 }], ["sWall", "n", "Shield wall", { barrier: 1.2, barrierBlow: 2.2 }, 1], "|",
        ["s10", "s", "Braced stance", { barrierBlow: 14 }], ["sShatter", "n", "Splintering shields", { shatter: 3 }, -1], ["s11", "s", "Double rivets", { barrier: 0.4 }], "|",
        ["sKeep", "n", "Raised higher", { keepBarrier: 1, barrier: 1.3 }], ["s12", "s", "Behind the boards", { barrierBlow: 14 }], "|",
        ["s28", "s", "Iron-bound oak", { barrier: 0.4 }], ["sLiving", "k", "The living wall", { soak: 75, barrier: 2.3, power: -15 }],
      ],
      [ // thorns
        ["s5", "s", "Studded leather", { thorns: 2.1 }], ["s13", "s", "Barbed rims", { thorns: 2.1 }], ["sSpikes", "n", "Spiked pauldrons", { thorns: 7.3 }, -1], "|",
        ["s14", "s", "Hooked chains", { thornsMark: 47 }], ["sBriar", "n", "Briar mail", { thornWound: 18, thorns: 1.4 }, 1], ["s15", "s", "Nailed boots", { thorns: 2.2 }], "|",
        ["s16", "s", "Long spikes", { thorns: 2.2 }], ["sBait", "n", "Baited stance", { thorns: 13, armour: -2 }, -1], "|",
        ["s29", "s", "Iron briar", { thorns: 2.2 }], ["sThorn", "k", "Crown of thorns", { thorns: 28, strike: -30 }],
      ],
      [ // the forge: good steel for everyone
        ["s22", "s", "Good steel", { power: 2.8 }], ["s23", "s", "Heavy hammers", { first: 10 }], ["sEdge", "n", "Keen steel", { power: 10 }, 1], "|",
        ["s24", "s", "Second heating", { power: 2.8 }], ["sMaul", "n", "Breaker's maul", { execute: 39 }, -1], ["s25", "s", "Folded steel", { execute: 10 }], "|",
        ["s26", "s", "Third heating", { power: 2.8 }], ["sFire", "n", "Quenched in blood", { wound: 6.8, power: 4.5 }, 1], "|",
        ["sMaster", "n", "Masterwork", { power: 2.6, hp: 2.6 }],
      ],
    ],
    bridges: [
      ["s10", "s14", [["s30", "s", "Spiked boards", { thorns: 2.1 }], ["sHedge", "n", "Hedge of shields", { barrierThorns: 1, barrier: 0.5, thorns: 1.9 }], ["s31", "s", "Nailed oak", { barrier: 0.4 }]], 0.3],
      ["s6", "s21", [["s32", "s", "Heavy gauntlets", { hp: 1.2 }], ["sBuried", "n", "Catch and cut", { riposte: 4.5, armour: 1.4 }], ["s33", "s", "Elbow guards", { riposte: 2.6 }]], 0.2],
      ["s24", "s3", [["s34", "s", "Hammer rhythm", { first: 10 }], ["sAnvil", "n", "Hammer and anvil", { first: 16, riposte: 5.4 }], ["s35", "s", "Anvil weight", { hp: 1.2 }]], 0.4],
    ],
  }),
  weapons: grow({
    name: "Weapon hall", unlock: "u_weapons", text: "Strikes: rows of them, the first of them, the wounds they leave. For a Claude that edits and runs things.",
    root: ["weapons", "Racks"], turn: -126, sway: (r) => 3.4 * r - 14,
    roads: [
      [ // edges and wounds
        ["w1", "s", "Whetstones", { strike: 5 }], ["w2", "s", "Balanced hafts", { strike: 5 }], ["wKeen", "n", "Keen edges", { strike: 18 }, -1], "|",
        ["w3", "s", "Barbed points", { wound: 2.9 }], ["wJagged", "n", "Jagged edges", { wound: 10 }, 1], ["w4", "s", "Saw teeth", { wound: 2.9 }], "|",
        ["wDeep", "n", "Deep cuts", { woundHit: 15.5, wound: 1.9 }], ["w5", "s", "Red steel", { strike: 5 }], "|",
        ["w6", "s", "Wild swings", { strike: 5 }], ["wBerserk", "k", "Berserker", { strike: 71, berserk: 1 }],
      ],
      [ // the row
        ["w7", "s", "Drills", { chain: 8.5 }], ["w8", "s", "Footwork", { chain: 8.5 }], ["wMomentum", "n", "Momentum", { chain: 30 }, 1], "|",
        ["wTempo", "n", "Eyes on the enemy", { chainLook: 1, chain: 15.5 }], ["w9", "s", "Sparring", { chain: 8.5 }], ["wLong", "n", "Long breath", { chainMax: 3, chain: 30 }, -1], "|",
        ["wCarry", "n", "Never stand still", { rowBarrier: 0.7, chainKeep: 1, chain: 7.3 }], ["w10", "s", "Quick wrists", { chain: 8.5 }], ["wFinish", "n", "Finish the song", { chainLast: 16 }, 1], "|",
        ["w11", "s", "Tireless arms", { chain: 8.5 }], ["wDance", "k", "Endless dance", { chainLook: 1, chainQuiet: 1, chainKeep: 1, chainMax: 5, chain: 19, last: -15 }],
      ],
      [ // the first strike
        ["w12", "s", "Opening cut", { first: 8.5 }], ["w13", "s", "Long reach", { first: 8.5 }], ["wHeavy", "n", "Heavier heads", { first: 31 }, -1], "|",
        ["w14", "s", "Set feet", { first: 8.5 }], ["wGate", "n", "Aimed at the gap", { markChain: 1, first: 21 }, 1], ["w15", "s", "Running start", { first: 8.5 }], "|",
        ["wDraw", "n", "Drawn before the door", { startCalm: 1, first: 28 }], ["w16", "s", "Two-handed grip", { first: 8.5 }], "|",
        ["w17", "s", "Wide arc", { first: 8.5 }], ["wSwing", "k", "One great swing", { first: 139, strike: -40 }],
      ],
      [ // allies
        ["w18", "s", "Hired blades", { ally: 22 }], ["w19", "s", "Bannermen", { ally: 22 }], ["wBand", "n", "Warband", { warband: 1, ally: 2.5 }, 1], "|",
        ["w20", "s", "Standard bearers", { ally: 22 }], ["wBrothers", "n", "Shield-brothers", { allyWound: 12, allyGuard: 41 }, -1], ["w21", "s", "Marching songs", { ally: 22 }], "|",
        ["wHorn", "n", "Sounding horns", { allyChain: 1, ally: 0.5 }], ["w22", "s", "Veterans", { ally: 22 }], ["wCooks", "n", "Field cooks", { allyHeal: 1.9 }, 1], "|",
        ["w23", "s", "Oathsworn", { ally: 23 }], ["wLord", "k", "Warlord", { ally: 28, warband: 1, strike: -25 }],
      ],
      [ // ending it
        ["w24", "s", "Cruel hooks", { execute: 7.7 }], ["w25", "s", "Low cuts", { execute: 7.7 }], ["wMercy", "n", "Mercy stroke", { execute: 28 }, -1], "|",
        ["w26", "s", "Rising anger", { crescendo: 5 }], ["wBack", "n", "No way back", { crescendo: 17 }, 1], ["w27", "s", "Burned bridges", { crescendo: 5 }], "|",
        ["wCull", "n", "Smell of blood", { execute: 3.2, leech: 0.7 }], ["w28", "s", "Heavy strides", { crescendo: 5 }], "|",
        ["w29", "s", "Last reserves", { crescendo: 5 }], ["wEnd", "k", "All or nothing", { crescendo: 28, power: -10 }],
      ],
    ],
    bridges: [
      ["w3", "wTempo", [["w30", "s", "Quick cuts", { chain: 8.5 }], ["wRed", "n", "Red rhythm", { wound: 7.3, chain: 12 }], ["w31", "s", "Flensing", { wound: 2.9 }]], 0.4],
      ["w14", "w20", [["w32", "s", "Side by side", { ally: 23 }], ["wFront", "n", "First through the gate", { first: 24, ally: 30 }], ["w33", "s", "Shoulder charge", { first: 8.5 }]], 0.4],
      ["w28", "w5", [["w34", "s", "Open veins", { wound: 2 }], ["wDry", "n", "Bled dry", { woundHit: 29, execute: 11 }], ["w35", "s", "Patient killers", { execute: 7.7 }]], 0.2],
    ],
  }),
  scouts: grow({
    name: "Scouts' lodge", unlock: "u_scouts", text: "Weak spots: finding, keeping and spending them. For a Claude that reads and searches.",
    root: ["scouts", "Lodge"], turn: -72, sway: wave(13, 5.2, 0.4),
    roads: [
      [ // marks
        ["c1", "s", "Sketch maps", { mark: 3.5 }], ["c2", "s", "Field notes", { mark: 3.5 }], ["cMarked", "n", "Marked weak spots", { mark: 12.5 }, 1], "|",
        ["c3", "s", "Red chalk", { mark: 3.5 }], ["cEyes", "n", "Many eyes", { stack: 2, volley: 12.5 }, -1], ["c4", "s", "Second look", { volley: 10 }], "|",
        ["cVolley", "n", "Volley", { volley: 34 }], ["c5", "s", "Fletchers", { mark: 3.5 }], "|",
        ["c6", "s", "Long sight", { mark: 3.5 }], ["cHunter", "k", "Patient hunter", { mark: 36, hunter: 1 }],
      ],
      [ // the ambush
        ["c14", "s", "Low cover", { ambush: 3.9 }], ["c15", "s", "Upwind", { ambush: 3.9 }], ["cAmbush", "n", "Ambush", { ambush: 15 }, -1], "|",
        ["cVan", "n", "Vanguard", { firstMark: 1, last: -6 }], ["c16", "s", "Hand signs", { ambush: 3.9 }], ["cHide", "n", "Gaps in the hide", { hide: 100, mark: 11 }, 1], "|",
        ["cSnare", "n", "Snares", { keepMarks: 1, stack: 1, ambush: 11 }], ["c17", "s", "Covered pits", { ambush: 3.9 }], "|",
        ["c18", "s", "The narrow path", { ambush: 3.9 }], ["cTrap", "k", "The sprung trap", { ambush: 31, everyMark: 1, last: -25 }],
      ],
      [ // where it hurts: weak spots spent on wounds, health, the last blow
        ["c19", "s", "Old scars", { woundMark: 120 }], ["c20", "s", "Hunting knives", { woundMark: 120 }], ["cHurts", "n", "Where it hurts", { bleedMark: 1, wound: 2.8 }, 1], "|",
        ["c21", "s", "Foraging", { markHeal: 0.2 }], ["cHerbs", "n", "Herbs on the way", { markHeal: 0.8 }, -1], ["c22", "s", "Heartwood", { lastMarks: 3.1 }], "|",
        ["cHeart", "n", "The shown heart", { lastMarks: 11 }], ["c23", "s", "One breath, one arrow", { lastMarks: 3.1 }], "|",
        ["c24", "s", "Black fletching", { lastMarks: 3.1 }], ["cArrow", "k", "One arrow", { lastMarks: 33, stack: 2, strike: -30 }],
      ],
      [ // quiet steps
        ["c7", "s", "Quiet steps", { guard: 3.9 }], ["c8", "s", "Soft boots", { lookCost: 36, guard: 2.3 }], ["cUnseen", "n", "Unseen", { lookCost: 75, guard: 10 }, -1], "|",
        ["c9", "s", "Grey cloaks", { guard: 3.9 }], ["cGone", "n", "Gone before the blow", { lastGuard: 4.4 }, 1], ["c10", "s", "Back doors", { lastGuard: 1.3 }], "|",
        ["c11", "s", "No tracks", { lastGuard: 1.3 }], ["cSlip", "n", "Slip the answer", { lastGuard: 3.2, riposte: 1.7 }, -1], "|",
        ["c12", "s", "Night eyes", { guard: 3.9 }], ["cGhost", "k", "Ghost walk", { guard: 38, lastGuard: 24, lookCost: 100, hp: -12 }],
      ],
      [ // study: knowledge that grows over the place
        ["c25", "s", "Notebooks", { study: 3 }], ["c26", "s", "Watch posts", { study: 3 }], ["cStudy", "n", "Know the enemy", { studyMark: 9.5, study: 3.1 }, 1], "|",
        ["c27", "s", "Old accounts", { study: 3 }], ["cLore", "n", "Hunters' lore", { study: 9.5, execute: 12.5 }, -1], ["c28", "s", "Asked in taverns", { study: 3 }], "|",
        ["cWatch", "n", "The long watch", { study: 9.5, crescendo: 3.5 }], ["c29", "s", "Copied maps", { study: 3.1 }], "|",
        ["c30", "s", "Named and numbered", { study: 3.1 }], ["cSage", "k", "Nothing hidden", { study: 50, first: -40 }],
      ],
    ],
    bridges: [
      ["c16", "c22", [["c31", "s", "Marked trees", { ambush: 3.9 }], ["cPinned", "n", "Pinned down", { ambush: 15, woundMark: 40 }], ["c32", "s", "Barbed snares", { woundMark: 121 }]], 0.3],
      ["c9", "c27", [["c33", "s", "Listening posts", { study: 3.1 }], ["cShadow", "n", "From the shadows", { guard: 11, study: 1.9 }], ["c34", "s", "Dark lanterns", { guard: 3.9 }]], 0.3],
      ["c29", "c5", [["c35", "s", "Arrow marks", { mark: 3.5 }], ["cPlans", "n", "Laid plans", { study: 2, mark: 10 }], ["c36", "s", "Signal arrows", { study: 3.1 }]], 0.2],
    ],
  }),
  infirmary: grow({
    name: "Infirmary", unlock: "u_infirmary", text: "Healing, standing with your back to the wall, getting back up. For a Claude that doesn't give up.",
    root: ["infirmary", "Ward"], turn: -90, sway: (r, i) => (i % 2 ? 1 : -1) * 2.3 * Math.max(0, r - 2),
    roads: [
      [ // broth: full health
        ["i1", "s", "Warm stew", { regen: 0.6 }], ["i2", "s", "Herb garden", { regen: 0.6 }], ["iBroth", "n", "Hot broth", { regen: 1.7 }, -1], "|",
        ["i3", "s", "Good bread", { fullBlow: 10 }], ["iFull", "n", "In good health", { fullBlow: 36 }, 1], ["i4", "s", "Clean water", { regen: 0.6 }], "|",
        ["iOver", "n", "More than full", { overheal: 1, regen: 1.7 }], ["i5", "s", "Morning walks", { fullBlow: 10 }], "|",
        ["i6", "s", "Honey and salt", { regen: 0.6 }], ["iMartyr", "k", "The martyr's bowl", { martyr: 798, regen: 5.5 }],
      ],
      [ // back to the wall: low health
        ["i7", "s", "Clenched teeth", { low: 3.6 }], ["i8", "s", "Tight bandages", { low: 3.6 }], ["iTonic", "n", "Bitter tonic", { low: 12 }, 1], "|",
        ["i9", "s", "Nothing to lose", { lowBlow: 12 }], ["iWall", "n", "Back to the wall", { lowMark: 1, lowBlow: 8.5 }, -1], ["i10", "s", "Smell of smoke", { lowBlow: 12 }], "|",
        ["iStand", "n", "Last stand", { second: 2.9, low: 2.9 }], ["i11", "s", "Stitched wounds", { low: 3.6 }], ["iNot", "n", "Not today", { secondBlow: 13, second: 2.2 }, 1], "|",
        ["i12", "s", "Cold sweat", { lowBlow: 12 }], ["iDoor", "k", "Death's door", { door: 1, low: 58, lowBlow: 79 }],
      ],
      [ // getting back up
        ["i13", "s", "Splints", { rise: 2.2, regen: 0.5 }], ["i14", "s", "Grit", { fallGuard: 8, power: 4.1 }], ["iBandages", "n", "Field bandages", { rise: 3.4, regen: 1.6 }, -1], "|",
        ["i15", "s", "Stretchers", { fallGuard: 12, armour: 0.8 }], ["iLearn", "n", "Learn from it", { fallChain: 1, mark: 26 }, 1], ["i16", "s", "Spit it out", { fallGuard: 8, power: 4.1 }], "|",
        ["iSpite", "n", "Spite", { fallGuard: 20, power: 14 }], ["i17", "s", "Crutches", { fallGuard: 11, armour: 0.8 }], ["iSalts", "n", "Smelling salts", { fallGuard: 36, armour: 3 }, -1], "|",
        ["i18", "s", "Old wounds", { fallGuard: 4.2, hp: 1.6 }], ["iWill", "k", "Iron will", { fallGuard: 77, armour: 10, power: 10, ironWill: 1 }],
      ],
      [ // hardy folk: health
        ["i19", "s", "Cots", { hp: 1.7 }], ["i20", "s", "Double rations", { hp: 1.7 }], ["iHardy", "n", "Hardy folk", { hp: 5.8 }, 1], "|",
        ["i21", "s", "Cold baths", { hp: 1.7 }], ["iScar", "n", "Scar tissue", { temper: 2.4, hp: 4.1 }, -1], ["i22", "s", "Thick skin", { temper: 2.2 }], "|",
        ["iThick", "n", "Thick blood", { hpBlow: 1.4, hp: 5.5 }], ["i23", "s", "Red meat", { hp: 1.7 }], "|",
        ["i24", "s", "Broad backs", { hp: 1.7 }], ["iOx", "k", "Heart of an ox", { hp: 25, last: -20, first: -30 }],
      ],
      [ // taking it back: healing as a weapon
        ["i25", "s", "Taste of iron", { leech: 0.5 }], ["i26", "s", "Second wind", { leech: 0.5 }], ["iTaste", "n", "Taste of victory", { leech: 1.4 }, -1], "|",
        ["i27", "s", "Leech jars", { healHit: 55 }], ["iBorrow", "n", "Borrowed strength", { healHit: 182 }, 1], ["i28", "s", "Bone saws", { leech: 0.5 }], "|",
        ["iHands", "n", "Steady hands", { allyHeal: 1, quietHeal: 1, markHeal: 0.7 }], ["i29", "s", "Salted cuts", { healHit: 55 }], "|",
        ["i30", "s", "Red basins", { leech: 0.5 }], ["iFeast", "k", "Red feast", { leech: 34, hp: -30 }],
      ],
    ],
    bridges: [
      ["i9", "i15", [["i31", "s", "Biting down", { low: 3.6 }], ["iStub", "n", "Too stubborn to fall", { low: 11, fallGuard: 20, lowBlow: 4.6 }], ["i32", "s", "Clenched fists", { fallGuard: 8, power: 4.1 }]], 0.4],
      ["i27", "i3", [["i33", "s", "Second helping", { regen: 0.6 }], ["iTable", "n", "The long table", { regen: 0.6, leech: 1.3 }], ["i34", "s", "Marrow broth", { leech: 0.5 }]], 0.4],
      ["i21", "i28", [["i35", "s", "Raw liver", { hp: 1.7 }], ["iBlood", "n", "Blood for blood", { leech: 0.8, hp: 3 }], ["i36", "s", "Strong stomachs", { leech: 0.5 }]], 0.4],
    ],
  }),
  tower: grow({
    name: "Quiet tower", unlock: "u_tower", text: "Calm, patience and the last blow. For a Claude that thinks before it answers.",
    root: ["tower", "Stair"], turn: -108, sway: (r) => -4.6 * r + 18,
    roads: [
      [ // calm
        ["t1", "s", "Meditation", { gather: 3.9 }], ["t2", "s", "Slow breath", { gather: 3.9 }], ["tDeep", "n", "Deep breath", { gather: 14 }, 1], "|",
        ["t3", "s", "Cold stone", { gather: 3.9 }], ["tHold", "n", "Held breath", { keepFocus: 1, gather: 10 }, -1], ["t4", "s", "Bare walls", { gather: 3.9 }], "|",
        ["tDawn", "n", "Morning calm", { startCalm: 1, gather: 8.5 }], ["t5", "s", "Empty hands", { gather: 3.9 }], "|",
        ["t6", "s", "No wind", { gather: 3.9 }], ["tWater", "k", "Still water", { gather: 40, startCalm: 1, strike: -30 }],
      ],
      [ // the last blow
        ["t7", "s", "Focus", { last: 3.5 }], ["t8", "s", "Final word", { last: 3.5 }], ["tGathered", "n", "Gathered strength", { last: 12 }, -1], "|",
        ["t9", "s", "Closing stance", { last: 3.5 }], ["tSure", "n", "Sure hand", { unbroken: 13.5 }, 1], ["t10", "s", "Measured steps", { unbroken: 3.8 }], "|",
        ["tPatience", "n", "Patience", { crescendo: 18.5 }], ["t11", "s", "Counted heartbeats", { last: 3.5 }], "|",
        ["t12", "s", "Dark clouds", { last: 3.5 }], ["tStorm", "k", "Storm", { storm: 1, last: 33 }],
      ],
      [ // echoes
        ["t13", "s", "Struck bowls", { echo: 3.1 }], ["t14", "s", "Long halls", { echo: 3.1 }], ["tEcho", "n", "Echo", { echo: 11 }, 1], "|",
        ["t15", "s", "Humming glass", { echo: 3.1 }], ["tRing", "n", "Ringing stones", { echoWound: 38, echo: 5 }, -1], ["t16", "s", "Second voice", { echo: 3.1 }], "|",
        ["tChoir", "n", "The choir", { echo: 8.5, chainLast: 5 }], ["t17", "s", "Answering hills", { echo: 3.2 }], "|",
        ["t18", "s", "Bronze and tin", { echo: 3.2 }], ["tBell", "k", "The great bell", { echo: 39, strike: -30 }],
      ],
      [ // insight
        ["t19", "s", "Candles", { peace: 5.5 }], ["t20", "s", "Few words", { peace: 5.5 }], ["tWord", "n", "A word is enough", { peace: 18.5 }, -1], "|",
        ["tInsight", "n", "Insight", { quietMark: 1, mark: 1.7 }], ["t21", "s", "Read twice", { mark: 3.9 }], ["tMeal", "n", "Quiet hour", { quietHeal: 1.5 }, 1], "|",
        ["tStars", "n", "Reading the stars", { lastMarks: 10.5, stack: 1 }], ["t22", "s", "Star charts", { lastMarks: 3.8 }], "|",
        ["t23", "s", "The seventh lens", { mark: 3.9 }], ["tOracle", "k", "The oracle", { everyMark: 1, quietMark: 1, stack: 1, startCalm: 1, gather: 39, mark: 39, hp: -25 }],
      ],
      [ // stillness
        ["t24", "s", "Silence", { still: 28 }], ["t25", "s", "Closed shutters", { still: 28 }], ["tStill", "n", "Stillness", { still: 28, lastGuard: 3.9 }, 1], "|",
        ["t26", "s", "Chalk circles", { quietBarrier: 0.5 }], ["tWard", "n", "Ward of silence", { quietBarrier: 2 }, -1], ["t27", "s", "Salt lines", { quietBarrier: 0.5 }], "|",
        ["t28", "s", "Locked doors", { lastGuard: 1.7 }], ["tVeil", "n", "The drawn veil", { lastGuard: 5, barrierBlow: 1.7 }, 1], "|",
        ["t29", "s", "New moon", { lastGuard: 1.7 }], ["tMoon", "k", "The moon door", { lastGuard: 15.5, still: 9, first: -50 }],
      ],
    ],
    bridges: [
      ["t9", "t15", [["t30", "s", "Low thunder", { last: 3.5 }], ["tThunder", "n", "Rolling thunder", { last: 7.8, echo: 3.9 }], ["t31", "s", "Far rain", { echo: 3.1 }]], 0.3],
      ["t26", "t3", [["t32", "s", "Wax seals", { quietBarrier: 0.5 }], ["tCell", "n", "The bare cell", { quietBarrier: 1.2, gather: 7.2 }], ["t33", "s", "Folded hands", { gather: 3.9 }]], 0.3],
      ["t22", "t28", [["t34", "s", "Dimmed lamps", { peace: 5.9 }], ["tDark", "n", "The listening dark", { peace: 6.2, lastGuard: 3.9 }], ["t35", "s", "Held keys", { lastGuard: 1.7 }]], 0.2],
    ],
  }),
};

// Relics are won at strongholds. Each is a node of its own that costs a point and does what no other node does; it is set
// into one of its sockets, and moved like any node is given back. A socket hangs beside a node: house → [id, beside].
export const RELICS = {
  hinge: { name: "The Red Hinge", text: "The last blow leaves wounds, as strikes do.", fx: { lastWound: 1, wound: 10 }, sockets: { weapons: ["wHinge", "wJagged"], tower: ["tHinge", "tGathered"] } },
};
for (const [relic, r] of Object.entries(RELICS)) for (const [house, [id, beside]] of Object.entries(r.sockets)) {
  // where there is the most room around the node, inside its ring
  const nodes = TREES[house].nodes, [, [bx, by], , , , , ring] = nodes.find((n) => n[0] === beside), at = new Map(nodes.map((n) => [n[0], n[1]]));
  const roads = nodes.flatMap((n) => n[5].map((l) => [n[1], at.get(l)]));
  let best = null;
  for (let a = 0; a < 360; a += 5) for (const d of [1.25, 1.5]) {
    const x = bx + d * Math.cos(a * Math.PI / 180), y = by + d * Math.sin(a * Math.PI / 180), R = Math.hypot(x, y);
    if (R < RING_AT[ring] + 0.35 || R > (RING_AT[ring + 1] || 99) - 0.35) continue;
    let room = 9;
    for (const [nx, ny] of at.values()) if (nx !== bx || ny !== by) room = Math.min(room, Math.hypot(nx - x, ny - y));
    for (const [[ax, ay], [cx, cy]] of roads) {
      const dx = cx - ax, dy = cy - ay, u = Math.max(0, Math.min(1, ((x - ax) * dx + (y - ay) * dy) / (dx * dx + dy * dy)));
      room = Math.min(room, 1.5 * Math.hypot(x - ax - u * dx, y - ay - u * dy));
    }
    if (!best || room > best.room + 0.01) best = { room, x, y };
  }
  nodes.push([id, [best.x, best.y], "x", r.name, r.fx, [beside], ring, relic]);
}

export const ORDER = ["hall", "smithy", "weapons", "scouts", "infirmary", "tower"];

/** id → {tree, id, x, y, kind, name, fx, ring (0-3), links (both ways)} */
export const NODES = new Map();
for (const t of ORDER) {
  const orbits = TREES[t].orbits || {};
  for (const [id, pos, kind, name, fx, to, ring, relic] of TREES[t].nodes) {
    let x, y, orbit = null;
    if (pos[0] === "o") {
      const [cx, cy, r] = orbits[pos[1]];
      x = cx + r * Math.cos(pos[2] * Math.PI / 180); y = cy + r * Math.sin(pos[2] * Math.PI / 180);
      orbit = { name: pos[1], r, a: pos[2] };
    } else [x, y] = pos;
    NODES.set(id, { tree: t, id, x, y, orbit, kind, name, fx, ring, relic: relic || "", links: new Set(to) });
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
/** Whether a node may be in a build at all: a relic's socket only with the relic, and only one of its sockets. */
export const settable = (id, taken, relics = []) => { const r = NODES.get(id).relic; return !r || (relics.includes(r) && !taken.some((t) => t !== id && NODES.get(t).relic === r)); };
/** Nodes that can be taken next; relics: the ones the guild has won. */
export function frontier(taken, relics = []) {
  const h = held(taken), out = new Set();
  for (const id of h) for (const l of NODES.get(id).links) if (!h.has(l) && NODES.get(l).kind !== "r" && settable(l, taken, relics)) out.add(l);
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
/** Health is shown ten times bigger than the rules count it: "+12 health" of 1,000 reads better than 1.2 of 100. */
export const SHOWN = 10;
const HEALTH = new Set(["hp", "barrier", "shatter", "allyHeal", "markHeal", "regen", "rise", "second", "rowBarrier", "quietBarrier", "quietHeal"]);
const MOST = { lookCost: 100, hide: 100 }; // more than this does nothing
/** What a set of effects says, one text per effect. */
export const lines = (fx) => Object.entries(fx).filter(([k]) => FX[k]).map(([k, all]) => {
  const v = Math.min(all, MOST[k] ?? all);
  const [gain, price] = FX[k].split("|"), n = HEALTH.has(k) ? Math.round(Math.abs(v) * SHOWN) : Math.round(Math.abs(v) * 10) / 10;
  return (v < 0 && price ? price : gain).replace("{%}", n + "%").replace("{}", n);
});
export const describe = (fx) => lines(fx).join("; ");
/** A house's rings its building's level has opened (0-3); the hall has only one. */
export const ringsOpen = (level) => RINGS.filter((l) => level >= l).length - 1;
/** Whether the building has grown enough for a node; levels: {house: level}. */
export const grown = (id, levels) => { const n = NODES.get(id); return n.tree === "hall" || n.ring <= ringsOpen(levels[n.tree] || 0); };
