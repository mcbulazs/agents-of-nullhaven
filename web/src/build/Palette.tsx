import type { Kind } from "../proto";
import { ToolIcon } from "./icons";
import { TOOLS, pickTool } from "./controller";
import { buildStore, useBuild } from "./store";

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
  return (
    <aside className="palette" aria-label="Build palette">
      {TOOLS.map((kind, i) => (
        <button
          key={kind}
          type="button"
          className={"tile" + (tool === kind ? " selected" : "")}
          title={`${LABEL[kind]} (${i + 1})`}
          aria-pressed={tool === kind}
          onClick={() => buildStore.set(pickTool(buildStore.get(), kind))}
        >
          <ToolIcon kind={kind} />
          <span className="key">{i + 1}</span>
        </button>
      ))}
      <div className="palette-hint">
        <hr />
        <div>R rotate</div>
        <div>X delete</div>
        <div>Z undo</div>
      </div>
    </aside>
  );
}
