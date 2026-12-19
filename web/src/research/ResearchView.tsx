import { useState } from "react";
import { send, useFactory } from "../store";
import { fmtNum } from "../chrome/model";
import { defaultSelection, edges, layoutTree, nodeState, researchAction, type Placed } from "./model";

const CARD_W = 210;
const CARD_H = 112;
const COL = 256;
const ROW = 150;

function Card({ p, state, selected, onPick }: { p: Placed; state: string; selected: boolean; onPick: () => void }) {
  return (
    <button
      type="button"
      className={`rs-card ${state}${selected ? " selected" : ""}`}
      style={{ left: p.col * COL, top: p.row * ROW, width: CARD_W, height: CARD_H }}
      aria-pressed={selected}
      onClick={onPick}
    >
      <span className="rs-name">{p.node.name}</span>
      <span className="rs-text">{p.node.text}</span>
      <span className="rs-foot">{state === "unlocked" ? "✓ unlocked" : state === "later" ? `RP ${p.node.cost} · later` : `RP ${p.node.cost}`}</span>
    </button>
  );
}

export function ResearchView() {
  const tree = useFactory((s) => s.catalog.tree);
  const unlocked = useFactory((s) => s.research);
  const rp = useFactory((s) => s.rp);
  const [picked, setPicked] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const placed = layoutTree(tree);
  const sel = tree.find((n) => n.id === picked) ?? tree.find((n) => n.id === defaultSelection(tree, unlocked));
  const cols = Math.max(1, ...placed.map((p) => p.col + 1));
  const rows = Math.max(1, ...placed.map((p) => p.row + 1));
  const action = sel ? researchAction(sel, unlocked, rp, tree) : null;

  const buy = async () => {
    if (!sel || busy) return;
    setBusy(true);
    setError("");
    const ack = await send({ type: "research", node: sel.id });
    setBusy(false);
    if (!ack.ok) setError(ack.error ?? "research failed");
  };

  return (
    <div className="stage research">
      <main className="rs-main">
        <h1>Research</h1>
        <p className="rs-sub">Spend research points from orders. Each unlock is one decision — pick one per wait.</p>
        <div className="rs-tree" style={{ width: (cols - 1) * COL + CARD_W, height: (rows - 1) * ROW + CARD_H }}>
          <svg className="rs-lines" width={(cols - 1) * COL + CARD_W} height={(rows - 1) * ROW + CARD_H} aria-hidden>
            {edges(placed).map((e) => {
              const x1 = e.from.col * COL + CARD_W;
              const y1 = e.from.row * ROW + CARD_H / 2;
              const x2 = e.to.col * COL;
              const y2 = e.to.row * ROW + CARD_H / 2;
              const mx = x2 - (COL - CARD_W) / 2;
              return <path key={e.from.node.id + e.to.node.id} d={`M${x1} ${y1} H${mx} V${y2} H${x2}`} />;
            })}
          </svg>
          {placed.map((p) => (
            <Card
              key={p.node.id}
              p={p}
              state={nodeState(p.node, unlocked)}
              selected={p.node.id === sel?.id}
              onPick={() => {
                setPicked(p.node.id);
                setError("");
              }}
            />
          ))}
        </div>
      </main>
      <aside className="sidebar rs-panel">
        {sel && action && (
          <>
            <div className="side-label">SELECTED</div>
            <h2>{sel.name}</h2>
            <p className="rs-desc">{sel.text}</p>
            <div className="rs-facts">
              <span>Cost</span>
              <span className="mono rp">
                RP {sel.cost} <span className="rs-have">(you have {fmtNum(rp)})</span>
              </span>
              <span>Needs</span>
              <span className="mono">
                {(sel.needs ?? []).length === 0
                  ? "—"
                  : (sel.needs ?? []).map((id) => {
                      const ok = unlocked.includes(id);
                      return (
                        <span key={id} className={ok ? "ok" : "missing"}>
                          {tree.find((n) => n.id === id)?.name ?? id} {ok ? "✓" : "✗"}{" "}
                        </span>
                      );
                    })}
              </span>
            </div>
            <button type="button" className="rs-buy" disabled={!action.ok || busy} onClick={() => void buy()}>
              {action.label}
            </button>
            {(error || action.why) && <p className="rs-why">{error || action.why}</p>}
            <p className="rs-note">Research is instant. No timers.</p>
          </>
        )}
      </aside>
    </div>
  );
}
