// "By hand" done check: builds the 02 Screens factory with real keyboard and mouse events only (no WebSocket commands),
// then checks the world matches, feeds tool events and checks that gears ship. Exits non-zero on any failure.
import { chromium } from "playwright";
import { mkdir } from "node:fs/promises";
import { factory } from "./factory.mjs";
import { factoryScreen, research } from "./ui.mjs";

const BASE = process.env.BASE ?? "http://preview:8080";
const OUT = process.env.OUT ?? "/src/.cache/shots";
const tokens = { laptop: process.env.TW_TOKEN_LAPTOP, pc: process.env.TW_TOKEN_PC };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let failed = false;
const fail = (m) => {
  failed = true;
  console.log("FAIL:", m);
};

async function post(machine, body) {
  const res = await fetch(`${BASE}/api/events`, {
    method: "POST",
    headers: { Authorization: `Bearer ${tokens[machine]}`, "Content-Type": "application/json" },
    body: JSON.stringify({ machine, at: new Date().toISOString(), ...body }),
  });
  if (res.status >= 300) throw new Error(`event ${JSON.stringify(body)}: ${res.status} ${await res.text()}`);
}

for (let i = 0; ; i++) {
  try {
    if ((await fetch(BASE + "/")).ok) break;
  } catch {}
  if (i > 60) throw new Error("preview never came up");
  await sleep(500);
}
await mkdir(OUT, { recursive: true });

const browser = await chromium.launch({ args: ["--no-sandbox"] });
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
page.on("pageerror", (e) => console.log("pageerror:", e.message));
page.on("console", (m) => m.type() === "error" && console.log("console error:", m.text()));
await page.goto(BASE + "/");
await sleep(1500);
const shot = async (name) => {
  await page.screenshot({ path: `${OUT}/${name}.png` });
  console.log("saved", `${OUT}/${name}.png`);
};
// The assembler switches to circuit later: buy Circuits on the Research screen first.
await research(page, "Circuits");
await factoryScreen(page);

// A separate page that only reads the world: hello over a fresh WebSocket.
const reader = await browser.newPage();
await reader.goto(BASE + "/debug");
const hello = () =>
  reader.evaluate(
    () =>
      new Promise((res, rej) => {
        const ws = new WebSocket("ws://" + location.host + "/ws");
        ws.onmessage = (e) => {
          const m = JSON.parse(e.data);
          if (m.type === "hello") {
            ws.close();
            res(m);
          }
        };
        ws.onerror = () => rej(new Error("ws error"));
      }),
  );

const sessions = [
  { machine: "laptop", session: "s-laptop", project: "homelab-dashboard" },
  { machine: "pc", session: "s-pc", project: "tokenworks" },
];
for (const s of sessions) await post(s.machine, { session: s.session, project: s.project, hook: "UserPromptSubmit" });
await sleep(1000);

// ---- real input ----
const box = await page.locator("canvas.floor-canvas").boundingBox();
const first = await hello();
const cw = box.width / first.w;
const ch = box.height / first.h;
const at = (x, y) => [box.x + (x + 0.5) * cw, box.y + (y + 0.5) * ch];
const mouse = page.mouse;
const kb = page.keyboard;
const TOOL_KEY = { conveyor: "1", splitter: "2", merger: "3", smelter: "4", assembler: "5", recycler: "6", boiler: "7", storage: "8", dock: "9" };
const NEXT = { N: "E", E: "S", S: "W", W: "N" };
// Mirror of the build state, so we know whether a key would pick or drop a tool and how often to press R.
let tool = null;
let dir = "E";
const pick = async (kind) => {
  if (tool !== kind) await kb.press(TOOL_KEY[kind]);
  tool = kind;
};
const face = async (d) => {
  for (let i = 0; dir !== d; i++) {
    if (i > 4) throw new Error("cannot face " + d);
    await kb.press("r");
    dir = NEXT[dir];
  }
};
const esc = async () => {
  await kb.press("Escape");
  tool = null;
};
const settle = () => sleep(250);
const put = async (kind, x, y, d) => {
  await pick(kind);
  await face(d);
  await mouse.move(...at(x, y));
  await mouse.click(...at(x, y));
  await settle();
};
// A straight run: drag from the first cell to the last; it faces the drag.
const run = async (x1, y1, x2, y2) => {
  await pick("conveyor");
  await mouse.move(...at(x1, y1));
  await mouse.down();
  await mouse.move(...at(x2, y2), { steps: 6 });
  await mouse.up();
  dir = x2 > x1 ? "E" : x2 < x1 ? "W" : y2 > y1 ? "S" : "N";
  await settle();
};
const select = async (x, y) => {
  await esc();
  await mouse.move(...at(x, y));
  await mouse.click(...at(x, y));
  await settle();
};

// top line
await run(1, 3, 2, 3);
await put("splitter", 3, 3, "E");
await put("conveyor", 3, 2, "N");
await put("conveyor", 3, 1, "E");
await run(4, 1, 9, 1);
await put("conveyor", 10, 1, "S");
await run(4, 3, 5, 3);
// a mistake: a smelter in the wrong place, undone with Z
await put("smelter", 6, 4, "E");
await kb.press("z");
await settle();
await put("smelter", 6, 2, "E");
await run(8, 3, 9, 3);
await put("assembler", 10, 2, "E");
await put("conveyor", 12, 3, "E");
await put("dock", 13, 2, "N");
// right output
await run(3, 4, 3, 5);
await put("boiler", 3, 6, "N");
// bottom line
await run(1, 8, 5, 8);
await put("recycler", 6, 7, "E");
await run(8, 8, 9, 8);
// storage dropped at the wrong spot, then moved with M
await put("storage", 10, 5, "E");
await select(10, 5);
await kb.press("m");
await mouse.move(...at(10, 7), { steps: 3 });
await settle();
await mouse.click(...at(10, 7));
await settle();
await put("conveyor", 12, 8, "E");

// assembler recipe: circuit and back, through the inspector cards
await select(10, 2);
await page.locator(".recipe-card", { hasText: "Circuit" }).click();
await sleep(500);
const mid = (await hello()).pieces.find((p) => p.kind === "assembler");
if (mid?.recipe !== "circuit") fail(`recipe switch to circuit did not stick (${mid?.recipe})`);
await page.locator(".recipe-card", { hasText: "Gear" }).click();
await sleep(500);

// removal with X, then Z brings it back
await select(3, 6);
await kb.press("x");
await settle();
await kb.press("z");
await sleep(500);
await esc();
await esc();
await mouse.move(box.x + 5, box.y + box.height + 20);
await sleep(500);

// ---- layout check ----
const key = (p) => `${p.kind}@${p.x},${p.y}${p.dir}${p.kind === "assembler" ? ":" + (p.recipe ?? "") : ""}`;
const world = await hello();
const have = world.pieces.filter((p) => p.kind !== "intake").map(key).sort();
const want = factory.map(key).sort();
const missing = want.filter((k) => !have.includes(k));
const extra = have.filter((k) => !want.includes(k));
const intakes = world.pieces.filter((p) => p.kind === "intake");
if (missing.length || extra.length || have.length !== want.length) fail(`layout differs\n  missing: ${missing.join(" ")}\n  extra: ${extra.join(" ")}`);
if (intakes.length !== 2) fail(`expected 2 intakes, got ${intakes.length}`);
console.log(`layout: ${have.length}/${want.length} pieces, ${intakes.length} intakes (${intakes.map((p) => `${p.x},${p.y}`).join(" ")}): ${missing.length || extra.length ? "FAIL" : "PASS"}`);
await shot("byhand-01-built");

// ---- feed ----
// Iron ore only: copper wire would jam the gear assembler. The belt starts at (1,3), so use the intake touching row 3.
const feeder = intakes.find((p) => p.y <= 3 && p.y + 1 >= 3) ?? intakes[1];
const feedSession = sessions.find((s) => s.session === feeder.session) ?? sessions[1];
console.log("feeding through", feedSession.session, "port at", feeder.x, feeder.y);
const t0 = Date.now();
for (let i = 0; i < 16; i++) {
  await post(feedSession.machine, { session: feedSession.session, hook: "PostToolUse", tool: "Edit", ok: true });
  await sleep(1000);
  if (i === 8) await shot("byhand-02-running");
}
const debugText = async () => (await (await fetch(BASE + "/debug")).text());
const cell = (html, name) => {
  const m = html.match(new RegExp(`<th>on the floor</th><th>in the dock</th><th>shipped</th></tr>\\s*<tr>\\s*<td>(.*?)</td>\\s*<td>(.*?)</td>\\s*<td>(.*?)</td>`, "s"));
  if (!m) return "";
  return m[{ floor: 1, dock: 2, shipped: 3 }[name]].replace(/<br>/g, ", ").replace(/<[^>]+>/g, "");
};
// wait (up to 30 s more) for a gear to reach the dock before the turn ends
for (let i = 0; i < 30; i++) {
  if (/gear/.test(cell(await debugText(), "dock"))) break;
  await sleep(1000);
}
const before = await debugText();
console.log(`after ${Math.round((Date.now() - t0) / 1000)} s: floor [${cell(before, "floor")}] dock [${cell(before, "dock")}]`);
for (const s of sessions) await post(s.machine, { session: s.session, hook: "Stop" });
await sleep(2500);
const after = await debugText();
const shipped = cell(after, "shipped");
const gears = Number(shipped.match(/gear (\d+)/)?.[1] ?? 0);
console.log(`shipped: [${shipped}] gears=${gears}: ${gears >= 1 ? "PASS" : "FAIL"}`);
if (gears < 1) fail("no gear shipped");
await shot("byhand-03-shipped");
await browser.close();
process.exit(failed ? 1 : 0);
