# inari-tests

Shared validation and targeted diagnostics for the Inari release bundle.

## Status

M0 recovery tooling is under construction. This repository is not yet a required release gate. Release candidates, deployment decisions, and production state remain owned by `inari-release-bundle` and its maintainers.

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
