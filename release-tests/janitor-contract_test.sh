#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
JANITOR="$ROOT/gitops/e2e/argo-workflows/workflowtemplate-e2e-janitor.yaml"
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() { grep -Fq -- "$2" "$1" || fail "$3 (missing '$2')"; }

assert_contains "$JANITOR" '- name: run-id' 'janitor must accept an optional exact run ID'
assert_contains "$JANITOR" 'value: "{{workflow.parameters.run-id}}"' 'janitor must bind the run ID into its environment'
assert_contains "$JANITOR" 'e2e-"$RUN_ID"' 'janitor must select the exact primary run organization'
assert_contains "$JANITOR" 'e2e-"$RUN_ID"-b' 'janitor must select the exact isolation organization'
assert_contains "$JANITOR" '--arg run "$RUN_ID"' 'janitor residual validation must use the same run scope'
if grep -Eq 'delete (namespace|ns)|openfga.*(delete|reset)|DROP DATABASE' "$JANITOR"; then
  fail 'janitor must never reset shared infrastructure'
fi
printf 'PASS: exact-run janitor cleanup contract\n'
