import { describe, expect, it } from "vitest";
import type { Ack, Command, Piece } from "../proto";
import { createCommander } from "./commander";

function setup() {
  const sent: Command[] = [];
  const pieces = new Map<number, Piece>();
  let next = 100;
  const fail = new Set<string>();
  const errors: string[] = [];
  const send = async (cmd: Command): Promise<Ack> => {
    sent.push(cmd);
    if (fail.has(cmd.type)) return { type: "ack", ok: false, error: `${cmd.type} failed` };
    if (cmd.type === "place") {
      const id = next++;
      pieces.set(id, { id, kind: cmd.kind, x: cmd.x, y: cmd.y, dir: cmd.dir, recipe: cmd.recipe });
      return { type: "ack", ok: true, id };
    }
    if (cmd.type === "remove") pieces.delete(cmd.id);
    if (cmd.type === "move") Object.assign(pieces.get(cmd.id)!, { x: cmd.x, y: cmd.y });
    if (cmd.type === "recipe") pieces.get(cmd.id)!.recipe = cmd.recipe;
    if (cmd.type === "filter") {
      const p = pieces.get(cmd.id)!;
      p.filter = [...(p.filter ?? ["", "", ""])];
      p.filter[cmd.out] = cmd.item;
    }
    return { type: "ack", ok: true };
  };
  const c = createCommander({ send, getPiece: (id) => pieces.get(id), onError: (m) => errors.push(m) });
  return { c, sent, pieces, fail, errors };
}
const place = (x: number): Command => ({ type: "place", kind: "conveyor", x, y: 3, dir: "E" });

describe("undo", () => {
  it("undoing a remove brings a splitter's filters back", async () => {
    const t = setup();
    await t.c.run([{ type: "place", kind: "splitter", x: 5, y: 5, dir: "E" }]); // id 100
    await t.c.run([{ type: "filter", id: 100, out: 0, item: "iron_ore" }]);
    await t.c.run([{ type: "remove", id: 100 }]);
    t.sent.length = 0;
    await t.c.undo();
    expect(t.sent).toEqual([
      { type: "place", kind: "splitter", x: 5, y: 5, dir: "E", recipe: undefined },
      { type: "filter", id: 101, out: 0, item: "iron_ore" },
    ]);
  });
  it("a filter goes back to the old one; research has no undo", async () => {
    const t = setup();
    await t.c.run([{ type: "place", kind: "splitter", x: 5, y: 5, dir: "E" }]); // id 100
    await t.c.run([{ type: "filter", id: 100, out: 2, item: "coal" }]);
    await t.c.run([{ type: "research", node: "circuits" }]);
    t.sent.length = 0;
    await t.c.undo();
    expect(t.sent).toEqual([{ type: "filter", id: 100, out: 2, item: "" }]);
  });
  it("place -> remove with the acked id", async () => {
    const t = setup();
    await t.c.run([place(2)]);
    t.sent.length = 0;
    await t.c.undo();
    expect(t.sent).toEqual([{ type: "remove", id: 100 }]);
    expect(await t.c.undo()).toBe(false);
  });
  it("a drag run is one step", async () => {
    const t = setup();
    await t.c.run([place(2), place(3), place(4)]);
    expect(t.c.depth()).toBe(1);
    t.sent.length = 0;
    await t.c.undo();
    expect(t.sent.map((c) => c.type === "remove" && c.id)).toEqual([102, 101, 100]);
    expect(t.pieces.size).toBe(0);
  });
  it("remove -> place the old piece, and remaps old ids for earlier entries", async () => {
    const t = setup();
    await t.c.run([{ type: "place", kind: "assembler", x: 5, y: 5, dir: "N", recipe: "gear" }]); // id 100
    await t.c.run([{ type: "remove", id: 100 }]);
    t.sent.length = 0;
    await t.c.undo(); // re-places as 101
    expect(t.sent).toEqual([{ type: "place", kind: "assembler", x: 5, y: 5, dir: "N", recipe: "gear" }]);
    t.sent.length = 0;
    await t.c.undo(); // the original place entry: remove id 100 -> 101
    expect(t.sent).toEqual([{ type: "remove", id: 101 }]);
  });
  it("rotate -> three rotates", async () => {
    const t = setup();
    await t.c.run([place(2)]);
    await t.c.run([{ type: "rotate", id: 100 }]);
    t.sent.length = 0;
    await t.c.undo();
    expect(t.sent).toEqual([1, 2, 3].map(() => ({ type: "rotate", id: 100 })));
  });
  it("a move onto its own cell or the same recipe again leaves no undo step", async () => {
    const t = setup();
    await t.c.run([{ type: "place", kind: "assembler", x: 5, y: 5, dir: "N", recipe: "gear" }]);
    const depth = t.c.depth();
    await t.c.run([{ type: "move", id: 100, x: 5, y: 5 }]);
    await t.c.run([{ type: "recipe", id: 100, recipe: "gear" }]);
    expect(t.c.depth()).toBe(depth);
  });
  it("move and recipe go back", async () => {
    const t = setup();
    await t.c.run([{ type: "place", kind: "assembler", x: 5, y: 5, dir: "N", recipe: "gear" }]);
    await t.c.run([{ type: "move", id: 100, x: 8, y: 8 }]);
    await t.c.run([{ type: "recipe", id: 100, recipe: "circuit" }]);
    t.sent.length = 0;
    await t.c.undo();
    await t.c.undo();
    expect(t.sent).toEqual([
      { type: "recipe", id: 100, recipe: "gear" },
      { type: "move", id: 100, x: 5, y: 5 },
    ]);
  });
  it("failed commands are not recorded and report once", async () => {
    const t = setup();
    t.fail.add("place");
    await t.c.run([place(2), place(3)]);
    expect(t.c.depth()).toBe(0);
    expect(t.errors).toEqual(["place failed"]);
  });
  it("a failing undo reports and drops the entry", async () => {
    const t = setup();
    await t.c.run([place(2)]);
    t.fail.add("remove");
    await t.c.undo();
    expect(t.errors).toEqual(["remove failed"]);
    expect(t.c.depth()).toBe(0);
  });
  it("queues operations so a fast undo sees the previous step", async () => {
    const t = setup();
    await t.c.run([place(2)]);
    const r = t.c.run([{ type: "remove", id: 100 }]);
    const u = t.c.undo(); // not awaited in between
    await Promise.all([r, u]);
    expect(t.pieces.size).toBe(1);
  });
  it("caps the stack", async () => {
    const t = setup();
    for (let i = 0; i < 60; i++) await t.c.run([place(i)]);
    expect(t.c.depth()).toBe(50);
  });
});
