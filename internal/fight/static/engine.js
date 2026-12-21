// Fight engine (from the phase A battle prototype, now the game's; docs/plans/phase-a.md step 6).
// Pure and seeded: no DOM, no clock. The same seed and the same inputs give the same fight,
// so the page and the headless check (check.js, node) run exactly this code.
//
// Time moves in ticks of DT seconds. step(state, fire) advances one tick; `fire` is the
// player's one real choice (Boss: the big ability, Swarm: the one area attack).

export const DT = 0.1;
export const MAX_TIME = 150; // a fight that runs this long is lost (the enemy outlasts you)

// ---------- seeded randomness ----------

export function mulberry32(seed) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

// ---------- content ----------

// Classes are how the hero fights (the player's pick). Kind-neutral on purpose: every class
// hits one target at a time; the area attack in the Swarm is the same move for all.
export const CLASSES = {
  blade: { name: "Blade", hp: 550, power: 23, guard: 0.18, interval: 1.1, charge: 11, abilityMul: 5,
    ability: "Cleave", about: "melee: tough, steady hits" },
  bow: { name: "Bow", hp: 500, power: 18, guard: 0.12, interval: 0.7, charge: 10, abilityMul: 7,
    ability: "Piercing shot", about: "ranged: fast, light hits" },
  spark: { name: "Spark", hp: 470, power: 32, guard: 0.08, interval: 1.45, charge: 8.5, abilityMul: 4.5,
    ability: "Flare", about: "caster: slow, heavy hits, quick charge" },
};

// Stance: chosen before the fight.
export const STANCES = {
  careful: { name: "Careful", power: 0.92, guard: 0.1, potion: 0.03 },
  steady: { name: "Steady", power: 1, guard: 0, potion: 0 },
  allin: { name: "All-in", power: 1.08, guard: -0.1, potion: -0.03 },
};

// Personality: x = Look (-1, patient) ↔ Do (+1, direct); y = Deliberate (-1) ↔ Quick (+1).
// Same names and thresholds as internal/encounter/personality.go.
export const CORNERS = {
  Tactician: { x: -0.7, y: -0.7 },
  Scout: { x: -0.7, y: 0.7 },
  Brawler: { x: 0.7, y: -0.7 },
  Reckless: { x: 0.7, y: 0.7 },
  Balanced: { x: 0, y: 0 },
};

export function cornerName(x, y) {
  if (Math.hypot(x, y) < 0.25) return "Balanced";
  if (x < 0 && y < 0) return "Tactician";
  if (x < 0) return "Scout";
  if (y < 0) return "Brawler";
  return "Reckless";
}

export function tendencies(x, y) {
  const out = [];
  const say = (v, low, high) => {
    const a = Math.abs(v);
    if (a < 0.25) return;
    for (const p of v < 0 ? low : high) out.push((a < 0.6 ? "tends to " : "always ") + p[a < 0.6 ? 0 : 1]);
  };
  say(x, [["study the enemy and wait for an opening", "studies the enemy and waits for an opening"]],
    [["attack at once", "attacks at once"]]);
  say(y, [["save its ability for the right moment", "saves its ability for the right moment"],
    ["drink potions late", "drinks potions late"]],
    [["use its ability as soon as it's ready", "uses its ability as soon as it's ready"],
      ["drink potions early", "drinks potions early"]]);
  if (!out.length) out.push("adapts to the fight");
  return out;
}

// Balance knobs per kind, set by `node check.js tune` (see README.md). Each personality axis
// and class pays off differently in a Boss and a Swarm; these even them out so every class
// and corner wins about as often on Resolve, in both kinds.
//   dmg:    enemy damage scale (the difficulty)
//   cls:    damage taken per class
//   direct: per class, how much more damage a direct hero takes than a patient one (its
//           price for swinging at once)
//   quick:  per class, how much less damage a quick hero takes than a deliberate one (its
//           compensation for firing without waiting for the moment)
//   centre: per class, how much more damage a hero near the middle takes (middling heroes
//           can get the most out of a kind's default timing)
export const TUNE = {
  boss: { dmg: 1.687, cls: { blade: 1.002, bow: 1.034, spark: 0.952 },
    direct: { blade: 0.057, bow: 0.05, spark: 0.055 }, quick: { blade: -0.128, bow: -0.079, spark: 0.057 },
    centre: { blade: -0.029, bow: 0.05, spark: 0.051 } },
  swarm: { dmg: 4.823, cls: { blade: 0.965, bow: 1.295, spark: 0.895 },
    direct: { blade: 0.24, bow: 0.243, spark: 0.301 }, quick: { blade: -0.006, bow: 0.025, spark: -0.027 },
    centre: { blade: -0.008, bow: -0.035, spark: -0.043 } },
};

// ---------- passives ----------
// Picked on the hero page, 1 of 3 per class at levels 5 and 10 (docs/plans/phase-a.md step 7;
// names and the lists per class and level are in rules.json). Each changes a stat or a rule.
//   guard: added; power, speed, hp, ability: multipliers; charge: charge time multiplier;
//   crit: added; flags: potions3 (a third potion), mend (potions heal 50%), fury (below 40% HP
//   attacks 25% faster), firstcrit (the first hit crits), nimble (dodge 20%), primed (starts
//   with half a charge)
export const PASSIVES = {
  iron: { guard: 0.06 },
  cleaver: { ability: 1.25 },
  flask: { flags: ["potions3"] },
  thick: { hp: 1.12 },
  fury: { flags: ["fury"] },
  primed: { flags: ["primed"] },
  eagle: { crit: 0.06 },
  quickdraw: { speed: 1.1 },
  firstcrit: { flags: ["firstcrit"] },
  pierce: { ability: 1.25 },
  nimble: { flags: ["nimble"] },
  focus: { charge: 0.85 },
  bright: { ability: 1.2 },
  ward: { guard: 0.06 },
  overload: { power: 1.08 },
  mend: { flags: ["mend"] },
};

// ---------- hero ----------

// hero = { cls, stance, x, y, level, items: [{slot, name, rarity, stats, effect}], passives: [key] }
export function heroStats(hero) {
  const c = CLASSES[hero.cls];
  const st = STANCES[hero.stance];
  const lvl = 1 + 0.03 * ((hero.level || 1) - 1);
  const sum = { power: 0, guard: 0, speed: 0, focus: 0, hp: 0 };
  const effects = new Set();
  const stacks = { opener: 0, secondwind: 0, steady: 0 }; // epic effects stack, one per item
  for (const it of hero.items || []) {
    for (const k in it.stats || {}) sum[k] += it.stats[k];
    if (it.effect) {
      effects.add(it.effect);
      stacks[it.effect] = (stacks[it.effect] || 0) + 1;
    }
  }
  const p = { guard: 0, power: 1, speed: 1, hp: 1, ability: 1, charge: 1, crit: 0 };
  for (const key of hero.passives || []) {
    const ps = PASSIVES[key];
    if (!ps) continue;
    p.guard += ps.guard || 0;
    p.crit += ps.crit || 0;
    for (const k of ["power", "speed", "hp", "ability", "charge"]) p[k] *= ps[k] || 1;
    for (const f of ps.flags || []) effects.add(f);
  }
  const quick = (hero.y + 1) / 2; // 0 deliberate .. 1 quick
  return {
    maxHp: Math.round(c.hp * lvl * (1 + sum.hp) * p.hp),
    power: c.power * lvl * st.power * (1 + sum.power) * p.power,
    guard: Math.min(0.6, c.guard + st.guard + sum.guard + p.guard),
    interval: c.interval / (1 + sum.speed) / p.speed,
    // quick heroes charge faster: they fire often, deliberate ones fire well
    chargeTime: ((c.charge * (1.12 - 0.24 * quick)) / (1 + sum.focus)) * p.charge,
    quick,
    crit: 0.05 + sum.focus / 3 + p.crit,
    abilityMul: c.abilityMul * p.ability,
    potionAt: 0.35 + 0.05 * hero.y + st.potion,
    potions: effects.has("potions3") ? 3 : 2,
    potionHeal: effects.has("mend") ? 0.5 : 0.35,
    dodge: effects.has("nimble") ? 0.2 : 0.12,
    effects,
    stacks,
  };
}

// ---------- fight ----------

// opts = { seed, kind: "boss"|"swarm", hero, difficulty (1 = first region) }, and for a room of
// a run (run.js): roll (the run's luck), dmg (a damage scale), boss: {hp} (an HP scale), wave:
// a Swarm wave's spawns (makeSwarm), sprite and name (what the page draws), carry (the hero as
// the last room left it: HP, potions, buffs).
export function createFight(opts) {
  const rng = mulberry32(opts.seed);
  const s = heroStats(opts.hero);
  const state = {
    kind: opts.kind,
    seed: opts.seed,
    difficulty: (opts.difficulty || 1) * (opts.dmg || 1),
    sprite: opts.sprite,
    name: opts.name,
    // how strong this encounter's enemies are, rolled once: a fight's luck, so the win rate
    // falls smoothly with difficulty instead of off a cliff
    roll: opts.roll ?? 0.8 + 0.4 * rng(),
    rng,
    t: 0,
    over: false,
    win: false,
    events: [],
    hero: {
      ...s,
      x: opts.hero.x,
      y: opts.hero.y,
      cls: opts.hero.cls,
      hp: s.maxHp,
      atk: 0.5,
      charge: Math.min(1, (opts.kind === "boss" ? 0.4 : 0) + (s.effects.has("primed") ? 0.5 : 0)),
      readyFor: 0,
      skill: 0,
      potions: s.potions,
      drinkCd: 0,
      firstHit: true,
      secondWind: s.stacks.secondwind, // heals left: one per Second wind item
      // how big a group the hero waits for before its own Nova (Resolve): 6 quick … 8
      // deliberate, drawn per fight so it moves smoothly with the slider
      novaAt: Math.floor(6 + 2 * (1 - s.quick) + rng()),
      fired: 0,
    },
  };
  if (opts.carry) {
    // a later room of a run: the hero arrives as the last room left it; the move's charge,
    // swing and drink timers start fresh
    const keep = { atk: state.hero.atk, charge: state.hero.charge, readyFor: 0, skill: 0, drinkCd: 0, novaAt: state.hero.novaAt };
    Object.assign(state.hero, opts.carry, keep);
  }
  if (opts.kind === "boss") state.boss = makeBoss(state, opts.boss);
  else state.swarm = makeSwarm(state, opts.wave);
  return state;
}

export function canFire(state) {
  if (state.over) return false;
  if (state.kind === "swarm" && state.swarm.novaUsed) return false;
  return state.hero.charge >= 1;
}

// How the hero acts this instant: patience a (0 patient .. 1 direct); the Steady hand trait
// makes a hero below 30% HP act patient.
function directness(h) {
  let x = h.x;
  if (h.effects.has("steady") && h.hp < 0.3 * h.maxHp) x = Math.min(x, -0.6);
  return (x + 1) / 2;
}

export function step(state, fire) {
  state.events = [];
  if (state.over) return state;
  const h = state.hero;
  if (fire && canFire(state)) useMove(state);

  // charge: in the Boss it is the class ability (the player's choice); in the Swarm it is the
  // Nova (single use, the player's choice) and the class ability fires by itself
  const swarm = state.kind === "swarm";
  if (!(swarm && state.swarm.novaUsed)) {
    if (h.charge < 1) h.charge = Math.min(1, h.charge + DT / (swarm ? state.swarm.novaCharge * (h.novaMul || 1) : h.chargeTime));
    if (h.charge >= 1) h.readyFor += DT;
  }
  if (swarm) {
    h.skill = Math.min(1, h.skill + DT / h.chargeTime);
    if (h.skill >= 1 && alive(state) >= 3) swarmSkill(state);
  }

  heroAttack(state);
  if (state.kind === "boss") bossTick(state);
  else swarmTick(state);
  potions(state);

  state.t += DT;
  if (!state.over && h.hp <= 0) end(state, false);
  if (!state.over && state.t >= MAX_TIME) end(state, false, "time");
  return state;
}

function end(state, win, why) {
  if (state.over) return;
  state.over = true;
  state.win = win;
  state.events.push({ type: "end", win, why });
}

function roll(state, lo, hi) {
  return lo + (hi - lo) * state.rng();
}

function heroAttack(state) {
  const h = state.hero;
  if (state.over) return; // the move may have just won the fight
  h.atk -= DT;
  if (h.drinkCd > 0) h.drinkCd -= DT;
  if (h.atk > 0) return;
  const a = directness(h);
  const target = state.kind === "boss" ? state.boss : swarmTarget(state);
  if (!target) return;
  // a patient hero swings slower (it studies the enemy), hits openings harder and takes less
  // damage (heroHurt); a direct one swings at once
  const open = isOpen(state, target);
  let dmg = h.power * roll(state, 0.9, 1.1);
  if (open) dmg *= 1.2 + 0.2 * (1 - a);
  let crit = false;
  if (state.rng() < h.crit || (h.firstHit && h.effects.has("firstcrit"))) {
    dmg *= 1.8;
    crit = true;
  }
  if (h.firstHit && h.stacks.opener) dmg *= 2 * h.stacks.opener; // 2 + 2 + …: ×2, ×4, ×6
  h.firstHit = false;
  dealDamage(state, target, dmg, { crit, open });
  // carry the remainder: resetting to the full interval would round it up to whole ticks
  const fury = h.effects.has("fury") && h.hp < 0.4 * h.maxHp ? 1.25 : 1;
  h.atk = Math.max(h.atk, -DT) + (h.interval * (1.1 - 0.2 * a)) / fury;
}

function heroHurt(state, dmg, from) {
  const h = state.hero;
  const a = directness(h);
  if (from !== "slam" && state.rng() < h.dodge) {
    state.events.push({ type: "dodge" });
    return;
  }
  const k = TUNE[state.kind];
  const steady = h.effects.has("steady") && h.hp < 0.3 * h.maxHp ? 0.8 ** h.stacks.steady : 1;
  const taken = steady * dmg * (1 - h.guard) * (1 + k.direct[h.cls] * (a - 0.5)) * (1 - k.quick[h.cls] * (h.quick - 0.5)) *
    (1 + k.centre[h.cls] * (1 - h.x * h.x) * (1 - h.y * h.y)) * k.cls[h.cls] * k.dmg * state.roll * state.difficulty;
  h.hp -= taken;
  state.events.push({ type: "hurt", amount: Math.round(taken), from });
  if (h.thorns && h.hp > 0) {
    // a run buff: the blow hurts whoever struck it
    const by = state.kind === "boss" ? state.boss : state.swarm.enemies.find((e) => e.id === from && !e.dead);
    if (by) dealDamage(state, by, taken * h.thorns, { thorns: true });
  }
  if (h.secondWind > 0 && h.hp > 0 && h.hp < 0.25 * h.maxHp) {
    h.secondWind--;
    heal(state, 0.15, "Second wind");
  }
}

function heal(state, frac, why) {
  const h = state.hero;
  const amount = Math.min(h.maxHp - h.hp, frac * h.maxHp);
  h.hp += amount;
  state.events.push({ type: "heal", amount: Math.round(amount), why });
}

function potions(state) {
  const h = state.hero;
  if (state.over || h.potions <= 0 || h.drinkCd > 0 || h.hp <= 0) return;
  let at = h.potionAt;
  if (h.effects.has("steady") && h.hp < 0.3 * h.maxHp) at += 0.1 * h.stacks.steady;
  if (h.hp < at * h.maxHp) {
    h.potions--;
    h.drinkCd = 3;
    heal(state, h.potionHeal, "Potion");
  }
}

function useMove(state) {
  const h = state.hero;
  h.charge = 0;
  h.readyFor = 0;
  h.fired++;
  if (state.kind === "boss") bossAbility(state);
  else nova(state);
}

function dealDamage(state, target, dmg, info) {
  if (state.kind === "boss") {
    const b = state.boss;
    if (b.phase === "shield") dmg *= 0.15;
    if (b.phase === "exposed") dmg *= info.ability ? 1 : 1.6;
  }
  dmg = Math.round(dmg);
  target.hp -= dmg;
  state.events.push({ type: "hit", target: target.id, amount: dmg, ...info });
  if (state.kind === "boss") {
    const b = state.boss;
    if (!b.enraged && b.hp < 0.3 * b.maxHp && b.hp > 0) {
      b.enraged = true;
      state.events.push({ type: "say", who: "boss", text: "Enrage!" });
    }
    if (b.hp <= 0) end(state, true);
  } else if (target.hp <= 0) {
    target.dead = true;
    state.events.push({ type: "kill", target: target.id });
    swarmCheckWin(state);
  }
}

function isOpen(state, target) {
  if (state.kind === "boss") return state.boss.phase === "exposed" || state.boss.recover > 0;
  return target.recover > 0;
}

// ---------- the Boss ----------
// One strong enemy with a readable rhythm: 1–3 blows, a WIND-UP (telegraphed slam), then it
// stands EXPOSED; sometimes it raises a SHIELD after that (takes almost nothing). Firing the
// ability into the wind-up interrupts the slam. Below 30% it enrages: faster, harder, shorter
// wind-up.

const BOSS = { hp: 2600, blow: 22, interval: 1.9, slam: 3, windup: 2.2, exposed: 2.6, shield: 3, shieldChance: 0.45 };

function makeBoss(state, o = {}) {
  const hp = Math.round(BOSS.hp * (o.hp || 1));
  return {
    id: "boss",
    hp,
    maxHp: hp,
    phase: "normal",
    timer: 0,
    phaseLen: 0,
    atk: state.hero.fog ? DT : 1.5, // out of the fog the first blow comes at once
    recover: 0,
    blowsLeft: 1 + Math.floor(state.rng() * 3),
    enraged: false,
  };
}

function bossTick(state) {
  const b = state.boss;
  if (state.over) return;
  const rage = b.enraged ? 1 : 0;
  if (b.recover > 0) b.recover -= DT;
  if (b.phase === "normal") {
    b.atk -= DT;
    if (b.atk > 0) return;
    if (b.blowsLeft <= 0) {
      setPhase(state, "windup", BOSS.windup - 0.6 * rage);
      return;
    }
    heroHurt(state, BOSS.blow * (1 + 0.3 * rage) * roll(state, 0.6, 1.4), "blow");
    b.recover = 0.6;
    b.blowsLeft--;
    b.atk += BOSS.interval * (1 - 0.3 * rage);
    return;
  }
  b.timer -= DT;
  if (b.timer > 0) return;
  if (b.phase === "windup") {
    heroHurt(state, BOSS.blow * BOSS.slam * (1 + 0.3 * rage), "slam");
    setPhase(state, "exposed", BOSS.exposed);
  } else if (b.phase === "exposed" && state.rng() < BOSS.shieldChance) {
    setPhase(state, "shield", BOSS.shield);
  } else {
    setPhase(state, "normal", 0);
    b.atk = 0.8;
    b.blowsLeft = 1 + Math.floor(state.rng() * 3);
  }
}

function setPhase(state, phase, len) {
  const b = state.boss;
  b.phase = phase;
  b.timer = len;
  b.phaseLen = len;
  if (phase !== "normal") state.events.push({ type: "phase", phase });
}

function bossAbility(state) {
  const h = state.hero;
  const b = state.boss;
  let dmg = h.power * h.abilityMul * roll(state, 0.95, 1.05);
  let tag = "";
  if (b.phase === "windup") {
    tag = "Interrupted!";
    setPhase(state, "exposed", 2); // staggered: a shorter opening, and no slam
  } else if (b.phase === "exposed") {
    dmg *= 2.6;
    tag = "Exposed!";
  } else if (b.phase === "shield") {
    tag = "Blocked";
  } else {
    dmg *= 0.75; // the boss braces outside its openings
  }
  state.events.push({ type: "ability", tag });
  dealDamage(state, b, dmg, { ability: true, tag });
}

// ---------- the Swarm ----------
// Many weak enemies: a trickle, a first pack, another trickle, then a bigger final horde.
// Packs are announced a few seconds ahead. Only the front few can strike at once (the rest
// crowd behind), so a pile-up hurts steadily instead of all at once. The one area attack
// (Nova) is single use and hits everything on the field.

const SWARM = { hp: 60, blow: 7.5, interval: 1.8, nova: 4.2, novaCharge: 24, skill: 0.45, front: 4 };
// The brute (Waves): a slow, tough null creature that winds up a heavy blow (shown for
// BRUTE.windup seconds before it lands).
export const BRUTE = { hp: 4, blow: 2.6, interval: 3.6, windup: 1.2 };

// wave (Waves and twist rooms): { trickle, pack, brutes, nova }: a trickle of single enemies,
// then one announced pack with the brutes in it; nova is the Nova's charge time
function makeSwarm(state, wave) {
  const r = state.rng;
  const spawns = [];
  const add = (t, surge, brute = false) => spawns.push({ t: Math.max(0.5, t), surge, brute });
  if (wave) {
    for (let i = 0; i < wave.trickle; i++) add(1.5 + i * 2.4 + (r() - 0.5) * 1.2, 0);
    const s1 = 1.5 + wave.trickle * 2.4 + 2 + r() * 2;
    for (let i = 0; i < wave.pack; i++) add(s1 + i * 0.05, 1, i < (wave.brutes || 0));
    spawns.sort((p, q) => p.t - q.t);
    const surges = wave.pack ? [s1] : [];
    return { spawns, next: 0, enemies: [], novaUsed: false, surges, warned: surges.map(() => false),
      total: spawns.length, nextId: 1, novaCharge: wave.nova || SWARM.novaCharge, crowd: Math.max(3, wave.pack) };
  }
  const n1 = 5 + Math.floor(r() * 3), p1 = 5 + Math.floor(r() * 3);
  const n2 = 4 + Math.floor(r() * 3), p2 = 8 + Math.floor(r() * 4);
  for (let i = 0; i < n1; i++) add(2 + i * 3 + (r() - 0.5) * 1.6, 0);
  const s1 = 20 + r() * 6;
  for (let i = 0; i < p1; i++) add(s1 + i * 0.05, 1);
  for (let i = 0; i < n2; i++) add(s1 + 9 + i * 3.2 + (r() - 0.5) * 1.6, 0);
  const s2 = s1 + 27 + r() * 8;
  for (let i = 0; i < p2; i++) add(s2 + i * 0.05, 2);
  spawns.sort((p, q) => p.t - q.t);
  return {
    spawns,
    next: 0,
    enemies: [],
    novaUsed: false,
    surges: [s1, s2],
    warned: [false, false],
    total: spawns.length,
    nextId: 1,
    novaCharge: SWARM.novaCharge,
    crowd: 99, // the biggest group Resolve waits for
  };
}

// Every hero finishes off the weakest of the front few.
function swarmTarget(state) {
  const front = state.swarm.enemies.filter((e) => !e.dead).slice(0, SWARM.front);
  let best = null;
  for (const e of front) if (!best || e.hp < best.hp) best = e;
  return best;
}

export function alive(state) {
  return state.kind === "swarm" ? state.swarm.enemies.filter((e) => !e.dead).length : state.over ? 0 : 1;
}

// seconds until the next announced surge, or null
export function nextSurge(state) {
  const sw = state.swarm;
  for (const s of sw.surges) if (s > state.t) return s - state.t;
  return null;
}

function swarmTick(state) {
  const sw = state.swarm;
  if (state.over) return;
  sw.surges.forEach((s, i) => {
    if (!sw.warned[i] && state.t >= s - 4) {
      sw.warned[i] = true;
      const last = i === sw.surges.length - 1 && sw.surges.length > 1;
      state.events.push({ type: "say", who: "swarm", text: last ? "The horde is coming!" : "A pack is coming!" });
    }
  });
  while (sw.next < sw.spawns.length && sw.spawns[sw.next].t <= state.t) {
    const sp = sw.spawns[sw.next++];
    const hp = Math.round(SWARM.hp * (sp.brute ? BRUTE.hp : 1) * roll(state, 0.75, 1.25));
    const wait = (sp.brute ? 2 : 1) + state.rng() * 1.2;
    sw.enemies.push({ id: "e" + sw.nextId++, hp, maxHp: hp, atk: state.hero.fog ? wait * 0.8 : wait,
      recover: 0, born: state.t, surge: sp.surge, brute: sp.brute });
    state.events.push({ type: "spawn" });
  }
  let front = 0;
  for (const e of sw.enemies) {
    if (e.dead) continue;
    if (e.recover > 0) e.recover -= DT;
    if (++front > SWARM.front) continue; // crowding behind, waiting for a gap
    e.atk -= DT;
    if (e.brute) e.winding = e.atk < BRUTE.windup; // the page shows the wind-up
    if (e.atk <= 0) {
      heroHurt(state, SWARM.blow * (e.brute ? BRUTE.blow : 1) * roll(state, 0.6, 1.4), e.id);
      e.recover = 0.7;
      e.atk += SWARM.interval * (e.brute ? BRUTE.interval / SWARM.interval : 1) * roll(state, 0.9, 1.1);
      if (state.hero.hp <= 0) return;
    }
  }
}

function swarmCheckWin(state) {
  const sw = state.swarm;
  if (sw.next >= sw.spawns.length && sw.enemies.every((e) => e.dead)) end(state, true);
}

// The class ability in the Swarm: fired by the hero once three are in front, hits those three.
function swarmSkill(state) {
  const h = state.hero;
  h.skill = 0;
  state.events.push({ type: "skill" });
  for (const e of state.swarm.enemies.filter((x) => !x.dead).slice(0, 3)) {
    if (state.over) return;
    dealDamage(state, e, h.power * h.abilityMul * SWARM.skill * roll(state, 0.9, 1.1), { skill: true });
  }
}

function nova(state) {
  const sw = state.swarm;
  const h = state.hero;
  sw.novaUsed = true;
  state.events.push({ type: "ability", tag: "Nova!" });
  for (const e of sw.enemies) {
    if (e.dead || state.over) continue;
    dealDamage(state, e, h.power * SWARM.nova * roll(state, 0.9, 1.1), { ability: true });
    e.atk = Math.max(e.atk, 1.2); // knocked back
  }
}

// ---------- policies: who decides when to fire ----------
// Each returns true when the move should fire now. "resolve" is the hero's own default
// (its personality): what the Resolve button plays and what a glance-only visit gets.

export const POLICIES = {
  // The hero's temperament. It never fires into a shield (it can see it), but it doesn't
  // read the wind-up: interrupting is the player's insight.
  resolve(state) {
    const h = state.hero;
    if (!canFire(state)) return false;
    const quick = (h.y + 1) / 2;
    if (state.kind === "boss") {
      const b = state.boss;
      if (b.phase === "shield") return false;
      if (b.phase === "exposed") return true;
      return h.readyFor >= 1.5 + (1 - quick) * 4.5;
    }
    const n = alive(state);
    if (h.hp < 0.3 * h.maxHp && n >= 3) return true;
    return n >= Math.min(h.novaAt, state.swarm.crowd);
  },

  // A player who reads the fight: interrupt the wind-up or hit the exposed boss, never the
  // shield; in the Swarm, save the Nova for the big final horde unless about to fall.
  good(state) {
    const h = state.hero;
    if (!canFire(state)) return false;
    if (state.kind === "boss") {
      const b = state.boss;
      if (b.phase === "windup" || b.phase === "exposed") return true;
      if (b.phase === "shield") return false;
      if (b.hp <= h.power * h.abilityMul * 0.95) return true;
      return h.readyFor >= 14;
    }
    const n = alive(state);
    const sw = state.swarm;
    const hordeIn = sw.spawns.length - sw.next;
    if (h.hp < 0.25 * h.maxHp && n >= 4) return true;
    const last = sw.surges[sw.surges.length - 1] ?? 0;
    return state.t >= last && (n >= Math.min(8, sw.crowd) || hordeIn === 0);
  },

  // A careless player: presses the button the moment it lights up.
  careless(state) {
    return canFire(state);
  },
};

// Runs one fight with a policy for the choice; returns a summary.
export function simulate(opts, policy) {
  const state = createFight(opts);
  while (!state.over) step(state, policy(state));
  return { win: state.win, t: state.t, hp: Math.max(0, state.hero.hp) / state.hero.maxHp, fired: state.hero.fired };
}
