import { useSyncExternalStore } from "react";

const subs = new Set<() => void>();
let timer: ReturnType<typeof setInterval> | null = null;
let now = Math.floor(Date.now() / 1000) * 1000;

function subscribe(fn: () => void): () => void {
  subs.add(fn);
  now = Math.floor(Date.now() / 1000) * 1000;
  timer ??= setInterval(() => {
    now = Math.floor(Date.now() / 1000) * 1000;
    for (const f of subs) f();
  }, 1000);
  return () => {
    subs.delete(fn);
    if (subs.size === 0 && timer) {
      clearInterval(timer);
      timer = null;
    }
  };
}

/** Wall clock in ms, ticking once a second; only components calling this re-render. */
export function useNow(): number {
  return useSyncExternalStore(subscribe, () => now);
}
