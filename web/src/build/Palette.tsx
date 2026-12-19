import type { Kind } from "../proto";
import { ToolIcon } from "./icons";
import { TOOLS, pickTool } from "./controller";
import { buildStore, useBuild } from "./store";
import { useFactory } from "../store";

const LABEL: Record<Kind, string> = {
  conveyor: "Conveyor",
  splitter: "Splitter",
  merger: "Merger",
  smelter: "Smelter",
  assembler: "Assembler",
  recycler: "Recycler",
  boiler: "Boiler",
  storage: "Storage",
  dock: "Dock",
  intake: "Intake",
};

export function Palette() {
  const tool = useBuild((s) => s.tool);
  const costs = useFactory((s) => s.catalog.costs);
  const credits = useFactory((s) => s.credits);
  return (
    <aside className="palette" aria-label="Build palette">
      {TOOLS.map((kind, i) => {
        const cost = costs[kind] ?? 0;
        const poor = cost > credits;
        return (
        <button
          key={kind}
          type="button"
          className={"tile" + (tool === kind ? " selected" : "") + (poor ? " poor" : "")}
          title={`${LABEL[kind]} (${i + 1})${cost ? ` · ₵${cost}` : " · free"}${poor ? " · not enough ₵" : ""}`}
          aria-pressed={tool === kind}
          onClick={() => buildStore.set(pickTool(buildStore.get(), kind))}
        >
          <ToolIcon kind={kind} />
          <span className="key">{i + 1}</span>
          {cost > 0 && <span className="cost">₵{cost}</span>}
        </button>
        );
      })}
      <div className="palette-hint">
        <hr />
        <div>R rotate</div>
        <div>X delete</div>
        <div>Z undo</div>
      </div>
    </aside>
  );
}
