// The page: setup → pick a card → fight (canvas, side view) → loot → next card.
// All fight logic lives in engine.js; this file only draws it and passes the player's press.
import {
  CLASSES, CORNERS, DT, POLICIES, STANCES, alive, canFire, cornerName, createFight, nextSurge,
  step, tendencies,
} from "./engine.js";
import { EPICS, describe, equip, itemChoices } from "./items.js";

const $ = (id) => document.getElementById(id);
const RUN_LEN = 5;
const RESOLVE_SPEED = 12; // Resolve plays the rest out in a few seconds

// ---------- setup ----------

const hero = { cls: "blade", stance: "steady", x: 0.56, y: -0.53, level: 1, xp: 0, items: [] };

function choiceButtons(el, table, key, extra) {
  el.innerHTML = "";
  for (const [id, c] of Object.entries(table)) {
    const b = document.createElement("button");
    b.className = "choice" + (hero[key] === id ? " on" : "");
    b.innerHTML = `${c.name}${extra ? `<small>${extra(c)}</small>` : ""}`;
    b.onclick = () => {
      hero[key] = id;
      renderSetup();
    };
    el.appendChild(b);
  }
}

function renderSetup() {
  choiceButtons($("classes"), CLASSES, "cls", (c) => `${c.about} · ${c.ability}`);
  choiceButtons($("stances"), STANCES, "stance", (s) =>
    s.power > 1 ? "more damage, less guard, drinks later" : s.power < 1 ? "more guard, less damage, drinks sooner" : "even");
  $("corner").textContent = cornerName(hero.x, hero.y);
  $("tend").innerHTML = tendencies(hero.x, hero.y).map((t) => `<li>${t}</li>`).join("");
  drawChart();
}

function drawChart() {
  const c = $("chart");
  const g = c.getContext("2d");
  const W = c.width;
  g.clearRect(0, 0, W, W);
  g.strokeStyle = "#2e3340";
  g.strokeRect(0.5, 0.5, W - 1, W - 1);
  g.beginPath();
  g.moveTo(W / 2, 0); g.lineTo(W / 2, W); g.moveTo(0, W / 2); g.lineTo(W, W / 2);
  g.stroke();
  g.fillStyle = "#8b91a1";
  g.font = "10px system-ui";
  g.fillText("Tactician", 4, W - 6);
  g.fillText("Scout", 4, 12);
  g.fillText("Reckless", W - 46, 12);
  g.fillText("Brawler", W - 42, W - 6);
  // x: look (left) → do (right); y: deliberate (bottom) → quick (top)
  const px = ((hero.x + 1) / 2) * W;
  const py = (1 - (hero.y + 1) / 2) * W;
  g.fillStyle = "#f0b429";
  g.beginPath();
  g.arc(px, py, 6, 0, Math.PI * 2);
  g.fill();
}

for (const id of ["px", "py"]) {
  $(id).oninput = () => {
    hero.x = Number($("px").value);
    hero.y = Number($("py").value);
    renderSetup();
  };
}
for (const [name, p] of Object.entries(CORNERS)) {
  const b = document.createElement("button");
  b.textContent = name;
  b.onclick = () => {
    hero.x = p.x;
    hero.y = p.y;
    $("px").value = p.x;
    $("py").value = p.y;
    renderSetup();
  };
  $("presets").appendChild(b);
}

// ---------- the run ----------

let run = null;

function show(...ids) {
  for (const id of ["setup", "cards", "fight", "after"]) $(id).classList.toggle("hidden", !ids.includes(id));
  $("gear").classList.toggle("hidden", !run);
}

$("start").onclick = () => {
  hero.level = 1;
  hero.xp = 0;
  hero.items = [];
  // a fresh seed each run unless one is typed in (to replay a run)
  const typed = Number($("seed").value);
  run = { seed: typed || 1 + Math.floor(Math.random() * 1e6), index: 0, results: [] };
  showCards();
};

function runInfo() {
  if (!run) return "";
  const w = run.results.filter((r) => r.win).length;
  return `${CLASSES[hero.cls].name} · ${cornerName(hero.x, hero.y)} · level ${hero.level} · card ${Math.min(run.index + 1, RUN_LEN)} of ${RUN_LEN} · ${w} won · seed ${run.seed}`;
}

function renderGear() {
  $("gearlist").innerHTML = hero.items.length
    ? hero.items.map((it) => `<li class="${it.rarity}"><b>${it.name}</b> (${it.slot}): ${describe(it).join(", ")}</li>`).join("")
    : "<li>nothing yet</li>";
}

const KIND_TEXT = {
  boss: (c) => ["Boss", `One strong enemy with a pattern. Your choice: when to fire ${c.ability}.`],
  swarm: () => ["Swarm", "Many weak enemies: a trickle, a pack, then a horde. Your choice: when to use your one Nova."],
};

function showCards() {
  $("runinfo").textContent = runInfo();
  renderGear();
  $("cardinfo").textContent = `(tier ${run.index + 1}: enemies ${Math.round((0.8 + 0.2 * run.index - 1) * 100) >= 0 ? "+" : ""}${Math.round((0.8 + 0.2 * run.index - 1) * 100)}%; in the game your agent's turns make these)`;
  const row = $("cardrow");
  row.innerHTML = "";
  for (const kind of ["boss", "swarm"]) {
    const [title, text] = KIND_TEXT[kind](CLASSES[hero.cls]);
    const b = document.createElement("button");
    b.className = "card";
    b.innerHTML = `<span class="tag">encounter</span><b>${title}</b><p>${text}</p>`;
    b.onclick = () => startFight(kind);
    row.appendChild(b);
  }
  const st = document.createElement("div");
  st.className = "card";
  st.innerHTML = `<span class="tag">stance for this fight</span><div class="choices" id="stance2"></div>`;
  row.appendChild(st);
  const s2 = $("stance2");
  for (const [id, s] of Object.entries(STANCES)) {
    const b = document.createElement("button");
    b.textContent = s.name;
    b.className = hero.stance === id ? "on" : "";
    b.onclick = () => {
      hero.stance = id;
      showCards();
    };
    s2.appendChild(b);
  }
  show("cards");
}

// ---------- the fight ----------

let fight = null;
let auto = false;
let speed = 1;
let pendingFire = false;
let acc = 0;
let lastTs = 0;
let fx = []; // floating texts {text, x, y, color, size, born, life}
let banner = null; // {text, color, born}
let lunge = 0; // hero lunge timer
const flash = new Map(); // enemy id → time of last hit
let endShownAt = 0;

function startFight(kind) {
  const seed = run.seed * 1000 + run.index;
  // card 1 is easy (game-loop.md 4.2), then enemies grow 20% a card so they keep pace with the
  // hero's levels and items: on Resolve about 94% → 69% over the run, good play 96% → 84%
  fight = createFight({ seed, kind, hero: { ...hero }, difficulty: 0.8 + 0.2 * run.index });
  auto = false;
  pendingFire = false;
  acc = 0;
  fx = [];
  banner = null;
  endShownAt = 0;
  flash.clear();
  $("hint").textContent = kind === "boss"
    ? "One real choice: when to fire. The boss shows what it is about to do."
    : "One real choice: when to use the Nova (once a fight). Packs are announced.";
  $("resolve").disabled = false;
  show("fight");
}

$("move").onclick = () => (pendingFire = true);
$("resolve").onclick = resolveNow;
$("speed").onclick = () => {
  speed = speed === 1 ? 2 : 1;
  $("speed").textContent = `Speed ${speed}×`;
};
// HUD buttons never keep focus, so Space only ever means "fire"
for (const id of ["move", "resolve", "speed"]) {
  $(id).tabIndex = -1;
  $(id).addEventListener("mouseup", () => $(id).blur());
}
document.addEventListener("keydown", (e) => {
  if (!fight || fight.over || $("fight").classList.contains("hidden")) return;
  if (e.repeat) return;
  if (e.code === "Space") {
    e.preventDefault();
    pendingFire = true;
  } else if (e.key === "r" || e.key === "R") resolveNow();
});

function resolveNow() {
  if (!fight || fight.over) return;
  auto = true;
  $("resolve").disabled = true;
  banner = { text: "Resolving…", color: "#8b91a1", born: performance.now() };
}

// layout
const W = 960, H = 400, GY = 300, HX = 190, BX = 740;

function enemyPos(state, e, i, now) {
  const col = Math.floor(i / 4), row = i % 4;
  let x = 330 + col * 46 + (row % 2) * 12;
  const y = GY - 22 - row * 40;
  const age = state.t - e.born;
  if (age < 1) x += (1 - age) * 500; // runs in from the right
  return { x, y };
}

function addFx(text, x, y, color, size = 16, life = 900) {
  fx.push({ text, x: x + (Math.random() - 0.5) * 20, y, color, size, born: performance.now(), life });
}

function targetPos(id) {
  if (id === "boss") return { x: BX, y: GY - 110 };
  const list = fight.swarm.enemies.filter((e) => !e.dead || e.id === id);
  const i = list.findIndex((e) => e.id === id);
  return i < 0 ? { x: 400, y: GY - 60 } : enemyPos(fight, list[i], i);
}

function handleEvents(events) {
  const now = performance.now();
  for (const e of events) {
    switch (e.type) {
      case "hit": {
        const p = targetPos(e.target);
        const color = e.ability || e.skill ? "#f0b429" : e.crit ? "#ffd27a" : "#e4e6ec";
        addFx(String(e.amount) + (e.crit ? "!" : ""), p.x, p.y - 30, color, e.ability ? 24 : e.crit ? 19 : 15);
        flash.set(e.target, now);
        if (!e.ability && !e.skill) lunge = now;
        break;
      }
      case "hurt":
        addFx("−" + e.amount, HX, GY - 120, "#e05656", e.from === "slam" ? 26 : 15);
        break;
      case "dodge":
        addFx("dodge", HX, GY - 120, "#8b91a1", 13);
        break;
      case "heal":
        addFx(`+${e.amount} ${e.why}`, HX, GY - 140, "#4caf7d", 16, 1300);
        break;
      case "ability":
        if (e.tag) banner = { text: e.tag, color: e.tag === "Blocked" ? "#4fc3d9" : "#f0b429", born: now };
        break;
      case "skill":
        addFx(CLASSES[fight.hero.cls].ability, HX + 60, GY - 150, "#f0b429", 14);
        break;
      case "say":
        banner = { text: e.text, color: e.who === "boss" ? "#e05656" : "#f0b429", born: now };
        break;
      case "phase":
        if (e.phase === "windup") addFx("winding up…", BX, GY - 200, "#ff8c42", 16, 1200);
        if (e.phase === "shield") addFx("shield", BX, GY - 200, "#4fc3d9", 16, 1200);
        if (e.phase === "exposed") addFx("open!", BX, GY - 200, "#f0d264", 16, 1200);
        break;
      case "end":
        banner = { text: e.win ? "Victory" : e.why === "time" ? "Out of time" : "Defeated", color: e.win ? "#4caf7d" : "#e05656", born: now };
        endShownAt = now;
        break;
    }
  }
}

function frame(ts) {
  const dt = Math.min(0.1, (ts - lastTs) / 1000 || 0);
  lastTs = ts;
  if (fight && !fight.over && !$("fight").classList.contains("hidden")) {
    acc += dt * speed * (auto ? RESOLVE_SPEED : 1);
    while (acc >= DT && !fight.over) {
      acc -= DT;
      const fire = auto ? POLICIES.resolve(fight) : pendingFire;
      pendingFire = false;
      step(fight, fire);
      handleEvents(fight.events);
    }
  }
  if (fight && !$("fight").classList.contains("hidden")) {
    draw(ts);
    hud();
    if (fight.over && endShownAt && ts - endShownAt > 1400) afterFight();
  }
  requestAnimationFrame(frame);
}
requestAnimationFrame(frame);

function hud() {
  const b = $("move");
  const h = fight.hero;
  const ready = canFire(fight) && !auto;
  if (fight.kind === "boss") {
    b.textContent = ready ? `${CLASSES[h.cls].ability} (Space)` : `${CLASSES[h.cls].ability} ${Math.floor(h.charge * 100)}%`;
  } else {
    b.textContent = fight.swarm.novaUsed ? "Nova used" : ready ? "Nova (Space)" : `Nova ${Math.floor(h.charge * 100)}%`;
  }
  b.disabled = !ready;
  b.classList.toggle("ready", ready);
}

// ---------- drawing ----------

const stage = $("stage");
const g = stage.getContext("2d");

function bar(x, y, w, h, frac, color, back = "#2a2f3b") {
  g.fillStyle = back;
  g.fillRect(x, y, w, h);
  g.fillStyle = color;
  g.fillRect(x, y, w * Math.max(0, Math.min(1, frac)), h);
}

function draw(now) {
  g.clearRect(0, 0, W, H);
  // ground
  g.fillStyle = "#1a1d25";
  g.fillRect(0, GY, W, H - GY);
  g.strokeStyle = "#2e3340";
  g.beginPath();
  g.moveTo(0, GY + 0.5);
  g.lineTo(W, GY + 0.5);
  g.stroke();

  drawHero(now);
  if (fight.kind === "boss") drawBoss(now);
  else drawSwarm(now);

  // floating texts
  g.textAlign = "center";
  fx = fx.filter((f) => now - f.born < f.life);
  for (const f of fx) {
    const k = (now - f.born) / f.life;
    g.globalAlpha = 1 - k * k;
    g.fillStyle = f.color;
    g.font = `bold ${f.size}px system-ui`;
    g.fillText(f.text, f.x, f.y - k * 40);
  }
  g.globalAlpha = 1;

  // banner
  if (banner && now - banner.born < 1600) {
    const k = (now - banner.born) / 1600;
    g.globalAlpha = 1 - k * k;
    g.fillStyle = banner.color;
    g.font = "bold 30px system-ui";
    g.fillText(banner.text, W / 2, 60);
    g.globalAlpha = 1;
  }

  // clock and info
  g.textAlign = "left";
  g.fillStyle = "#8b91a1";
  g.font = "13px system-ui";
  const strength = Math.round((fight.roll * fight.difficulty - 1) * 100);
  g.fillText(`${fight.t.toFixed(0)}s · enemies this fight: ${strength >= 0 ? "+" : ""}${strength}%`, 12, 20);
  if (fight.kind === "swarm") {
    const sw = fight.swarm;
    const left = sw.spawns.length - sw.next + alive(fight);
    g.fillText(`${left} enemies left`, 12, 38);
    const size = (k) => sw.spawns.filter((p) => p.surge === k).length;
    const s = nextSurge(fight);
    const pack = fight.t < sw.surges[0];
    g.fillText(s === null ? "the horde is here" : `still to come: ${pack ? `a pack of ${size(1)}, then ` : ""}a horde of ${size(2)}`, 12, 56);
    if (s !== null && s < 8) {
      g.fillStyle = "#f0b429";
      g.font = "bold 15px system-ui";
      g.fillText(`${pack ? "Pack" : "Horde"} in ${Math.ceil(s)}s`, 12, 76);
    }
  }
}

function drawHero(now) {
  const h = fight.hero;
  const l = now - lunge < 120 ? 18 : 0;
  const x = HX + l;
  g.fillStyle = h.hp > 0 ? { blade: "#6f8fbf", bow: "#5fae7a", spark: "#9a7ad6" }[h.cls] : "#444";
  g.beginPath();
  if (h.cls === "blade") g.rect(x - 28, GY - 70, 56, 70);
  else if (h.cls === "bow") {
    g.moveTo(x - 30, GY); g.lineTo(x, GY - 76); g.lineTo(x + 30, GY); g.closePath();
  } else g.arc(x, GY - 36, 36, 0, Math.PI * 2);
  g.fill();
  // bars
  bar(HX - 50, GY - 104, 100, 9, h.hp / h.maxHp, h.hp < 0.3 * h.maxHp ? "#e05656" : "#4caf7d");
  g.fillStyle = "#e4e6ec";
  g.font = "12px system-ui";
  g.textAlign = "center";
  g.fillText(`${Math.max(0, Math.ceil(h.hp))} / ${h.maxHp}`, HX, GY - 110);
  // charge: the move (and in the Swarm, the class ability that fires by itself)
  const moveCharge = fight.kind === "swarm" && fight.swarm.novaUsed ? 0 : h.charge;
  bar(HX - 50, GY + 14, 100, 7, moveCharge, canFire(fight) ? "#f0b429" : "#a07a20");
  g.fillStyle = "#8b91a1";
  g.fillText(fight.kind === "boss" ? CLASSES[h.cls].ability : fight.swarm.novaUsed ? "Nova used" : "Nova", HX, GY + 36);
  if (fight.kind === "swarm") {
    bar(HX - 50, GY + 44, 100, 4, h.skill, "#6f7890");
    g.fillText(`${CLASSES[h.cls].ability} (auto)`, HX, GY + 62);
  }
  // potions
  for (let i = 0; i < 2; i++) {
    g.fillStyle = i < h.potions ? "#4caf7d" : "#2a2f3b";
    g.beginPath();
    g.arc(HX + 66 + i * 14, GY - 99, 5, 0, Math.PI * 2);
    g.fill();
  }
}

function drawBoss(now) {
  const b = fight.boss;
  const hitFlash = now - (flash.get("boss") || 0) < 90;
  const x = BX - 60, y = GY - 170, w = 120, h = 170;
  let body = b.enraged ? "#c0392b" : "#8e3b3b";
  if (b.hp <= 0) body = "#444";
  g.fillStyle = hitFlash ? "#ffffff" : body;
  g.fillRect(x, y, w, h);
  // eyes
  g.fillStyle = b.phase === "exposed" ? "#555" : "#ffd27a";
  g.fillRect(x + 28, y + 36, 16, 8);
  g.fillRect(x + w - 44, y + 36, 16, 8);
  g.lineWidth = 4;
  if (b.phase === "windup") {
    const k = 1 - b.timer / b.phaseLen;
    g.strokeStyle = `rgba(255,140,66,${0.5 + 0.5 * Math.abs(Math.sin(now / 90))})`;
    g.strokeRect(x - 6, y - 6, w + 12, h + 12);
    g.fillStyle = "#ff8c42";
    g.font = "bold 42px system-ui";
    g.textAlign = "center";
    g.fillText("!", BX, y - 20);
    bar(BX - 60, y - 14, 120, 6, k, "#ff8c42");
    g.font = "12px system-ui";
    g.fillText("fire now to interrupt?", BX, y - 64);
  } else if (b.phase === "shield") {
    g.strokeStyle = "rgba(79,195,217,0.9)";
    g.beginPath();
    g.arc(BX, GY - 80, 120, Math.PI, 0);
    g.stroke();
    g.fillStyle = "rgba(79,195,217,0.12)";
    g.fill();
  } else if (b.phase === "exposed") {
    g.strokeStyle = "#f0d264";
    g.setLineDash([8, 6]);
    g.strokeRect(x - 6, y - 6, w + 12, h + 12);
    g.setLineDash([]);
  }
  g.lineWidth = 1;
  // HP bar top right
  bar(BX - 150, 18, 300, 12, b.hp / b.maxHp, b.enraged ? "#e05656" : "#c0392b");
  g.fillStyle = "#e4e6ec";
  g.font = "12px system-ui";
  g.textAlign = "center";
  g.fillText(`Boss · ${Math.max(0, Math.ceil(b.hp))} / ${b.maxHp}${b.enraged ? " · ENRAGED" : ""}`, BX, 46);
  g.fillStyle = "#8b91a1";
  g.fillText({ normal: "", windup: "winding up a slam", exposed: "exposed", shield: "shielded" }[b.phase], BX, GY + 24);
}

function drawSwarm(now) {
  const list = fight.swarm.enemies.filter((e) => !e.dead);
  list.forEach((e, i) => {
    const p = enemyPos(fight, e, i, now);
    const hitFlash = now - (flash.get(e.id) || 0) < 90;
    g.fillStyle = hitFlash ? "#ffffff" : i < 4 ? "#b5523b" : "#7a3d31";
    g.beginPath();
    g.arc(p.x, p.y, 15, 0, Math.PI * 2);
    g.fill();
    if (e.recover > 0) {
      g.strokeStyle = "#f0d264";
      g.lineWidth = 2;
      g.stroke();
      g.lineWidth = 1;
    }
    bar(p.x - 14, p.y - 24, 28, 3, e.hp / e.maxHp, "#e05656");
  });
}

// ---------- after a fight ----------

function afterFight() {
  const f = fight;
  fight = null;
  run.results.push({ kind: f.kind, win: f.win, t: f.t, fired: f.hero.fired });
  $("runinfo").textContent = runInfo();
  $("aftertitle").textContent = f.win ? "Victory" : "Defeated";
  $("loot").innerHTML = "";
  $("next").classList.add("hidden");
  const last = run.index + 1 >= RUN_LEN;
  hero.xp += f.win ? 1 : 0.5; // a loss gives half XP
  hero.level = 1 + Math.floor(hero.xp);
  if (f.win) {
    $("aftertext").textContent = `Won in ${f.t.toFixed(0)}s, level ${hero.level}. Pick one item to keep:`;
    const choices = itemChoices(run.seed * 7919 + run.index, hero.cls, hero.level);
    for (const it of choices) {
      const b = document.createElement("button");
      b.className = `card ${it.rarity}`;
      const old = hero.items.find((o) => o.slot === it.slot);
      b.innerHTML = `<span class="tag">${it.rarity}${it.effect ? " · " + EPICS[it.effect].kind : ""} · ${it.slot}</span>` +
        `<b>${it.name}</b><p>${describe(it).join("<br>")}</p>${old ? `<p>replaces ${old.name}</p>` : ""}`;
      b.onclick = () => {
        hero.items = equip(hero.items, it);
        nextCard(last);
      };
      $("loot").appendChild(b);
    }
  } else {
    $("aftertext").textContent = `The card is spent: half XP (level ${hero.level}), no loot. Nothing else is lost.`;
    $("next").textContent = last ? "See the run" : "Next card";
    $("next").classList.remove("hidden");
    $("next").onclick = () => nextCard(last);
  }
  show("after");
}

function nextCard(last) {
  run.index++;
  if (!last) return showCards();
  const w = run.results.filter((r) => r.win).length;
  $("aftertitle").textContent = `Run over: ${w} of ${RUN_LEN} won`;
  $("aftertext").innerHTML = run.results.map((r, i) =>
    `${i + 1}. ${r.kind === "boss" ? "Boss" : "Swarm"}: ${r.win ? "won" : "lost"} (${r.t.toFixed(0)}s, move used ${r.fired}×)`).join("<br>");
  $("loot").innerHTML = "";
  renderGear();
  $("next").textContent = "New run";
  $("next").classList.remove("hidden");
  $("next").onclick = () => {
    run = null;
    $("runinfo").textContent = "";
    renderSetup();
    show("setup");
  };
  show("after");
}

renderSetup();
show("setup");
