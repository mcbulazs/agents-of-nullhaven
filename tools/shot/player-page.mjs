// Screenshots of a player page (A4.2): PAGE=<url> node player-page.mjs; saves to /out.
import { chromium } from "playwright";
const b = await chromium.launch(); const p = await b.newPage({ viewport: { width: 900, height: 900 } });
p.on("pageerror", e => console.log("ERR", String(e))); p.on("console", m => console.log("CON", m.type(), m.text()));
await p.goto(process.env.PAGE); await p.screenshot({ path: "/out/player-top.png" });
await p.click("summary"); await p.screenshot({ path: "/out/player-full.png", fullPage: true });
const m = await b.newPage({ viewport: { width: 390, height: 800 } });
await m.goto(process.env.PAGE); await m.screenshot({ path: "/out/player-mobile.png" });
console.log(await p.evaluate(() => document.querySelectorAll(".card").length), "cards");
await b.close();
