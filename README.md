# inari-tests

Shared validation and targeted diagnostics for the Inari release bundle.

## Status

M0 recovery tooling and M1 split parity are complete. The external validation jobs and the live non-HA Argo smoke gate are green. Release candidates, deployment decisions, and production state remain owned by `inari-release-bundle` and its maintainers; no stable/RC publication or production deployment is authorized by this status.

M1 evidence: bundle `2f6b316c867c0d380a73b858123961031c16f127`, candidate `sha256:ac3572c893e1e6e6ddf08669b8624c0755e7d0029402648d0c2eb9e8628eda74`, [run 49925509217](https://github.com/7K-Inari/inari-release-bundle/actions/runs/49925509217). M2 removes the legacy bundle-owned test implementation and simplifies the retained release path.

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

## Ownership boundary

- `inari-tests` owns cross-component validation and shared diagnostic execution.
- Component-specific tests belong to their owning service repositories.
- `inari-release-bundle` contains release content and operational release workflows only.
- No per-service kind clusters or live full-stack setup is added to normal service PR feedback.

See `docs/test-ownership-ledger.md` and `docs/migration-baseline.md` for the migration inventory and starting state.
