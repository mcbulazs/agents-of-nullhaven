import { describe, expect, it } from "vitest";
import type { Piece } from "../proto";
import { boilerChip, boilerRows, dockRows, machinesInArea, recyclerChip, recyclerRows, splitterBlocked, storageChip, storageRows } from "./panels";

const at = (o: Partial<Piece>): Piece => ({ id: 1, kind: "conveyor", x: 0, y: 0, dir: "E", ...o });

describe("boiler", () => {
  const b = at({ id: 9, kind: "boiler", x: 5, y: 5, fuel: { coal: 3, burn: 42, lit: true } });
  it("powers machines with a cell within 2 cells, not 3", () => {
    const near = at({ id: 2, kind: "smelter", x: 8, y: 5 }); // its left column x=8 is 2 right of the boiler's x=6
    const far = at({ id: 3, kind: "smelter", x: 9, y: 5 });
    const belt = at({ id: 4, kind: "conveyor", x: 7, y: 7 });
    expect(machinesInArea(b, [b, near, far, belt])).toBe(1);
    // the area is (3..8, 3..8): a 2×2 at (2,2) reaches into it at (3,3), one at (1,1) does not
    expect(machinesInArea(b, [at({ id: 5, kind: "assembler", x: 2, y: 2 })])).toBe(1);
    expect(machinesInArea(b, [at({ id: 5, kind: "assembler", x: 1, y: 1 })])).toBe(0);
  });
  it("rows and chip", () => {
    expect(boilerChip(b)).toEqual({ label: "lit", tone: "working" });
    expect(boilerChip(at({ kind: "boiler" }))).toEqual({ label: "out of coal", tone: "danger" });
    expect(boilerRows(b, []).map((r) => r.value)).toEqual(["3 / 10", "4.2 s left", "1 coal / 10 s", "0 machines"]);
    expect(boilerRows(at({ kind: "boiler" }), [])[3]!.value).toBe("nothing (0 in reach)");
  });
});

describe("recycler, storage, dock", () => {
  it("recycler", () => {
    const r = at({ kind: "recycler", powered: true, machine: { in: { slag: 10 }, out: {}, job: "recycle" } });
    expect(recyclerChip(r).label).toBe("working");
    expect(recyclerChip({ ...r, powered: false }).label).toBe("slowed");
    expect(recyclerChip(at({ kind: "recycler", machine: { in: {}, out: {} } })).label).toBe("no slag");
    expect(recyclerRows(r, []).map((x) => x.value)).toEqual(["10 / 10", "up to 60 slag/min · ₵1 each", "powered · 100%"]);
    expect(recyclerRows({ ...r, powered: false }, ["recycler_2"]).map((x) => x.value)).toEqual([
      "10 / 10",
      "up to 15 slag/min · ₵1 each",
      "1 iron ore per 2 slag",
      "outside boiler range · 25%",
    ]);
  });
  it("storage", () => {
    const s = at({ kind: "storage", store: ["gear", "iron_ore", "gear"] });
    expect(storageChip(s).label).toBe("3 / 50");
    expect(storageRows(s).map((x) => x.value)).toEqual(["gear 2 · iron ore 1", "gear"]);
    expect(storageRows(at({ kind: "storage" }))[1]!.value).toBe("—");
  });
  it("dock is worth its stock", () => {
    expect(dockRows(at({ kind: "dock", stock: { gear: 3 } }), { gear: 20 })[1]!.value).toBe("at the next Stop · ₵60");
  });
});

describe("splitter blocked", () => {
  it("only when every output is filtered for something else", () => {
    expect(splitterBlocked(at({ kind: "splitter", hold: "slag", filter: ["iron_ore", "copper_ore", "coal"] }))).toBe("blocked: no output takes slag");
    expect(splitterBlocked(at({ kind: "splitter", hold: "slag", filter: ["iron_ore", "", "coal"] }))).toBe("");
    expect(splitterBlocked(at({ kind: "splitter", hold: "coal", filter: ["iron_ore", "copper_ore", "coal"] }))).toBe("");
    expect(splitterBlocked(at({ kind: "splitter", hold: "slag" }))).toBe("");
  });
});
