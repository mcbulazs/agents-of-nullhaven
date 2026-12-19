// Pure helpers for what the floor draws on top: clogged belts and why, the locked expansion.
import type { ItemName, Piece } from "../proto";
import { dirVec, frontCells } from "../geometry";
import { itemNames } from "../theme";
import type { FactoryState } from "../state";

/** Copied from internal/sim/tuning.go: a belt's front item stuck this many ticks (2 s) counts as clogged. */
export const CLOG_TICKS = 20;
/** Copied from internal/sim/tuning.go: the floor after Expansion I. */
export const EXPAND_W = 20;
export const EXPAND_H = 16;
export const EXPANSION_1 = "expansion_1";

export function clogged(p: Piece): boolean {
  return p.kind === "conveyor" && (p.stuck ?? 0) >= CLOG_TICKS && !!p.items?.length;
}

const NAME: Partial<Record<Piece["kind"], string>> = { conveyor: "belt" };
const label = (it: ItemName) => it.replace(/_/g, " ");

/** What a machine takes in (with the recipe it is set to), or null if it takes anything. */
function takes(p: Piece, recipes: FactoryState["catalog"]["recipes"]): ItemName[] | null {
  switch (p.kind) {
    case "smelter":
      return ["iron_ore", "copper_ore"];
    case "assembler":
      return Object.keys(recipes.find((r) => r.name === p.recipe)?.in ?? {}) as ItemName[];
    case "recycler":
      return ["slag"];
    case "boiler":
      return ["coal"];
    case "dock":
      return itemNames.filter((i) => i !== "slag"); // a dock never fills, it only refuses slag
    default:
      return null;
  }
}

/** "Belt clogged · recycler full": what the front item of a clogged belt is waiting on. */
export function clogText(p: Piece, s: Pick<FactoryState, "pieces" | "cellIndex" | "w" | "h" | "catalog">): string {
  const item = p.items?.[0]?.item;
  const [[fx, fy]] = frontCells(p) as [[number, number]];
  const ahead = fx >= 0 && fy >= 0 && fx < s.w && fy < s.h ? s.pieces.get(s.cellIndex.get(fy * s.w + fx) ?? -1) : undefined;
  let why: string;
  if (!ahead) why = "nothing ahead takes it";
  else if (ahead.kind === "conveyor") {
    const [dx, dy] = dirVec(ahead.dir);
    const [px, py] = dirVec(p.dir);
    why = dx === -px && dy === -py ? "belt ahead faces it" : "jam ahead";
  } else if (ahead.kind === "splitter") why = "splitter can't pass it on";
  else if (ahead.kind === "merger") why = "merger is busy";
  else if (ahead.kind === "intake") why = "intakes take nothing";
  else {
    const t = takes(ahead, s.catalog.recipes);
    const kind = NAME[ahead.kind] ?? ahead.kind;
    why = item && t && !t.includes(item) ? `${kind} doesn't take ${label(item)}` : `${kind} full`;
  }
  return `Belt clogged · ${why}`;
}

/** Whether the floor shows the locked Expansion I margin. */
export function viewSize(s: Pick<FactoryState, "w" | "h" | "research">): { locked: boolean } {
  return { locked: !s.research.includes(EXPANSION_1) && (s.w < EXPAND_W || s.h < EXPAND_H) };
}
