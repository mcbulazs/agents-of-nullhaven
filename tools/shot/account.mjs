// Screenshots of the settings page (/account), desktop and phone; fails on any page error, failed
// request, or a page that doesn't fit its window. Started like guild.mjs (against tools/guilddemo).
import { chromium } from "playwright";

const [base = "http://localhost:8096", cookie = "ls_demo_login_for_the_smoke_test", out = "/tmp"] = process.argv.slice(2);
const browser = await chromium.launch();
const errors = [];
for (const [tag, width, height, mobile] of [["d", 1600, 900, false], ["s", 1280, 720, false], ["t", 900, 700, false], ["m", 390, 844, true]]) {
  const ctx = await browser.newContext({ viewport: { width, height }, isMobile: mobile, hasTouch: mobile });
  await ctx.addCookies([{ name: "aon_s", value: cookie, url: base }]);
  const page = await ctx.newPage();
  page.on("pageerror", (e) => errors.push(`${tag}: ${e}`));
  page.on("console", (m) => m.type() === "error" && errors.push(`${tag}: ${m.text()}`));
  page.on("response", (r) => r.status() >= 400 && errors.push(`${tag}: ${r.status()} ${r.url()}`));
  const shot = async (name) => {
    await page.waitForTimeout(300);
    const over = await page.evaluate(() => [document.documentElement.scrollWidth - innerWidth, document.documentElement.scrollHeight - innerHeight, document.querySelector(".leaf").scrollTop, document.querySelector(".scenes").scrollTop]);
    if (over.some((n) => n > 1)) errors.push(`${tag} ${name}: doesn't fit or is scrolled (${over})`);
    await page.screenshot({ path: `${out}/account-${tag}-${name}.png` });
  };
  await page.goto(base + "/account");
  await page.waitForFunction(() => document.getElementById("level").textContent);
  await shot("computers");
  for (const name of ["data", "leave", "about"]) {
    await page.click(`.index [href="#${name}"]`);
    const shown = await page.evaluate(() => [...document.querySelectorAll(".leaf section")].filter((s) => s.offsetParent).map((s) => s.id).join());
    if (shown !== name) errors.push(`${tag}: picked ${name}, shows ${shown}`);
    await shot(name);
  }
  await page.click(".menu summary");
  await page.click('.drop [href="/account#data"]');
  if (await page.isVisible(".drop")) errors.push(`${tag}: the settings menu stays open`);
  await page.click('.index [href="#computers"]');
  await page.click('form[action="/account/machines/new"] button');
  await page.waitForSelector("#install");
  await shot("install");
  await ctx.close();
}
await browser.close();
if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
console.log("ok");
