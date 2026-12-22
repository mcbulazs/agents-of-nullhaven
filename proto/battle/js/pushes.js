// The live fight test's rules (docs/design/guild.md 10). Pure: no DOM, no clock. The receiver
// runs it on live events; the check runs it on made-up days; the same log and seed always
// give the same fight, so a finished place can be replayed with other discoveries.
//
// A push is one turn of the agent and always weighs 1. Every action spends a share of what is
// left, and the last blow spends the rest. The enemy answers in the same shares.

export const PUSHES = 5;
export const SLOTS = 2;

export const T = {
  health: 100, foe: 100, spend: 0.16, quiet: 0.08,
  power: 22.5,        // enemy health one push takes, on average
  answer: 25,         // health one push costs, on average
  weak: 1.12,         // a blow at a weak spot...
  exposed: 1.12,      // ...and what looking for it costs: the enemy's answer to a look
  fall: 9, riseHeal: 3, fury: 0.15, legs: 0.6, swing: 4,
};

export const PLACES = [
  { name: "The Old Mill", enemy: "The Mill Guardian", art: "guardian", far: "far", trait: "relentless" },
  { name: "The Broken Toll", enemy: "The Toll Knight", art: "gate-knight", far: "far-road", trait: "cruel" },
  { name: "Ash Hollow", enemy: "The Hollow Brute", art: "brute", far: "far-edge", trait: "hide" },
];
export const TRAITS = {
  relentless: { name: "Relentless", text: "Hits more often, and a little harder overall." },
  cruel: { name: "Cruel", text: "Being knocked down hurts far more." },
  hide: { name: "Thick hide", text: "Blows do less, unless a weak spot was found first." },
};
export const HOUSES = {
  smithy: {
    name: "Smithy", text: "Helps in every fight: enemies always hit back.",
    has: {
      plate: { name: "Better plate", text: "+12 health" },
      edges: { name: "Keen edges", text: "Blows hit 15% harder" },
      shields: { name: "Tower shields", text: "Half the damage while looking or gathering strength" },
      spikes: { name: "Spiked pauldrons", text: "Every enemy blow gives 15% back" },
    },
  },
  infirmary: {
    name: "Infirmary", text: "Helps when your Claude fails and recovers, and between pushes.",
    has: {
      bandages: { name: "Field bandages", text: "Getting back up heals 10 more" },
      salts: { name: "Smelling salts", text: "Being knocked down hurts 70% less" },
      broth: { name: "Hot broth", text: "+3 health after every push" },
      tonic: { name: "Bitter tonic", text: "Below 40 health, blows hurt 25% less" },
    },
  },
};

/** A roll between 0.85 and 1.15 that depends only on the seed and where in the fight it falls. */
function roll(seed, n) {
  let x = (seed ^ Math.imul(n + 1, 0x9e3779b1)) >>> 0;
  x = Math.imul(x ^ (x >>> 16), 0x45d9f3b); x = Math.imul(x ^ (x >>> 16), 0x45d9f3b);
  return 0.85 + 0.3 * (((x ^ (x >>> 16)) >>> 0) / 2 ** 32);
}

export function newFight(place, seed, guild) {
  // some enemies are tougher than others, by up to 15% either way
  const tough = roll(seed, 99999);
  const on = [...guild.smithy, ...guild.infirmary], max = T.health + (on.includes("plate") ? 12 : 0);
  return {
    place, seed, tough, on, max, hp: max, foe: T.foe, foeRaw: T.foe, push: 0, open: false, left: 0, gathered: 0, weak: false,
    down: false, falls: 0, fury: 0, owed: 0, n: 0, allFalls: 0, rises: 0, result: null,
    helped: on.includes("plate") ? { plate: 12 } : {}, log: [],
  };
}

/** Plays one event and returns what happened, in order. Kinds: prompt look strike other ally quiet end. */
export function play(f, k, ok = true) {
  const beats = [], trait = PLACES[f.place].trait;
  const has = (id) => f.on.includes(id);
  const helped = (id, n) => (f.helped[id] = (f.helped[id] || 0) + n);
  const beat = (b, n) => beats.push({ b, n, push: f.push, hp: f.hp, max: f.max, foe: f.foe, place: f.place, weak: f.weak, down: f.down });
  if (f.result) return beats;
  f.log.push(ok ? k : k + "!"); f.n++;

  const hurt = (n) => {
    if (has("tonic") && f.hp < 40) { helped("tonic", n * 0.25); n *= 0.75; }
    f.hp = Math.max(0, f.hp - n);
    if (f.hp === 0) f.result = "lost";
    return n;
  };
  const hitFoe = (n, last) => {
    // it can't fall before the fifth push's last blow; until then it fights on its last legs
    f.foeRaw -= n; f.foe = Math.max(last && f.push === PUSHES ? 0 : 2, f.foeRaw);
  };
  const strike = (w, b) => {
    let n = w * T.power * roll(f.seed, f.n);
    if (f.weak) n *= T.weak;
    if (trait === "hide") n *= f.weak ? 1.05 : 0.86;
    if (has("edges")) { helped("edges", n * 0.15); n *= 1.15; }
    f.weak = false; hitFoe(n, b === "last"); beat(b, n);
  };
  const answer = (w, how) => {
    let n = w * T.answer * f.tough * roll(f.seed, f.n + 5000);
    if (trait === "relentless") n *= 1.1;
    if (how === "look") n *= T.exposed;
    if (f.foe <= 2) n *= T.legs;
    if (has("shields") && (how === "look" || how === "quiet")) { helped("shields", n * 0.5); n *= 0.5; }
    f.owed += n;
    // small answers add up to one blow worth seeing
    if (f.owed < (how === "end" ? 0.01 : trait === "relentless" ? T.swing * 0.6 : T.swing)) return;
    n = hurt(f.owed); f.owed = 0;
    if (has("spikes")) { helped("spikes", n * 0.15); hitFoe(n * 0.15); }
    beat("blow", n);
  };

  if (!f.open) {
    f.open = true; f.push++; f.left = 1; f.gathered = 0; f.falls = 0; f.down = false; f.weak = false; f.fury = 0;
    beat("out");
  }
  if (k === "prompt") return beats;

  if (!ok) {
    // later falls in the same push count for less, so one bad turn can't lose the place alone
    const s = 0.5 ** f.falls; f.falls++;
    if (f.down) { beat("stumble"); return beats; }
    let n = T.fall * s * (trait === "cruel" ? 3 : 1);
    if (has("salts")) { helped("salts", n * 0.7); n *= 0.3; }
    f.down = true; f.allFalls++; n = hurt(n); beat("fall", n);
  } else {
    if (f.down && k !== "quiet") {
      f.down = false;
      if (k !== "end") {
        const s = 0.5 ** (f.falls - 1), extra = has("bandages") ? 10 * s : 0, was = f.hp;
        f.hp = Math.min(f.max, f.hp + T.riseHeal * s + extra);
        if (extra) helped("bandages", Math.min(extra, f.hp - was));
        f.fury = T.fury * s; f.rises++; beat("rise", f.hp - was);
      }
    }
    const w = k === "end" ? f.left : f.left * (k === "quiet" ? T.quiet : T.spend);
    f.left -= w;
    if (k === "strike" || k === "ally") {
      strike(w + f.gathered + f.fury, k); f.gathered = 0; f.fury = 0; answer(w, k);
    } else if (k === "end") {
      answer(w, k);
      if (!f.result) { strike(w + f.gathered + f.fury, "last"); f.gathered = 0; }
    } else {
      f.gathered += w; if (k === "look") f.weak = true;
      beat(k, f.gathered); answer(w, k);
    }
  }
  if (f.result) { f.open = false; beat("lost"); return beats; }
  if (k === "end") {
    f.open = false; f.down = false;
    if (f.push === PUSHES) { f.result = f.foe <= 0 ? "won" : "lost"; beat(f.result); return beats; }
    if (has("broth")) {
      const was = f.hp; f.hp = Math.min(f.max, f.hp + 3); helped("broth", f.hp - was);
      if (f.hp > was) beat("rest", f.hp - was);
    }
    beat("home");
  }
  return beats;
}

/** The same turns with other discoveries. result is null when the turns ran out before a decision. */
export function replay(place, seed, log, guild) {
  const f = newFight(place, seed, guild);
  for (const e of log) play(f, e.replace("!", ""), !e.endsWith("!"));
  return { result: f.result, push: f.push, hp: Math.round(f.hp), foe: Math.round(f.foe) };
}
