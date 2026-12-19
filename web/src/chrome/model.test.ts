import { describe, expect, it } from "vitest";
import type { FeedEntry, Order, Session } from "../proto";
import { agoText, feedOpacity, feedRow, feedRows, fmtElapsed, fmtNum, intakeCards, orderCard, pillState, powerText, statusText, tally, throughputText } from "./model";

const sess = (o: Partial<Session>): Session => ({ id: "a", open: false, ended: false, queue: 0, turn: {}, machine: "laptop", project: "p", opened_at: 0, ...o });
const NOW = 1_000_000_000;
const done = (session: string, ago = 1000) => ({ doneAt: new Map([[session, NOW - ago]]) });

describe("fmtNum", () => {
  it("groups thousands", () => {
    expect(fmtNum(0)).toBe("0");
    expect(fmtNum(999)).toBe("999");
    expect(fmtNum(1840)).toBe("1,840");
    expect(fmtNum(1234567)).toBe("1,234,567");
    expect(fmtNum(-1500)).toBe("-1,500");
    expect(fmtNum(undefined)).toBe("0");
    expect(fmtNum(NaN)).toBe("0");
  });
});

describe("pillState", () => {
  it("working with n sessions", () => {
    const s = [sess({ id: "a", open: true }), sess({ id: "b", open: true }), sess({ id: "c", ended: true, open: true })];
    expect(pillState({ sessions: s, doneAt: new Map() }, NOW)).toEqual({ kind: "working", text: "CLAUDE WORKING · 2 sessions" });
    expect(pillState({ sessions: s.slice(0, 1), doneAt: new Map() }, NOW).text).toBe("CLAUDE WORKING · 1 session");
  });
  it("done while recent, idle after", () => {
    const s = [sess({})];
    expect(pillState({ sessions: s, ...done("a") }, NOW)).toEqual({ kind: "done", text: "CLAUDE DONE · factory paused" });
    expect(pillState({ sessions: s, ...done("a", 6 * 60000) }, NOW)).toEqual({ kind: "idle", text: "IDLE · factory paused" });
    expect(pillState({ sessions: [], doneAt: new Map() }, NOW).kind).toBe("idle");
  });
  it("ended sessions do not make the pill done", () => {
    expect(pillState({ sessions: [sess({ ended: true })], ...done("a") }, NOW).kind).toBe("idle");
  });
  it("done with two sessions", () => {
    const doneAt = new Map([["a", NOW - 1000]]);
    expect(pillState({ sessions: [sess({ id: "a" }), sess({ id: "b" })], doneAt }, NOW).kind).toBe("done");
  });
  it("working beats done", () => {
    expect(pillState({ sessions: [sess({ open: true })], ...done("a") }, NOW).kind).toBe("working");
  });
});

describe("timers and tally", () => {
  it("formats elapsed", () => {
    expect(fmtElapsed(192_000)).toBe("03:12");
    expect(fmtElapsed(-5)).toBe("00:00");
    expect(fmtElapsed(3_725_000)).toBe("1:02:05");
  });
  it("formats ago", () => {
    expect(agoText(10_000)).toBe("just now");
    expect(agoText(4 * 60000 + 5000)).toBe("4 min ago");
  });
  it("tallies non-zero in order", () => {
    expect(tally({ coal: 9, iron_ore: 38, copper_ore: 21, slag: 0 })).toBe("+38 iron +21 copper +9 coal");
    expect(tally({})).toBe("");
    expect(tally({ crystal: 1, slag: 5 })).toBe("+1 crystal +5 slag");
  });
});

describe("intakeCards", () => {
  it("orders open, done, idle and hides ended", () => {
    const sessions = [
      sess({ id: "idle", project: "atlas" }),
      sess({ id: "fin", project: "fin" }),
      sess({ id: "gone", ended: true }),
      sess({ id: "w", open: true, opened_at: NOW - 192_000, turn: { iron_ore: 38, coal: 9 }, project: "work" }),
    ];
    const c = intakeCards({ sessions, ...done("fin", 4 * 60000 + 1) }, NOW);
    expect(c.map((x) => x.id)).toEqual(["w", "fin", "idle"]);
    expect(c[0]).toMatchObject({ state: "open", title: "laptop · work", line: "working 03:12", tally: "+38 iron +9 coal" });
    expect(c[1]).toMatchObject({ state: "done", line: "done · 4 min ago" });
    expect(c[2]).toMatchObject({ state: "idle", line: "idle · intake closed", tally: "" });
  });
  it("tracks done per session", () => {
    const doneAt = new Map([["a", NOW - 3 * 60000], ["b", NOW - 1000]]);
    const c = intakeCards({ sessions: [sess({ id: "a" }), sess({ id: "b" })], doneAt }, NOW);
    expect(c.map((x) => [x.id, x.state, x.line])).toEqual([["a", "done", "done · 3 min ago"], ["b", "done", "done · just now"]]);
  });
  it("clamps elapsed for a future or missing opened_at", () => {
    expect(intakeCards({ sessions: [sess({ open: true, opened_at: NOW + 5000 })], doneAt: new Map() }, NOW)[0]?.line).toBe("working 00:00");
    expect(intakeCards({ sessions: [sess({ open: true, opened_at: 0 })], doneAt: new Map() }, NOW)[0]?.line).toBe("working 00:00");
  });
  it("a stale done is idle", () => {
    const c = intakeCards({ sessions: [sess({ id: "a" })], ...done("a", 10 * 60000) }, NOW);
    expect(c[0]?.state).toBe("idle");
  });
});

const fe = (o: Partial<FeedEntry>): FeedEntry => ({ id: 1, at: "", session: "a", hook: "PostToolUse", tool: "Edit", ok: true, n: 3, item: "iron_ore", shipped: {}, ...o });

describe("feed", () => {
  it("formats item rows", () => {
    expect(feedRow(fe({}))).toMatchObject({ tool: "Edit", text: "+3 iron ore", item: "iron_ore", failed: false });
  });
  it("marks failures", () => {
    expect(feedRow(fe({ tool: "Bash", ok: false, item: "slag", n: 2 }))).toMatchObject({ tool: "Bash ✕ failed", text: "+2 slag", failed: true });
  });
  it("shows shipments", () => {
    const r = feedRow(fe({ hook: "Stop", tool: undefined, item: undefined, shipped: { gear: 31, circuit: 6 } }));
    expect(r).toMatchObject({ tool: "Stop", text: "shipped 31 gears · 6 circuits", shipped: true });
    expect(feedRow(fe({ tool: undefined, hook: "Stop", item: undefined, shipped: { gear: 1 } }))?.text).toBe("shipped 1 gear");
  });
  it("skips empty rows", () => {
    expect(feedRow(fe({ hook: "Stop", tool: undefined, item: undefined }))).toBeNull();
  });
  it("newest first, limited, fading", () => {
    const feed = Array.from({ length: 12 }, (_, i) => fe({ id: i + 1 }));
    const rows = feedRows(feed);
    expect(rows).toHaveLength(8);
    expect(rows[0]?.id).toBe(12);
    expect(feedOpacity(0)).toBe(1);
    expect(feedOpacity(7)).toBeLessThan(feedOpacity(1));
  });
});

describe("statusText", () => {
  it("covers the three states", () => {
    const o = [sess({ open: true }), sess({ id: "b", open: true })];
    expect(statusText({ connected: true, running: true, sessions: o }).text).toBe("Factory running · 2 intakes open");
    expect(statusText({ connected: true, running: false, sessions: [] }).text).toBe("Factory paused · waiting for your next prompt");
    expect(statusText({ connected: false, running: true, sessions: o })).toEqual({ kind: "danger", text: "Disconnected · reconnecting…" });
  });
});

const order = (o: Partial<Order>): Order => ({ id: 1, kind: "ship", item: "gear", target: 30, progress: 18, turns: 3, credits: 400, rp: 6, ...o });

describe("orderCard", () => {
  it("ship order in progress", () => {
    expect(orderCard(order({}))).toEqual({ id: 1, title: "Ship 30 gears", turns: "3 turns left", ready: false, frac: 0.6, progress: "18 / 30", reward: "₵ 400 · RP 6" });
  });
  it("singular, last turn, slag", () => {
    expect(orderCard(order({ item: "lens", target: 1, progress: 0, turns: 1 })).title).toBe("Ship 1 lens");
    expect(orderCard(order({ turns: 1 })).turns).toBe("last turn");
    expect(orderCard(order({ kind: "recycle", item: "slag", target: 50, progress: 12 })).title).toBe("Recycle 50 slag");
    expect(orderCard(order({ item: "iron_plate", target: 20 })).title).toBe("Ship 20 iron plates");
  });
  it("ready at target, bar and count capped", () => {
    const c = orderCard(order({ kind: "recycle", item: "slag", target: 50, progress: 53, credits: 150, rp: 4 }));
    expect(c).toMatchObject({ ready: true, turns: "ready", frac: 1, progress: "50 / 50", reward: "₵ 150 · RP 4" });
  });
  it("no RP, big numbers", () => {
    expect(orderCard(order({ rp: 0, credits: 1200 })).reward).toBe("₵ 1,200");
  });
});

describe("status bar", () => {
  const base = { connected: true, running: true, sessions: [sess({ open: true }), sess({ id: "b", open: true })] };
  it("power in the running line", () => {
    expect(statusText({ ...base, power: { powered: 4, total: 4 } }).text).toBe("Factory running · power 100% · 2 intakes open");
    expect(statusText({ ...base, power: { powered: 3, total: 4 } }).text).toBe("Factory running · 1 machine short on power · 2 intakes open");
    expect(statusText({ ...base, power: { powered: 0, total: 0 } }).text).toBe("Factory running · 2 intakes open");
  });
  it("power text", () => {
    expect(powerText({ powered: 1, total: 4 })).toBe("3 machines short on power");
    expect(powerText({ powered: 0, total: 0 })).toBe("");
  });
  it("throughput", () => {
    expect(throughputText(32)).toBe("Throughput 32 items/min");
  });
});
