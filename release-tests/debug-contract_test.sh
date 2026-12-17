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
assert_contains "$WORKFLOW" 'chart-ref:' "agent overrides must accept a matching chart"
assert_contains "$WORKFLOW" 'agent override requires chart-ref' "agent image-only overrides must be rejected"
assert_contains "$WORKFLOW" 'RESTORE_JSON:' "debug workflow must carry the immutable base candidate"
assert_contains "$WORKFLOW" 'restore-candidate.json' "debug submission must include the base candidate"
assert_not_contains "$WORKFLOW" 'needs: [resolve, debug, restore]' "restoration must not be a separate GitHub job"
assert_contains "$WORKFLOW" 'releaseCredit: false' "debug evidence must deny release credit"
assert_contains "$WORKFLOW" 'control-sha: ${{ github.sha }}' "debug must record its exact test-control commit"
assert_contains "$WORKFLOW" '--tests-ref "$CONTROL_SHA"' "debug resolution must bind the test-control commit"
assert_not_contains "$WORKFLOW" 'smoke "$CHANNEL" main' "debug and restore must not execute a floating test revision"
assert_not_contains "$WORKFLOW" 'run-integration' "debug override must not claim source-pinned release integration"
assert_not_contains "$WORKFLOW" 'production' "debug workflow must not deploy to production"

assert_contains "$SCRIPT" 'tag@digest' "override help must require exact tag@digest"
assert_contains "$SCRIPT" 'overriddenComponents: [input.component]' "resolver must allow exactly one override"
assert_contains "$SCRIPT" 'baseCandidateId' "debug candidate must retain base identity"
assert_contains "$SCRIPT" 'releaseCredit: false' "resolver must deny release credit"
assert_contains "$ARGO" '7K-Inari/inari-tests/.github/workflows/debug-component.yaml@' "Argo must accept the dedicated debug caller"
assert_contains "$ARGO" '.debug.overriddenComponents | length == 1' "Argo must reject multiple or zero overrides"
assert_contains "$ARGO" '.debug.releaseCredit == false' "Argo must independently deny release credit"
assert_contains "$ARGO" '.testControl.sourceSha == $tests' "Argo must verify the candidate test-control commit"
assert_contains "$ARGO" 'tests-ref must be a full commit for pinned execution' "Argo must reject non-SHA pinned revisions"
assert_contains "$ARGO" 'onExit: recovery' "debug restoration must run inside the same Argo submission"
assert_contains "$ARGO" '- name: resolve-restore' "Argo must validate the immutable restore candidate"
assert_contains "$ARGO" '- name: restore-env' "Argo must redeploy the base server and console"
assert_contains "$ARGO" '- name: restore-agent' "Argo must redeploy the base agent chart and image"
assert_contains "$ARGO" "workflow.parameters['restore-candidate-json'] != ''" "empty restore state must use a typed Argo expression"
assert_not_contains "$ARGO" 'when: "{{workflow.parameters.restore-candidate-json}}"' "an empty string must not evaluate as an enabled recovery task"
assert_contains "$ARGO" '{name: "INARI_E2E_WORKFLOW_UID", value: "{{workflow.uid}}"}' "each run must refresh a same-version server's exhausted NATS connection through GitOps"
assert_not_contains "$ARGO" 'rollout restart deployment/inari-server' "env-prep must not mutate the Deployment outside ArgoCD"
nats_line=$(grep -n 'wait_app inari-e2e-nats' "$ARGO" | head -1 | cut -d: -f1)
server_line=$(grep -n 'patch_app inari-e2e-server' "$ARGO" | head -1 | cut -d: -f1)
[ -n "$nats_line" ] && [ -n "$server_line" ] && [ "$server_line" -gt "$nats_line" ] \
  || fail "the server Application must not be patched until NATS is Healthy"

printf 'PASS: diagnostic override contracts\n'
