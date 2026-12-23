// The guild page's debug panel (server: guild_debug.go): made-up Claude turns, sent one action at
// a time through the same rules as the hook's, and a reset. Served to everyone, shown and
// answered only for players with the panel.
const $ = (id) => document.getElementById(id), rand = Math.random;
const sleep = (ms) => new Promise((ok) => setTimeout(ok, ms));
const say = (t) => { $("dnote").textContent = t; };
const speed = () => Number($("dspeed").value);

// what each kind of Claude does in a turn: how likely each action is, and how often one fails
const STYLES = {
  mixed: { look: 35, strike: 45, ally: 8, other: 7, quiet: 5, fail: 0.08 },
  reader: { look: 80, strike: 8, other: 7, quiet: 5, fail: 0.02 },
  builder: { look: 12, strike: 78, ally: 5, quiet: 5, fail: 0.08 },
  talker: { look: 15, strike: 5, quiet: 80, fail: 0, few: true },
  failer: { look: 25, strike: 70, other: 5, fail: 0.5 },
};

async function post(path, body) {
  const r = await fetch("/guild/debug/" + path, { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(body) }).catch(() => null);
  if (!r?.ok) throw new Error(r ? `The server answered ${r.status}.` : "The server can't be reached.");
  return r.json();
}
const act = (session, k, ok = true) => post("event", { session, k, ok });

function choose(style) {
  const kinds = Object.entries(style).filter(([k]) => k !== "fail" && k !== "few");
  let r = rand() * kinds.reduce((sum, [, n]) => sum + n, 0);
  for (const [k, n] of kinds) if ((r -= n) < 0) return k;
  return kinds[0][0];
}

/** One turn: a prompt, a few actions, the end. Says whether it decided the place. */
async function turn() {
  const session = Number($("dwho").value), style = STYLES[$("dstyle").value];
  let decided = null;
  const send = async (k, ok) => { decided = (await act(session, k, ok)).decided || decided; };
  await send("prompt");
  for (let i = 0, n = (style.few ? 1 : 3) + Math.floor(rand() * (style.few ? 3 : 6)); i < n; i++) {
    await sleep(speed());
    const k = choose(style);
    await send(k, k === "quiet" || rand() >= style.fail);
  }
  await sleep(speed());
  await send("end");
  return decided;
}

let running = false, stop = false;
/** Plays turns until done(decided) says so or Stop is pressed. */
async function play(done) {
  if (running) return;
  running = true; stop = false; busy();
  let turns = 0, fast = false;
  try {
    for (;;) {
      say(`Playing turn ${turns + 1}…`);
      fast ||= speed() < 1000;
      const decided = await turn();
      turns++;
      const result = decided ? ` ${decided.name} ${decided.won ? "was taken" : "stays with the enemy"}.` : "";
      say(`${turns === 1 ? "One turn" : turns + " turns"} played.${result}`);
      if (stop || done(decided)) break;
      await sleep(speed() * 2);
    }
  } catch (e) { say(e.message); }
  // fast turns run ahead of the lane: skip to where the guild is now
  if (fast) { await sleep(300); dispatchEvent(new Event("guild-jump")); }
  running = false; busy();
}

function busy() {
  for (const b of $("debug").querySelectorAll("button")) b.disabled = running;
  $("dstop").disabled = !running;
}

$("dturn").onclick = () => play(() => true);
$("dplace").onclick = () => play((decided) => decided);
$("dauto").onclick = () => play(() => false);
$("dstop").onclick = () => { stop = true; $("dstop").disabled = true; };
$("dacts").onclick = async (e) => {
  const b = e.target.closest("button");
  if (!b) return;
  try {
    const n = await act(Number($("dwho").value), b.dataset.k, !("fail" in b.dataset));
    say(n.beats?.length ? "" : "Nothing happened: outside a turn only a prompt counts.");
  } catch (err) { say(err.message); }
};
if ($("dreset")) $("dreset").onclick = async () => {
  if (!confirm("Reset the guild? Its levels, gold, town, adventurers and map are deleted for good.")) return;
  // the server tells every open page to load again; this one doesn't wait for it
  try { await post("reset", {}); location.reload(); } catch (e) { say(e.message); }
};

if ($("dlevels")) $("dlevels").onclick = async () => { try { await post("levels", {}); location.reload(); } catch (e) { say(e.message); } };

// stay open over the reload after a reset
const OPEN = "aon-guild-debug";
try { $("debug").open = sessionStorage.getItem(OPEN) === "1"; } catch { /* private window */ }
$("debug").addEventListener("toggle", () => { try { sessionStorage.setItem(OPEN, $("debug").open ? "1" : "0"); } catch { /* private window */ } });
