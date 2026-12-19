// Pure inspector helpers: what to show for a piece, and where the popover goes. No DOM.
import type { Catalog, Counts, ItemName, Kind, Machine, Piece, Session } from "../proto";
import { TicksPerSecond } from "../state";

export const KIND_NAME: Record<Kind, string> = {
  conveyor: "Conveyor",
  splitter: "Splitter",
  merger: "Merger",
  smelter: "Smelter",
  assembler: "Assembler",
  dock: "Dock",
  intake: "Intake",
  recycler: "Recycler",
  boiler: "Boiler",
  storage: "Storage",
};

export interface RecipeDef {
  name: string;
  label: string;
  in: Counts;
  out: Counts;
  ticks: number;
  needs?: string; // research node that unlocks it
  price?: number; // ₵ per shipped output
}

// Copied from internal/sim/tuning.go (SmelterRecipes, AssemblerRecipes).
export const SMELTER_RECIPES: readonly RecipeDef[] = [
  { name: "iron_plate", label: "Iron plate", in: { iron_ore: 1 }, out: { iron_plate: 1 }, ticks: 2 * TicksPerSecond },
  { name: "copper_wire", label: "Copper wire", in: { copper_ore: 1 }, out: { copper_wire: 1 }, ticks: 2 * TicksPerSecond },
];
const cap = (t: string) => t.charAt(0).toUpperCase() + t.slice(1);

/** Assembler recipes from the server's catalog, priced by their output. */
export function assemblerRecipes(catalog: Pick<Catalog, "recipes" | "prices">): RecipeDef[] {
  return (catalog.recipes ?? []).map((r) => {
    const out = Object.keys(r.out)[0] as ItemName | undefined;
    return {
      name: r.name,
      label: cap(itemLabel(r.name)),
      in: r.in,
      out: r.out,
      ticks: r.ticks,
      needs: r.needs,
      price: out ? catalog.prices[out] : undefined,
    };
  });
}

const NO_CATALOG = { recipes: [], prices: {} };

export function recipesFor(kind: Kind, recipe?: string, catalog: Pick<Catalog, "recipes" | "prices"> = NO_CATALOG): readonly RecipeDef[] {
  if (kind === "smelter") return SMELTER_RECIPES;
  if (kind === "assembler") return assemblerRecipes(catalog).filter((r) => r.name === recipe);
  return [];
}

/** Whether a recipe is still locked, and the name of the research that unlocks it. */
export function recipeLock(r: RecipeDef, research: readonly string[], catalog: Pick<Catalog, "tree">): string | null {
  if (!r.needs || research.includes(r.needs)) return null;
  return catalog.tree.find((n) => n.id === r.needs)?.name ?? r.needs;
}

export type Tone = "working" | "dim" | "danger" | "done";
export interface Chip {
  label: string;
  tone: Tone;
}
export interface Row {
  label: string;
  value: string;
}

const total = (c: Counts | undefined) => Object.values(c ?? {}).reduce((a, n) => a + (n ?? 0), 0);
const entries = (c: Counts | undefined): [ItemName, number][] =>
  (Object.entries(c ?? {}) as [ItemName, number][]).filter(([, n]) => n > 0);

export function itemLabel(it: string): string {
  return it.replace(/_/g, " ");
}

/** "iron plate 3 · copper wire 2", or "empty". */
export function formatCounts(c: Counts | undefined): string {
  const e = entries(c);
  return e.length ? e.map(([it, n]) => `${itemLabel(it)} ${n}`).join(" · ") : "empty";
}

/** Mirrors canStart in internal/sim/machine.go:100: enough input, and room for two batches of output. */
export function canStart(m: Machine, r: RecipeDef): boolean {
  for (const [it, n] of Object.entries(r.in) as [ItemName, number][]) if ((m.in[it] ?? 0) < n) return false;
  for (const [it, n] of Object.entries(r.out) as [ItemName, number][]) if (n > 0 && (m.out[it] ?? 0) + n > 2 * n) return false;
  return true;
}

/** Inputs are there but the output buffer has no room (the rule that stops canStart). */
function outputBlocked(m: Machine, rs: readonly RecipeDef[]): boolean {
  return rs.some((r) => {
    const inputsOk = (Object.entries(r.in) as [ItemName, number][]).every(([it, n]) => (m.in[it] ?? 0) >= n);
    return inputsOk && !canStart(m, r);
  });
}

/** State chip for a machine: working, output blocked, waiting for input, or idle. */
export function machineChip(m: Machine | undefined, rs: readonly RecipeDef[]): Chip {
  if (!m) return { label: "idle", tone: "dim" };
  if (m.job) return { label: "working", tone: "working" };
  if (outputBlocked(m, rs)) return { label: "output blocked", tone: "danger" };
  if (total(m.in) > 0) return { label: "waiting for input", tone: "dim" };
  return { label: "idle", tone: "dim" };
}

export function pieceChip(p: Piece, sessions: readonly Session[], catalog: Pick<Catalog, "recipes" | "prices"> = NO_CATALOG): Chip | null {
  switch (p.kind) {
    case "smelter":
    case "assembler":
      return machineChip(p.machine, recipesFor(p.kind, p.recipe, catalog));
    case "dock": {
      const n = total(p.stock);
      return { label: `hold: ${n} item${n === 1 ? "" : "s"}`, tone: n ? "working" : "dim" };
    }
    case "intake": {
      const s = sessions.find((x) => x.id === p.session);
      if (!s) return { label: "closed", tone: "dim" };
      return s.open ? { label: `open · queue ${s.queue}`, tone: "done" } : { label: `closed · queue ${s.queue}`, tone: "dim" };
    }
    case "conveyor": {
      const n = p.items?.length ?? 0;
      return { label: n ? `${n} item${n === 1 ? "" : "s"}` : "empty", tone: "dim" };
    }
    case "recycler":
    case "boiler":
    case "storage":
      return { label: "works in P4", tone: "dim" };
    default:
      return null;
  }
}

export const P4_NOTE: Partial<Record<Kind, string>> = {
  recycler: "Turns slag back into ore. Accepts nothing yet: belts into it back up.",
  boiler: "Burns coal for power. Accepts nothing yet: belts into it back up.",
  storage: "Holds items for orders. Accepts nothing yet: belts into it back up.",
};

/** Seconds left on the running job, one decimal. */
export function jobSeconds(left: number | undefined): string {
  return ((left ?? 0) / TicksPerSecond).toFixed(1) + " s";
}

export function pieceRows(p: Piece, sessions: readonly Session[]): Row[] {
  switch (p.kind) {
    case "smelter":
    case "assembler": {
      const m = p.machine;
      return [
        { label: "Input", value: formatCounts(m?.in) },
        { label: "Output", value: formatCounts(m?.out) },
        { label: "Progress", value: m?.job ? `${itemLabel(m.job)} · ${jobSeconds(m.left)} left` : "—" },
      ];
    }
    case "dock":
      return [{ label: "Hold", value: formatCounts(p.stock) }];
    case "intake": {
      const s = sessions.find((x) => x.id === p.session);
      return [
        { label: "Session", value: s ? `${s.machine} · ${s.project}` : (p.session ?? "—") },
        { label: "Queue", value: String(s?.queue ?? 0) },
      ];
    }
    case "splitter":
      return [{ label: "Holding", value: p.hold ? itemLabel(p.hold) : "nothing" }];
    case "merger": {
      const n = (p.slots ?? []).filter(Boolean).length;
      return [{ label: "Slots", value: `${n} of 3 full` }];
    }
    default:
      return [];
  }
}

/** Intakes belong to the game: no rotate, move or remove. */
export function editable(kind: Kind): boolean {
  return kind !== "intake";
}

export interface Box {
  left: number;
  top: number;
  width: number;
  height: number;
}

/**
 * Top-left of the popover next to `anchor`, inside bounds (0,0,w,h): right of it, else left, else
 * below, else above; then clamped so it stays on screen (clamping wins when nothing fits).
 */
export function placePopover(
  anchor: Box,
  pop: { w: number; h: number },
  bounds: { w: number; h: number },
  gap = 12,
): { left: number; top: number } {
  const clamp = (v: number, lo: number, hi: number) => Math.max(lo, Math.min(v, Math.max(lo, hi)));
  const right = anchor.left + anchor.width + gap;
  const left = anchor.left - gap - pop.w;
  const below = anchor.top + anchor.height + gap;
  const above = anchor.top - gap - pop.h;
  let x: number;
  let y: number;
  if (right + pop.w <= bounds.w) [x, y] = [right, anchor.top];
  else if (left >= 0) [x, y] = [left, anchor.top];
  else if (below + pop.h <= bounds.h) [x, y] = [anchor.left, below];
  else [x, y] = [anchor.left, above];
  return { left: clamp(x, 0, bounds.w - pop.w), top: clamp(y, 0, bounds.h - pop.h) };
}
