// The first minute and coming back (docs/design/playtest-2026-12-23.md): the three hints, a click on the map that only
// reads, the town seen whole, and "While you were away" adding everything up. Against a fresh, quiet demo:
//   docker compose run --rm -d --name guilddemo -p 8096:8096 test go run ./tools/guilddemo -addr 0.0.0.0:8096 -every 0
//   (then as guild.mjs) node guild-first.mjs http://localhost:8096 [outdir]
import { chromium } from "playwright";

const [base = "http://localhost:8096", out = "/tmp"] = process.argv.slice(2);
const browser = await chromium.launch(), errors = [];
const check = (ok, what) => { console.log(ok ? "ok  " : "FAIL", what); if (!ok) errors.push(what); };
for (const [tag, width, height] of [["d", 1440, 810], ["m", 390, 844]]) {
  const ctx = await browser.newContext({ viewport: { width, height }, hasTouch: tag === "m" }), page = await ctx.newPage();
  page.setDefaultTimeout(8000);
  page.on("pageerror", (e) => errors.push(`${tag}: ${e}`)); page.on("console", (m) => m.type() === "error" && !/429/.test(m.text()) && errors.push(`${tag}: ${m.text()}`));
  const shot = (n) => page.screenshot({ path: `${out}/first-${tag}-${n}.png` }), hint = () => page.evaluate(() => (document.getElementById("hint").hidden ? "" : document.getElementById("hint").dataset.id));
  const state = async () => { for (;;) { const r = await page.evaluate(() => fetch("/guild/state").then(async (r) => r.ok && r.json())); if (r) return r; await page.waitForTimeout(500); } };
  const post = (p, body) => page.evaluate(([p, b]) => fetch(p, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(b) }).then((r) => r.status), [p, body]);
  const turns = async (n) => { for (let i = 0; i < n; i++) for (const k of ["prompt", "look", "strike", "look", "strike", "strike", "end"]) { let c; while ((c = await post("/guild/debug/event", { session: 1, k, ok: true })) === 429) await page.waitForTimeout(400); if (c !== 200) throw new Error("event " + c); } };
  const ready = () => page.waitForFunction(() => window.guildmap?.world && window.lane?.cur.id && /Listening/.test(document.getElementById("link").textContent));
  /** Opens the guild page as if the last look was ten minutes ago. */
  const later = async () => {
    await page.evaluate(() => { const o = JSON.parse(localStorage.getItem("aon-guild-away")); o.was.now -= 6e5; localStorage.setItem("aon-guild-away", JSON.stringify(o)); });
    await page.goto("about:blank"); await page.goto(base + "/guild"); await ready();
  };

  await page.goto(base + "/demo"); await ready();
  if ((await state()).state.tally.Events) { await post("/guild/debug/reset", {}); await page.waitForTimeout(1500); await page.goto(base + "/guild"); await ready(); }
  await page.waitForTimeout(800); await shot("battle");
  check((await hint()) === "work" && !(await page.isVisible("#recap")), `${tag}: a new player reads what they are for`);
  await page.click("#hint button"); await page.waitForTimeout(500); await shot("map");
  check((await hint()) === "map" && (await page.isVisible("#map")), `${tag}: the hint leads to the map, which has its own`);

  // a click reads, a button sends
  const spot = await page.evaluate(() => {
    const m = window.guildmap, r = m.realm, c = document.getElementById("map").getBoundingClientRect(), top = document.getElementById("mtop").getBoundingClientRect().bottom;
    for (const n of r.seen.keys()) { const x = c.left + m.sx(n.x), y = c.top + m.sy(n.y); if (n.type === "place" && !r.held.has(n) && n.id !== m.fight && document.elementFromPoint(x, y)?.id === "map" && y > top + 30 && n.links.length && n.id !== window.lane.cur.id) return { x, y, id: n.id }; }
  });
  await page.mouse.click(spot.x, spot.y); await page.waitForTimeout(400); await shot("card");
  const words = await page.textContent("#card");
  check((await state()).state.target === "" && /Danger is how strong/.test(words) && /helps the .+ grow/.test(words), `${tag}: a click only reads, and the card explains itself`);
  await page.click("#card button"); await page.waitForTimeout(600);
  check((await state()).state.target === spot.id && !(await page.isVisible("#card")) && (await hint()) === "", `${tag}: its button sends them, and the hint is done`);

  // away
  await page.goto(base + "/account"); // away from the guild while it plays
  await turns(26); const before = await state(); await later();
  check(await page.isVisible("#recap"), `${tag}: a window after an absence`); await shot("away");
  const t = before.state.tally, list = await page.textContent("#rlist"); console.log(await page.innerText("#rlist"));
  check(list.includes(`${t.Won} place`) && list.includes(`${t.XP} XP and ${t.Gold} gold`) && (before.state.level < 2 || (list.includes("to spend") && list.includes(`from level 1 to ${before.state.level}`))) && /because your Claude/.test(list), `${tag}: it adds up everything`);
  await page.click("#rclose"); await page.waitForTimeout(300);
  check((await hint()) === "point", `${tag}: a point to spend is pointed out`);
  await later(); check(!(await page.isVisible("#recap")), `${tag}: nothing happened, no window`);
  await page.click('[data-scene="hall"]'); await page.click("#again"); check(await page.isVisible("#recap"), `${tag}: the hall shows the last one again`); await page.click("#rclose");
  // a tab left open in the background
  await page.click('[data-scene="battle"]');
  await page.evaluate(() => { window.gone = true; Object.defineProperty(document, "hidden", { configurable: true, get: () => window.gone }); document.dispatchEvent(new Event("visibilitychange")); });
  await turns(7); await page.evaluate(() => { const now = Date.now; Date.now = () => now() + 6e5; window.gone = false; document.dispatchEvent(new Event("visibilitychange")); });
  await page.waitForTimeout(1200); check(await page.isVisible("#recap"), `${tag}: a tab left open tells it too`);

  // the news of a gate, from made-up totals
  const news = await page.evaluate(async () => {
    const src = [...document.scripts].find((s) => /\/guild\.js/.test(s.src)).src, { summary } = await import(src.replace("guild.js", "away.js"));
    const was = (o) => ({ events: 1, pushes: 0, won: 0, lost: 0, xp: 0, gold: 0, level: 5, growth: {}, land: {}, last: "", gates: {}, ...o });
    const say = (gate, now, held = []) => summary(was({ gates: gate ? { g: { name: "The Gate", wins: 0, odds: "hopeless", ...gate } } : {} }), { points: 0, gates: now ? { g: { name: "The Gate", wins: 0, odds: "hopeless", ...now } } : {}, state: { level: 5, growth: {}, held, recent: [], tally: { Events: 2, Pushes: 1, Won: 0, Lost: 0 } } }).slice(1).join("|");
    return [say(null, {}), say({}, { odds: "even" }), say({}, { wins: 5 }), say({ wins: 5 }, { wins: 2 }), say({ wins: 2 }, { odds: "even" }), say({}, null, ["g"]), say({}, {})];
  });
  console.log(news.join("\n"));
  check([/in sight/, /looks even now/, /held\. Win 5/, /^$/, /again\. It looks even/, /fallen/, /^$/].every((r, i) => r.test(news[i])), `${tag}: news of the gate`);

  // the town, whole, and the tree
  await page.goto(base + "/guild/town"); await page.waitForSelector('#town[data-ready="1"]'); await page.waitForTimeout(400); await shot("town");
  check((await hint()) === "town", `${tag}: the town points to the upgrades`);
  await page.click("#hint button"); await page.waitForTimeout(500); await shot("tree");
  check((await hint()) === "tree", `${tag}: and the tree says what to click`);
  const over = await page.evaluate(() => { const h = document.getElementById("hint").getBoundingClientRect(); return ["save", "undo", "cancel", "shut", "find"].filter((id) => { const r = document.getElementById(id).getBoundingClientRect(); return r.left < h.right && r.right > h.left && r.top < h.bottom && r.bottom > h.top; }); });
  check(!over.length, `${tag}: it covers no button (${over})`);
  await page.click('#tree g[data-id="h1"] .hit'); await page.click("#save"); await page.waitForFunction(() => /Saved/.test(document.getElementById("note").textContent));
  check((await hint()) === "", `${tag}: spent, and the hints are over`);
  await ctx.close();
}
await browser.close();
if (errors.length) { console.error(errors.join("\n")); process.exit(1); }
console.log("ok");
