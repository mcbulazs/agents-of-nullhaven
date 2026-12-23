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

// the pictures: every node has one, and they are there
check((await page.evaluate(async () => (await import(document.querySelector('script[src$="/town.js"]').src.replace("town.js", "nodeart.js"))).bare())).length === 0, "every node has a picture");
check(await page.evaluate(() => [...document.querySelectorAll("#tree g.node")].every((g) => g.querySelector("use, image") || /^Empty socket$/.test(g.querySelector("text")?.textContent))), "and it's drawn (an empty relic socket has none)");

// the search: a list over all buildings that leads to a node
await page.keyboard.press("/"); check(await page.evaluate(() => document.activeElement.id === "find"), "/ goes to the search");
const rows = page.locator("#results button"), at = () => page.evaluate(() => [window.trees.at, window.trees.tab]);
await page.fill("#find", "weak spot"); await page.waitForTimeout(100);
check((await page.locator("#tabs .hits").count()) >= 4 && (await rows.count()) === parseInt(await page.textContent("#found")), "the search finds weak spots in several buildings and lists them all"); await page.screenshot({ path: `${out}/trees-find.png` });
await page.fill("#find", "keystone tower"); check((await rows.count()) === 5, "words are searched one by one: the tower's five keystones");
await page.fill("#find", "great bell"); await page.keyboard.press("Enter"); await page.waitForTimeout(100);
check(String(await at()) === "tBell,tower" && /The great bell/.test(await page.textContent("#tip")), "Enter goes to the node in its own tree and says what it does");
const seen = await page.evaluate(() => { const g = document.querySelector('#tree g[data-id="tBell"] .hit').getBoundingClientRect(), t = document.getElementById("tree").getBoundingClientRect(), l = document.getElementById("results").getBoundingClientRect(); return g.left > l.right && g.right < t.right && g.top > t.top && g.bottom < t.bottom; });
check(seen, "the node is in sight, beside the list"); await page.screenshot({ path: `${out}/trees-go.png` });
await page.fill("#find", "echo"); await page.keyboard.press("Enter"); const first = await at(); await page.keyboard.press("ArrowDown"); check(String(await at()) !== String(first), "the arrows walk through the list");
await page.fill("#find", "zzz <b>("); check(/Nothing found/.test(await page.textContent("#found")) && !(await page.isVisible("#results")), "nothing found says so");
await page.fill("#find", "bell"); await page.keyboard.press("Escape"); check((await page.inputValue("#find")) === "" && (await page.isVisible("#upgrades")), "Escape clears the search and leaves the window open");
check(await page.evaluate(() => window.trees.add.length) === n0, "searching plans nothing");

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
  await p.fill("#find", "barrier"); await p.waitForTimeout(100); await p.screenshot({ path: `${out}/trees-${tag}-find.png` });
  await p.locator("#results button").nth(1).click(); await p.waitForTimeout(150); await p.screenshot({ path: `${out}/trees-${tag}-go.png` });
  check(await p.evaluate(() => { const t = document.getElementById("tip").getBoundingClientRect(); return !!window.trees.at && window.trees.hover === window.trees.at && t.width > 0 && t.left >= 0 && t.right <= innerWidth; }), `${tag}: a click in the list goes to the node and its words fit the window`);
  check(await p.evaluate(() => document.documentElement.scrollWidth - innerWidth) <= 1, `${tag}: fits the window`); await c.close();
}
await browser.close();
if (errors.length) { console.error(errors.join("\n")); process.exit(1); }
console.log("page fine");
