import type { Page } from "@playwright/test";
import { test, expect } from "../support/fixtures";
import { App, Devenv, startApp, startDevenv, writeTasmoAdminDir } from "../support/stack";

// M2-2: settings editor and policy view against the simulator fleet.
// Limits: the simulator replays captured replies and does not keep written
// settings, and the e2e image has no decode-config, so the drift view is fed
// by the live check, not by a backup.
let app: App;
let env: Devenv;
test.beforeAll(async () => {
  env = await startDevenv();
  app = await startApp({
    env: {
      TASMOFLEET_AUTH_MODE: "header",
      TASMOFLEET_TRUSTED_PROXIES: "127.0.0.1/32",
      TASMOFLEET_OPERATOR_GROUPS: "ops",
      TASMOFLEET_ADMIN_GROUPS: "adm",
      TASMOFLEET_POLICY_RULES: JSON.stringify([
        { command: "SetOption0", want: "0", families: ["esp8266"], note: "save_state off" },
        { command: "SetOption0", want: "1", families: ["esp32", "esp32s3"], note: "ESP32 exception" },
        { command: "PowerOnState", want: "5", note: "never satisfied by the replayed capture" },
      ]),
    },
  });
  expect(app.cli(["import", "tasmoadmin", writeTasmoAdminDir(env.devices)])).toContain("created: lamp-1m");
});
test.afterAll(async () => {
  await app?.stop();
  await env?.stop();
});

const operator = { "X-authentik-username": "olivia", "X-authentik-groups": "ops" };
const admin = { "X-authentik-username": "adam", "X-authentik-groups": "adm" };

async function plugId(page: Page): Promise<string> {
  await page.goto(app.url + "/devices");
  await page.getByRole("link", { name: "plug-4m-http", exact: true }).click();
  return page.url().match(/devices\/(\d+)/)![1];
}

test("settings form: operators are refused, admins see plain words and apply a change", { tag: "@core" }, async ({ page }) => {
  await page.setExtraHTTPHeaders(operator);
  const id = await plugId(page);
  expect((await page.goto(`${app.url}/devices/${id}/settings`))?.status()).toBe(403);

  await page.setExtraHTTPHeaders(admin);
  await page.goto(`${app.url}/devices/${id}/settings`);
  const save = page.getByRole("button", { name: "Save to device" });
  await expect(page.locator("input[name=TelePeriod]")).toBeVisible({ timeout: 30_000 });
  // #1120: the options are in a closed fold, named in plain words with the option as secondary text
  const fold = page.locator("#fold-advanced");
  await expect(fold).not.toHaveAttribute("open", "");
  await fold.locator("summary").click();
  await expect(fold.getByText("Remember relay state")).toBeVisible();
  await expect(fold.locator(".lbl-term").first()).toContainText(/^SetOption\d+$/);
  await expect(page.locator("input[name=MqttPassword]")).toHaveValue("");

  await expect(save).toBeDisabled();
  await page.locator("input[name=TelePeriod]").fill("60");
  await expect(page.locator("input[name=confirm], input[name=save]")).toHaveCount(0); // no flash choices: one save, always
  await expect(page.getByText("Saved to the device when you press Save.")).toBeVisible();
  await expect(page.locator("[data-changed-count]")).toHaveText("1 setting changed");
  await expect(save).toBeEnabled();
  await save.click();
  await expect(page.getByRole("heading", { name: "Result" })).toBeVisible();
  await expect(page.getByRole("row").filter({ hasText: "TelePeriod 60" })).toContainText(/succeeded/i);
  // #947: the value is read back from the device after the write
  await expect(page.getByRole("row").filter({ hasText: "TelePeriod 60" })).toContainText("Verified");

  await page.goto(app.url + "/audit");
  await expect(page.locator("table.audittable").getByText("Device setting").first()).toBeVisible();
});

// QA v0.9.0: Apply without a change came back as a red error next to "5 settings changed" and a form that looked wiped.
// It is a neutral notice, and the form matches the device again. With the buttons off until a field changes (#1120) a
// person cannot send an unchanged form any more, but one without JavaScript (the buttons stay enabled) still can, and
// the server must still answer it.
test("settings form without JavaScript: Apply without a change is a neutral notice", async ({ browser }) => {
  const ctx = await browser.newContext({ javaScriptEnabled: false, extraHTTPHeaders: admin });
  const page = await ctx.newPage();
  const id = await plugId(page);
  await page.goto(`${app.url}/devices/${id}/settings/form`);
  const save = page.getByRole("button", { name: "Save to device" });
  await expect(save).toBeEnabled(); // no script: nothing disables it
  await save.click();
  await expect(page.locator(".banner[role=status]")).toContainText("Nothing changed.");
  await expect(page.locator(".banner[role=alert]")).toHaveCount(0);
  await expect(page.locator("input[name=TelePeriod]")).not.toHaveValue("");
  await ctx.close();
});

// Why (#1120, A2-023): Reset and Save have nothing to do while the form matches the device, including right after the
// form arrived by htmx (the first visit and every refresh), and a value typed back to the original is no change.
test("settings form: Reset and Save stay disabled until a field differs from the device", async ({ page }) => {
  await page.setExtraHTTPHeaders(admin);
  const id = await plugId(page);
  await page.goto(`${app.url}/devices/${id}/settings`);
  const tele = page.locator("input[name=TelePeriod]");
  await expect(tele).toBeVisible({ timeout: 30_000 });
  const save = page.getByRole("button", { name: "Save to device" });
  const reset = page.getByRole("button", { name: "Reset", exact: true });
  await expect(save).toBeDisabled();
  await expect(reset).toBeDisabled();
  await expect(page.locator("[data-changed-count]")).toHaveText("No changes");
  const orig = await tele.inputValue();
  await tele.fill(orig + "1");
  await expect(save).toBeEnabled();
  await expect(reset).toBeEnabled();
  await tele.fill(orig);
  await expect(save).toBeDisabled();
  await expect(reset).toBeDisabled();
  await expect(page.locator("[data-changed-count]")).toHaveText("No changes");
});

// Why (#1120): the MQTT password has no orig partner (it is never rendered back), so a script that only compared fields
// with their partners would keep Save dead after the one change that needs it. Only emptiness is read, and nothing of it
// reaches an attribute or the count text.
test("settings form: typing only the MQTT password enables Save", async ({ page }) => {
  await page.setExtraHTTPHeaders(admin);
  const id = await plugId(page);
  await page.goto(`${app.url}/devices/${id}/settings`);
  const pw = page.locator("input[name=MqttPassword]");
  await expect(pw).toBeVisible({ timeout: 30_000 });
  const save = page.getByRole("button", { name: "Save to device" });
  await expect(save).toBeDisabled();
  await pw.fill("distinct-fake-pw-4711");
  await expect(save).toBeEnabled();
  await expect(page.locator("[data-changed-count]")).toHaveText("1 setting changed");
  expect(await page.locator("form[data-track-changes]").evaluate((f) => f.outerHTML.includes("distinct-fake-pw-4711"))).toBe(false);
  await pw.fill("");
  await expect(save).toBeDisabled();
});

// Why (#1120): after a refused save the page is drawn with what was typed, and the browser's own Reset would restore
// exactly that. Reset must bring back what the device reported, and then there is nothing left to save.
test("settings form: Reset after a refused save shows the device's value again", async ({ page }) => {
  await page.setExtraHTTPHeaders(admin);
  const id = await plugId(page);
  await page.goto(`${app.url}/devices/${id}/settings`);
  const tele = page.locator("input[name=TelePeriod]");
  await expect(tele).toBeVisible({ timeout: 30_000 });
  const orig = await tele.inputValue();
  await tele.fill("5"); // below 10: the server refuses it
  await page.getByRole("button", { name: "Save to device" }).click();
  await expect(page.locator(".ufield-err")).toBeVisible();
  await expect(tele).toHaveValue("5");
  await expect(page.getByRole("button", { name: "Save to device" })).toBeEnabled();
  await page.getByRole("button", { name: "Reset", exact: true }).click();
  await expect(tele).toHaveValue(orig);
  await expect(page.getByRole("button", { name: "Save to device" })).toBeDisabled();
});

// Why (#1120): one rule decides "changed", and the refresh guard reads it. A value typed and then typed back must let
// the refresh in (the half where a value still differs is last-known-values.spec.ts). A fold the person opened must
// survive the swap: the refresh replaces the whole form, and a section that snaps shut under the reader's hands is a
// defect the fold introduced. The assertions run only after the swap, not on the page that is being replaced.
test("settings form: the refresh follows the same rule as the bar, and keeps an opened fold open", async ({ page }) => {
  await page.setExtraHTTPHeaders(admin);
  const id = await plugId(page);
  await page.goto(`${app.url}/devices/${id}/settings`);
  const tele = page.locator("input[name=TelePeriod]");
  await expect(tele).toBeVisible({ timeout: 30_000 }); // the first visit has only the loading state
  const orig = await tele.inputValue();

  let release!: () => void;
  const gate = new Promise<void>((r) => (release = r));
  await page.route("**/settings/form", async (route) => {
    await gate; // a slow device
    await route.continue();
  });
  await page.goto(`${app.url}/devices/${id}/settings`);
  const age = page.locator("p.agebar");
  await expect(age).toHaveAttribute("aria-busy", "true");
  await expect(page.getByRole("button", { name: "Save to device" })).toBeDisabled(); // remembered values, drawn with the page
  await tele.fill(orig + "1");
  await tele.fill(orig); // typed back: no change
  await page.locator("#fold-advanced summary").click();
  release();
  // The line before the swap already reads "Read just now. Refreshing from the device...": wait for the swap itself.
  await expect(age).not.toContainText("Refreshing");
  await expect(page.locator("main [aria-busy=true]")).toHaveCount(0);
  await expect(age).toContainText("Read just now");
  await expect(age).not.toContainText("unsaved");
  await expect(page.locator("#fold-advanced")).toHaveAttribute("open", ""); // retries until afterSettle has run
  await expect(page.getByRole("button", { name: "Save to device" })).toBeDisabled();
});

// Why (#1120): the memory of the opened folds belongs to the swap of the settings form. A live swap of another element
// (status bar, header) between that swap's beforeSwap and its afterSettle must not empty it, or the fold the person
// opened snaps shut. The events are dispatched by hand: the window is a few milliseconds wide in real use.
test("settings form: a swap of another element does not make the refresh forget an opened fold", async ({ page }) => {
  await page.setExtraHTTPHeaders(admin);
  const id = await plugId(page);
  await page.goto(`${app.url}/devices/${id}/settings`);
  await expect(page.locator("input[name=TelePeriod]")).toBeVisible({ timeout: 30_000 });
  // The page draws the remembered values first and refreshes the form by itself; the events below must not race
  // that refresh (nightly 46781428411: it landed between the synthetic beforeSwap and afterSettle and reset the memory).
  await expect(page.locator("main [aria-busy=true]")).toHaveCount(0);
  await page.locator("#fold-advanced summary").click();
  await expect(page.locator("#fold-advanced")).toHaveAttribute("open", "");
  await page.evaluate(() => {
    const fire = (type: string, target: Element) => document.body.dispatchEvent(new CustomEvent(type, { bubbles: true, detail: { target } }));
    const view = document.querySelector("#settings-view")!;
    fire("htmx:beforeSwap", view); // the refresh of the form begins
    document.querySelector("#fold-advanced")!.removeAttribute("open"); // the new form arrives with the fold closed
    fire("htmx:beforeSwap", document.querySelector("h1")!); // something else is swapped meanwhile
    view.dispatchEvent(new CustomEvent("htmx:afterSettle", { bubbles: true }));
  });
  await expect(page.locator("#fold-advanced")).toHaveAttribute("open", "");
});

test("policy view: the live check finds drift per rule, the ESP32 exception is applied", async ({ page }) => {
  await page.setExtraHTTPHeaders(operator);
  await page.goto(app.url + "/policy");
  await expect(page.getByRole("heading", { name: "Policy", level: 1 })).toBeVisible();
  await expect(page.getByText("SetOption0 = 0")).toBeVisible();

  await page.getByRole("button", { name: "Run now" }).click();
  await expect(page.locator("#live-tile")).toContainText(/ago|just now/, { timeout: 60_000 });
  // per rule: PowerOnState 5 is never satisfied by the replay, so the overview counts a deviation on its row,
  // and the ESP8266 rule (the replayed OFF satisfies it) counts none
  const rows = page.locator("section#rules tbody tr");
  await expect(rows.nth(2)).toContainText("deviate");
  await expect(rows.nth(0)).not.toContainText("deviate");
  const esp8266 = (await rows.nth(0).locator("td.p1 a").getAttribute("href"))!;
  // The ESP8266 rule's page lists the device with the live value (PowerOnState rules read the
  // side-effect-free Status; the replayed capture says OFF), and the replayed OFF satisfies the
  // rule: the device is not among those that deviate.
  await page.goto(app.url + esp8266);
  await expect(page.locator("#rule-devices tr").filter({ hasText: "plug-4m-http" })).toContainText("live ·");
  await page.goto(app.url + esp8266 + "?show=deviate");
  await expect(page.locator("#rule-devices tr").filter({ hasText: "plug-4m-http" })).toHaveCount(0);
});

// Why (N9 + N2): a device deleted with "keep the backups" leaves backups no device page lists.
// Devices -> Backups counts them in its totals and lists them with Download, Keep and Delete;
// deleting one comes back to that page (it used to lead to /devices/0/backups). The delete form
// is posted directly (the delete page is another package's).
test("devices backups: totals, and a deleted device's kept backup is listed and can be deleted", async ({ page }) => {
  await page.setExtraHTTPHeaders(admin);
  await page.goto(app.url + "/devices");
  await page.getByRole("link", { name: "lamp-1m", exact: true }).click();
  const id = page.url().match(/devices\/(\d+)/)![1];
  const csrf = await page.locator("input[name=csrf]").first().inputValue();
  const took = await page.request.post(`${app.url}/devices/${id}/backup`, { headers: admin, form: { csrf }, maxRedirects: 0 });
  expect(took.status(), "backup taken").toBe(303);

  await page.goto(app.url + "/devices/backups?filter=all"); // a device that was just backed up is not on the Needs attention list
  const totals = page.locator("#card-storage .bk-totals"); // one line since #1127: "N backups · size"
  await expect(totals).toHaveText(/^\s*[1-9]\d* backups? · /);
  await expect(page.locator(".bk-table").getByRole("row", { name: /lamp-1m/ })).toBeVisible();
  // The card is always there since the 0.22 Backups tab; with nothing kept it says so and lists nothing.
  await expect(page.getByRole("heading", { name: "Backups of deleted devices" })).toHaveCount(1);
  await expect(page.getByText("No backups of deleted devices.")).toBeVisible();
  await expect(page.locator("#card-orphans .bk-row")).toHaveCount(0);

  const del = await page.request.post(`${app.url}/devices/${id}/delete`, { headers: admin, form: { csrf, backups: "keep" }, maxRedirects: 0 });
  expect(del.status(), "device deleted, backups kept").toBe(303);

  await page.goto(app.url + "/devices/backups?filter=all");
  await expect(totals, "the kept backup still counts").toHaveText(/^\s*[1-9]\d* backups? · /);
  await expect(page.getByText("No backups of deleted devices.")).toHaveCount(0);
  await page.locator("#card-orphans details.fold > summary").click(); // the list is folded (#684)
  await expect(page.locator("#card-orphans .sys-subhead", { hasText: "lamp-1m" })).toHaveCount(1); // the rows sit under the deleted device's name (#622)
  const orphan = page.locator("#card-orphans .bk-row");
  await expect(orphan).toHaveCount(1);
  await expect(orphan.getByRole("link", { name: "Download" })).toBeVisible();
  await expect(page.locator(".bk-table").getByRole("row", { name: /lamp-1m/ })).toHaveCount(0);

  await orphan.getByRole("link", { name: "Delete" }).click();
  const dlg = page.locator("dialog#dlg-bkdel");
  await expect(dlg).toBeVisible();
  await dlg.getByRole("button", { name: "Delete backup" }).click();
  await expect(page).toHaveURL(/\/devices\/backups\?ok=deleted/);
  await expect(page.getByText("Backup deleted.")).toBeVisible();
  await expect(page.locator("#card-orphans .bk-row")).toHaveCount(0);
});
