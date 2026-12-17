#!/usr/bin/env bash
# Classify release failures and return one bounded, actionable next command.
set -euo pipefail

fail() {
  printf 'release-doctor: %s\n' "$*" >&2
  exit 1
}

emit_classification() {
  local input=$1
  local stage failure component failed_spec chart_path run_id merge_sha version
  stage=$(jq -r '.stage // ""' "$input")
  failure=$(jq -r '.failure // ""' "$input")
  component=$(jq -r '.component // "server"' "$input")
  failed_spec=$(jq -r '.failedSpec // ""' "$input")
  chart_path=$(jq -r '.chartPath // ""' "$input")
  run_id=$(jq -r '.runId // ""' "$input")
  merge_sha=$(jq -r '.mergeSha // ""' "$input")
  version=$(jq -r '.version // ""' "$input")

  if [ "$stage" = none ]; then
    printf 'class=none\n'
    printf 'next=No failed check found; nothing to retry\n'
    return 0
  fi

  local owner next class
  case "$component" in
    server) owner=inari-server ;;
    agent) owner=inari-agent ;;
    console) owner=inari-ui ;;
    *) fail "unknown component '$component'" ;;
  esac
  case "$stage" in
    static)
      class=static
      owner=inari-release-bundle
      next='make -C inari-tests preflight BUNDLE_REF=<full-sha>'
      ;;
    artifact)
      class=artifact
      [[ "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] \
        || fail "artifact classification requires a strict stable component version"
      next="gh workflow run release.yml --repo 7K-Inari/$owner --ref v$version -f version=$version"
      ;;
    smoke)
      class=smoke
      suite=ginkgo
      selector=focus
      if [ "$component" = console ]; then suite=playwright; selector=target; fi
      next="gh workflow run targeted.yaml --repo 7K-Inari/inari-tests -f suite=$suite -f $selector=\"$failed_spec\" -f tests-ref=main -f server-ref=main -f console-ref=main"
      ;;
    publish)
      class=publish
      owner=inari-release-bundle
      [ -n "$chart_path" ] || fail "publish classification requires chartPath"
      next="gh workflow run release.yaml --repo 7K-Inari/inari-release-bundle -f chart-path=$chart_path"
      ;;
    deployment-proposal)
      class=deployment-proposal
      owner=inari-release-bundle
      next='Manual repair required: deployment-proposal automation is deferred; see docs/release.md'
      ;;
    deploy)
      class=deployed-regression
      owner=inari-release-bundle
      [ -n "$merge_sha" ] || fail "deployed regression classification requires mergeSha"
      next="git revert $merge_sha"
      ;;
    infrastructure)
      class=infrastructure
      owner=inari-tests
      [ -n "$run_id" ] || fail "infrastructure classification requires runId"
      next="gh run rerun $run_id --failed"
      ;;
    *)
      fail "unknown failure stage '$stage': $failure"
      ;;
  esac

  printf 'class=%s\n' "$class"
  printf 'owner=%s\n' "$owner"
  if [ -n "$failed_spec" ]; then
    printf 'firstFailed=%s\n' "$failed_spec"
  fi
  printf 'next=%s\n' "$next"
}

write_input() {
  local output=$1 stage=$2 failure=$3 component=$4 failed_spec=$5 chart_path=$6 run_id=$7 merge_sha=$8 version=${9:-}
  jq -n \
    --arg stage "$stage" \
    --arg failure "$failure" \
    --arg component "$component" \
    --arg failedSpec "$failed_spec" \
    --arg chartPath "$chart_path" \
    --arg runId "$run_id" \
    --arg mergeSha "$merge_sha" \
    --arg version "$version" \
    '{stage:$stage,failure:$failure,component:$component,failedSpec:$failedSpec,chartPath:$chartPath,runId:$runId,mergeSha:$mergeSha,version:$version}' > "$output"
}

check_candidate() {
  local candidate=$1 work=$2
  command -v oras >/dev/null 2>&1 || fail "oras is required for candidate verification"
  local component ref_field ref expected actual version
  for component in server agent console; do
    case "$component" in
      server) ref_field=imageRef ;;
      agent) ref_field=imageRef ;;
      console) ref_field=bundleRef ;;
    esac
    ref=$(jq -r --arg component "$component" --arg field "$ref_field" '.[$component][$field] // empty' "$candidate")
    [ -n "$ref" ] || continue
    [[ "$ref" =~ ^ghcr\.io/7k-inari/[a-z0-9./-]+:[^@]+@sha256:[a-f0-9]{64}$ ]] \
      || fail "$component artifact must use an exact tag@digest reference"
    expected=${ref##*@}
    actual=$(oras resolve "$ref")
    if [ "$actual" != "$expected" ]; then
      version=$(jq -r --arg component "$component" '.[$component].version // ""' "$candidate")
      write_input "$work/failure.json" artifact "$component digest mismatch: $ref resolves to $actual" "$component" '' '' '' '' "$version"
      emit_classification "$work/failure.json"
      return 1
    fi
  done
  return 0
}

MODE=classify
INPUT=""
BUNDLE_REF=""
PR=""
CANDIDATE=""
REPO="7K-Inari/inari-release-bundle"
while [ "$#" -gt 0 ]; do
  case "$1" in
    classify)
      shift
      ;;
    --input)
      [ "$#" -ge 2 ] || fail "--input requires a value"
      INPUT=$2
      shift 2
      ;;
    --bundle-ref)
      [ "$#" -ge 2 ] || fail "--bundle-ref requires a value"
      MODE=live
      BUNDLE_REF=$2
      shift 2
      ;;
    --pr)
      [ "$#" -ge 2 ] || fail "--pr requires a value"
      MODE=live
      PR=$2
      shift 2
      ;;
    --candidate)
      [ "$#" -ge 2 ] || fail "--candidate requires a value"
      MODE=live
      CANDIDATE=$2
      shift 2
      ;;
    --repo)
      [ "$#" -ge 2 ] || fail "--repo requires a value"
      REPO=$2
      shift 2
      ;;
    *)
      fail "unknown argument: $1"
      ;;
  esac
done

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

if [ "$MODE" = classify ]; then
  [ -n "$INPUT" ] || fail "--input is required in classify mode"
  [ -f "$INPUT" ] || fail "input file not found: $INPUT"
  emit_classification "$INPUT"
  exit 0
fi

[[ "$BUNDLE_REF" =~ ^[a-f0-9]{40}$ ]] || fail "bundle-ref must be a full 40-hex commit"

if [ -n "$PR" ]; then
  [[ "$PR" =~ ^[0-9]+$ ]] || fail "PR must be numeric"
  command -v gh >/dev/null 2>&1 || fail "gh is required for PR checks"
  CHECKS="$WORK/checks.json"
  gh pr checks "$PR" --repo "$REPO" --json name,state,link > "$CHECKS" 2>/dev/null || true
  FAILED=$(jq -r '[.[] | select(.state == "FAILURE" or .state == "ERROR" or .state == "CANCELLED")] | first | .name // empty' "$CHECKS")
  if [ -n "$FAILED" ]; then
    lower=$(printf '%s' "$FAILED" | tr '[:upper:]' '[:lower:]')
    stage=static
    case "$lower" in
      *deployment-proposal*) stage=deployment-proposal ;;
      *publish*) stage=publish ;;
      *smoke*|*e2e*) stage=smoke ;;
      *artifact*|*signature*|*contract*|*resolve*) stage=artifact ;;
    esac
    component=server
    chart_path=""
    if [ "$stage" = publish ]; then
      chart_path=$(jq -r '.chartPath // "charts/inari-console"' "$CANDIDATE" 2>/dev/null || printf 'charts/inari-console')
    fi
    write_input "$WORK/failure.json" "$stage" "$FAILED" "$component" "$FAILED" "$chart_path" '' ''
    emit_classification "$WORK/failure.json"
    exit 0
  fi
fi

if [ -n "${ARGO_WORKFLOW:-}" ]; then
  command -v argo >/dev/null 2>&1 || fail "argo is required for workflow inspection"
  if ! argo get -n inari-e2e "$ARGO_WORKFLOW" -o json > "$WORK/argo.json" 2>/dev/null; then
    [ -n "${RUN_ID:-}" ] || fail "RUN_ID is required when Argo inspection fails"
    write_input "$WORK/failure.json" infrastructure "argo get failed" server '' '' "$RUN_ID" ''
    emit_classification "$WORK/failure.json"
    exit 0
  fi
  FAILED_NODE=$(jq -r '.status.nodes // {} | to_entries | map(select(.value.phase == "Failed" or .value.phase == "Error")) | first | .key // empty' "$WORK/argo.json")
  if [ -n "$FAILED_NODE" ]; then
    write_input "$WORK/failure.json" smoke "$FAILED_NODE" server "$FAILED_NODE" '' '' ''
    emit_classification "$WORK/failure.json"
    exit 0
  fi
fi

if [ -n "$CANDIDATE" ]; then
  [ -f "$CANDIDATE" ] || fail "candidate file not found: $CANDIDATE"
  if ! check_candidate "$CANDIDATE" "$WORK"; then
    exit 0
  fi
fi

write_input "$WORK/failure.json" none '' server '' '' '' ''
emit_classification "$WORK/failure.json"
