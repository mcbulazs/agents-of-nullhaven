import { describe, expect, it } from "vitest";
import { beltItemPoint, cellAt, CELL, chevronPhase, intakeLabelPos, rotLocal } from "./layout";

describe("cellAt", () => {
  const rect = { left: 100, top: 50, width: 768, height: 576 };
  it("maps unscaled points", () => {
    expect(cellAt(rect, 100, 50, 16, 12)).toEqual({ x: 0, y: 0 });
    expect(cellAt(rect, 100 + 48 * 3 + 5, 50 + 48 * 2 + 47, 16, 12)).toEqual({ x: 3, y: 2 });
  });
  it("accounts for CSS scaling", () => {
    const half = { left: 0, top: 0, width: 384, height: 288 };
    expect(cellAt(half, 24, 24, 16, 12)).toEqual({ x: 1, y: 1 });
    expect(cellAt(half, 383, 287, 16, 12)).toEqual({ x: 15, y: 11 });
  });
  it("returns null outside or degenerate", () => {
    expect(cellAt(rect, 99, 60, 16, 12)).toBeNull();
    expect(cellAt(rect, 100 + 768, 60, 16, 12)).toBeNull();
    expect(cellAt({ ...rect, width: 0 }, 100, 60, 16, 12)).toBeNull();
  });
});

describe("beltItemPoint", () => {
  it("runs back to front in each direction", () => {
    const c = CELL / 2;
    expect(beltItemPoint("E", 2, 3, 0)).toEqual([2 * CELL, 3 * CELL + c]);
    expect(beltItemPoint("E", 2, 3, 1000)).toEqual([3 * CELL, 3 * CELL + c]);
    expect(beltItemPoint("W", 2, 3, 0)).toEqual([3 * CELL, 3 * CELL + c]);
    expect(beltItemPoint("N", 2, 3, 500)).toEqual([2 * CELL + c, 3 * CELL + c]);
    expect(beltItemPoint("N", 2, 3, 0)[1]).toBe(4 * CELL);
    expect(beltItemPoint("S", 2, 3, 1000)[1]).toBe(4 * CELL);
  });
});

describe("rotLocal", () => {
  it("turns the front (up) to the facing direction", () => {
    expect(rotLocal("E", 0, -1)).toEqual([1, 0]);
    expect(rotLocal("S", 0, -1)).toEqual([0, 1]);
    expect(rotLocal("W", 0, -1)).toEqual([-1, 0]);
    expect(rotLocal("E", -1, 0)).toEqual([0, -1]); // left of east is north
  });
});

describe("chevronPhase", () => {
  it("stays in [0,1)", () => {
    for (const t of [0, 13, 999, 123456]) {
      const p = chevronPhase(t, 1.25, 3);
      expect(p).toBeGreaterThanOrEqual(0);
      expect(p).toBeLessThan(1);
    }
  });
});

describe("intakeLabelPos", () => {
  it("sits right of the intake on its top row, even in the first row", () => {
    expect(intakeLabelPos(0, 0, 1)).toEqual([CELL + 4, 2]);
    expect(intakeLabelPos(0, 2, 1)).toEqual([CELL + 4, 2 * CELL + 2]);
  });
});
