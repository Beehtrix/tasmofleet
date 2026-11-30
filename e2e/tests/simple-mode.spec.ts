import type { Page } from "@playwright/test";
import { test, expect } from "../support/fixtures";
import { realisticPolicyRules } from "../support/seed";
import { App, Devenv, startApp, startDevenv, writeTasmoAdminDir } from "../support/stack";

// Simple mode (#1051) on the real binary: the Mode card on Settings, General switches the whole installation at once;
// Simple hides menu entries and the Sign-in and Advanced tabs, and nothing else changes. The protections answer the
// same in both modes (the CSRF check and the account rules live outside the views, so they are checked here on the
// real stack), and the hidden pages still open by their address.
let app: App;
let env: Devenv;
const admin = { "X-authentik-username": "ada", "X-authentik-groups": "adm" };
const operator = { "X-authentik-username": "otto", "X-authentik-groups": "ops" };

test.beforeAll(async () => {
  env = await startDevenv([]);
  app = await startApp({
    env: {
      TASMOFLEET_AUTH_MODE: "header",
      TASMOFLEET_TRUSTED_PROXIES: "127.0.0.1/32",
      TASMOFLEET_OPERATOR_GROUPS: "ops",
      TASMOFLEET_ADMIN_GROUPS: "adm",
      TASMOFLEET_MQTT_URL: env.vars.TASMOFLEET_MQTT_URL,
      TASMOFLEET_POLICY_RULES: realisticPolicyRules,
    },
  });
  app.cli(["import", "tasmoadmin", writeTasmoAdminDir(env.devices)]);
});
test.afterAll(async () => {
  await app?.stop();
  await env?.stop();
});

const settingsTabs = (page: Page) => page.locator('nav.utabs[aria-label="Settings sections"] a.utab');
const subnav = (page: Page) => page.locator("nav.sn-in");

/** csrfOf reads the CSRF token a page gives the principal (the hidden field of the shell's forms). */
async function csrfOf(who: Record<string, string>): Promise<string> {
  const html = await (await fetch(app.url + "/devices", { headers: who })).text();
  const m = /name="csrf" value="([^"]+)"/.exec(html);
  expect(m, "no CSRF token on the page").not.toBeNull();
  return m![1];
}

/** guards are the answers of the protections that must not depend on the mode: the status of each refusal and page. */
async function guards(): Promise<string[]> {
  const form = (fields: Record<string, string>) => ({
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body: new URLSearchParams(fields).toString(),
    redirect: "manual" as const,
  });
  const answers: string[] = [];
  const ask = async (name: string, path: string, init: RequestInit) => {
    const r = await fetch(app.url + path, init);
    answers.push(`${name}: ${r.status} ${(await r.text()).length > 0 ? "body" : "empty"}`);
  };
  const opToken = await csrfOf(operator);
  const f1 = form({ "v.LOG_LEVEL": "debug" });
  await ask("save without CSRF token", "/settings/system?tab=general", { ...f1, headers: { ...f1.headers, ...admin } });
  const f2 = form({ "v.UI_MODE": "full" });
  await ask("switch without CSRF token", "/settings/system/mode?tab=general", { ...f2, headers: { ...f2.headers, ...admin } });
  await ask("switch unauthenticated", "/settings/system/mode?tab=general", form({ "v.UI_MODE": "full" }));
  const f3 = form({ csrf: opToken, "v.UI_MODE": "full" });
  await ask("operator switches", "/settings/system/mode?tab=general", { ...f3, headers: { ...f3.headers, ...operator } });
  const f4 = form({ csrf: opToken, name: "mallory", role: "admin", password: "fake-pass-123456", confirm: "fake-pass-123456" });
  await ask("operator creates a user", "/users", { ...f4, headers: { ...f4.headers, ...operator } });
  for (const [path, who, name] of [
    ["/policy", admin, "admin"],
    ["/audit", admin, "admin"],
    ["/audit", operator, "operator"],
    ["/settings/system/snapshots", admin, "admin"],
    ["/settings/system?tab=signin", admin, "admin"],
  ] as const) {
    const r = await fetch(app.url + path, { headers: who, redirect: "manual" });
    answers.push(`GET ${path} as ${name}: ${r.status}`);
  }
  return answers;
}

test("the Mode card switches to Simple and back; Simple only hides", async ({ browser }) => {
  const ctx = await browser.newContext({ extraHTTPHeaders: admin });
  const page = await ctx.newPage();
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));

  // Full: every entry and every tab.
  await page.goto(app.url + "/settings/system?tab=general");
  await expect(subnav(page).getByRole("link", { name: "Audit log", exact: true })).toBeVisible();
  await expect(subnav(page).getByRole("link", { name: "TasmoFleet backup", exact: true })).toBeVisible();
  await expect(settingsTabs(page)).toHaveText(["General", "Network & discovery", "MQTT", "Notifications", "Sign-in", "Advanced"]);
  const card = page.locator("#card-uimode");
  await expect(card).toContainText("Full mode");
  const full = await guards();
  expect(full).toEqual([
    "save without CSRF token: 403 body",
    "switch without CSRF token: 403 body",
    "switch unauthenticated: 403 body",
    "operator switches: 403 body",
    "operator creates a user: 403 body",
    "GET /policy as admin: 200",
    "GET /audit as admin: 200",
    "GET /audit as operator: 403",
    "GET /settings/system/snapshots as admin: 200",
    "GET /settings/system?tab=signin as admin: 200",
  ]);

  // An unsaved edit is not dropped by the switch without a word: the switch is a page change, so the leave warning asks.
  await page.locator("input[name='v.LOG_LEVEL'][value='debug']").check({ force: true });
  let asked = "";
  page.once("dialog", (d) => {
    asked = d.type();
    void d.dismiss(); // stay on the page
  });
  await card.getByRole("button", { name: "Switch to Simple mode" }).click();
  await expect.poll(() => asked).toBe("beforeunload");
  await expect(card).toContainText("Full mode");
  await expect(page.locator("input[name='v.LOG_LEVEL'][value='debug']")).toBeChecked();
  await page.goto(app.url + "/settings/system?tab=general"); // the edit is thrown away on purpose
  page.on("dialog", (d) => d.accept());

  // The switch: one click, saved at once.
  await card.getByRole("button", { name: "Switch to Simple mode" }).click();
  await expect(page.getByText("Simple mode is on.")).toBeVisible();
  await expect(card).toContainText("Simple mode");
  await expect(card.getByRole("button", { name: "Switch to Full mode" })).toBeVisible();
  await expect(settingsTabs(page)).toHaveText(["General", "Network & discovery", "MQTT", "Notifications"]);
  await expect(subnav(page).getByRole("link", { name: "Audit log", exact: true })).toHaveCount(0);
  await expect(subnav(page).getByRole("link", { name: "TasmoFleet backup", exact: true })).toHaveCount(0);
  await expect(page.locator("p.sys-also")).not.toContainText("TasmoFleet backup");
  await page.goto(app.url + "/devices");
  await expect(subnav(page).getByRole("link", { name: "Policy", exact: true })).toHaveCount(0);
  await expect(subnav(page).getByRole("link", { name: "Device backups", exact: true })).toBeVisible();

  // A hidden tab opened by its address is the current tab, and the bar switches away from it without a page load.
  await page.goto(app.url + "/settings/system?tab=signin");
  await expect(settingsTabs(page).filter({ hasText: "Sign-in" })).toHaveAttribute("aria-current", "page");
  await expect(page.locator('[data-sys-tab="signin"]')).toBeVisible();
  await settingsTabs(page).filter({ hasText: "General" }).click();
  await expect(page.locator('[data-sys-tab="general"]')).toBeVisible();
  await expect(page.locator('[data-sys-tab="signin"]')).toBeHidden();
  await expect(page).toHaveURL(/\?tab=general$/);

  expect(await guards()).toEqual(full);

  // Back to Full: everything is there again.
  await page.goto(app.url + "/settings/system?tab=general");
  await card.getByRole("button", { name: "Switch to Full mode" }).click();
  await expect(page.getByText("Full mode is on.")).toBeVisible();
  await expect(settingsTabs(page)).toHaveCount(6);
  await expect(subnav(page).getByRole("link", { name: "Audit log", exact: true })).toBeVisible();
  expect(errors).toEqual([]);
  await ctx.close();
});
