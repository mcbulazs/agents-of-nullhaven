// Art style test gallery: every hero, gear tier and enemy state, animated.
import { CORNERS } from "./engine.js";
import { drawHero, drawMite, drawStage, drawWarden } from "./pixel.js";

const $ = (id) => document.getElementById(id);
const CLASSES = [["blade", "Blade"], ["bow", "Bow"], ["spark", "Spark"]];
const COLS = ["Scout", "Reckless", "Tactician", "Brawler"];
const backdrop = new Image();
backdrop.src = "art/region-causeway-px.png";

const cycle = (t, offset, period, dur) => {
  const k = (((t + offset) % period) + period) % period;
  return k < dur ? k / dur : -1;
};

function label(g, text, x, y, size = 14, color = "#8b91a1") {
  g.font = `${size}px system-ui`;
  g.textAlign = "center";
  g.fillStyle = color;
  g.fillText(text, x, y);
}

function heroes(t) {
  const c = $("heroes"), g = c.getContext("2d");
  g.fillStyle = "#171a22";
  g.fillRect(0, 0, c.width, c.height);
  COLS.forEach((name, j) => {
    const p = CORNERS[name];
    label(g, `${name} (${p.x < 0 ? "look" : "do"}, ${p.y < 0 ? "deliberate" : "quick"})`, 200 + j * 270, 24, 15, "#e4e6ec");
  });
  CLASSES.forEach(([cls, name], i) => {
    const y = 190 + i * 180;
    label(g, name, 40, y - 50, 15, "#e4e6ec");
    g.fillStyle = "#1f2330";
    g.fillRect(90, y - 2, 1100, 3);
    COLS.forEach((corner, j) => {
      const p = CORNERS[corner];
      const off = (i * 4 + j) * 0.31;
      drawHero(g, 200 + j * 270, y, {
        cls, px: p.x, py: p.y, t: t + off,
        attack: cycle(t, off, 3.7, 0.26), ability: cycle(t, off + 1.8, 7.4, 0.46),
        hurt: -1, drink: -1,
      });
    });
  });
}

function gear(t) {
  const c = $("gear"), g = c.getContext("2d");
  g.fillStyle = "#171a22";
  g.fillRect(0, 0, c.width, c.height);
  const tiers = [null, "common", "rare", "epic"];
  CLASSES.forEach(([cls], i) => {
    tiers.forEach((r, j) => {
      const x = 70 + i * 400 + j * 92;
      const set = r ? { weapon: r, helmet: r, armour: r } : {};
      drawHero(g, x, 180, { cls, px: 0.3, py: -0.2, t: t + j * 0.4, attack: -1, ability: -1, hurt: -1, drink: -1, gear: set, scale: 0.8 });
      label(g, r || "none", x + 6, 210, 12, r === "rare" ? "#4f9cf0" : r === "epic" ? "#b07cf0" : "#8b91a1");
    });
  });
}

function enemies(t) {
  const c = $("enemies"), g = c.getContext("2d");
  g.fillStyle = "#171a22";
  g.fillRect(0, 0, c.width, c.height);
  const k = (t % 2.2) / 2.2;
  const states = [
    ["normal", { phase: "normal", jab: cycle(t, 0, 2.5, 0.3) }],
    ["winding up", { phase: "windup", wind: k }],
    ["exposed", { phase: "exposed" }],
    ["shielded", { phase: "shield" }],
    ["enraged", { phase: "normal", enraged: true, slam: cycle(t, 0, 3, 0.7) }],
  ];
  states.forEach(([name, s], i) => {
    const x = 110 + i * 205;
    drawWarden(g, x, 260, { t: t + i, wind: 0, enraged: false, slam: -1, jab: -1, dying: -1, scale: 0.75, ...s });
    label(g, name, x, 290, 13);
  });
  for (let i = 0; i < 4; i++) drawMite(g, 1080 + (i % 2) * 52 - i * 6, 150 + Math.floor(i / 2) * 70, { t, i, front: i < 2, open: i === 1, scale: 1.5 });
  label(g, "null mites", 1100, 290, 13);
}

function stage(t) {
  const c = $("stage"), g = c.getContext("2d");
  drawStage(g, backdrop, 960, 480, 380, t);
  drawHero(g, 190, 380, { cls: "blade", px: 0.56, py: -0.53, t, attack: cycle(t, 0, 2.4, 0.26), ability: -1, hurt: -1, drink: -1, gear: { weapon: "rare" } });
  drawWarden(g, 740, 380, { t, phase: (t % 9) < 4 ? "normal" : (t % 9) < 6.2 ? "windup" : "exposed", wind: ((t % 9) - 4) / 2.2, enraged: false, slam: -1, jab: -1, dying: -1 });
}

function frame(ts) {
  const t = ts / 1000;
  heroes(t);
  gear(t);
  enemies(t);
  stage(t);
  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);
