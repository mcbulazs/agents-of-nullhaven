// Headless check of the trees (docs/design/guild.md 3.4). Do different Claudes want different
// guilds, is nobody hopeless, is failing never worth it, do nodes really combine?
//   docker compose run --rm protocheck node treecheck.js            (~10 min on the laptop)
//   BUDGETS=25 PAIRS=0 ... node treecheck.js                        (quicker)
// For each number of points the enemy is fitted so the measured days' best guild wins about 80%.
import { NODES, ORDER, TREES, stats } from "./js/trees.js";
import { CLAUDES } from "./js/guildfight.js";
import { career, fit, fitOf, houseOf, rate, rateOf } from "./js/treesearch.js";

const N = Number(process.env.N) || 60, BUDGETS = (process.env.BUDGETS || "10,25,50,90").split(",").map(Number), MAX = Math.max(...BUDGETS);
const TIERS = JSON.parse(process.env.TIERS || "[0.95,0.02]"), claudes = Object.keys(CLAUDES);
let bad = 0;
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) bad++; };
const name = (id) => NODES.get(id).name, pc = (x) => (100 * x).toFixed(0);
const per = (b) => { const o = {}; for (const id of b) o[houseOf(id)] = (o[houseOf(id)] || 0) + 1; return o; };
const top = (b) => Object.entries(per(b)).filter(([t]) => t !== "hall").sort((a, b) => b[1] - a[1])[0]?.[0] || "hall";

const careers = Object.fromEntries(claudes.map((n) => [n, career(CLAUDES[n], (p) => TIERS[0] + TIERS[1] * p, MAX, 30)]));

{ // the fight itself must not favour a kind of Claude
  const tier = fit([], CLAUDES.real, 0.5), base = claudes.map((n) => rate([], CLAUDES[n], tier, 400).win);
  console.log("== no points ==  " + claudes.map((n, i) => `${n} ${pc(base[i])}%`).join("  "));
  check(Math.max(...base) - Math.min(...base) <= 0.12, "without points, every kind of Claude within 12 points");
}
for (const B of BUDGETS) {
  const cut = Object.fromEntries(claudes.map((n) => [n, careers[n].slice(0, B)]));
  const tier = Math.max(...claudes.map((a) => fit(cut[a], CLAUDES.real, 0.8, N)));
  console.log(`\n== ${B} points (enemy ×${tier.toFixed(2)}) ==`);
  const wins = Object.fromEntries(claudes.map((a) => [a, claudes.map((n) => rate(cut[a], CLAUDES[n], tier, N).win)]));
  for (const n of claudes) {
    const b = cut[n], p = per(b);
    console.log(`  ${CLAUDES[n].name.padEnd(19)} ${pc(wins[n][claudes.indexOf(n)]).padStart(3)}%  ${ORDER.filter((t) => p[t]).map((t) => `${TREES[t].name} ${p[t]}`).join(", ")}\n      [${b.filter((id) => "nk".includes(NODES.get(id).kind)).map((id) => (NODES.get(id).kind === "k" ? name(id).toUpperCase() : name(id))).join(", ")}]`);
  }
  console.log("  guild of ↓ with the Claude →" + claudes.map((n) => n.padStart(10)).join(""));
  for (const a of claudes) console.log("  " + CLAUDES[a].name.padEnd(28) + wins[a].map((x) => pc(x).padStart(10)).join(""));
  const best = claudes.map((_, i) => Math.max(...claudes.map((a) => wins[a][i]))), own = claudes.filter((n, i) => wins[n][i] >= best[i] - 0.05).length;
  check(Math.min(...best) >= 0.5, `no Claude is hopeless: each one's best guild wins ${pc(Math.min(...best))}–${pc(Math.max(...best))}%`);
  if (B >= 25) {
    check(new Set(claudes.map((n) => top(cut[n]))).size >= 3, `Claudes lean on different buildings (${[...new Set(claudes.map((n) => top(cut[n])))].map((t) => TREES[t].name).join(", ")})`);
    check(own >= 4, `a Claude's own guild suits it best, or nearly (${own} of ${claudes.length})`);
    const often = [...NODES.values()].filter((x) => "nk".includes(x.kind)).map((x) => [x.name, claudes.filter((n) => cut[n].includes(x.id)).length]).filter(([, k]) => k >= 5);
    check(often.length <= B / 25, `hardly any big node is in every guild (${often.map(([n, k]) => `${n} ${k}`).join(", ") || "none"})`);
  }
}

// A failed call is held against the same turns without it, not against one that worked: a call that works is also a
// small blow less for the last one, so a guild built on its last blow likes fewer calls, failed or not.
{ // failing more never helps, with any guild found and with the ones built around getting back up
  console.log("\n== failing on purpose: enemy strength beaten half the time, with no, 7 and 20% of calls failing; and with those never made ==");
  const spite = ["i13", "i14", "iBandages", "i15", "iLearn", "i16", "iSpite", "i17", "iSalts", "i31", "iStub", "i32", "i18"];
  let worst = 0;
  for (const [label, b] of [...claudes.map((n) => [CLAUDES[n].name, careers[n].slice(0, 50)]), ["Everything about falling", spite], ["The same, with weak spots", [...spite, "c1", "c2", "cMarked", "cPinned", "c14", "c15", "cAmbush"]]]) {
    const s = stats(b), t = [0, 0.07, 0.2].map((fail) => fitOf(s, { ...CLAUDES.real, fail }, 0.5, 200));
    const not = [0.07, 0.2].map((fail) => fitOf(s, { ...CLAUDES.real, fail, skip: true }, 0.5, 200));
    worst = Math.max(worst, t[1] / not[0] - 1, t[2] / not[1] - 1);
    console.log(`  ${label.padEnd(26)} ${t.map((x) => x.toFixed(3)).join("  ")}   never made ${not.map((x) => x.toFixed(3)).join("  ")}`);
  }
  check(worst <= 0.01, `failing never beats not making the call (at most ${(100 * worst).toFixed(1)}%)`);
}

if (process.env.PAIRS !== "0") { // combos: two big nodes together against each alone, in percent of enemy strength
  const big = [...NODES.values()].filter((n) => "nk".includes(n.kind) && n.tree !== "hall"), seen = [];
  for (const n of claudes) {
    const c = CLAUDES[n], s = stats(careers[n].slice(0, 30)), tier = fitOf(s, c, 0.5), m = (x) => rateOf(x, c, tier, 40).margin;
    const add = (...ids) => { const t = { ...s }; for (const id of ids) for (const [k, v] of Object.entries(NODES.get(id).fx)) t[k] = (t[k] || 0) + v; return t; };
    const base = m(s), slope = (rateOf(s, c, tier / 1.06, 100).margin - rateOf(s, c, tier * 1.06, 100).margin) / 12;
    const one = new Map(big.map((x) => [x.id, (m(add(x.id)) - base) / slope]));
    for (let i = 0; i < big.length; i++) for (let j = i + 1; j < big.length; j++) {
      const a = big[i].id, b = big[j].id, both = (m(add(a, b)) - base) / slope, extra = both - one.get(a) - one.get(b);
      if (extra > 2 && both > 4) seen.push({ a, b, n, both, extra });
    }
  }
  seen.sort((x, y) => y.extra - x.extra);
  const pairs = new Map(); for (const p of seen) if (!pairs.has(p.a + p.b)) pairs.set(p.a + p.b, p);
  const list = [...pairs.values()], across = list.filter((p) => houseOf(p.a) !== houseOf(p.b)), used = new Set(list.flatMap((p) => [p.a, p.b]));
  console.log(`\n== combos: ${list.length} pairs do at least 2% more together than apart, ${across.length} of them across two buildings; ${used.size} of ${big.length} big nodes have a partner ==`);
  const shown = new Map(); for (const p of list) { if ((shown.get(p.a) || 0) > 2 || (shown.get(p.b) || 0) > 2) continue; for (const x of [p.a, p.b]) shown.set(x, (shown.get(x) || 0) + 1); console.log(`  +${p.extra.toFixed(1).padStart(4)}  (${p.both.toFixed(0).padStart(3)} together)  ${name(p.a)} + ${name(p.b)}  (${CLAUDES[p.n].name})`); if ([...shown.values()].reduce((a, b) => a + b, 0) > 90) break; }
  console.log("  no partner: " + big.filter((x) => !used.has(x.id)).map((x) => x.name).join(", "));
  check(used.size >= big.length * 0.6 && across.length >= 100, "most big nodes combine with another");
}
process.exit(bad ? 1 : 0);
