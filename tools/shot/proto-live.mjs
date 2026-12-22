// Smoke test for the live fight test (proto/battle/live.html). Never point it at the real
// receiver: it plays made-up turns. BASE is a throwaway copy, INGEST its event port.
import { chromium } from "playwright";
const { BASE, INGEST } = process.env; const errors = [];
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) errors.push(what); };
const send = async (...ks) => { for (const k of ks) { await fetch(INGEST + "/event", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify({ k: k.replace("!", ""), ok: !k.endsWith("!") }) }); } };
const b = await chromium.launch(), ctx = await b.newContext({ viewport: { width: 1000, height: 1150 } }), p = await ctx.newPage();
const watch = (q) => { q.on("pageerror", (e) => errors.push(String(e))); q.on("console", (m) => m.type() === "error" && errors.push(m.text())); };
watch(p);
const drained = () => p.waitForFunction(() => !live.queue.length, null, { timeout: 60000 }).then(() => p.waitForTimeout(1800));
await p.goto(BASE + "/live.html"); await p.waitForTimeout(2500);
check(await p.isHidden("#recap"), "no recap on the first visit");
await p.screenshot({ path: "/out/f1-start.png" });
await send("prompt", "look"); await p.waitForTimeout(1900); await p.screenshot({ path: "/out/f2-look.png" });
await send("strike"); await p.waitForFunction(() => live.fx.arcs.length); await p.screenshot({ path: "/out/f3-strike.png" });
await drained(); await send("strike!"); await p.waitForFunction(() => live.hero.down === 1, null, { timeout: 9000 }); await p.waitForTimeout(300); await p.screenshot({ path: "/out/f4-down.png" });
await p.waitForTimeout(6000); check((await p.evaluate(() => live.hero.down)) === 1, "stays down until something works");
await send("strike"); await p.waitForFunction(() => live.hero.down === 0, null, { timeout: 9000 }); await p.screenshot({ path: "/out/f5-up.png" });
await send("end"); await drained();
check(await p.evaluate(() => live.cur.push === 1 && !live.cur.open && Math.abs(live.cur.hp - live.state.fight.hp) < 0.01), "after the push, the bars match the receiver");
await p.click("text=Keen edges"); await p.waitForTimeout(300); await p.click("text=Tower shields"); await p.waitForTimeout(400);
check((await p.textContent("#note")).includes("next place"), "a change counts from the next place");
await p.click("text=Spiked pauldrons"); check((await p.textContent("#note")).includes("only practise 2"), "a third discovery doesn't fit");
await p.goto("about:blank");
for (let i = 0; i < 7; i++) { await send("prompt", "look", "strike", i === 2 ? "strike!" : "strike", "strike", "end"); await new Promise((ok) => setTimeout(ok, 750)); }
await p.goto(BASE + "/live.html"); await p.waitForTimeout(2000);
check(await p.isVisible("#recap"), "a recap after an absence");
await p.screenshot({ path: "/out/f6-recap.png" });
await p.click("#rplay"); const t0 = Date.now(); await p.waitForTimeout(2500); await p.screenshot({ path: "/out/f7-playback.png" }); await drained();
console.log("playback seconds:", ((Date.now() - t0) / 1000).toFixed(0));
check(await p.evaluate(() => live.cur.place === live.state.fight.place && live.cur.push === live.state.fight.push && Math.abs(live.cur.hp - live.state.fight.hp) < 0.01), "after the playback it shows the present again");
await p.click("text=Tower shields"); await p.waitForTimeout(400);
check((await p.textContent("#note")).includes("The same turns"), "choices are tried on the last place");
await p.screenshot({ path: "/out/f8-after.png", fullPage: true });
const ph = await ctx.newPage(); watch(ph); await ph.setViewportSize({ width: 390, height: 844 }); await ph.goto(BASE + "/live.html"); await ph.waitForTimeout(2000);
check(await ph.evaluate(() => document.documentElement.scrollWidth <= 390), "fits a phone"); await ph.screenshot({ path: "/out/f9-phone.png" });
await b.close(); if (errors.length) { console.log("ERRORS", errors); process.exit(1); }
