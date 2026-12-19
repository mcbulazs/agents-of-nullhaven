import { describe, expect, it } from "vitest";
import { itemColors, itemNames } from "./theme";

describe("theme", () => {
  it("has a colour for every item", () => {
    expect(Object.keys(itemColors).sort()).toEqual([...itemNames].sort());
    for (const c of Object.values(itemColors)) expect(c).toMatch(/^#[0-9A-F]{6}$/);
  });
});
