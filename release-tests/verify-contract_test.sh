#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BUNDLE_DIR=${BUNDLE_DIR:-$(cd "$ROOT/../7K-Inari-inari-release-bundle" && pwd)}
CALLED="$ROOT/.github/workflows/bundle-verify.yaml"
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
assert_contains "$CALLER" 'pull_request:' "caller must run for pull requests"
assert_contains "$CALLER" 'ARGO_TOKEN' "caller must forward only the Argo credential"
if grep -Fq 'RELEASE_PLEASE_APP_PRIVATE_KEY' "$CALLER"; then
  fail "caller must not forward the release-please private key"
fi

printf 'PASS: verify contract tests\n'
