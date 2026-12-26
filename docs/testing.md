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

## Resource-oriented IAM acceptance contract

The reusable IAM permission/publication contract lives in
`scripts/e2e/stack/suite/testdata/iam/acceptance_matrix.json`, with its Draft
2020-12 schema in `acceptance_matrix.schema.json` and reviewer execution
checklist in `checklist.md`. It records the reviewed W1 action/resource catalog,
default Policies/Roles/RoleBindings, the read-only legacy-to-canonical PEP
inventory, layered identity/publication/Kubernetes/safety decisions, provenance,
and intended evidence owners.

The matrix currently reports `registry_confirmation_pending` for audit and other
current surfaces whose canonical mapping is not established by the reviewed
catalog and subsequent parent adjudications. These are explicit coordination
gaps, not invented action names or completed coverage. The parent coordinator
and model child own the remaining `REGISTRY-VERIFICATION` contract. The future
W2 clean-schema/default-library child owns all `DEFAULT-*` mapping proposals:
`DEFAULT-POLICY-PACKS`, `DEFAULT-TENANT-ZONES`, `DEFAULT-AUDIT`,
`DEFAULT-TENANCY-ADMIN`, `DEFAULT-NOTIFICATIONS`, `DEFAULT-SECRET-STORES`,
`DEFAULT-CLUSTER-FEATURE-FLAGS`, and `DEFAULT-ADDONS`. Each requires parent
acceptance before its pending default-persona outcomes can become allow/deny
expectations. Every parent-plan acceptance bullet `P16-01` through `P16-25` has
scenario references or a named pending W7 evidence item.

Run the offline checks from `scripts/e2e/stack`:

```sh
go test ./suite -run '^TestIAMAcceptance' -count=1
```

`make test-e2e-unit` also discovers these tests. Passing validation proves only
schema, semantic, coverage, and checklist parity. It does not execute a live
scenario, reset an environment, resolve a registry-pending mapping, or satisfy
any downstream design, load, recovery, UI, CLI, or production evidence gate.
