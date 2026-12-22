// Which picture an adventurer has: by first name (internal/guild AdventurerName), so the same
// adventurer looks the same on the lane, the plates and in the hall. Three figures so far.
const KNIGHT = "Tobin Rurik Ansel Corwin Edric Garrick Ivo Matthis Osric Ulf Wendel Alard Cael Doran".split(" ");
const ROS = "Roswitha Elske Fenna Jorun Kestrel Nell Pella Quill Tamsin Vesna".split(" ");
export function figureOf(name) {
  const first = String(name || "").split(" ")[0];
  return KNIGHT.includes(first) ? "knight" : ROS.includes(first) ? "ros" : "brida";
}
export const picture = (file) => new URL(`./art/figures/${file}.png`, import.meta.url).href;
