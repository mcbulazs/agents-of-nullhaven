import { useEffect, useRef, useSyncExternalStore } from "react";
import { Floor, type FloorHandle } from "../floor/Floor";
import type { Overlay } from "../floor/draw";
import { factoryStore } from "../store";
import type { Command, Dir, Kind } from "../proto";
import {
  beginDrag,
  cancel,
  defaultRecipe,
  ghosts,
  pickTool,
  rotateGhost,
  runDir,
  select,
  toolForKey,
} from "./controller";
import { buildStore, commander, setSelection, showToast, toastStore } from "./store";
import { Palette } from "./Palette";

function pieceAt(cell: { x: number; y: number } | null): number | null {
  if (!cell) return null;
  const s = factoryStore.getState();
  return s.cellIndex.get(cell.y * s.w + cell.x) ?? null;
}

function isTyping(t: EventTarget | null): boolean {
  const el = t as HTMLElement | null;
  return !!el && (el.tagName === "INPUT" || el.tagName === "TEXTAREA" || el.tagName === "SELECT" || el.isContentEditable);
}

/** The palette and the floor, with all build-mode input wired between them. */
export function BuildView() {
  const floor = useRef<FloorHandle>(null);
  const overlay = useRef<Overlay>({});
  const hover = useRef<{ x: number; y: number } | null>(null);

  useEffect(() => {
    const refresh = () => {
      let b = buildStore.get();
      const fs = factoryStore.getState();
      if (b.selected != null && fs.loaded && !fs.pieces.has(b.selected)) {
        b = select(b, null);
        buildStore.set(b);
      }
      overlay.current.ghost = ghosts(b, fs, hover.current);
      overlay.current.selected = b.selected;
      floor.current?.invalidate();
    };
    const u1 = buildStore.subscribe(refresh);
    const u2 = factoryStore.subscribe(refresh);
    refresh();

    const onKey = (e: KeyboardEvent) => {
      if (isTyping(e.target) || e.repeat) return;
      const key = e.key.toLowerCase();
      if (key === "z" && (e.ctrlKey || e.metaKey) && !e.altKey) {
        e.preventDefault();
        void commander.undo();
        return;
      }
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      const b = buildStore.get();
      const tool = toolForKey(e.key);
      if (tool) buildStore.set(pickTool(b, tool));
      else if (key === "escape") buildStore.set(cancel(b));
      else if (key === "z") void commander.undo();
      else if (key === "r") {
        if (b.tool) buildStore.set(rotateGhost(b));
        else if (b.selected != null) void commander.run([{ type: "rotate", id: b.selected }]);
      } else if (key === "x" || key === "delete") {
        const id = b.selected ?? pieceAt(hover.current);
        if (id != null) void commander.run([{ type: "remove", id }]);
      }
    };
    window.addEventListener("keydown", onKey);
    // losing the window mid-drag must not leave a half-laid run waiting for a pointerup that never comes
    const onBlur = () => {
      const b = buildStore.get();
      if (b.drag) buildStore.set({ ...b, drag: null });
    };
    window.addEventListener("blur", onBlur);
    return () => {
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("blur", onBlur);
      u1();
      u2();
    };
  }, []);

  const cellOf = (e: React.PointerEvent) => floor.current?.cellAt(e.clientX, e.clientY) ?? null;

  const onPointerMove = (e: React.PointerEvent) => {
    const c = cellOf(e);
    // while dragging (pointer captured) keep the last cell when the pointer leaves the floor
    if (c || !buildStore.get().drag) hover.current = c;
    overlay.current.ghost = ghosts(buildStore.get(), factoryStore.getState(), hover.current);
    floor.current?.invalidate();
  };

  const onPointerDown = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (e.button !== 0) return;
    const c = cellOf(e);
    if (!c) return;
    hover.current = c;
    const b = buildStore.get();
    if (!b.tool) {
      setSelection(pieceAt(c));
      return;
    }
    if (b.tool === "conveyor") {
      e.currentTarget.setPointerCapture(e.pointerId);
      buildStore.set(beginDrag(b, c));
    } else {
      void commander.run([placeCmd(b.tool, c.x, c.y, b.dir)]);
    }
  };

  const onPointerUp = (e: React.PointerEvent<HTMLCanvasElement>) => {
    if (e.button !== 0) return; // another button's release must not lay the run
    const b = buildStore.get();
    if (!b.drag || !b.tool) return;
    if (e.currentTarget.hasPointerCapture(e.pointerId)) e.currentTarget.releasePointerCapture(e.pointerId);
    const run = ghosts(b, factoryStore.getState(), hover.current);
    buildStore.set({ ...b, drag: null, dir: runDir(run, b.dir) });
    const cmds = run.filter((g) => g.ok).map((g): Command => placeCmd(g.kind, g.x, g.y, g.dir));
    if (cmds.length) void commander.run(cmds);
    else if (run.length) showToast("cannot place here");
  };

  return (
    <div className="stage">
      <Palette />
      <main className="floor">
        <Floor
          ref={floor}
          overlay={overlay}
          onPointerMove={onPointerMove}
          onPointerDown={onPointerDown}
          onPointerUp={onPointerUp}
          onPointerCancel={() => {
            const b = buildStore.get();
            if (b.drag) buildStore.set({ ...b, drag: null });
          }}
          onPointerLeave={() => {
            if (!buildStore.get().drag) {
              hover.current = null;
              overlay.current.ghost = [];
              floor.current?.invalidate();
            }
          }}
          onContextMenu={(e) => {
            e.preventDefault();
            buildStore.set(cancel(buildStore.get()));
          }}
        />
        <Toast />
      </main>
    </div>
  );
}

function placeCmd(kind: Kind, x: number, y: number, dir: Dir): Command {
  return { type: "place", kind, x, y, dir, recipe: defaultRecipe(kind) };
}

function Toast() {
  const t = useSyncExternalStore(toastStore.subscribe, toastStore.get);
  useEffect(() => {
    if (!t) return;
    const h = setTimeout(() => toastStore.set(null), 2500);
    return () => clearTimeout(h);
  }, [t]);
  return t ? (
    <div className="toast" role="alert" key={t.id}>
      {t.msg}
    </div>
  ) : null;
}
