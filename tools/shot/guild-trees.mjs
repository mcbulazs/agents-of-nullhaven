// Smoke test of the trees over the town (rings, growth, looking around), against a quiet demo:
//   docker compose run --rm -d --name aon-prog -p 8100:8096 test go run ./tools/guilddemo -addr 0.0.0.0:8096 -every 0
//   docker compose run --rm --no-deps shot node guild-trees.mjs http://192.168.0.20:8100 /src/.cache
// It starts the demo's guild over, so run it alone on that demo.
import { chromium } from "playwright";
const [base = "http://localhost:8100", out = "/tmp"] = process.argv.slice(2);
const browser = await chromium.launch(), errors = [];
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) errors.push(what); };
const ctx = await browser.newContext({ viewport: { width: 1600, height: 900 } }), page = await ctx.newPage();
const watch = (p, tag) => { p.on("pageerror", (e) => errors.push(`${tag}: ${e}`)); p.on("console", (m) => m.type() === "error" && !/status of 400/.test(m.text()) && errors.push(`${tag}: ${m.text()}`)); };
watch(page, "d");
await page.goto(base + "/demo");
const post = (path, body = {}) => page.evaluate(([p, b]) => fetch(p, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(b) }).then((r) => r.status), [path, body]);
const state = (p = page) => p.evaluate(() => fetch("/guild/state").then((r) => r.json()));
const open = async (p = page) => { await p.goto("about:blank"); await p.goto(base + "/guild/town#upgrades"); await p.waitForSelector('#town[data-ready="1"]', { timeout: 20000 }); await p.waitForSelector("#upgrades:not([hidden])"); };
const tab = (name, p = page) => p.click(`#tabs button:has-text("${name}")`);
const tip = async (id, p = page) => { await p.hover(`#tree g[data-id="${id}"] .hit`); return p.textContent("#tip"); };

await page.goto(base + "/guild/town"); // the guild page would load itself again after a reset
await post("/guild/debug/reset");
await post("/guild/debug/levels");
await open(); await page.screenshot({ path: `${out}/trees-hall.png` });
await tab("Weapon hall"); await page.waitForTimeout(150);
check(/level 3/.test(await page.textContent("#glevel")), "the Weapon hall has grown to level 3");
check(/Opens at level 8/.test(await page.textContent("#tree")) && !/Opens at level 3\b/.test(await page.textContent("#tree")), "its second ring is open, the third shut");
await page.screenshot({ path: `${out}/trees-rings.png` });
check(/a point|points on the way|points\./.test(await tip("w2")), "an open node can be planned");
await page.click("#tall"); await page.waitForTimeout(100); await page.screenshot({ path: `${out}/trees-whole.png` });
check(/reaches level 15/.test(await tip("wDance")), "a shut keystone says when it opens");
const n0 = await page.evaluate(() => window.trees.add.length); await page.click('#tree g[data-id="wDance"] .hit');
check(await page.evaluate(() => window.trees.add.length) === n0, "and can't be planned");

// dragging looks around and plans nothing; the wheel zooms
const box = await (await page.$("#tree")).boundingBox(), vb = () => page.getAttribute("#tree", "viewBox"), v0 = await vb();
await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2); await page.mouse.down(); await page.mouse.move(box.x + box.width / 2 + 160, box.y + box.height / 2 + 60, { steps: 6 }); await page.mouse.up();
check((await vb()) !== v0 && (await page.evaluate(() => window.trees.add.length)) === n0, "a drag looks around and plans nothing");
const v1 = await vb(); await page.mouse.wheel(0, -400); await page.waitForTimeout(50); check(Number((await vb()).split(" ")[2]) < Number(v1.split(" ")[2]), "the wheel goes closer");

await page.fill("#find", "weak spot"); await page.waitForTimeout(100);
check((await page.locator("#tabs .hits").count()) >= 4 && /nodes/.test(await page.textContent("#found")), "the search finds weak spots in several buildings"); await page.screenshot({ path: `${out}/trees-find.png` }); await page.fill("#find", "");

// a build is planned, saved and kept
await post("/guild/debug/levels"); await post("/guild/debug/levels"); await open(); await tab("Weapon hall"); await page.waitForTimeout(100);
await page.click('#tree g[data-id="wRed"] .hit'); await page.waitForTimeout(100); await page.screenshot({ path: `${out}/trees-plan.png` });
await page.click("#save"); await page.waitForFunction(() => /Saved/.test(document.getElementById("note").textContent), null, { timeout: 5000 });
const v = await state(); check(v.state.taken.includes("wRed") && v.state.taken.includes("u_weapons"), "Red rhythm and the way to it are saved");
await page.screenshot({ path: `${out}/trees-saved.png` });
check((await post("/guild/trees", { taken: [...v.state.taken, "nope"] })) === 400, "a made-up node is refused");

for (const [tag, width, height] of [["s", 1280, 720], ["m", 390, 844]]) {
  const c = await browser.newContext({ viewport: { width, height }, isMobile: tag === "m", hasTouch: tag === "m", deviceScaleFactor: tag === "m" ? 2 : 1 }); await c.addCookies(await ctx.cookies());
  const p = await c.newPage(); watch(p, tag); await open(p); await tab("Weapon hall", p); await p.waitForTimeout(150);
  await p.screenshot({ path: `${out}/trees-${tag}.png` });
  check(await p.evaluate(() => document.documentElement.scrollWidth - innerWidth) <= 1, `${tag}: fits the window`); await c.close();
}
await browser.close();
if (errors.length) { console.error(errors.join("\n")); process.exit(1); }
console.log("page fine");
