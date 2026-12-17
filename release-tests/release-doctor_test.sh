#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
SCRIPT="$ROOT/scripts/release-doctor.sh"
SHA=2a7145911846bc8b3b13d7c097103ae6d28f90db

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() { grep -Fq "$2" <<<"$1" || fail "$3 (missing '$2' in output: $1)"; }
assert_not_contains() { ! grep -Fq "$2" <<<"$1" || fail "$3 (unexpected '$2' in output: $1)"; }

[ -f "$SCRIPT" ] || fail "release-doctor.sh is missing"

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

classify() {
  local name=$1 stage=$2 failure=$3 component=${4:-server} failed_spec=${5:-} chart_path=${6:-} run_id=${7:-} merge_sha=${8:-} version=${9:-}
  local file="$WORK/$name.json"
  jq -n \
    --arg stage "$stage" \
    --arg failure "$failure" \
    --arg component "$component" \
    --arg failedSpec "$failed_spec" \
    --arg chartPath "$chart_path" \
    --arg runId "$run_id" \
    --arg mergeSha "$merge_sha" \
    --arg version "$version" \
    '{stage:$stage,failure:$failure,component:$component,failedSpec:$failedSpec,chartPath:$chartPath,runId:$runId,mergeSha:$mergeSha,version:$version}' > "$file"
  set +e
  OUTPUT=$("$SCRIPT" classify --input "$file" 2>&1)
  STATUS=$?
  set -e
}

classify static static 'helm lint failed'
[ "$STATUS" -eq 0 ] || fail "static classification failed: $OUTPUT"
assert_contains "$OUTPUT" 'class=static' "wrong class"
assert_contains "$OUTPUT" 'owner=inari-release-bundle' "wrong owner"
assert_contains "$OUTPUT" 'next=make -C inari-tests preflight BUNDLE_REF=<full-sha>' "wrong next command"

classify artifact artifact 'signature verification failed' server '' '' '' '' '4.1.7'
assert_contains "$OUTPUT" 'class=artifact' "wrong artifact class"
assert_contains "$OUTPUT" 'owner=inari-server' "wrong artifact owner"
assert_contains "$OUTPUT" 'next=gh workflow run release.yml --repo 7K-Inari/inari-server --ref v4.1.7 -f version=4.1.7' "wrong artifact retry"

classify console-artifact artifact 'console bundle digest changed' console '' '' '' '' '2.2.0'
assert_contains "$OUTPUT" 'owner=inari-ui' "console artifact assigned to the wrong repository"
assert_contains "$OUTPUT" 'next=gh workflow run release.yml --repo 7K-Inari/inari-ui --ref v2.2.0 -f version=2.2.0' "wrong console artifact retry"

classify missing-version artifact 'missing artifact version'
[ "$STATUS" -ne 0 ] || fail "artifact classification without a version unexpectedly succeeded"
assert_contains "$OUTPUT" 'strict stable component version' "missing artifact version should fail closed"

classify smoke smoke 'cluster active failed' server 'reports the cluster active'
assert_contains "$OUTPUT" 'class=smoke' "wrong smoke class"
assert_contains "$OUTPUT" 'firstFailed=reports the cluster active' "failed spec missing"
assert_contains "$OUTPUT" 'next=gh workflow run targeted.yaml --repo 7K-Inari/inari-tests -f suite=ginkgo -f focus="reports the cluster active" -f tests-ref=main -f server-ref=main -f console-ref=main' "wrong smoke retry"

classify console-smoke smoke 'console navigation failed' console 'access tabs render'
assert_contains "$OUTPUT" 'owner=inari-ui' "console smoke assigned to the wrong owner"
assert_contains "$OUTPUT" 'next=gh workflow run targeted.yaml --repo 7K-Inari/inari-tests -f suite=playwright -f target="access tabs render" -f tests-ref=main -f server-ref=main -f console-ref=main' "wrong console smoke retry"

classify publish publish 'helm push failed' console '' charts/inari-console
assert_contains "$OUTPUT" 'class=publish' "wrong publish class"
assert_contains "$OUTPUT" 'next=gh workflow run release.yaml --repo 7K-Inari/inari-release-bundle -f chart-path=charts/inari-console' "wrong publish retry"

classify proposal deployment-proposal 'missing green smoke'
assert_contains "$OUTPUT" 'class=deployment-proposal' "wrong proposal class"
assert_contains "$OUTPUT" 'next=Manual repair required: deployment-proposal automation is deferred; see docs/release.md' "deferred proposal should not emit an invalid dispatch"

classify deploy deploy 'deployed regression' server '' '' '' abc123
assert_contains "$OUTPUT" 'class=deployed-regression' "wrong deployed regression class"
assert_contains "$OUTPUT" 'next=git revert abc123' "wrong rollback command"

classify infra infrastructure 'argo timeout' server '' '' 49831018347
assert_contains "$OUTPUT" 'class=infrastructure' "wrong infrastructure class"
assert_contains "$OUTPUT" 'next=gh run rerun 49831018347 --failed' "wrong infrastructure retry"

classify none none ''
assert_contains "$OUTPUT" 'class=none' "no-failure class missing"
assert_contains "$OUTPUT" 'next=No failed check found; nothing to retry' "no-failure action missing"

classify unknown mystery 'unmapped failure'
[ "$STATUS" -ne 0 ] || fail "unknown failure stage unexpectedly succeeded"
assert_contains "$OUTPUT" 'unknown failure stage' "unknown-stage error missing"

mkdir -p "$WORK/bin"
cat > "$WORK/bin/gh" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GH_LOG"
if [ "${1:-} ${2:-}" = 'pr checks' ]; then
  cat <<'JSON'
[{"name":"release-smoke","state":"FAILURE","link":"https://example.invalid/check/1"}]
JSON
  exit 1
fi
printf 'unexpected gh invocation: %s\n' "$*" >&2
exit 99
FAKE
chmod +x "$WORK/bin/gh"
export GH_LOG="$WORK/gh.log"
set +e
OUTPUT=$(PATH="$WORK/bin:$PATH" "$SCRIPT" --bundle-ref "$SHA" --pr 123 2>&1)
STATUS=$?
set -e
[ "$STATUS" -eq 0 ] || fail "live PR classification failed: $OUTPUT"
assert_contains "$OUTPUT" 'class=smoke' "live check was not classified"
assert_contains "$(cat "$GH_LOG")" 'pr checks' "expected PR check query"
assert_not_contains "$(cat "$GH_LOG")" 'run view' "must not fetch raw run logs"
assert_not_contains "$(cat "$GH_LOG")" 'api ' "must not make unrestricted API calls"

cat > "$WORK/candidate.json" <<'JSON'
{"server":{"version":"4.1.7","imageRef":"ghcr.io/7k-inari/inari-server:4.1.7@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}}
JSON
cat > "$WORK/bin/oras" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$ORAS_LOG"
if [ "${1:-}" = resolve ]; then
  printf 'sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb\n'
  exit 0
fi
printf 'unexpected oras invocation: %s\n' "$*" >&2
exit 99
FAKE
chmod +x "$WORK/bin/oras"
export ORAS_LOG="$WORK/oras.log"
set +e
OUTPUT=$(PATH="$WORK/bin:$PATH" "$SCRIPT" --bundle-ref "$SHA" --candidate "$WORK/candidate.json" 2>&1)
STATUS=$?
set -e
[ "$STATUS" -eq 0 ] || fail "candidate digest classification failed: $OUTPUT"
assert_contains "$OUTPUT" 'class=artifact' "digest mismatch was not classified as artifact"
assert_contains "$OUTPUT" 'owner=inari-server' "digest mismatch assigned to wrong owner"
assert_contains "$OUTPUT" 'next=gh workflow run release.yml --repo 7K-Inari/inari-server --ref v4.1.7 -f version=4.1.7' "digest mismatch retry missing"

printf 'PASS: release-doctor tests\n'
