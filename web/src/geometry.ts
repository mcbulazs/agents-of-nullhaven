// Mirrors internal/sim (piece.go Size/Vec/front, world.go check) so the ghost agrees with the server.
import type { Dir, Kind } from "./proto";

export const DIRS: readonly Dir[] = ["N", "E", "S", "W"];

export function rotateRight(d: Dir): Dir {
  return DIRS[(DIRS.indexOf(d) + 1) & 3]!;
}
export function rotateLeft(d: Dir): Dir {
  return DIRS[(DIRS.indexOf(d) + 3) & 3]!;
}

/** Grid step in direction d (y grows downwards). */
export function dirVec(d: Dir): [number, number] {
  switch (d) {
    case "N":
      return [0, -1];
    case "E":
      return [1, 0];
    case "S":
      return [0, 1];
    default:
      return [-1, 0];
  }
}

// Footprint (width, height) facing N; E and W swap them.
const baseSize: Record<Kind, [number, number]> = {
  conveyor: [1, 1],
  splitter: [1, 1],
  merger: [1, 1],
  smelter: [2, 2],
  assembler: [2, 2],
  dock: [2, 3],
  intake: [2, 1],
  recycler: [2, 2],
  boiler: [2, 2],
  storage: [2, 2],
};

export function size(kind: Kind, dir: Dir): [number, number] {
  const [w, h] = baseSize[kind];
  return dir === "E" || dir === "W" ? [h, w] : [w, h];
}

export interface Placed {
  kind: Kind;
  x: number;
  y: number;
  dir: Dir;
}

/** Cells covered, row by row. */
export function cells(p: Placed): [number, number][] {
  const [w, h] = size(p.kind, p.dir);
  const out: [number, number][] = [];
  for (let y = p.y; y < p.y + h; y++) for (let x = p.x; x < p.x + w; x++) out.push([x, y]);
  return out;
}

/** Cells just past the front edge, left to right as seen facing dir. */
export function frontCells(p: Placed): [number, number][] {
  const [w, h] = size(p.kind, p.dir);
  const out: [number, number][] = [];
  switch (p.dir) {
    case "N":
      for (let x = p.x; x < p.x + w; x++) out.push([x, p.y - 1]);
      break;
    case "E":
      for (let y = p.y; y < p.y + h; y++) out.push([p.x + w, y]);
      break;
    case "S":
      for (let x = p.x + w - 1; x >= p.x; x--) out.push([x, p.y + h]);
      break;
    case "W":
      for (let y = p.y + h - 1; y >= p.y; y--) out.push([p.x - 1, y]);
      break;
  }
  return out;
}

export type FitError = "bounds" | "reserved" | "overlap";

export interface FloorLike {
  w: number;
  h: number;
  /** cell index y*w+x -> piece id */
  cellIndex: ReadonlyMap<number, number>;
}

/** Same order as sim's check: bounds, then per cell reserved column 0 and overlap. null = fits. */
export function fits(world: FloorLike, p: Placed, ignoreId?: number): FitError | null {
  if (p.x < 0 || p.y < 0 || p.x >= world.w || p.y >= world.h) return "bounds";
  for (const [x, y] of cells(p)) {
    if (x < 0 || y < 0 || x >= world.w || y >= world.h) return "bounds";
    if (x === 0 && p.kind !== "intake") return "reserved";
    const id = world.cellIndex.get(y * world.w + x);
    if (id !== undefined && id !== ignoreId) return "overlap";
  }
  return null;
}

/**
 * A straight run of conveyors from one cell to the other along the dominant axis
 * (ties go horizontal), each facing the drag direction. A zero-length drag is one
 * piece facing fallback.
 */
export function linePlacements(
  from: [number, number],
  to: [number, number],
  fallback: Dir,
): { x: number; y: number; dir: Dir }[] {
  const dx = to[0] - from[0];
  const dy = to[1] - from[1];
  if (dx === 0 && dy === 0) return [{ x: from[0], y: from[1], dir: fallback }];
  const horizontal = Math.abs(dx) >= Math.abs(dy);
  const dir: Dir = horizontal ? (dx > 0 ? "E" : "W") : dy > 0 ? "S" : "N";
  const [vx, vy] = dirVec(dir);
  const n = (horizontal ? Math.abs(dx) : Math.abs(dy)) + 1;
  return Array.from({ length: n }, (_, i) => ({ x: from[0] + vx * i, y: from[1] + vy * i, dir }));
}

/** Copied from internal/sim/tuning.go: how many cells around its footprint a lit boiler powers. */
export const BOILER_REACH = 2;

export const NEEDS_POWER: ReadonlySet<Kind> = new Set<Kind>(["smelter", "assembler", "recycler"]);

export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** The cells a boiler at p powers (its footprint grown by BOILER_REACH), as in sim's Powered. */
export function boilerArea(p: Placed): Rect {
  const [w, h] = size(p.kind, p.dir);
  return { x: p.x - BOILER_REACH, y: p.y - BOILER_REACH, w: w + 2 * BOILER_REACH, h: h + 2 * BOILER_REACH };
}

export function overlaps(p: Placed, r: Rect): boolean {
  const [w, h] = size(p.kind, p.dir);
  return p.x < r.x + r.w && p.x + w > r.x && p.y < r.y + r.h && p.y + h > r.y;
}
