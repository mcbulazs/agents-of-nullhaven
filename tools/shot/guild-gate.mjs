// The Shut Gate from the map to the relic (docs/plans/stronghold-1.md); fails on any page error. Against tools/guilddemo:
//   docker compose run --rm -d --name guilddemo -p 8096:8096 test go run ./tools/guilddemo -addr 0.0.0.0:8096 -every 0 -gate 25
//   docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -w /src/tools/shot \
//     mcr.microsoft.com/playwright:v1.65.0-noble node guild-gate.mjs http://localhost:8096 [outdir]
import { chromium } from "playwright";

const [base = "http://localhost:8096", out = "/tmp"] = process.argv.slice(2);
// a guild made for the gate: weak spots and wounds (gatecheck.mjs)
const BUILD = process.env.BUILD ? JSON.parse(process.env.BUILD) : null;
const browser = await chromium.launch(), errors = [], need = (ok, text) => { if (!ok) errors.push(text); };
const ctx = await browser.newContext({ viewport: { width: 1600, height: 900 } });
await ctx.addCookies([{ name: "aon_s", value: "ls_demo_login_for_the_smoke_test", url: base }]);
const page = await ctx.newPage();
page.setDefaultTimeout(6000);
page.on("pageerror", (e) => errors.push(String(e)));
page.on("console", (m) => m.type() === "error" && !/400|429/.test(m.text()) && errors.push(m.text()));
page.on("response", (r) => r.status() >= 400 && r.status() !== 400 && r.status() !== 429 && errors.push(`${r.status()} ${r.url()}`));
const shot = (name) => page.screenshot({ path: `${out}/gate-${name}.png` });
const post = (path, body) => page.evaluate(async ([p, b]) => { const r = await fetch(p, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(b) }); return { code: r.status, body: await r.json() }; }, [path, body]);
const state = async () => { // turns this fast can meet the page's rate limit
  for (let i = 0; i < 20; i++) {
    const r = await page.evaluate(async () => { const r = await fetch("/guild/state"); return { code: r.status, body: await r.json() }; });
    if (r.code === 200) return r.body;
    if (r.code !== 429) throw new Error("state " + r.code + " " + JSON.stringify(r.body));
    console.log("rate limited"); await page.waitForTimeout(500);
  }
  throw new Error("still rate limited");
};
const act = (k, ok = true) => post("/guild/debug/event", { session: 1, k, ok });
/** Plays turns until the place is decided; slow leaves the lane time to show it. */
async function place(slow, turn = ["prompt", "look", "strike", "strike", "look", "strike", "end"]) {
  for (let i = 0; i < 12; i++) for (const k of turn) {
    const n = await act(k); if (n.code !== 200) throw new Error("event " + n.code);
    if (slow) await page.waitForTimeout(slow);
    if (n.body.decided) return n.body.decided;
  }
  throw new Error("never decided");
}
await page.goto(base + "/guild#map");
await page.waitForFunction(() => window.guildmap?.world && window.lane, null, { timeout: 15000 });
await page.waitForTimeout(1500);
let v = await state(); const gate = Object.keys(v.gates)[0];
for (const o of ["safe", "risky", "even"]) { await page.click(`[data-order="${o}"]`); await page.waitForTimeout(500); need((await state()).state.order === o, `the order ${o} wasn't kept`); }
await page.evaluate((id) => { const m = window.guildmap, n = m.world.nodes.get(id); m.cam.x = n.x; m.cam.y = n.y; m.zoomTo(0.8); }, gate);
await page.waitForTimeout(1500);
const spot = await page.evaluate((id) => { const m = window.guildmap, n = m.world.nodes.get(id), c = document.getElementById("map").getBoundingClientRect(); return [c.left + m.sx(n.x), c.top + m.sy(n.y)]; }, gate);
await page.mouse.move(...spot); await page.waitForTimeout(400); await shot("map");
await page.mouse.click(...spot); await page.waitForTimeout(400); await shot("card");
need((await state()).state.place.id !== gate, "a click alone started the gate");
await page.click("#card button"); await page.waitForTimeout(600);
v = await state(); need(v.state.place.id === gate && v.state.place.pushes === 10, "the guild didn't go to the gate");
await page.goto(base + "/guild"); await page.waitForFunction(() => window.lane?.cur.pushes === 10); await page.waitForTimeout(1500); await shot("before");
for (const k of ["prompt", "strike"]) await act(k);
await page.waitForTimeout(1900); await shot("shell");
await place(0);
const lost = (await state()).state.recent.at(-1); need(!lost.won && lost.why, "an ordinary guild should lose and say why: " + JSON.stringify(lost)); console.log("lost:", lost.why);
await page.goto(base + "/guild#hall"); await page.waitForTimeout(1500); await shot("chronicle");
await page.goto("about:blank"); await page.goto(base + "/guild#map"); await page.waitForFunction(() => window.guildmap?.world); await page.waitForTimeout(800);
need((await post("/guild/target", { id: gate })).code === 400, "the gate can be tried again at once");
await page.evaluate((id) => { const m = window.guildmap, n = m.world.nodes.get(id); m.cam.x = n.x; m.cam.y = n.y; m.zoomTo(0.8); }, gate);
await page.waitForTimeout(1200); await page.mouse.click(...spot); await page.waitForTimeout(300); await shot("barred");
{ // the same on a phone
  const phone = await browser.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true }), p = await phone.newPage();
  await phone.addCookies([{ name: "aon_s", value: "ls_demo_login_for_the_smoke_test", url: base }]); p.setDefaultTimeout(6000); p.on("pageerror", (e) => errors.push("phone: " + e));
  await p.goto(base + "/guild#map"); await p.waitForFunction(() => window.guildmap?.world); await p.waitForTimeout(1200);
  const at = await p.evaluate((id) => { const m = window.guildmap, n = m.world.nodes.get(id); m.cam.x = n.x; m.cam.y = n.y; m.zoomTo(0.8); const c = document.getElementById("map").getBoundingClientRect(); return [c.left + m.sx(n.x), c.top + m.sy(n.y)]; }, gate);
  await p.waitForTimeout(800); await p.touchscreen.tap(...at); await p.waitForTimeout(400); await p.screenshot({ path: `${out}/gate-phone.png` });
  need(await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth), "phone: wider than its window");
  const box = await p.evaluate(() => { const r = document.getElementById("card").getBoundingClientRect(); return !document.getElementById("card").hidden && r.top >= 0 && r.bottom <= innerHeight && r.left >= 0 && r.right <= innerWidth; });
  need(box, "phone: the card isn't whole"); await phone.close();
}
if (BUILD) {
  const saved = await post("/guild/trees", { taken: BUILD }); need(saved.code === 200, "the build wasn't saved: " + JSON.stringify(saved.body).slice(0, 200));
  let won = null;
  for (let go = 0; go < 6 && !won; go++) {
    for (let i = 0; i < 40; i++) { if (!(await state()).gates[gate].wins) break; await place(0); }
    const t = await post("/guild/target", { id: gate }); if (t.code !== 200) throw new Error(JSON.stringify(t.body));
    while ((await state()).state.place.id !== gate) await place(0);
    const d = await place(0); console.log(d.name, d.won ? "won" : "lost: " + d.why); if (d.won) won = d;
  }
  need(won?.relic === "The Red Hinge", "the gate was never won, or gave no relic");
  await page.goto(base + "/guild/town#upgrades"); await page.waitForTimeout(2500);
  await page.click("#tabs button:nth-child(3)"); await page.waitForTimeout(500); for (let i = 0; i < 2; i++) await page.click("#tout"); await page.waitForTimeout(200); await page.hover('#tree g[data-id="wHinge"] .hit'); await page.waitForTimeout(300); await shot("relic");
}
await browser.close();
if (errors.length) { console.error(errors.join("\n")); process.exit(1); }
console.log("ok");
