// Pure floor maths: no canvas, no DOM.
import type { Dir } from "../proto";
import { TileLen } from "../state";

export const CELL = 48;

export interface Rect {
  left: number;
  top: number;
  width: number;
  height: number;
}

/** Grid cell under a client point, given the canvas's on-screen rect (which may be CSS-scaled). null if outside the floor. */
export function cellAt(rect: Rect, clientX: number, clientY: number, w: number, h: number): { x: number; y: number } | null {
  if (rect.width <= 0 || rect.height <= 0) return null;
  const fx = ((clientX - rect.left) / rect.width) * w;
  const fy = ((clientY - rect.top) / rect.height) * h;
  if (fx < 0 || fy < 0 || fx >= w || fy >= h) return null;
  return { x: Math.floor(fx), y: Math.floor(fy) };
}

/** Rotate a point given facing N (up) into facing dir; y grows downwards. */
export function rotLocal(dir: Dir, lx: number, ly: number): [number, number] {
  // + 0 turns -0 into 0
  switch (dir) {
    case "N":
      return [lx + 0, ly + 0];
    case "E":
      return [-ly + 0, lx + 0];
    case "S":
      return [-lx + 0, -ly + 0];
    default:
      return [ly + 0, -lx + 0];
  }
}

/** Clockwise angle in radians that turns an N-facing motif to dir. */
export function dirAngle(dir: Dir): number {
  return { N: 0, E: Math.PI / 2, S: Math.PI, W: (3 * Math.PI) / 2 }[dir];
}

/** Pixel centre of a belt item on the conveyor at cell (x, y): pos 0 = back edge, TileLen = front edge. */
export function beltItemPoint(dir: Dir, x: number, y: number, pos: number): [number, number] {
  const t = pos / TileLen;
  const cx = x * CELL + CELL / 2;
  const cy = y * CELL + CELL / 2;
  const [dx, dy] = rotLocal(dir, 0, -1); // front direction
  return [cx + dx * (t - 0.5) * CELL, cy + dy * (t - 0.5) * CELL];
}

/** Pixel rect of a footprint of w x h cells at cell (x, y). */
export function cellRect(x: number, y: number, w = 1, h = 1): Rect {
  return { left: x * CELL, top: y * CELL, width: w * CELL, height: h * CELL };
}

/** Phase 0..1 of the belt chevron animation; one cycle = one chevron spacing, matching BeltSpeed. */
export function chevronPhase(nowMs: number, speedCellsPerSec: number, perCell: number): number {
  const p = (nowMs / 1000) * (speedCellsPerSec * perCell);
  return p - Math.floor(p);
}

/** Top-left pixel of an intake's label: just right of the intake, level with its top edge. */
export function intakeLabelPos(x: number, y: number, w: number): [number, number] {
  return [(x + w) * CELL + 4, y * CELL + 2];
}
