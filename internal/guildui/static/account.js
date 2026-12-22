// The settings page (/account): the menu's numbers and the copy buttons. The page works without it.
import { side } from "./side.js";

// picking a page in the settings menu stays on this page, so the menu has to be closed here
const menu = document.querySelector(".menu");
menu.addEventListener("click", (e) => { if (e.target.closest(".drop a")) menu.open = false; });

// the clipboard needs https (or localhost); without it the command is still there to select
if (navigator.clipboard) for (const b of document.querySelectorAll("[data-copy]")) {
  b.hidden = false;
  b.onclick = async () => {
    try { await navigator.clipboard.writeText(b.previousElementSibling.textContent); b.textContent = "Copied"; }
    catch { b.textContent = "Not copied"; }
    setTimeout(() => { b.textContent = "Copy"; }, 2000);
  };
}

// a player outside the guild test has no numbers in the menu
if (document.getElementById("level")) try {
  const r = await fetch("/guild/state", { cache: "no-store" });
  if (r.ok) side(await r.json());
} catch { /* the menu stays without numbers */ }
