#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BUNDLE_DIR=${BUNDLE_DIR:-$(cd "$ROOT/../7K-Inari-inari-release-bundle" && pwd)}
RELEASE="$BUNDLE_DIR/.github/workflows/release.yaml"
EDGE="$BUNDLE_DIR/.github/workflows/edge.yml"
CHART_SYNC="$BUNDLE_DIR/.github/workflows/chart-sync.yml"
SMOKE="$ROOT/.github/workflows/release-smoke.yaml"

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
[ -f "$SMOKE" ] || fail "lean release-smoke.yaml is missing"
assert_contains "$SMOKE" 'scripts/release-resolve.sh' "release smoke must use direct stable-pin resolution"
assert_contains "$SMOKE" '-p "mode=release"' "release smoke must select release mode"
assert_contains "$SMOKE" '-p "ha=false"' "release smoke must always be non-HA"
assert_contains "$SMOKE" '--tests-ref "$TESTS_REF"' "release smoke must resolve the candidate test-control commit"
assert_contains "$SMOKE" 'TESTS_REF: ${{ inputs.tests-ref }}' "release smoke must pass the same test-control commit to Argo"
assert_contains "$SMOKE" 'Test control:' "release result must report the test-control commit"
assert_not_contains "$SMOKE" 'rc-candidate' "release smoke must not call the custom RC resolver"
assert_not_contains "$SMOKE" 'lockHash' "release smoke must not propagate lock identity"
assert_not_contains "$SMOKE" 'candidate-lock-hash' "release smoke must not propagate lock annotations"
assert_not_contains "$SMOKE" 'promotion-receipt' "release smoke must not use promotion receipts"
assert_not_contains "$SMOKE" 'contentDigest' "release smoke must not use normalized package identity"

printf 'PASS: release workflow tests\n'
