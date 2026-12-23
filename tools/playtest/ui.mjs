// node ui.mjs <port> <name> < script: runs a Playwright snippet as the player's own browser (./play calls it)
import { createRequire } from "node:module";
const { chromium } = createRequire("/src/tools/shot/")("playwright");
const [port, name] = process.argv.slice(2), base = `http://127.0.0.1:${port}`, dir = "/src/.cache/playtest";
let code = ""; for await (const c of process.stdin) code += c;
const ctx = await chromium.launchPersistentContext(`${dir}/prof/${name}`, { viewport: { width: 1440, height: 810 } });
await ctx.clock.setSystemTime(Number(await (await fetch(base + "/play/clock")).text()));
// signs in without opening the game: the "While you were away" window shows only on the first load
await ctx.request.get(base + "/play/in", { maxRedirects: 0 });
const page = ctx.pages()[0] || await ctx.newPage();
page.setDefaultTimeout(8000);
page.on("pageerror", (e) => console.log("PAGE ERROR", String(e)));
page.on("dialog", (d) => { console.log("dialog:", d.message()); d.accept(); });
const wait = (ms) => page.waitForTimeout(ms);
const go = async (p) => { await page.goto(base + p, { waitUntil: "load" }); await wait(1500); };
const shot = async (n) => { await page.screenshot({ path: `${dir}/shots/${name}-${n}.png` }); console.log(`shot: .cache/playtest/shots/${name}-${n}.png`); };
const text = async (s = "body") => console.log((await page.innerText(s)).replace(/\n{2,}/g, "\n"));
const live = (n = 1, ms = 1200) => fetch(`${base}/play/live?n=${n}&ms=${ms}`, { method: "POST" });
try {
  await new (Object.getPrototypeOf(async () => {}).constructor)("page", "go", "shot", "text", "live", "wait", code)(page, go, shot, text, live, wait);
} catch (e) { console.log("ERROR", String(e).slice(0, 700)); }
await ctx.close();
