// @iam — resource-oriented Access console golden path and responsive/a11y smoke.
import { AxeBuilder } from "@axe-core/playwright";
import { expect, test } from "../../fixtures/failure-dump";

import { RUN_ID, TENANT_NAME } from "../../helpers/env";
import { adminToken, liveOrganization, memberSubject } from "../../helpers/live-api";
import { AccessPage } from "../../pages/access/access.page";
import { IAMTabPage } from "../../pages/access/iam.page";
import { AppShellPage } from "../../pages/app-shell.page";

async function openIAM(page: import("@playwright/test").Page): Promise<IAMTabPage> {
  const shell = new AppShellPage(page);
  await page.goto("/", { waitUntil: "domcontentloaded" });
  await shell.waitForBoot();
  await shell.openTenant(TENANT_NAME);
  const access = new AccessPage(page);
  await access.goto();
  await access.selectTab(IAMTabPage.LABEL);
  const iam = new IAMTabPage(page);
  await expect(iam.marker()).toBeVisible();
  return iam;
}

test("IAM plan apply and simulation work through the console @smoke @iam", async ({ page }) => {
  const token = await adminToken();
  const organization = await liveOrganization(token);
  const member = await memberSubject();
  const organizationToken = organization.id.replace(/^org:/, "");
  const organizationIRN = `irn:inari:tenancy:${organizationToken}:organization/${organizationToken}`;
  const suffix = RUN_ID.slice(0, 8);
  const policyName = `ui-${suffix}-policy`;
  const roleName = `ui-${suffix}-role`;
  const bindingName = `ui-${suffix}-binding`;
  const bundle = {
    bundle: {
      policies: [{
        orgId: organization.id,
        name: policyName,
        displayName: policyName,
        statements: [{ sid: "AllowApprovalAdmin", effect: "Allow", actions: ["approvals.policies.manage"], resources: [organizationIRN] }],
      }],
      roles: [{ orgId: organization.id, name: roleName, displayName: roleName, policyRefs: [policyName] }],
      roleBindings: [{ orgId: organization.id, name: bindingName, displayName: bindingName, roleRef: roleName, subjects: [{ kind: "User", name: member }] }],
      resourcePolicies: [],
    },
  };

  const iam = await openIAM(page);
  await iam.setBundle(JSON.stringify(bundle, null, 2));
  await iam.setIdempotencyKey(`ui-${RUN_ID}`);
  await iam.reviewPlanButton().click();
  await expect(iam.planHash()).toBeVisible();
  await expect(iam.applyPlanButton()).toBeEnabled();
  await iam.applyPlanButton().click();
  await expect(iam.applyOutcome()).toBeVisible();

  await iam.setSimulation(member, "approvals.policies.manage", organizationIRN);
  await iam.simulateAccessButton().click();
  await expect(iam.simulationResult()).toContainText("Simulation allowed: true");
  await expect(iam.reconciliationState()).toBeVisible();
});

test("IAM access is responsive and has no unexpected WCAG violations @smoke @iam", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const iam = await openIAM(page);
  await expect(iam.reviewPlanButton()).toBeVisible();
  await expect(iam.inspectAccessButton()).toBeVisible();
  const result = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"]).analyze();
  expect(result.violations.map((violation) => ({ id: violation.id, impact: violation.impact, nodes: violation.nodes.map((node) => node.target) }))).toEqual([]);
});
