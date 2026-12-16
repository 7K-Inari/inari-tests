# Migration baseline — 2026-12-16

This record captures the starting point for M0 recovery work. It does not authorize a release, deployment, tag change, or OCI mutation.

## Bundle state

- Repository: `7K-Inari/inari-release-bundle`
- Main commit used for rehearsal fixtures: `2a7145911846bc8b3b13d7c097103ae6d28f90db`
- `release-please-config.json` has `prerelease: true`.
- `.release-please-manifest.json` is at `0.6.0-rc.4`, `0.3.0-rc.4`, `0.6.0-rc.4`, and `0.3.0-rc.4` for platform, server, console, and graphs respectively.
- No `rc-promotion.lock.json` exists.
- No release-please Release PR was open when checked.
- Open feature PR #244 modifies `charts/inari-console/templates/deployment.yaml`, `charts/inari-console/values.yaml`, and `charts/inari-console/tests/deployment_test.yaml`. Coordinate or rebase before console PSS and chart-test pruning.
- The bundle working tree was clean before M0 edits.

## Safety constraints

- No stable Release PR merge, RC publication, production deployment, tag deletion/movement, or real registry collision rehearsal is part of M0.
- Existing published artifacts and historical evidence remain immutable.
- `7k-app-of-apps` still needs inspection before Argo pointer changes.
- `RELEASE_PLEASE_APP_PRIVATE_KEY` must never be copied to this repository.
- Raw failure logs must not be uploaded to GitHub Actions.

## Test fixtures, not live evidence

The initial recovery tests use commit `2a71459` only as an exact-ref fixture. They do not claim a live release or E2E result. Argo state and production deployment state are intentionally unchanged.
