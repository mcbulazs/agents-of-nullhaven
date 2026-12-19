// Rows for the inspector's other pieces: boiler, recycler, storage, dock, splitter. Pure.
import type { Catalog, Counts, ItemName, Piece } from "../proto";
import { boilerArea, NEEDS_POWER, overlaps } from "../geometry";
import { TicksPerSecond } from "../state";
import { formatCounts, itemLabel, UNPOWERED_EVERY, type Chip, type Row } from "./model";

// Copied from internal/sim/tuning.go.
export const BOILER_COAL_MAX = 10;
export const BOILER_BURN_TICKS = 10 * TicksPerSecond;
export const RECYCLER_BUFFER = 10;
export const RECYCLE_TICKS = 1 * TicksPerSecond;
export const RECYCLE_CREDITS = 1;
export const STORAGE_MAX = 50;
export const SORTER_FILTERS = "sorter_filters";
export const RECYCLER_2 = "recycler_2";

export function boilerChip(p: Piece): Chip {
  if (p.fuel?.lit) return { label: "lit", tone: "working" };
  return { label: "out of coal", tone: "danger" };
}

/** Machines that need power with a cell in this boiler's area. */
export function machinesInArea(boiler: Piece, pieces: Iterable<Piece>): number {
  const area = boilerArea(boiler);
  let n = 0;
  for (const p of pieces) if (NEEDS_POWER.has(p.kind) && overlaps(p, area)) n++;
  return n;
}

export function boilerRows(p: Piece, pieces: Iterable<Piece>): Row[] {
  const f = p.fuel ?? {};
  const n = machinesInArea(p, pieces);
  return [
    { label: "Coal", value: `${f.coal ?? 0} / ${BOILER_COAL_MAX}`, tone: (f.coal ?? 0) > 0 ? "text" : "danger" },
    { label: "Burning", value: f.burn ? `${((f.burn ?? 0) / TicksPerSecond).toFixed(1)} s left` : "nothing", tone: f.burn ? "working" : "dim" },
    { label: "Uses", value: `1 coal / ${BOILER_BURN_TICKS / TicksPerSecond} s`, tone: "dim" },
    { label: "Powers", value: f.lit ? `${n} ${n === 1 ? "machine" : "machines"}` : `nothing (${n} in reach)`, tone: f.lit ? "done" : "danger" },
  ];
}

export const BOILER_TIP = "Feed it coal (Bash calls) by belt. Machines within 2 cells of it run at full speed.";

export function recyclerChip(p: Piece): Chip {
  const m = p.machine;
  if (m?.job) return p.powered === false ? { label: "slowed", tone: "working" } : { label: "working", tone: "working" };
  return { label: "no slag", tone: "dim" };
}

export function recyclerRows(p: Piece, research: readonly string[]): Row[] {
  const slag = p.machine?.in.slag ?? 0;
  const on = p.powered !== false;
  const perMin = ((60 * TicksPerSecond) / RECYCLE_TICKS) / (on ? 1 : UNPOWERED_EVERY);
  const rows: Row[] = [
    { label: "Slag", value: `${slag} / ${RECYCLER_BUFFER}`, tone: slag >= RECYCLER_BUFFER ? "danger" : "text" },
    { label: "Rate", value: `up to ${perMin} slag/min · ₵${RECYCLE_CREDITS} each`, tone: "text" },
  ];
  if (research.includes(RECYCLER_2)) rows.push({ label: "Recycler II", value: "1 iron ore per 2 slag", tone: "done" });
  rows.push(on ? { label: "Power", value: "powered · 100%", tone: "done" } : { label: "Power", value: "outside boiler range · 25%", tone: "danger" });
  return rows;
}

export function storageChip(p: Piece): Chip {
  const n = p.store?.length ?? 0;
  return { label: `${n} / ${STORAGE_MAX}`, tone: n >= STORAGE_MAX ? "danger" : n ? "working" : "dim" };
}

export function storageRows(p: Piece): Row[] {
  const c: Counts = {};
  for (const it of p.store ?? []) c[it] = (c[it] ?? 0) + 1;
  const next = p.store?.[0];
  return [
    { label: "Holding", value: formatCounts(c), tone: "text" },
    { label: "Next out", value: next ? itemLabel(next) : "—", tone: "text" },
  ];
}

export function dockRows(p: Piece, prices: Catalog["prices"]): Row[] {
  let worth = 0;
  for (const [it, n] of Object.entries(p.stock ?? {}) as [ItemName, number][]) worth += (prices[it] ?? 0) * n;
  return [
    { label: "Hold", value: formatCounts(p.stock), tone: "text" },
    { label: "Ships", value: worth ? `at the next Stop · ₵${worth}` : "at the next Stop", tone: worth ? "working" : "dim" },
  ];
}

export const OUTPUTS = ["Left", "Front", "Right"] as const;

/** Text when a splitter holds an item none of its outputs may take, else "". Mirrors sim updateSplitter. */
export function splitterBlocked(p: Piece): string {
  const f = p.filter;
  if (!p.hold || !f || f.length !== 3) return "";
  if (f.some((x) => x === p.hold) || f.some((x) => x === "")) return "";
  return `blocked: no output takes ${itemLabel(p.hold)}`;
}
