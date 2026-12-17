# inari-tests

Shared validation and targeted diagnostics for the Inari release bundle.

## Status

M0 recovery tooling and M1 split parity are complete. M2 removed the legacy bundle test implementation and custom RC lock/receipt/normalized-identity system. Direct stable-pin resolution and the live non-HA Argo smoke gate are green in [run 49936183927](https://github.com/7K-Inari/inari-release-bundle/actions/runs/49936183927). Release candidates, deployment decisions, and production state remain owned by `inari-release-bundle` and its maintainers; no stable/RC publication or production deployment is authorized by this status.

One coordination exception remains: `charts/inari-console/tests/deployment_test.yaml` stays in the bundle until PR #244 is coordinated. Its private-registry assertions must move here before that file is deleted; the other reviewed bundle test assets are removed.

Isolated diagnostic evidence: Ginkgo [49941265164](https://github.com/7K-Inari/inari-tests/actions/runs/49941265164), Playwright [49941960540](https://github.com/7K-Inari/inari-tests/actions/runs/49941960540), and direct k6 [49942248372](https://github.com/7K-Inari/inari-tests/actions/runs/49942248372). Each ran without env-prep, implicit seeding, convergence, unrelated suites, or release credit.

## Current recovery tools

- `scripts/release-doctor.sh`: classify release failures and print one actionable next command. It never fetches raw logs.
- `scripts/publish-chart.sh` in `inari-release-bundle`: package and publish a chart with fail-closed OCI collision checks and a read-only `--dry-run` mode.

Run the offline helper tests:

```sh
make test-release-helpers
```

Run read-only preflight against an exact bundle commit:

```sh
make preflight BUNDLE_REF=<full-40-hex-sha>
```

Preflight adds shell/Helm validation, candidate resolution, deployment-drift audit, chart packaging/collision dry-runs, and offline Argo lint when the CLI is installed. It does not push, open pull requests, submit Argo, or change the environment. Use `make preflight ... --` only through the documented Make variables; strict deployment validation is available directly with `scripts/check-deployment-pins.sh --bundle-dir <path> --strict`.

The tests use fake registries and GitHub/Argo interfaces. They never mutate releases, tags, OCI artifacts, pull requests, or the persistent environment.

## Targeted diagnostics

Dispatch `targeted.yaml` with exactly one runner and explicit revisions:

- `suite=ginkgo`: native Ginkgo label filtering from this repository;
- `suite=playwright`: console-owned Playwright tests from `inari-ui`;
- `suite=k6`: one direct k6 scenario from `inari-server`, with no TestRun/operator.

These runs attach to the existing environment and never run env-prep, seed, convergence, or unrelated suites. Dispatch `debug-component.yaml` for one exact `tag@digest` override with a full source commit and reason; the original candidate is always restored and all diagnostic evidence carries `releaseCredit: false`.

## Ownership boundary

- `inari-tests` owns cross-component validation and shared diagnostic execution.
- Component-specific tests belong to their owning service repositories.
- `inari-release-bundle` contains release content and operational release workflows only.
- No per-service kind clusters or live full-stack setup is added to normal service PR feedback.

See `docs/test-ownership-ledger.md` and `docs/migration-baseline.md` for the migration inventory and starting state.
