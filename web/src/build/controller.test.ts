import { describe, expect, it } from "vitest";
import { beginDrag, cancel, priceGhosts, endMove, ghosts, initialBuild, moveGhosts, pickTool, rotateGhost, runDir, select, startMove, toolForKey } from "./controller";

const world = (occupied: [number, number][] = [], w = 16, h = 12) => ({
  w,
  h,
  cellIndex: new Map(occupied.map(([x, y]) => [y * w + x, 1] as [number, number])),
});

describe("tool selection", () => {
  it("picks, toggles off, and clears selection", () => {
    let s = select(initialBuild, 7);
    s = pickTool(s, "smelter");
    expect(s.tool).toBe("smelter");
    expect(s.selected).toBeNull();
    expect(pickTool(s, "smelter").tool).toBeNull();
    expect(pickTool(s, "conveyor").tool).toBe("conveyor");
  });
  it("maps keys 1-9", () => {
    expect(toolForKey("1")).toBe("conveyor");
    expect(toolForKey("9")).toBe("dock");
    expect(toolForKey("0")).toBeNull();
    expect(toolForKey("r")).toBeNull();
  });
  it("Esc cancels drag, then tool, then selection", () => {
    let s = beginDrag(pickTool(initialBuild, "conveyor"), { x: 2, y: 2 });
    expect(s.drag).not.toBeNull();
    s = cancel(s);
    expect(s.drag).toBeNull();
    expect(s.tool).toBe("conveyor");
    s = cancel(s);
    expect(s.tool).toBeNull();
    s = select(s, 3);
    expect(cancel(s).selected).toBeNull();
  });
  it("rotates the ghost only with a tool", () => {
    expect(rotateGhost(initialBuild)).toBe(initialBuild);
    let s = pickTool(initialBuild, "smelter");
    expect(s.dir).toBe("E");
    s = rotateGhost(s);
    expect(s.dir).toBe("S");
  });
  it("only conveyors drag", () => {
    const s = beginDrag(pickTool(initialBuild, "smelter"), { x: 2, y: 2 });
    expect(s.drag).toBeNull();
  });
});

describe("ghosts", () => {
  it("is empty without tool or hover", () => {
    expect(ghosts(initialBuild, world(), { x: 3, y: 3 })).toEqual([]);
    expect(ghosts(pickTool(initialBuild, "smelter"), world(), null)).toEqual([]);
  });
  it("marks a single piece fit or not", () => {
    const s = pickTool(initialBuild, "smelter");
    expect(ghosts(s, world(), { x: 3, y: 3 })[0]!.ok).toBe(true);
    expect(ghosts(s, world(), { x: 15, y: 3 })[0]!.ok).toBe(false); // 2 wide out of bounds
    expect(ghosts(s, world(), { x: 0, y: 3 })[0]!.ok).toBe(false); // reserved column
    expect(ghosts(s, world([[4, 4]]), { x: 3, y: 3 })[0]!.ok).toBe(false); // overlap
  });
  it("shows a drag run with per-cell fit", () => {
    const s = beginDrag(pickTool(initialBuild, "conveyor"), { x: 2, y: 3 });
    const g = ghosts(s, world([[4, 3]]), { x: 6, y: 3 });
    expect(g.map((p) => [p.x, p.y, p.dir, p.ok])).toEqual([
      [2, 3, "E", true],
      [3, 3, "E", true],
      [4, 3, "E", false],
      [5, 3, "E", true],
      [6, 3, "E", true],
    ]);
    expect(runDir(g, "N")).toBe("E");
  });
  it("a vertical drag faces down; a one-cell run keeps the ghost dir", () => {
    const s = beginDrag(pickTool(initialBuild, "conveyor"), { x: 3, y: 4 });
    const g = ghosts(s, world(), { x: 3, y: 6 });
    expect(g.map((p) => p.dir)).toEqual(["S", "S", "S"]);
    const one = ghosts(s, world(), { x: 3, y: 4 });
    expect(runDir(one, "W")).toBe("W");
  });
});

describe("move mode", () => {
  const piece = { id: 7, kind: "smelter" as const, dir: "E" as const };
  it("starts only with a selection and no tool", () => {
    expect(startMove(initialBuild).moving).toBeNull();
    expect(startMove(select(initialBuild, 7)).moving).toBe(7);
    expect(startMove({ ...select(initialBuild, 7), tool: "conveyor" }).moving).toBeNull();
  });
  it("Esc leaves move mode first, then deselects; selecting or picking a tool ends it", () => {
    let s = startMove(select(initialBuild, 7));
    s = cancel(s);
    expect(s).toMatchObject({ moving: null, selected: 7 });
    expect(cancel(s).selected).toBeNull();
    expect(select(startMove(select(initialBuild, 7)), 8).moving).toBeNull();
    expect(pickTool(startMove(select(initialBuild, 7)), "dock").moving).toBeNull();
    expect(endMove(startMove(select(initialBuild, 7))).moving).toBeNull();
  });
  it("ghost keeps kind and dir, follows hover, ignores the piece's own cells", () => {
    const s = startMove(select(initialBuild, 7));
    // the smelter itself sits at (5,5) (2x2 facing E): overlapping its own old cells is fine
    const w = world([[5, 5], [6, 5], [5, 6], [6, 6]]);
    expect(moveGhosts(s, w, piece, { x: 6, y: 5 })).toEqual([{ kind: "smelter", x: 6, y: 5, dir: "E", ok: false }]); // cells belong to piece 1 here
    const w2 = { ...w, cellIndex: new Map([...w.cellIndex].map(([k]) => [k, 7] as [number, number])) };
    expect(moveGhosts(s, w2, piece, { x: 6, y: 5 })[0]!.ok).toBe(true);
    expect(moveGhosts(s, w2, piece, { x: 15, y: 5 })[0]!.ok).toBe(false); // out of bounds
    expect(moveGhosts(s, w2, piece, { x: 0, y: 5 })[0]!.ok).toBe(false); // reserved column
    expect(moveGhosts(s, w2, piece, null)).toEqual([]);
    expect(moveGhosts(initialBuild, w2, piece, { x: 6, y: 5 })).toEqual([]);
  });
});

describe("priceGhosts", () => {
  const g = (kind: "smelter" | "conveyor", ok = true) => ({ kind, x: 0, y: 0, dir: "E" as const, ok });
  it("marks what the credits can't cover, in order", () => {
    const out = priceGhosts([g("smelter"), g("smelter"), g("conveyor")], { smelter: 40 }, 50);
    expect(out.map((x) => [x.ok, x.note])).toEqual([[true, undefined], [false, "₵40 needed"], [true, undefined]]);
  });
  it("leaves misfits and free pieces alone", () => {
    const bad = g("smelter", false);
    expect(priceGhosts([bad], { smelter: 40 }, 0)[0]).toBe(bad);
    expect(priceGhosts([g("conveyor")], {}, 0)[0]!.ok).toBe(true);
  });
});
