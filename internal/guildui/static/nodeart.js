// The small pictures on the trees' nodes: one for each thing a node does, so the same picture means the same thing in
// every tree. art/nodes.png is a strip of them, baked by proto/nodeart/bake.py, which prints ICONS.
import { TREES, ORDER, NODES } from "./trees.js";

const CELL = 32, DRAWN = 24; // a picture is 24 pixels in a cell of 32, so lopsided ones can be centred
const HOUSES = ["hall", "smithy", "weapons", "scouts", "infirmary", "tower"];
export const ICONS = ["anvil", "apple", "arrow", "axe", "banner", "bell", "blood", "bolt", "book", "boots", "bowl", "briar", "candle", "chain", "cloak", "dove", "eye", "feather", "flame", "gauntlet", "goblet", "hammer", "heart", "helm", "horn", "lotus", "moon", "plate", "potion", "quiver", "rune", "shield", "skull", "spyglass", "sword", "swords", "target", "trap", "wolf"];

// picture → the effects it stands for
const OF = {
  heart: "hp hpBlow", plate: "armour armourBlow bulwark", anvil: "temper", cloak: "guard hide lookCost",
  shield: "barrier keepBarrier barrierBlow shatter soak rowBarrier", briar: "thorns thornsMark thornWound barrierThorns",
  gauntlet: "riposte calmBlow", boots: "lastGuard", swords: "power", sword: "strike berserk", hammer: "first",
  chain: "chain chainMax chainLook chainQuiet chainKeep chainLast markChain", skull: "execute door", flame: "crescendo",
  blood: "wound woundMark woundHit bleedMark lastWound", banner: "ally allyGuard warband allyWound allyHeal", horn: "allyChain allyMark",
  target: "mark hunter everyMark firstMark quietMark lowMark", quiver: "stack volley keepMarks", trap: "ambush", arrow: "lastMarks",
  book: "study studyMark", spyglass: "sight towers", eye: "", bowl: "regen quietHeal markHeal healHit", potion: "low overheal martyr",
  apple: "fullBlow", helm: "fallGuard ironWill fallChain", feather: "second secondBlow rise", wolf: "lowBlow", goblet: "leech",
  candle: "gather keepFocus", lotus: "startCalm", bolt: "last storm", bell: "echo echoWound", dove: "peace unbroken", moon: "still", rune: "quietBarrier",
};
const BY = new Map(Object.entries(OF).flatMap(([icon, fx]) => fx.split(" ").filter(Boolean).map((k) => [k, icon])));
// nodes whose name asks for another picture than their first effect gives
const OWN = { wBerserk: "axe", wHeavy: "axe", w16: "axe", w17: "axe", sTower: "shield", sThorn: "briar", sHedge: "briar", sAnvil: "anvil", sMirror: "shield", sLiving: "shield", cEyes: "eye", cSage: "eye", cGhost: "cloak", cUnseen: "cloak", cHunter: "wolf", cTrap: "trap", iWall: "wolf",
  iDoor: "skull", iFeast: "goblet", iHands: "potion", tOracle: "eye", tInsight: "eye", tStars: "spyglass", tMoon: "moon", tWater: "lotus", tThunder: "bolt", h3: "eye", h9: "eye", c4: "eye", c12: "eye", c6: "spyglass" };

/** The building a root or an unlock node belongs to, or null. */
export const houseOf = (n) => (n.kind === "r" ? n.tree : n.kind === "u" ? ORDER.find((t) => TREES[t].unlock === n.id) : null);
/** The name of a node's picture. */
export const iconOf = (n) => OWN[n.id] || Object.keys(n.fx || {}).map((k) => BY.get(k)).find(Boolean) || "";

const url = new URL("./art/nodes.png", import.meta.url).href, houses = new URL("./art/node-houses.png", import.meta.url).href;
const strip = (href, list) => list.map((k, i) => `<symbol id="i-${k}" viewBox="${i * CELL} 0 ${CELL} ${CELL}"><image href="${href}" width="${list.length * CELL}" height="${CELL}"/></symbol>`).join("");
/** The strips cut into symbols, once per drawing. */
export const symbols = `<defs>${strip(url, ICONS)}${strip(houses, HOUSES)}</defs>`;
/** A node's picture in a drawing, about w wide, its middle on x, y. */
export function picture(n, x, y, w) {
  const h = houseOf(n), c = w * CELL / DRAWN;
  return `<use class="${h ? "house" : "art"}" href="#i-${h || iconOf(n)}" x="${x - c / 2}" y="${y - c / 2}" width="${c}" height="${c}"/>`;
}
/** The same picture in a list. */
export function badge(n) {
  const h = houseOf(n), list = h ? HOUSES : ICONS;
  return `<i class="badge${h ? " house" : ""}" style="background:url(${h ? houses : url}) ${-list.indexOf(h || iconOf(n)) * CELL}px 0/${list.length * CELL}px ${CELL}px"></i>`;
}
/** Nodes left without a picture (the tests want none). */
export const bare = () => [...NODES.values()].filter((n) => !houseOf(n) && !ICONS.includes(iconOf(n))).map((n) => n.id);
