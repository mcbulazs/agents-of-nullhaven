// Loot for the prototype (A3.4): after a win, pick 1 of 3. Pure and seeded.
// Stat items (common: one stat, rare: two) and epics: two fight effects and one trait.
// What drops never depends on the encounter kind (game-loop.md 5.1).
import { mulberry32 } from "./engine.js";

export const SLOTS = ["weapon", "armour", "helmet", "boots", "trinket"];

const STATS = {
  power: { name: "Power", step: 0.05, say: (v) => `+${Math.round(v * 100)}% damage` },
  guard: { name: "Guard", step: 0.025, say: (v) => `−${Math.round(v * 100)}% damage taken` },
  speed: { name: "Speed", step: 0.05, say: (v) => `+${Math.round(v * 100)}% attack speed` },
  focus: { name: "Focus", step: 0.06, say: (v) => `+${Math.round(v * 100)}% charge, +${Math.round((v / 3) * 100)}% crit` },
  hp: { name: "Vigour", step: 0.06, say: (v) => `+${Math.round(v * 100)}% HP` },
};

export const EPICS = {
  opener: { name: "Opener", kind: "effect", say: "first hit of a fight deals double damage" },
  secondwind: { name: "Second wind", kind: "effect", say: "once a fight, heals 15% when HP drops below 25%" },
  steady: { name: "Steady hand", kind: "trait", say: "below 30% HP the hero turns patient: takes 20% less damage, drinks sooner" },
};

const NOUNS = {
  weapon: { blade: "Sword", bow: "Longbow", spark: "Staff" },
  armour: "Coat", helmet: "Hood", boots: "Boots", trinket: "Charm",
};
const ADJ = ["Worn", "Sturdy", "Keen", "Old", "Bright", "Grim", "Quiet", "Swift"];

function noun(slot, cls) {
  const n = NOUNS[slot];
  return typeof n === "string" ? n : n[cls];
}

export function describe(item) {
  const parts = Object.entries(item.stats).map(([k, v]) => STATS[k].say(v));
  if (item.effect) parts.push(EPICS[item.effect].say);
  return parts;
}

// Three choices: a common, a rare and an epic, in random slots. `level` scales stats a little.
// `worn` is what the hero has on: an effect works once however many items carry it, so the
// epic skips effects the hero already has (unless it has them all).
export function itemChoices(seed, cls, level = 1, worn = []) {
  const r = mulberry32(seed);
  const pick = (arr) => arr[Math.floor(r() * arr.length)];
  const scale = 1 + 0.08 * (level - 1);
  const keys = Object.keys(STATS);
  const stat = (n) => {
    const out = {};
    const pool = [...keys];
    for (let i = 0; i < n; i++) {
      const k = pool.splice(Math.floor(r() * pool.length), 1)[0];
      out[k] = Math.round(STATS[k].step * (0.8 + 0.4 * r()) * scale * 100) / 100;
    }
    return out;
  };
  const make = (rarity, nStats, effect) => {
    const slot = pick(SLOTS);
    const name = effect ? `${EPICS[effect].name} ${noun(slot, cls)}` : `${pick(ADJ)} ${noun(slot, cls)}`;
    return { slot, name, rarity, stats: stat(nStats), effect };
  };
  const has = new Set(worn.map((it) => it.effect).filter(Boolean));
  const fresh = Object.keys(EPICS).filter((k) => !has.has(k));
  return [make("common", 1), make("rare", 2), make("epic", 1, pick(fresh.length ? fresh : Object.keys(EPICS)))];
}

// Equip: a new item replaces whatever was in its slot.
export function equip(items, item) {
  return [...items.filter((it) => it.slot !== item.slot), item];
}
