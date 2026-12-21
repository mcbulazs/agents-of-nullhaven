// A card's fight as a run of rooms (docs/plans/phase-a.md step 8). Each room is one fight of
// the engine (a Boss-like or a Swarm-like room, scaled) or a pause with a choice. HP, potions
// and buffs carry from room to room; losing a room loses the run.
//   Boss, Swarm: one fight (exactly the step 7 fight), plus a twist room if the card has one.
//   Explore: three forks of two doors (Ambush, Rest, Shrine, Shortcut), then the guardian.
//   Waves: four waves with brutes, a pick of 1 of 3 buffs after each of the first three.
// The input each tick is { fire } in a fight or { pick } at a choice; time stops at a choice.
// Seeded like the fights: the same card plays the same run.
import { DT, createFight, heroStats, step, POLICIES, mulberry32 } from "./engine.js";

// Buffs last for the rest of the run. Shrines give one; Waves offer three to pick from.
export const BUFFS = {
  might: { name: "Might", about: "+15% damage", apply: (h) => (h.power *= 1.15) },
  ward: { name: "Ward", about: "+8% guard", apply: (h) => (h.guard = Math.min(0.6, h.guard + 0.08)) },
  focus: {
    name: "Focus", about: "the ability and the Nova charge 25% faster",
    apply: (h) => { h.chargeTime *= 0.8; h.novaMul = (h.novaMul || 1) * 0.8; },
  },
  thorns: { name: "Thorns", about: "a blow hurts its striker for 60% of it", apply: (h) => (h.thorns = (h.thorns || 0) + 0.6) },
  breath: { name: "Second breath", about: "heal 25% now", heal: 0.25 },
};
const SHRINE = ["might", "ward", "focus", "thorns"];
const WAVE_BUFFS = ["might", "ward", "focus", "thorns", "breath"];

export const DOORS = {
  ambush: { name: "Ambush", about: (d) => `a small fight, then a shrine: ${BUFFS[d.buff].name} (${BUFFS[d.buff].about})` },
  rest: { name: "Rest", about: () => "a campfire: heal 30%" },
  shrine: { name: "Shrine", about: (d) => `${BUFFS[d.buff].name}: ${BUFFS[d.buff].about}` },
  shortcut: { name: "Shortcut", about: () => "skip the next fork" },
};

// The tuning of the rooms (the career check holds every kind within 5 points of the others).
//   dmg: a damage scale on the room's enemies; boss.hp: the boss's HP scale; wave: makeSwarm's
//   spawns; ease: how much a twisted card's own rooms ease to make space for the twist room
export const RUN = {
  // per kind, a damage scale at1 × (1 + per × (level − 1)) × cls[class]: the kinds' win rates
  // drift apart with level (Boss fights get harder as the hero grows, Swarms easier) and each
  // class suits each kind differently (the Bow struggles in Waves); gatekeepers are exempt
  // (their own margins in rules.json). quick and direct: × (1 + quick × y + direct × x), as the
  // personality suits a kind (quick heroes do well in Explore and Waves); rule 7 keeps the
  // corners close
  kinds: {
    boss: { at1: 0.983, per: -0.0106, cls: { blade: 1.044, bow: 0.962, spark: 1.035 }, quick: 0.03, direct: 0 },
    swarm: { at1: 0.9, per: 0.072, cls: { blade: 1.017, bow: 0.976, spark: 0.95 }, quick: 0, direct: 0 },
    explore: { at1: 1.395, per: -0.0158, cls: { blade: 1.054, bow: 0.955, spark: 0.965 }, quick: 0.082, direct: 0 },
    waves: { at1: 0.75, per: 0.036, cls: { blade: 1.1, bow: 0.845, spark: 1.115 }, quick: 0.075, direct: -0.047 },
  },
  explore: {
    guardian: { boss: { hp: 0.7 }, dmg: 1, sprite: "guardian", name: "The Lantern Guardian" },
    ambush: { wave: { trickle: 3, pack: 3, brutes: 0, nova: 10 }, dmg: 1 },
    rest: 0.3,
  },
  waves: {
    dmg: 1,
    waves: [
      { trickle: 5, pack: 0, brutes: 0, nova: 10 },
      { trickle: 3, pack: 4, brutes: 1, nova: 12 },
      { trickle: 3, pack: 5, brutes: 1, nova: 12 },
      { trickle: 3, pack: 7, brutes: 2, nova: 14 },
    ],
  },
  twist: {
    swarm: { wave: { trickle: 2, pack: 5, brutes: 0, nova: 10 }, dmg: 1 },
    boss: { boss: { hp: 0.3 }, dmg: 1, sprite: "guardian", name: "A null sentinel" },
    waves: { wave: { trickle: 3, pack: 3, brutes: 1, nova: 10 }, dmg: 1 },
    ease: 0.93,
  },
};

// Conditions of hard places (game-loop.md 4.3), on the hero for the whole run. mul: a damage
// scale per kind, so a condition is as hard for every kind (the career check: ±5 points).
export const CONDS = {
  fog: { name: "Fog", about: "enemies strike sooner and can't be dodged", apply: (h) => { h.fog = true; h.dodge = 0; },
    mul: { boss: 1.08, swarm: 0.9, explore: 1.1, waves: 0.9 } },
  withered: { name: "Withered", about: "one potion fewer", apply: (h) => (h.potions = Math.max(0, h.potions - 1)),
    mul: { boss: 0.98, swarm: 1.02, explore: 1.1, waves: 1.01 } },
  cold: { name: "Bitter cold", about: "the ability and the Nova charge 20% slower",
    apply: (h) => { h.chargeTime *= 1.2; h.novaMul = (h.novaMul || 1) * 1.2; },
    mul: { boss: 1.09, swarm: 1.12, explore: 1.17, waves: 0.95 } },
};

// opts = { seed, kind: "boss"|"swarm"|"explore"|"waves", twist: "" or a kind, hero, difficulty,
//          gate (a gatekeeper: no kind scale), sprite and name (the Boss's, for the page),
//          cond (a hard place's condition), blessed (the region's shrine: one more potion) }
export function createRun(opts) {
  const r = mulberry32((opts.seed ^ 0x51ed27) >>> 0);
  const k = RUN.kinds[opts.kind];
  const kmul = opts.gate ? 1 : k.at1 * (1 + k.per * ((opts.hero.level || 1) - 1)) * (k.cls?.[opts.hero.cls] ?? 1) *
    (1 + (k.quick || 0) * (opts.hero.y || 0) + (k.direct || 0) * (opts.hero.x || 0));
  const run = {
    kind: opts.kind,
    twist: opts.twist && opts.twist !== opts.kind ? opts.twist : "",
    seed: opts.seed,
    difficulty: (opts.difficulty || 1) * kmul * (CONDS[opts.cond]?.mul[opts.kind] ?? 1),
    rng: r,
    roll: 0.8 + 0.4 * r(), // the run's luck: one roll for all its rooms
    plan: [],
    i: -1,
    room: null,
    choice: null,
    carry: startHero(opts),
    t: 0,
    rooms: 0, // fights started
    over: false,
    win: false,
    events: [],
  };
  run.plan = makePlan(run, opts);
  advance(run);
  return run;
}

// the hero before its first room, in the shape a room's hero carries over
function startHero({ hero, cond, blessed }) {
  const s = heroStats(hero);
  const h = { ...s, x: hero.x, y: hero.y, cls: hero.cls, hp: s.maxHp, potions: s.potions + (blessed ? 1 : 0), firstHit: true,
    secondWind: s.stacks.secondwind, fired: 0 };
  CONDS[cond]?.apply(h);
  return h;
}

const seedOf = (run) => Math.floor(run.rng() * 2 ** 32);
const pickOf = (run, list) => list[Math.floor(run.rng() * list.length)];

function makePlan(run, opts) {
  const plan = [];
  const ease = run.twist ? RUN.twist.ease : 1;
  const fight = (kind, o = {}) => ({ type: "fight", kind, seed: seedOf(run), ...o, dmg: (o.dmg || 1) * ease });
  const twistRooms = () => {
    const t = RUN.twist;
    if (run.twist === "swarm") return [fight("swarm", { ...t.swarm, label: "A pack blocks the way" })];
    if (run.twist === "boss") return [fight("boss", { ...t.boss, label: "A sentinel stands in the way" })];
    if (run.twist === "waves") return [fight("swarm", { ...t.waves, label: "A wave" }), buffChoice(run)];
    if (run.twist === "explore") return [fork(run, false)];
    return [];
  };
  if (run.kind === "boss" || run.kind === "swarm") {
    // the plain fight is exactly the step 7 fight: its own seed and luck
    const main = { type: "fight", kind: run.kind, seed: opts.seed, own: true, sprite: opts.sprite, name: opts.name,
      dmg: ease };
    if (run.kind === "swarm" && run.twist === "boss") plan.push(main, ...twistRooms());
    else plan.push(...twistRooms(), main);
  } else if (run.kind === "explore") {
    for (let f = 0; f < 3; f++) plan.push(fork(run, f < 2));
    plan.push(...twistRooms());
    plan.push(fight("boss", { ...RUN.explore.guardian, label: "The guardian" }));
  } else {
    const W = RUN.waves.waves;
    W.forEach((w, k) => {
      let room = fight("swarm", { wave: w, dmg: RUN.waves.dmg, label: `Wave ${k + 1} of ${W.length}` });
      // a twist turns the third wave into its kind
      if (k === 2 && run.twist === "boss") room = fight("boss", { ...RUN.twist.boss, label: "Wave 3: a sentinel" });
      if (k === 2 && run.twist === "swarm") room = fight("swarm", { wave: { ...w, pack: w.pack + 4 }, dmg: RUN.waves.dmg, label: "Wave 3: a big pack" });
      plan.push(room);
      if (k === 1 && run.twist === "explore") plan.push(fork(run, false));
      if (k < W.length - 1) plan.push(buffChoice(run));
    });
  }
  return plan;
}

function fork(run, shortcut) {
  const pool = ["ambush", "rest", "shrine"].concat(shortcut ? ["shortcut"] : []);
  const a = pickOf(run, pool);
  const b = pickOf(run, pool.filter((k) => k !== a));
  const door = (kind) => ({ kind, buff: kind === "ambush" || kind === "shrine" ? pickOf(run, SHRINE) : null });
  return { type: "fork", doors: [door(a), door(b)], seed: seedOf(run) };
}

function buffChoice(run) {
  const left = [...WAVE_BUFFS];
  const options = [];
  for (let k = 0; k < 3; k++) options.push(left.splice(Math.floor(run.rng() * left.length), 1)[0]);
  return { type: "buff", options };
}

// What the page shows for the choice the run waits on: [{ key, name, about }]
export function choiceOptions(run) {
  const c = run.choice;
  if (!c) return [];
  if (c.type === "fork") return c.doors.map((d) => ({ key: d.kind, name: DOORS[d.kind].name, about: DOORS[d.kind].about(d) }));
  return c.options.map((k) => ({ key: k, name: BUFFS[k].name, about: BUFFS[k].about }));
}

function heal(run, frac, why) {
  const h = run.carry;
  const amount = Math.min(h.maxHp - h.hp, frac * h.maxHp);
  h.hp += amount;
  run.events.push({ type: "heal", amount: Math.round(amount), why });
}

function buff(run, key, why) {
  const b = BUFFS[key];
  if (b.heal) heal(run, b.heal, b.name);
  else b.apply(run.carry);
  run.events.push({ type: "buff", key, name: b.name, why });
}

// the next item of the plan: a fight starts, a choice waits, the end wins
function advance(run) {
  for (;;) {
    run.i++;
    run.room = null;
    if (run.i >= run.plan.length) {
      run.over = true;
      run.win = true;
      run.events.push({ type: "end", win: true });
      return;
    }
    const it = run.plan[run.i];
    if (it.skip) continue;
    if (it.type === "shrine") {
      buff(run, it.buff, "Shrine");
      continue;
    }
    if (it.type === "fork" || it.type === "buff") {
      run.choice = it;
      run.events.push({ type: "choice", choice: it.type });
      return;
    }
    run.rooms++;
    run.room = createFight({
      seed: it.seed, kind: it.kind, hero: { cls: run.carry.cls, x: run.carry.x, y: run.carry.y, stance: "steady" },
      difficulty: run.difficulty, dmg: it.dmg, roll: it.own ? undefined : run.roll, boss: it.boss, wave: it.wave,
      sprite: it.sprite, name: it.name, carry: run.carry,
    });
    // the first room keeps its own fresh charge like a plain fight; carry the rest
    run.events.push({ type: "room", label: it.label || "", kind: it.kind, n: run.rooms });
    return;
  }
}

function choose(run, k) {
  const c = run.choice;
  run.choice = null;
  if (c.type === "buff") {
    buff(run, c.options[Math.max(0, Math.min(c.options.length - 1, k))], "Buff");
  } else {
    const d = c.doors[Math.max(0, Math.min(c.doors.length - 1, k))];
    run.events.push({ type: "door", kind: d.kind });
    if (d.kind === "rest") heal(run, RUN.explore.rest, "Rest");
    else if (d.kind === "shrine") buff(run, d.buff, "Shrine");
    else if (d.kind === "shortcut") {
      const next = run.plan.findIndex((p, j) => j > run.i && p.type === "fork");
      if (next >= 0) run.plan[next].skip = true;
    } else if (d.kind === "ambush") {
      run.plan.splice(run.i + 1, 0,
        { type: "fight", kind: "swarm", seed: c.seed, ...RUN.explore.ambush, dmg: RUN.explore.ambush.dmg * (run.twist ? RUN.twist.ease : 1), label: "Ambush!" },
        { type: "shrine", buff: d.buff });
    }
  }
  advance(run);
}

// one tick: input = { fire } in a fight, { pick: index } at a choice (time waits for it)
export function runStep(run, input = {}) {
  run.events = [];
  if (run.over) return run;
  if (run.choice) {
    if (input.pick != null) choose(run, input.pick);
    return run;
  }
  const room = run.room;
  step(room, !!input.fire);
  run.events.push(...room.events);
  run.t += DT;
  if (!room.over) return run;
  if (!room.win) {
    run.over = true;
    run.win = false;
    run.carry = room.hero;
    return run;
  }
  const h = room.hero;
  run.carry = { ...h, hp: Math.max(1, h.hp) };
  advance(run);
  return run;
}

// Who picks at a choice. "resolve" is the hero's own default (what Resolve plays): rest below
// half HP, else a shrine; the first buff offered. "good" weighs HP against strength.
export const PICKS = {
  resolve(run) {
    const c = run.choice;
    if (c.type === "buff") return 0;
    const low = run.carry.hp < 0.5 * run.carry.maxHp;
    return best(c.doors.map((d) => d.kind), low ? ["rest", "shrine", "shortcut", "ambush"] : ["shrine", "ambush", "shortcut", "rest"]);
  },
  good(run) {
    const c = run.choice;
    const hp = run.carry.hp / run.carry.maxHp;
    if (c.type === "buff") return best(c.options, hp < 0.45 ? ["breath", "ward", "might", "focus", "thorns"] : ["might", "focus", "thorns", "ward", "breath"]);
    return best(c.doors.map((d) => d.kind), hp < 0.65 ? ["rest", "shrine", "shortcut", "ambush"] : hp > 0.85 ? ["ambush", "shrine", "shortcut", "rest"] : ["shrine", "shortcut", "ambush", "rest"]);
  },
  careless() {
    return 0;
  },
};

function best(have, order) {
  for (const k of order) {
    const i = have.indexOf(k);
    if (i >= 0) return i;
  }
  return 0;
}

// Runs a whole card with a policy for the fire button and one for the choices.
export function simulateRun(opts, policy, pick = PICKS.resolve) {
  const run = createRun(opts);
  while (!run.over) {
    if (run.choice) runStep(run, { pick: pick(run) });
    else runStep(run, { fire: policy(run.room) });
  }
  return { win: run.win, t: run.t, rooms: run.rooms, hp: Math.max(0, run.carry.hp) / run.carry.maxHp };
}

export { POLICIES };
