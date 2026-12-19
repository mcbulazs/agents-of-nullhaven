// Shared UI steps for the harness: real clicks only.
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

/** Opens the Research screen, picks the node by its card name and buys it; stays on the screen. */
export async function research(page, name) {
  await page.getByRole("button", { name: "Research", exact: true }).click();
  await page.locator(".rs-card", { hasText: name }).click();
  await sleep(200);
  const buy = page.locator(".rs-buy");
  if (await buy.isDisabled()) throw new Error(`can't research ${name}: ${await page.locator(".rs-why").textContent()}`);
  await buy.click();
  await page.locator(".rs-card.unlocked", { hasText: name }).waitFor({ timeout: 3000 });
}

export async function factoryScreen(page) {
  await page.getByRole("button", { name: "Factory", exact: true }).click();
  await sleep(500);
}
