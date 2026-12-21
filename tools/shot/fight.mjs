// Smoke test for the map and the fight page (docs/plans/phase-a.md A7.4, A8.6, A10.7), against
// tools/fightdemo: picks a class, then fights place after place from the map, each kind once
// with choices by hand, then on Resolve. Checks that a won place is taken and a lost one isn't,
// that loot fits the place, that a result can't be sent twice; stops when the gatekeeper falls
// or after N fights. With a passive to pick (level 5) it picks one. Fails on any page error.
//   docker compose run -d --rm --name aon-fightdemo -p 127.0.0.1:8095:8095 test go run ./tools/fightdemo -addr :8095 -xp 900
//   docker run --rm --network host -u 1000:1000 -e HOME=/tmp -v "$PWD":/src -w /src/tools/shot \
//     mcr.microsoft.com/playwright:v1.65.0-noble node fight.mjs http://localhost:8095 <cookie> [outdir] [region] [N]
import { chromium } from "playwright";

const [base = "http://localhost:8095", cookie, out = "/tmp", region = "0", N = "12"] = process.argv.slice(2);
const browser = await chromium.launch();
const errors = [];
const ctx = await browser.newContext({ viewport: { width: 1100, height: 1000 } });
await ctx.addCookies([{ name: "aon_s", value: cookie, url: base }]);
const page = await ctx.newPage();
page.on("pageerror", (e) => errors.push(String(e)));
page.on("console", (m) => m.type() === "error" && !m.text().includes("409") && errors.push(m.text()));

const idOf = (href) => href.match(/place=([^#]+)/)[1];
const stateOf = async (id) => {
  await page.goto(`${base}/hero?place=${id}`);
  const cls = await page.getAttribute(`.pl[href*="place=${id}#"]`, "class");
  return ["taken", "found", "fogged", "closed"].find((s) => cls.split(" ").includes(s));
};

let fell = false;
let lost = 0;
let won = 0;
const seen = new Set();
for (let n = 1; n <= Number(N) && !fell; n++) {
  await page.goto(`${base}/hero?region=${region}`);
  await page.screenshot({ path: `${out}/r${region}-${n}-map.png`, fullPage: true });
  const ready = await page.$$eval(".pl.ready", (as) => as.map((a) => a.getAttribute("href")));
  if (!ready.length) {
    console.log("nothing left to fight");
    break;
  }
  const id = idOf(ready.find((h) => h.includes(".gate")) || ready[0]);
  await page.goto(`${base}/hero?place=${id}`);
  await page.click(".placenote a.fight");
  if (await page.$("text=Pick your hero's class")) {
    await page.click("button[value=bow]");
    await page.waitForSelector("#start");
  }
  const d = await page.$eval("#fight-data", (e) => JSON.parse(e.textContent));
  await page.waitForTimeout(500);
  if (d.place.cond || d.place.type === "gate") await page.screenshot({ path: `${out}/r${region}-${n}-setup.png` });
  await page.click("#start");
  if (!seen.has(d.fight)) {
    seen.add(d.fight);
    for (let k = 0; k < { explore: 2, waves: 1 }[d.fight]; k++) {
      await page.waitForSelector("#choice:not([hidden]), #after:not([hidden])", { timeout: 60000 });
      if (await page.$("#after:not([hidden])")) break;
      await page.click(`#options button:nth-child(${1 + k})`);
      await page.waitForTimeout(1000);
    }
    await page.waitForTimeout(1500);
    await page.screenshot({ path: `${out}/r${region}-${n}-${d.fight}.png` });
    await page.keyboard.press("Space");
  }
  if (await page.isVisible("#resolve")) await page.click("#resolve");
  await page.waitForSelector("#after:not([hidden])", { timeout: 60000 });
  const loot = await page.$$("#loot button");
  if (loot.length) {
    const tags = (await page.$$eval("#loot button > span:first-child", (s) => s.map((x) => x.textContent))).slice(0, 3);
    if (d.place.slot && tags.some((t) => !t.endsWith(d.place.slot))) errors.push(`${id}: loot ${tags} at a ${d.place.slot} place`);
    if (d.place.type === "hard" && tags.filter((t) => t.startsWith("epic")).length !== 2) errors.push(`${id}: a hard place's loot ${tags}`);
    await loot[2].click();
  }
  await page.waitForFunction(() => document.querySelector("#saved").textContent.length > 0, null, { timeout: 10000 });
  await page.screenshot({ path: `${out}/r${region}-${n}-after.png` });
  const saved = await page.textContent("#saved");
  if (saved.startsWith("Couldn't")) errors.push(saved);
  const win = loot.length > 0;
  if (win) won++;
  else lost++;
  console.log(`${id} (${d.place.type} ${d.place.cond}, ${d.fight} ${d.twist}): ${win ? "won" : "lost"} / ${saved}`);
  // the same result again is refused
  const again = await page.evaluate(
    ([u, seed]) => fetch(u, { method: "POST", body: JSON.stringify({ seed, win: true }) }).then((r) => r.status),
    [`/hero/fight/${id}/result`, d.seed]);
  if (again !== 409) errors.push(`${id}: a second result got ${again}`);
  fell = win && d.place.type === "gate";
  if (!(fell && region === "2")) { // after its gatekeeper Null's Edge is a new map
    const now = await stateOf(id);
    if (win !== (now === "taken")) errors.push(`${id} is ${now} after a ${win ? "win" : "loss"}`);
  }
}
await page.goto(base + "/hero");
await page.screenshot({ path: `${out}/r${region}-end.png`, fullPage: true });
console.log(`region ${region}: ${won} won, ${lost} lost, gatekeeper ${fell ? "beaten" : "standing"}`);

await page.goto(base + "/hero/me");
const pick = await page.$('form[action="/hero/passive"] button');
if (pick) {
  await pick.click();
  await page.waitForURL(/done=passive/);
} else errors.push("no passive to pick at level 5");
await browser.close();
if (errors.length) {
  console.error("errors:\n" + errors.join("\n"));
  process.exit(1);
}
console.log("ok");
