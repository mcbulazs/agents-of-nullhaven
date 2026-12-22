// Each class's attack on the guild page's lane, as pictures (idle, aiming, in flight, landed, lying down). Against a quiet
// tools/guilddemo (-every 0), like guild-debug.mjs:
//   node guild-classes.mjs http://localhost:8096 [outdir]
import { writeFileSync } from "node:fs";
import { chromium } from "playwright";
const [base = "http://localhost:8096", out = "/tmp"] = process.argv.slice(2), errors = [];
const browser = await chromium.launch(), page = await browser.newPage({ viewport: { width: 1280, height: 720 }, bypassCSP: true });
page.on("pageerror", (e) => errors.push(String(e))); page.on("response", (r) => r.status() >= 400 && errors.push(`${r.status()} ${r.url()}`));
await page.goto(base + "/demo");
await page.waitForFunction(() => window.lane, null, { timeout: 15000 });
for (const cls of ["fighter", "archer", "mage"]) {
  const url = await page.evaluate(() => [...document.scripts].map((s) => s.src).find((s) => s.includes("/guild/v/")).replace(/[^/]*$/, ""));
  const got = await page.evaluate(async ([url, cls]) => {
    const { classOf } = await import(url + "figures.js"), { play } = await import(url + "lane.js");
    let i = 0; while (classOf("shot" + i, "Tobin Ironhand") !== cls) i++;
    if (!document.getElementById("recap").hidden) document.getElementById("rclose").click();
    window.lane.queue.length = 0; const s = { hp: 80, max: 100, foe: 60 }, adv = "shot" + i;
    play({ adv, name: "Tobin Ironhand", beats: [{ b: "rise", adv, ...s }, { b: "out", push: 1, adv, ...s }, { b: "strike", n: 7, adv, ...s }, { b: "fall", n: 20, adv, ...s }] }); return adv;
  }, [url, cls]);
  await page.waitForFunction((a) => window.lane.cur.adv === a, got, { timeout: 15000 });
  for (const [name, until] of [["idle", () => window.lane.hero.anim === "idle" && !window.lane.hero.wantDown && window.lane.hero.down === 0 && window.lane.cur.push === 1], ["aim", () => window.lane.hero.anim === "windup" && window.lane.hero.at > 0.08], ["go", () => window.lane.hero.anim === "strike"], ["fly", () => window.lane.fx.shots.length ? window.lane.fx.shots[0].x > (window.lane.fx.shots[0].to + 111) / 2 : window.lane.fx.arcs.length], ["hit", () => window.lane.fx.nums.length > 0], ["down", () => window.lane.hero.wantDown && window.lane.hero.down > 0.9]]) {
    const shot = await page.waitForFunction(`(${until})() && document.getElementById("lane").toDataURL()`, null, { timeout: 5000, polling: "raf" }).catch((e) => errors.push(`${cls}: never got to ${name} (${String(e).slice(0, 90)})`));
    if (shot.jsonValue) writeFileSync(`${out}/class-${cls}-${name}.png`, Buffer.from((await shot.jsonValue()).split(",")[1], "base64"));
  }
}
await browser.close(); if (errors.length) { console.error([...new Set(errors)].join("\n")); process.exit(1); } console.log("classes ok");
