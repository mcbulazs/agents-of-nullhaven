import { useLayoutEffect, useRef, useState } from "react";
import type { FloorHandle } from "../floor/Floor";
import { ItemIcon } from "../chrome/ItemIcon";
import { commander } from "../build/store";
import { buildStore } from "../build/store";
import { size } from "../geometry";
import { startMove } from "../build/controller";
import type { Counts } from "../proto";
import { useFactory } from "../store";
import type { ItemName, Piece } from "../proto";
import { itemNames } from "../theme";
import {
  BOILER_TIP,
  OUTPUTS,
  SORTER_FILTERS,
  boilerChip,
  boilerRows,
  dockRows,
  recyclerChip,
  recyclerRows,
  splitterBlocked,
  storageChip,
  storageRows,
} from "./panels";
import {
  KIND_NAME,
  editable,
  pieceChip,
  pieceRows,
  placePopover,
  assemblerRecipes,
  recipeLock,
  slowed,
  SLOWED_TIP,
  SMELTER_RECIPES,
  type RecipeDef,
} from "./model";

const WIDTH = 320;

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

function RecipeCard({ r, active, price, lock, onPick }: { r: RecipeDef; active: boolean; price: boolean; lock?: string | null; onPick?: () => void }) {
  const caption = lock ? `research ${lock}` : price ? `${r.label} · ₵${r.price ?? "?"}` : `${r.label} · ${r.ticks / 10} s`;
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
  if (lock)
    return (
      <div className="recipe-card locked" title={`${r.label}: research ${lock} to unlock`}>
        {body}
      </div>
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
  const catalog = useFactory((s) => s.catalog);
  const research = useFactory((s) => s.research);
  const pieceMap = useFactory((s) => s.pieces);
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
  const chip =
    piece.kind === "boiler"
      ? boilerChip(piece)
      : piece.kind === "recycler"
        ? recyclerChip(piece)
        : piece.kind === "storage"
          ? storageChip(piece)
          : pieceChip(piece, sessions, catalog);
  const rows =
    piece.kind === "boiler"
      ? boilerRows(piece, pieceMap.values())
      : piece.kind === "recycler"
        ? recyclerRows(piece, research)
        : piece.kind === "storage"
          ? storageRows(piece)
          : piece.kind === "dock"
            ? dockRows(piece, catalog.prices)
            : pieceRows(piece, sessions, catalog);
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
            {assemblerRecipes(catalog).map((r) => (
              <RecipeCard
                key={r.name}
                r={r}
                price
                lock={piece.recipe === r.name ? null : recipeLock(r, research, catalog)}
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
              <span className={"mono" + (r.tone ? " " + r.tone : "")}>{r.value}</span>
            </div>
          ))}
        </div>
      )}
      {piece.kind === "splitter" && <Filters piece={piece} unlocked={research.includes(SORTER_FILTERS)} />}
      {piece.kind === "boiler" && <p className="insp-tip">{BOILER_TIP}</p>}
      {(piece.kind === "smelter" || piece.kind === "assembler") && slowed(piece) && <p className="insp-tip">{SLOWED_TIP}</p>}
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

/** Splitter outputs: pick the one item each takes (Sorter filters), or any. */
function Filters({ piece, unlocked }: { piece: Piece; unlocked: boolean }) {
  const blocked = splitterBlocked(piece);
  const set = (out: 0 | 1 | 2, item: ItemName | "") => void commander.run([{ type: "filter", id: piece.id, out, item }]);
  return (
    <>
      <div className="insp-label">OUTPUTS</div>
      <div className="insp-rows">
        {OUTPUTS.map((name, i) => (
          <div key={name} className="insp-row">
            <span>{name}</span>
            {unlocked ? (
              <select
                className="filter-pick"
                value={piece.filter?.[i] ?? ""}
                onChange={(e) => set(i as 0 | 1 | 2, e.target.value as ItemName | "")}
              >
                <option value="">any</option>
                {itemNames.map((it) => (
                  <option key={it} value={it}>
                    {it.replace(/_/g, " ")}
                  </option>
                ))}
              </select>
            ) : (
              <span className="mono dim">any</span>
            )}
          </div>
        ))}
      </div>
      {blocked && <p className="insp-tip danger">{blocked}</p>}
      {!unlocked && <p className="insp-tip">Research Sorter filters to pick what each output takes.</p>}
    </>
  );
}
