import { useSyncExternalStore } from "react";

export type Route = "factory" | "research";

function read(): Route {
  return typeof location !== "undefined" && location.hash === "#research" ? "research" : "factory";
}

function subscribe(fn: () => void) {
  window.addEventListener("hashchange", fn);
  return () => window.removeEventListener("hashchange", fn);
}

/** The screen, kept in the URL hash so a reload stays on it. */
export function useRoute(): Route {
  return useSyncExternalStore(subscribe, read);
}

export function go(r: Route) {
  const hash = r === "research" ? "#research" : "";
  if (location.hash === hash || (hash === "" && location.hash === "")) return;
  history.pushState(null, "", hash || location.pathname + location.search);
  window.dispatchEvent(new HashChangeEvent("hashchange"));
}
