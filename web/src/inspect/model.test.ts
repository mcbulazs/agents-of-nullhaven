import { describe, expect, it } from "vitest";
import type { Machine, Piece } from "../proto";
import {
  ASSEMBLER_RECIPES,
  SMELTER_RECIPES,
  formatCounts,
  machineChip,
  pieceChip,
  pieceRows,
  placePopover,
  recipesFor,
} from "./model";

const gear = recipesFor("assembler", "gear");
const circuit = recipesFor("assembler", "circuit");

describe("machine chip", () => {
  it("working while a job runs", () => {
    const m: Machine = { in: {}, out: {}, job: "gear", left: 12 };
    expect(machineChip(m, gear)).toEqual({ label: "working", tone: "working" });
  });
  it("idle without a machine or with empty buffers", () => {
    expect(machineChip(undefined, gear).label).toBe("idle");
    expect(machineChip({ in: {}, out: {} }, gear).label).toBe("idle");
  });
  it("waiting for input when some input is short", () => {
    expect(machineChip({ in: { iron_plate: 1 }, out: {} }, gear)).toEqual({ label: "waiting for input", tone: "dim" });
    expect(machineChip({ in: { iron_plate: 1 }, out: {} }, circuit).label).toBe("waiting for input");
  });
  it("output blocked when inputs are there but the out buffer holds two batches", () => {
    const m: Machine = { in: { iron_plate: 2 }, out: { gear: 2 } };
    expect(machineChip(m, gear)).toEqual({ label: "output blocked", tone: "danger" });
    // one batch waiting still leaves room for another (canStart: out + n > 2n)
    expect(machineChip({ in: { iron_plate: 2 }, out: { gear: 1 } }, gear).label).not.toBe("output blocked");
  });
  it("smelter: blocked only for the recipe whose inputs exist", () => {
    const m: Machine = { in: { iron_ore: 1 }, out: { iron_plate: 2 } };
    expect(machineChip(m, SMELTER_RECIPES).label).toBe("output blocked");
    expect(machineChip({ in: { copper_ore: 1 }, out: { iron_plate: 2 } }, SMELTER_RECIPES).label).toBe("waiting for input");
  });
});

describe("piece chips and rows", () => {
  const base = { id: 1, x: 1, y: 1, dir: "E" } as const;
  it("dock, conveyor, recycler", () => {
    expect(pieceChip({ ...base, kind: "dock", stock: { gear: 3, circuit: 1 } }, [])?.label).toBe("hold: 4 items");
    expect(pieceChip({ ...base, kind: "conveyor" }, [])?.label).toBe("empty");
    expect(pieceChip({ ...base, kind: "recycler" }, [])?.label).toBe("works in P4");
  });
  it("intake from its session", () => {
    const p: Piece = { ...base, kind: "intake", session: "s" };
    const s = { id: "s", open: true, ended: false, queue: 4, turn: {}, machine: "laptop", project: "demo", opened_at: 0 };
    expect(pieceChip(p, [s])?.label).toBe("open · queue 4");
    expect(pieceRows(p, [s])[0]!.value).toBe("laptop · demo");
  });
  it("machine rows", () => {
    const p: Piece = { ...base, kind: "assembler", recipe: "gear", machine: { in: { iron_plate: 3 }, out: { gear: 1 }, job: "gear", left: 15 } };
    expect(pieceRows(p, [])).toEqual([
      { label: "Input", value: "iron plate 3" },
      { label: "Output", value: "gear 1" },
      { label: "Progress", value: "gear · 1.5 s left" },
    ]);
    expect(formatCounts({})).toBe("empty");
  });
  it("recipes come from the sim definitions", () => {
    expect(ASSEMBLER_RECIPES.map((r) => r.name)).toEqual(["gear", "circuit"]);
    expect(recipesFor("conveyor")).toEqual([]);
  });
});

describe("placePopover", () => {
  const pop = { w: 320, h: 330 };
  const bounds = { w: 1000, h: 700 };
  const anchor = { left: 100, top: 100, width: 96, height: 96 };
  it("goes to the right when it fits", () => {
    expect(placePopover(anchor, pop, bounds, 12)).toEqual({ left: 208, top: 100 });
  });
  it("goes left when the right overflows", () => {
    const a = { left: 800, top: 100, width: 96, height: 96 };
    expect(placePopover(a, pop, bounds, 12)).toEqual({ left: 468, top: 100 });
  });
  it("clamps vertically at the bottom", () => {
    const a = { left: 100, top: 600, width: 96, height: 96 };
    expect(placePopover(a, pop, bounds, 12).top).toBe(370);
  });
  it("goes below or above when neither side fits", () => {
    const narrow = { w: 400, h: 800 };
    const a = { left: 150, top: 100, width: 96, height: 96 };
    expect(placePopover(a, pop, narrow, 12)).toEqual({ left: 80, top: 208 });
    const low = { left: 150, top: 600, width: 96, height: 96 };
    expect(placePopover(low, pop, narrow, 12).top).toBe(258);
  });
  it("stays on screen even when bigger than the bounds", () => {
    expect(placePopover(anchor, pop, { w: 200, h: 200 })).toEqual({ left: 0, top: 0 });
  });
});
