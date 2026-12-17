#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
PREFLIGHT="$ROOT/scripts/preflight.sh"
PINS="$ROOT/scripts/check-deployment-pins.sh"
BUNDLE_DIR=${BUNDLE_DIR:-$(cd "$ROOT/../7K-Inari-inari-release-bundle" && pwd)}
SHA=2a7145911846bc8b3b13d7c097103ae6d28f90db

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() { grep -Fq -- "$2" <<<"$1" || fail "$3 (missing '$2' in output: $1)"; }
assert_not_contains() { ! grep -Fq -- "$2" <<<"$1" || fail "$3 (unexpected '$2' in output: $1)"; }

[ -f "$PREFLIGHT" ] || fail "preflight.sh is missing"
[ -f "$PINS" ] || fail "check-deployment-pins.sh is missing"

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
BUNDLE="$WORK/bundle"
mkdir -p "$BUNDLE/scripts" "$BUNDLE/gitops/apps" "$BUNDLE/gitops/dev" "$WORK/bin"
cp "$BUNDLE_DIR/scripts/publish-chart.sh" "$BUNDLE/scripts/publish-chart.sh"

for chart in inari-platform inari-server inari-console inari-platform-graphs; do
  mkdir -p "$BUNDLE/charts/$chart/templates"
  cat > "$BUNDLE/charts/$chart/Chart.yaml" <<YAML
apiVersion: v2
name: $chart
version: 9.8.7-rc.6
appVersion: 1.0.0
YAML
  cat > "$BUNDLE/charts/$chart/values.yaml" <<'YAML'
keycloak:
  enabled: false
YAML
  cat > "$BUNDLE/charts/$chart/templates/configmap.yaml" <<YAML
apiVersion: v1
kind: ConfigMap
metadata:
  name: $chart-test
YAML
done
cat > "$BUNDLE/gitops/apps/inari-console.yaml" <<'YAML'
spec:
  source:
    repoURL: https://github.com/7K-Inari/inari-helm-charts.git
    targetRevision: HEAD
YAML
cat > "$BUNDLE/gitops/dev/inari-console.yaml" <<'YAML'
spec:
  source:
    targetRevision: HEAD
YAML

cat > "$WORK/bin/release-resolve" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$RESOLVER_LOG"
output=""
summary=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --lock|--promotion-receipt) echo 'custom lock options are forbidden' >&2; exit 94 ;;
    --output) output=$2; shift 2 ;;
    --summary) summary=$2; shift 2 ;;
    *) shift ;;
  esac
done
printf '{"candidateId":"fixture"}\n' > "$output"
printf 'fixture candidate\n' > "$summary"
FAKE
chmod +x "$WORK/bin/release-resolve"
export RELEASE_RESOLVER="$WORK/bin/release-resolve"

cat > "$WORK/bin/helm" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$HELM_LOG"
case "${1:-}" in
  lint|dependency)
    exit 0
    ;;
  package)
    chart_path=$2
    shift 2
    version=""
    destination=""
    while [ "$#" -gt 0 ]; do
      case "$1" in
        --version) version=$2; shift 2 ;;
        --destination) destination=$2; shift 2 ;;
        *) shift ;;
      esac
    done
    mkdir -p "$destination"
    tar -czf "$destination/$(basename "$chart_path")-$version.tgz" \
      -C "$(dirname "$chart_path")" "$(basename "$chart_path")"
    ;;
  pull)
    echo 'Error: chart not found' >&2
    exit 1
    ;;
  push)
    echo 'unexpected push during preflight' >&2
    exit 91
    ;;
  *)
    echo "unexpected helm command: $1" >&2
    exit 99
    ;;
esac
FAKE
chmod +x "$WORK/bin/helm"

cat > "$WORK/bin/oras" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$ORAS_LOG"
printf 'sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n'
FAKE
chmod +x "$WORK/bin/oras"

cat > "$WORK/bin/argo" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$ARGO_LOG"
if [ "${1:-}" = submit ]; then
  echo 'unexpected Argo submit during preflight' >&2
  exit 92
fi
exit 0
FAKE
chmod +x "$WORK/bin/argo"

cat > "$WORK/bin/gh" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$GH_LOG"
echo 'unexpected GitHub mutation during preflight' >&2
exit 93
FAKE
chmod +x "$WORK/bin/gh"

export RESOLVER_LOG="$WORK/resolver.log" HELM_LOG="$WORK/helm.log" ORAS_LOG="$WORK/oras.log"
export ARGO_LOG="$WORK/argo.log" GH_LOG="$WORK/gh.log"
for log in "$RESOLVER_LOG" "$HELM_LOG" "$ORAS_LOG" "$ARGO_LOG" "$GH_LOG"; do : > "$log"; done

set +e
OUTPUT=$(PATH="$WORK/bin:$PATH" "$PREFLIGHT" --bundle-dir "$BUNDLE" --bundle-ref "$SHA" --channel rc 2>&1)
STATUS=$?
set -e
[ "$STATUS" -eq 0 ] || fail "preflight failed in audit mode: $OUTPUT"
assert_contains "$OUTPUT" 'status=warning' "legacy deployment drift should produce a warning"
assert_contains "$OUTPUT" 'candidateResolved=true' "candidate was not resolved"
assert_contains "$OUTPUT" 'chartsValidated=4' "not all charts were validated"
assert_contains "$(cat "$RESOLVER_LOG")" "--bundle-ref $SHA" "exact bundle ref was not passed"
assert_contains "$(cat "$RESOLVER_LOG")" '--tests-ref' "exact test-control ref was not passed"
assert_contains "$(cat "$ARGO_LOG")" 'lint --offline' "offline Argo lint missing"
assert_not_contains "$(cat "$HELM_LOG")" 'push ' "preflight must not push"
assert_not_contains "$(cat "$ARGO_LOG")" 'submit' "preflight must not submit Argo"
[ ! -s "$GH_LOG" ] || fail "preflight unexpectedly invoked gh: $(cat "$GH_LOG")"

set +e
OUTPUT=$("$PINS" --bundle-dir "$BUNDLE" --strict 2>&1)
STATUS=$?
set -e
[ "$STATUS" -ne 0 ] || fail "strict deployment validation accepted legacy drift"
assert_contains "$OUTPUT" 'targetRevision: HEAD' "strict error should identify moving revision"
assert_contains "$OUTPUT" 'inari-helm-charts' "strict error should identify retired repository"

set +e
OUTPUT=$(PATH="$WORK/bin:$PATH" "$PREFLIGHT" --bundle-dir "$BUNDLE" --bundle-ref not-a-sha --channel rc 2>&1)
STATUS=$?
set -e
[ "$STATUS" -ne 0 ] || fail "preflight accepted an invalid bundle ref"
assert_contains "$OUTPUT" 'full 40-hex commit' "invalid-ref error missing"

printf 'PASS: preflight tests\n'
