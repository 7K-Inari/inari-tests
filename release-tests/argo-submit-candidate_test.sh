#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
SCRIPT="$ROOT/scripts/argo-submit-candidate.sh"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$WORK/bin"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() { grep -Fq -- "$2" <<<"$1" || fail "$3 (missing '$2' in output: $1)"; }
assert_not_contains() { ! grep -Fq -- "$2" <<<"$1" || fail "$3 (unexpected '$2' in output: $1)"; }

DIGEST="sha256:$(printf 'a%.0s' {1..64})"
cat > "$WORK/candidate.json" <<JSON
{
  "candidateId": "$DIGEST",
  "bundle": {"sourceSha": "1111111111111111111111111111111111111111"},
  "server": {
    "version": "4.1.7", "sourceSha": "2222222222222222222222222222222222222222",
    "imageDigest": "$DIGEST", "imageRef": "ghcr.io/7k-inari/inari-server:4.1.7@$DIGEST",
    "kubeproxyDigest": "$DIGEST", "kubeproxyRef": "ghcr.io/7k-inari/inari-kubeproxy:4.1.7@$DIGEST",
    "openApiDigest": "$DIGEST", "openApiRef": "ghcr.io/7k-inari/inari-server-openapi:4.1.7@$DIGEST"
  },
  "agent": {
    "version": "0.7.0", "sourceSha": "3333333333333333333333333333333333333333",
    "imageDigest": "$DIGEST", "imageRef": "ghcr.io/7k-inari/inari-agent:v0.7.0@$DIGEST",
    "chartVersion": "0.7.0", "chartDigest": "$DIGEST",
    "chartRef": "ghcr.io/7k-inari/charts/inari-agent:0.7.0@$DIGEST"
  },
  "console": {
    "version": "2.2.0", "sourceSha": "4444444444444444444444444444444444444444",
    "bundleDigest": "$DIGEST", "bundleRef": "ghcr.io/7k-inari/inari-ui-bundle:2.2.0@$DIGEST",
    "serverContractOpenApiDigest": "$DIGEST",
    "serverContractOpenApiRef": "ghcr.io/7k-inari/inari-server-openapi:4.1.1@$DIGEST"
  }
}
JSON
cat > "$WORK/restore.json" <<'JSON'
{"candidateId":"sha256:base","componentChannel":"stable"}
JSON

cat > "$WORK/bin/argo" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$ARGO_LOG"
case "$1" in
  submit) printf 'e2e-stack-test\n' ;;
  get) printf '{"metadata":{"uid":"uid-test"}}\n' ;;
  *) exit 99 ;;
esac
FAKE
chmod +x "$WORK/bin/argo"
export ARGO_LOG="$WORK/argo.log"
: > "$ARGO_LOG"
export GITHUB_OUTPUT="$WORK/github-output"
: > "$GITHUB_OUTPUT"

PATH="$WORK/bin:$PATH" "$SCRIPT" "$WORK/candidate.json" smoke rc "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" "$WORK/restore.json"
output=$(cat "$ARGO_LOG")
assert_contains "$output" 'restore-candidate-json={"candidateId":"sha256:base","componentChannel":"stable"}' "debug submission did not include the immutable base candidate"
assert_contains "$output" 'tests-ref=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa' "test-control SHA was not propagated"
assert_contains "$output" 'ha=false' "debug must remain non-HA"
assert_contains "$(cat "$GITHUB_OUTPUT")" 'wf-name=e2e-stack-test' "workflow name output missing"
assert_contains "$(cat "$GITHUB_OUTPUT")" 'wf-uid=uid-test' "workflow UID output missing"

: > "$ARGO_LOG"
PATH="$WORK/bin:$PATH" "$SCRIPT" "$WORK/candidate.json" release stable "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
assert_not_contains "$(cat "$ARGO_LOG")" 'restore-candidate-json=' "ordinary release unexpectedly gained recovery state"

printf 'PASS: Argo candidate submission tests\n'
