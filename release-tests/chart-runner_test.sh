#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
SCRIPT="$ROOT/scripts/run-chart-tests.sh"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
[ -f "$SCRIPT" ] || fail "run-chart-tests.sh is missing"

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
BUNDLE="$WORK/bundle"
TESTS="$WORK/tests"
mkdir -p "$BUNDLE/charts/inari-console/templates" "$BUNDLE/charts/inari-console/tests" "$TESTS/inari-console" "$WORK/bin"
printf 'stale source test\n' > "$BUNDLE/charts/inari-console/tests/stale_test.yaml"
cat > "$BUNDLE/charts/inari-console/Chart.yaml" <<'YAML'
apiVersion: v2
name: inari-console
version: 0.0.1
YAML
cat > "$BUNDLE/charts/inari-console/values.yaml" <<'YAML'
image: test
YAML
cat > "$BUNDLE/charts/inari-console/templates/configmap.yaml" <<'YAML'
apiVersion: v1
kind: ConfigMap
metadata:
  name: test
YAML
cat > "$TESTS/inari-console/deployment_test.yaml" <<'YAML'
suite: example
templates:
  - templates/configmap.yaml
tests:
  - it: renders a configmap
    asserts:
      - isKind:
          of: ConfigMap
YAML

cat > "$WORK/bin/helm" <<'FAKE'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$HELM_LOG"
if [ "${1:-}" = unittest ]; then
  [ -f charts/inari-console/tests/deployment_test.yaml ] || {
    echo 'chart tests were not overlaid' >&2
    exit 1
  }
  [ ! -e charts/inari-console/tests/stale_test.yaml ] || {
    echo 'stale source chart tests leaked into the external overlay' >&2
    exit 1
  }
  exit 0
fi
if [ "${1:-}" = dependency ]; then
  exit 0
fi
printf 'unexpected helm command: %s\n' "$*" >&2
exit 99
FAKE
chmod +x "$WORK/bin/helm"
export HELM_LOG="$WORK/helm.log"

set +e
OUTPUT=$(PATH="$WORK/bin:$PATH" "$SCRIPT" --bundle-dir "$BUNDLE" --test-dir "$TESTS" 2>&1)
STATUS=$?
set -e
[ "$STATUS" -eq 0 ] || fail "external chart runner failed: $OUTPUT"
[ -f "$BUNDLE/charts/inari-console/tests/stale_test.yaml" ] || fail "runner modified the source bundle's stale test"
[ ! -e "$BUNDLE/charts/inari-console/tests/deployment_test.yaml" ] || fail "runner copied external tests into the source bundle"
grep -Fq 'unittest charts/inari-console' "$HELM_LOG" || fail "runner did not execute chart unittest: $(cat "$HELM_LOG")"
printf 'PASS: external chart runner tests\n'
