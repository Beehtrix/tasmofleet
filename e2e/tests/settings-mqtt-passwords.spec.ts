import { test, expect } from "../support/fixtures";
import { designAdmin } from "../support/seed";
import { startVisualStack, type VisualStack } from "../support/visual-stack";

// #1117: the Device MQTT passwords card listed every device without a password as an open row. On the 60-device fleet
// 55 rows said the same sentence and System, MQTT was 4,587 px tall, so the tab that exists to set up the broker hid
// the broker below a list. The card now says each reason once, with the count, and folds the reasons that resolve by
// themselves. The tiles are links, so the filters work with scripts off.
let fleet: VisualStack;
test.describe.configure({ mode: "serial" });
test.beforeAll(async ({ browser }) => {
  test.setTimeout(600_000);
  fleet = await startVisualStack("fleet", browser);
});
test.afterAll(async () => fleet?.stop());
test.use({ extraHTTPHeaders: designAdmin });

test("System, MQTT with 60 devices is under 1800 px tall at 1280", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto(fleet.app.url + "/settings/system?tab=mqtt");
  await expect(page.locator("#card-devicepasswords")).toBeVisible();
  await page.evaluate(() => document.fonts.ready);
  const height = await page.evaluate(() => document.documentElement.scrollHeight);
  expect(height, "the page height: a list of identical rows must not push the broker card away").toBeLessThan(1800);
});

test.describe("without scripts", () => {
  test.use({ javaScriptEnabled: false });

  test("the Password missing tile filters the card, and the devices that wait for a backup are a closed fold", async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.goto(fleet.app.url + "/settings/system?tab=mqtt");
    const card = page.locator("#card-devicepasswords");
    await card.getByRole("link", { name: /Password missing/ }).click();
    await expect(page).toHaveURL(/[?&]pw=missing(&|#|$)/);
    await expect(card.getByRole("link", { name: /Password missing/ })).toHaveAttribute("aria-current", "true");
    const fold = card.locator('details.fold[data-pw-group="nobackup"]');
    await expect(fold).toHaveCount(1);
    expect(await fold.evaluate((d) => (d as HTMLDetailsElement).open), "55 devices that wait for their first backup start closed").toBe(false);
    await expect(fold.locator("summary")).toContainText(/devices have no backup yet, so their password is read after the first backup\.$/);
    // a filtered view lists only what its tile counts: no device that has a password
    await expect(card.locator('[data-pw-group="works"]')).toHaveCount(0);
    const missing = Number((await card.locator(".sys-sum").filter({ hasText: "Password missing" }).locator(".sys-sum-value").textContent())!.trim());
    let listed = 0;
    for (const g of await card.locator("[data-pw-group]").all()) listed += await g.locator("a.sys-store-name").count();
    expect(listed, "the devices listed are the number on the tile").toBe(missing);
  });
});
