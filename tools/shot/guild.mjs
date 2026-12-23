// Screenshots of the guild page (docs/plans/guild-p1.md G7), desktop and phone; fails on any page
// error, failed request or a page wider than its window. Against tools/guilddemo:
//   docker compose run --rm -d --name guilddemo -p 8096:8096 test go run ./tools/guilddemo -addr 0.0.0.0:8096 -turns 40
//   docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -w /src/tools/shot \
//     mcr.microsoft.com/playwright:v1.65.0-noble node guild.mjs http://localhost:8096 <cookie> [outdir]
import { chromium } from "playwright";

const [base = "http://localhost:8096", cookie = "ls_demo_login_for_the_smoke_test", out = "/tmp"] = process.argv.slice(2);
const browser = await chromium.launch();
const errors = [];
for (const [tag, width, height, mobile] of [["d", 1600, 900, false], ["s", 1280, 720, false], ["m", 390, 844, true]]) {
  const ctx = await browser.newContext({ viewport: { width, height }, isMobile: mobile, hasTouch: mobile });
  await ctx.addCookies([{ name: "aon_s", value: cookie, url: base }]);
  const page = await ctx.newPage();
  page.on("pageerror", (e) => errors.push(`${tag}: ${e}`));
  page.on("console", (m) => m.type() === "error" && errors.push(`${tag}: ${m.text()}`));
  page.on("response", (r) => r.status() >= 400 && errors.push(`${tag}: ${r.status()} ${r.url()}`));
  await page.goto(base + "/guild");
  try { await page.waitForFunction(() => window.guildmap?.world && window.lane, null, { timeout: 15000 }); }
  catch { console.error(errors.join("\n")); await page.screenshot({ path: `${out}/guild-${tag}-stuck.png` }); throw new Error("the page never got going"); }
  await page.waitForTimeout(2500);
  const wide = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
  if (wide > 1) errors.push(`${tag}: the page is ${wide}px too wide`);
  if (await page.isVisible("#recap")) await page.click("#rclose");
  await page.screenshot({ path: `${out}/guild-${tag}-top.png` });
  // the lane plays what the made-up Claude does
  const before = await page.evaluate(() => window.lane.cur.hp + "/" + window.lane.cur.foe + "/" + document.getElementById("say").textContent);
  await page.waitForTimeout(6000);
  const after = await page.evaluate(() => window.lane.cur.hp + "/" + window.lane.cur.foe + "/" + document.getElementById("say").textContent);
  if (before === after) errors.push(`${tag}: the lane didn't move in 6 s (${before})`);
  await page.screenshot({ path: `${out}/guild-${tag}-lane.png` });
  // the menu: each scene shows alone, and nothing scrolls the window
  const scene = async (name, sel) => {
    await page.click(`[data-scene="${name}"]`);
    await page.waitForTimeout(300);
    if (!(await page.isVisible(sel))) errors.push(`${tag}: ${name} doesn't show`);
    if (await page.evaluate(() => scrollY || document.documentElement.scrollHeight - innerHeight > 1)) errors.push(`${tag}: ${name} is taller than the window`);
  };
  await page.click(".menu summary");
  if (!(await page.isVisible(".drop"))) errors.push(`${tag}: the settings menu doesn't open`);
  await scene("hall", "#past");
  if (await page.isVisible(".drop")) errors.push(`${tag}: the settings menu stays open`);
  if (await page.isVisible("#lane")) errors.push(`${tag}: the lane still shows in the hall`);
  if (!(await page.locator("#floor img").count())) errors.push(`${tag}: nobody stands in the hall`);
  await page.screenshot({ path: `${out}/guild-${tag}-hall.png` });
  await scene("map", "#map");
  // pick a seen place that isn't held
  const box = await page.$(".mapbox");
  const find = () => page.evaluate(() => {
    const m = window.guildmap, r = m.realm, c = document.getElementById("map").getBoundingClientRect();
    for (const [n] of r.seen) {
      if (r.held.has(n) || r.open(n)) continue;
      const x = m.sx(n.x), y = m.sy(n.y);
      if (x > 40 && x < c.width - 40 && document.elementFromPoint(c.left + x, c.top + y)?.id === "map") return { x: c.left + x, y: c.top + y, id: n.id };
    }
    return null;
  });
  let spot = await find();
  if (!spot) { // a small window on a big guild: look from higher up
    await page.evaluate(() => window.guildmap.zoomTo(0.45));
    await page.waitForTimeout(300);
    spot = await find();
  }
  if (spot) {
    await page.mouse.move(spot.x, spot.y);
    await page.waitForTimeout(300);
    await page.screenshot({ path: `${out}/guild-${tag}-hover.png` });
    await page.mouse.click(spot.x, spot.y);
    await page.waitForTimeout(300);
    await page.click("#card button"); // a click reads, the button sends
    await page.waitForTimeout(800);
    const going = await page.textContent("#going");
    if (!/on the way to/.test(going)) errors.push(`${tag}: picked ${spot.id}, the map says "${going}"`);
    await box.screenshot({ path: `${out}/guild-${tag}-map.png` });
    await page.click("#nearest");
    await page.waitForTimeout(500);
  } else errors.push(`${tag}: no seen place to pick in view`);

  // the town: plan the first node the guild can take, save it
  await page.click('[data-scene="town"]');
  await page.waitForURL("**/guild/town");
  await page.waitForSelector('#town[data-ready="1"]');
  await page.click("#spend");
  const wide2 = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
  if (wide2 > 1) errors.push(`${tag} town: the page is ${wide2}px too wide`);
  if (tag === "s") { await ctx.close(); continue; } // the demo guild has points for two saves
  const pts = Number(await page.textContent("#pts"));
  const id = await page.evaluate(() => [...document.querySelectorAll("#tree g[data-id]")].map((g) => g.dataset.id).find((x) => x !== "hall" && !window.trees.taken.includes(x)));
  if (pts > 0 && id) {
    await page.hover(`#tree g[data-id="${id}"] .hit`);
    await page.screenshot({ path: `${out}/guild-${tag}-tip.png` });
    await page.click(`#tree g[data-id="${id}"] .hit`);
    await page.click("#save");
    await page.waitForFunction(() => /Saved/.test(document.getElementById("note").textContent), null, { timeout: 5000 }).catch(() => errors.push(`${tag}: saving ${id} didn't say Saved: ${""}`));
    const now = Number(await page.textContent("#pts"));
    if (now >= pts) errors.push(`${tag}: points ${pts} → ${now} after saving ${id}`);
  } else errors.push(`${tag}: nothing to take (points ${pts}, node ${id})`);
  await page.screenshot({ path: `${out}/guild-${tag}-town.png` });
  await ctx.close();
}
await browser.close();
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
console.log("ok");
