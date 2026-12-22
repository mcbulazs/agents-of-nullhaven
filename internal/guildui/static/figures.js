// The adventurers' pictures: every session rolls its own look and class (look.js), always the same
// one on the lane, the plate and in the hall. Enemies have ready-made portraits.
import { lookFor, dress } from "./look.js";
export const picture = (file) => new URL(`./art/figures/${file}.png`, import.meta.url).href;

/** The look of an adventurer: the session's id is the seed, so one name can look different in two guilds. */
export const lookOf = (id, name) => lookFor(name || "Nobody", undefined, `${name || "Nobody"} ${id || ""}`);
export const classOf = (id, name) => lookOf(id, name).klass;

const made = new Map(); // a few finished ones; a strip is about 1 MB
/** The finished strip of an adventurer (look.js dress). */
export function figure(id, name) {
  const key = `${id} ${name}`; let f = made.get(key);
  made.delete(key);
  if (!f) { f = dress(lookOf(id, name)); f.catch(() => made.delete(key)); }
  made.set(key, f);
  if (made.size > 8) made.delete(made.keys().next().value);
  return f;
}
function cut(d, x, y, w, h, bg) {
  const c = Object.assign(document.createElement("canvas"), { width: w, height: h }), g = c.getContext("2d");
  if (bg) { g.fillStyle = bg; g.fillRect(0, 0, w, h); }
  g.drawImage(d.sheet, x, y, w, h, 0, 0, w, h); return c;
}
/** Head and shoulders, 34 by 34. */
export async function faceOf(id, name) { return cut(await figure(id, name), 67, 37, 34, 34, "#5c7a80").toDataURL(); }
/** Standing, cut to size. */
export async function standing(id, name) {
  const d = await figure(id, name), px = cut(d, 0, 0, d.w, d.h).getContext("2d").getImageData(0, 0, d.w, d.h).data;
  let l = d.w, t = d.h, r = 0, b = 0;
  for (let y = 0; y < d.h; y++) for (let x = 0; x < d.w; x++) if (px[(y * d.w + x) * 4 + 3]) { l = Math.min(l, x); r = Math.max(r, x + 1); t = Math.min(t, y); b = Math.max(b, y + 1); }
  return cut(d, l, t, r - l, b - t).toDataURL();
}
