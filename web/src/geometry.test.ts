import { describe, expect, it } from "vitest";
import { cells, fits, frontCells, linePlacements, rotateLeft, rotateRight, size, type FloorLike } from "./geometry";

const floor = (w = 16, h = 12, occ: [number, number, number][] = []): FloorLike => ({
  w,
  h,
  cellIndex: new Map(occ.map(([x, y, id]) => [y * w + x, id])),
});

describe("size", () => {
  it("matches sim footprints", () => {
    expect(size("conveyor", "E")).toEqual([1, 1]);
    expect(size("smelter", "N")).toEqual([2, 2]);
    expect(size("recycler", "W")).toEqual([2, 2]);
    expect(size("dock", "N")).toEqual([2, 3]);
    expect(size("dock", "E")).toEqual([3, 2]);
    expect(size("dock", "S")).toEqual([2, 3]);
    expect(size("intake", "N")).toEqual([2, 1]);
    expect(size("intake", "E")).toEqual([1, 2]);
  });
  it("rotates", () => {
    expect(rotateRight("W")).toBe("N");
    expect(rotateLeft("N")).toBe("W");
  });
});

describe("cells and front", () => {
  it("lists a rotated dock row by row", () => {
    expect(cells({ kind: "dock", x: 3, y: 2, dir: "E" })).toEqual([
      [3, 2], [4, 2], [5, 2],
      [3, 3], [4, 3], [5, 3],
    ]);
  });
  it("front cells follow the facing", () => {
    expect(frontCells({ kind: "smelter", x: 6, y: 2, dir: "E" })).toEqual([[8, 2], [8, 3]]);
    expect(frontCells({ kind: "smelter", x: 6, y: 2, dir: "S" })).toEqual([[7, 4], [6, 4]]);
    expect(frontCells({ kind: "smelter", x: 6, y: 2, dir: "W" })).toEqual([[5, 3], [5, 2]]);
    expect(frontCells({ kind: "conveyor", x: 4, y: 4, dir: "N" })).toEqual([[4, 3]]);
  });
});

describe("fits", () => {
  it("accepts a free spot and the right/bottom edge", () => {
    expect(fits(floor(), { kind: "conveyor", x: 1, y: 3, dir: "E" })).toBeNull();
    expect(fits(floor(), { kind: "smelter", x: 14, y: 10, dir: "N" })).toBeNull();
  });
  it("refuses out of bounds", () => {
    expect(fits(floor(), { kind: "smelter", x: 15, y: 3, dir: "N" })).toBe("bounds");
    expect(fits(floor(), { kind: "dock", x: 13, y: 10, dir: "N" })).toBe("bounds");
    expect(fits(floor(), { kind: "dock", x: 14, y: 5, dir: "E" })).toBe("bounds");
    expect(fits(floor(), { kind: "conveyor", x: -1, y: 0, dir: "N" })).toBe("bounds");
    expect(fits(floor(), { kind: "conveyor", x: 2, y: 12, dir: "N" })).toBe("bounds");
  });
  it("reserves column 0 for intakes", () => {
    expect(fits(floor(), { kind: "conveyor", x: 0, y: 2, dir: "E" })).toBe("reserved");
    expect(fits(floor(), { kind: "intake", x: 0, y: 2, dir: "E" })).toBeNull();
  });
  it("refuses overlap but not with the ignored piece", () => {
    const f = floor(16, 12, [[5, 5, 7]]);
    expect(fits(f, { kind: "smelter", x: 4, y: 4, dir: "N" })).toBe("overlap");
    expect(fits(f, { kind: "smelter", x: 4, y: 4, dir: "N" }, 7)).toBeNull();
    expect(fits(f, { kind: "smelter", x: 4, y: 4, dir: "N" }, 8)).toBe("overlap");
  });
});

describe("linePlacements", () => {
  it("is one piece for a zero-length drag", () => {
    expect(linePlacements([4, 4], [4, 4], "S")).toEqual([{ x: 4, y: 4, dir: "S" }]);
  });
  it("runs along the dominant axis facing the drag", () => {
    expect(linePlacements([1, 8], [5, 9], "N").map((p) => [p.x, p.y, p.dir])).toEqual([
      [1, 8, "E"], [2, 8, "E"], [3, 8, "E"], [4, 8, "E"], [5, 8, "E"],
    ]);
    expect(linePlacements([3, 5], [3, 3], "E").map((p) => [p.x, p.y, p.dir])).toEqual([
      [3, 5, "N"], [3, 4, "N"], [3, 3, "N"],
    ]);
    expect(linePlacements([6, 2], [4, 2], "E").map((p) => p.dir)).toEqual(["W", "W", "W"]);
    expect(linePlacements([2, 2], [3, 6], "E").at(-1)).toEqual({ x: 2, y: 6, dir: "S" });
  });
});
