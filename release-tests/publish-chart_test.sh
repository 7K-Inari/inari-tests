#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BUNDLE_DIR=${BUNDLE_DIR:-$(cd "$ROOT/../7K-Inari-inari-release-bundle" && pwd)}
SCRIPT="$BUNDLE_DIR/scripts/publish-chart.sh"
REAL_HELM=$(command -v helm)
export REAL_HELM

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_eq() { [ "$1" = "$2" ] || fail "$3 (expected '$2', got '$1')"; }
assert_contains() { grep -Fq "$2" <<<"$1" || fail "$3 (missing '$2' in output: $1)"; }
assert_not_contains() { ! grep -Fq "$2" <<<"$1" || fail "$3 (unexpected '$2' in output: $1)"; }

[ -f "$SCRIPT" ] || fail "publish-chart.sh is missing"

make_sandbox() {
  SANDBOX=$(mktemp -d)
  CHART="$SANDBOX/charts/inari-console"
  mkdir -p "$CHART/templates" "$SANDBOX/bin" "$SANDBOX/registry"
  cat > "$CHART/Chart.yaml" <<'YAML'
apiVersion: v2
name: inari-console
version: 0.0.1
appVersion: 1.0.0
YAML
  cat > "$CHART/values.yaml" <<'YAML'
image:
  repository: example.invalid/console
YAML
  cat > "$CHART/templates/configmap.yaml" <<'YAML'
apiVersion: v1
kind: ConfigMap
metadata:
  name: inari-console-test
data:
  value: test
YAML
  mkdir -p "$SANDBOX/package-src/inari-console/templates"
  cp "$CHART/Chart.yaml" "$SANDBOX/package-src/inari-console/Chart.yaml"
  cp "$CHART/values.yaml" "$SANDBOX/package-src/inari-console/values.yaml"
  cp "$CHART/templates/configmap.yaml" "$SANDBOX/package-src/inari-console/templates/configmap.yaml"
  tar -czf "$SANDBOX/package.tgz" -C "$SANDBOX/package-src" .
  printf 'different: true\n' > "$SANDBOX/package-src/inari-console/templates/other.yaml"
  tar -czf "$SANDBOX/other.tgz" -C "$SANDBOX/package-src" .

  cat > "$SANDBOX/bin/helm" <<'FAKE'
#!/usr/bin/env bash
set -uo pipefail
printf '%s\n' "$*" >> "$HELM_LOG"
command_name=$1
shift
case "$command_name" in
  dependency)
    exit 0
    ;;
  package)
    chart_path=$1
    shift
    version=""
    destination=""
    while [ "$#" -gt 0 ]; do
      case "$1" in
        --version) version=$2; shift 2 ;;
        --destination) destination=$2; shift 2 ;;
        *) shift ;;
      esac
    done
    name=$(basename "$chart_path")
    mkdir -p "$destination"
    if [ "${REAL_HELM_PACKAGE:-false}" = true ]; then
      "$REAL_HELM" package "$chart_path" --version "$version" --destination "$destination"
    else
      cp "$FIXTURE_PACKAGE" "$destination/$name-$version.tgz"
    fi
    ;;
  pull)
    repository=$1
    shift
    version=""
    destination=""
    while [ "$#" -gt 0 ]; do
      case "$1" in
        --version) version=$2; shift 2 ;;
        --destination) destination=$2; shift 2 ;;
        *) shift ;;
      esac
    done
    if [ "$REGISTRY_MODE" = uncertain ]; then
      echo 'Error: registry request timed out' >&2
      exit 23
    fi
    if [ "$REGISTRY_MODE" = dns-error ]; then
      echo 'Get "https://ghcr.io/v2/": dial tcp: lookup ghcr.io: no such host' >&2
      exit 23
    fi
    if [ "$REGISTRY_MODE" = ambiguous-404 ]; then
      echo 'Error: registry returned HTTP 404' >&2
      exit 24
    fi
    if [ ! -f "$REGISTRY_PACKAGE" ]; then
      echo 'Error: chart not found' >&2
      exit 1
    fi
    name=${repository##*/}
    mkdir -p "$destination"
    cp "$REGISTRY_PACKAGE" "$destination/$name-$version.tgz"
    ;;
  push)
    if [ "$REGISTRY_MODE" = push-failure ]; then
      echo 'simulated helm push failure' >&2
      exit 42
    fi
    package_path=$1
    cp "$package_path" "$REGISTRY_PACKAGE"
    printf 'Pushed: ghcr.io/7k-inari/charts/inari-console:1.2.3\nDigest: sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n'
    ;;
  *)
    echo "unexpected helm command: $command_name" >&2
    exit 99
    ;;
esac
FAKE
  chmod +x "$SANDBOX/bin/helm"

  cat > "$SANDBOX/bin/oras" <<'FAKE'
#!/usr/bin/env bash
set -uo pipefail
printf '%s\n' "$*" >> "$ORAS_LOG"
if [ "${1:-}" != resolve ]; then
  echo 'unexpected oras command' >&2
  exit 99
fi
printf 'sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n'
FAKE
  chmod +x "$SANDBOX/bin/oras"
}

run_publish() {
  local mode=$1 dry_run=${2:-false} real_helm=${3:-false}
  make_sandbox
  export HELM_LOG="$SANDBOX/helm.log" ORAS_LOG="$SANDBOX/oras.log"
  export FIXTURE_PACKAGE="$SANDBOX/package.tgz"
  export REGISTRY_MODE="$mode"
  export REGISTRY_PACKAGE="$SANDBOX/registry/inari-console-1.2.3.tgz"
  export REAL_HELM_PACKAGE="$real_helm"
  case "$mode" in
    identical)
      cp "$SANDBOX/package.tgz" "$REGISTRY_PACKAGE"
      ;;
    collision)
      cp "$SANDBOX/other.tgz" "$REGISTRY_PACKAGE"
      ;;
    legacy)
      [ "$real_helm" = true ] || fail "legacy package test requires real Helm"
      "$REAL_HELM" package "$CHART" --version 1.2.3 --destination "$SANDBOX/registry" >/dev/null
      find "$CHART" -type f -exec touch -d '2020-01-01 00:00:00 UTC' {} +
      ;;
    absent-mtime)
      find "$CHART" -type f -exec touch -d '2020-01-01 00:00:00 UTC' {} +
      ;;
  esac
  : > "$HELM_LOG"
  : > "$ORAS_LOG"
  local args=(--chart-path "$CHART" --version 1.2.3)
  if [ "$dry_run" = true ]; then
    args+=(--dry-run)
  fi
  set +e
  OUTPUT=$(PATH="$SANDBOX/bin:$PATH" "$SCRIPT" "${args[@]}" 2>&1)
  STATUS=$?
  set -e
}

test_dry_run_absent() {
  run_publish absent true
  assert_eq "$STATUS" 0 "dry-run should succeed for an absent chart"
  assert_contains "$OUTPUT" 'dry-run=true' "dry-run marker missing"
  assert_contains "$OUTPUT" 'packageDigest=sha256:' "package digest missing"
  assert_contains "$OUTPUT" 'published=false' "dry-run must not report publication"
  assert_not_contains "$(cat "$HELM_LOG")" 'push ' "dry-run must not push"
}

test_existing_identical_is_idempotent() {
  run_publish identical false
  assert_eq "$STATUS" 0 "identical existing chart should succeed"
  assert_contains "$OUTPUT" 'already-published=true' "idempotent marker missing"
  assert_not_contains "$(cat "$HELM_LOG")" 'push ' "identical chart must not be pushed again"
}

test_collision_fails_before_push() {
  run_publish collision false
  [ "$STATUS" -ne 0 ] || fail "collision unexpectedly succeeded"
  assert_contains "$OUTPUT" 'collision' "collision error missing"
  assert_not_contains "$(cat "$HELM_LOG")" 'push ' "collision must fail before push"
}

test_uncertain_registry_fails_closed() {
  run_publish uncertain false
  assert_eq "$STATUS" 23 "registry status should propagate"
  assert_contains "$OUTPUT" 'registry request timed out' "registry error missing"
  assert_not_contains "$(cat "$HELM_LOG")" 'push ' "uncertain registry response must not push"
}

test_dns_error_fails_before_push() {
  run_publish dns-error false
  assert_eq "$STATUS" 23 "DNS status should propagate"
  assert_contains "$OUTPUT" 'no such host' "DNS error missing"
  assert_not_contains "$(cat "$HELM_LOG")" 'push ' "DNS uncertainty must not push"
}

test_ambiguous_404_fails_before_push() {
  run_publish ambiguous-404 false
  assert_eq "$STATUS" 24 "ambiguous registry status should propagate"
  assert_not_contains "$(cat "$HELM_LOG")" 'push ' "ambiguous HTTP 404 must not prove absence"
}

test_legacy_package_is_idempotent_after_fresh_checkout() {
  run_publish legacy false true
  assert_eq "$STATUS" 0 "equivalent legacy chart should be idempotent across source mtimes: $OUTPUT"
  assert_contains "$OUTPUT" 'already-published=true' "fresh-checkout idempotency marker missing"
  assert_not_contains "$(cat "$HELM_LOG")" 'push ' "equivalent existing chart must not be pushed again"
}

test_new_package_digest_ignores_source_mtime() {
  run_publish absent true true
  first=$(sed -n 's/^packageDigest=//p' <<<"$OUTPUT")
  run_publish absent-mtime true true
  second=$(sed -n 's/^packageDigest=//p' <<<"$OUTPUT")
  assert_eq "$first" "$second" "package digest changed with irrelevant source mtimes"
}

test_new_package_is_loadable_by_helm() {
  run_publish absent false true
  assert_eq "$STATUS" 0 "normal real-Helm publish should succeed: $OUTPUT"
  if ! "$REAL_HELM" show chart "$REGISTRY_PACKAGE" >/dev/null 2>&1; then
    fail "new package must retain a Helm-loadable chart root"
  fi
}

test_push_error_propagates() {
  run_publish push-failure false
  assert_eq "$STATUS" 42 "helm push status should propagate"
  assert_contains "$OUTPUT" 'simulated helm push failure' "push stderr missing"
}

test_normal_publish_pushes_and_verifies() {
  run_publish absent false
  assert_eq "$STATUS" 0 "normal publish should succeed"
  assert_contains "$OUTPUT" 'published=true' "published marker missing"
  assert_contains "$OUTPUT" 'digest=sha256:0123456789abcdef' "OCI digest missing"
  assert_eq "$(grep -c '^push ' "$HELM_LOG")" 1 "expected exactly one push"
  assert_eq "$(grep -c '^pull ' "$HELM_LOG")" 2 "expected existence check and verification pull"
}

test_dry_run_absent
test_existing_identical_is_idempotent
test_collision_fails_before_push
test_uncertain_registry_fails_closed
test_dns_error_fails_before_push
test_ambiguous_404_fails_before_push
test_legacy_package_is_idempotent_after_fresh_checkout
test_new_package_digest_ignores_source_mtime
test_new_package_is_loadable_by_helm
test_push_error_propagates
test_normal_publish_pushes_and_verifies
printf 'PASS: publish-chart tests\n'
