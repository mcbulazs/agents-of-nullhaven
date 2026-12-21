// Screenshots of the guild hall's tabs (docs/plans/phase-a.md step 9), desktop and phone, plus
// the fight page and the start page; fails on any page error. Run after fight.mjs so the hero
// has a class, items and a passive.
//   docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -w /src/tools/shot \
//     mcr.microsoft.com/playwright:v1.65.0-noble node tabs.mjs http://localhost:8095 <cookie> [outdir]
import { chromium } from "playwright";

const base = process.argv[2] || "http://localhost:8095";
const cookie = process.argv[3];
const out = process.argv[4] || "/tmp";
const browser = await chromium.launch();
const errors = [];

for (const [tag, width, height, mobile] of [["d", 1280, 900, false], ["m", 390, 844, true]]) {
  const ctx = await browser.newContext({ viewport: { width, height }, isMobile: mobile, hasTouch: mobile, deviceScaleFactor: mobile ? 2 : 1 });
  await ctx.addCookies([{ name: "aon_s", value: cookie, url: base }]);
  const page = await ctx.newPage();
  page.on("pageerror", (e) => errors.push(String(e)));
  page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
  page.on("response", (r) => r.status() >= 400 && errors.push(`${r.status()} ${r.url()}`));
  for (const [name, path] of [["cards", "/hero"], ["hero", "/hero/me"], ["world", "/hero/world"], ["account", "/hero/account"]]) {
    await page.goto(base + path);
    await page.waitForLoadState("networkidle");
    await page.screenshot({ path: `${out}/${tag}-${name}.png`, fullPage: true });
  }
  await page.click(".menu summary");
  await page.screenshot({ path: `${out}/${tag}-menu.png` });
  await page.goto(base + "/hero");
  const fight = await page.$eval(".quest a.fight", (a) => a.getAttribute("href"));
  await page.goto(base + fight);
  await page.waitForTimeout(1500);
  await page.screenshot({ path: `${out}/${tag}-fight.png`, fullPage: true });
  await ctx.clearCookies();
  await page.goto(base + "/");
  await page.waitForLoadState("networkidle");
  await page.screenshot({ path: `${out}/${tag}-home.png`, fullPage: true });
  await ctx.close();
}
await browser.close();
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
console.log("ok");
