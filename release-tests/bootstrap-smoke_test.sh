#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BUNDLE_DIR=${BUNDLE_DIR:-$(cd "$ROOT/../7K-Inari-inari-release-bundle" && pwd)}
COMMON="$BUNDLE_DIR/scripts/lib/common.sh"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
assert_log() { grep -Fq -- "$1" "$KUBECTL_LOG" || fail "missing kubectl assertion: $1"; }
assert_no_log() { ! grep -Fq -- "$1" "$KUBECTL_LOG" || fail "unexpected kubectl invocation: $1"; }
assert_manifest() { grep -Fq -- "$1" "$OPS_MANIFEST_CAPTURE" || fail "missing operations Job manifest assertion: $1"; }
assert_no_manifest() { ! grep -Fq -- "$1" "$OPS_MANIFEST_CAPTURE" || fail "unexpected operations Job manifest content: $1"; }
reset_ops_scenario() {
  local name="$1"
  KUBECTL_LOG="$WORK/$name.kubectl.log"
  OPS_MANIFEST_CAPTURE="$WORK/$name.ops-job.yaml"
  OPS_MANIFEST_MODE="$WORK/$name.ops-job.mode"
  OPS_MANIFEST_PATH="$WORK/$name.ops-job.path"
  : > "$KUBECTL_LOG"
}

# shellcheck source=/dev/null
source "$COMMON"
type verify_stack >/dev/null 2>&1 || fail "self-contained verify_stack helper is missing"

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$WORK/bin"
export KUBECTL_LOG="$WORK/kubectl.log"
export OPS_MANIFEST_CAPTURE="$WORK/ops-job.yaml"
export OPS_MANIFEST_MODE="$WORK/ops-job.mode"
export OPS_MANIFEST_PATH="$WORK/ops-job.path"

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
  "get pod -l job-name=verify-openfga-"*) printf 'openfga-operations-pod\n'; exit 0 ;;
  "get configmap inari-agent-compat -o jsonpath={.data.supportedRange}") printf '>=0.7.0 <0.8.0'; exit 0 ;;
  "get configmap inari-agent-compat -o jsonpath={.data.recommended}") printf '%s' "${FAKE_AGENT_RECOMMENDED:-0.7.2}"; exit 0 ;;
  "get configmap platform-config-inari-platform-login-theme -o jsonpath={.data.theme\.properties}") printf 'parent=keycloak.v2\n'; exit 0 ;;
  "get statefulset keycloak -o jsonpath="*) printf '/opt/keycloak/themes/inari'; exit 0 ;;
  "wait --for=condition=Ready pod/openfga-operations-pod --timeout=120s") exit "${FAKE_OPS_WAIT_RC:-0}" ;;
  "wait --for=condition="*) exit 0 ;;
  "run inari-verify-theme-"*"/protocol/openid-connect/auth"*)
    printf '<link href="/resources/test/login/inari/css/inari.css" rel="stylesheet" />\n'
    exit 0 ;;
  "run inari-verify-theme-css-"*) exit 0 ;;
  "run "*) exit 0 ;;
  "apply -f "*)
    [ "$#" -eq 3 ] || exit 99
    printf '%s\n' "$3" > "$OPS_MANIFEST_PATH"
    stat -c '%a' "$3" > "$OPS_MANIFEST_MODE"
    cp "$3" "$OPS_MANIFEST_CAPTURE"
    exit 0 ;;
  "delete job verify-openfga-"*" --wait=false") exit 0 ;;
  "exec -i postgresql-1 -c postgres -- psql -U postgres -Atc SELECT datname"*)
    if [ "${FAKE_DATABASES:-good}" = bad ]; then printf 'inari\n'; else printf 'inari\nkeycloak\nopenfga\n'; fi
    exit 0 ;;
  "exec -i postgresql-1 -c postgres -- psql -U postgres -d keycloak"*) printf '1\n'; exit 0 ;;
  "exec -i postgresql-1 -c postgres -- psql -U postgres -d inari"*) printf '3\n'; exit 0 ;;
  "exec openfga-operations-pod -- /bin/sh -c curl -fsS --max-time 20 http://openfga:8080/stores")
    if [ "${FAKE_OPS_EXEC_RC:-0}" -ne 0 ]; then exit "$FAKE_OPS_EXEC_RC"; fi
    case "${FAKE_OPENFGA_RESPONSE:-valid}" in
      valid) printf '{"stores":[{"name":"inari"}]}\n' ;;
      missing) printf '{"stores":[{"name":"other"}]}\n' ;;
      malformed) printf '{"stores":[' ;;
      empty) : ;;
      whitespace) printf ' \t\n' ;;
      *) exit 99 ;;
    esac
    exit 0 ;;
  *) printf 'unexpected fake kubectl invocation: %s\n' "$*" >&2; exit 99 ;;
esac
FAKE
chmod +x "$WORK/bin/kubectl"
export PATH="$WORK/bin:$PATH"

verify_stack bootstrap dr
assert_log 'rollout status statefulset/keycloak'
assert_log 'rollout status deployment/openfga'
assert_log 'SELECT datname FROM pg_database'
assert_log 'http://keycloak-service:8080/realms/inari'
assert_log 'get configmap platform-config-inari-platform-login-theme'
assert_log 'get statefulset keycloak -o jsonpath='
assert_log 'client_id=inari-ui'
assert_log '/resources/test/login/inari/css/inari.css'
assert_log 'http://openfga:8080/healthz'
assert_log "SELECT count(*) FROM realm WHERE name='inari'"
assert_log "SELECT count(*) FROM pg_tables WHERE schemaname='public'"
assert_log 'apply -f '
assert_log 'get pod -l job-name=verify-openfga-'
assert_log 'wait --for=condition=Ready pod/openfga-operations-pod --timeout=120s'
assert_log 'exec openfga-operations-pod -- /bin/sh -c curl -fsS --max-time 20 http://openfga:8080/stores'
assert_log 'delete job verify-openfga-'
assert_log ' --wait=false'

for removed in \
  'rollout status statefulset/nats' \
  'rollout status deployment/nats-box' \
  'get pod nats-0' \
  'exec deployment/nats-box' \
  '8222/jsz'; do
  assert_no_log "$removed"
done

for expected in \
  'apiVersion: batch/v1' \
  'kind: Job' \
  'backoffLimit: 0' \
  'activeDeadlineSeconds: 180' \
  'ttlSecondsAfterFinished: 30' \
  'restartPolicy: Never' \
  'automountServiceAccountToken: false' \
  'runAsNonRoot: true' \
  'runAsUser: 10001' \
  'runAsGroup: 10001' \
  'fsGroup: 10001' \
  'type: RuntimeDefault' \
  'image: curlimages/curl:8.10.1@sha256:d9b4541e214bcd85196d6e92e2753ac6d0ea699f0af5741f8c6cccbfcf00ef4b' \
  'imagePullPolicy: IfNotPresent' \
  'allowPrivilegeEscalation: false' \
  'readOnlyRootFilesystem: true' \
  'drop: ["ALL"]' \
  'mountPath: /tmp' \
  'emptyDir: {}'; do
  assert_manifest "$expected"
done
for unexpected in 'serviceAccountName:' 'secretKeyRef:' 'hostPath:' 'privileged: true'; do
  assert_no_manifest "$unexpected"
done
[ "$(cat "$OPS_MANIFEST_MODE")" = 600 ] || fail "operations Job manifest is not mode 0600"
ops_manifest_path=$(cat "$OPS_MANIFEST_PATH")
[ ! -e "$ops_manifest_path" ] || fail "operations Job source manifest was not removed"

reset_ops_scenario secret-env-placement
ops_job_exec verify-openfga-secret-env inari-keycloak-admin client-id client-secret /dev/null -- 'curl -fsS --max-time 20 http://openfga:8080/stores'
[ "$(yq '.spec.template.spec.containers[0].env[0].name' "$OPS_MANIFEST_CAPTURE")" = OPS_CLIENT_ID ] \
  || fail "secret env must belong to the operations container, not the scratch volume"

reset_ops_scenario agent-recommendation-mismatch
set +e
(
  export FAKE_AGENT_RECOMMENDED=0.0.0
  verify_stack bootstrap
) >"$WORK/agent-recommendation-mismatch.output" 2>&1
status=$?
set -e
[ "$status" -ne 0 ] || fail "agent recommendation mismatch did not fail the smoke gate"
grep -Fq 'agent recommendation does not match the platform chart' "$WORK/agent-recommendation-mismatch.output" \
  || fail "agent recommendation mismatch returned the wrong error"

reset_ops_scenario wait-failure
set +e
(
  export FAKE_OPS_WAIT_RC=1
  verify_stack dr
) >"$WORK/wait-failure.output" 2>&1
status=$?
set -e
[ "$status" -ne 0 ] || fail "operations Job readiness failure did not fail the smoke gate"
grep -Fq 'did not become ready' "$WORK/wait-failure.output" || fail "operations Job readiness failure returned the wrong error"
assert_log 'delete job verify-openfga-'
assert_no_log 'exec openfga-operations-pod'

reset_ops_scenario exec-failure
set +e
(
  export FAKE_OPS_EXEC_RC=1
  verify_stack dr
) >"$WORK/exec-failure.output" 2>&1
status=$?
set -e
[ "$status" -ne 0 ] || fail "operations Job exec failure did not fail the smoke gate"
grep -Fq "OpenFGA store 'inari' missing after restore" "$WORK/exec-failure.output" || fail "operations Job exec failure returned the wrong error"
assert_log 'delete job verify-openfga-'

reset_ops_scenario empty-store-response
set +e
(
  export FAKE_OPENFGA_RESPONSE=empty
  verify_stack dr
) >"$WORK/empty-store-response.output" 2>&1
status=$?
set -e
[ "$status" -ne 0 ] || fail "empty OpenFGA response did not fail the smoke gate"
grep -Fq "OpenFGA store 'inari' missing after restore" "$WORK/empty-store-response.output" || fail "empty OpenFGA response returned the wrong error"
assert_log 'apply -f '
assert_log 'get pod -l job-name=verify-openfga-'
assert_log 'wait --for=condition=Ready pod/openfga-operations-pod --timeout=120s'
assert_log 'exec openfga-operations-pod -- /bin/sh -c curl -fsS --max-time 20 http://openfga:8080/stores'
assert_log 'delete job verify-openfga-'
assert_log ' --wait=false'

reset_ops_scenario whitespace-store-response
set +e
(
  export FAKE_OPENFGA_RESPONSE=whitespace
  verify_stack dr
) >"$WORK/whitespace-store-response.output" 2>&1
status=$?
set -e
[ "$status" -ne 0 ] || fail "whitespace OpenFGA response did not fail the smoke gate"
grep -Fq "OpenFGA store 'inari' missing after restore" "$WORK/whitespace-store-response.output" || fail "whitespace OpenFGA response returned the wrong error"
assert_log 'apply -f '
assert_log 'get pod -l job-name=verify-openfga-'
assert_log 'wait --for=condition=Ready pod/openfga-operations-pod --timeout=120s'
assert_log 'exec openfga-operations-pod -- /bin/sh -c curl -fsS --max-time 20 http://openfga:8080/stores'
assert_log 'delete job verify-openfga-'
assert_log ' --wait=false'

reset_ops_scenario missing-store
set +e
(
  export FAKE_OPENFGA_RESPONSE=missing
  verify_stack dr
) >"$WORK/missing-store.output" 2>&1
status=$?
set -e
[ "$status" -ne 0 ] || fail "missing OpenFGA store did not fail the smoke gate"
grep -Fq "OpenFGA store 'inari' missing after restore" "$WORK/missing-store.output" || fail "missing OpenFGA store returned the wrong error"
assert_log 'delete job verify-openfga-'

reset_ops_scenario malformed-store
set +e
(
  export FAKE_OPENFGA_RESPONSE=malformed
  verify_stack dr
) >"$WORK/malformed-store.output" 2>&1
status=$?
set -e
[ "$status" -ne 0 ] || fail "malformed OpenFGA response did not fail the smoke gate"
grep -Fq "OpenFGA store 'inari' missing after restore" "$WORK/malformed-store.output" || fail "malformed OpenFGA response returned the wrong error"
assert_log 'delete job verify-openfga-'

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
