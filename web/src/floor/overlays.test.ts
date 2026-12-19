import { describe, expect, it } from "vitest";
import type { Piece } from "../proto";
import { cells } from "../geometry";
import { clogged, clogText, viewSize } from "./overlays";

function world(ps: Piece[], w = 16, h = 12) {
  const pieces = new Map(ps.map((p) => [p.id, p]));
  const cellIndex = new Map<number, number>();
  for (const p of ps) for (const [x, y] of cells(p)) cellIndex.set(y * w + x, p.id);
  const catalog = { costs: {}, prices: {}, tree: [], recipes: [{ name: "gear", in: { iron_plate: 2 }, out: { gear: 1 }, ticks: 30 }] };
  return { pieces, cellIndex, w, h, catalog };
}
const belt = (o: Partial<Piece> = {}): Piece => ({ id: 1, kind: "conveyor", x: 4, y: 4, dir: "E", stuck: 20, items: [{ item: "slag", pos: 1000 }], ...o });

describe("clogs", () => {
  it("only full-time stuck belts with items", () => {
    expect(clogged(belt())).toBe(true);
    expect(clogged(belt({ stuck: 19 }))).toBe(false);
    expect(clogged(belt({ items: [] }))).toBe(false);
  });
  it("says what the front item waits on", () => {
    expect(clogText(belt(), world([belt()]))).toBe("Belt clogged · nothing ahead takes it");
    const rec: Piece = { id: 2, kind: "recycler", x: 5, y: 4, dir: "E", machine: { in: { slag: 10 }, out: {} } };
    expect(clogText(belt(), world([belt(), rec]))).toBe("Belt clogged · recycler full");
    const asm: Piece = { id: 3, kind: "assembler", x: 5, y: 3, dir: "E", recipe: "gear" };
    expect(clogText(belt({ items: [{ item: "copper_wire", pos: 1000 }] }), world([belt(), asm]))).toBe("Belt clogged · assembler doesn't take copper wire");
    const dock: Piece = { id: 5, kind: "dock", x: 5, y: 3, dir: "E" };
    expect(clogText(belt(), world([belt(), dock]))).toBe("Belt clogged · dock doesn't take slag");
    const back: Piece = { id: 4, kind: "conveyor", x: 5, y: 4, dir: "W" };
    expect(clogText(belt(), world([belt(), back]))).toBe("Belt clogged · belt ahead faces it");
  });
});

describe("viewSize", () => {
  it("shows the locked strip until Expansion I", () => {
    expect(viewSize({ w: 16, h: 12, research: [] })).toEqual({ locked: true });
    expect(viewSize({ w: 20, h: 16, research: ["expansion_1"] })).toEqual({ locked: false });
  });
});
