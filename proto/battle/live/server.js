// Receiver of the live fight test (throwaway). Two ports:
//   8090  the hook posts {"k": "strike", "ok": true} here; published on 127.0.0.1 only
//   8091  the page's side, reached through nginx at /live/: state, and what the houses practise
// It runs the fight itself, so it goes on when no page is open. State: one JSON file in /data.
import http from "node:http";
import fs from "node:fs";
import { PLACES, HOUSES, SLOTS, newFight, play, replay } from "../js/pushes.js";

const FILE = (process.env.DATA || "/data") + "/state.json", QUIET = Number(process.env.QUIET_MS) || 12000;
const KINDS = new Set(["prompt", "look", "strike", "other", "ally", "end"]);
const seed = () => Math.floor(Math.random() * 2 ** 31);

let s;
try { s = JSON.parse(fs.readFileSync(FILE, "utf8")); } catch {
  const guild = { smithy: ["plate", "edges"], infirmary: ["bandages", "broth"] };
  s = { id: 0, guild, fight: newFight(0, seed(), guild), beats: [], past: [], skip: false };
}
let lastEvent = 0, lastEnd = 0, quiets = 0, waiting = [];

let saving = null;
const write = () => { saving = null; fs.writeFileSync(FILE + ".tmp", JSON.stringify(s)); fs.renameSync(FILE + ".tmp", FILE); };
const save = () => { saving ||= setTimeout(write, 500); };
process.on("SIGTERM", () => { write(); process.exit(0); });

function push(beats) {
  for (const b of beats) s.beats.push({ id: ++s.id, at: Date.now(), ...b });
  s.beats = s.beats.slice(-600);
  save();
  const w = waiting; waiting = []; for (const go of w) go();
}

function event(k, ok) {
  const now = Date.now(), f = s.fight;
  // the hooks run in the background, so a turn's last action can arrive just after its end
  if (k !== "prompt" && k !== "end" && !f.open && now - lastEnd < 700) return;
  if (k === "end") lastEnd = now;
  if (k !== "quiet") { lastEvent = now; quiets = 0; }
  // beaten back mid-turn: the rest of that turn plays nothing
  if (s.skip) { if (k === "prompt" || k === "end") s.skip = false; if (k !== "prompt") return; }
  const beats = play(f, k, ok);
  if (f.result) decide(f, beats, k);
  push(beats);
}

function decide(f, beats, k) {
  if (k !== "end") s.skip = true;
  s.past.unshift({
    at: Date.now(), place: f.place, seed: f.seed, log: f.log, on: f.on, helped: f.helped, result: f.result, push: f.push,
    hp: Math.round(f.hp), foe: Math.round(f.foe), falls: f.allFalls, rises: f.rises,
    without: replay(f.place, f.seed, f.log, { smithy: [], infirmary: [] }),
  });
  s.past = s.past.slice(0, 30);
  // a lost place stays with the enemy: the next push tries it again
  s.fight = newFight(f.result === "won" ? (f.place + 1) % PLACES.length : f.place, seed(), s.guild);
  beats.push({ b: "arrive", push: 0, hp: s.fight.hp, max: s.fight.max, foe: 100, place: s.fight.place });
}

// quiet time: a few gathering beats, slower and slower, then it just waits
setInterval(() => {
  if (s.fight.open && quiets < 8 && Date.now() - lastEvent > QUIET * (1 + quiets * (quiets + 1) / 2)) { quiets++; event("quiet", true); }
}, 1000);

function view(after) {
  const f = s.fight, last = s.past[0];
  return {
    id: s.id, now: Date.now(), beats: s.beats.filter((b) => b.id > after), guild: s.guild,
    fight: { place: f.place, push: f.push, open: f.open, hp: f.hp, max: f.max, foe: f.foe, down: f.down, weak: f.weak, on: f.on, helped: f.helped },
    past: s.past.slice(0, 8).map(({ log, seed, ...p }) => p),
    // the last place again, with what the houses are set to now
    whatif: last ? replay(last.place, last.seed, last.log, s.guild) : null,
  };
}

function setGuild(g) {
  const pick = (h) => {
    const list = [...new Set(Array.isArray(g?.[h]) ? g[h] : [])];
    if (list.length > SLOTS || !list.every((d) => Object.hasOwn(HOUSES[h].has, d))) throw new Error("bad choice");
    return list;
  };
  s.guild = { smithy: pick("smithy"), infirmary: pick("infirmary") };
  // it counts from the next place, or at once if nobody has set out for this one yet
  const f = s.fight;
  if (f.push === 0) s.fight = newFight(f.place, f.seed, s.guild);
  save();
}

const body = (req) => new Promise((ok, no) => {
  let t = ""; req.on("data", (c) => { t += c; if (t.length > 1000) { req.destroy(); no(new Error("too big")); } });
  req.on("end", () => { try { ok(JSON.parse(t)); } catch (e) { no(e); } }); req.on("error", no);
});
const send = (res, code, o) => { res.writeHead(code, { "content-type": "application/json", "cache-control": "no-store" }); res.end(o ? JSON.stringify(o) : ""); };
const json = (req) => (req.headers["content-type"] || "").startsWith("application/json");

http.createServer(async (req, res) => {
  try {
    if (req.method !== "POST" || req.url !== "/event" || !json(req)) return send(res, 404);
    const { k, ok } = await body(req);
    if (!KINDS.has(k)) return send(res, 400);
    event(k, ok !== false); send(res, 204);
  } catch { send(res, 400); }
}).listen(8090);

http.createServer(async (req, res) => {
  try {
    const url = new URL(req.url, "http://x");
    if (req.method === "POST" && url.pathname === "/live/guild" && json(req)) { setGuild(await body(req)); return send(res, 200, view(s.id)); }
    if (req.method !== "GET" || url.pathname !== "/live/state") return send(res, 404);
    const after = Number(url.searchParams.get("after")) || 0;
    if (!url.searchParams.has("wait") || s.id !== after) return send(res, 200, view(after));
    // long poll, not server-sent events: those don't get through a quick Cloudflare tunnel
    let done = false;
    const go = () => { if (done) return; done = true; clearTimeout(t); send(res, 200, view(after)); };
    const t = setTimeout(go, 25000);
    res.on("close", () => { done = true; clearTimeout(t); waiting = waiting.filter((w) => w !== go); });
    waiting.push(go);
  } catch { send(res, 400); }
}).listen(8091);
console.log("live fight receiver up");
