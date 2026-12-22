// Smoke test for the trees test (proto/battle/trees.html): takes nodes, opens a house, plays, saves screenshots.
//   docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -v DIR:/out -w /src/tools/shot \
//     mcr.microsoft.com/playwright:v1.65.0-noble node proto-trees.mjs
import { chromium } from "playwright";
const b = await chromium.launch(); const errors = [];
const watch = (p) => { p.on("pageerror", (e) => errors.push(String(e))); p.on("console", (m) => m.type() === "error" && errors.push(m.text())); p.on("response", (r) => r.status() >= 400 && errors.push(`${r.status()} ${r.url()}`)); };
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) errors.push(what); };
const p = await b.newPage({ viewport: { width: 1280, height: 860 } }); watch(p);
await p.goto("http://localhost:8089/trees.html"); await p.waitForTimeout(600);
const node = (id) => p.locator(`#tree g[data-id="${id}"]`).click();
const st = () => p.evaluate(() => ({ taken: trees.taken.join(), add: trees.add.join(), drop: trees.drop.join() }));
// one click on a far node plans the whole way there, across trees
await p.locator(".tab", { hasText: "Smithy" }).click();
await node("sPlate");
check((await st()).add === "h1,u_smithy,s1,s2,sPlate" && (await st()).taken === "", "a click plans the whole chain, nothing taken yet");
await p.locator(`#tree g[data-id="s5"]`).hover(); await p.waitForTimeout(150);
check(!(await p.locator("#tip").isHidden()) && (await p.locator("#tip").textContent()).includes("Round shields"), "hovering shows what a node does");
await p.screenshot({ path: "/out/t1-plan-curved.png" });
await p.uncheck("#curves"); await p.screenshot({ path: "/out/t1-plan-straight.png" }); await p.check("#curves");
await node("s1");
check((await st()).add === "h1,u_smithy", "unplanning a node drops what hangs on it");
await p.click("#undo");
check((await st()).add === "h1,u_smithy,s1,s2,sPlate", "undo brings the plan back");
await p.click("#save");
check((await st()).taken === "h1,u_smithy,s1,s2,sPlate" && (await st()).add === "", "save takes the plan");
await p.evaluate(() => { document.getElementById("budget").value = 7; document.getElementById("budget").dispatchEvent(new Event("input")); });
await node("sBulwark");
check((await st()).add === "s3,s4", "with two points left, only the first two of the way are planned");
await p.click("#cancel");
await node("s1"); check((await st()).drop === "", "a node others hang on can't be given back");
await node("sPlate"); check((await st()).drop === "sPlate", "a leaf can be planned to be given back");
await p.click("#save");
check((await st()).taken === "h1,u_smithy,s1,s2" && (await p.locator("#gold").textContent()).includes("10"), "giving back costs gold on save");
await p.click("#play"); await p.waitForSelector("#result b");
await p.screenshot({ path: "/out/t2-played.png" });
await p.locator(".tab", { hasText: "Town hall" }).click(); await p.screenshot({ path: "/out/t3-hall.png" });
await p.locator(".tab", { hasText: "Weapon hall" }).click(); await node("wBerserk"); await p.screenshot({ path: "/out/t5-weapons-plan.png" });
const m = await b.newPage({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true, deviceScaleFactor: 2 }); watch(m);
await m.goto("http://localhost:8089/trees.html"); await m.waitForTimeout(600);
check((await m.evaluate(() => document.documentElement.scrollWidth)) <= 390, "no sideways scroll on a phone");
await m.screenshot({ path: "/out/t4-phone.png" });
await b.close();
if (errors.length) { console.log("ERRORS", errors); process.exit(1); }
