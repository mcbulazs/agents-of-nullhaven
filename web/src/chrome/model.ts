import type { Counts, FeedEntry, ItemName, Session } from "../proto";
import type { FactoryState } from "../state";

/** A done signal counts as "just finished" for this long (ms). */
export const DONE_WINDOW = 5 * 60 * 1000;
export const FEED_SHOWN = 8;

export const ITEM_LABEL: Record<ItemName, string> = {
  iron_ore: "iron ore",
  copper_ore: "copper ore",
  coal: "coal",
  crystal: "crystal",
  slag: "slag",
  iron_plate: "iron plate",
  copper_wire: "copper wire",
  gear: "gear",
  circuit: "circuit",
  lens: "lens",
};

/** Short names for the turn tally. */
export const ITEM_SHORT: Partial<Record<ItemName, string>> = {
  iron_ore: "iron",
  copper_ore: "copper",
  coal: "coal",
  crystal: "crystal",
  slag: "slag",
};
const TALLY_ORDER: ItemName[] = ["iron_ore", "copper_ore", "coal", "crystal", "slag"];

/** The raw resources shown in the top bar, in order. */
export const TOP_ITEMS = TALLY_ORDER;

/** 1840 -> "1,840" (fixed locale, so tests do not depend on the machine). */
export function fmtNum(n: number | undefined | null): string {
  const v = Number.isFinite(n) ? Math.trunc(n as number) : 0;
  const s = Math.abs(v).toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  return v < 0 ? "-" + s : s;
}

export type PillKind = "working" | "done" | "idle";
export interface Pill {
  kind: PillKind;
  text: string;
}

export function openSessions(sessions: readonly Session[]): Session[] {
  return sessions.filter((s) => s.open && !s.ended);
}

function recentDone(at: number | undefined, now: number): boolean {
  return at !== undefined && now - at < DONE_WINDOW;
}

export function pillState(s: Pick<FactoryState, "sessions" | "doneAt">, now: number): Pill {
  const n = openSessions(s.sessions).length;
  if (n > 0) return { kind: "working", text: `CLAUDE WORKING · ${n} ${n === 1 ? "session" : "sessions"}` };
  if (openSessions(s.sessions).length === 0 && s.sessions.some((x) => !x.ended && recentDone(s.doneAt.get(x.id), now))) return { kind: "done", text: "CLAUDE DONE · factory paused" };
  return { kind: "idle", text: "IDLE · factory paused" };
}

/** "+38 iron +21 copper +9 coal", non-zero only, in a fixed order. */
export function tally(c: Counts): string {
  return TALLY_ORDER.filter((k) => (c[k] ?? 0) > 0)
    .map((k) => `+${fmtNum(c[k])} ${ITEM_SHORT[k]}`)
    .join(" ");
}

/** mm:ss, or h:mm:ss past an hour. */
export function fmtElapsed(ms: number): string {
  const t = Math.max(0, Math.floor(ms / 1000));
  const s = t % 60;
  const m = Math.floor(t / 60) % 60;
  const h = Math.floor(t / 3600);
  const p = (n: number) => String(n).padStart(2, "0");
  return h > 0 ? `${h}:${p(m)}:${p(s)}` : `${p(m)}:${p(s)}`;
}

export function agoText(ms: number): string {
  const m = Math.floor(Math.max(0, ms) / 60000);
  return m < 1 ? "just now" : `${m} min ago`;
}

export type CardState = "open" | "done" | "idle";
export interface IntakeCard {
  id: string;
  state: CardState;
  title: string; // "machine · project"
  line: string; // "working 03:12", "done · 4 min ago", "idle · intake closed"
  tally: string;
}

/** Cards for the sidebar: open first, then recently done, then idle; ended sessions are hidden. */
export function intakeCards(s: Pick<FactoryState, "sessions" | "doneAt">, now: number): IntakeCard[] {
  const rank: Record<CardState, number> = { open: 0, done: 1, idle: 2 };
  const cards = s.sessions
    .filter((x) => !x.ended)
    .map((x, i): IntakeCard & { i: number } => {
      const title = [x.machine, x.project].filter(Boolean).join(" · ") || x.id;
      if (x.open) {
        const el = x.opened_at > 0 ? fmtElapsed(now - x.opened_at) : "00:00";
        return { i, id: x.id, state: "open", title, line: `working ${el}`, tally: tally(x.turn) };
      }
      const at = s.doneAt.get(x.id);
      if (at !== undefined && recentDone(at, now)) {
        return { i, id: x.id, state: "done", title, line: `done · ${agoText(now - at)}`, tally: tally(x.turn) };
      }
      return { i, id: x.id, state: "idle", title, line: "idle · intake closed", tally: "" };
    });
  cards.sort((a, b) => rank[a.state] - rank[b.state] || a.i - b.i);
  return cards.map(({ i: _i, ...c }) => c);
}

export interface FeedRow {
  id: number;
  tool: string; // "Edit", "Bash ✕ failed", "Stop"
  text: string; // "+3 iron ore" or "shipped 31 gears · 6 circuits"
  item?: ItemName; // colours the text; absent for a shipment (green)
  shipped: boolean;
  failed: boolean;
}

function plural(item: ItemName, n: number): string {
  const l = ITEM_LABEL[item];
  return n === 1 ? l : l + "s";
}

export function shippedText(c: Counts): string {
  const parts = (Object.entries(c) as [ItemName, number][])
    .filter(([, n]) => n > 0)
    .map(([k, n]) => `${n} ${plural(k, n)}`);
  return parts.length ? "shipped " + parts.join(" · ") : "";
}

export function feedRow(e: FeedEntry): FeedRow | null {
  const ship = shippedText(e.shipped ?? {});
  if (!e.item && !ship && e.ok) return null;
  const name = e.tool || e.hook;
  const tool = e.ok ? name : `${name} ✕ failed`;
  if (ship) return { id: e.id, tool, text: ship, shipped: true, failed: !e.ok };
  return {
    id: e.id,
    tool,
    text: e.item ? `+${fmtNum(e.n)} ${ITEM_LABEL[e.item]}` : "",
    item: e.item,
    shipped: false,
    failed: !e.ok,
  };
}

/** Newest first, at most `limit` rows. */
export function feedRows(feed: readonly FeedEntry[], limit = FEED_SHOWN): FeedRow[] {
  const out: FeedRow[] = [];
  for (let i = feed.length - 1; i >= 0 && out.length < limit; i--) {
    const e = feed[i];
    const r = e ? feedRow(e) : null;
    if (r) out.push(r);
  }
  return out;
}

/** Opacity for feed row i (0 = newest). */
export function feedOpacity(i: number): number {
  return Math.max(0.3, 1 - i * 0.1);
}

export function statusText(s: Pick<FactoryState, "connected" | "running" | "sessions">): { kind: "danger" | "working" | "dim"; text: string } {
  if (!s.connected) return { kind: "danger", text: "Disconnected · reconnecting…" };
  if (s.running) {
    const n = openSessions(s.sessions).length;
    return { kind: "working", text: `Factory running · ${n} ${n === 1 ? "intake" : "intakes"} open` };
  }
  return { kind: "dim", text: "Factory paused · waiting for your next prompt" };
}
