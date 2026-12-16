#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BUNDLE_DIR=${BUNDLE_DIR:-$(cd "$ROOT/../7K-Inari-inari-release-bundle" && pwd)}
RELEASE="$BUNDLE_DIR/.github/workflows/release.yaml"
EDGE="$BUNDLE_DIR/.github/workflows/edge.yml"
CHART_SYNC="$BUNDLE_DIR/.github/workflows/chart-sync.yml"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_contains() { grep -Fq -- "$2" "$1" || fail "$3 (missing '$2' in $1)"; }
assert_not_contains() { if grep -Fq -- "$2" "$1"; then fail "$3 (unexpected '$2' in $1)"; fi; }

assert_contains "$RELEASE" 'scripts/publish-chart.sh' "release workflow must use the collision-safe publisher"
assert_contains "$EDGE" 'scripts/publish-chart.sh' "edge workflow must use the collision-safe publisher"
assert_not_contains "$RELEASE" 'rc-candidate.sh package' "release workflow still uses the candidate packager"
assert_not_contains "$RELEASE" 'rc-candidate.sh digest' "release workflow still uses normalized candidate digests"
assert_not_contains "$RELEASE" 'run: helm push ' "release workflow must not bypass collision checks with direct Helm push"
assert_not_contains "$EDGE" 'run: helm push ' "edge workflow must not bypass collision checks with direct Helm push"
assert_not_contains "$RELEASE" 'contentDigest' "release metadata must not depend on normalized content identity"
assert_not_contains "$RELEASE" 'promotedFrom' "release metadata must not depend on promotion receipts"
assert_contains "$CHART_SYNC" 'scripts/chart-sync-bump.sh' "chart sync must retain stable pin updates"
assert_not_contains "$CHART_SYNC" 'rc-candidate' "chart sync must not regenerate custom RC locks"
assert_not_contains "$CHART_SYNC" 'candidate-lock-hash' "chart sync must not maintain lock annotations"
assert_not_contains "$CHART_SYNC" 'RC_ACTIVE' "chart sync must not branch on custom RC lock state"
for chart in inari-platform inari-server inari-console inari-platform-graphs; do
  assert_not_contains "$BUNDLE_DIR/charts/$chart/Chart.yaml" 'inari.io/candidate-lock-hash' "$chart must not carry a custom RC lock annotation"
  assert_not_contains "$BUNDLE_DIR/charts/$chart/Chart.yaml" 'inari.io/package-provenance' "$chart must not carry normalized package identity"
done

printf 'PASS: release workflow tests\n'
