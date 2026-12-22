// Smoke test of the guild page's debug panel, against a quiet demo (nothing played by itself):
//   docker compose run --rm -d --name guilddebug -p 8097:8096 test go run ./tools/guilddemo -addr 0.0.0.0:8096 -every 0
//   (then as guild.mjs) node guild-debug.mjs http://localhost:8097 [outdir]
import { chromium } from "playwright";

const [base = "http://localhost:8097", out = "/tmp"] = process.argv.slice(2);
const browser = await chromium.launch();
const errors = [];
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) errors.push(what); };
for (const [tag, width, height] of [["d", 1280, 1000], ["m", 390, 844]]) {
  const ctx = await browser.newContext({ viewport: { width, height } });
  const page = await ctx.newPage();
  page.on("pageerror", (e) => errors.push(`${tag}: ${e}`));
  page.on("console", (m) => m.type() === "error" && errors.push(`${tag}: ${m.text()}`));
  page.on("dialog", (d) => d.accept());
  const state = () => page.evaluate(() => fetch("/guild/state").then((r) => r.json()).then((v) => v.state));
  const heard = () => page.waitForFunction(() => /Listening/.test(document.getElementById("link").textContent), null, { timeout: 15000 });
  await page.goto(base + "/demo");
  await heard();
  await page.click("#debug summary");
  await page.click('#dacts [data-k="strike"]:not([data-fail])');
  await page.waitForFunction(() => /only a prompt/.test(document.getElementById("dnote").textContent), null, { timeout: 5000 });
  await page.selectOption("#dspeed", "100");
  await page.click("#dplace");
  await page.waitForFunction(() => /(taken|enemy)\.$/.test(document.getElementById("dnote").textContent) && !document.getElementById("dturn").disabled, null, { timeout: 40000 });
  await page.waitForTimeout(800);
  const st = await state();
  check(st.recent?.length === 1 && Object.keys(st.adventurers).length === 1, `${tag}: turns until the place was decided`);
  check((await page.textContent("#past")).includes(st.recent[0].name), `${tag}: the page lists it`);
  check((await page.textContent("#fname")) === st.place.name, `${tag}: the lane is at the next place`);
  await page.click("#dauto"); await page.waitForTimeout(500); await page.click("#dstop");
  await page.waitForFunction(() => !document.getElementById("dauto").disabled, null, { timeout: 10000 });
  check(!Object.values((await state()).adventurers).some((a) => a.inTurn), `${tag}: stop finishes the turn`);
  check(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), `${tag}: fits the window`);
  await (await page.$("#debug")).screenshot({ path: `${out}/debug-${tag}.png` });
  const other = await ctx.newPage(); // a second open page starts over too
  await other.goto(base + "/guild");
  await other.waitForFunction(() => /Listening/.test(document.getElementById("link").textContent), null, { timeout: 15000 });
  await Promise.all([page.waitForNavigation(), other.waitForNavigation(), page.click("#dreset")]);
  await heard();
  const fresh = await state();
  check(fresh.seed !== st.seed && fresh.level === 1 && fresh.gold === 0 && fresh.tally.Events === 0, `${tag}: reset`);
  check(/None yet/.test(await page.textContent("#past")), `${tag}: the page shows a new guild`);
  check(await page.isVisible("#dturn"), `${tag}: the panel stays open`);
  await page.selectOption("#dspeed", "1500");
  await page.click('#dacts [data-k="prompt"]');
  await page.waitForFunction(() => /goes in/.test(document.getElementById("say").textContent), null, { timeout: 5000 });
  check(true, `${tag}: a single prompt plays on the lane`);
  await page.click('#dacts [data-k="end"]');
  await ctx.close();
}
await browser.close();
if (errors.length) { console.error(errors.join("\n")); process.exit(1); }
