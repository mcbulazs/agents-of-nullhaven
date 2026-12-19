import { cells } from "./geometry";
import type { Catalog, Counts, FeedEntry, Game, Order, Piece, Report, ServerMsg, Session } from "./proto";

// Copied from internal/sim/tuning.go.
export const TileLen = 1000;
export const BeltSpeed = 125; // progress per tick without research; the server sends the live one
export const TicksPerSecond = 10;
export const BeltSpacing = 250; // minimum gap between belt items
export const MaxLeadTicks = 2.5; // never draw further ahead of the last diff than this
export const FeedKeep = 50;

export interface DoneSignal {
  session: string;
  machine: string;
  project: string;
  report: Report | null;
  at: number; // ms, client clock
}

export interface FactoryState {
  connected: boolean;
  loaded: boolean; // a hello has arrived
  w: number;
  h: number;
  pieces: ReadonlyMap<number, Piece>;
  cellIndex: ReadonlyMap<number, number>; // y*w+x -> piece id
  sessions: Session[];
  counts: Counts;
  credits: number;
  rp: number;
  orders: Order[];
  research: string[]; // unlocked node ids
  beltSpeed: number;
  power: { powered: number; total: number };
  throughput: number;
  catalog: Catalog;
  running: boolean;
  tick: number;
  receivedAt: number; // ms, client clock, when `tick` arrived
  feed: FeedEntry[];
  done: DoneSignal | null; // the latest done signal, any session
  doneAt: ReadonlyMap<string, number>; // per session: ms (client clock) of its last Stop; cleared when its intake opens again
}

export type Action = ServerMsg | { type: "connection"; connected: boolean };

export const initialState: FactoryState = {
  connected: false,
  loaded: false,
  w: 16,
  h: 12,
  pieces: new Map(),
  cellIndex: new Map(),
  sessions: [],
  counts: {},
  credits: 0,
  rp: 0,
  orders: [],
  research: [],
  beltSpeed: BeltSpeed,
  power: { powered: 0, total: 0 },
  throughput: 0,
  catalog: { costs: {}, prices: {}, tree: [], recipes: [] },
  running: false,
  tick: 0,
  receivedAt: 0,
  feed: [],
  done: null,
  doneAt: new Map(),
};

function indexCells(pieces: ReadonlyMap<number, Piece>, w: number): Map<number, number> {
  const idx = new Map<number, number>();
  for (const p of pieces.values()) for (const [x, y] of cells(p)) idx.set(y * w + x, p.id);
  return idx;
}

/** Drops done marks of sessions that are open (again) or no longer known; returns the same map if nothing changes. */
function pruneDone(doneAt: ReadonlyMap<string, number>, prev: readonly Session[], next: readonly Session[], reopenOnly: boolean): ReadonlyMap<string, number> {
  if (doneAt.size === 0) return doneAt;
  const wasOpen = new Set(prev.filter((x) => x.open).map((x) => x.id));
  const known = new Set(next.map((x) => x.id));
  let out: Map<string, number> | null = null;
  for (const id of doneAt.keys()) {
    const sess = next.find((x) => x.id === id);
    // hello: a fresh view of the world, so keep marks only for known, closed sessions.
    // diff: clear only on a closed -> open transition, so a done that arrives just before
    // the diff showing the close is not wiped by a stale open flag.
    const drop = reopenOnly ? !!sess?.open && !wasOpen.has(id) : !known.has(id) || !!sess?.open;
    if (drop) (out ??= new Map(doneAt)).delete(id);
  }
  return out ?? doneAt;
}

/** The game fields hello and diff share, as state. */
function game(g: Game) {
  return {
    w: g.w,
    h: g.h,
    credits: g.credits,
    rp: g.rp,
    orders: g.orders ?? [],
    research: g.research ?? [],
    beltSpeed: g.belt_speed || BeltSpeed,
    power: g.power ?? { powered: 0, total: 0 },
    throughput: g.throughput ?? 0,
  };
}

function mergeFeed(old: FeedEntry[], add: FeedEntry[]): FeedEntry[] {
  const seen = new Set(old.map((e) => e.id));
  const out = old.slice();
  for (const e of add) {
    if (seen.has(e.id)) continue;
    seen.add(e.id);
    out.push(e);
  }
  return out.length > FeedKeep ? out.slice(out.length - FeedKeep) : out;
}

/** Pure reducer; `now` (ms) stamps tick arrival for belt interpolation. Acks are handled by the socket. */
export function apply(s: FactoryState, msg: Action, now: number): FactoryState {
  switch (msg.type) {
    case "connection":
      return s.connected === msg.connected ? s : { ...s, connected: msg.connected };
    case "hello": {
      const pieces = new Map(msg.pieces.map((p) => [p.id, p]));
      return {
        ...s,
        connected: true,
        loaded: true,
        ...game(msg),
        catalog: msg.catalog,
        pieces,
        cellIndex: indexCells(pieces, msg.w),
        sessions: msg.sessions,
        counts: msg.counts,
        running: msg.running,
        tick: msg.tick,
        receivedAt: now,
        feed: mergeFeed([], msg.feed),
        doneAt: pruneDone(s.doneAt, s.sessions, msg.sessions, false),
      };
    }
    case "diff": {
      const pieces = new Map(s.pieces);
      for (const id of msg.removed) pieces.delete(id);
      for (const p of msg.pieces) pieces.set(p.id, p);
      const g = game(msg);
      return {
        ...s,
        ...g,
        pieces,
        cellIndex: indexCells(pieces, g.w),
        sessions: msg.sessions,
        counts: msg.counts,
        running: msg.running,
        tick: msg.tick,
        receivedAt: now,
        doneAt: pruneDone(s.doneAt, s.sessions, msg.sessions, true),
      };
    }
    case "feed":
      return { ...s, feed: mergeFeed(s.feed, msg.entries) };
    case "done":
      return {
        ...s,
        done: { session: msg.session, machine: msg.machine, project: msg.project, report: msg.report ?? null, at: now },
        doneAt: new Map(s.doneAt).set(msg.session, now),
      };
    default:
      return s; // acks, and message types this client doesn't know
  }
}

/** Belt item progress to draw, `ticksSince` ticks (may be fractional) after the diff it came in. Ignores items ahead; see beltItemPositions. */
export function beltItemPos(pos: number, ticksSince: number, speed = BeltSpeed): number {
  return Math.min(pos + speed * Math.max(0, ticksSince), TileLen);
}

/**
 * Positions to draw for a belt's items (front-most first), `ticksSince` after the diff.
 * Each item moves at BeltSpeed but stops BeltSpacing behind the one ahead, as in sim's
 * updateBelt, so a stalled belt stays put instead of sliding together and snapping back.
 */
export function beltItemPositions(items: readonly { pos: number }[], ticksSince: number, speed = BeltSpeed): number[] {
  const out: number[] = [];
  let limit = TileLen;
  for (const it of items) {
    const p = Math.max(it.pos, Math.min(beltItemPos(it.pos, ticksSince, speed), limit));
    out.push(p);
    limit = p - BeltSpacing;
  }
  return out;
}

/** Ticks elapsed since the last diff at wall time `now` (ms), for interpolation: none while paused or disconnected, at most MaxLeadTicks. */
export function ticksSince(s: FactoryState, now: number): number {
  if (!s.running || !s.connected) return 0;
  return Math.min(Math.max(0, ((now - s.receivedAt) * TicksPerSecond) / 1000), MaxLeadTicks);
}
