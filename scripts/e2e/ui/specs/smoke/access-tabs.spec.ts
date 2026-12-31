// @p0 @smoke — real console boot, tenant switch and the three resource-oriented
// Access tabs (pure Members, IAM documents, Identity).
import { expect, test } from "../../fixtures/failure-dump";

import { TENANT_NAME } from "../../helpers/env";
import { AccessPage } from "../../pages/access/access.page";
import { IAMTabPage } from "../../pages/access/iam.page";
import { AppShellPage } from "../../pages/app-shell.page";

test("access tabs render their markers @p0 @smoke", async ({ page }) => {
  const shell = new AppShellPage(page);
  await page.goto("/", { waitUntil: "domcontentloaded" });
  await shell.waitForBoot();
  await shell.openTenant(TENANT_NAME);

  const access = new AccessPage(page);
  await access.goto();

  await test.step("Members: pure organization and team membership", async () => {
    await access.selectTab("Members");
    await expect(page.getByText("Pure team membership", { exact: false })).toBeVisible();
  });
  await test.step("IAM: resource-oriented documents and plan/apply", async () => {
    await access.selectTab(IAMTabPage.LABEL);
    await expect(new IAMTabPage(page).marker()).toBeVisible();
  });
  await test.step("Identity: OIDC administration", async () => {
    await access.selectTab("Identity");
    await expect(page.getByText("Manage OIDC clients", { exact: false })).toBeVisible();
  });
});
