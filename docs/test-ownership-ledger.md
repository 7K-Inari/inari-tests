# Test ownership ledger

The file-level migration uses this ledger before copying or deleting assets. Deferred code remains recoverable from the bundle's Git history; it is not kept as an inactive central archive.

| Current bundle path | Destination | Disposition |
|---|---|---|
| `charts/*/tests/` | `inari-tests/chart-tests/` | Move focused security/auth/database/routing/deployment assertions; consolidate repetitive default/permutation checks. Coordinate with console PR #244. |
| `scripts/tests/chart-sync-bump_test.sh` | `inari-tests/release-tests/` | Retain for strict stable pin updates. |
| `scripts/tests/resolve-edge-version_test.sh` | `inari-tests/release-tests/` | Retain while bundle edge remains supported. |
| `scripts/tests/release-push-error-propagation_test.sh` | Replaced by `inari-tests/release-tests/publish-chart_test.sh` | Replaced by behavior tests for dry-run, collision, idempotency, uncertain registry responses, and push errors. |
| `scripts/tests/rc-candidate*` and `e2e-rc-policy_test.sh` | None | Cut with the custom lock/receipt/normalized-package system; do not preserve source-shape greps. |
| `scripts/e2e/stack/` | `inari-tests/e2e/stack/` | Keep one Go/Ginkgo module for unique cross-component assertions and native label/focus filtering. Remove kind provisioning and priority/quarantine taxonomy. |
| `scripts/e2e/api/api_schema_e2e_test.go` | `inari-server/e2e/` | Move as an opt-in live test using existing server Go dependencies and attach-only URLs. |
| `scripts/e2e/fuzz/` | `inari-server/e2e/fuzz/` | Move because it found real server defects; defer scheduled activation. |
| `scripts/e2e/load/` | `inari-server/test/load/` | Move the API/auth scenarios as manual, attach-only k6 assets; cut the weekly k6-operator control plane. |
| `scripts/e2e/kubectl/kubectl-access.sh` | `inari-server/scripts/e2e/` | Move the control-plane-only Docker scenario; no kind setup. |
| `scripts/e2e/kubectl/kubectl-tunnel.sh` | `inari-tests/manual/` | Keep centralized and deferred because it spans server, kubeproxy, and agent. |
| `scripts/e2e/template-fixture/` | `inari-server/scripts/e2e/template-fixture/` | Move only if the HA scaffold probe is reactivated; source and contract tests are server-owned. |
| `scripts/e2e/ui/specs/smoke/` | `inari-tests/e2e/ui/` | Keep one released-console/API composition path. |
| `scripts/e2e/ui/specs/rbac/`, `settings/`, `tenants/` and associated pages/fixtures | `inari-ui/tests/e2e/` | Move only unique functional coverage after de-duplicating Vitest, mocked Playwright, and server tests. |
| `scripts/e2e/ui/specs/visual/`, `a11y/`, snapshots | `inari-ui/tests/ui/` for unique gaps; otherwise cut | Do not duplicate the existing mocked visual/accessibility suite. Update that suite to WCAG 2.2 A/AA. |
| `scripts/e2e/chainsaw/` and PostSync hooks | Replace with focused stack/bootstrap assertions | Cut the third assertion framework and remove day-0's Chainsaw dependency. |
| `scripts/e2e/chaos/` | None in the active target | Defer platform-wide resilience work until an SLO and operating budget exist. |
| `scripts/e2e/reset/` and nightly reset workflows | Simple manual DR only | Keep fresh-kind restore verification; do not migrate the suspended persistent-reset platform. |
| `scripts/e2e/*diagnostics*` and helper self-tests | Argo/S3 native evidence only | Cut the duplicate GitHub collect/copy/sanitize/upload pipeline and raw-log handling. |
| `gitops/e2e/` | `inari-tests/gitops/` | Move the persistent environment, trimmed RBAC/semaphore/artifact support, and only necessary cleanup jobs. |
| `.github/workflows/*e2e*` and `ci.yaml` test jobs | `inari-tests/.github/workflows/` | Replace with fast validation, release smoke, and explicit targeted dispatch; no nightly/weekly product suites. |

## Safety rule

No item may move together with its old cluster provisioning machinery. Live suites attach to the existing persistent environment, except the explicitly converging migration upgrade and diagnostic override paths.
