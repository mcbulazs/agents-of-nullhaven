import { useEffect, useLayoutEffect, useRef, useState } from "react";
import type { FloorHandle } from "../floor/Floor";
import { drawItem } from "../floor/items";
import { commander } from "../build/store";
import { buildStore } from "../build/store";
import { size } from "../geometry";
import { startMove } from "../build/controller";
import type { Counts, ItemName } from "../proto";
import { useFactory } from "../store";
import {
  KIND_NAME,
  P4_NOTE,
  RECIPE_PRICE,
  editable,
  pieceChip,
  pieceRows,
  placePopover,
  ASSEMBLER_RECIPES,
  SMELTER_RECIPES,
  type RecipeDef,
} from "./model";

const WIDTH = 320;

function ItemIcon({ item }: { item: ItemName }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const c = ref.current;
    const ctx = c?.getContext("2d");
    if (!c || !ctx) return;
    const dpr = window.devicePixelRatio || 1;
    c.width = Math.round(20 * dpr);
    c.height = Math.round(20 * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, 20, 20);
    drawItem(ctx, item, 10, 10, 18);
  }, [item]);
  return <canvas ref={ref} className="item-icon" width={20} height={20} />;
}

function Side({ c }: { c: Counts }) {
  const parts = Object.entries(c) as [ItemName, number][];
  return (
    <>
      {parts.map(([it, n], i) => (
        <span key={it} className="rc-part">
          {i > 0 && <span className="rc-op">+</span>}
          {n > 1 && <span className="rc-n">×{n}</span>}
          <ItemIcon item={it} />
        </span>
      ))}
    </>
  );
}

function RecipeCard({ r, active, price, onPick }: { r: RecipeDef; active: boolean; price: boolean; onPick?: () => void }) {
  const caption = price ? `${r.label} · ₵${RECIPE_PRICE[r.name] ?? "?"}` : `${r.label} · ${r.ticks / 10} s`;
  const body = (
    <>
      <div className="rc-flow">
        <Side c={r.in} />
        <span className="rc-op">→</span>
        <Side c={r.out} />
      </div>
      <div className="rc-cap">{caption}</div>
    </>
  );
  return onPick ? (
    <button type="button" className={"recipe-card" + (active ? " active" : "")} aria-pressed={active} onClick={onPick}>
      {body}
    </button>
  ) : (
    <div className={"recipe-card" + (active ? " active" : "")}>{body}</div>
  );
}

export function Inspector({ id, floor }: { id: number; floor: React.RefObject<FloorHandle | null> }) {
  const piece = useFactory((s) => s.pieces.get(id));
  const sessions = useFactory((s) => s.sessions);
  const gw = useFactory((s) => s.w);
  const gh = useFactory((s) => s.h);
  const ref = useRef<HTMLDivElement>(null);
  // a double click must not send the same switch twice before the diff shows the first
  const pending = useRef<string | null>(null);
  const pick = (recipe: string) => {
    if (pending.current === recipe) return;
    pending.current = recipe;
    void commander.run([{ type: "recipe", id, recipe }]).finally(() => (pending.current = null));
  };
  const [pos, setPos] = useState<{ left: number; top: number } | null>(null);

  const key = piece ? `${piece.kind}${piece.x},${piece.y}${piece.dir}` : "";
  useLayoutEffect(() => {
    const place = () => {
      const el = ref.current;
      const canvas = floor.current?.canvas();
      const parent = el?.offsetParent as HTMLElement | null;
      if (!el || !canvas || !parent || !piece) return;
      const cr = canvas.getBoundingClientRect();
      const pr = parent.getBoundingClientRect();
      const [w, h] = size(piece.kind, piece.dir);
      const cw = cr.width / gw;
      const ch = cr.height / gh;
      const anchor = {
        left: cr.left - pr.left + parent.scrollLeft + piece.x * cw,
        top: cr.top - pr.top + parent.scrollTop + piece.y * ch,
        width: w * cw,
        height: h * ch,
      };
      setPos(placePopover(anchor, { w: el.offsetWidth, h: el.offsetHeight }, { w: parent.clientWidth, h: parent.clientHeight }));
    };
    place();
    window.addEventListener("resize", place);
    return () => window.removeEventListener("resize", place);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key, floor, gw, gh]);

  if (!piece) return null;
  const chip = pieceChip(piece, sessions);
  const rows = pieceRows(piece, sessions);
  const ed = editable(piece.kind);
  const job = piece.machine?.job;

  return (
    <div ref={ref} className="inspector" style={{ width: WIDTH, left: pos?.left ?? 0, top: pos?.top ?? 0, visibility: pos ? "visible" : "hidden" }} onPointerDown={(e) => e.stopPropagation()}>
      <div className="insp-head">
        <h2>{KIND_NAME[piece.kind]}</h2>
        {chip && <span className={"chip " + chip.tone}>{chip.label}</span>}
      </div>
      {piece.kind === "assembler" && (
        <>
          <div className="insp-label">RECIPE</div>
          <div className="recipe-cards">
            {ASSEMBLER_RECIPES.map((r) => (
              <RecipeCard
                key={r.name}
                r={r}
                price
                active={piece.recipe === r.name}
                onPick={piece.recipe === r.name ? undefined : () => pick(r.name)}
              />
            ))}
          </div>
        </>
      )}
      {piece.kind === "smelter" && (
        <>
          <div className="insp-label">RECIPES</div>
          <div className="recipe-cards">
            {SMELTER_RECIPES.map((r) => (
              <RecipeCard key={r.name} r={r} price={false} active={job === r.name} />
            ))}
          </div>
        </>
      )}
      {rows.length > 0 && (
        <div className="insp-rows">
          {rows.map((r) => (
            <div key={r.label} className="insp-row">
              <span>{r.label}</span>
              <span className="mono">{r.value}</span>
            </div>
          ))}
        </div>
      )}
      {P4_NOTE[piece.kind] && <p className="insp-tip">{P4_NOTE[piece.kind]}</p>}
      {(piece.kind === "smelter" || piece.kind === "assembler") && <p className="insp-tip">Power and rates per minute arrive in P4.</p>}
      {ed && (
        <div className="insp-buttons">
          <button type="button" onClick={() => void commander.run([{ type: "rotate", id: piece.id }])}>
            Rotate <kbd>R</kbd>
          </button>
          <button type="button" onClick={() => buildStore.set(startMove(buildStore.get()))}>
            Move <kbd>M</kbd>
          </button>
          <button type="button" className="danger" onClick={() => { void commander.run([{ type: "remove", id: piece.id }]); }}>
            Remove <kbd>X</kbd>
          </button>
        </div>
      )}
    </div>
  );
}
