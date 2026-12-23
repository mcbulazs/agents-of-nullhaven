// The search the trees' checks share (treecheck.js, treetune.mjs): win rates of a build for a
// made-up Claude, and a guild's career grown towards one big node at a time.
import { FX, NODES, ORDER, grown, held, settable, stats } from "./trees.js";
import { CLAUDES, TRAITS, place } from "./guildfight.js";

const TR = Object.keys(TRAITS);
/** The same numbers with every effect present: one shape for all guilds, which the fight reads about twice as fast. */
const solid = (s) => { const o = {}; for (const k in FX) o[k] = s[k] || 0; return o; };

/** Win rate (0..1) of a guild's numbers over all three traits, the same seeds every time; margin is how clearly, and score both. */
export function rateOf(s, c, tier, n, traits = TR, rules = "") {
  s = solid(s);
  let won = 0, margin = 0;
  for (const t of traits) for (let i = 0; i < n; i++) { const r = place(s, t, tier, c, 1 + i * 7919, rules); won += r.won; margin += Math.min(1.5, r.margin); }
  const k = n * traits.length;
  return { win: won / k, margin: margin / k, score: 0.5 * won / k + margin / k };
}
export const rate = (taken, c, tier, n, traits, rules) => rateOf(stats(taken), c, tier, n, traits, rules);

/** The enemy strength at which a guild's numbers win `target` of its places. */
export function fitOf(s, c = CLAUDES.real, target = 0.8, n = 100) {
  let lo = 0.3, hi = 12;
  for (let i = 0; i < 13; i++) { const m = Math.sqrt(lo * hi); if (rateOf(s, c, m, n).win > target) lo = m; else hi = m; }
  return Math.sqrt(lo * hi);
}
export const fit = (build, c, target, n) => fitOf(stats(build), c, target, n);

/**
 * How far a Claude's buildings have grown when the guild has this many points. Follows from the
 * rules alone: what the levels cost in XP, about 16 XP a place, five turns a place, and growth as
 * the server counts it (internal/guild/growth.go). Only the split differs between Claudes.
 */
const mixes = new Map();
/** What the places a guild wins feed, when nobody picks them for it (measured over 12 maps and 1,160 turns). */
export const LAND = globalThis.process?.env.LAND ? JSON.parse(process.env.LAND) : { smithy: 0.35, weapons: 0.34, scouts: 0.12, infirmary: 0.1, tower: 0.09 };
export function levelsAt(points, c) {
  let mix = mixes.get(c);
  if (!mix) {
    const acts = 1 - c.noTools, fell = c.noTools < 1 ? Math.min(0.5, c.fail * 7) : 0; // about 7 actions a turn
    const w = 1 - c.look - 0.06, hall = w / (w + c.look);
    mix = { tower: c.noTools, infirmary: acts * fell / 2, weapons: acts * (1 - fell / 2) * hall, scouts: acts * (1 - fell / 2) * (1 - hall) };
    mixes.set(c, mix);
  }
  const turns = 1.6 * points * points + 6.4 * points, out = {};
  const level = (g) => Math.floor((-1 + Math.sqrt(1 + 2 * g)) / 2); // level n costs 4n
  for (const h in LAND) out[h] = level((mix[h] || 0) * turns + LAND[h] * turns / 5);
  return out;
}

/** The relics the searched guilds have won (none: their sockets stay empty). */
export const relics = [];
/** The cheapest ways from what's held to every node grown enough: id → the untaken nodes on the way. */
export function ways(taken, levels, allowed = () => true) {
  const h = held(taken), way = new Map(), q = [...h].map((id) => [id, []]), seen = new Set(h);
  while (q.length) {
    const [id, p] = q.shift();
    for (const l of NODES.get(id).links) {
      const n = NODES.get(l);
      if (seen.has(l) || !allowed(l) || !grown(l, levels) || !settable(l, taken, relics)) continue;
      if (n.kind === "r") { if (NODES.get(id).kind === "u") { seen.add(l); q.unshift([l, p]); } continue; } // free, once its house is open
      seen.add(l); const w = [...p, l]; way.set(l, w); q.push([l, w]);
    }
  }
  return way;
}

/**
 * A guild's career: again and again the way to a big node (or a single small one) that gives the
 * most per point. tierAt(points) is the enemy it meets then.
 */
export function career(c, tierAt, max, n, allowed = () => true, levelsOf = levelsAt, rules = "") {
  let taken = [];
  while (taken.length < max) {
    const levels = levelsOf(taken.length + 2, c), room = max - taken.length;
    const base = new Map(); let best = null;
    for (const [id, p] of ways(taken, levels, allowed)) {
      const big = "nkx".includes(NODES.get(id).kind);
      if (p.length > room || p.length > 9 || (!big && p.length > 1) || NODES.get(id).kind === "u") continue;
      const tier = tierAt(taken.length + p.length);
      if (!base.has(tier)) base.set(tier, rate(taken, c, tier, n, TR, rules).score);
      const gain = (rate([...taken, ...p], c, tier, n, TR, rules).score - base.get(tier)) / p.length;
      if (!best || gain > best.gain) best = { p, gain };
    }
    if (!best) break;
    taken = [...taken, ...best.p];
  }
  return taken;
}
export const houseOf = (id) => NODES.get(id).tree;
export const HOUSES = ORDER.slice(1);
