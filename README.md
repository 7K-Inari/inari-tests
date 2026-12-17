# inari-tests

Shared release validation and targeted diagnostics for Inari.

## Ownership

- `chart-tests/` — focused external Helm assertions run against a bundle overlay.
- `release-tests/` — publication, resolver, recovery, and ownership contracts.
- `scripts/e2e/stack/` — attach-only cross-component Ginkgo smoke.
- `scripts/e2e/ui/` — one console/API Playwright composition path.
- `scripts/e2e/seed/` — existing-environment persona/handoff publisher.
- `gitops/e2e/` — non-HA persistent environment and minimal Argo workflows.
- `manual/kubectl-tunnel.sh` — deferred cross-component interoperability drill.

Component-owned API/fuzz/load/kubectl/template assets live in `inari-server`;
component-owned UI functional suites live in `inari-ui`. Central Chainsaw,
kind provisioning, chaos, suspended reset, nightly/weekly schedules, visual
baselines, quarantine automation, and duplicate diagnostics have been removed.

## Checks

```sh
make test                    # all offline checks
make test-release-helpers
make test-charts
make test-e2e-unit
make test-split-parity
make preflight BUNDLE_REF=<full-40-hex-sha>
```

Release and debug candidates identify both the bundle commit and the exact
`inari-tests` commit. The same test-control SHA drives resolver checkout, Argo
execution, and result evidence.

## Runtime contract

`release-smoke.yaml` runs non-HA candidate smoke. `targeted.yaml` runs one
selected Ginkgo, Playwright, or k6 scenario without environment convergence or
implicit seed. `debug-component.yaml` accepts one exact component override;
agent overrides also require a matching chart tag@digest. Debug and base
restoration share one Argo submission and never grant release credit.

No real registry collisions, release/tag mutations, production deployments, or
raw-log uploads are part of validation. See `docs/testing.md` and
`docs/test-ownership-ledger.md` for the target model and migration ledger.
