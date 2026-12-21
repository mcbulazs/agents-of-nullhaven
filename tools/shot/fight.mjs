// Smoke test for the fight page (docs/plans/phase-a.md A6.4, A7.4): against tools/fightdemo
// started with -xp 900 -region 1, picks a class, plays a card in the top region, one in the
// region below and one against the gatekeeper, keeps the loot, picks a passive, and fails on
// any page error. Step 8: plays an Explore and a Waves card too, taking their door and buff
// choices by hand until the run is well under way, then Resolve.
//   docker compose run --rm -p 127.0.0.1:8095:8095 test go run ./tools/fightdemo -addr :8095 -xp 900 -region 1
//   docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -w /src/tools/shot \
//     mcr.microsoft.com/playwright:v1.65.0-noble node fight.mjs http://localhost:8095 <cookie> [outdir]
import { chromium } from "playwright";

const base = process.argv[2] || "http://localhost:8095";
const cookie = process.argv[3];
const out = process.argv[4] || "/tmp";
const browser = await chromium.launch();
const errors = [];

async function open(width, height) {
  const ctx = await browser.newContext({ viewport: { width, height } });
  await ctx.addCookies([{ name: "aon_s", value: cookie, url: base }]);
  const page = await ctx.newPage();
  page.on("pageerror", (e) => errors.push(String(e)));
  page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
  return page;
}

const page = await open(1100, 1000);
await page.goto(base + "/hero");
await page.screenshot({ path: `${out}/f1-hero.png`, fullPage: true });
const kindOf = (k) => page.$$eval(`.quest.k-${k} a.fight`, (as) => as.map((a) => a.getAttribute("href")));
const runs = [(await kindOf("Explore"))[0], (await kindOf("Waves"))[0]];
if (!runs[0] || !runs[1]) throw new Error("the demo needs an Explore and a Waves card");
const links = (await page.$$eval("a.fight", (as) => as.map((a) => a.getAttribute("href")))).filter((h) => !runs.includes(h));
if (links.length < 3) throw new Error(`only ${links.length} fight links`);

async function play(href, n, where) {
  await page.goto(base + href);
  if (await page.$("text=Pick your hero's class")) {
    await page.screenshot({ path: `${out}/f2-class.png` });
    await page.click("button[value=bow]");
  }
  await page.click(`#places button[data-place=${where}]`);
  await page.waitForTimeout(800);
  await page.screenshot({ path: `${out}/f${n}-${where}-setup.png` });
  const card = await page.$eval("#fight-data", (e) => JSON.parse(e.textContent));
  await page.click("#start");
  // take the first few choices by hand (doors, buffs), fighting in between
  for (let k = 0; k < 3; k++) {
    try {
      await page.waitForSelector("#choice:not([hidden])", { timeout: k || card.fight === "waves" ? 60000 : 2500 });
    } catch {
      break;
    }
    await page.waitForTimeout(400);
    await page.screenshot({ path: `${out}/f${n}-${where}-choice${k}.png` });
    await page.click(`#options button:nth-child(${1 + (k % 2)})`);
    await page.waitForTimeout(3500);
    await page.screenshot({ path: `${out}/f${n}-${where}-room${k}.png` });
  }
  await page.waitForTimeout(4000);
  await page.screenshot({ path: `${out}/f${n}-${where}-fight.png` });
  await page.keyboard.press("Space");
  await page.click("#resolve");
  await page.waitForSelector("#after:not([hidden])", { timeout: 40000 });
  const loot = await page.$$("#loot button");
  for (const [i, b] of loot.slice(0, 3).entries()) {
    await b.hover();
    await page.screenshot({ path: `${out}/f${n}-${where}-hover${i}.png` });
  }
  if (loot.length) await loot[where === "top" ? 3 : 2].click(); // 3: Keep my items
  await page.waitForFunction(() => document.querySelector("#saved").textContent.length > 0, null, { timeout: 10000 });
  await page.screenshot({ path: `${out}/f${n}-${where}-after.png` });
  const saved = await page.textContent("#saved");
  if (saved.startsWith("Couldn't")) throw new Error(saved);
  console.log(`${where} (${card.fight}${card.twist ? " + " + card.twist : ""}): ${await page.textContent("#aftertext")} / ${saved}`);
}

await play(links[0], 3, "top");
await play(links[1], 4, "below");
await play(links[2], 5, "gate");
await play(runs[0], 6, "top");
await play(runs[1], 7, "top");
await page.goto(base + "/hero/me");
await page.screenshot({ path: `${out}/f8-hero-pick.png`, fullPage: true });
const pick = await page.$('form[action="/hero/passive"] button');
if (!pick) throw new Error("no passive to pick at level 5");
await pick.click();
await page.waitForURL(/done=passive/);
await page.screenshot({ path: `${out}/f9-hero-after.png`, fullPage: true });

// Mobile: the hero page and a fight page.
const phone = await open(390, 844);
await phone.goto(base + "/hero");
await phone.screenshot({ path: `${out}/m1-hero.png`, fullPage: true });
const next = await phone.$("a.fight");
if (next) {
  await next.click();
  await phone.waitForTimeout(800);
  await phone.click("#start");
  await phone.waitForTimeout(4000);
  await phone.screenshot({ path: `${out}/m2-fight.png`, fullPage: true });
}
await browser.close();
if (errors.length) {
  console.error("page errors:\n" + errors.join("\n"));
  process.exit(1);
}
console.log("ok");
