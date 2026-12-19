// The 02 Screens factory: [kind, x, y, dir]. Ports (0,2) and (0,7) are the game's; whatever it picks stays.
export const R = (kind, x, y, dir) => ({ kind, x, y, dir });
export const belts = (xs, y, dir) => xs.map((x) => R("conveyor", x, y, dir));
export const factory = [
  ...belts([1, 2], 3, "E"),
  R("splitter", 3, 3, "E"),
  R("conveyor", 3, 2, "N"),
  R("conveyor", 3, 1, "E"), // the corner turns E (N would point off the floor)
  ...belts([4, 5], 3, "E"),
  ...belts([4, 5, 6, 7, 8, 9], 1, "E"),
  R("conveyor", 10, 1, "S"),
  R("smelter", 6, 2, "E"),
  ...belts([8, 9], 3, "E"),
  { ...R("assembler", 10, 2, "E"), recipe: "gear" },
  R("conveyor", 12, 3, "E"),
  R("dock", 13, 2, "N"),
  R("conveyor", 3, 4, "S"),
  R("conveyor", 3, 5, "S"),
  R("boiler", 3, 6, "N"),
  ...belts([1, 2, 3, 4, 5], 8, "E"),
  R("recycler", 6, 7, "E"),
  ...belts([8, 9], 8, "E"),
  R("storage", 10, 7, "E"),
  R("conveyor", 12, 8, "E"),
];
