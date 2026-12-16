#!/usr/bin/env bash
# Audit or enforce immutable production GitOps sources.
set -euo pipefail

BUNDLE_DIR=""
STRICT=false
while [ "$#" -gt 0 ]; do
  case "$1" in
    --bundle-dir) BUNDLE_DIR=$2; shift 2 ;;
    --strict) STRICT=true; shift ;;
    *) printf 'check-deployment-pins: unknown argument: %s\n' "$1" >&2; exit 1 ;;
  esac
done

[ -n "$BUNDLE_DIR" ] || { printf 'check-deployment-pins: --bundle-dir is required\n' >&2; exit 1; }
[ -d "$BUNDLE_DIR/gitops" ] || { printf 'check-deployment-pins: no gitops directory at %s\n' "$BUNDLE_DIR" >&2; exit 1; }

matches=$(grep -RInE --include='*.yaml' --exclude-dir=e2e --exclude-dir=dev 'targetRevision:[[:space:]]*(HEAD|main)([[:space:]]|$)|inari-helm-charts' "$BUNDLE_DIR/gitops" || true)
rc_matches=$(grep -RInE --include='*.yaml' --exclude-dir=e2e --exclude-dir=dev 'targetRevision:[[:space:]]*[0-9]+\.[0-9]+\.[0-9]+-rc\.' "$BUNDLE_DIR/gitops" || true)

if [ -n "$matches$rc_matches" ]; then
  if [ "$STRICT" = true ]; then
    printf '%s\n' "$matches" "$rc_matches" >&2
    printf 'status=failed\n' >&2
    exit 1
  fi
  printf '%s\n' "$matches" "$rc_matches"
  printf 'status=warning\n'
  exit 0
fi

printf 'status=passed\n'
