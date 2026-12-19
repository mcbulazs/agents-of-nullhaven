// Headless balance check for the battle prototype (A3.3, A3.5). Runs in node, no DOM:
//   docker compose run --rm protocheck              # full table + the checks
//   docker compose run --rm protocheck node check.js tune   # find the TUNE knobs (65% Resolve wins)
//   docker compose run --rm protocheck node check.js items  # what stances and epics are worth
//   N=400 ... to change fights per cell (default 1000)
// Must hold for every class × personality corner, Steady stance, first region:
//   good > Resolve > careless (Boss and Swarm); Boss vs Swarm within ±5 points on Resolve
//   (good play past ±10 is printed as a warning). The check plays other seeds than the tuner.
import { CLASSES, CORNERS, POLICIES, TUNE, simulate } from "./js/engine.js";

const N = Number(process.env.N || 1000);
const KINDS = (process.env.KINDS || "boss,swarm").split(",");
const POL = ["good", "resolve", "careless"];
// the check plays seeds the tuner never saw (tune passes seed0 = 1)
const CHECK_SEED = 1_000_001;

function rate(kind, cls, corner, pol, n = N, seed0 = CHECK_SEED) {
  let wins = 0;
  let t = 0;
  for (let i = 0; i < n; i++) {
    const r = simulate({ seed: seed0 + i * 7919, kind, difficulty: 1,
      hero: { cls, stance: "steady", ...CORNERS[corner], level: 1, items: [] } }, POLICIES[pol]);
    wins += r.win;
    t += r.t;
  }
  return { win: wins / n, t: t / n };
}

const pct = (v) => (100 * v).toFixed(0).padStart(3) + "%";

if (process.argv[2] === "tune") {
  // Per kind, alternately bisect: difficulty so the mean Resolve win is 65%; the direct and
  // quick knobs so opposite corners win equally; each class's damage taken so it sits at the
  // mean. Prints the TUNE object to paste into js/engine.js.
  const TN = Number(process.env.N || 300);
  const mean = (kind, cells) => cells.reduce((a, [c, k]) => a + rate(kind, c, k, "resolve", TN, 1).win, 0) / cells.length;
  const cells = (f) => Object.keys(CLASSES).flatMap((c) => Object.keys(CORNERS).filter((k) => f(c, k)).map((k) => [c, k]));
  const all = cells(() => true);
  const bisect = (set, lo, hi, f, it = 10) => { // f(x) decreasing in x; find f = 0
    for (let i = 0; i < it; i++) { const m = (lo + hi) / 2; set(m); if (f() > 0) lo = m; else hi = m; }
    set((lo + hi) / 2);
  };
  for (const kind of KINDS) {
    const k = TUNE[kind];
    for (let round = 0; round < 4; round++) {
      bisect((v) => (k.dmg = v), 0.3, 8, () => mean(kind, all) - 0.65);
      for (const cls in CLASSES) {
        const is = (...names) => (c, n) => c === cls && names.includes(n);
        // direct heroes too strong → raise their damage taken
        bisect((v) => (k.direct[cls] = v), -1.2, 1.2, () =>
          mean(kind, cells(is("Brawler", "Reckless"))) - mean(kind, cells(is("Tactician", "Scout"))));
        // quick heroes too weak → lower their damage taken
        bisect((v) => (k.quick[cls] = -v), -1.2, 1.2, () =>
          mean(kind, cells(is("Scout", "Reckless"))) - mean(kind, cells(is("Tactician", "Brawler"))));
        // the middle too strong → raise its damage taken
        bisect((v) => (k.centre[cls] = v), -0.6, 0.6, () =>
          mean(kind, cells(is("Balanced"))) - mean(kind, cells(is("Tactician", "Scout", "Brawler", "Reckless"))));
        bisect((v) => (k.cls[cls] = v), 0.5, 2, () => mean(kind, cells((c) => c === cls)) - mean(kind, all));
      }
      const r = (v) => Math.round(v * 1000) / 1000;
      console.error(`${kind} round ${round + 1}: mean ${(100 * mean(kind, all)).toFixed(1)}%`);
      const map = (o) => `{ ${Object.entries(o).map(([c, v]) => `${c}: ${r(v)}`).join(", ")} }`;
      if (round === 3) console.log(`  ${kind}: { dmg: ${r(k.dmg)}, cls: ${map(k.cls)},\n    direct: ${map(k.direct)}, quick: ${map(k.quick)},\n    centre: ${map(k.centre)} },`);
    }
  }
  process.exit(0);
}

if (process.argv[2] === "items") {
  // What a stance or one epic is worth on Resolve, averaged over every class × corner.
  const IN = Number(process.env.N || 300);
  const avg = (kind, patch) => {
    let w = 0, n = 0;
    for (const cls in CLASSES) for (const c in CORNERS) for (let i = 0; i < IN; i++, n++) {
      const hero = { cls, stance: "steady", ...CORNERS[c], level: 1, items: [], ...patch };
      w += simulate({ seed: 1 + i * 7919, kind, difficulty: 1, hero }, POLICIES.resolve).win;
    }
    return w / n;
  };
  const rows = { "nothing": {}, "Careful stance": { stance: "careful" }, "All-in stance": { stance: "allin" },
    "Opener": { items: [{ stats: {}, effect: "opener" }] }, "Second wind": { items: [{ stats: {}, effect: "secondwind" }] },
    "Steady hand": { items: [{ stats: {}, effect: "steady" }] }, "+10% Power": { items: [{ stats: { power: 0.1 } }] },
    "level 2": { level: 2 } };
  console.log("Resolve win rate, mean of all class × corner cells\n                  boss   swarm");
  for (const [name, patch] of Object.entries(rows)) {
    console.log(`${name.padEnd(16)} ${pct(avg("boss", patch))}   ${pct(avg("swarm", patch))}`);
  }
  process.exit(0);
}

const res = {};
let fails = 0;
let warns = 0;
console.log(`fights per cell: ${N}; TUNE ${JSON.stringify(TUNE)}\n`);
for (const kind of KINDS) {
  console.log(`== ${kind.toUpperCase()} ==   good  resolve careless   (mean fight length, Resolve)`);
  for (const cls in CLASSES) {
    for (const corner in CORNERS) {
      const row = {};
      for (const p of POL) row[p] = rate(kind, cls, corner, p);
      res[`${kind}/${cls}/${corner}`] = row;
      const ok = row.good.win > row.resolve.win && row.resolve.win > row.careless.win;
      if (!ok) fails++;
      console.log(`${(CLASSES[cls].name + " " + corner).padEnd(18)} ${pct(row.good.win)}   ${pct(row.resolve.win)}   ${pct(row.careless.win)}` +
        `      ${row.resolve.t.toFixed(0)}s ${ok ? "" : " ✗ order"}`);
    }
  }
  const all = Object.entries(res).filter(([k]) => k.startsWith(kind));
  for (const p of POL) {
    const v = all.map(([, r]) => r[p].win);
    console.log(`  ${p.padEnd(8)} mean ${pct(v.reduce((a, b) => a + b) / v.length)}  min ${pct(Math.min(...v))}  max ${pct(Math.max(...v))}`);
  }
  console.log();
}

if (KINDS.length === 2) {
  console.log("== SWARM minus BOSS (Resolve: must be ±5; good: warns past ±10; careless: shown) ==");
  for (const cls in CLASSES) {
    for (const corner in CORNERS) {
      const d = ["resolve", "good", "careless"].map((p) => res[`swarm/${cls}/${corner}`][p].win - res[`boss/${cls}/${corner}`][p].win);
      // Resolve within ±5 (the plan's check). With good play the gap is a warning: a player
      // who plays the choices well should not get more from one kind (rule check: no turn
      // shape pays more), but today the Boss's choice adds more than the Swarm's.
      const bad = Math.abs(d[0]) > 0.05;
      const warn = Math.abs(d[1]) > 0.1;
      if (bad) fails++;
      if (warn) warns++;
      console.log(`${(CLASSES[cls].name + " " + corner).padEnd(18)} ${d.map((v) => (v >= 0 ? "+" : "") + (100 * v).toFixed(1)).join("  ")}${bad ? "  ✗" : warn ? "  ⚠ good" : ""}`);
    }
  }
}
console.log((fails ? `\n${fails} check(s) failed` : "\nall checks hold") + (warns ? ` (${warns} good-play warning(s))` : ""));
process.exit(fails ? 1 : 0);
