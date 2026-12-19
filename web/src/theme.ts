// Canvas-side mirror of theme.css. Item keys are the names internal/sim/item.go encodes.
export const ui = {
  bg: "#0F1115",
  panel: "#171A21",
  panel2: "#1E222B",
  line: "#2A2F3A",
  text: "#E8EAEE",
  dim: "#8A93A3",
  working: "#FFB547",
  done: "#4ADE80",
  hazard: "#F5C518",
  danger: "#F2545B",
} as const;

export const itemNames = [
  "iron_ore",
  "copper_ore",
  "coal",
  "crystal",
  "slag",
  "iron_plate",
  "copper_wire",
  "gear",
  "circuit",
  "lens",
] as const;

export type ItemName = (typeof itemNames)[number];

export const itemColors: Record<ItemName, string> = {
  iron_ore: "#A9B4C2",
  copper_ore: "#E0874F",
  coal: "#4A4F59",
  crystal: "#8B7CF6",
  slag: "#8A6A45",
  iron_plate: "#7E8B99",
  copper_wire: "#F0A46B",
  gear: "#C9D2DC",
  circuit: "#3FB68B",
  lens: "#7FD8F2",
};

/** Item colour for text on a dark panel: items too dark to read (coal) fall back to the dim text colour. */
export function itemTextColor(item: ItemName): string {
  const c = itemColors[item];
  const luma = (parseInt(c.slice(1, 3), 16) * 0.299 + parseInt(c.slice(3, 5), 16) * 0.587 + parseInt(c.slice(5, 7), 16) * 0.114) / 255;
  return luma < 0.35 ? ui.dim : c;
}
