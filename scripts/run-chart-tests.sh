#!/usr/bin/env bash
# Run helm-unittest files from inari-tests against a temporary bundle overlay.
set -euo pipefail

BUNDLE_DIR=""
TEST_DIR=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --bundle-dir) BUNDLE_DIR=$2; shift 2 ;;
    --test-dir) TEST_DIR=$2; shift 2 ;;
    *) printf 'run-chart-tests: unknown argument: %s\n' "$1" >&2; exit 1 ;;
  esac
done

[ -n "$BUNDLE_DIR" ] && [ -n "$TEST_DIR" ] || {
  printf 'run-chart-tests: --bundle-dir and --test-dir are required\n' >&2
  exit 1
}
[ -d "$BUNDLE_DIR/charts" ] || { printf 'run-chart-tests: no charts at %s\n' "$BUNDLE_DIR/charts" >&2; exit 1; }
[ -d "$TEST_DIR" ] || { printf 'run-chart-tests: no chart tests at %s\n' "$TEST_DIR" >&2; exit 1; }
command -v helm >/dev/null 2>&1 || { printf 'run-chart-tests: helm is required\n' >&2; exit 1; }

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
cp -a "$BUNDLE_DIR/charts" "$WORK/charts"

count=0
for chart in inari-platform inari-server inari-console inari-platform-graphs; do
  if [ -d "$TEST_DIR/$chart" ]; then
    [ -f "$WORK/charts/$chart/Chart.yaml" ] || {
      printf 'run-chart-tests: no Chart.yaml for %s\n' "$chart" >&2
      exit 1
    }
    rm -rf "$WORK/charts/$chart/tests"
    cp -a "$TEST_DIR/$chart" "$WORK/charts/$chart/tests"
    if [ "$chart" = inari-server ] && grep -q '^dependencies:' "$WORK/charts/$chart/Chart.yaml"; then
      helm dependency build "$WORK/charts/$chart"
    fi
    (
      cd "$WORK"
      helm unittest "charts/$chart"
    )
    count=$((count + 1))
  fi
done

[ "$count" -gt 0 ] || { printf 'run-chart-tests: no supported chart test directories found\n' >&2; exit 1; }
printf 'chartSuites=%s\n' "$count"
