import type { Locator, Page } from "@playwright/test";

export class IAMTabPage {
  static readonly LABEL = "IAM";
  static readonly MARKER = "Plan and apply";

  constructor(readonly page: Page) {}

  marker(): Locator {
    return this.page.getByRole("heading", { name: IAMTabPage.MARKER, exact: true });
  }

  reviewPlanButton(): Locator {
    return this.page.getByRole("button", { name: "Review plan", exact: true });
  }

  applyPlanButton(): Locator {
    return this.page.getByRole("button", { name: "Apply plan", exact: true });
  }

  inspectAccessButton(): Locator {
    return this.page.getByRole("button", { name: "Inspect access", exact: true });
  }

  simulateAccessButton(): Locator {
    return this.page.getByRole("button", { name: "Simulate access", exact: true });
  }

  async setBundle(yaml: string): Promise<void> {
    await this.page.locator("#iam-bundle").fill(yaml);
  }

  async setIdempotencyKey(value: string): Promise<void> {
    await this.page.locator("#iam-idempotency").fill(value);
  }

  async setSimulation(subject: string, action: string, resourceIRN: string): Promise<void> {
    await this.page.locator("#iam-subject").fill(subject);
    await this.page.locator("#iam-action").fill(action);
    await this.page.locator("#iam-resource").fill(resourceIRN);
  }

  planHash(): Locator {
    return this.page.getByText("Plan hash:", { exact: false });
  }

  applyOutcome(): Locator {
    return this.page.getByText(/Revision \d+/).first();
  }

  simulationResult(): Locator {
    return this.page.getByText(/Simulation allowed:/).first();
  }

  reconciliationState(): Locator {
    return this.page.getByText("State:", { exact: false }).first();
  }
}
