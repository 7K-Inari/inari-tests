#!/usr/bin/env bash
# Read-only release preflight. It never publishes, opens PRs, or submits Argo.
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BUNDLE_DIR=""
BUNDLE_REF=""
CHANNEL=rc
STRICT=false
TESTS_REF=""

while [ "$#" -gt 0 ]; do
  case "$1" in
    --bundle-dir) BUNDLE_DIR=$2; shift 2 ;;
    --bundle-ref) BUNDLE_REF=$2; shift 2 ;;
    --channel) CHANNEL=$2; shift 2 ;;
    --tests-ref) TESTS_REF=$2; shift 2 ;;
    --strict) STRICT=true; shift ;;
    *) printf 'preflight: unknown argument: %s\n' "$1" >&2; exit 1 ;;
  esac
done

[ -n "$BUNDLE_DIR" ] && [ -n "$BUNDLE_REF" ] || { printf 'preflight: --bundle-dir and --bundle-ref are required\n' >&2; exit 1; }
[[ "$BUNDLE_REF" =~ ^[a-f0-9]{40}$ ]] || { printf 'preflight: bundle-ref must be a full 40-hex commit\n' >&2; exit 1; }
[[ "$CHANNEL" =~ ^(rc|stable)$ ]] || { printf 'preflight: channel must be rc or stable\n' >&2; exit 1; }
if [ -z "$TESTS_REF" ]; then
  TESTS_REF=$(git -C "$ROOT" rev-parse HEAD)
fi
[[ "$TESTS_REF" =~ ^[a-f0-9]{40}$ ]] || { printf 'preflight: tests-ref must be a full 40-hex commit\n' >&2; exit 1; }
[ -d "$BUNDLE_DIR/charts" ] || { printf 'preflight: no charts directory at %s\n' "$BUNDLE_DIR" >&2; exit 1; }
command -v helm >/dev/null 2>&1 || { printf 'preflight: helm is required\n' >&2; exit 1; }
command -v jq >/dev/null 2>&1 || { printf 'preflight: jq is required\n' >&2; exit 1; }
[ -x "$BUNDLE_DIR/scripts/publish-chart.sh" ] || { printf 'preflight: publish-chart.sh is missing or not executable\n' >&2; exit 1; }
RESOLVER=${RELEASE_RESOLVER:-$ROOT/scripts/release-resolve.sh}
[ -x "$RESOLVER" ] || { printf 'preflight: release-resolve.sh is missing or not executable\n' >&2; exit 1; }

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

find "$BUNDLE_DIR/scripts" -maxdepth 2 -type f -name '*.sh' -print0 | xargs -0 -r bash -n

for chart in inari-platform inari-server inari-console inari-platform-graphs; do
  chart_path="$BUNDLE_DIR/charts/$chart"
  [ -f "$chart_path/Chart.yaml" ] || { printf 'preflight: missing %s\n' "$chart_path/Chart.yaml" >&2; exit 1; }
  if [ "$chart" = inari-server ] && grep -q '^dependencies:' "$chart_path/Chart.yaml"; then
    helm dependency build "$chart_path"
  fi
  if [ "$chart" = inari-platform-graphs ]; then
    helm lint "$chart_path" --set keycloak.enabled=true --set keycloak.issuerBaseURL=https://keycloak.example.org
  else
    helm lint "$chart_path"
  fi
done

if [ "$STRICT" = true ]; then
  "$ROOT/scripts/check-deployment-pins.sh" --bundle-dir "$BUNDLE_DIR" --strict
else
  "$ROOT/scripts/check-deployment-pins.sh" --bundle-dir "$BUNDLE_DIR"
fi

"$RESOLVER" resolve \
  --channel "$CHANNEL" \
  --bundle-root "$BUNDLE_DIR" \
  --bundle-ref "$BUNDLE_REF" \
  --tests-ref "$TESTS_REF" \
  --output "$WORK/candidate.json" \
  --summary "$WORK/candidate.md"
[ -s "$WORK/candidate.json" ] || { printf 'preflight: candidate resolver produced no candidate\n' >&2; exit 1; }
printf 'candidateResolved=true\n'

count=0
for chart in inari-platform inari-server inari-console inari-platform-graphs; do
  chart_path="$BUNDLE_DIR/charts/$chart"
  version=$(awk '/^version:/ {print $2; exit}' "$chart_path/Chart.yaml")
  PUBLISH_VERIFY_DELAY=0 "$BUNDLE_DIR/scripts/publish-chart.sh" \
    --chart-path "$chart_path" --version "$version" --dry-run
  count=$((count + 1))
done
printf 'chartsValidated=%s\n' "$count"

if command -v argo >/dev/null 2>&1; then
  argo lint --offline --kinds workflowtemplates,cronworkflows "$ROOT/gitops/e2e/argo-workflows"
  printf 'argoLint=passed\n'
elif [ "${PREFLIGHT_REQUIRE_ARGO:-false}" = true ]; then
  printf 'preflight: argo is required\n' >&2
  exit 1
else
  printf 'argoLint=skipped (argo CLI not installed)\n'
fi

printf 'preflight complete: no push, PR, Argo submission, or environment mutation performed\n'
