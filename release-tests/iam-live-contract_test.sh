#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
STACK="$ROOT/gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml"
GINKGO="$ROOT/scripts/e2e/stack/iam_test.go"
PLAYWRIGHT="$ROOT/scripts/e2e/ui/specs/smoke/iam-access.spec.ts"
CLI="$ROOT/scripts/e2e/stack/suite/iam_cli.go"
SCENARIOS="$ROOT/scripts/e2e/stack/suite/iam_scenarios.go"
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() { grep -Fq -- "$2" "$1" || fail "$3 (missing '$2')"; }

assert_contains "$STACK" 'FILTER=smoke' 'canonical Ginkgo execution must remain pinned to smoke'
assert_contains "$STACK" 'set -- --grep "@smoke"' 'canonical Playwright execution must remain pinned to smoke'
awk '/- name: playwright$/{found=1} found && /depends: ginkgo/{ok=1} END{exit !(found&&ok)}' "$STACK" \
  || fail 'Playwright IAM writes must run after Ginkgo to avoid policy-revision races'
assert_contains "$GINKGO" 'Label(suite.LabelSmoke), Label(suite.LabelIAM)' 'live IAM API scenarios must be selected by canonical smoke'
count=$(grep -Fc '@smoke @iam' "$PLAYWRIGHT")
[ "$count" -eq 2 ] || fail "both live IAM browser scenarios must carry @smoke and @iam (found $count)"
assert_contains "$CLI" 'iamDeleteDocumentAndWait(t, s.admin, "RoleBinding", bindingName, bindingName+"-revoke")' 'CLI kubectl grant must not leak into later revocation scenarios'
assert_contains "$SCENARIOS" '[]string{"catalog-admin", "iam-read"}' 'delegated catalog authoring must also satisfy the mandatory IAM read check'
printf 'PASS: canonical live IAM selection and isolation contract\n'
