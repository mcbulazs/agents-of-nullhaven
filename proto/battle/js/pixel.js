// Art style test, take 2: pixel art (see ../ART.md).
// Characters are still rigs (parts on joints), but every part is rasterised on a coarse pixel
// grid (one art pixel = 4 screen pixels), each part gets a 1-pixel ink outline, and colours come
// from one small palette. Gear swaps a part or recolours it; no frame is drawn by hand.
// Same API as the old puppet.js: drawHero, drawWarden, drawMite, drawPoof, drawShot, drawStage.

export const PX = 4; // screen pixels per art pixel at scale 1

export const PAL = {
  ink: "#14101e",
  skin: ["#f2c29b", "#c98a63"],
  leather: ["#8a5a3b", "#5e3a26"],
  metal: ["#e3e9f0", "#93a0b2"],
  wood: ["#a8723f", "#71492a"],
  gold: "#ffc53a",
  void: ["#3a2563", "#22143f"],
  stone: ["#5f5980", "#3e3858"],
  rageStone: ["#6e4a78", "#46294f"],
  wire: "#6ff0f0",
  wireDim: "#3f9aa0",
  rage: "#f04ae0",
  open: "#ffe066",
  potion: "#4fd07d",
  string: "#d8d2c4",
};
export const CLASS_LOOK = {
  blade: ["#4f7fd0", "#35589a"],
  bow: ["#4fae62", "#357a45"],
  spark: ["#9a6ae0", "#6a46a8"],
};
export const RARITY = { common: null, rare: "#4fa8ff", epic: "#c07cff" };

// ---------------------------------------------------------------- a pixel buffer

class Buf {
  constructor(w, h, ox, oy) {
    this.w = w; this.h = h; this.ox = ox; this.oy = oy;
    this.c = new Array(w * h).fill(null);
  }
  set(x, y, col) {
    x = Math.round(x) + this.ox; y = Math.round(y) + this.oy;
    if (x >= 0 && y >= 0 && x < this.w && y < this.h) this.c[y * this.w + x] = col;
  }
  get(x, y) {
    return x >= 0 && y >= 0 && x < this.w && y < this.h ? this.c[y * this.w + x] : null;
  }
  rect(x, y, w, h, col) {
    for (let j = 0; j < h; j++) for (let i = 0; i < w; i++) this.set(x + i, y + j, col);
  }
  disc(cx, cy, r, col, shade) {
    for (let y = Math.floor(-r); y <= r; y++)
      for (let x = Math.floor(-r); x <= r; x++)
        if (x * x + y * y <= r * r + 0.5) this.set(cx + x, cy + y, shade && x + y < -r * 0.5 ? shade : col);
  }
  ellipse(cx, cy, rx, ry, col) {
    for (let y = -ry; y <= ry; y++)
      for (let x = -rx; x <= rx; x++)
        if ((x * x) / (rx * rx) + (y * y) / (ry * ry) <= 1.05) this.set(cx + x, cy + y, col);
  }
  // a thick line: `w` pixels wide, the back side in the shade colour
  line(x0, y0, x1, y1, col, w = 1, shade = null) {
    const n = Math.max(1, Math.ceil(Math.hypot(x1 - x0, y1 - y0) * 2));
    for (let i = 0; i <= n; i++) {
      const x = x0 + ((x1 - x0) * i) / n, y = y0 + ((y1 - y0) * i) / n;
      if (w <= 1) this.set(x, y, col);
      else for (let a = 0; a < w; a++) this.set(x - Math.floor(w / 2) + a, y, a === 0 && shade ? shade : col);
    }
  }
  poly(pts, col, shade = null) {
    const xs = pts.map((p) => p[0]), ys = pts.map((p) => p[1]);
    const x0 = Math.floor(Math.min(...xs)), x1 = Math.ceil(Math.max(...xs));
    for (let y = Math.floor(Math.min(...ys)); y <= Math.ceil(Math.max(...ys)); y++) {
      for (let x = x0; x <= x1; x++) {
        let inside = false;
        for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
          const [xi, yi] = pts[i], [xj, yj] = pts[j];
          if (yi > y !== yj > y && x < ((xj - xi) * (y - yi)) / (yj - yi) + xi) inside = !inside;
        }
        if (inside) this.set(x, y, shade && x < x0 + 2 ? shade : col);
      }
    }
  }
  // a hand-made sprite: rows of characters, `.` is empty
  grid(x, y, rows, pal) {
    rows.forEach((row, j) => {
      for (let i = 0; i < row.length; i++) if (row[i] !== ".") this.set(x + i, y + j, pal[row[i]]);
    });
  }
  // a 1-pixel ink outline around everything drawn; `broken` leaves gaps (null creatures)
  outline(broken = false) {
    const add = [];
    for (let y = 0; y < this.h; y++)
      for (let x = 0; x < this.w; x++) {
        if (this.c[y * this.w + x]) continue;
        if (this.get(x - 1, y) || this.get(x + 1, y) || this.get(x, y - 1) || this.get(x, y + 1)) {
          if (broken && ((x * 7 + y * 13) % 9 === 0 || (x * 3 + y * 5) % 11 === 0)) continue;
          add.push(y * this.w + x);
        }
      }
    for (const i of add) this.c[i] = PAL.ink;
    return this;
  }
  paste(b) {
    for (let i = 0; i < b.c.length; i++) if (b.c[i]) this.c[i] = b.c[i];
  }
  // draw to a canvas: (x, y) is the sprite's origin in screen pixels
  blit(g, x, y, { p = PX, flip = false, map = null, alpha = 1 } = {}) {
    const X = Math.round(x / p) * p, Y = Math.round(y / p) * p;
    const byCol = new Map();
    for (let j = 0; j < this.h; j++)
      for (let i = 0; i < this.w; i++) {
        let col = this.c[j * this.w + i];
        if (!col) continue;
        if (map) col = map(col);
        const sx = flip ? -(i - this.ox) - 1 : i - this.ox;
        if (!byCol.has(col)) byCol.set(col, []);
        byCol.get(col).push(sx, j - this.oy);
      }
    g.save();
    g.globalAlpha *= alpha;
    for (const [col, list] of byCol) {
      g.fillStyle = col;
      for (let k = 0; k < list.length; k += 2) g.fillRect(X + list[k] * p, Y + list[k + 1] * p, p, p);
    }
    g.restore();
  }
}

// Each part is drawn on its own layer and outlined, then laid over the sprite, so a limb in
// front of the body gets its own ink line.
function layer(sprite, fn, broken = false) {
  const b = new Buf(sprite.w, sprite.h, sprite.ox, sprite.oy);
  fn(b);
  b.outline(broken);
  sprite.paste(b);
}
const flashMap = (col) => (col === PAL.ink ? col : "#ffffff");
const greyMap = (col) => {
  if (col === PAL.ink) return col;
  const n = parseInt(col.slice(1), 16);
  const v = Math.round((((n >> 16) & 255) * 0.3 + ((n >> 8) & 255) * 0.59 + (n & 255) * 0.11) * 0.55);
  return `rgb(${v},${v},${v + 8})`;
};

const lerp = (a, b, k) => a + (b - a) * Math.max(0, Math.min(1, k));
const ease = (k) => (k <= 0 ? 0 : k >= 1 ? 1 : k * k * (3 - 2 * k));
const pulse = (k) => (k < 0 || k > 1 ? 0 : Math.sin(Math.PI * k));
// an arm at angle a: hanging down is 0, negative swings it forward (to +x), positive back/up
const dir = (a) => [-Math.sin(a), Math.cos(a)];
const step = (t, fps) => Math.floor(t * fps); // pixel art moves in steps

// ---------------------------------------------------------------- the hero (faces right)

const HEAD = [
  "..SSSS..",
  ".SSSSSS.",
  "SSSSSSSS",
  "SSSSSESS",
  "sSSSSESS",
  "sSSSSSSS",
  ".sSSSSs.",
  "..ssss..",
];
const HEADGEAR = {
  blade: { at: [0, -1], rows: [
    "..TMMM..",
    ".MMMMMM.",
    "mMMMMMMM",
    "mm.....M",
    "m......M",
  ] },
  bow: { at: [-1, -1], rows: [
    "...CCCC..",
    "..CCCCCC.",
    ".CCCCCCCC",
    "cCC......",
    "cC.......",
    "cC.......",
    "cc.......",
    ".c.......",
  ] },
  spark: { at: [-2, -9], rows: [
    "......C...",
    "......CC..",
    ".....CCc..",
    ".....CCc..",
    "....CCCc..",
    "....CCCc..",
    "...CCCCCc.",
    "..TTTTTTT.",
    "cCCCCCCCCC",
  ] },
};
const FEATHER = ["T..", "TT.", ".TT", "..T"];
const TORSO = [
  ".CCCCCC.",
  "cCCCCCCC",
  "cCCCCCCC",
  "cAAAAAAA",
  "cCCCCCCC",
  "cCCCCCCC",
  "LLLLLLLL",
  "cCCCCCCC",
  "cccccccc",
];

function idleArms(cls, px, py) {
  if (cls === "blade") return { front: -0.55 - 0.4 * px, back: -0.3 - 0.7 * Math.max(0, -py) };
  if (cls === "bow") return { front: -1.25 - 0.2 * px, back: -0.9 };
  return { front: -0.3 - 0.3 * px, back: -0.1 - 0.4 * Math.max(0, -py) };
}

/**
 * o: { cls, px, py, t (s), attack, ability, hurt, drink (0..1 while playing, else -1),
 *      dead, flash, gear: { weapon, helmet, armour: rarity }, scale }
 */
export function drawHero(g, x, y, o) {
  const cls = o.cls, px = o.px, py = o.py, gear = o.gear || {};
  const cloth = CLASS_LOOK[cls];
  const trim = (slot, fallback) => RARITY[gear[slot]] || fallback;
  // temperament: quick heroes bob fast, deliberate ones slowly; direct ones lean in
  const fps = 2 + 2.5 * (py + 1); // 2..7 steps a second
  const bob = o.dead ? 0 : step(o.t, fps) % 2;
  let lean = px > 0.3 ? 1 : px < -0.3 ? -1 : 0; // pixels the head leans forward
  let shift = 0;
  let { front, back } = idleArms(cls, px, py);
  const spread = 0.2 + 0.12 * px;
  let fl = -spread, bl = spread;
  let glow = null;

  const swing = (k, big) => {
    if (cls === "blade") {
      const up = big ? 2.9 : 2.4, down = big ? -1.7 : -1.4;
      front = k < 0.35 ? lerp(front, up, ease(k / 0.35)) : k < 0.6 ? lerp(up, down, ease((k - 0.35) / 0.25)) : lerp(down, front, ease((k - 0.6) / 0.4));
      shift = Math.round((big ? 8 : 4) * pulse(k));
      lean += Math.round(pulse(k) * 1.4);
      fl -= 0.35 * pulse(k);
    } else if (cls === "bow") {
      front = lerp(front, -1.57, ease(k * 4));
      back = k < 0.55 ? lerp(back, -0.3, ease(k / 0.55)) : lerp(-1.6, back, ease((k - 0.55) / 0.45));
      shift = -Math.round(2 * pulse(k));
    } else {
      front = lerp(front, big ? -2.2 : -1.4, pulse(k));
      if (big) back = lerp(back, -1.6, pulse(k));
      shift = Math.round((big ? 3 : 2) * pulse(k));
    }
  };
  if (o.ability >= 0) {
    swing(o.ability, true);
    glow = PAL.gold;
  } else if (o.attack >= 0) swing(o.attack, false);
  if (o.hurt >= 0) {
    lean -= Math.round(pulse(o.hurt) * 2);
    shift -= Math.round(pulse(o.hurt) * 3);
  }
  const drinking = o.drink >= 0 && o.drink <= 1;
  if (drinking) back = lerp(back, -2.6, pulse(o.drink) * 1.6);

  const s = new Buf(56, 52, 26, 44);
  const hipY = -9 - bob;
  const shY = -17 - bob; // shoulders
  const pal = { S: PAL.skin[0], s: PAL.skin[1], E: PAL.ink, C: cloth[0], c: cloth[1], L: PAL.leather[0],
    M: PAL.metal[0], m: PAL.metal[1], A: trim("armour", cloth[0]), T: null };

  // back arm (shield, bowstring hand, potion)
  layer(s, (b) => {
    const [dx, dy] = dir(back);
    const sx = -2 + lean, sy = shY + 1;
    b.line(sx, sy, sx + dx * 5, sy + dy * 5, cloth[1], 2);
    b.rect(Math.round(sx + dx * 6) - 1, Math.round(sy + dy * 6) - 1, 2, 2, PAL.skin[1]);
    const hx = sx + dx * 6, hy = sy + dy * 6;
    if (drinking) b.rect(Math.round(hx) - 1, Math.round(hy) - 3, 2, 3, PAL.potion);
    else if (cls === "blade") {
      b.disc(hx, hy, 3.2, PAL.wood[0], PAL.wood[1]);
      b.set(hx, hy, trim("armour", PAL.metal[0]));
    }
  });
  // back leg
  const leg = (a, front) => layer(s, (b) => {
    const fx = Math.sin(a) * 8, fy = Math.cos(a) * 8;
    const x0 = front ? 1 : -1;
    b.line(x0, hipY, x0 + fx, hipY + fy, cloth[front ? 0 : 1], 2, cloth[1]);
    b.rect(Math.round(x0 + fx) - 1, -2, 4, 2, PAL.leather[front ? 0 : 1]);
  });
  leg(bl, false);
  leg(fl, true);
  // torso, leaning by shearing the top rows forward
  layer(s, (b) => {
    TORSO.forEach((row, j) => {
      const off = Math.round(lean * (1 - j / TORSO.length));
      for (let i = 0; i < row.length; i++) if (row[i] !== ".") b.set(-4 + i + off, shY + j, pal[row[i]]);
    });
  });
  // head and headgear
  layer(s, (b) => {
    const hx = -4 + lean, hy = shY - 8;
    if (cls === "bow" && RARITY[gear.helmet]) b.grid(hx - 3, hy - 3, FEATHER, { T: RARITY[gear.helmet] });
    b.grid(hx, hy, HEAD, { ...pal, E: o.dead ? PAL.skin[1] : PAL.ink });
    const hg = HEADGEAR[cls];
    const tcol = RARITY[gear.helmet];
    b.grid(hx + hg.at[0], hy + hg.at[1], hg.rows.map((r) => (tcol ? r : r.replace(/T/g, cls === "blade" ? "M" : "C"))),
      { ...pal, T: tcol });
  });
  // front arm and weapon
  layer(s, (b) => {
    const [dx, dy] = dir(front);
    const sx = 2 + lean, sy = shY + 1;
    const hx = sx + dx * 6, hy = sy + dy * 6;
    const wc = trim("weapon", null);
    const sd = [dy, -dx]; // perpendicular: where a sword points
    if (cls === "blade") {
      const blade = glow || wc || PAL.metal[0];
      b.line(hx + sd[0] * 1.5, hy + sd[1] * 1.5, hx + sd[0] * 11, hy + sd[1] * 11, blade, 2, PAL.metal[1]);
      b.line(hx + sd[0] + dx * -1.5, hy + sd[1] + dy * -1.5, hx + sd[0] + dx * 1.5, hy + sd[1] + dy * 1.5, PAL.leather[0]);
    } else if (cls === "bow") {
      for (let u = -7; u <= 7; u += 0.5) {
        const bulge = 3 * (1 - (u * u) / 49);
        b.set(hx + sd[0] * u + dx * bulge, hy + sd[1] * u + dy * bulge, glow || wc || PAL.wood[0]);
      }
      b.line(hx - sd[0] * 7, hy - sd[1] * 7, hx + sd[0] * 7, hy + sd[1] * 7, PAL.string);
      const drawn = (o.attack >= 0 && o.attack < 0.55) || (o.ability >= 0 && o.ability < 0.55);
      if (drawn) {
        b.line(hx - dx * 6, hy - dy * 6, hx + dx * 3, hy + dy * 3, glow || PAL.wood[0]);
        b.set(hx + dx * 4, hy + dy * 4, PAL.metal[0]);
      }
    } else {
      const c = Math.cos(front), sn = Math.sin(front);
      const f = [0.5 * c + 0.87 * sn, 0.5 * sn - 0.87 * c]; // the staff points up-forward
      b.line(hx - f[0] * 5, hy - f[1] * 5, hx + f[0] * 11, hy + f[1] * 11, PAL.wood[0], 1);
      const ox = hx + f[0] * 13, oy = hy + f[1] * 13;
      b.disc(ox, oy, glow ? 2.6 : 1.8, glow || wc || "#e2d4ff");
    }
    b.line(sx, sy, hx - dx, hy - dy, cloth[0], 2, cloth[1]);
    b.rect(Math.round(hx) - 1, Math.round(hy) - 1, 2, 2, PAL.skin[0]);
  });
  // sparkles on an epic weapon or a gold ability: unoutlined pixels that blink
  if (glow || gear.weapon === "epic") {
    const col = glow || RARITY.epic;
    for (let i = 0; i < 4; i++) {
      const k = (step(o.t, 8) + i * 3) % 7;
      if (k < 3) s.set(4 + ((i * 7 + step(o.t, 2)) % 12) + shift, shY - 6 + ((i * 5) % 14), col);
    }
  }
  const p = Math.max(1, Math.round(PX * (o.scale || 1)));
  g.save();
  if (o.dead) {
    // lying down: draw the standing sprite rotated a quarter turn
    g.translate(Math.round(x / p) * p - 6 * p, Math.round(y / p) * p - 2 * p);
    g.rotate(-Math.PI / 2);
    s.blit(g, 0, 0, { p, map: greyMap });
  } else s.blit(g, x + shift * p, y, { p, map: o.flash ? flashMap : null });
  g.restore();
}

// ---------------------------------------------------------------- the Null Warden (boss)

/**
 * o: { t, phase ("normal"|"windup"|"exposed"|"shield"), wind 0..1, enraged, flash,
 *      slam, jab (0..1 while playing, else -1), dying (0..1, -1 alive), scale }
 */
export function drawWarden(g, x, y, o) {
  const breathe = step(o.t, 2) % 2;
  let arm = -0.35, backArm = -0.25, lean = 0;
  if (o.phase === "windup") arm = lerp(-0.35, 3.0, ease(o.wind * 1.4));
  if (o.slam >= 0) {
    arm = o.slam < 0.3 ? lerp(3.0, -1.15, ease(o.slam / 0.3)) : lerp(-1.15, -0.35, ease((o.slam - 0.5) / 0.5));
    lean = Math.round(2 * pulse(Math.min(1, o.slam * 1.5)));
  } else if (o.jab >= 0) {
    arm = lerp(arm, -1.3, pulse(o.jab));
    lean = Math.round(pulse(o.jab));
  }
  if (o.phase === "exposed") lean = 2;
  if (o.phase === "shield") backArm = -1.5;
  const stone = o.enraged ? PAL.rageStone : PAL.stone;
  const coreCol = o.phase === "exposed" ? PAL.open : o.enraged ? PAL.rage : PAL.wire;
  const s = new Buf(96, 80, 40, 74);
  const top = -breathe;

  // back arm
  layer(s, (b) => {
    const [dx, dy] = dir(backArm);
    const sx = -15 + lean, sy = -36 + top;
    b.line(sx, sy, sx + dx * 12, sy + dy * 12, stone[1], 4);
    b.disc(sx + dx * 13, sy + dy * 13, 2.5, stone[1]);
  }, true);
  // legs
  layer(s, (b) => {
    b.rect(-9, -13, 6, 13, stone[1]);
    b.rect(3, -13, 6, 13, stone[0]);
    b.rect(3, -13, 1, 13, stone[1]);
  }, true);
  // body, belt, pauldron
  layer(s, (b) => {
    b.poly([[-14, -12], [14, -12], [16 + lean, -38 + top], [8 + lean, -41 + top], [-8 + lean, -41 + top], [-16 + lean, -38 + top]], stone[0], stone[1]);
    b.rect(-14, -17, 29, 3, PAL.void[1]);
    b.disc(-15 + lean, -37 + top, 4.5, stone[0], stone[1]);
  }, true);
  // the void core and its cracks (inside the body, no outline of their own)
  const cx = 2 + Math.round(lean / 2), cy = -27 + top;
  s.ellipse(cx, cy, 5, 6, o.phase === "exposed" ? PAL.open : PAL.void[1]);
  if (o.phase === "exposed") s.ellipse(cx, cy, 2, 3, "#fffbe0");
  else s.ellipse(cx + 1, cy - 1, 2, 3, PAL.void[0]);
  const crackCol = o.phase === "exposed" || step(o.t, 2) % 3 ? coreCol : PAL.wireDim; // they pulse
  for (const [ex, ey] of [[-11, -35], [12, -34], [-11, -20], [11, -19]]) {
    const n = 14;
    for (let i = 7; i <= n; i++) {
      const k = i / n;
      s.set(cx + (ex - cx + lean / 2) * k, cy + (ey - cy + top) * k, crackCol);
    }
  }
  // helm with horns and the eye slit
  layer(s, (b) => {
    const hx = -5 + lean, hy = -46 + top;
    b.grid(hx - 3, hy - 4, [
      "MM...........MM",
      ".MM.........MM.",
      "..MBBBBBBBBBM..",
      "...BBBBBBBBB...",
      "...bBBBBBBBB...",
      "...bBBBBBYYYB..",
      "...bBBBBBBBBB..",
      "...bbBBBBBBBB..",
      "....bbbbbbbb...",
    ], { M: PAL.metal[1], B: stone[0], b: stone[1], Y: o.phase === "exposed" ? "#6b6248" : o.enraged ? PAL.rage : PAL.open });
  }, true);
  // the hammer arm and the front pauldron
  layer(s, (b) => {
    const [dx, dy] = dir(arm);
    const sd = [dy, -dx];
    const sx = 15 + lean, sy = -36 + top;
    const hx = sx + dx * 13, hy = sy + dy * 13;
    b.line(hx, hy, hx + dx * 13, hy + dy * 13, PAL.wood[0], 2, PAL.wood[1]);
    const hc = o.phase === "windup" ? (step(o.t, 6) % 2 ? "#e0703a" : "#b4532b") : stone[0];
    const a = 13, c = 20;
    b.poly([[hx + dx * a + sd[0] * 6, hy + dy * a + sd[1] * 6], [hx + dx * c + sd[0] * 6, hy + dy * c + sd[1] * 6],
      [hx + dx * c - sd[0] * 6, hy + dy * c - sd[1] * 6], [hx + dx * a - sd[0] * 6, hy + dy * a - sd[1] * 6]], hc);
  }, true);
  layer(s, (b) => {
    const [dx, dy] = dir(arm);
    const sx = 15 + lean, sy = -36 + top;
    b.line(sx, sy, sx + dx * 12, sy + dy * 12, stone[0], 4, stone[1]);
    b.disc(sx + dx * 13, sy + dy * 13, 2.5, stone[0]);
    b.disc(sx, sy - 1, 4.5, stone[0], stone[1]);
  }, true);
  // null flecks drifting off, and the shield cage
  const n = o.dying >= 0 ? 24 : 7;
  for (let i = 0; i < n; i++) {
    const life = (step(o.t, 6) / 6 * (0.3 + (i % 4) * 0.1) + i * 0.37) % 1;
    if (life > 0.8) continue;
    s.set(-18 + ((i * 11) % 36), -10 - ((i * 17) % 40) - life * 14, i % 3 ? PAL.wire : coreCol);
  }
  if (o.phase === "shield") {
    const hex = [[0, -56], [26, -42], [26, -12], [0, 2], [-26, -12], [-26, -42]];
    for (let i = 0; i < 6; i++) {
      const [ax, ay] = hex[i], [bx, by] = hex[(i + 1) % 6];
      const m = 30;
      for (let j = 0; j < m; j++) if ((j + step(o.t, 8)) % 4) s.set(ax + ((bx - ax) * j) / m, ay + ((by - ay) * j) / m, PAL.wire);
    }
  }
  const p = Math.max(1, Math.round(PX * (o.scale || 1)));
  const alpha = o.dying >= 0 ? 1 - ease(o.dying) : 1;
  s.blit(g, x, y + (o.dying >= 0 ? Math.round(o.dying * 6) * p : 0), { p, flip: true, map: o.flash ? flashMap : null, alpha });
}

// ---------------------------------------------------------------- null mites (face left)

const MITE = [
  [
    "..VVVVV..",
    ".VVVVVVV.",
    "VWwVVVVVv",
    "VwwVVVVVv",
    "VVVVVVVvv",
    ".vvvvvvv.",
    ".K..K..K.",
  ],
  [
    "..VVVVV..",
    ".VVVVVVV.",
    "VWwVVVVVv",
    "VwwVVVVVv",
    "VVVVVVVvv",
    ".vvvvvvv.",
    "K..K..K..",
  ],
];

/** o: { t, i (index for phase), front, open, flash, scale } */
export function drawMite(g, x, y, o) {
  const f = (step(o.t, 6) + o.i) % 2;
  const hop = [0, 1, 2, 1][(step(o.t, 8) + o.i * 3) % 4];
  const s = new Buf(16, 14, 5, 10);
  const eye = o.front ? PAL.wire : PAL.wireDim;
  const rows = MITE[f];
  layer(s, (b) => b.grid(-4, -7 - hop, rows.slice(0, 6), { V: o.front ? "#4a3080" : PAL.void[0], v: PAL.void[1], W: PAL.ink, w: eye }), true);
  s.grid(-4, -1 - hop, [rows[6]], { K: PAL.ink });
  if (o.open && step(o.t, 4) % 2) for (let i = -5; i <= 5; i += 2) s.set(i, -10 - hop, PAL.open);
  const p = Math.max(1, Math.round(PX * (o.scale || 1)));
  s.blit(g, x, y, { p, map: o.flash ? flashMap : null });
}

// a dying mite: its pixels scatter
export function drawPoof(g, x, y, k) {
  const p = PX;
  g.save();
  g.globalAlpha = 1 - k;
  for (let i = 0; i < 8; i++) {
    const a = i * 0.8 + 0.4;
    g.fillStyle = i % 3 ? PAL.void[0] : PAL.wire;
    const d = Math.round(k * 6);
    g.fillRect(Math.round(x / p + Math.cos(a) * d) * p, Math.round(y / p - 3 + Math.sin(a) * d - k * 4) * p, p, p);
  }
  g.restore();
}

// ---------------------------------------------------------------- shots and slashes

/** p: { kind: "arrow"|"bolt"|"slash", from, to, k 0..1, gold } */
export function drawShot(g, sh) {
  const p = PX;
  const col = sh.gold ? PAL.gold : sh.kind === "bolt" ? "#e2d4ff" : PAL.metal[0];
  const put = (x, y, c) => {
    g.fillStyle = c;
    g.fillRect(Math.round(x / p) * p, Math.round(y / p) * p, p, p);
  };
  if (sh.kind === "slash") {
    const r = sh.gold ? 12 : 8;
    const a0 = -1.3 + sh.k * 0.6;
    for (let a = a0; a < a0 + 2.2; a += 0.12) {
      put(sh.to.x - 8 + Math.cos(a) * r * p, sh.to.y + Math.sin(a) * r * p, col);
      if (sh.gold) put(sh.to.x - 8 + Math.cos(a) * (r - 1) * p, sh.to.y + Math.sin(a) * (r - 1) * p, "#fff1b8");
    }
    return;
  }
  const at = (k) => [lerp(sh.from.x, sh.to.x, k), lerp(sh.from.y, sh.to.y, k) - Math.sin(Math.PI * k) * 16];
  const [x, y] = at(sh.k);
  if (sh.kind === "arrow") {
    const [x2, y2] = at(Math.max(0, sh.k - 0.08));
    const n = 5, ux = (x - x2), uy = (y - y2), len = Math.hypot(ux, uy) || 1;
    for (let i = 0; i < n; i++) put(x - (ux / len) * i * p, y - (uy / len) * i * p, i === 0 ? PAL.metal[0] : sh.gold ? PAL.gold : PAL.wood[0]);
  } else {
    for (let i = 3; i >= 1; i--) {
      const [tx, ty] = at(Math.max(0, sh.k - i * 0.05));
      put(tx, ty, sh.gold ? "#a8781a" : "#7a5ac0");
    }
    put(x, y, col);
    put(x + p, y, col);
    put(x, y + p, col);
    put(x + p, y + p, col);
  }
}

// ---------------------------------------------------------------- the stage

const BAYER = [0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5];

/** The pixelated region, dissolving (by dithering) into the null on the right. */
export function drawStage(g, img, W, H, GY, t) {
  g.imageSmoothingEnabled = false;
  if (img && img.complete && img.naturalWidth) g.drawImage(img, 0, 0, W, H);
  else {
    g.fillStyle = "#33504a";
    g.fillRect(0, 0, W, H);
  }
  g.fillStyle = "rgba(10,12,20,0.2)";
  g.fillRect(0, 0, W, H);
  const p = PX, cols = W / p, rows = H / p;
  const x0 = Math.floor(cols * 0.78);
  const dark = (cx) => (cx - x0) / (cols - x0); // 0 → 1 towards the edge
  g.fillStyle = "#150e28";
  for (let cx = x0; cx < cols; cx++) {
    const k = dark(cx);
    for (let cy = 0; cy < rows; cy++) if (BAYER[(cy % 4) * 4 + (cx % 4)] / 16 < k * 1.15) g.fillRect(cx * p, cy * p, p, p);
  }
  // the wire grid of the unfinished world, faint, only where the void has taken over
  g.fillStyle = "#2b5f68";
  for (let cx = x0 + 4; cx < cols; cx += 8) {
    if (dark(cx) < 0.55) continue;
    for (let cy = 0; cy < rows; cy++) g.fillRect(cx * p, cy * p, p, p);
  }
  for (let cy = 4; cy < rows; cy += 8) {
    for (let cx = x0; cx < cols; cx++) if (dark(cx) > 0.55) g.fillRect(cx * p, cy * p, p, p);
  }
  // loose pixels at the seam
  for (let i = 0; i < 12; i++) {
    const life = ((step(t, 5) / 5) * 0.2 + i * 0.29) % 1;
    g.fillStyle = i % 3 ? "#241743" : PAL.wire;
    g.fillRect((x0 + ((i * 7) % 14) - Math.round(life * 6)) * p, (((i * 23) % (rows - 10)) + 2) * p, p, p);
  }
}
