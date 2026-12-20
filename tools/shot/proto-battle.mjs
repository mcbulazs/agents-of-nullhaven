// Smoke test for the battle prototype (proto/battle): plays a Boss and a Swarm card in a
// headless browser, opens the art gallery, saves screenshots and fails on any page error.
//   docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -w /src/tools/shot \
//     mcr.microsoft.com/playwright:v1.65.0-noble node proto-battle.mjs [url] [outdir]
import { chromium } from "playwright";

const url = process.argv[2] || "http://localhost:8089/";
const out = process.argv[3] || "/tmp";
const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1040, height: 900 } });
const errors = [];
page.on("pageerror", (e) => errors.push(String(e)));
page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
await page.goto(url);
await page.screenshot({ path: `${out}/1-setup.png` });
await page.click("text=Start a run");
await page.screenshot({ path: `${out}/2-cards.png` });

// Boss: wait for a wind-up, fire into it, then resolve the rest
await page.click(".card >> text=Boss");
await page.waitForFunction(() => document.querySelector("#move").classList.contains("ready"), null, { timeout: 30000 });
await page.waitForTimeout(6000);
await page.screenshot({ path: `${out}/3-boss.png` });
await page.keyboard.press("Space");
await page.waitForTimeout(400);
await page.screenshot({ path: `${out}/4-boss-fired.png` });
await page.click("#resolve");
await page.waitForSelector("#after:not(.hidden)", { timeout: 30000 });
await page.screenshot({ path: `${out}/5-after-boss.png` });
const won = (await page.textContent("#aftertitle")) === "Victory";
if (won) await page.click("#loot .card >> nth=2");
else await page.click("#next");

// Swarm: watch until the pack, then resolve
await page.click(".card >> text=Swarm");
await page.waitForTimeout(24000);
await page.screenshot({ path: `${out}/6-swarm.png` });
await page.click("#resolve");
await page.waitForSelector("#after:not(.hidden)", { timeout: 30000 });
await page.screenshot({ path: `${out}/7-after-swarm.png` });
console.log("boss won:", won, "| swarm:", await page.textContent("#aftertitle"));
console.log("gear:", await page.textContent("#gearlist"));

// the art style test gallery
await page.goto(new URL("gallery.html", url).href);
await page.waitForTimeout(1500);
await page.screenshot({ path: `${out}/8-gallery.png`, fullPage: true });
await browser.close();
if (errors.length) {
  console.error("page errors:\n" + errors.join("\n"));
  process.exit(1);
}
console.log("no page errors");
