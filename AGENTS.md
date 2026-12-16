# inari-tests — Agent Guide

Shared validation and targeted diagnostics for Inari releases.

## Ownership

- Keep cross-component assertions, chart/release validation, persistent e2e environment definitions, and targeted execution here.
- Component-specific tests belong to their owning service repositories.
- inari-release-bundle must not contain test suites, fixtures, or test-specific CI implementation.

## Safety constraints

- Never mutate releases, tags, OCI artifacts, or production deployment state for a test.
- Never perform a real OCI collision rehearsal. Use fake registries for absent, identical, collision, and uncertain outcomes.
- Do not forward or store `RELEASE_PLEASE_APP_PRIVATE_KEY` here. `ARGO_TOKEN` is the only credential accepted by the release-gate reusable workflow.
- Do not upload raw failure logs to GitHub. Use bounded failure classes, JUnit/native evidence in Argo/S3, and exact targeted reproduction commands.
- Do not create kind clusters or bootstrap environments for normal service PR feedback. Live suites attach to the existing persistent environment except the explicitly converging migration upgrade and diagnostic override paths.
- Debug candidates provide no release/deployment evidence and restore their base candidate on exit.
- Stable artifact repair and production OCI source conversion are paused unless separately approved. Do not substitute RC artifacts for missing stable charts.

## Testing conventions

Use the existing shell/Go/Playwright patterns. Every behavior change starts with a failing fixture test, followed by the smallest implementation that makes it pass. Run `make test-release-helpers`, `make test-charts`, `make test-split-parity`, `actionlint`, and `argo lint` for the affected area. Commit each green increment with explicit paths and preserve unrelated user work.
