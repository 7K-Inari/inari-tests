#!/usr/bin/env bash
# Submit one fully resolved release/debug candidate without resolving tags again.
set -euo pipefail

CANDIDATE=${1:?candidate JSON path required}
MODE=${2:-smoke}
CHANNEL=${3:-rc}
TESTS_REF=${4:-main}
RESTORE_CANDIDATE=${5:-}
[ -f "$CANDIDATE" ] || { echo "candidate JSON not found: $CANDIDATE" >&2; exit 1; }
if [ -n "$RESTORE_CANDIDATE" ] && [ ! -f "$RESTORE_CANDIDATE" ]; then
  echo "restore candidate JSON not found: $RESTORE_CANDIDATE" >&2
  exit 1
fi
command -v argo >/dev/null 2>&1 || { echo "argo is required" >&2; exit 1; }
command -v jq >/dev/null 2>&1 || { echo "jq is required" >&2; exit 1; }

CANDIDATE_JSON=$(jq -c . "$CANDIDATE")
CANDIDATE_ID=$(jq -er .candidateId "$CANDIDATE")
BUNDLE_SHA=$(jq -er .bundle.sourceSha "$CANDIDATE")
value() { jq -r "$1 // \"\"" "$CANDIDATE"; }
tag() { jq -er "$1 | split(\"@\")[0] | split(\":\")[-1]" "$CANDIDATE"; }

args=(submit --from workflowtemplate/e2e-stack -n inari-e2e
  -p "mode=$MODE"
  -p "ha=false"
  -p "candidate-channel=$CHANNEL"
  -p "candidate-id=$CANDIDATE_ID"
  -p "candidate-json=$CANDIDATE_JSON"
  -p "charts-ref=$BUNDLE_SHA"
  -p "tests-ref=$TESTS_REF"
  -p "server-image=$(value .server.version)"
  -p "server-src-ref=$(value .server.sourceSha)"
  -p "server-src-tag=$(value .server.sourceTag)"
  -p "server-image-digest=$(value .server.imageDigest)"
  -p "server-image-tag=$(tag .server.imageRef)"
  -p "kubeproxy-image-digest=$(value .server.kubeproxyDigest)"
  -p "kubeproxy-image-tag=$(tag .server.kubeproxyRef)"
  -p "openapi-digest=$(value .server.openApiDigest)"
  -p "openapi-image-tag=$(tag .server.openApiRef)"
  -p "contract-openapi-digest=$(value .console.serverContractOpenApiDigest)"
  -p "contract-openapi-image-tag=$(tag .console.serverContractOpenApiRef)"
  -p "agent-image=$(value .agent.version)"
  -p "agent-src-ref=$(value .agent.sourceSha)"
  -p "agent-src-tag=$(value .agent.sourceTag)"
  -p "agent-image-digest=$(value .agent.imageDigest)"
  -p "agent-image-tag=$(tag .agent.imageRef)"
  -p "agent-chart-version=$(value .agent.chartVersion)"
  -p "agent-chart-digest=$(value .agent.chartDigest)"
  -p "agent-chart-tag=$(tag .agent.chartRef)"
  -p "console-image=$(value .console.version)"
  -p "console-src-ref=$(value .console.sourceSha)"
  -p "console-src-tag=$(value .console.sourceTag)"
  -p "console-image-digest=$(value .console.bundleDigest)"
  -p "console-image-tag=$(tag .console.bundleRef)"
  -p "cosign-verify=true")
if [ -n "$RESTORE_CANDIDATE" ]; then
  args+=(-p "restore-candidate-json=$(jq -c . "$RESTORE_CANDIDATE")")
fi

name=$(argo "${args[@]}" -o name)
uid=$(argo get -n inari-e2e "$name" -o json | jq -r '.metadata.uid // empty')
[ -n "$uid" ] || { echo "Argo did not return a workflow UID" >&2; exit 1; }
if [ -n "${GITHUB_OUTPUT:-}" ]; then
  {
    echo "wf-name=$name"
    echo "wf-uid=$uid"
  } >> "$GITHUB_OUTPUT"
fi
printf '%s\n' "$name"
