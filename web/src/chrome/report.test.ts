import { describe, expect, it } from "vitest";
import type { Order, Report } from "../proto";
import { reportView } from "./report";

const order = (o: Partial<Order>): Order => ({ id: 1, kind: "ship", item: "gear", target: 30, progress: 30, turns: 2, credits: 400, rp: 6, ...o });
const report = (r: Partial<Report>): Report => ({
  session: "s",
  duration_ms: 192_000,
  calls: { edit: 18, read: 14, bash: 8, failed: 2 },
  gave: { iron_ore: 54, copper_ore: 28, coal: 16, slag: 4 },
  shipped: { gear: 31, circuit: 6 },
  ship_credits: 620,
  settled: { orders: null, credits: 0, rp: 0 },
  credits: 1840,
  rp: 27,
  headline: "42 tool calls became 31 gears.",
  ...r,
});

describe("reportView", () => {
  it("matches Penpot's done screen", () => {
    const v = reportView(report({ settled: { orders: [{ order: order({}), before: 18, paid: true, expired: false }], credits: 400, rp: 6 } }));
    expect(v.title).toBe("TURN REPORT · 03:12");
    expect(v.headline).toBe("42 tool calls became 31 gears.");
    expect(v.rows).toEqual([
      { label: "Edit / Write", calls: 18, gave: "+54 iron ore", item: "iron_ore" },
      { label: "Read / Grep", calls: 14, gave: "+28 copper ore", item: "copper_ore" },
      { label: "Bash", calls: 8, gave: "+16 coal", item: "coal" },
      { label: "Failed calls", calls: 2, gave: "+4 slag", item: "slag" },
    ]);
    expect(v.shipped).toBe("31 gears · 6 circuits");
    expect(v.shipCredits).toBe("₵ 620");
    expect(v.orders).toEqual([{ text: "Ship 30 gears · 18 → 30 · complete!", tone: "done" }]);
    expect(v.gained).toBe("+₵ 1,020 · +RP 6");
  });
  it("copper from other tools goes on one row only", () => {
    const v = reportView(report({ calls: { read: 2, other: 3 }, gave: { copper_ore: 10 } }));
    expect(v.rows.map((r) => r.gave)).toEqual(["+10 copper ore", ""]);
    const w = reportView(report({ calls: { other: 3 }, gave: { copper_ore: 6 } }));
    expect(w.rows).toEqual([{ label: "Other tools", calls: 3, gave: "+6 copper ore", item: "copper_ore" }]);
  });
  it("mass nouns stay singular", () => {
    expect(reportView(report({ shipped: { coal: 4, iron_ore: 2, copper_wire: 3 } })).shipped).toBe("4 coal · 2 iron ore · 3 copper wire");
  });
  it("lenses", () => {
    expect(reportView(report({ shipped: { lens: 2 } })).shipped).toBe("2 lenses");
  });
  it("nothing shipped, no duration", () => {
    const v = reportView(report({ duration_ms: 0, shipped: {}, ship_credits: 0 }));
    expect(v.title).toBe("TURN REPORT");
    expect(v.shipped).toBe("nothing reached a dock");
    expect(v.shipCredits).toBe("");
    expect(v.gained).toBe("");
  });
  it("orders: progressed, expired, untouched left out", () => {
    const v = reportView(
      report({
        settled: {
          orders: [
            { order: order({ id: 1, progress: 12 }), before: 4, paid: false, expired: false },
            { order: order({ id: 2, item: "circuit", target: 12, progress: 5 }), before: 5, paid: false, expired: true },
            { order: order({ id: 3, kind: "recycle", item: "slag", target: 50, progress: 20 }), before: 20, paid: false, expired: false },
          ],
          credits: 0,
          rp: 0,
        },
      }),
    );
    expect(v.orders).toEqual([
      { text: "Ship 30 gears · 4 → 12", tone: "working" },
      { text: "Ship 12 circuits · expired at 5 / 12", tone: "dim" },
    ]);
  });
});
