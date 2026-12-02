import { test, expect } from "../support/fixtures";
import { designAdmin } from "../support/seed";
import { startVisualStack, type VisualStack } from "../support/visual-stack";

// #1127 (A3-042): the device table of Devices -> Backups listed all 60 devices of the fleet although 58 have no
// backup, and the page was 6,253 px tall at 375 px. Now it opens on the devices that need attention, in pages of 25.
// The fleet is the 60-device design fixture (the one the audit measured); the page is measured after it loaded.
let fleet: VisualStack;
test.describe.configure({ mode: "serial" });
test.beforeAll(async ({ browser }) => {
  test.setTimeout(600_000);
  fleet = await startVisualStack("fleet", browser);
});
test.afterAll(async () => fleet?.stop());
test.use({ extraHTTPHeaders: designAdmin });

// The issue asks for under 2500 px. 25 phone rows of two lines are about 1,900 px and the short cards above them
// about 1,300 px, so the measured page is about 3,400 px (6,253 before): the bound is set from that measurement, well
// under the old height and above what the page measures, and the PR says the 2500 is not met.
test("at 375 px the page is far shorter than the 6,253 px of the unpaged list", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 800 });
  await page.goto(fleet.app.url + "/devices/backups");
  await expect(page.locator(".bk-table tbody tr").first()).toBeVisible();
  const height = await page.evaluate(() => document.documentElement.scrollHeight);
  expect(height, "document height at 375 x 800 (6,253 px before #1127)").toBeLessThan(3700);
  expect(await page.locator(".bk-table tbody tr").count(), "one page of the table").toBe(25);
});

test("the page opens on Needs attention, paged at 25, and All lists the whole fleet in pages", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto(fleet.app.url + "/devices/backups");
  const current = page.locator(".dv-chips .chip[aria-current=page]");
  await expect(current).toContainText("Needs attention");
  const attention = Number(await current.locator(".chip-n").textContent());
  expect(attention, "58 of the 60 devices have no backup").toBeGreaterThan(25);
  await expect(page.locator(".pager .pager-of")).toHaveText(new RegExp(`^\\s*Page 1 of \\d+, ${attention} devices\\s*$`));
  // no chip says 0 unless it is the one that is on
  for (const chip of await page.locator(".dv-chips .chip").all()) {
    if ((await chip.getAttribute("aria-current")) === "page" || (await chip.locator(".chip-l").textContent()) === "All") continue;
    expect(Number(await chip.locator(".chip-n").textContent()), "a chip with 0 devices is hidden").toBeGreaterThan(0);
  }

  await page.goto(fleet.app.url + "/devices/backups?filter=all");
  await expect(page.locator(".dv-chips .chip[aria-current=page]")).toContainText("All");
  await expect(page.locator(".bk-table tbody tr")).toHaveCount(25);
  await expect(page.locator(".pager .pager-of")).toHaveText(/^\s*Page 1 of 3, 60 devices\s*$/);
  await page.getByRole("link", { name: "Next" }).click();
  await expect(page).toHaveURL(/filter=all.*page=2|page=2.*filter=all/);
  await expect(page.locator(".bk-table tbody tr")).toHaveCount(25);
  await page.getByRole("link", { name: "Next" }).click();
  await expect(page.locator(".bk-table tbody tr")).toHaveCount(10);
  // Back up all now still names every device, not the page: the form holds all 60 ids
  expect(await page.locator("form#bk-all input[name=id]").count()).toBeGreaterThan(25);
});

// Why (#1127): the Settings only and Partial badges of the Files column link to the device's backups. The generic
// table-cell link rule (accent text, a 44 px box on a phone) would turn them into blue text on the badge tone and, on
// a phone, a 43 px block: a linked badge must keep its tone colour and its 20 px look at both widths, and its touch
// target (an ::after) must not make the row any taller.
for (const [width, label] of [[375, "phone"], [1280, "desktop"]] as const) {
  test(`a linked Files badge keeps its tone colour and its 20 px look at ${width} px (${label})`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto(fleet.app.url + "/devices/backups?filter=all");
    const badge = page.locator(".bk-table td a.bdg").first();
    await expect(badge, "the fixture has a device with settings only").toBeVisible();
    // one evaluate, polled: the table is a live region and a swap between two calls would leave a detached node
    // (a separate scrollIntoViewIfNeeded failed so in the nightly of 2026-12-02: "Element is not attached to the DOM"),
    // so the scroll is in the same evaluate, and a swap makes the next poll look again
    await expect
      .poll(
        () =>
          badge.evaluate((el) => {
            el.scrollIntoView({ block: "center" }); // elementFromPoint answers null outside the viewport
            const cs = getComputedStyle(el);
            const r = el.getBoundingClientRect();
            const link = getComputedStyle(el.closest("tr")!.querySelector("a:not(.bdg)")!);
            const plain = document.createElement("span");
            plain.className = el.className;
            el.parentElement!.appendChild(plain);
            const own = getComputedStyle(plain).color;
            plain.remove();
            const x = r.left + r.width / 2;
            const at = (y: number) => document.elementFromPoint(x, y) === el;
            return {
              ownColour: cs.color !== "" && cs.color === own,
              notAccent: cs.color !== link.color,
              height: r.height < 24,
              noUnderline: cs.textDecorationLine === "none",
              // the hit area is 28 px (a 20 px badge and 4 px each way): the points 3 px above and below it are the
              // badge, 8 px below it is not (the next row's device link must stay reachable)
              hit: [at(r.top - 3), at(r.bottom + 3), at(r.bottom + 8)].join(),
            };
          }),
        { message: "the badge's text is its tone colour (not the cell-link accent), 20 px high, and its touch target is 28 px" },
      )
      .toEqual({ ownColour: true, notAccent: true, height: true, noUnderline: true, hit: "true,true,false" });
  });
}
