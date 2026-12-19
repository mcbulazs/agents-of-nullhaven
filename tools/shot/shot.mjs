// Screenshot harness: drives the preview server (http://preview:8080) with a headless browser.
// Env: TW_TOKEN_LAPTOP, TW_TOKEN_PC (machine tokens), BASE (default http://preview:8080), OUT (default /src/.cache/shots).
// Shots: 00-empty, 01-built (intakes open, factory built, belts empty), 02-running (items on belts),
// 03-paused (both turns stopped: banner and turn report), 04..06 palette, 07/08 inspector (assembler, smelter),
// 09/10 move mode, 12 boiler (inspector and area), 13 splitter filters, 14 clogged belt, 15/16 research, 11 at 1280x800.
import { chromium } from "playwright";
import { mkdir } from "node:fs/promises";
import { factory } from "./factory.mjs";
import { factoryScreen, research } from "./ui.mjs";

const BASE = process.env.BASE ?? "http://preview:8080";
const OUT = process.env.OUT ?? "/src/.cache/shots";
const tokens = { laptop: process.env.TW_TOKEN_LAPTOP, pc: process.env.TW_TOKEN_PC };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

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
await shot("00-empty");

// Two sessions open their intakes.
const sessions = [
  { machine: "laptop", session: "s-laptop", project: "homelab-dashboard" },
  { machine: "pc", session: "s-pc", project: "tokenworks" },
];
for (const s of sessions) await post(s.machine, { session: s.session, project: s.project, hook: "UserPromptSubmit" });
await sleep(500);

// Build from inside the page with WebSocket commands.
const results = await page.evaluate(async (cmds) => {
  const ws = new WebSocket("ws://" + location.host + "/ws");
  const pending = new Map();
  let ready;
  const hello = new Promise((r) => (ready = r));
  ws.onmessage = (e) => {
    const m = JSON.parse(e.data);
    if (m.type === "hello") ready();
    if (m.type === "ack" && pending.has(m.req)) pending.get(m.req)(m);
  };
  await hello;
  const out = [];
  let req = 1000;
  for (const c of cmds) {
    const id = req++;
    const ack = new Promise((r) => pending.set(id, r));
    ws.send(JSON.stringify({ type: "place", req: id, ...c }));
    const a = await ack;
    if (!a.ok) out.push(`${c.kind}@${c.x},${c.y}${c.dir}: ${a.error}`);
  }
  ws.close();
  return out;
}, factory);
console.log(results.length ? "place failures:\n  " + results.join("\n  ") : "factory built, all placed");
await sleep(800);
await shot("01-built");

// Tool events so belts carry items.
const tools = ["Read", "Grep", "Edit", "Bash", "Read", "Write", "Glob", "Edit", "Bash", "Read", "Task", "Edit"];
for (let i = 0; i < tools.length; i++) {
  const s = sessions[i % 2];
  await post(s.machine, { session: s.session, hook: "PostToolUse", tool: tools[i], ok: !(tools[i] === "Bash" && i === 3) });
  await sleep(250);
}
await sleep(2000);
await shot("02-running");
{
  // the belt into the boiler clogs on whatever isn't coal; hovering it says why
  const b = await page.locator("canvas.floor-canvas").boundingBox();
  const c = b.width / 16;
  await page.mouse.move(b.x + 3.5 * c, b.y + 5.5 * c);
  await sleep(3000);
  await shot("14-clog");
}

for (const s of sessions) await post(s.machine, { session: s.session, hook: "Stop" });
await sleep(2500);
await shot("03-paused");
await page.keyboard.press("Escape"); // close the turn report
await sleep(300);

// Palette by mouse: tool keys, ghost, drag a belt run, place, select, remove, undo.
const box = await page.locator("canvas.floor-canvas").boundingBox();
const cell = box.width / 16;
const at = (x, y) => [box.x + (x + 0.5) * cell, box.y + (y + 0.5) * cell];
const mouse = page.mouse;
await page.keyboard.press("1");
await mouse.move(...at(2, 10));
await mouse.down();
await mouse.move(...at(7, 10), { steps: 5 });
await mouse.up(); // belt run (2..7,10) E
await sleep(400);
await page.keyboard.press("4");
await mouse.move(...at(12, 5), { steps: 3 });
await sleep(200);
await shot("04-palette-ghost"); // green smelter ghost
await mouse.click(...at(12, 5)); // places a smelter
await page.keyboard.press("Escape");
await mouse.move(...at(2, 10));
await mouse.click(...at(2, 10)); // selects a belt
await page.keyboard.press("r");
await sleep(400);
await shot("05-palette-selected");
await page.keyboard.press("x"); // removes it
await page.keyboard.press("z"); // undo the removal
await sleep(600);
await page.keyboard.press("5");
await mouse.move(...at(8, 2), { steps: 3 }); // over the smelter: red
await sleep(200);
await shot("06-palette-red");
await page.keyboard.press("Escape");
await mouse.click(...at(10, 2)); // the assembler
await mouse.move(...at(1, 11));
await sleep(500);
await shot("07-inspector");
await page.keyboard.press("Escape"); // the popover covers the smelter: a click there would land on it
await mouse.click(...at(6, 2)); // the smelter
await mouse.move(...at(1, 11));
await sleep(500);
await shot("08-inspector-smelter");
// move mode: the extra smelter placed at (12,5) goes to (12,9)
await page.keyboard.press("Escape"); // close the inspector, it covers (12,5)
await mouse.click(...at(12, 5));
await page.keyboard.press("m");
await mouse.move(...at(12, 9), { steps: 3 });
await sleep(300);
await shot("09-move-ghost");
await mouse.click(...at(12, 9));
await sleep(500);
await shot("10-moved");
await page.keyboard.press("Escape");
await mouse.click(...at(3, 6)); // the boiler
await mouse.move(...at(1, 11));
await sleep(500);
await shot("12-boiler");
await page.keyboard.press("Escape");
await mouse.click(...at(3, 3)); // the splitter
await sleep(300);
await page.locator(".filter-pick").nth(2).selectOption("coal"); // right output: coal only
await sleep(600);
await shot("13-splitter");
await research(page, "Circuits");
await page.locator(".rs-card", { hasText: "Recycler II" }).click();
await sleep(300);
await shot("15-research");
await page.locator(".rs-card", { hasText: "Faster belts I" }).click();
await page.locator(".rs-buy").click();
await sleep(600);
await shot("16-research-bought");
await factoryScreen(page);
// 1280x800: sidebar 340 + palette 72 leave the floor ~836px; it must scale down without overlap.
await page.keyboard.press("Escape");
await page.setViewportSize({ width: 1280, height: 800 });
await sleep(600);
await shot("11-1280x800");
await browser.close();
