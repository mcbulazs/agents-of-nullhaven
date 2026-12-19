import { useSyncExternalStore } from "react";
import type { Action, FactoryState } from "./state";
import { apply, initialState } from "./state";
import { defaultUrl, FactorySocket } from "./socket";
import type { Ack, Command } from "./proto";

export interface Store<S> {
  getState(): S;
  subscribe(fn: () => void): () => void;
  dispatch(a: Action): void;
}

export function createStore(now: () => number = Date.now): Store<FactoryState> {
  let state = initialState;
  const subs = new Set<() => void>();
  return {
    getState: () => state,
    subscribe(fn) {
      subs.add(fn);
      return () => subs.delete(fn);
    },
    dispatch(a) {
      const next = apply(state, a, now());
      if (next === state) return;
      state = next;
      for (const fn of subs) fn();
    },
  };
}

export const factoryStore = createStore();

let socket: FactorySocket | null = null;

/** Opens the WebSocket once; returns a stop function. */
export function connect(): () => void {
  socket ??= new FactorySocket({
    url: defaultUrl(),
    onMessage: (m) => factoryStore.dispatch(m),
    onConnection: (c) => factoryStore.dispatch({ type: "connection", connected: c }),
  });
  socket.start();
  return () => socket?.stop();
}

export function send(cmd: Command): Promise<Ack> {
  return socket ? socket.send(cmd) : Promise.resolve({ type: "ack", ok: false, error: "not connected" });
}

/** Select from the factory state; the selector must return a stable value (a field, not a fresh object). */
export function useFactory<T>(selector: (s: FactoryState) => T): T {
  return useSyncExternalStore(factoryStore.subscribe, () => selector(factoryStore.getState()));
}
