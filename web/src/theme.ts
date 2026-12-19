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
};
