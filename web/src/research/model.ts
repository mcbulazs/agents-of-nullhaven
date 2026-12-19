// Pure Research screen helpers: where each node sits, its state, what the button says.
import type { ResearchNode } from "../proto";

export interface Placed {
  node: ResearchNode;
  col: number; // depth in the tree
  row: number;
}

/**
 * Lays the tree out as Penpot draws it: column = depth (0 for nodes that need nothing),
 * a node goes in the row of its lowest parent if that cell is free, roots start new rows,
 * all in catalog order (parents come before children there).
 */
export function layoutTree(tree: readonly ResearchNode[]): Placed[] {
  const at = new Map<string, Placed>();
  const used = new Set<string>();
  let rows = 0;
  const out: Placed[] = [];
  for (const node of tree) {
    const parents = (node.needs ?? []).map((id) => at.get(id)).filter((p): p is Placed => !!p);
    const col = parents.length ? Math.max(...parents.map((p) => p.col)) + 1 : 0;
    let row = parents.length ? Math.max(...parents.map((p) => p.row)) : rows;
    while (used.has(`${col},${row}`)) row++;
    rows = Math.max(rows, row + 1);
    used.add(`${col},${row}`);
    const p = { node, col, row };
    at.set(node.id, p);
    out.push(p);
  }
  return out;
}

export interface Edge {
  from: Placed;
  to: Placed;
}

export function edges(placed: readonly Placed[]): Edge[] {
  const at = new Map(placed.map((p) => [p.node.id, p]));
  const out: Edge[] = [];
  for (const to of placed) for (const id of to.node.needs ?? []) {
    const from = at.get(id);
    if (from) out.push({ from, to });
  }
  return out;
}

export type NodeState = "unlocked" | "available" | "locked" | "later";

export function nodeState(n: ResearchNode, unlocked: readonly string[]): NodeState {
  if (unlocked.includes(n.id)) return "unlocked";
  if (n.later) return "later";
  return (n.needs ?? []).every((id) => unlocked.includes(id)) ? "available" : "locked";
}

export interface Action {
  ok: boolean;
  label: string; // "Research · RP 12"
  why: string; // why not, or ""
}

export function researchAction(n: ResearchNode, unlocked: readonly string[], rp: number, tree: readonly ResearchNode[]): Action {
  const label = `Research · RP ${n.cost}`;
  const st = nodeState(n, unlocked);
  if (st === "unlocked") return { ok: false, label: "Unlocked", why: "" };
  if (st === "later") return { ok: false, label, why: "Coming in a later version." };
  if (st === "locked") {
    const missing = (n.needs ?? []).filter((id) => !unlocked.includes(id)).map((id) => tree.find((t) => t.id === id)?.name ?? id);
    return { ok: false, label, why: `Research ${missing.join(" and ")} first.` };
  }
  if (rp < n.cost) return { ok: false, label, why: `Needs ${n.cost - rp} more RP: fill orders to earn it.` };
  return { ok: true, label, why: "" };
}

/** The node to show when nothing is picked: the first one you can research, else the first not unlocked, else the first. */
export function defaultSelection(tree: readonly ResearchNode[], unlocked: readonly string[]): string | null {
  return (
    tree.find((n) => nodeState(n, unlocked) === "available")?.id ??
    tree.find((n) => nodeState(n, unlocked) !== "unlocked")?.id ??
    tree[0]?.id ??
    null
  );
}
