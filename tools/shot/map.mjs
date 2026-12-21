// Screenshots of the map (docs/plans/phase-a.md step 10), desktop and phone; fails on any page
// error, failed request or a page wider than its window. Against tools/fightdemo.
//   docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -w /src/tools/shot \
//     mcr.microsoft.com/playwright:v1.65.0-noble node map.mjs http://localhost:8095 <cookie> [outdir] [name]
import { chromium } from "playwright";

const [base = "http://localhost:8095", cookie, out = "/tmp", name = "map"] = process.argv.slice(2);
const browser = await chromium.launch();
const errors = [];
for (const [tag, width, height, mobile] of [["d", 1280, 1000, false], ["m", 390, 844, true]]) {
  const ctx = await browser.newContext({ viewport: { width, height }, isMobile: mobile, hasTouch: mobile });
  await ctx.addCookies([{ name: "aon_s", value: cookie, url: base }]);
  const page = await ctx.newPage();
  page.on("pageerror", (e) => errors.push(String(e)));
  page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
  page.on("response", (r) => r.status() >= 400 && errors.push(`${r.status()} ${r.url()}`));
  const shot = async (what) => {
    await page.waitForLoadState("networkidle");
    const wide = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
    if (wide > 1) errors.push(`${tag} ${what}: the page is ${wide}px too wide`);
    await page.screenshot({ path: `${out}/${name}-${tag}-${what}.png` });
  };
  await page.goto(base + "/hero#here");
  await shot("open");
  const fogged = await page.$(".pl.fogged:not(.head)");
  if (fogged) {
    await page.goto(base + (await fogged.getAttribute("href")));
    await shot("fogged");
  }
  const ready = await page.$(".pl.ready");
  if (ready) {
    await page.goto(base + (await ready.getAttribute("href")));
    await shot("ready");
  }
  await ctx.close();
}
await browser.close();
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
console.log("ok");
