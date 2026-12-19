// Canvas drawing for the floor. Maths lives in layout.ts; everything here takes a ctx, state and time.
import type { Piece } from "../proto";
import { boilerArea, size } from "../geometry";
import { clogged, clogText } from "./overlays";
import type { FactoryState } from "../state";
import { beltItemPositions, TicksPerSecond, TileLen, ticksSince } from "../state";
import { ui } from "../theme";
import { drawItem } from "./items";
import { beltItemPoint, CELL, chevronPhase, dirAngle, intakeLabelPos, rotLocal } from "./layout";

/** Things the floor shows on top of the factory; later tasks fill these in. */
export interface Overlay {
  hover?: { x: number; y: number } | null;
  /** A piece about to be placed; ok = fits (green) or not (red). */
  ghost?: { kind: Piece["kind"]; x: number; y: number; dir: Piece["dir"]; ok: boolean; note?: string }[] | null;
  selected?: number | null;
  /** Piece being moved: drawn dimmed in place until the move lands. */
  dim?: number | null;
}

const ORANGE = "#E0874F";
const SLAG = "#8A6A45";
const INSET = 3;
const FLOOR_ROUNDING = 6;

/** True while the floor has motion to animate. */
export function isAnimating(s: FactoryState): boolean {
  return s.running && s.connected;
}

export function draw(ctx: CanvasRenderingContext2D, s: FactoryState, now: number, overlay: Overlay = {}): void {
  const W = s.w * CELL;
  const H = s.h * CELL;
  ctx.clearRect(0, 0, W, H);
  drawGrid(ctx, s.w, s.h);

  const animate = isAnimating(s);
  const pieces = [...s.pieces.values()];
  // boiler areas under everything: lit ones always, any boiler being placed or selected brighter
  const sel = overlay.selected != null ? s.pieces.get(overlay.selected) : undefined;
  for (const p of pieces) if (p.kind === "boiler" && (p.fuel?.lit || p === sel)) drawArea(ctx, p, s, p === sel);
  for (const g of overlay.ghost ?? []) if (g.kind === "boiler") drawArea(ctx, g, s, true);
  // belts first so machines and their labels sit above
  for (const p of pieces) if (p.kind === "conveyor") drawConveyor(ctx, p, now, animate, s.beltSpeed);
  for (const p of pieces) if (p.kind !== "conveyor") drawPiece(ctx, p, s, now);
  const dt = ticksSince(s, now);
  for (const p of pieces) drawPieceItems(ctx, p, dt, s.beltSpeed);
  for (const p of pieces) if (p.kind === "intake") drawIntakeLabel(ctx, p, s);
  for (const p of pieces) if (p.powered === false) drawSlowBadge(ctx, p);
  for (const p of pieces) if (clogged(p)) outline(ctx, p.kind, p.x, p.y, p.dir, ui.danger, 2);

  if (overlay.hover) drawCellHighlight(ctx, overlay.hover.x, overlay.hover.y);
  if (overlay.selected != null) {
    const p = s.pieces.get(overlay.selected);
    if (p) outline(ctx, p.kind, p.x, p.y, p.dir, ui.working, 2);
  }
  if (overlay.dim != null) {
    const p = s.pieces.get(overlay.dim);
    if (p) {
      const [w, h] = size(p.kind, p.dir);
      ctx.fillStyle = "rgba(15,17,21,0.6)";
      ctx.beginPath();
      ctx.roundRect(p.x * CELL + 1, p.y * CELL + 1, w * CELL - 2, h * CELL - 2, FLOOR_ROUNDING);
      ctx.fill();
    }
  }
  for (const g of overlay.ghost ?? []) drawGhost(ctx, g);
  // the clogged belt under the pointer (or selected) says why
  const hov = overlay.hover ? s.pieces.get(s.cellIndex.get(overlay.hover.y * s.w + overlay.hover.x) ?? -1) : undefined;
  const why = [hov, sel].find((p) => p && clogged(p));
  if (why) drawCallout(ctx, why, clogText(why, s), s);

  if (!s.running || !s.connected) {
    ctx.fillStyle = "rgba(15,17,21,0.55)";
    ctx.fillRect(0, 0, W, H);
  }
  if (!s.connected) {
    ctx.font = "12px 'JetBrains Mono', monospace";
    ctx.fillStyle = ui.dim;
    ctx.textAlign = "center";
    ctx.textBaseline = "middle";
    ctx.fillText(s.loaded ? "reconnecting…" : "connecting…", W / 2, H / 2);
  }
}

function drawArea(ctx: CanvasRenderingContext2D, p: { kind: Piece["kind"]; x: number; y: number; dir: Piece["dir"] }, s: FactoryState, bright: boolean) {
  const a = boilerArea(p);
  const x0 = Math.max(0, a.x);
  const y0 = Math.max(0, a.y);
  const x1 = Math.min(s.w, a.x + a.w);
  const y1 = Math.min(s.h, a.y + a.h);
  if (x1 <= x0 || y1 <= y0) return;
  ctx.save();
  ctx.fillStyle = bright ? "rgba(255,181,71,0.08)" : "rgba(255,181,71,0.045)";
  ctx.strokeStyle = ui.working;
  ctx.globalAlpha = 1;
  ctx.beginPath();
  ctx.roundRect(x0 * CELL + 2, y0 * CELL + 2, (x1 - x0) * CELL - 4, (y1 - y0) * CELL - 4, 8);
  ctx.fill();
  ctx.globalAlpha = bright ? 0.9 : 0.5;
  ctx.setLineDash([10, 8]);
  ctx.lineWidth = 1.5;
  ctx.stroke();
  ctx.restore();
}

/** "25%" tag on the top-right corner of a machine without power. */
function drawSlowBadge(ctx: CanvasRenderingContext2D, p: Piece) {
  const [w] = size(p.kind, p.dir);
  const x = (p.x + w) * CELL - INSET - 4;
  const y = p.y * CELL + INSET + 4;
  ctx.save();
  ctx.font = "600 9px 'JetBrains Mono', monospace";
  const tw = ctx.measureText("25%").width + 8;
  ctx.fillStyle = "rgba(255,181,71,0.18)";
  ctx.beginPath();
  ctx.roundRect(x - tw, y, tw, 13, 3);
  ctx.fill();
  ctx.fillStyle = ui.working;
  ctx.textAlign = "right";
  ctx.textBaseline = "middle";
  ctx.fillText("25%", x - 4, y + 7);
  ctx.restore();
}

function drawCallout(ctx: CanvasRenderingContext2D, p: Piece, text: string, s: FactoryState) {
  ctx.save();
  ctx.font = "500 12px Inter, system-ui, sans-serif";
  const tw = ctx.measureText(text).width + 20;
  const th = 28;
  let x = p.x * CELL + CELL / 2 - tw / 2;
  let y = (p.y + 1) * CELL + 8;
  x = Math.max(4, Math.min(x, s.w * CELL - tw - 4));
  if (y + th > s.h * CELL - 4) y = p.y * CELL - th - 8;
  ctx.fillStyle = "rgba(60,20,24,0.95)";
  ctx.strokeStyle = ui.danger;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.roundRect(x, y, tw, th, 5);
  ctx.fill();
  ctx.stroke();
  ctx.fillStyle = "#FFD7D9";
  ctx.textAlign = "left";
  ctx.textBaseline = "middle";
  ctx.fillText(text, x + 10, y + th / 2 + 0.5);
  ctx.restore();
}

function drawGrid(ctx: CanvasRenderingContext2D, w: number, h: number) {
  const W = w * CELL;
  const H = h * CELL;
  ctx.fillStyle = ui.bg;
  ctx.fillRect(0, 0, W, H);
  // column 0 is the reserved intake column: a faint tint
  ctx.fillStyle = "rgba(255,181,71,0.035)";
  ctx.fillRect(0, 0, CELL, H);
  ctx.strokeStyle = ui.line;
  ctx.globalAlpha = 0.55;
  ctx.lineWidth = 1;
  ctx.beginPath();
  for (let x = 1; x < w; x++) {
    ctx.moveTo(x * CELL + 0.5, 0);
    ctx.lineTo(x * CELL + 0.5, H);
  }
  for (let y = 1; y < h; y++) {
    ctx.moveTo(0, y * CELL + 0.5);
    ctx.lineTo(W, y * CELL + 0.5);
  }
  ctx.stroke();
  ctx.globalAlpha = 1;
  ctx.strokeStyle = ui.line;
  ctx.lineWidth = 2;
  ctx.strokeRect(1, 1, W - 2, H - 2);
}

function drawCellHighlight(ctx: CanvasRenderingContext2D, x: number, y: number) {
  ctx.fillStyle = "rgba(232,234,238,0.06)";
  ctx.fillRect(x * CELL, y * CELL, CELL, CELL);
}

function outline(ctx: CanvasRenderingContext2D, kind: Piece["kind"], x: number, y: number, dir: Piece["dir"], color: string, lw: number) {
  const [w, h] = size(kind, dir);
  ctx.strokeStyle = color;
  ctx.lineWidth = lw;
  ctx.beginPath();
  ctx.roundRect(x * CELL + 1, y * CELL + 1, w * CELL - 2, h * CELL - 2, FLOOR_ROUNDING);
  ctx.stroke();
}

function drawGhost(ctx: CanvasRenderingContext2D, g: NonNullable<Overlay["ghost"]>[number]) {
  const [w, h] = size(g.kind, g.dir);
  const color = g.ok ? ui.done : ui.danger;
  ctx.save();
  ctx.globalAlpha = 0.28;
  ctx.fillStyle = color;
  ctx.beginPath();
  ctx.roundRect(g.x * CELL + 1, g.y * CELL + 1, w * CELL - 2, h * CELL - 2, FLOOR_ROUNDING);
  ctx.fill();
  ctx.globalAlpha = 1;
  ctx.strokeStyle = color;
  ctx.lineWidth = 2;
  ctx.stroke();
  ctx.restore();
  // front arrow so the player sees the orientation
  const cx = (g.x + w / 2) * CELL;
  const cy = (g.y + h / 2) * CELL;
  ctx.save();
  ctx.translate(cx, cy);
  ctx.rotate(dirAngle(g.dir));
  ctx.fillStyle = color;
  arrow(ctx, 0, -8, 7);
  ctx.restore();
  if (g.note) {
    ctx.save();
    ctx.font = "600 11px 'JetBrains Mono', monospace";
    ctx.textAlign = "center";
    ctx.textBaseline = "bottom";
    const tw = ctx.measureText(g.note).width + 12;
    const ty = g.y * CELL - 4;
    ctx.fillStyle = "rgba(15,17,21,0.9)";
    ctx.beginPath();
    ctx.roundRect(cx - tw / 2, ty - 18, tw, 18, 4);
    ctx.fill();
    ctx.fillStyle = ui.danger;
    ctx.fillText(g.note, cx, ty - 3);
    ctx.restore();
  }
}

/** Upward-pointing filled triangle with its tip at (x, y - r) and half width r. */
function arrow(ctx: CanvasRenderingContext2D, x: number, y: number, r: number) {
  ctx.beginPath();
  ctx.moveTo(x, y - r);
  ctx.lineTo(x + r, y + r * 0.6);
  ctx.lineTo(x - r, y + r * 0.6);
  ctx.closePath();
  ctx.fill();
}

function drawConveyor(ctx: CanvasRenderingContext2D, p: Piece, now: number, animate: boolean, speed: number) {
  ctx.save();
  ctx.translate(p.x * CELL + CELL / 2, p.y * CELL + CELL / 2);
  ctx.rotate(dirAngle(p.dir));
  const half = CELL / 2;
  const across = half - 8;
  // track: full length so neighbouring belts join up
  ctx.fillStyle = ui.panel;
  ctx.fillRect(-across, -half, across * 2, CELL);
  ctx.strokeStyle = ui.line;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(-across + 0.5, -half);
  ctx.lineTo(-across + 0.5, half);
  ctx.moveTo(across - 0.5, -half);
  ctx.lineTo(across - 0.5, half);
  ctx.stroke();
  // chevrons, drifting along the belt at its speed
  const phase = animate ? chevronPhase(now, (speed * TicksPerSecond) / TileLen, 3) : 0;
  ctx.beginPath();
  ctx.rect(-across, -half, across * 2, CELL);
  ctx.clip();
  ctx.strokeStyle = "rgba(138,147,163,0.5)";
  ctx.lineWidth = 1.5;
  ctx.beginPath();
  const step = CELL / 3;
  for (let i = -1; i < 4; i++) {
    const y = half - (i + phase) * step - step / 2;
    ctx.moveTo(-6, y + 3);
    ctx.lineTo(0, y - 3);
    ctx.lineTo(6, y + 3);
  }
  ctx.stroke();
  ctx.restore();
}

function drawPieceItems(ctx: CanvasRenderingContext2D, p: Piece, dt: number, speed: number) {
  if (p.kind === "conveyor" && p.items?.length) {
    const pos = beltItemPositions(p.items, dt, speed);
    p.items.forEach((it, i) => {
      const [x, y] = beltItemPoint(p.dir, p.x, p.y, pos[i]!);
      drawItem(ctx, it.item, x, y, 16);
    });
  } else if (p.kind === "splitter" && p.hold) {
    drawItem(ctx, p.hold, p.x * CELL + CELL / 2, p.y * CELL + CELL / 2, 14);
  } else if (p.kind === "merger" && p.slots) {
    // slots: left, back, right
    const spots: [number, number][] = [
      [-13, 0],
      [0, 13],
      [13, 0],
    ];
    p.slots.forEach((it, i) => {
      if (!it) return;
      const [lx, ly] = rotLocal(p.dir, spots[i]![0], spots[i]![1]);
      drawItem(ctx, it, p.x * CELL + CELL / 2 + lx, p.y * CELL + CELL / 2 + ly, 12);
    });
  }
}

function drawIntakeLabel(ctx: CanvasRenderingContext2D, p: Piece, s: FactoryState) {
  const sess = s.sessions.find((x) => x.id === p.session);
  const text = sess ? `${sess.machine} · ${sess.project}` : (p.session ?? "").slice(0, 8);
  if (!text) return;
  ctx.font = "10px 'JetBrains Mono', monospace";
  // beside the intake, on its top row: intakes sit flush in column 0, so above them is the floor
  // edge or the intake before
  const [w] = size(p.kind, p.dir);
  const [x, y] = intakeLabelPos(p.x, p.y, w);
  const tw = ctx.measureText(text).width;
  ctx.fillStyle = "rgba(15,17,21,0.85)";
  ctx.beginPath();
  ctx.roundRect(x, y, tw + 8, 14, 3);
  ctx.fill();
  ctx.fillStyle = ui.working;
  ctx.textAlign = "left";
  ctx.textBaseline = "middle";
  ctx.fillText(text, x + 4, y + 7.5);
}

function drawPiece(ctx: CanvasRenderingContext2D, p: Piece, s: FactoryState, now: number) {
  const [w, h] = size(p.kind, p.dir);
  // Big pieces are drawn upright whatever their dir, as in Penpot (only the front notch
  // shows where the output goes); splitters and mergers are drawn facing N and rotated.
  const upright = p.kind !== "splitter" && p.kind !== "merger";
  const [bw, bh] = upright ? [w, h] : size(p.kind, "N");
  const angle = upright ? 0 : dirAngle(p.dir);
  const lw = bw * CELL - INSET * 2;
  const lh = bh * CELL - INSET * 2;
  ctx.save();
  ctx.translate((p.x + w / 2) * CELL, (p.y + h / 2) * CELL);
  ctx.rotate(angle);
  const working = !!p.machine?.job;
  const pulse = working ? 0.85 + 0.15 * Math.sin(now / 250) : 1;
  const rr = p.kind === "splitter" || p.kind === "merger" ? 5 : 7;
  ctx.fillStyle = p.kind === "dock" || p.kind === "intake" ? ui.panel : ui.panel2;
  ctx.strokeStyle = ui.line;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.roundRect(-lw / 2, -lh / 2, lw, lh, rr);
  ctx.fill();
  ctx.stroke();
  ctx.clip(); // keep decoration inside the body

  const a = working || !p.machine ? 1 : 0.55; // idle machines are dimmer
  switch (p.kind) {
    case "splitter":
    case "merger":
      drawJunction(ctx, p.kind);
      break;
    case "smelter":
      ctx.globalAlpha = a;
      ctx.fillStyle = "#3A2A22";
      ctx.beginPath();
      ctx.arc(0, -2, 22, 0, Math.PI * 2);
      ctx.fill();
      ctx.fillStyle = ORANGE;
      ctx.globalAlpha = a * pulse;
      ctx.beginPath();
      ctx.arc(0, -2, 15, 0, Math.PI * 2);
      ctx.fill();
      ctx.globalAlpha = 1;
      ctx.fillStyle = ui.bg;
      ctx.fillRect(lw / 2 - 18, -lh / 2 + 7, 10, 10);
      bar(ctx, lw, lh, ORANGE, a);
      break;
    case "assembler":
      ctx.globalAlpha = a;
      ctx.strokeStyle = "#E8EAEE";
      ctx.lineWidth = 4;
      ctx.beginPath();
      ctx.arc(0, -2, 17, 0, Math.PI * 2);
      ctx.stroke();
      ctx.fillStyle = "#E8EAEE";
      ctx.beginPath();
      ctx.arc(0, -2, 4.5 * pulse, 0, Math.PI * 2);
      ctx.fill();
      ctx.globalAlpha = 1;
      bar(ctx, lw, lh, ui.done, a);
      break;
    case "dock":
      drawDock(ctx, lw, lh);
      break;
    case "intake":
      drawIntake(ctx, lw, lh, s.sessions.find((x) => x.id === p.session)?.open ?? false);
      break;
    case "recycler":
      ctx.strokeStyle = SLAG;
      ctx.lineWidth = 5;
      ctx.beginPath();
      ctx.arc(0, -2, 17, -Math.PI * 0.35, Math.PI * 1.55);
      ctx.stroke();
      ctx.fillStyle = SLAG;
      ctx.beginPath(); // arrow head at the gap
      ctx.moveTo(10, -26);
      ctx.lineTo(22, -20);
      ctx.lineTo(10, -12);
      ctx.closePath();
      ctx.fill();
      bar(ctx, lw, lh, SLAG, 1);
      break;
    case "boiler":
      ctx.fillStyle = ui.dim;
      for (const x of [-14, 0, 14]) ctx.fillRect(x - 2, -lh / 2 + 10, 4, 14);
      ctx.fillStyle = ui.working;
      ctx.beginPath();
      ctx.roundRect(-20, -6, 40, 18, 3);
      ctx.fill();
      bar(ctx, lw, lh, ui.working, 1);
      break;
    case "storage":
      ctx.strokeStyle = ui.dim;
      ctx.lineWidth = 2;
      ctx.strokeRect(-lw / 2 + 12, -lh / 2 + 12, lw - 24, lh - 24);
      ctx.beginPath();
      ctx.moveTo(-lw / 2 + 12, -lh / 2 + 12);
      ctx.lineTo(lw / 2 - 12, lh / 2 - 12);
      ctx.moveTo(lw / 2 - 12, -lh / 2 + 12);
      ctx.lineTo(-lw / 2 + 12, lh / 2 - 12);
      ctx.stroke();
      break;
  }
  ctx.restore();

  // front notch, drawn unclipped on the output edge of the machines (docks and intakes
  // have no output to show)
  if (bw * bh > 1 && p.kind !== "dock" && p.kind !== "intake") {
    const half = ((p.dir === "N" || p.dir === "S" ? h : w) * CELL) / 2; // centre to front edge
    ctx.save();
    ctx.translate((p.x + w / 2) * CELL, (p.y + h / 2) * CELL);
    ctx.rotate(dirAngle(p.dir));
    ctx.fillStyle = ui.dim;
    ctx.beginPath();
    ctx.moveTo(-6, -half + 1);
    ctx.lineTo(6, -half + 1);
    ctx.lineTo(0, -half - 4);
    ctx.closePath();
    ctx.fill();
    ctx.restore();
  }
}

function bar(ctx: CanvasRenderingContext2D, lw: number, lh: number, color: string, alpha: number) {
  ctx.globalAlpha = alpha;
  ctx.fillStyle = color;
  ctx.fillRect(-lw / 2, lh / 2 - 4, lw, 4);
  ctx.globalAlpha = 1;
}

function nub(ctx: CanvasRenderingContext2D, lx: number, ly: number, pointing: "in" | "out", side: "L" | "R" | "B" | "F") {
  // small triangle on the edge of the 1x1 body; `side` is where it sits, `pointing` whether it points out of or into the body
  const ang = { F: 0, R: Math.PI / 2, B: Math.PI, L: -Math.PI / 2 }[side] + (pointing === "in" ? Math.PI : 0);
  ctx.save();
  ctx.translate(lx, ly);
  ctx.rotate(ang);
  ctx.beginPath();
  ctx.moveTo(0, -3.5);
  ctx.lineTo(3.5, 2);
  ctx.lineTo(-3.5, 2);
  ctx.closePath();
  ctx.fill();
  ctx.restore();
}

function drawJunction(ctx: CanvasRenderingContext2D, kind: "splitter" | "merger") {
  const e = CELL / 2 - INSET - 5;
  if (kind === "splitter") {
    ctx.fillStyle = ui.working;
    ctx.beginPath();
    ctx.arc(0, 0, 5, 0, Math.PI * 2);
    ctx.fill();
    nub(ctx, 0, -e, "out", "F");
    nub(ctx, -e, 0, "out", "L");
    nub(ctx, e, 0, "out", "R");
    // input comes from the back
    ctx.fillStyle = ui.dim;
    nub(ctx, 0, e, "in", "B");
  } else {
    ctx.fillStyle = "#E8EAEE";
    ctx.beginPath();
    ctx.arc(0, 0, 5, 0, Math.PI * 2);
    ctx.fill();
    ctx.fillStyle = ui.dim;
    nub(ctx, -e, 0, "in", "L");
    nub(ctx, e, 0, "in", "R");
    nub(ctx, 0, e, "in", "B");
    ctx.fillStyle = "#E8EAEE";
    nub(ctx, 0, -e, "out", "F");
  }
}

function drawDock(ctx: CanvasRenderingContext2D, lw: number, lh: number) {
  // hazard blocks across the front edge
  ctx.fillStyle = ui.hazard;
  for (const x of [-lw / 2 + 8, -4, lw / 2 - 16]) ctx.fillRect(x, -lh / 2, 8, 9);
  // inner panel with the up arrow
  ctx.fillStyle = ui.bg;
  ctx.strokeStyle = ui.line;
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.roundRect(-lw / 2 + 10, -lh / 2 + 16, lw - 20, lh - 28, 3);
  ctx.fill();
  ctx.stroke();
  ctx.strokeStyle = ui.done;
  ctx.lineWidth = 3;
  ctx.beginPath();
  ctx.moveTo(0, lh / 2 - 22);
  ctx.lineTo(0, -lh / 2 + 28);
  ctx.moveTo(-9, -lh / 2 + 38);
  ctx.lineTo(0, -lh / 2 + 28);
  ctx.lineTo(9, -lh / 2 + 38);
  ctx.stroke();
}

function drawIntake(ctx: CanvasRenderingContext2D, lw: number, lh: number, open: boolean) {
  ctx.strokeStyle = ui.working;
  ctx.lineWidth = 2;
  ctx.globalAlpha = open ? 1 : 0.5;
  ctx.strokeRect(-lw / 2 + 1, -lh / 2 + 1, lw - 2, lh - 2);
  ctx.fillStyle = ui.bg;
  ctx.fillRect(-lw / 2 + 8, -lh / 2 + 14, lw - 16, lh - 24);
  ctx.fillStyle = ui.working;
  ctx.beginPath();
  ctx.arc(0, -lh / 2 + 8, 3, 0, Math.PI * 2);
  ctx.fill();
  ctx.globalAlpha = 1;
}
