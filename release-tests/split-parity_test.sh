#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
WORKSPACE=$(cd "$ROOT/.." && pwd)
BUNDLE="$WORKSPACE/7K-Inari-inari-release-bundle"
SERVER="$WORKSPACE/inari-server"
UI="$WORKSPACE/inari-ui"
APPS="$WORKSPACE/7k-app-of-apps"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
require_file() { [ -f "$1" ] || fail "missing required split asset: $1"; }
assert_contains() { grep -Fq -- "$2" "$1" || fail "$3 (missing '$2' in $1)"; }

for path in \
  scripts/e2e/stack/ginkgo_test.go \
  scripts/e2e/ui/playwright.config.ci.ts \
  scripts/e2e/seed/main.go \
  scripts/rc-candidate.mjs \
  scripts/tests/rc-candidate.test.mjs \
  gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml \
  .github/workflows/e2e-candidate.yaml; do
  require_file "$ROOT/$path"
done

require_file "$SERVER/e2e/api/api_schema_e2e_test.go"
require_file "$SERVER/e2e/fuzz/schemathesis.toml"
require_file "$SERVER/test/load/permissions-cache.js"
require_file "$SERVER/scripts/e2e/kubectl-access.sh"
require_file "$SERVER/scripts/e2e/template-fixture/publish.sh"
require_file "$UI/tests/e2e/specs/smoke/access-tabs.spec.ts"
require_file "$UI/tests/e2e/specs/rbac/role-lifecycle.spec.ts"

assert_contains "$ROOT/gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml" 'https://github.com/7K-Inari/inari-tests.git' "Argo must clone the test repository"
assert_contains "$ROOT/gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml" 'tests-ref' "Argo must accept the test revision"
assert_contains "$ROOT/gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml" '/tests/scripts/e2e' "Argo must run tests from the test checkout"
mounts=$(grep -c 'mountPath: /tests' "$ROOT/gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml" || true)
[ "$mounts" -ge 9 ] || fail "every test clone must share the work volume at /tests (found $mounts mounts)"
assert_contains "$ROOT/gitops/e2e/env/inari-server.yaml" 'https://github.com/7K-Inari/inari-tests.git' "e2e test hooks must use inari-tests"
assert_contains "$ROOT/gitops/e2e/env/project.yaml" 'https://github.com/7K-Inari/inari-tests.git' "e2e project must allow inari-tests"

checkouts=$(grep -c 'path: test-control' "$ROOT/.github/workflows/e2e-candidate.yaml")
[ "$checkouts" -ge 3 ] || fail "resolve, result, and tunnel jobs all need the test checkout (found $checkouts)"
assert_contains "$BUNDLE/.github/workflows/release-e2e.yaml" '7K-Inari/inari-tests/.github/workflows/e2e-candidate.yaml@main' "release gate must call external candidate workflow"
assert_contains "$APPS/apps/7kgroup/inari-e2e-env.yaml" 'repoURL: https://github.com/7K-Inari/inari-tests.git' "env pointer must use inari-tests"
assert_contains "$APPS/apps/7kgroup/inari-e2e-workflows.yaml" 'repoURL: https://github.com/7K-Inari/inari-tests.git' "workflow pointer must use inari-tests"

# Rollback assets remain in the source bundle during parity.
require_file "$BUNDLE/scripts/e2e/stack/ginkgo_test.go"
require_file "$BUNDLE/gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml"

printf 'PASS: split parity tests\n'
