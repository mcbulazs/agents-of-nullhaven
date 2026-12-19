import { useEffect, useSyncExternalStore } from "react";
import { useFactory } from "../store";
import { itemTextColor } from "../theme";
import { useNow } from "./clock";
import { pillState } from "./model";
import { reportView } from "./report";

// Which report was closed (its done.at), kept outside the component so a visit to the
// Research screen (which unmounts the floor) doesn't bring a read report back.
let closedAt: number | null = null;
const closedSubs = new Set<() => void>();
const closedStore = {
  get: () => closedAt,
  set(v: number) {
    closedAt = v;
    for (const fn of closedSubs) fn();
  },
  subscribe(fn: () => void) {
    closedSubs.add(fn);
    return () => closedSubs.delete(fn);
  },
};

/** Green banner across the top of the floor while Claude is done (screen 2). */
export function DoneBanner() {
  const sessions = useFactory((s) => s.sessions);
  const doneAt = useFactory((s) => s.doneAt);
  const done = useFactory((s) => s.done);
  const pill = pillState({ sessions, doneAt }, useNow());
  if (pill.kind !== "done" || !done) return null;
  const who = [done.machine, done.project].filter(Boolean).join(" · ") || done.session;
  return (
    <div className="done-banner" role="status">
      <strong>Claude's done.</strong>
      <span>{who} finished its turn. Go read what it did.</span>
    </div>
  );
}

/** The turn report popover over the dimmed floor; a newer done replaces it. */
export function TurnReport() {
  const done = useFactory((s) => s.done);
  const closed = useSyncExternalStore(closedStore.subscribe, closedStore.get);
  const setClosed = closedStore.set;
  const open = !!done?.report && done.at !== closed;

  useEffect(() => {
    if (!open || !done) return;
    const onKey = (e: KeyboardEvent) => {
      // the popover is modal: build keys (tools, R, X, Z, Esc) must not reach the floor behind it
      if (e.key === "Tab" || e.key === "Enter" || e.key === " ") return;
      e.stopImmediatePropagation();
      if (e.key === "Escape") back(done.at);
    };
    window.addEventListener("keydown", onKey, true);
    return () => window.removeEventListener("keydown", onKey, true);
  });

  if (!open || !done?.report) return null;
  const v = reportView(done.report);
  const close = () => setClosed(done.at);
  function back(at: number) {
    setClosed(at);
    (document.activeElement as HTMLElement | null)?.blur?.();
    window.blur();
  }
  return (
    <div className="report-veil" onPointerDown={(e) => e.stopPropagation()}>
      <div className="report" role="dialog" aria-label="Turn report">
        <div className="report-title">{v.title}</div>
        <h2>{v.headline}</h2>
        <div className="report-rows">
          {v.rows.map((r) => (
            <div className="report-row" key={r.label}>
              <span>{r.label}</span>
              <span className="mono">{r.calls}</span>
              <span className="mono" style={r.item ? { color: itemTextColor(r.item) } : undefined}>
                {r.gave}
              </span>
            </div>
          ))}
        </div>
        <hr />
        <div className="report-line">
          <span>Shipped</span>
          <span className="mono ship">
            {v.shipped}
            {v.shipCredits && <span className="arrow"> → {v.shipCredits}</span>}
          </span>
        </div>
        {v.orders.map((o) => (
          <div className="report-line" key={o.text}>
            <span>Order</span>
            <span className={"mono " + o.tone}>{o.text}</span>
          </div>
        ))}
        {v.gained && (
          <div className="report-line">
            <span>Gained</span>
            <span className="mono gained">{v.gained}</span>
          </div>
        )}
        <div className="report-buttons">
          <button type="button" className="primary" onClick={() => back(done.at)}>
            Back to Claude <kbd>Esc</kbd>
          </button>
          <button type="button" onClick={close}>
            Keep tidying the floor
          </button>
        </div>
      </div>
    </div>
  );
}
