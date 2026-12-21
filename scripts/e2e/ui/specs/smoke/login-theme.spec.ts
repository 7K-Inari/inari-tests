import AxeBuilder from "@axe-core/playwright";
import type { Page } from "@playwright/test";

import { expect, test } from "../../fixtures/failure-dump";
import { PERSONAS } from "../../fixtures/auth";
import { UI_BASE } from "../../helpers/env";
import { LoginPage } from "../../pages/login.page";

// This spec must reach Keycloak even when the shared project normally injects
// dev-admin storage state. Dark mode makes the visual assertions deterministic;
// a separate system-light check belongs to the theme's DS token contract.
test.use({
  colorScheme: "dark",
  storageState: { cookies: [], origins: [] },
});

test.setTimeout(120_000);

async function expectAccessible(page: Page): Promise<void> {
  const { violations } = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"])
    .analyze();
  const blockers = violations
    .filter((violation) => violation.impact === "serious" || violation.impact === "critical")
    .map((violation) => ({
      id: violation.id,
      impact: violation.impact,
      targets: violation.nodes.map((node) => node.target),
    }));
  expect(blockers).toEqual([]);
}

test("Inari theme preserves the Keycloak login flow @p0 @smoke", async ({ page }, testInfo) => {
  const login = new LoginPage(page);
  await page.setViewportSize({ width: 1440, height: 900 });
  await login.gotoViaApp();

  await expect(login.usernameInput).toBeVisible();
  await expect(login.submitButton).toBeVisible();
  await expect(page.locator("html")).toHaveClass(/project-inari/);
  await expect(page.locator("#kc-header-wrapper")).toContainText(/inari/i);

  const stylesheet = page.locator('link[href*="/login/inari/css/inari.css"]');
  await expect(stylesheet).toHaveCount(1);
  const stylesheetPath = await stylesheet.getAttribute("href");
  if (!stylesheetPath) throw new Error("Inari stylesheet link has no href");
  const stylesheetURL = new URL(stylesheetPath, page.url());
  const response = await page.request.get(stylesheetURL.toString());
  expect(response.ok()).toBe(true);
  expect(await response.text()).toContain("--brand-primary");

  const presentation = await page.evaluate(() => ({
    bodyBackground: getComputedStyle(document.body).backgroundColor,
    buttonBackground: getComputedStyle(document.querySelector("#kc-login")!).backgroundColor,
    fontFamily: getComputedStyle(document.body).fontFamily,
  }));
  expect(presentation.bodyBackground).toBe("rgb(0, 0, 0)");
  expect(presentation.buttonBackground).toBe("rgb(238, 86, 13)");
  expect(presentation.fontFamily).toContain("Geist");

  await login.usernameInput.focus();
  await expect(login.usernameInput).toBeFocused();
  const focusBorder = await login.usernameInput.evaluate((input) => {
    const control = input.closest(".pf-v5-c-form-control");
    if (!control) throw new Error("username input is missing its form-control wrapper");
    return getComputedStyle(control, "::after").borderBottomColor;
  });
  expect(focusBorder).toBe("rgb(238, 86, 13)");
  await expectAccessible(page);
  testInfo.attach("login-desktop-1440", {
    body: await page.screenshot({ fullPage: true }),
    contentType: "image/png",
  });

  await page.setViewportSize({ width: 390, height: 844 });
  await expect
    .poll(() => page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth))
    .toBe(true);
  testInfo.attach("login-mobile-390", {
    body: await page.screenshot({ fullPage: true }),
    contentType: "image/png",
  });

  const persona = PERSONAS.devAdmin;
  await login.usernameInput.fill(persona.username);
  await login.submitButton.click();
  await expect(login.passwordInput).toBeVisible();
  await expectAccessible(page);

  await login.passwordInput.fill(persona.password);
  await login.submitButton.click();
  await page.waitForURL((url) => url.origin === new URL(UI_BASE).origin, { timeout: 45_000 });
});
