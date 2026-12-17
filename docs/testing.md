# Testing strategy

## Fast checks

Run `make test` for release helpers, focused chart tests, ownership parity, and
retained Go/UI unit/discovery checks. `make preflight BUNDLE_REF=<full-sha>`
adds exact candidate resolution, deployment-pin audit, publication dry-runs,
and offline Argo lint when installed.

## Release smoke

`release-smoke.yaml` resolves one bundle commit and one test-control commit,
verifies stable component releases and OCI digests, then submits non-HA Argo
smoke. The workflow converges the persistent environment, seeds it, verifies
the agent, and runs one Ginkgo and one Playwright critical path. Native
candidate, JUnit, and Playwright artifacts remain in Argo/S3.

The release publisher in `inari-release-bundle` has no runtime dependency on
this repository.

## Targeted diagnostics

`targeted.yaml` runs exactly one Ginkgo, Playwright, or k6 selection against the
existing environment without convergence, seeding, or unrelated suites. Empty
Ginkgo selections fail. `debug-component.yaml` additionally accepts one exact
component override; agent overrides require a matching chart tag@digest. Debug
and base restoration share one Argo submission and never grant release credit.

No nightly/weekly product schedules, kind clusters, HA/disruption suites,
quarantine lifecycle, visual baselines, chaos, suspended reset, or duplicate
diagnostics pipeline are maintained here. Deferred component assets remain
opt-in in their owning repositories or recoverable from history.
