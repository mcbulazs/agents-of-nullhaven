// Career check (docs/plans/phase-a.md A6.2): heroes play card after card on Resolve, level up
// and keep loot the way the game does, with the difficulty curve from static/rules.json. Prints
// win rates by level band for every class × personality corner and checks the targets:
//   on Resolve: levels 1–2 at least 80%, levels 5–14 within 55–85%, and within each class the
//   personality corners no more than 12 points apart.
//   docker compose run --rm fightcheck            (N careers per cell, default 200)
import { readFileSync } from "node:fs";
import { CLASSES, CORNERS, POLICIES, simulate, mulberry32 } from "./static/engine.js";
import { itemChoices, equip } from "./static/items.js";

const rules = JSON.parse(readFileSync(new URL("./static/rules.json", import.meta.url)));
// START=… PER=… try other curves without editing rules.json; POLICIES=resolve to skip good play
if (process.env.START) rules.difficulty.start = Number(process.env.START);
if (process.env.PER) rules.difficulty.per = Number(process.env.PER);
const N = Number(process.env.N || 200);
const CARDS = Number(process.env.CARDS || 80);

export function levelOf(xp) {
  let level = 1;
  let need = rules.levels.first;
  while (xp >= need) {
    xp -= need;
    level++;
    need = rules.levels.first + rules.levels.step * (level - 1);
  }
  return level;
}
const difficulty = (cls, level) => rules.difficulty.start * (1 + rules.difficulty.per * rules.difficulty.cls[cls] * (level - 1));

const BANDS = [[1, 2], [3, 4], [5, 8], [9, 14], [15, 99]];
const band = (l) => BANDS.findIndex(([a, b]) => l >= a && l <= b);

function career(cls, corner, seed0, policy) {
  const r = mulberry32(seed0);
  const hero = { cls, stance: "steady", ...CORNERS[corner], level: 1, items: [] };
  let xp = 0;
  const out = BANDS.map(() => ({ win: 0, n: 0 }));
  for (let i = 0; i < CARDS; i++) {
    const kind = i % 2 ? "swarm" : "boss";
    const seed = Math.floor(r() * 2 ** 32);
    const res = simulate({ seed, kind, hero: { ...hero }, difficulty: difficulty(cls, hero.level) }, POLICIES[policy]);
    const b = out[band(hero.level)];
    b.n++;
    b.win += res.win;
    xp += res.win ? rules.xp.win : rules.xp.loss;
    hero.level = levelOf(xp);
    if (res.win) {
      // a so-so player: takes a random one of the three
      const choices = itemChoices(seed ^ 0x9e3779b9, cls, hero.level);
      hero.items = equip(hero.items, choices[Math.floor(r() * 3)]);
    }
  }
  return { out, level: hero.level };
}

let ok = true;
const pct = (w, n) => (n ? ((100 * w) / n).toFixed(0) + "%" : "-").padStart(5);
for (const policy of (process.env.POLICIES || "resolve,good").split(",")) {
  console.log(`\n${policy}: win rate by level band, ${N} careers of ${CARDS} cards per cell`);
  console.log("cell".padEnd(18) + BANDS.map(([a, b]) => `L${a}-${b > 50 ? "" : b}`.padStart(7)).join("") + "  final level");
  const total = BANDS.map(() => ({ win: 0, n: 0 }));
  for (const cls in CLASSES) {
    const rows = [];
    for (const corner in CORNERS) {
      const sum = BANDS.map(() => ({ win: 0, n: 0 }));
      let lv = 0;
      for (let k = 0; k < N; k++) {
        const c = career(cls, corner, 1_000_003 + k * 104729, policy);
        c.out.forEach((b, i) => { sum[i].win += b.win; sum[i].n += b.n; total[i].win += b.win; total[i].n += b.n; });
        lv += c.level;
      }
      rows.push(sum);
      console.log(`${cls}/${corner}`.padEnd(18) + sum.map((b) => pct(b.win, b.n).padStart(7)).join("") + `  ${(lv / N).toFixed(1)}`);
      if (policy === "resolve") {
        const early = sum[0].win / sum[0].n;
        if (early < 0.8) { ok = false; console.log(`  FAIL early ${pct(sum[0].win, sum[0].n)} < 80%`); }
        for (const i of [2, 3]) {
          if (sum[i].n < 20) continue;
          const v = sum[i].win / sum[i].n;
          if (v < 0.55 || v > 0.85) { ok = false; console.log(`  FAIL band ${i} ${pct(sum[i].win, sum[i].n)} outside 55–85%`); }
        }
      }
    }
    // Personality comes from the work, so within a class no corner may pull far ahead (rule 7).
    if (policy === "resolve") {
      for (const i of [0, 1, 2, 3]) {
        const vs = rows.filter((r) => r[i].n >= 20).map((r) => r[i].win / r[i].n);
        if (vs.length > 1 && Math.max(...vs) - Math.min(...vs) > 0.12) {
          ok = false;
          console.log(`  FAIL ${cls} band ${i}: corners ${pct(Math.min(...vs) * 100, 100)}–${pct(Math.max(...vs) * 100, 100)} differ by more than 12 points`);
        }
      }
    }
  }
  console.log("all".padEnd(18) + total.map((b) => pct(b.win, b.n).padStart(7)).join(""));
}
console.log(ok ? "\nok" : "\nFAILED");
process.exit(ok ? 0 : 1);
