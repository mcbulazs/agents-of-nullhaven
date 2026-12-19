// Pure turn report model: what the done popover shows for a Report.
import type { Calls, ItemName, OrderResult, Report } from "../proto";
import { amountText, fmtElapsed, fmtNum, ITEM_LABEL } from "./model";

export interface ReportRow {
  label: string; // "Edit / Write"
  calls: number;
  gave: string; // "+54 iron ore", or "" when the group's item is shown on another row
  item?: ItemName;
}

export interface ReportLine {
  text: string;
  tone: "done" | "working" | "dim";
}

export interface ReportView {
  title: string; // "TURN REPORT · 03:12"
  headline: string;
  rows: ReportRow[];
  shipped: string; // "31 gears · 6 circuits", or "nothing reached a dock"
  shipCredits: string; // "₵ 620", or ""
  orders: ReportLine[];
  gained: string; // "+₵ 770 · +RP 6"
}

const GROUPS: { key: keyof Calls; label: string; item?: ItemName }[] = [
  { key: "edit", label: "Edit / Write", item: "iron_ore" },
  { key: "read", label: "Read / Grep", item: "copper_ore" },
  { key: "bash", label: "Bash", item: "coal" },
  { key: "web", label: "Web & agents", item: "crystal" },
  { key: "other", label: "Other tools", item: "copper_ore" },
  { key: "failed", label: "Failed calls", item: "slag" },
];

function orderName(r: OrderResult): string {
  const o = r.order;
  return `${o.kind === "recycle" ? "Recycle" : "Ship"} ${amountText(o.item, o.target)}`;
}

export function orderLine(r: OrderResult): ReportLine {
  const o = r.order;
  const now = Math.min(o.progress, o.target);
  if (r.paid) return { text: `${orderName(r)} · ${fmtNum(r.before)} → ${fmtNum(o.target)} · complete!`, tone: "done" };
  if (r.expired) return { text: `${orderName(r)} · expired at ${fmtNum(now)} / ${fmtNum(o.target)}`, tone: "dim" };
  return { text: `${orderName(r)} · ${fmtNum(r.before)} → ${fmtNum(now)}`, tone: "working" };
}

export function reportView(r: Report): ReportView {
  const calls = r.calls ?? {};
  const gave = r.gave ?? {};
  const shownItems = new Set<ItemName>();
  const rows: ReportRow[] = [];
  for (const g of GROUPS) {
    const n = calls[g.key] ?? 0;
    if (n <= 0) continue;
    let text = "";
    // Read and other tools both give copper ore: its total goes on the first of them.
    if (g.item && !shownItems.has(g.item) && (gave[g.item] ?? 0) > 0) {
      shownItems.add(g.item);
      text = `+${fmtNum(gave[g.item])} ${ITEM_LABEL[g.item]}`;
    }
    rows.push({ label: g.label, calls: n, gave: text, item: text ? g.item : undefined });
  }
  const shippedParts = (Object.entries(r.shipped ?? {}) as [ItemName, number][]).filter(([, n]) => n > 0).map(([it, n]) => amountText(it, n));
  const credits = (r.ship_credits ?? 0) + (r.settled?.credits ?? 0);
  const rp = r.settled?.rp ?? 0;
  const results = (r.settled?.orders ?? []).filter((o) => o.paid || o.expired || o.order.progress > o.before);
  return {
    title: r.duration_ms > 0 ? `TURN REPORT · ${fmtElapsed(r.duration_ms)}` : "TURN REPORT",
    headline: r.headline,
    rows,
    shipped: shippedParts.length ? shippedParts.join(" · ") : "nothing reached a dock",
    shipCredits: r.ship_credits > 0 ? `₵ ${fmtNum(r.ship_credits)}` : "",
    orders: results.map(orderLine),
    gained: [credits > 0 ? `+₵ ${fmtNum(credits)}` : "", rp > 0 ? `+RP ${fmtNum(rp)}` : ""].filter(Boolean).join(" · "),
  };
}
