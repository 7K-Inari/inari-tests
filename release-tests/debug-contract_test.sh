#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
WORKFLOW="$ROOT/.github/workflows/debug-component.yaml"
SCRIPT="$ROOT/scripts/debug-component.mjs"
ARGO="$ROOT/gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() { grep -Fq -- "$2" "$1" || fail "$3 (missing '$2' in $1)"; }
assert_not_contains() { if grep -Fq -- "$2" "$1"; then fail "$3 (unexpected '$2' in $1)"; fi; }

[ -f "$WORKFLOW" ] || fail "debug-component workflow is missing"
[ -f "$SCRIPT" ] || fail "debug-component resolver is missing"
assert_contains "$WORKFLOW" 'options: [server, agent, console]' "override must select exactly one component"
assert_contains "$WORKFLOW" 'restore:' "debug workflow must restore the base candidate"
assert_contains "$WORKFLOW" 'if: always()' "base restoration must run after diagnostic failure"
assert_contains "$WORKFLOW" 'releaseCredit: false' "debug evidence must deny release credit"
assert_not_contains "$WORKFLOW" 'run-integration' "debug override must not claim source-pinned release integration"
assert_not_contains "$WORKFLOW" 'production' "debug workflow must not deploy to production"

assert_contains "$SCRIPT" 'tag@digest' "override help must require exact tag@digest"
assert_contains "$SCRIPT" 'overriddenComponents: [input.component]' "resolver must allow exactly one override"
assert_contains "$SCRIPT" 'baseCandidateId' "debug candidate must retain base identity"
assert_contains "$SCRIPT" 'releaseCredit: false' "resolver must deny release credit"
assert_contains "$ARGO" '7K-Inari/inari-tests/.github/workflows/debug-component.yaml@' "Argo must accept the dedicated debug caller"
assert_contains "$ARGO" '.debug.overriddenComponents | length == 1' "Argo must reject multiple or zero overrides"
assert_contains "$ARGO" '.debug.releaseCredit == false' "Argo must independently deny release credit"

printf 'PASS: diagnostic override contracts\n'
