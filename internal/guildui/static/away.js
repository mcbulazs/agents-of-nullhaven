// What happened while the player was away, added up: the page keeps a few totals each time it is looked
// at, and the next look compares them with the guild as it is then. Pure (no DOM), so it can be checked alone.
import { TREES, RINGS } from "./trees.js";
import { many } from "./side.js";

export const AWAY = 5 * 60e3; // a shorter absence isn't worth a window
const HOUSES = ["smithy", "weapons", "scouts", "infirmary", "tower"];
// what Claude does that grows a building (guild/growth.go)
const DID = { weapons: "edited, ran things or sent helpers", scouts: "read and searched", infirmary: "got going again after failures", tower: "answered without tools" };
const name = (k) => TREES[k].name, levelOf = (g) => Math.floor((-1 + Math.sqrt(1 + 2 * (g + 1e-6))) / 2); // guild.LevelOf

/** The totals to compare with later. */
export function totals(view, now = Date.now()) {
  const st = view.state, t = st.tally;
  return { now, events: t.Events, pushes: t.Pushes, won: t.Won, lost: t.Lost, xp: t.XP || 0, gold: t.Gold || 0, level: st.level, growth: { ...st.growth }, land: { ...t.Land }, last: st.recent?.at(-1)?.at || "",
    gates: Object.fromEntries(Object.entries(view.gates || {}).map(([id, g]) => [id, { name: g.name, odds: g.odds, wins: g.wins }])) };
}

/** The window's lines, or null when nothing happened. */
export function summary(was, view) {
  const st = view.state, is = totals(view), d = (k) => is[k] - was[k], lines = [];
  if (d("events") <= 0) return null;
  const won = d("won"), lost = d("lost");
  if (won || lost) lines.push(`${won ? `${many(won, "place", "places")} won` : "No place won"}, ${lost || "none"} lost: ${d("xp")} XP and ${d("gold")} gold.`);
  else lines.push(`Your Claude made ${many(d("pushes"), "push", "pushes")}. No place is decided yet.`);
  if (d("level") > 0) lines.push(`Your guild rose from level ${was.level} to ${is.level}.`);
  if (view.points) lines.push(`You have ${many(view.points, "point", "points")} to spend in the town.`);
  lines.push(...grown(was, is, st.taken || []), ...gates(was, is, st));
  const fresh = (st.recent || []).filter((r) => r.at > was.last);
  for (const r of fresh.filter((r) => r.relic)) lines.push(`${r.relic} is yours: set it in a tree in the town.`);
  for (const r of fresh.filter((r) => !r.won).slice(-2).reverse()) lines.push(`${r.name} was lost. ${r.why || ""}`.trim());
  return lines;
}

/** Which buildings grew, and whether from Claude's work or from the places won. */
function grown(was, is, taken) {
  const all = HOUSES.map((k) => {
    const by = (is.growth[k] || 0) - (was.growth[k] || 0), land = (is.land[k] || 0) - (was.land[k] || 0);
    return { k, claude: by - land, land, from: levelOf(was.growth[k] || 0), to: levelOf(is.growth[k] || 0) };
  }).sort((a, b) => b.claude - a.claude || b.land - a.land);
  const up = all.filter((b) => b.to > b.from);
  const lines = up.map((b) => {
    const why = b.claude >= b.land ? `${b.land ? "mostly " : ""}because your Claude ${DID[b.k]}` : `${b.claude > 0.5 ? "mostly " : ""}thanks to the places won`;
    return `The ${name(b.k)} grew to level ${b.to}, ${why}.${!taken.includes(TREES[b.k].unlock) ? " It isn't built yet: the Town hall's tree opens it." : RINGS.some((r) => r > b.from && r <= b.to) ? " A new ring of its tree is open." : ""}`;
  });
  const most = all[0];
  if (most.claude > 0 && !up.some((b) => b.claude >= b.land)) lines.push(`What your Claude did helped the ${name(most.k)} most: it ${DID[most.k]}.`);
  return lines;
}

/** News of the strongholds with rules. */
function gates(was, is, st) {
  const lines = [];
  for (const [id, g] of Object.entries(was.gates)) if (st.held.includes(id)) lines.push(`${g.name} has fallen. It's yours!`);
  for (const [id, g] of Object.entries(is.gates)) {
    const b = was.gates[id];
    if (!b) lines.push(`A stronghold came in sight: ${g.name}. Its card on the map says how it fights.`);
    else if (g.wins && g.wins >= b.wins) lines.push(`${g.name} held. Win ${many(g.wins, "more place", "more places")} before the next try.`);
    else if (b.wins && !g.wins) lines.push(`You can storm ${g.name} again. It looks ${g.odds}.`);
    else if (b.odds !== g.odds) lines.push(`${g.name} looks ${g.odds} now. It was ${b.odds}.`);
  }
  return lines;
}
