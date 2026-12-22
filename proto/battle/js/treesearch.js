// The search the trees' checks share (treecheck.js, treetune.mjs): win rates of a build for a
// made-up Claude, and a guild's career grown one node (or a short path to a big node) at a time.
import { NODES, frontier, stats } from "./trees.js";
import { CLAUDES, TRAITS, place } from "./guildfight.js";

const TR = Object.keys(TRAITS);

/** Win rate (0..1) over all three traits, the same seeds every time; score adds a little margin. */
export function rate(taken, c, tier, n, traits = TR) {
  const s = stats(taken);
  let won = 0, margin = 0;
  for (const t of traits) for (let i = 0; i < n; i++) { const r = place(s, t, tier, c, 1 + i * 7919); won += r.won; margin += r.margin; }
  const k = n * traits.length;
  return { win: won / k, score: won / k + 0.15 * margin / k };
}

/** Paths of 1 to 3 untaken nodes that can be taken in order. */
export function paths(taken, allowed) {
  const out = [], walk = (t, p) => {
    for (const id of frontier(t)) {
      if (!allowed(id)) continue;
      const q = [...p, id]; out.push(q);
      if (q.length < 3) walk([...t, id], q);
    }
  };
  walk(taken, []);
  // a longer path is only worth weighing when it reaches something big or opens a house
  return out.filter((p) => p.length === 1 || "nku".includes(NODES.get(p.at(-1)).kind) || p.some((id) => NODES.get(id).kind === "u"));
}

/** The enemy strength at which a build wins `target` of its places. */
export function fit(build, c = CLAUDES.real, target = 0.8, n = 150) {
  let lo = 0.5, hi = 4;
  for (let i = 0; i < 14; i++) { const m = (lo + hi) / 2; if (rate(build, c, m, n).win > target) lo = m; else hi = m; }
  return (lo + hi) / 2;
}

/** A guild's career: one path at a time, the best gain per point against the enemy it will meet then. */
export function career(c, tiers, max, n, allowed = () => true) {
  let taken = [];
  while (taken.length < max) {
    let best = null;
    for (const p of paths(taken, allowed)) {
      const len = taken.length + p.length;
      if (len > max) continue;
      const tier = tiers[len], gain = (rate([...taken, ...p], c, tier, n).score - rate(taken, c, tier, n).score) / p.length;
      if (!best || gain > best.gain) best = { p, gain };
    }
    if (!best) break;
    taken = [...taken, ...best.p];
  }
  return taken;
}
