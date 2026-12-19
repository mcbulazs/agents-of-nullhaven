// Sends commands and keeps the undo stack of inverse commands. Pure apart from the injected deps.
import type { Ack, Command, Piece } from "../proto";

export interface Deps {
  send(cmd: Command): Promise<Ack>;
  getPiece(id: number): Piece | undefined;
  onError(msg: string): void;
}

/** One inverse command; `restores` is the old piece id a re-placed piece stands in for. */
export interface Inverse {
  cmd: Command;
  restores?: number;
}

export const UndoCap = 50;

export function inverseOf(cmd: Command, ack: Ack, before?: Piece): Inverse[] {
  switch (cmd.type) {
    case "place":
      return ack.id != null ? [{ cmd: { type: "remove", id: ack.id } }] : [];
    case "remove": {
      if (!before) return [];
      // Undo runs an entry backwards: the place first, then the filters, aimed at the
      // old id, which the place's ack remaps to the new piece.
      const filters: Inverse[] = [];
      before.filter?.forEach((item, out) => {
        if (item) filters.push({ cmd: { type: "filter", id: cmd.id, out: out as 0 | 1 | 2, item } });
      });
      return [
        ...filters,
        {
          cmd: { type: "place", kind: before.kind, x: before.x, y: before.y, dir: before.dir, recipe: before.recipe },
          restores: cmd.id,
        },
      ];
    }
    case "rotate":
      return [0, 1, 2].map(() => ({ cmd: { type: "rotate", id: cmd.id } }));
    case "move":
      // dropping a piece on its own cell changes nothing: no undo step
      if (!before || (before.x === cmd.x && before.y === cmd.y)) return [];
      return [{ cmd: { type: "move", id: cmd.id, x: before.x, y: before.y } }];
    case "recipe":
      // the same recipe again (a double click) changes nothing: no undo step
      return before?.recipe && before.recipe !== cmd.recipe ? [{ cmd: { type: "recipe", id: cmd.id, recipe: before.recipe } }] : [];
    case "filter": {
      const old = before?.filter?.[cmd.out] ?? "";
      return before && old !== cmd.item ? [{ cmd: { type: "filter", id: cmd.id, out: cmd.out, item: old } }] : [];
    }
    case "research":
      return []; // research is spent: no undo
  }
}

export function createCommander(deps: Deps, cap = UndoCap) {
  const stack: Inverse[][] = [];
  const remap = new Map<number, number>();

  const resolve = (id: number): number => {
    while (remap.has(id)) id = remap.get(id)!;
    return id;
  };
  const resolveCmd = (cmd: Command): Command => ("id" in cmd ? { ...cmd, id: resolve(cmd.id) } : cmd);

  /** Runs commands in order; the successful ones form one undo step. Returns the acks. */
  async function runNow(cmds: Command[]): Promise<Ack[]> {
    const acks: Ack[] = [];
    const entry: Inverse[] = [];
    let reported = false;
    for (const cmd of cmds) {
      const found = "id" in cmd ? deps.getPiece(cmd.id) : undefined;
      const before = found && { ...found }; // snapshot: the piece changes once the command lands
      const ack = await deps.send(cmd);
      acks.push(ack);
      if (ack.ok) entry.push(...inverseOf(cmd, ack, before));
      else if (!reported) {
        reported = true;
        deps.onError(ack.error ?? "failed");
      }
    }
    if (entry.length) {
      stack.push(entry);
      if (stack.length > cap) stack.shift();
    }
    return acks;
  }

  /** Undoes the last step. A failing inverse is reported and skipped; the entry is gone either way. */
  async function undoNow(): Promise<boolean> {
    const entry = stack.pop();
    if (!entry) return false;
    let reported = false;
    for (const inv of [...entry].reverse()) {
      const ack = await deps.send(resolveCmd(inv.cmd));
      if (!ack.ok) {
        if (!reported) {
          reported = true;
          deps.onError(ack.error ?? "failed");
        }
      } else if (inv.restores != null && ack.id != null) remap.set(inv.restores, ack.id);
    }
    return true;
  }

  // one operation at a time, so a fast Z after X waits for the remove's ack and sees its entry
  let chain: Promise<unknown> = Promise.resolve();
  const queued = <T>(fn: () => Promise<T>): Promise<T> => {
    const p = chain.then(fn, fn);
    chain = p.catch(() => {});
    return p;
  };
  const run = (cmds: Command[]) => queued(() => runNow(cmds));
  const undo = () => queued(undoNow);

  return { run, undo, depth: () => stack.length };
}

export type Commander = ReturnType<typeof createCommander>;
