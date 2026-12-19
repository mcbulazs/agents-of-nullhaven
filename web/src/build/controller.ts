// Build-mode state machine. Pure: no DOM, no store, no sending.
import type { Dir, Kind } from "../proto";
import { fits, linePlacements, rotateRight, type FloorLike } from "../geometry";

/** Palette order; keys 1..9. The dock is last: Penpot's palette has none, but nothing else places it. */
export const TOOLS: readonly Kind[] = [
  "conveyor",
  "splitter",
  "merger",
  "smelter",
  "assembler",
  "recycler",
  "boiler",
  "storage",
  "dock",
];

export interface BuildState {
  tool: Kind | null;
  dir: Dir;
  /** Cell where a conveyor drag started. */
  drag: { x: number; y: number } | null;
  /** Selected piece id (no tool active). */
  selected: number | null;
  /** Id of the piece being moved (move mode); always the selected one. */
  moving: number | null;
}

export const initialBuild: BuildState = { tool: null, dir: "E", drag: null, selected: null, moving: null };

/** Picking the active tool again drops it. Picking a tool clears the selection. */
export function pickTool(s: BuildState, kind: Kind): BuildState {
  if (s.tool === kind) return { ...s, tool: null, drag: null };
  return { ...s, tool: kind, drag: null, selected: null, moving: null };
}

export function toolForKey(key: string): Kind | null {
  const n = Number(key);
  return Number.isInteger(n) && n >= 1 && n <= TOOLS.length ? TOOLS[n - 1]! : null;
}

/** Esc / right-click: cancel the drag, else move mode, else the tool, else the selection. */
export function cancel(s: BuildState): BuildState {
  if (s.drag) return { ...s, drag: null };
  if (s.moving != null) return { ...s, moving: null };
  if (s.tool) return { ...s, tool: null };
  if (s.selected != null) return { ...s, selected: null };
  return s;
}

export function rotateGhost(s: BuildState): BuildState {
  return s.tool ? { ...s, dir: rotateRight(s.dir) } : s;
}

export function select(s: BuildState, id: number | null): BuildState {
  return s.selected === id ? s : { ...s, selected: id, moving: null };
}

/** M / the Move button: move the selected piece (not with a tool in hand). */
export function startMove(s: BuildState): BuildState {
  return s.selected != null && !s.tool ? { ...s, moving: s.selected } : s;
}

export function endMove(s: BuildState): BuildState {
  return s.moving == null ? s : { ...s, moving: null };
}

/** Ghost for the piece being moved: same kind and direction at the hover cell; fits ignores the piece itself. */
export function moveGhosts(
  s: BuildState,
  world: FloorLike,
  piece: { id: number; kind: Kind; dir: Dir } | undefined,
  hover: { x: number; y: number } | null,
): GhostPiece[] {
  if (s.moving == null || !piece || piece.id !== s.moving || !hover) return [];
  const p = { kind: piece.kind, x: hover.x, y: hover.y, dir: piece.dir };
  return [{ ...p, ok: fits(world, p, piece.id) === null }];
}

export function beginDrag(s: BuildState, cell: { x: number; y: number }): BuildState {
  return s.tool === "conveyor" ? { ...s, drag: { x: cell.x, y: cell.y } } : s;
}

export interface GhostPiece {
  kind: Kind;
  x: number;
  y: number;
  dir: Dir;
  ok: boolean;
  /** Set when the piece fits but the ₵ don't: "₵40 needed". */
  note?: string;
}

/**
 * Marks ghosts the player can't pay for (running total, in order), with "₵n needed".
 * The server stays the judge; this only shows it before the click.
 */
export function priceGhosts(gs: GhostPiece[], costs: Partial<Record<Kind, number>>, credits: number): GhostPiece[] {
  let left = credits;
  return gs.map((g) => {
    const c = costs[g.kind] ?? 0;
    if (!g.ok || c <= 0) return g;
    if (c > left) return { ...g, ok: false, note: `₵${c} needed` };
    left -= c;
    return g;
  });
}

/** What the floor shows for the tool at the hover cell: one piece, or the whole drag run. */
export function ghosts(s: BuildState, world: FloorLike, hover: { x: number; y: number } | null): GhostPiece[] {
  if (!s.tool || !hover) return [];
  const kind = s.tool;
  if (s.drag && kind === "conveyor") {
    return linePlacements([s.drag.x, s.drag.y], [hover.x, hover.y], s.dir).map((p) => ({
      kind,
      ...p,
      ok: fits(world, { kind, ...p }) === null,
    }));
  }
  const p = { kind, x: hover.x, y: hover.y, dir: s.dir };
  return [{ ...p, ok: fits(world, p) === null }];
}

/** Direction a finished drag run faces (the next run starts the same way), or the old one for a single cell. */
export function runDir(g: GhostPiece[], fallback: Dir): Dir {
  return g.length > 1 ? g[0]!.dir : fallback;
}

export function defaultRecipe(kind: Kind): string | undefined {
  return kind === "assembler" ? "gear" : undefined;
}
