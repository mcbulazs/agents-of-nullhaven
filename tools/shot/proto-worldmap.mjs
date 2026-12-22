// Smoke test for the endless map test (proto/battle/worldmap.html): plays it, saves screenshots.
//   docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -v DIR:/out -w /src/tools/shot \
//     mcr.microsoft.com/playwright:v1.65.0-noble node proto-worldmap.mjs
import { chromium } from "playwright";
const b = await chromium.launch(); const errors = [];
const watch = (p) => { p.on("pageerror", (e) => errors.push(String(e))); p.on("console", (m) => m.type() === "error" && errors.push(m.text())); p.on("response", (r) => r.status() >= 400 && errors.push(`${r.status()} ${r.url()}`)); };
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) errors.push(what); };
const idle = (p) => p.waitForFunction(() => !atlas.walking, null, { timeout: 60000 }).then(() => p.waitForTimeout(1900));
const held = (p) => p.evaluate(() => atlas.realm.held.size);
const p = await b.newPage({ viewport: { width: 1360, height: 850 } }); watch(p);
await p.goto("http://localhost:8089/worldmap.html#4242"); await p.waitForTimeout(1800);
await p.screenshot({ path: "/out/w1-start.png" });
const at = (sel) => p.evaluate((s) => { const r = atlas.realm; const n = [...r.seen.keys()].find(s === "open" ? (x) => r.open(x) : (x) => 0); return [atlas.sx(n.x), atlas.sy(n.y)]; }, sel);
await p.mouse.click(...(await at("open"))); await p.waitForTimeout(500);
check((await held(p)) === 2, "a click takes a place");
// send them to the nearest watchtower still in the fog
await p.evaluate(() => { const t = [...atlas.world.nodes.values()].filter((n) => n.type === "watchtower").sort((a, c) => Math.hypot(a.x, a.y) - Math.hypot(c.x, c.y))[0]; window.t = t; atlas.click(t); });
await idle(p);
check(await p.evaluate(() => atlas.realm.held.has(t)), "they reach a watchtower through the fog");
await p.evaluate(() => { atlas.cam.x = t.x; atlas.cam.y = t.y; atlas.cam.z = 0.8; atlas.redraw(); }); await p.waitForTimeout(800);
await p.screenshot({ path: "/out/w2-tower.png" });
const before = await held(p);
for (let k = 0; k < 5; k++) { await p.click("#day"); await idle(p); }
check((await held(p)) === before + 40, "five days take 40 places");
await p.evaluate(() => { atlas.cam.x = atlas.cam.y = 0; atlas.cam.z = 0.45; atlas.redraw(); }); await p.waitForTimeout(1500);
await p.screenshot({ path: "/out/w3-week.png" });
await p.check("#lift"); await p.check("#chunks"); await p.waitForTimeout(3000);
await p.screenshot({ path: "/out/w4-lifted.png" });
const ms = await p.evaluate(async () => { const f = () => new Promise(requestAnimationFrame); await f(); const t = performance.now(); for (let k = 0; k < 30; k++) { atlas.cam.x += 5; atlas.redraw(); await f(); } return (performance.now() - t) / 30; });
console.log("ms a frame while dragging, lifted:", ms.toFixed(0));
await p.mouse.move(700, 700); const x = await p.evaluate(() => atlas.cam.x); await p.mouse.down(); await p.mouse.move(600, 700, { steps: 5 }); await p.mouse.up();
check((await p.evaluate(() => atlas.cam.x)) > x + 100, "dragging moves the map");
const m = await b.newPage({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true, deviceScaleFactor: 2 }); watch(m);
await m.goto("http://localhost:8089/worldmap.html#77"); await m.waitForTimeout(1500);
await m.click("#day"); await idle(m); await m.screenshot({ path: "/out/w5-phone.png" });
await b.close();
if (errors.length) { console.log("ERRORS", errors); process.exit(1); }
