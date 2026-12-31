# Persistent non-HA e2e environment

`7k-app-of-apps` owns the two pointer Applications:

- `apps/7kgroup/inari-e2e-env.yaml` → `inari-tests/gitops/e2e/env`
- `apps/7kgroup/inari-e2e-workflows.yaml` → `inari-tests/gitops/e2e/argo-workflows`

Both follow `inari-tests/main`. Child workloads run in `inari-e2e`; Argo
Application definitions are created in the `argocd` namespace. The environment
uses one PostgreSQL instance, the known-good three-node NATS/R=3 cluster
(required by the persisted stream), one server replica, and no kubeproxy.

## Prerequisites

1. Vault `inari-e2e/database` and `inari-e2e/personas` with the existing ESO
   mappings and the `inari-e2e-server` Kubernetes-auth role bound to the
   `inari-server` ServiceAccount in `inari-e2e`.
2. The existing `argo-workflows-s3-credentials` secret for the Garage artifact
   bucket. Evidence keys use `e2e/<workflow-uid>/`.
3. The existing Harbor `ghcr-proxy` cache with pull-blocking off. OCI references
   always use an explicit tag and digest.
4. `e2e-submitter` permissions for workflow submission/status/stop and the
   `ARGO_TOKEN` secret in the caller repository. Never copy the release-please
   private key into this repository.

ArgoCD self-heals the environment from these manifests. Do not create
production deployment state, tags, releases, or OCI artifacts for a test.

## Release and debug execution

`workflowtemplate-e2e-stack.yaml` supports only `release` and `smoke` modes. It
resolves one immutable candidate, verifies signatures, converges server/console
and the agent, seeds fresh `e2e-<workflow-uid>` and `e2e-<workflow-uid>-b`
organizations without resetting retained data, and runs one Ginkgo and one
Playwright smoke. Native RBAC smoke uses proposed/confirmed/deactivated
ClusterAccessGrants, never legacy role mappings. `e2e-env-lock` serializes the
entire workflow, including debug recovery.

A debug submission also carries an immutable base candidate. Its on-exit DAG
validates and redeploys that base without another suite. Candidate JSON,
`manifest.txt`, run-outcome JUnit, Ginkgo JUnit, and Playwright reports are the
only retained evidence. There is no second diagnostics/sanitization pipeline.

`workflowtemplates-targeted.yaml` provides isolated Ginkgo, Playwright, and k6
runners. They attach to the existing environment and never converge or seed it.
Ginkgo zero-spec selections fail. The janitor retains its existing API-level
cleanup role; suspended reset, nightly, weekly, chaos, and Chainsaw resources
have been removed.
