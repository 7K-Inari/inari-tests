# Central console/API composition smoke

This directory intentionally contains one Playwright path: `specs/smoke/access-tabs.spec.ts`.
It verifies the released console boots, opens the seeded tenant, and renders all
four Access tabs against the real console/API/OIDC stack. Component-owned RBAC,
settings, tenant, accessibility, and visual suites live in `inari-ui`; this
repository does not keep a second copy.

## Execution

Argo runs this path for release and debug smoke with one worker and failure-only
trace/video. The seed step must have published `e2e-handoff`; the test only
attaches and never creates or converges an environment.

For an explicit targeted run, dispatch `targeted.yaml` with `suite=playwright`.
The runner checks out `inari-ui` for component-owned targeted assertions. For
this central composition path, the Argo `e2e-stack` workflow is the canonical
entry point.

## Local discovery and helper checks

```sh
cd scripts/e2e/ui
npm ci --include=dev --ignore-scripts --no-audit --no-fund
npm run lint
npm run test:helpers
npx playwright test --config playwright.config.ci.ts --list
```

A live local run uses the persistent environment's existing contract variables:
`E2E_BASE_DOMAIN`, `E2E_KC_URL`, `E2E_SEEDED=true`, `E2E_TENANT_SLUG`, and
`E2E_USER`/`E2E_PASSWORD`. Do not start a kind cluster or seed another one.
