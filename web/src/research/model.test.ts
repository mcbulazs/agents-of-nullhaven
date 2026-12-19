import { describe, expect, it } from "vitest";
import type { ResearchNode } from "../proto";
import { defaultSelection, edges, layoutTree, nodeState, researchAction } from "./model";

const n = (id: string, cost: number, needs?: string[], later?: boolean): ResearchNode => ({ id, name: id.toUpperCase(), text: "", cost, needs, later });
// The catalog's order (internal/sim/research.go).
const TREE = [
  n("sorter_filters", 6),
  n("circuits", 8, ["sorter_filters"]),
  n("crystal_lens", 20, ["circuits"]),
  n("faster_belts_1", 8),
  n("recycler_2", 12, ["faster_belts_1"]),
  n("overflow_valve", 16, ["recycler_2"]),
  n("new_site", 60, ["crystal_lens", "overflow_valve"], true),
  n("expansion_1", 10),
  n("order_slot_4", 12, ["expansion_1"]),
];

describe("layoutTree", () => {
  it("matches Penpot's grid", () => {
    const at = Object.fromEntries(layoutTree(TREE).map((p) => [p.node.id, [p.col, p.row]]));
    expect(at).toEqual({
      sorter_filters: [0, 0],
      circuits: [1, 0],
      crystal_lens: [2, 0],
      faster_belts_1: [0, 1],
      recycler_2: [1, 1],
      overflow_valve: [2, 1],
      new_site: [3, 1],
      expansion_1: [0, 2],
      order_slot_4: [1, 2],
    });
  });
  it("two children of one parent take two rows", () => {
    const at = layoutTree([n("a", 1), n("b", 1, ["a"]), n("c", 1, ["a"]), n("d", 1)]).map((p) => [p.node.id, p.col, p.row]);
    expect(at).toEqual([["a", 0, 0], ["b", 1, 0], ["c", 1, 1], ["d", 0, 2]]);
  });
  it("edges follow needs", () => {
    expect(edges(layoutTree(TREE)).map((e) => `${e.from.node.id}>${e.to.node.id}`)).toContain("crystal_lens>new_site");
    expect(edges(layoutTree(TREE))).toHaveLength(7);
  });
});

describe("node state and action", () => {
  const unlocked = ["sorter_filters", "faster_belts_1"];
  it("states", () => {
    expect(nodeState(TREE[0]!, unlocked)).toBe("unlocked");
    expect(nodeState(TREE[1]!, unlocked)).toBe("available");
    expect(nodeState(TREE[2]!, unlocked)).toBe("locked");
    expect(nodeState(TREE[6]!, unlocked)).toBe("later");
  });
  it("button", () => {
    expect(researchAction(TREE[4]!, unlocked, 27, TREE)).toEqual({ ok: true, label: "Research · RP 12", why: "" });
    expect(researchAction(TREE[4]!, unlocked, 5, TREE).why).toBe("Needs 7 more RP: fill orders to earn it.");
    expect(researchAction(TREE[2]!, unlocked, 99, TREE).why).toBe("Research CIRCUITS first.");
    expect(researchAction(TREE[0]!, unlocked, 99, TREE)).toMatchObject({ ok: false, label: "Unlocked" });
    expect(researchAction(TREE[6]!, unlocked, 99, TREE).ok).toBe(false);
  });
  it("default selection", () => {
    expect(defaultSelection(TREE, [])).toBe("sorter_filters");
    expect(defaultSelection(TREE, unlocked)).toBe("circuits");
    expect(defaultSelection([], [])).toBeNull();
  });
});
