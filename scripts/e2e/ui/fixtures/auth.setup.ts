// Setup project: authenticate only the dev-admin identity used by the central
// composition smoke. No unrelated role-persona setup is performed.
import { test as setup } from "@playwright/test";

import { loginAsPersona, PERSONAS } from "./auth";

setup("authenticate dev-admin", async ({ page }) => {
  await loginAsPersona(page, PERSONAS.devAdmin);
});
