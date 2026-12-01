import { test, expect } from "../support/fixtures";
import { App, Devenv, startApp, startDevenv, writeTasmoAdminDir } from "../support/stack";

// #1120: the device Settings form reads the same in the markup, on a desktop and on a phone. The cards are listed in
// the order a person reads them (Names, MQTT, Network, Time, Power, Advanced) and drawn in two stacks from 45rem, so the
// document order is the visual order (the first column from top to bottom, then the second) at every width. A phone rank
// or a column assignment that drifts from the list breaks it.
let app: App;
let env: Devenv;
test.beforeAll(async () => {
  env = await startDevenv();
  app = await startApp({
    env: { TASMOFLEET_AUTH_MODE: "header", TASMOFLEET_TRUSTED_PROXIES: "127.0.0.1/32", TASMOFLEET_ADMIN_GROUPS: "adm" },
  });
  app.cli(["import", "tasmoadmin", writeTasmoAdminDir(env.devices)]);
});
test.afterAll(async () => {
  await app?.stop();
  await env?.stop();
});

const admin = { "X-authentik-username": "adam", "X-authentik-groups": "adm" };

for (const width of [1280, 1000, 720, 375]) {
  test(`device settings: the document order is the visual order at ${width} px`, async ({ page }) => {
    await page.setExtraHTTPHeaders(admin);
    await page.setViewportSize({ width, height: 900 });
    await page.goto(app.url + "/devices");
    await page.getByRole("link", { name: "plug-4m-http", exact: true }).click();
    const id = page.url().match(/devices\/(\d+)/)![1];
    await page.goto(`${app.url}/devices/${id}/settings`);
    await expect(page.locator("form.devform-cards")).toBeVisible({ timeout: 30_000 });
    await expect(page.locator("main [aria-busy=true]")).toHaveCount(0);

    const order = async (selector: string) =>
      page.locator(selector).evaluateAll((els) => {
        const items = els
          .map((e, dom) => ({ dom, id: e.id || (e as HTMLInputElement).name, r: e.getBoundingClientRect() }))
          .filter((i) => i.r.width > 0 && i.r.height > 0 && !els[i.dom].closest("details:not([open])")); // a field in a closed fold is not on screen
        // the visual reading order: column by column (a card's left edge), each from top to bottom
        const lefts = [...new Set(items.map((i) => Math.round(i.r.left / 40)))].sort((a, b) => a - b);
        const visual = [...items].sort(
          (a, b) => lefts.indexOf(Math.round(a.r.left / 40)) - lefts.indexOf(Math.round(b.r.left / 40)) || a.r.top - b.r.top,
        );
        return { dom: items.map((i) => i.id), visual: visual.map((i) => i.id), columns: lefts.length };
      });

    const cards = await order("form.devform-cards section.gcard");
    expect(cards.dom, "cards in document order").toEqual(["card-names", "card-mqtt", "card-network", "card-time", "card-power", "card-advanced"]);
    expect(cards.visual, `cards in visual order at ${width}`).toEqual(cards.dom);
    expect(cards.columns, `columns at ${width}`).toBe(width >= 720 ? 2 : 1);

    const fields = await order("form.devform-cards .gcard input[name]:not([type=hidden]), form.devform-cards .gcard select[name]");
    expect(fields.visual, `fields in visual order at ${width}`).toEqual(fields.dom);
  });
}
