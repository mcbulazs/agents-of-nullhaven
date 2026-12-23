// Smoke test of the town page (the map, picking plots, the trees over it), against a quiet demo:
//   docker compose run --rm -d --name aon-town -p 8099:8096 test go run ./tools/guilddemo -addr 0.0.0.0:8096 -every 0
//   (then as guild.mjs) node guild-town.mjs http://localhost:8099 [outdir]
// It starts the demo's guild over, so run it alone on that demo.
import { chromium } from "playwright";

const [base = "http://localhost:8099", out = "/tmp"] = process.argv.slice(2);
const browser = await chromium.launch(), errors = [];
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) errors.push(what); };
const ctx = await browser.newContext({ viewport: { width: 1600, height: 900 } }), page = await ctx.newPage();
const watch = (p, tag) => { p.on("pageerror", (e) => errors.push(`${tag}: ${e}`)); p.on("console", (m) => m.type() === "error" && !/status of 400/.test(m.text()) && errors.push(`${tag}: ${m.text()}`)); };
watch(page, "d");
await page.goto(base + "/demo");
const post = (path, body = {}) => page.evaluate(([p, b]) => fetch(p, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(b) }).then((r) => r.status), [path, body]);
const state = () => page.evaluate(() => fetch("/guild/state").then((r) => r.json()).then((v) => v.state));
const town = async (p = page) => { await p.goto(base + "/guild/town"); await p.waitForSelector('#town[data-ready="1"]', { timeout: 20000 }); };
const saved = async (want) => { for (let i = 0; i < 40; i++) { const t = (await state()).town || {}; if (want(t)) return true; await page.waitForTimeout(100); } return false; };
const text = (sel, p = page) => p.textContent(sel);

await post("/guild/debug/reset");
let t0 = Date.now(); await town(); console.log("a new guild's town shows after", Date.now() - t0, "ms");
await page.screenshot({ path: `${out}/town-new.png` });
check(/2 free plots/.test(await text("#say")) && (await page.locator("#list button").count()) === 16, "a new guild: two free plots, sixteen buildings");
await page.click('#list [data-kind="smithy"]');
check(await page.isVisible("#upgrades"), "a closed building leads to the Town hall's tree");
await page.keyboard.press("Escape");
check(!(await page.isVisible("#upgrades")), "Escape goes back to the town");

for (let i = 0; i < 2; i++) await post("/guild/debug/levels");
await town();
check(/10 points to spend/.test(await text("#spend")), "level 11: ten points to spend");
await page.click("#spend");
const node = async (id) => { await page.click(`#tree g[data-id="${id}"] .hit`); };
await node("u_smithy"); await page.keyboard.press("Escape");
check(/plan not saved/.test(await text("#spend")), "an unsaved plan is kept and shown");
await page.click("#spend"); await page.click("#save");
await page.waitForFunction(() => /Smithy needs a plot/.test(document.getElementById("note").textContent), null, { timeout: 5000 });
await page.screenshot({ path: `${out}/town-trees.png` });
await page.click("#shut");
check(/Pick its plot/.test(await text('#list [data-kind="smithy"]')), "the opened Smithy asks for a plot");
await page.click('#list [data-kind="smithy"]'); await page.waitForSelector("#marks button");
await page.waitForTimeout(200); await page.screenshot({ path: `${out}/town-place.png` });
const inView = async () => { for (const b of await page.locator("#marks button").all()) { const r = await b.boundingBox(); if (r && await page.evaluate(([x, y]) => document.elementFromPoint(x, y)?.closest("#marks") != null, [r.x + r.width / 2, r.y + r.height / 2])) return [b, r]; } };
await (await inView())[0].click();
check(await saved((t) => t.smithy), "the Smithy stands on the picked plot");
check(/Smithy/.test(await text("#card")), "its card opens");
check(await page.evaluate(() => document.getElementById("card").getBoundingClientRect().left >= document.getElementById("list").getBoundingClientRect().right), "the card leaves the list free");
await page.click('#card >> text="Turn"'); check(await saved((t) => t.smithy.turned), "it turns");
await page.waitForTimeout(400); await page.screenshot({ path: `${out}/town-card.png` });
await page.click('#card >> text="Upgrades"');
check(/Smithy/.test(await text("#tabs .on")), "its card opens its own tree");
await page.keyboard.press("Escape");
const first = (await state()).town.smithy.plot;
await page.click("#in"); // the clicks below are measured from close by
await page.click('#list [data-kind="smithy"]'); await page.click('#card >> text="Move"'); await page.waitForSelector("#marks button"); await page.waitForTimeout(200);
// this time by clicking the plot itself, beside its sign
const r = (await inView())[1]; await page.mouse.click(r.x + r.width + 10, r.y + r.height / 2);
check(await saved((t) => t.smithy.plot !== first), "a click on a plot moves it there");
await page.keyboard.press("Escape"); await page.waitForTimeout(400); await page.mouse.click(r.x + r.width / 2, r.y + r.height / 2);
check((await page.isVisible("#card")) && /Smithy/.test(await text("#card")), "a click on the building picks it");
await page.click('#list [data-kind="tavern"]'); await page.waitForSelector("#marks button"); await page.waitForTimeout(200); await (await inView())[0].click();
check(await saved((t) => t.tavern) && /no use yet/.test(await text("#card")), "a building without a use yet can stand too");
await page.click('#card >> text="Take down"'); check(await saved((t) => !t.tavern), "and be taken down");
await page.click('#list [data-kind="hall"]'); check((await page.locator("#card button").allTextContents()).join() === "Upgrades,Turn,Close", "the Town hall stays where it is");
await page.keyboard.press("Escape");

// a full town at level 31
for (let i = 0; i < 4; i++) await post("/guild/debug/levels");
await page.evaluate(async () => {
  const send = (p, b) => fetch(p, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(b) });
  await send("/guild/trees", { taken: ["h1", "h2", "h3", "h4", "h5", "u_smithy", "u_weapons", "u_scouts", "u_infirmary", "u_tower"] });
  const T = await (await fetch(document.querySelector("script[src*='/town.js']").src.replace("town.js", "art/town/town.json"))).json(), used = new Set(Object.values((await (await fetch("/guild/state")).json()).state.town).map((s) => s.plot));
  for (const size of "LMS") for (const [k, n] of Object.entries(T.need)) { if (n.size !== size || k === "hall" || k === "smithy") continue; const p = T.plots.find((q) => !q.hall && !used.has(q.id) && "SML".indexOf(size) <= "SML".indexOf(q.size)); used.add(p.id); await new Promise((ok) => setTimeout(ok, 60)); await send("/guild/town", { kind: k, plot: p.id }); }
});
await town(); check(Object.keys((await state()).town).length >= 15, "all sixteen buildings stand at once");
await page.screenshot({ path: `${out}/town-full.png` });
if (await page.isEnabled("#out")) await page.click("#out"); await page.waitForTimeout(200); await page.screenshot({ path: `${out}/town-far.png` });

for (const [tag, width, height, mobile] of [["s", 1280, 720, false], ["m", 390, 844, true]]) {
  const c = await browser.newContext({ viewport: { width, height }, isMobile: mobile, hasTouch: mobile, deviceScaleFactor: mobile ? 2 : 1 }); await c.addCookies(await ctx.cookies()); const p = await c.newPage(); watch(p, tag);
  await town(p); const wide = await p.evaluate(() => Math.max(document.documentElement.scrollWidth - innerWidth, document.documentElement.scrollHeight - innerHeight)); check(wide <= 1, `${tag}: fits the window`);
  await p.screenshot({ path: `${out}/town-${tag}.png` });
  await p.click('#list [data-kind="infirmary"]'); await p.waitForTimeout(300); const b = await (await p.$("#card")).boundingBox();
  check(b.x >= 0 && b.x + b.width <= width && b.y >= 0 && b.y + b.height <= height, `${tag}: the card is whole`); await p.screenshot({ path: `${out}/town-${tag}-card.png` });
  await p.click('#card >> text="Upgrades"'); await p.waitForTimeout(200); await p.screenshot({ path: `${out}/town-${tag}-trees.png` }); await p.click("#shut"); check(!(await p.isVisible("#upgrades")), `${tag}: the trees close`); await c.close();
}
await browser.close();
if (errors.length) { console.error(errors.join("\n")); process.exit(1); }
console.log("page fine");
