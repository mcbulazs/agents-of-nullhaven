import { describe, expect, it } from "vitest";
import type { Machine, Piece } from "../proto";
import {
  SMELTER_RECIPES,
  assemblerRecipes,
  recipeLock,
  formatCounts,
  machineChip,
  pieceChip,
  pieceRows,
  placePopover,
  recipesFor,
} from "./model";

// As the server's catalog sends them (internal/sim/tuning.go).
export const CATALOG = {
  recipes: [
    { name: "gear", in: { iron_plate: 2 }, out: { gear: 1 }, ticks: 30 },
    { name: "circuit", in: { iron_plate: 1, copper_wire: 2 }, out: { circuit: 1 }, ticks: 50, needs: "circuits" },
    { name: "lens", in: { crystal: 1, circuit: 1 }, out: { lens: 1 }, ticks: 80, needs: "crystal_lens" },
  ],
  prices: { gear: 20, circuit: 90, lens: 250 },
  tree: [{ id: "circuits", name: "Circuits", text: "", cost: 8 }],
};
const gear = recipesFor("assembler", "gear", CATALOG);
const circuit = recipesFor("assembler", "circuit", CATALOG);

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
  it("machine rows: rates at full power (Penpot screen 3 numbers at 25%)", () => {
    const p: Piece = { ...base, kind: "assembler", recipe: "gear", powered: true, machine: { in: { iron_plate: 3 }, out: { gear: 1 }, job: "gear", left: 15 } };
    expect(pieceRows(p, [], CATALOG)).toEqual([
      { label: "Input", value: "iron plates 40/min · enough", tone: "done" },
      { label: "Output", value: "20 gears/min", tone: "text" },
      { label: "Power", value: "powered · 100%", tone: "done" },
    ]);
    const slow = pieceRows({ ...p, powered: false }, [], CATALOG);
    expect(slow.map((r) => r.value)).toEqual(["iron plates 10/min · enough", "5 gears/min", "outside boiler range · 25%"]);
    expect(pieceChip({ ...p, powered: false }, [], CATALOG)).toEqual({ label: "slowed", tone: "working" });
    expect(formatCounts({})).toBe("empty");
  });
  it("machine rows: circuit inputs, short input, smelter by its ore", () => {
    const c: Piece = { ...base, kind: "assembler", recipe: "circuit", powered: true, machine: { in: { copper_wire: 1 }, out: {} } };
    expect(pieceRows(c, [], CATALOG)[0]).toEqual({ label: "Input", value: "iron plates 12/min · copper wires 24/min · short", tone: "working" });
    const sm: Piece = { ...base, kind: "smelter", powered: true, machine: { in: { copper_ore: 1 }, out: {} } };
    expect(pieceRows(sm, [], CATALOG)[1]!.value).toBe("30 copper wires/min");
    const empty: Piece = { ...base, kind: "smelter", machine: { in: {}, out: {} } };
    expect(pieceRows(empty, [], CATALOG)[0]!.value).toBe("iron or copper ore");
  });
  it("assembler recipes come from the catalog, priced and locked", () => {
    const rs = assemblerRecipes(CATALOG);
    expect(rs.map((r) => [r.name, r.label, r.price])).toEqual([["gear", "Gear", 20], ["circuit", "Circuit", 90], ["lens", "Lens", 250]]);
    expect(recipeLock(rs[0]!, [], CATALOG)).toBeNull();
    expect(recipeLock(rs[1]!, [], CATALOG)).toBe("Circuits");
    expect(recipeLock(rs[1]!, ["circuits"], CATALOG)).toBeNull();
    expect(recipeLock(rs[2]!, [], CATALOG)).toBe("crystal_lens");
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
