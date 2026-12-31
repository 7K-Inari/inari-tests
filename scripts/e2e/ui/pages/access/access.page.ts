// Access console landing page object: tab strip (Members / IAM / Identity)
// for pure membership and resource-oriented IAM. No assertions.

import type { Locator, Page } from "@playwright/test";

import { AppShellPage } from "../app-shell.page";

export class AccessPage {
  readonly shell: AppShellPage;

  constructor(readonly page: Page) {
    this.shell = new AppShellPage(page);
  }

  /** Open the Access section via the sidebar. */
  async goto(): Promise<void> {
    await this.shell.nav("Access");
  }

  /** Switch to a tab by its visible label. */
  tab(label: string): Locator {
    return this.page.getByRole("link", { name: label, exact: true }).first();
  }

  async selectTab(label: string): Promise<void> {
    await this.tab(label).click();
  }
}
