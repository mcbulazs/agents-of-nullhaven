import { describe, expect, it } from "vitest";
import type { Catalog, Diff, FeedEntry, Game, Hello, Piece } from "./proto";
import { apply, beltItemPos, beltItemPositions, initialState, ticksSince, TileLen } from "./state";

const belt = (id: number, x: number, y: number, pos = 0): Piece => ({
  id, kind: "conveyor", x, y, dir: "E", items: [{ item: "iron_ore", pos }],
});
const entry = (id: number): FeedEntry => ({
  id, at: "2026-01-01T00:00:00Z", session: "s", hook: "PostToolUse", ok: true, item: "coal", n: 2, shipped: {},
});
const game: Game = {
  w: 16, h: 12, credits: 300, rp: 0, orders: [], research: [], belt_speed: 125,
  power: { powered: 0, total: 0 }, throughput: 0,
};
const catalog: Catalog = { costs: { smelter: 40 }, prices: { gear: 20 }, tree: [], recipes: [] };
const hello = (over: Partial<Hello> = {}): Hello => ({
  type: "hello", ...game, tick: 10, running: true,
  pieces: [belt(1, 1, 3), { id: 2, kind: "dock", x: 13, y: 2, dir: "N" }],
  sessions: [], counts: { coal: 1 }, catalog, feed: [entry(1)], ...over,
});
const diff = (over: Partial<Diff> = {}): Diff => ({
  type: "diff", ...game, tick: 12, running: true, pieces: [], removed: [], sessions: [], counts: {}, ...over,
});

describe("reducer", () => {
  it("hello replaces everything and indexes cells", () => {
    const s = apply(initialState, hello(), 1000);
    expect(s.connected && s.loaded).toBe(true);
    expect(s.pieces.size).toBe(2);
    expect(s.cellIndex.get(3 * 16 + 1)).toBe(1);
    expect(s.cellIndex.get(4 * 16 + 14)).toBe(2); // dock covers 13..14 x 2..4
    expect(s.tick).toBe(10);
    expect(s.receivedAt).toBe(1000);
    const again = apply(s, hello({ pieces: [belt(9, 2, 2)], feed: [] }), 2000);
    expect([...again.pieces.keys()]).toEqual([9]);
    expect(again.cellIndex.has(3 * 16 + 1)).toBe(false);
    expect(again.feed).toEqual([]);
  });

  it("diff upserts, removes, replaces meta and stamps time", () => {
    let s = apply(initialState, hello(), 1000);
    s = apply(s, diff({ pieces: [belt(1, 1, 3, 500), belt(3, 2, 3)], removed: [2], counts: { gear: 2 }, running: false }), 1200);
    expect([...s.pieces.keys()].sort()).toEqual([1, 3]);
    expect(s.pieces.get(1)?.items?.[0]?.pos).toBe(500);
    expect(s.cellIndex.has(4 * 16 + 14)).toBe(false);
    expect(s.counts).toEqual({ gear: 2 });
    expect(s.running).toBe(false);
    expect(s.tick).toBe(12);
    expect(s.receivedAt).toBe(1200);
  });

  it("feed appends, dedupes by id and keeps the last 50", () => {
    let s = apply(initialState, hello(), 0);
    s = apply(s, { type: "feed", entries: [entry(1), entry(2)] }, 1);
    expect(s.feed.map((e) => e.id)).toEqual([1, 2]);
    s = apply(s, { type: "feed", entries: Array.from({ length: 60 }, (_, i) => entry(i + 3)) }, 2);
    expect(s.feed).toHaveLength(50);
    expect(s.feed.at(-1)?.id).toBe(62);
    expect(s.feed[0]?.id).toBe(13);
  });

  it("done sets the signal; ack and connection don't disturb the world", () => {
    let s = apply(initialState, hello(), 0);
    s = apply(s, { type: "done", session: "a", machine: "pc", project: "tokenworks" }, 777);
    expect(s.done).toEqual({ session: "a", machine: "pc", project: "tokenworks", report: null, at: 777 });
    expect(apply(s, { type: "ack", req: 1, ok: true }, 5)).toBe(s);
    const off = apply(s, { type: "connection", connected: false }, 6);
    expect(off.connected).toBe(false);
    expect(off.pieces).toBe(s.pieces);
  });
});

describe("game state", () => {
  it("hello and diff carry credits, orders, research, belt speed and floor size", () => {
    const order = { id: 1, kind: "ship" as const, item: "gear" as const, target: 15, progress: 0, turns: 3, credits: 150, rp: 5 };
    let s = apply(initialState, hello({ orders: [order] }), 0);
    expect(s.credits).toBe(300);
    expect(s.orders).toEqual([order]);
    expect(s.catalog.costs.smelter).toBe(40);
    s = apply(s, diff({ w: 20, h: 16, credits: 120, rp: 4, research: ["expansion_1"], belt_speed: 188, orders: [] }), 5);
    expect([s.w, s.h, s.credits, s.rp, s.beltSpeed]).toEqual([20, 16, 120, 4, 188]);
    expect(s.research).toEqual(["expansion_1"]);
    expect(s.cellIndex.get(3 * 20 + 1)).toBe(1); // reindexed at the new width
  });
  it("belt items move at the given speed", () => {
    expect(beltItemPos(0, 2, 188)).toBe(376);
  });
});

describe("done per session", () => {
  const ses = (id: string, open: boolean) => ({ id, open, ended: false, queue: 0, turn: {}, machine: "m", project: "p", opened_at: 0 });
  it("tracks each session and clears one when its intake opens again", () => {
    let s = apply(initialState, hello({ sessions: [ses("a", true), ses("b", true)] }), 0);
    s = apply(s, diff({ sessions: [ses("a", false), ses("b", true)] }), 1);
    s = apply(s, { type: "done", session: "a", machine: "m", project: "p" }, 100);
    s = apply(s, diff({ sessions: [ses("a", false), ses("b", false)] }), 2);
    s = apply(s, { type: "done", session: "b", machine: "m", project: "p" }, 200);
    expect([...s.doneAt]).toEqual([["a", 100], ["b", 200]]);
    expect(s.done?.session).toBe("b");
    s = apply(s, diff({ sessions: [ses("a", true), ses("b", false)] }), 3);
    expect([...s.doneAt]).toEqual([["b", 200]]);
  });
  it("a done arriving before the diff that closes the session survives that diff", () => {
    let s = apply(initialState, hello({ sessions: [ses("a", true)] }), 0);
    s = apply(s, { type: "done", session: "a", machine: "m", project: "p" }, 100);
    s = apply(s, diff({ sessions: [ses("a", false)] }), 1);
    expect(s.doneAt.get("a")).toBe(100);
  });
  it("hello keeps marks of known closed sessions only", () => {
    let s = apply(initialState, hello({ sessions: [ses("a", false), ses("b", false)] }), 0);
    s = apply(s, { type: "done", session: "a", machine: "m", project: "p" }, 100);
    s = apply(s, { type: "done", session: "b", machine: "m", project: "p" }, 200);
    s = apply(s, hello({ sessions: [ses("a", false)] }), 300);
    expect([...s.doneAt]).toEqual([["a", 100]]);
  });
});

describe("interpolation", () => {
  it("advances at BeltSpeed per tick and clamps at the tile end", () => {
    expect(beltItemPos(100, 2)).toBe(350);
    expect(beltItemPos(900, 5)).toBe(TileLen);
    expect(beltItemPos(100, -1)).toBe(100);
  });
  it("counts ticks since the diff, none while paused", () => {
    const s = apply(initialState, hello(), 1000);
    expect(ticksSince(s, 1200)).toBe(2);
    expect(ticksSince({ ...s, running: false }, 1200)).toBe(0);
  });
  it("caps the lead after a late diff and freezes while disconnected", () => {
    const s = apply(initialState, hello(), 1000);
    expect(ticksSince(s, 5000)).toBe(2.5);
    expect(ticksSince(apply(s, { type: "connection", connected: false }, 1100), 1200)).toBe(0);
    expect(ticksSince(s, 900)).toBe(0);
  });
  it("keeps belt items BeltSpacing apart and still on a stalled belt", () => {
    // blocked: front at the end, followers bunched at spacing
    const stalled = [{ pos: 1000 }, { pos: 750 }, { pos: 500 }];
    expect(beltItemPositions(stalled, 2.5)).toEqual([1000, 750, 500]);
    // free-running belt: everyone moves
    expect(beltItemPositions([{ pos: 600 }, { pos: 100 }], 2)).toEqual([850, 350]);
    // front stops at the tile end, follower stops one spacing behind it
    expect(beltItemPositions([{ pos: 900 }, { pos: 650 }], 2)).toEqual([1000, 750]);
    expect(beltItemPositions([], 1)).toEqual([]);
  });
  it("ignores unknown message types", () => {
    const s = apply(initialState, hello(), 0);
    expect(apply(s, { type: "error" } as never, 1)).toBe(s);
  });
});
