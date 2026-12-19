import { useSyncExternalStore } from "react";
import { send, factoryStore } from "../store";
import { initialBuild, type BuildState } from "./controller";
import { createCommander } from "./commander";

type Listener = () => void;

function simpleStore<S>(initial: S) {
  let state = initial;
  const subs = new Set<Listener>();
  return {
    get: () => state,
    set(next: S) {
      if (next === state) return;
      state = next;
      for (const f of subs) f();
    },
    subscribe(f: Listener) {
      subs.add(f);
      return () => subs.delete(f);
    },
  };
}

export const buildStore = simpleStore<BuildState>(initialBuild);

export function useBuild<T>(selector: (s: BuildState) => T): T {
  return useSyncExternalStore(buildStore.subscribe, () => selector(buildStore.get()));
}

/** Selected piece id, or null. The inspector reads this. */
export function useSelection(): number | null {
  return useBuild((s) => s.selected);
}

export function setSelection(id: number | null) {
  const s = buildStore.get();
  if (s.selected !== id) buildStore.set({ ...s, selected: id, moving: null });
}

export const toastStore = simpleStore<{ id: number; msg: string } | null>(null);
let toastId = 0;
export function showToast(msg: string) {
  toastStore.set({ id: ++toastId, msg });
}

/** Every player edit goes through this so it lands on the undo stack. The inspector uses it too. */
export const commander = createCommander({
  send,
  getPiece: (id) => factoryStore.getState().pieces.get(id),
  onError: showToast,
});
