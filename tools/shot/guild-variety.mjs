// The lane's enemies and paintings (foes.js): walks the lane through places of every land, fails on a page error, on
// art that doesn't come, or on an enemy that is cut off; leaves pictures. Against a quiet tools/guilddemo (-every 0):
//   node guild-variety.mjs http://localhost:8096 [outdir]      (how to run it: guild-gate.mjs)
import { chromium } from "playwright";
const [base = "http://localhost:8096", out = "/tmp"] = process.argv.slice(2);
const browser = await chromium.launch(), errors = [];
const SIZES = { desk: { width: 1600, height: 900 }, wide: { width: 2560, height: 1080 }, phone: { width: 390, height: 844 } };
await Promise.all(Object.entries(SIZES).map(async ([size, viewport]) => {
  const ctx = await browser.newContext({ viewport }); await ctx.addCookies([{ name: "aon_s", value: "ls_demo_login_for_the_smoke_test", url: base }]);
  const page = await ctx.newPage();
  page.on("pageerror", (e) => errors.push(`${size}: ${e}`)); page.on("response", (r) => r.status() >= 400 && errors.push(`${size}: ${r.status()} ${r.url()}`));
  await page.goto(base + "/guild"); await page.waitForFunction(() => window.lane?.scene.key && window.lane.scene.dark === 0, null, { timeout: 20000 });
  await page.screenshot({ path: `${out}/variety-${size}-first.png` });
  // a few of every land (all of them would take minutes); the phone and the wide window see one each
  const places = ["margin", "road", "marsh", "ash", "edge"].flatMap((land, l) => (size === "desk" ? [0, 1, 2] : [3]).map((i) => ({ id: `t${l}-${i}`, name: `Test ${land} ${i}`, land, type: i === 2 ? "stronghold" : "place", trait: ["", "cruel", "hide", "relentless"][i], fight: { HP: 100, Max: 100, Foe: 200, FoeMax: 200 } })));
  for (const p of places) {
    const got = await page.evaluate(async (p) => {
      const src = [...document.scripts].find((s) => /guild\.js/.test(s.src)).src, lane = await import(src.replace("guild.js", "lane.js")), L = window.lane;
      const till = async (f, what) => { for (let i = 0; i < 300; i++) { if (f()) return; await new Promise((ok) => setTimeout(ok, 40)); } throw new Error(`${p.id}: waited in vain for ${what}`); };
      lane.arrive(p); await till(() => L.cur.id === p.id && L.foe.k >= 16 && L.scene.dark === 0, "the place");
      const say = document.getElementById("say").textContent;
      const nat = await new Promise((ok) => { const i = new Image(); i.onload = () => ok(i.width); i.onerror = () => ok(0); i.src = document.getElementById("fface").src; });
      return { foe: document.getElementById("ename").textContent, scene: L.scene.key, key: L.scene.foe, say, nat };
    }, p);
    if (got.nat !== 34) errors.push(`${p.id}: no portrait for ${got.key}`);
    if (got.foe === "The enemy") errors.push(`${p.id}: an enemy without a name`);
    await page.waitForTimeout(150); await page.screenshot({ path: `${out}/variety-${size}-${p.id}.png` });
    console.log(size, p.id, got.scene, "|", got.say);
  }
  await ctx.close();
}));
await browser.close();
if (errors.length) { console.error(errors.join("\n")); process.exit(1); }
console.log("ok");
