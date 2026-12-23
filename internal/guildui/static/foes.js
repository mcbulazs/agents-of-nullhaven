// Who holds a place and what it looks like there: always the same for the same place. Only looks, no
// rules: the server knows an enemy by its trait. The art and foes.json come from proto/painted/bake_lane.py.
const at = (f) => new URL("./art/" + f, import.meta.url).href;
const FOES = await (await fetch(at("foes/foes.json"))).json();
export const FRAMES = FOES._frames.foe;
delete FOES._frames;
export const foeInfo = (key) => FOES[key];
export const foeArt = (key) => at(`foes/${key}.png`);
export const sceneArt = (key, size) => at(`scenes/${key}-${size}.png`);

// the paintings of each land (the road also passes the barrows)
export const SCENES = {
  margin: ["margin-orchard-1", "margin-mill-1", "margin-mill-2", "margin-barrow-1", "margin-barrow-2"],
  road: ["road-bridge-1", "road-bridge-2", "road-inn-2", "margin-barrow-1", "margin-barrow-2"],
  marsh: ["marsh-chapel-1", "marsh-chapel-2", "marsh-landing-1", "marsh-landing-2"],
  ash: ["ash-forge-1", "ash-forge-2", "ash-village-2"],
  edge: ["edge-arches-1", "edge-arches-2", "edge-tower-1", "edge-tower-2"],
};
// the time of day, laid over the painting: day, evening, dusk
const LIGHT = ["", "rgba(150,50,20,.18)", "rgba(18,20,74,.30)"];
const KEEPERS = { gate: "foe-vorrak" }; // a stronghold with rules has its own

function roll(text, n) { // an even pick out of n, the same for the same text
  let h = 2166136261;
  for (let i = 0; i < text.length; i++) h = Math.imul(h ^ text.charCodeAt(i), 16777619);
  h = Math.imul(h ^ (h >>> 15), 2246822507); h = Math.imul(h ^ (h >>> 13), 3266489909);
  return ((h ^ (h >>> 16)) >>> 0) % n;
}
const landOf = (p) => (SCENES[p.land] ? p.land : "margin");

/** The enemy of a place: one of its land, with the place's trait if it has one; a gatekeeper in a stronghold. */
export function foeFor(p) {
  if (KEEPERS[p.rules]) return KEEPERS[p.rules];
  const land = landOf(p), all = Object.keys(FOES).filter((k) => FOES[k].land === land);
  const fit = all.filter((k) => (p.type === "stronghold" ? FOES[k].trait === "gate" : p.trait ? FOES[k].trait === p.trait : FOES[k].trait !== "gate"));
  return fit[roll("foe " + p.id, fit.length)];
}
/** The painting behind it, seen from either side, and the light on it. */
export function sceneFor(p) {
  const all = SCENES[landOf(p)];
  return { key: all[roll("scene " + p.id, all.length)], flip: roll("side " + p.id, 2) === 1, light: LIGHT[roll("light " + p.id, LIGHT.length)] };
}
