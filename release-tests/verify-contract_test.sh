#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BUNDLE_DIR=${BUNDLE_DIR:-$(cd "$ROOT/../7K-Inari-inari-release-bundle" && pwd)}
CALLED="$ROOT/.github/workflows/bundle-verify.yaml"
CI="$ROOT/.github/workflows/ci.yaml"
CALLER="$BUNDLE_DIR/.github/workflows/verify.yaml"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() { grep -Fq -- "$2" "$1" || fail "$3 (missing '$2' in $1)"; }

[ -f "$CALLED" ] || fail "bundle-verify.yaml is missing"
[ -f "$CALLER" ] || fail "thin verify.yaml caller is missing"
assert_contains "$CALLED" 'workflow_call:' "validation must be reusable"
assert_contains "$CALLED" 'repository: 7K-Inari/inari-tests' "reusable validation must explicitly check out inari-tests rather than the caller repository"
assert_contains "$CALLED" 'bundle-ref:' "validation requires an exact bundle ref"
assert_contains "$CALLED" 'test-charts' "validation must run external chart tests"
assert_contains "$CALLED" 'make -C "$GITHUB_WORKSPACE/inari-tests" test-release-helpers' "validation must run recovery helpers through an explicit Makefile path"
assert_contains "$CALLED" '${{ github.workspace }}/inari-tests' "validation must use absolute testing-repository paths"
assert_contains "$CALLER" '7K-Inari/inari-tests/.github/workflows/bundle-verify.yaml@main' "caller must use the external reusable workflow"
assert_contains "$BUNDLE_DIR/.github/workflows/release-e2e.yaml" '7K-Inari/inari-tests/.github/workflows/release-smoke.yaml@main' "release gate must use the lean non-HA smoke workflow"
assert_contains "$CALLER" 'pull_request:' "caller must run for pull requests"
assert_contains "$CALLER" 'ARGO_TOKEN' "caller must forward only the Argo credential"
grep -Eq '^  BUNDLE_REF: [0-9a-f]{40}$' "$CI" || fail "testing CI must pin an exact bundle validation fixture"
grep -Eq '^  SERVER_REF: [0-9a-f]{40}$' "$CI" || fail "split parity must pin an exact server validation fixture"
grep -Eq '^  CONSOLE_REF: [0-9a-f]{40}$' "$CI" || fail "split parity must pin an exact console validation fixture"
assert_contains "$CI" 'ref: ${{ env.SERVER_REF }}' "split parity must check out the pinned server fixture"
assert_contains "$CI" 'ref: ${{ env.CONSOLE_REF }}' "split parity must check out the pinned console fixture"
bundle_refs=$(grep -Fc 'ref: ${{ env.BUNDLE_REF }}' "$CI" || true)
[ "$bundle_refs" -eq 2 ] || fail "both testing CI jobs must use the pinned bundle fixture (found $bundle_refs)"
assert_contains "$CI" "SKIP_APPS_POINTER: '1'" "testing CI must explicitly identify the private pointer check it skips"
if grep -Fq 'repository: 7K-Group/7k-app-of-apps' "$CI"; then
  fail "testing CI must not use its repository-scoped token for the private app-of-apps checkout"
fi
if grep -Fq 'RELEASE_PLEASE_APP_PRIVATE_KEY' "$CALLER"; then
  fail "caller must not forward the release-please private key"
fi

printf 'PASS: verify contract tests\n'
