// The live test's fight (js/pushes.js), driven by the guild's trees instead of two houses of
// four. Pure and seeded, like pushes.js. Throwaway, for the trees test (guild.md 3.1).
//
// A push is one turn and always weighs 1: every action spends a share of what's left, the last
// blow the rest, and the enemy answers in the same shares. `tier` scales the enemy, so places
// further out can be matched to guilds with more points.

export const PUSHES = 5;
export const T = {
  health: 100, foe: 100, spend: 0.16, quiet: 0.08, power: 22.5, answer: 25,
  weak: 1.09, exposed: 1.12, fall: 5, riseHeal: 3, fury: 0.35, legs: 0.6, swing: 4,
  // a wounded enemy hits weaker, so damage protects too: its answer is (wounded + (1-wounded) * health left)
  wounded: 0,
  // traits: a fall against a Cruel enemy costs this many times more; Thick hide takes this share off unmarked blows
  cruel: 3, hide: 0.05,
  // further out its health grows faster than its blows, so both sides of the race count
  hpGrow: 1.4,
};
export const TRAITS = {
  relentless: { name: "Relentless", text: "Hits more often, and a little harder overall." },
  cruel: { name: "Cruel", text: "Being knocked down hurts far more." },
  hide: { name: "Thick hide", text: "Blows do less, unless a weak spot was found first." },
};

function roll(seed, n) {
  let x = (seed ^ Math.imul(n + 1, 0x9e3779b1)) >>> 0;
  x = Math.imul(x ^ (x >>> 16), 0x45d9f3b); x = Math.imul(x ^ (x >>> 16), 0x45d9f3b);
  return 0.85 + 0.3 * (((x ^ (x >>> 16)) >>> 0) / 2 ** 32);
}

/** s: the guild's stats (trees.js stats()), trait: a TRAITS key, tier: enemy strength (1 = the live test). */
export function newFight(s, trait, tier, seed) {
  const max = T.health + (s.hp || 0);
  return {
    s, trait, tier, seed, tough: roll(seed, 99999), max, hp: max, foe: T.foe * tier ** T.hpGrow, foeRaw: T.foe * tier ** T.hpGrow, foeMax: T.foe * tier ** T.hpGrow,
    push: 0, open: false, left: 0, gathered: 0, marks: 0, chain: 0, struck: false, stored: 0,
    down: false, falls: 0, fury: 0, focus: false, owed: 0, n: 0, secondUsed: false, result: null,
  };
}

const pct = (v) => (v || 0) / 100;

/** Plays one event (prompt look strike other ally quiet end; ok false = a failed call). Returns beats. */
export function play(f, k, ok = true) {
  const beats = [], s = f.s, trait = f.trait;
  const beat = (b, n) => beats.push({ b, n, push: f.push, hp: f.hp, max: f.max, foe: f.foe, down: f.down, marks: f.marks });
  if (f.result) return beats;
  f.n++;
  const heal = (n) => { if (s.berserk || s.ironWill) return 0; const was = f.hp; f.hp = Math.min(f.max, f.hp + n); return f.hp - was; };
  const hurt = (n, how) => {
    n *= 1 - Math.min(0.8, pct(s.armour));
    if (how === "look" || how === "quiet") n *= 1 - Math.min(0.8, pct(s.guard) + (how === "quiet" ? pct(s.still) : 0));
    if (f.hp < 40) n *= 1 - Math.min(0.6, pct(s.low));
    f.hp = Math.max(0, f.hp - n);
    if (f.hp === 0 && s.second && !f.secondUsed) { f.secondUsed = true; f.hp = s.second; beat("second", s.second); }
    if (f.hp === 0) f.result = "lost";
    return n;
  };
  // once beaten (0), nothing after the last blow (thorns in the answer) stands it up again
  const hitFoe = (n, last) => { f.foeRaw -= n; f.foe = Math.max((last && f.push === PUSHES) || f.foe === 0 ? 0 : 2, f.foeRaw); };
  // the two sides trade at the same time: an answer to a blow meets the enemy halfway through it,
  // so one big blow and many small ones wound it the same (else a turn without tools is hit at full strength)
  let mid = null;
  const strike = (w, b) => {
    let n = w * T.power * roll(f.seed, f.n) * (1 + pct(s.power));
    const marked = f.marks > 0;
    if (marked) n *= T.weak * (1 + pct(s.mark));
    if (trait === "hide") n *= marked ? 1.05 : 1 - T.hide * (1 - Math.min(1, pct(s.hide)));
    if (b === "strike" || b === "ally") {
      n *= 1 + pct(s.strike) + pct(s.chain) * Math.min(5, f.chain);
      if (!f.struck) n *= 1 + pct(s.first);
      if (s.hunter && !marked) n *= 0.65;
      if (b === "ally") n *= 1 + pct(s.ally);
      if (s.storm) { f.stored += n * 0.5 * 1.5; n *= 0.5; }
      f.struck = true; f.chain++;
    }
    if (f.focus) { n *= 1 + pct(s.gather); f.focus = false; }
    if (b === "last") { n *= 1 + pct(s.last); n += f.stored; f.stored = 0; }
    if (s.bulwark) n *= 0.8;
    if (marked) f.marks--;
    const was = Math.max(0, f.foeRaw);
    hitFoe(n, b === "last"); mid = (was + Math.max(0, f.foeRaw)) / 2; beat(b, n);
  };
  const answer = (w, how) => {
    let n = w * T.answer * f.tier * f.tough * roll(f.seed, f.n + 5000);
    if (trait === "relentless") n *= 1.1;
    if (how === "look") n *= 1 + (T.exposed - 1) * (1 - Math.min(1, pct(s.lookCost)));
    if (how === "ally") n *= 1 - pct(s.allyGuard) * 0.5;
    const foeNow = mid ?? Math.max(0, f.foeRaw); mid = null;
    n *= T.wounded + (1 - T.wounded) * foeNow / f.foeMax / 0.6;
    if (foeNow <= 2) n *= T.legs;
    f.owed += n;
    if (f.owed < (how === "end" ? 0.01 : trait === "relentless" ? T.swing * 0.6 : T.swing)) return;
    n = hurt(f.owed, how); f.owed = 0;
    if (s.thorns) hitFoe(n * pct(s.thorns));
    beat("blow", n);
  };

  if (!f.open) {
    f.open = true; f.push++; f.left = 1; f.gathered = 0; f.falls = 0; f.down = false; f.marks = 0; f.fury = 0;
    f.chain = 0; f.struck = false; f.stored = 0; f.focus = false;
    beat("out");
  }
  if (k === "prompt") return beats;

  if (!ok) {
    const sc = 0.5 ** f.falls; f.falls++; f.chain = 0;
    if (f.down) { beat("stumble"); return beats; }
    let n = T.fall * sc * (trait === "cruel" ? T.cruel : 1) * (1 - Math.min(1, pct(s.fallGuard)));
    f.down = true; n = n > 0 ? hurt(n, "fall") : 0; beat("fall", n);
  } else {
    if (f.down && k !== "quiet") {
      f.down = false;
      if (k !== "end") {
        const sc = 0.5 ** (f.falls - 1);
        beat("rise", heal((T.riseHeal + (s.rise || 0)) * sc));
        f.fury = (T.fury + pct(s.grit)) * sc;
      }
    }
    let w = k === "end" ? f.left : f.left * (k === "quiet" ? T.quiet : T.spend);
    f.left -= w;
    if (k === "strike" || k === "ally") {
      strike(w + f.gathered + f.fury, k); f.gathered = 0; f.fury = 0; answer(w, k);
    } else if (k === "end") {
      // the last blow and the answer trade at once; a guild that falls in the answer still loses
      strike((w + f.gathered + f.fury), "last"); f.gathered = 0; answer(w, k);
    } else {
      // looks, quiet spells and other tools gather strength for the next blow
      f.gathered += w;
      if (k === "look") { f.marks = Math.min(Math.max(1, s.stack || 1), f.marks + 1); f.chain = 0; }
      if (k === "quiet") { f.chain = 0; f.focus = true; }
      beat(k, f.gathered); answer(w, k);
    }
  }
  if (f.result) { f.open = false; beat("lost"); return beats; }
  if (k === "end") {
    f.open = false; f.down = false;
    if (f.push === PUSHES) { f.result = f.foe <= 0 ? "won" : "lost"; beat(f.result); return beats; }
    const r = heal(s.regen || 0);
    if (r > 0) beat("rest", r);
    beat("home");
  }
  return beats;
}

// ---- made-up Claudes (like the measured days in livecheck.js, with a lean each) ----

export const CLAUDES = {
  real: { name: "Measured days", look: 0.28, ally: 0.02, fail: 0.02, noTools: 0.12, quiet: 0.15, size: 1 },
  reader: { name: "Reads a lot", look: 0.55, ally: 0.02, fail: 0.02, noTools: 0.08, quiet: 0.12, size: 1 },
  editor: { name: "Edits and runs", look: 0.1, ally: 0.02, fail: 0.02, noTools: 0.05, quiet: 0.08, size: 1.2 },
  talker: { name: "Mostly talks", look: 0.28, ally: 0.01, fail: 0.02, noTools: 0.45, quiet: 0.3, size: 0.6 },
  failer: { name: "Fails and recovers", look: 0.28, ally: 0.02, fail: 0.07, noTools: 0.1, quiet: 0.15, size: 1 },
  delegator: { name: "Sends subagents", look: 0.25, ally: 0.15, fail: 0.02, noTools: 0.1, quiet: 0.15, size: 1 },
};

export function rng(seed) { let x = seed >>> 0; return () => ((x = (x * 1664525 + 1013904223) >>> 0) / 2 ** 32); }

/** One turn of a made-up Claude: ["prompt", ..., "end"]; a "!" marks a failed call. */
export function turn(c, r) {
  const n = r() < c.noTools ? 0 : Math.max(1, Math.round(c.size * Math.exp(1.1 + 1.25 * (r() + r() + r() - 1.5) * 1.6)));
  const t = ["prompt"];
  for (let i = 0; i < n; i++) {
    if (r() < c.quiet) t.push("quiet");
    const x = r(), k = x < c.look ? "look" : x < 1 - c.ally - 0.06 ? "strike" : x < 1 - c.ally ? "other" : "ally";
    t.push(r() < c.fail ? k + "!" : k);
  }
  if (n === 0) t.push("quiet");
  t.push("end");
  return t;
}

/** Plays one place to the end; returns {won, margin}. */
export function place(s, trait, tier, c, seed) {
  const r = rng(seed), f = newFight(s, trait, tier, Math.floor(r() * 2 ** 31));
  while (!f.result) for (const e of turn(c, r)) play(f, e.replace("!", ""), !e.endsWith("!"));
  return { won: f.result === "won", margin: (f.hp - f.foe) / 100 };
}
