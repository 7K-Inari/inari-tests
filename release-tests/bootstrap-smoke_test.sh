#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BUNDLE_DIR=${BUNDLE_DIR:-$(cd "$ROOT/../7K-Inari-inari-release-bundle" && pwd)}
COMMON="$BUNDLE_DIR/scripts/lib/common.sh"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_log() { grep -Fq -- "$1" "$KUBECTL_LOG" || fail "missing kubectl assertion: $1"; }

# shellcheck source=/dev/null
source "$COMMON"
type verify_stack >/dev/null 2>&1 || fail "self-contained verify_stack helper is missing"

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$WORK/bin"
export KUBECTL_LOG="$WORK/kubectl.log"

cat > "$WORK/bin/kubectl" <<'FAKE'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" >> "$KUBECTL_LOG"
if [ "${1:-}" = "--namespace" ]; then shift 2; fi
case "$*" in
  "rollout status "*) exit 0 ;;
  "get cluster.postgresql.cnpg.io postgresql -o jsonpath={.status.phase}") printf 'Cluster in healthy state\n'; exit 0 ;;
  "get cluster.postgresql.cnpg.io postgresql -o jsonpath={.spec.instances}"|"get cluster.postgresql.cnpg.io postgresql -o jsonpath={.status.readyInstances}") printf '1\n'; exit 0 ;;
  "get pod -l cnpg.io/cluster=postgresql,cnpg.io/instanceRole=primary -o jsonpath={.items[0].metadata.name}") printf 'postgresql-1\n'; exit 0 ;;
  "get pod nats-0 -o jsonpath={.status.podIP}") printf '10.0.0.10\n'; exit 0 ;;
  "get configmap inari-agent-compat -o jsonpath={.data.supportedRange}") printf '>=0.7.0 <0.8.0'; exit 0 ;;
  "get configmap inari-agent-compat -o jsonpath={.data.recommended}") printf '0.7.0'; exit 0 ;;
  "get configmap platform-config-inari-platform-login-theme -o jsonpath={.data.theme\.properties}") printf 'parent=keycloak.v2\n'; exit 0 ;;
  "get statefulset keycloak -o jsonpath="*) printf '/opt/keycloak/themes/inari'; exit 0 ;;
  "wait --for=condition="*) exit 0 ;;
  "run inari-verify-theme-"*"/protocol/openid-connect/auth"*)
    printf '<link href="/resources/test/login/inari/css/inari.css" rel="stylesheet" />\n'
    exit 0 ;;
  "run inari-verify-theme-css-"*) exit 0 ;;
  "run "*) exit 0 ;;
  "exec -i postgresql-1 -c postgres -- psql -U postgres -Atc SELECT datname"*)
    if [ "${FAKE_DATABASES:-good}" = bad ]; then printf 'inari\n'; else printf 'inari\nkeycloak\nopenfga\n'; fi
    exit 0 ;;
  "exec -i postgresql-1 -c postgres -- psql -U postgres -d keycloak"*) printf '1\n'; exit 0 ;;
  "exec -i postgresql-1 -c postgres -- psql -U postgres -d inari"*) printf '3\n'; exit 0 ;;
  "exec deployment/nats-box -- curl -sfS http://openfga:8080/stores") printf '{"stores":[{"name":"inari"}]}\n'; exit 0 ;;
  "exec deployment/nats-box -- curl -sfS http://10.0.0.10:8222/jsz") exit 0 ;;
  *) printf 'unexpected fake kubectl invocation: %s\n' "$*" >&2; exit 99 ;;
esac
FAKE
chmod +x "$WORK/bin/kubectl"
export PATH="$WORK/bin:$PATH"

verify_stack bootstrap dr
assert_log 'rollout status statefulset/keycloak'
assert_log 'rollout status statefulset/nats'
assert_log 'rollout status deployment/nats-box'
assert_log 'rollout status deployment/openfga'
assert_log 'SELECT datname FROM pg_database'
assert_log 'http://10.0.0.10:8222/jsz'
assert_log 'http://keycloak-service:8080/realms/inari'
assert_log 'get configmap platform-config-inari-platform-login-theme'
assert_log 'get statefulset keycloak -o jsonpath='
assert_log 'client_id=inari-ui'
assert_log '/resources/test/login/inari/css/inari.css'
assert_log 'http://openfga:8080/healthz'
assert_log "SELECT count(*) FROM realm WHERE name='inari'"
assert_log "SELECT count(*) FROM pg_tables WHERE schemaname='public'"
assert_log 'http://openfga:8080/stores'

set +e
(
  export FAKE_DATABASES=bad
  verify_stack bootstrap
) >/dev/null 2>&1
status=$?
set -e
[ "$status" -ne 0 ] || fail "missing database did not fail the smoke gate"

if grep -Fq 'chainsaw' "$BUNDLE_DIR/scripts/bootstrap.sh" "$BUNDLE_DIR/scripts/dr-drill.sh"; then
  fail "day-0 entry points still depend on Chainsaw"
fi

printf 'PASS: self-contained bootstrap smoke tests\n'
