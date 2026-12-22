import { readFileSync, existsSync } from "node:fs"; import assert from "node:assert";
const { lookFor, compose, CLASSES } = await import("data:text/javascript;base64," + readFileSync("gen/look.js").toString("base64"));
const seen = new Set(), used = new Set(), count = {}, N = 20000; let missing = new Set();
for (let i = 0; i < N; i++) { const l = lookFor("Maren Ashborn " + i); seen.add(JSON.stringify(l)); count[l.klass] = (count[l.klass] || 0) + 1; for (const p of l.parts) used.add(p); }
for (const k of CLASSES) for (let i = 0; i < N / 4; i++) for (const n of ["Tobin", "Maren", "Quill"]) for (const p of lookFor(`${n} x${i}`, k).parts) used.add(p);
assert.deepEqual(lookFor("Tobin Ironhand"), lookFor("Tobin Ironhand")); for (const k of CLASSES) assert(count[k] > N * .3, k + " is too rare");
for (const p of used) if (!existsSync(`gen/parts/${p}.png`)) missing.add(p);
const all = Object.entries(JSON.parse(readFileSync("parts.json"))).flatMap(([c, d]) => Object.entries(d).flatMap(([k, l]) => l.map((n) => `${c}.${k}-${n}`)));
console.log("different looks in", N, ":", seen.size, "| classes", count, "| never used:", all.filter((p) => !used.has(p)).join(" ") || "none", "| without picture:", [...missing].join(" ") || "none");
