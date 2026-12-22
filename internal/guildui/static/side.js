// The menu's numbers (templates/game.css.html), the same on every page of the game.
const $ = (id) => document.getElementById(id);
export const many = (n, one, more) => (n === 1 ? `1 ${one}` : `${n} ${more}`);

/** Fills in the guild's level, XP, gold and the mark on the town from the server's view. */
export function side(view) {
  const st = view.state;
  $("level").textContent = st.level;
  $("xptext").textContent = `${st.xp} / ${view.need} XP`;
  $("xpfill").style.width = Math.min(100, (100 * st.xp) / view.need) + "%";
  $("purse").textContent = st.gold;
  $("points").hidden = !view.points;
  const text = many(view.points, "point", "points") + " to spend";
  $("points").title = text;
  $("points").querySelector(".sr").textContent = text;
}

// the settings menu closes on a click anywhere else, or Escape
const menu = document.querySelector(".menu");
addEventListener("click", (e) => { if (!menu.contains(e.target)) menu.open = false; });
addEventListener("keydown", (e) => { if (e.key === "Escape") menu.open = false; });
