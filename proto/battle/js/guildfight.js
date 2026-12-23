// The live test's fight (js/pushes.js), driven by the guild's trees instead of two houses of
// four. Pure and seeded, like pushes.js. Throwaway, for the trees test (guild.md 3.1).
//
// A push is one turn and always weighs 1: every action spends a share of what's left, the last
// blow the rest, and the enemy answers in the same shares. `tier` scales the enemy, so places
// further out can be matched to guilds with more points.

export const PUSHES = 5;
export const T = {
  health: 100, foe: 100, spend: 0.16, quiet: 0.08, power: 22.5, answer: 25,
  weak: 1.09, exposed: 1.12, fall: 5, riseHeal: 3, fury: 0.1, legs: 0.6, swing: 4,
  // a wounded enemy hits weaker, so damage protects too: its answer is (wounded + (1-wounded) * health left)
  wounded: 0,
  // traits: a fall against a Cruel enemy costs this many times more; Thick hide takes this share off unmarked blows
  cruel: 1.5, hide: 0.05,
  // further out its health grows faster than its blows, so both sides of the race count
  hpGrow: 1.4,
};
export const TRAITS = {
  relentless: { name: "Relentless", text: "Hits more often, and a little harder overall." },
  cruel: { name: "Cruel", text: "Being knocked down hurts more." },
  hide: { name: "Thick hide", text: "Blows do less, unless a weak spot was found first." },
};

// Strongholds: a fight with rules of its own (docs/design/progression-ideas.md 5). A place without rules is GROUND.
const GROUND = { pushes: PUSHES, health: 1, grow: Infinity, row: Infinity, shell: 0, spot: 1, crack: 0, mend: 0, clear: 0 };
/**
 * pushes: how many it takes at most (the enemy falls to the last blow of whichever push beats it); health: both sides have this many times as much; grow: what grows from push to push counts
 * at most this many; row: a row of strikes counts at most this many; shell: closes before every push and stops this much
 * of what isn't a blow on a weak spot or a wound; spot: how much of a blow on a weak spot gets through a shell; crack: one blow this hard opens it for the push (both × strength^1.4,
 * as its health); mend: what heals the guild heals it this many times over; clear: after this many pushes wounds and
 * barriers are gone.
 */
export const RULESETS = {
  gate: { name: "The Shut Gate", tier: 1.45, pushes: 10, health: 2, grow: 0, row: 0, shell: 20, spot: 0.8, crack: 20, mend: 6, clear: 5 },
};

function roll(seed, n) {
  let x = (seed ^ Math.imul(n + 1, 0x9e3779b1)) >>> 0;
  x = Math.imul(x ^ (x >>> 16), 0x45d9f3b); x = Math.imul(x ^ (x >>> 16), 0x45d9f3b);
  return 0.85 + 0.3 * (((x ^ (x >>> 16)) >>> 0) / 2 ** 32);
}

/** s: the guild's stats (trees.js stats()), trait: a TRAITS key, tier: enemy strength (1 = the live test), rules: a RULESETS key. */
export function newFight(s, trait, tier, seed, rules = "") {
  const R = rules ? RULESETS[rules] : GROUND, max = R.health * Math.max(40, T.health + (s.hp || 0)), foe = R.health * T.foe * tier ** T.hpGrow;
  return {
    rules, R, shell: 0,
    // for the line that says why a stronghold was lost: the guild's blows, those the shell took most of, what the enemy was mended
    blows: 0, shut: 0, mended: 0,
    s, trait, tier, seed, tough: roll(seed, 99999), max, hp: s.door ? max / 2 : max, foe, foeRaw: foe, foeMax: foe,
    push: 0, open: false, left: 0, gathered: 0, marks: 0, chain: 0, struck: false, stored: 0,
    down: false, falls: 0, fury: 0, focus: false, owed: 0, n: 0, secondUsed: false, result: null,
    // what lasts from push to push: the barrier, the enemy's wounds, how many pushes had a look in
    // them, and the row of strikes and weak spots some nodes carry over
    barrier: 0, wound: 0, studied: 0, chainKept: 0, marksKept: 0,
    // once a push: the first look, quiet spell, blow on a weak spot and help of an ally; a blow
    // just taken (riposte); what the last fall took
    looked: false, quieted: false, ambushed: false, helped: false, ripe: false, rowed: false, fell: 0,
    mute: false, // no beats: for the searches, which only want the result
  };
}

const pct = (v) => (v || 0) / 100;

/** Plays one event (prompt look strike other ally quiet end; ok false = a failed call). Returns beats. */
export function play(f, k, ok = true) {
  const beats = [], s = f.s, trait = f.trait, tier = f.tier, R = f.R, hard = tier ** T.hpGrow;
  const before = Math.min(R.grow, f.open ? f.push - 1 : f.push), studied = () => Math.min(R.grow, f.studied);
  const beat = (b, n) => f.mute || beats.push({ b, n, push: f.push, hp: f.hp, max: f.max, foe: f.foe, down: f.down, marks: f.marks, shell: f.shell });
  if (f.result) return beats;
  f.n++;
  // once beaten (0), nothing after the last blow (thorns in the answer) stands it up again
  // the shell stops what doesn't go through it (weak spots and wounds do)
  const hitFoe = (n, last, through) => {
    if (f.shell > 0 && !through && n > 0) { const k = Math.min(f.shell, n); f.shell -= k; n -= k; }
    f.foeRaw -= n; f.foe = Math.max(last || f.foe === 0 ? 0 : 2, f.foeRaw);
  };
  let stopped = 0; // what the barrier took of the last blow
  const isLow = () => !!s.door || f.hp < f.max / 2;
  const spots = 1 + (s.stack || 0), row = 5 + (s.chainMax || 0);
  const mark = (n) => { f.marks = Math.min(spots, f.marks + n); };
  // rising: getting back up never heals more than three fifths of what the fall took, and feeds nothing else, so a
  // failure can't pay
  const heal = (n, rising) => {
    if (n <= 0 || s.berserk || s.ironWill) return 0;
    if (rising) n = Math.min(n, 0.6 * f.fell);
    if (s.martyr) { if (!rising) hitFoe(n * pct(s.martyr)); return 0; }
    const was = f.hp, top = s.door ? f.max / 2 : f.max;
    f.hp = Math.max(was, Math.min(top, was + n));
    const got = f.hp - was;
    if (R.mend && !rising && got > 0 && f.foeRaw > 0) { // an enemy that is beaten stays beaten
      const had = f.foeRaw; f.foeRaw = Math.min(f.foeMax, f.foeRaw + R.mend * got); f.foe = Math.max(2, f.foeRaw);
      f.mended += f.foeRaw - had; beat("mend", f.foeRaw - had);
    }
    if (!rising) {
      if (s.overheal) f.barrier += n - got;
      if (s.healHit) hitFoe(got * pct(s.healHit));
    }
    return got;
  };
  const hurt = (n, how) => {
    const raw = n;
    n *= 1 - Math.min(0.6, pct(s.armour) + pct(s.temper) * before);
    if (how === "look" || how === "quiet") n *= 1 - Math.min(0.6, pct(s.guard) + (how === "quiet" ? pct(s.still) : 0));
    if (how === "end") n *= 1 - Math.min(0.6, pct(s.lastGuard));
    if (isLow()) n *= 1 - Math.min(0.5, pct(s.low));
    const kept = Math.min(f.barrier, n);
    f.barrier -= kept; n -= kept; stopped = kept;
    if (how !== "fall") {
      if (kept > 0 && f.barrier <= 0 && s.shatter) { hitFoe(s.shatter); beat("shatter", s.shatter); }
      if (s.soak) hitFoe(Math.max(0, raw - n) * pct(s.soak));
    }
    f.hp = Math.max(0, f.hp - n);
    if (f.hp === 0 && s.second && !f.secondUsed) { f.secondUsed = true; f.hp = s.second; beat("second", s.second); }
    if (f.hp === 0 && f.foe > 0) f.result = "lost"; // an enemy felled by the last blow is gone, whatever its answer does
    return n;
  };
  // the two sides trade at the same time: an answer to a blow meets the enemy halfway through it,
  // so one big blow and many small ones wound it the same (else a turn without tools is hit at full strength)
  let mid = null, friend = false;
  // A blow is w times these, each a sum of its own: what the guild is, the weak spot, the strike,
  // the ally, the calm, the riposte, the last blow. Nodes of one kind add up, kinds multiply.
  const strike = (w, b) => {
    const last = b === "last";
    let sum = pct(s.power) + pct(s.armourBlow) * Math.min(60, Math.max(0, (s.armour || 0) + (s.temper || 0) * before))
      + pct(s.hpBlow) * Math.max(0, s.hp || 0) / 10 + pct(s.crescendo) * before + pct(s.study) * studied();
    if (f.barrier > 0) sum += pct(s.barrierBlow);
    if (isLow()) sum += pct(s.lowBlow);
    if (f.hp >= 0.8 * f.max) sum += pct(s.fullBlow);
    if (f.foeRaw < 0.5 * f.foeMax) sum += pct(s.execute);
    if (f.secondUsed) sum += pct(s.secondBlow);
    const luck = roll(f.seed, f.n);
    let n = w * T.power * luck * Math.max(0.2, 1 + sum);
    const marked = f.marks > 0;
    if (marked) {
      n *= T.weak * (1 + pct(s.mark) + pct(s.volley) * (f.marks - 1) + (f.ambushed ? 0 : pct(s.ambush)) + pct(s.studyMark) * studied());
      if (last && s.lastMarks) n *= 1 + pct(s.lastMarks) * f.marks;
    }
    if (trait === "hide") n *= marked ? 1.05 : 1 - T.hide * (1 - Math.min(1, pct(s.hide)));
    if (!last) {
      friend = b === "ally" || (!!s.warband && !f.struck);
      n *= Math.max(0.2, 1 + pct(s.strike) + pct(s.chain) * Math.min(row, R.row, f.chain) + (f.struck ? 0 : pct(s.first)));
      if (s.hunter && !marked) n *= 0.65;
      if (friend) n *= 1 + pct(s.ally) * (b === "ally" ? 1 : 0.25);
      if (s.storm) { f.stored += n * 0.5 * 1.5; n *= 0.5; }
    }
    if (f.focus && (last || !s.keepFocus)) { n *= 1 + pct(s.gather); f.focus = false; }
    if (f.ripe) { n *= 1 + pct(s.riposte); f.ripe = false; }
    if (last) {
      n *= Math.max(0.2, 1 + pct(s.last) + pct(s.chainLast) * Math.min(row, R.row, f.chain) + (f.struck ? 0 : pct(s.peace))
        + (f.falls ? 0 : pct(s.unbroken)) + (f.wound > 0 ? pct(s.woundHit) : 0));
      n += f.stored; f.stored = 0;
      if (s.lastWound) f.wound += n * pct(s.wound) * (marked ? 1 + pct(s.woundMark) : 1);
    } else {
      f.wound += n * pct(s.wound) * (marked ? 1 + pct(s.woundMark) : 1);
      if (b === "ally") f.wound += n * pct(s.allyWound);
      f.struck = true; f.chain += (friend && s.allyChain ? 3 : 1) + (marked && s.markChain ? 1 : 0);
      if (s.rowBarrier && !f.rowed && f.chain >= 3) { f.rowed = true; f.barrier += s.rowBarrier; }
    }
    // anger is a blow of its own that no node makes bigger: else failing would pay in a strong guild
    n += f.fury * T.power * luck; f.fury = 0;
    if (s.bulwark) n *= 0.8;
    const was = Math.max(0, f.foeRaw);
    if (marked) f.marks = last && s.lastMarks ? 0 : f.marks - 1;
    f.blows++;
    if (marked && f.shell > 0) n *= R.spot;
    if (f.shell > 0 && !marked) {
      if (n >= R.crack * hard) { f.shell = 0; beat("crack", n); } else if (f.shell >= n / 2) f.shut++;
    }
    hitFoe(n, last, marked); beat(b, n);
    if (last && s.echo) { const e = n * pct(s.echo); hitFoe(e, true); f.wound += e * pct(s.echoWound); beat("echo", e); }
    mid = (was + Math.max(0, f.foeRaw)) / 2;
    if (marked && !f.ambushed) { f.ambushed = true; heal(s.markHeal || 0); }
    if (friend && !last) {
      if (s.allyMark) mark(1);
      if (!f.helped) { f.helped = true; heal(s.allyHeal || 0); }
    }
    if (last && s.leech) heal(n * pct(s.leech));
  };
  const answer = (w, how) => {
    let n = w * T.answer * f.tier * f.tough * roll(f.seed, f.n + 5000);
    if (trait === "relentless") n *= 1.1;
    if (how === "look") n *= 1 + (T.exposed - 1) * (1 - Math.min(1, pct(s.lookCost)));
    if (friend) n *= 1 - Math.min(1, pct(s.allyGuard)) * 0.5;
    const foeNow = mid ?? Math.max(0, f.foeRaw); mid = null;
    n *= T.wounded + (1 - T.wounded) * foeNow / f.foeMax / 0.6;
    if (foeNow <= 2) n *= T.legs;
    f.owed += n;
    if (f.owed < (how === "end" ? 0.01 : trait === "relentless" ? T.swing * 0.6 : T.swing)) return;
    const marked = f.marks > 0;
    n = hurt(f.owed, how); f.owed = 0; f.ripe = true;
    if (s.calmBlow) f.focus = true;
    if (s.thorns) {
      const t = (n + (s.barrierThorns ? stopped : 0)) * pct(s.thorns) * (marked ? 1 + pct(s.thornsMark) : 1);
      hitFoe(t); f.wound += t * pct(s.thornWound);
    }
    beat("blow", n);
  };

  if (!f.open) {
    f.open = true; f.push++; f.shell = R.shell * hard; f.left = 1; f.gathered = 0; f.falls = 0; f.down = false; f.fury = 0;
    f.struck = false; f.stored = 0; f.fell = 0;
    f.looked = f.quieted = f.ambushed = f.helped = f.ripe = f.rowed = false;
    f.marks = s.keepMarks ? f.marksKept : 0;
    if (s.everyMark || (s.firstMark && f.push % 2 === 1)) mark(1);
    if (s.bleedMark && f.wound > 0) mark(1);
    if (s.lowMark && isLow()) mark(1);
    f.chain = s.chainKeep ? f.chainKept : 0;
    f.focus = !!s.startCalm;
    if (s.barrier) f.barrier = s.keepBarrier ? f.barrier + s.barrier : Math.max(f.barrier, s.barrier);
    beat("out");
    if (f.shell > 0) beat("shell", f.shell);
  }
  if (k === "prompt") return beats;

  if (!ok) {
    const sc = 0.5 ** f.falls; f.falls++; if (!s.fallChain) f.chain = 0;
    if (f.down) { beat("stumble"); return beats; }
    let n = T.fall * tier * sc * (trait === "cruel" ? T.cruel : 1) * (1 - Math.min(1, pct(s.fallGuard)));
    f.down = true; n = n > 0 ? hurt(n, "fall") : 0; f.fell = n; beat("fall", n);
  } else {
    if (f.down && k !== "quiet") {
      f.down = false;
      if (k !== "end") {
        const sc = 0.5 ** (f.falls - 1);
        beat("rise", heal((T.riseHeal + (s.rise || 0)) * sc, true));
        // the anger is worth less than the health a fall costs, is only as big as the hurt, and no
        // node adds to it: nodes about falling only give back what a fall takes, so failing on
        // purpose never pays (failcheck.mjs looks for that, one enemy at a time)
        f.fury = T.fury * sc * Math.min(1, f.fell / (T.fall * tier * sc));
      }
    }
    let w = k === "end" ? f.left : f.left * (k === "quiet" ? T.quiet : T.spend);
    f.left -= w;
    if (k === "strike" || k === "ally") {
      strike(w + f.gathered, k); f.gathered = 0; answer(w, k);
    } else if (k === "end") {
      // the wounds of the whole place bleed first; only a push's last blow can fell the enemy
      if (f.wound > 0) { hitFoe(f.wound, false, true); beat("bleed", f.wound); }
      // the last blow and the answer trade at once; an enemy that falls to it is beaten, even if the guild falls in the answer
      strike(w + f.gathered, "last"); f.gathered = 0; answer(w, k);
    } else {
      // looks, quiet spells and other tools gather strength for the next blow
      f.gathered += w;
      if (k === "look") {
        mark(1);
        if (!s.chainLook) f.chain = 0;
        if (!f.looked) { f.looked = true; f.studied++; }
      }
      if (k === "quiet") {
        if (!s.chainQuiet) f.chain = 0;
        f.focus = true;
        if (!f.quieted) {
          f.quieted = true;
          if (s.quietMark) mark(1);
          if (s.quietBarrier) f.barrier += s.quietBarrier;
          heal(s.quietHeal || 0);
        }
      }
      beat(k, f.gathered); answer(w, k);
    }
  }
  if (f.result) { f.open = false; beat("lost"); return beats; }
  if (k === "end") {
    if (f.foeRaw <= 0) f.foe = 0; // beaten, even if the guild lies on the ground for the last blow
    f.open = false; f.down = false; f.chainKept = f.chain; f.marksKept = f.marks;
    if (f.push === R.pushes || f.foe <= 0) { f.result = f.foe <= 0 ? "won" : "lost"; beat(f.result); return beats; }
    if (f.push === R.clear) { f.wound = 0; f.barrier = 0; }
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
    if (r() >= c.fail) t.push(k); else if (!c.skip) t.push(k + "!"); // skip: the calls that would fail are never made
  }
  if (n === 0) t.push("quiet");
  t.push("end");
  return t;
}

// A Claude's turns at a place don't depend on the guild, so the searches make them once:
// (claude, seed) → the fight's seed and ten turns as [kind, ok].
const scripts = new Map();
function script(c, seed) {
  let of = scripts.get(c);
  if (!of) scripts.set(c, of = new Map());
  let x = of.get(seed);
  if (!x) {
    const r = rng(seed);
    x = { seed: Math.floor(r() * 2 ** 31), events: [] };
    for (let i = 0; i < 10; i++) for (const e of turn(c, r)) x.events.push([e.replace("!", ""), !e.endsWith("!")]);
    if (of.size < 20000) of.set(seed, x);
  }
  return x;
}

/** Plays one place to the end; returns {won, margin}: the health left, or the share of the enemy's. */
export function place(s, trait, tier, c, seed, rules = "") {
  const x = script(c, seed), f = newFight(s, trait, tier, x.seed, rules);
  f.mute = true;
  for (const e of x.events) { if (f.result) break; play(f, e[0], e[1]); }
  return { won: f.result === "won", margin: f.hp / 100 / f.R.health - Math.max(0, f.foeRaw) / f.foeMax };
}
