#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
TEMPLATES="$ROOT/gitops/e2e/argo-workflows/workflowtemplates-targeted.yaml"
WORKFLOW="$ROOT/.github/workflows/targeted.yaml"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() { grep -Fq -- "$2" "$1" || fail "$3 (missing '$2' in $1)"; }
assert_not_contains() { if grep -Fq -- "$2" "$1"; then fail "$3 (unexpected '$2' in $1)"; fi; }

[ -f "$TEMPLATES" ] || fail "isolated Argo templates are missing"
[ -f "$WORKFLOW" ] || fail "targeted dispatch workflow is missing"
for text in "$TEMPLATES" "$WORKFLOW"; do
  assert_not_contains "$text" 'env-prep' "targeted runs must not converge the environment"
  assert_not_contains "$text" 'scripts/e2e/seed' "targeted runs must not implicitly seed"
  assert_not_contains "$text" 'inari-release-bundle.git' "targeted runs must use owning repositories, not bundle test history"
  assert_not_contains "$text" 'releaseCredit: true' "targeted runs must not grant release credit"
done

assert_contains "$TEMPLATES" 'name: e2e-target-ginkgo' "missing isolated Ginkgo template"
assert_contains "$TEMPLATES" 'name: e2e-target-playwright' "missing isolated Playwright template"
assert_contains "$TEMPLATES" 'name: e2e-target-k6' "missing isolated k6 template"
assert_contains "$TEMPLATES" 'https://github.com/7K-Inari/inari-tests.git' "Ginkgo must clone only shared stack tests"
assert_contains "$TEMPLATES" 'https://github.com/7K-Inari/inari-ui.git' "Playwright must clone the console repository"
assert_contains "$TEMPLATES" 'https://github.com/7K-Inari/inari-server.git' "k6 must clone the server repository"
assert_contains "$TEMPLATES" '--ginkgo.label-filter=$FILTER' "Ginkgo must preserve native label filtering"
assert_contains "$TEMPLATES" '--ginkgo.focus=$FOCUS' "Ginkgo must support exact native spec focus"
empty_guards=$(grep -c -- '--ginkgo.fail-on-empty' "$TEMPLATES" || true)
[ "$empty_guards" -eq 2 ] || fail "both Ginkgo selection modes must reject zero matching specs (found $empty_guards guards)"
assert_contains "$TEMPLATES" 'npx playwright test --config playwright.config.ci.ts' "Playwright must use its owning config"
assert_contains "$TEMPLATES" 'k6 run --include-system-env-vars' "k6 must execute directly"
assert_not_contains "$TEMPLATES" 'kind: TestRun' "direct k6 must not recreate the operator control plane"
assert_not_contains "$TEMPLATES" 'k6-operator' "direct k6 must not depend on k6-operator"
assert_contains "$TEMPLATES" 'runAsNonRoot: true' "targeted pods must run non-root"
assert_contains "$TEMPLATES" 'allowPrivilegeEscalation: false' "targeted containers must forbid privilege escalation"
assert_contains "$TEMPLATES" 'type: RuntimeDefault' "targeted pods must use the default seccomp profile"
safe_directories=$(grep -c 'git config --global --add safe.directory' "$TEMPLATES" || true)
[ "$safe_directories" -eq 3 ] || fail "each non-root init clone must mark its checkout safe (found $safe_directories)"
artifact_policies=$(grep -c 'fsGroupChangePolicy: OnRootMismatch' "$TEMPLATES" || true)
[ "$artifact_policies" -eq 3 ] || fail "each targeted pod must make root-owned artifact volumes writable (found $artifact_policies)"
path_exports=$(grep -Fc 'export PATH="/tmp:$PATH"' "$TEMPLATES" || true)
[ "$path_exports" -eq 2 ] || fail "Ginkgo and Playwright must expose their downloaded kubectl on PATH (found $path_exports)"

assert_contains "$WORKFLOW" 'workflow_dispatch:' "targeted execution must be explicitly dispatched"
assert_contains "$WORKFLOW" 'options: [ginkgo, playwright, k6]' "dispatch must select exactly one runner"
assert_contains "$WORKFLOW" 'workflowtemplate/e2e-target-' "dispatch must select one isolated template"
assert_contains "$WORKFLOW" '-p "focus=$FOCUS"' "dispatch must pass exact Ginkgo focus"
assert_contains "$WORKFLOW" 'release credit: none' "dispatch must be marked diagnostic-only"
assert_not_contains "$WORKFLOW" 'candidate.json' "targeted dispatch must not create a release candidate"

printf 'PASS: isolated targeted execution contracts\n'
