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
  scripts/release-resolve.mjs \
  scripts/release-resolve.sh \
  gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml \
  .github/workflows/release-smoke.yaml; do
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
python3 - "$ROOT/gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml" <<'PY'
import re
import sys

path = sys.argv[1]
text = open(path, encoding="utf-8").read()
clones = 0
for block in re.split(r"(?m)^    - name: ", text)[1:]:
    if "https://github.com/7K-Inari/inari-tests.git" not in block:
        continue
    clones += 1
    name = block.splitlines()[0]
    volumes, remainder = block.split("      initContainers:", 1)
    init, script = remainder.split("      script:", 1)
    if not re.search(r"- name: tests\s+emptyDir:", volumes):
        raise SystemExit(f"{name}: test checkout needs an independent tests emptyDir")
    if re.search(r"(?m)^            - git init -q /tests", init) or "set -eu\n              git init -q /work" not in init:
        raise SystemExit(f"{name}: sh -c must run both clones in one fail-fast command, not separate args")
    for section, label in ((init, "init container"), (script, "script container")):
        if not re.search(r"- name: tests\s+mountPath: /tests", section):
            raise SystemExit(f"{name}: {label} must mount the tests volume at /tests")
    if re.search(r"- name: work\s+mountPath: /tests", init):
        raise SystemExit(f"{name}: bundle and test checkouts must not share one physical directory")
if clones == 0:
    raise SystemExit("no independent inari-tests clones found")
print(f"validated {clones} independent test checkout templates")
PY
assert_contains "$ROOT/gitops/e2e/env/inari-server.yaml" 'https://github.com/7K-Inari/inari-release-bundle.git' "server chart source must remain in the release bundle"
if grep -Fq 'chainsaw-hooks' "$ROOT/gitops/e2e/env/inari-server.yaml"; then
  fail "server Application must not retain a Chainsaw PostSync source"
fi
assert_contains "$ROOT/gitops/e2e/env/project.yaml" 'https://github.com/7K-Inari/inari-tests.git' "e2e project must allow inari-tests"
assert_contains "$ROOT/gitops/e2e/env/env-extras.yaml" 'repoURL: https://github.com/7K-Inari/inari-tests.git' "env-extras must be sourced from inari-tests"
assert_contains "$ROOT/gitops/e2e/env/git-service.yaml" 'repoURL: https://github.com/7K-Inari/inari-tests.git' "git-service must be sourced from inari-tests"

checkouts=$(grep -c 'path: test-control' "$ROOT/.github/workflows/release-smoke.yaml")
[ "$checkouts" -ge 2 ] || fail "resolve and result jobs both need the test checkout (found $checkouts)"
grep -Eq '7K-Inari/inari-tests/.github/workflows/release-smoke.yaml@[0-9a-f]{40}' "$BUNDLE/.github/workflows/release-e2e.yaml" || fail "release gate must pin the lean external smoke workflow to a full commit"
assert_contains "$ROOT/.github/workflows/release-smoke.yaml" '-p "ha=false"' "release smoke must always select the non-HA leg"
for path in scripts/rc-candidate.mjs scripts/rc-candidate.sh scripts/tests .github/workflows/e2e-candidate.yaml; do
  [ ! -e "$ROOT/$path" ] || fail "legacy central candidate asset remains: $path"
done
if grep -Fq 'candidate-lock-hash' "$ROOT/gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml"; then
  fail "Argo must not require custom lock annotations"
fi
if [ "${SKIP_APPS_POINTER:-0}" = "1" ]; then
  printf 'SKIP: private app-of-apps pointer assertions (explicit CI-only mode)\n'
else
  assert_contains "$APPS/apps/7kgroup/inari-e2e-env.yaml" 'repoURL: https://github.com/7K-Inari/inari-tests.git' "env pointer must use inari-tests"
  assert_contains "$APPS/apps/7kgroup/inari-e2e-workflows.yaml" 'repoURL: https://github.com/7K-Inari/inari-tests.git' "workflow pointer must use inari-tests"
fi

# M2 completes the ownership split; rollback remains in Git history, not as
# a second live test tree. The console deployment assertion is the sole
# temporary exception until PR #244 is coordinated.
for path in \
  scripts/e2e \
  scripts/tests \
  gitops/e2e \
  docs/e2e \
  charts/inari-platform/tests \
  charts/inari-server/tests \
  charts/inari-platform-graphs/tests \
  charts/inari-console/tests/ha_test.yaml \
  charts/inari-console/tests/httproute_test.yaml; do
  [ ! -e "$BUNDLE/$path" ] || fail "legacy bundle test asset remains after the ownership split: $path"
done

# Deferred frameworks and component-owned duplicates must not be archived centrally.
for path in \
  scripts/e2e/api \
  scripts/e2e/fuzz \
  scripts/e2e/load \
  scripts/e2e/template-fixture \
  scripts/e2e/chaos \
  scripts/e2e/reset \
  scripts/e2e/chainsaw \
  scripts/e2e/ui/specs/rbac \
  scripts/e2e/ui/specs/settings \
  scripts/e2e/ui/specs/tenants \
  scripts/e2e/ui/specs/visual \
  scripts/e2e/ui/specs/a11y \
  scripts/e2e/ui/quarantine-issues.mjs \
  scripts/e2e/stack/internal/kind \
  scripts/e2e/stack/suite/provision.go \
  gitops/e2e/argo-workflows/chaos-rbac.yaml \
  gitops/e2e/argo-workflows/workflowtemplate-e2e-nightly-reset.yaml; do
  [ ! -e "$ROOT/$path" ] || fail "deferred or duplicate central asset remains: $path"
done

# The live multi-source server Application cannot shrink its retired second
# source in place. An empty directory keeps that source renderable, but any
# real Chainsaw asset would recreate the deferred framework and must fail.
shim="$ROOT/gitops/e2e/chainsaw-hooks"
if [ -e "$shim" ]; then
  [ -d "$shim" ] || fail "Chainsaw compatibility shim must be a directory"
  entries=$(find "$shim" -mindepth 1 -maxdepth 1 -printf '%f\n' | sort)
  [ "$entries" = ".gitkeep" ] || fail "Chainsaw compatibility shim contains retired assets: $entries"
  [ ! -s "$shim/.gitkeep" ] || fail "Chainsaw compatibility .gitkeep must be empty"
fi

printf 'PASS: split parity tests\n'
