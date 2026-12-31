# Retained cross-component validation

The central test surface is deliberately small:

| Path | Purpose | Normal trigger |
|---|---|---|
| `stack/` | Attach-only Go/Ginkgo smoke for cluster, tenant, native ClusterAccessGrant, policy, and agent health | Release and targeted smoke |
| `ui/` | One Playwright console/API composition path | Release and debug smoke |
| `seed/` | Existing-environment persona and handoff publisher | Candidate convergence only |
| `../manual/kubectl-tunnel.sh` | Deferred cross-server/kubeproxy/agent interoperability drill | Explicit manual review only |

There is no kind provisioning, HA/disruption suite, Chainsaw, chaos, suspended
reset, nightly fuzz, weekly load, visual suite, quarantine service, or duplicate
API-schema runner in this repository. Server-owned API/fuzz/load/kubectl/template
assets are in `inari-server`; component-owned UI functional suites are in
`inari-ui`.

Run the offline checks with:

```sh
make test-e2e-unit
```

The Go stack uses `7k-inari/inari-tests` as its module identity and fails at
setup when no handoff exists. It never creates or repairs an environment by
itself. Ginkgo selects `smoke`; surface labels (`cluster`, `tenants`, `rbac`,
`policy`) are available for targeted diagnostics, and zero selected specs fail.
