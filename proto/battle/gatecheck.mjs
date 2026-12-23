// Paper test of a stronghold, "The Shut Gate" (docs/design/progression-ideas.md): do its two rules
// make a guild build differently, or does the ordinary best guild win anyway? Throwaway; nothing of
// it is in the game. It plays a patched copy of the fight, so guildfight.js itself stays the game's.
//   docker compose run --rm protocheck node gatecheck.mjs        (~3 min; -e GATE=16,30,6 for harsher rules;
//   -e GATE=0,0,0 -e TIER=1.08,1.7 plays the same gate without its rules)
// Ten pushes, both sides with twice the health. Shell: every push it stops the first damage, except
// blows on a weak spot, wounds, and one great blow, which cracks it. Mending: what heals the guild
// heals the gate twice over. Growing effects count at most four pushes; wounds and barriers clear after five.
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { CLAUDES } from "./js/guildfight.js";
import * as plain from "./js/treesearch.js";
import { NODES } from "./js/trees.js";

const [SHELL, CRACK, MEND] = (process.env.GATE || "5,15,2").split(",").map(Number); // the shell, what cracks it (both × strength^1.4), the mending
let src = readFileSync(new URL("./js/guildfight.js", import.meta.url), "utf8");
const patch = (a, b, all) => { if (!src.includes(a)) throw new Error("the fight changed, patch: " + a); src = all ? src.replaceAll(a, b) : src.replace(a, b); };
patch("export const PUSHES = 5;", `export const PUSHES = 10; const SHELL = ${SHELL}, CRACK = ${CRACK};`);
patch("(f.push - 1)", "Math.min(4, f.push - 1)", true);
patch("* f.studied", "* Math.min(4, f.studied)", true);
patch("const max = Math.max(40, T.health + (s.hp || 0));", "const max = 2 * Math.max(40, T.health + (s.hp || 0));");
patch("foe: T.foe * tier ** T.hpGrow, foeRaw: T.foe * tier ** T.hpGrow, foeMax: T.foe * tier ** T.hpGrow", "foe: 2 * T.foe * tier ** T.hpGrow, foeRaw: 2 * T.foe * tier ** T.hpGrow, foeMax: 2 * T.foe * tier ** T.hpGrow, shell: 0");
patch("const hitFoe = (n, last) => {", "const hitFoe = (n, last, through) => { if (!through) { const k = Math.min(f.shell, Math.max(0, n)); f.shell -= k; n -= k; }");
patch("hitFoe(n, last); beat(b, n);", "if (!marked && n >= CRACK * tier ** T.hpGrow) f.shell = 0; hitFoe(n, last, marked); beat(b, n);");
patch("hitFoe(f.wound);", "hitFoe(f.wound, false, true);");
patch("const got = f.hp - was;", `const got = f.hp - was; if (!rising && f.foe > 0) f.foeRaw = Math.min(f.foeMax, f.foeRaw + ${MEND} * got);`);
patch("f.open = true; f.push++;", "f.open = true; f.push++; f.shell = SHELL * tier ** T.hpGrow; if (f.push === 6) { f.wound = 0; f.barrier = 0; }");
const dir = "/tmp/gate/js/"; mkdirSync(dir, { recursive: true });
writeFileSync("/tmp/gate/package.json", '{"type":"module"}');
writeFileSync(dir + "guildfight.js", src);
for (const f of ["trees.js", "treesearch.js"]) writeFileSync(dir + f, readFileSync(new URL("./js/" + f, import.meta.url)));
const gate = await import(dir + "treesearch.js"), CG = (await import(dir + "guildfight.js")).CLAUDES;

const pc = (x) => (100 * x).toFixed(0).padStart(3) + "%", big = (b) => b.filter((id) => "nk".includes(NODES.get(id).kind)).map((id) => NODES.get(id).name).join(", ");
const shape = (b) => { const o = {}; for (const id of b) o[NODES.get(id).tree] = (o[NODES.get(id).tree] || 0) + 1; return Object.entries(o).map(([k, v]) => `${k} ${v}`).join(", "); };
let changed = 0, held = 0, runs = 0;
for (const P of [10, 25]) {
  // the gate is as strong as makes the measured days' best guild for it win two times in three
  const first = gate.career(CG.real, (p) => 0.75 + 0.02 * p, P, 30), tier = process.env.TIER ? Number(process.env.TIER.split(",")[P === 10 ? 0 : 1]) : gate.fit(first, CG.real, 0.67, 100);
  console.log(`\n== ${P} points, the gate at ×${tier.toFixed(2)} ==`);
  for (const n of Object.keys(CLAUDES)) {
    const usual = plain.career(CLAUDES[n], (p) => 0.85 + 0.027 * p, P, 30), forIt = gate.career(CG[n], () => tier, P, 30);
    const shared = forIt.filter((id) => usual.includes(id)).length / P, a = gate.rate(usual, CG[n], tier, 100).win, b = gate.rate(forIt, CG[n], tier, 100).win;
    runs++; if (shared < 0.7) changed++; if (a < 0.1) held++;
    console.log(`  ${CLAUDES[n].name.padEnd(19)} usual guild ${pc(a)}  built for it ${pc(b)}  shares ${pc(shared)} of its nodes\n      usual:  ${shape(usual)} [${big(usual)}]\n      for it: ${shape(forIt)} [${big(forIt)}]`);
  }
}
console.log(`\n${changed} of ${runs} guilds change at least three nodes in ten; the usual guild wins under 10% in ${held} of ${runs}`);
