#!/usr/bin/env bash
# Keep Argo execution images aligned with the checked-in Go/Playwright contracts.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }
command -v jq >/dev/null || fail "jq is required"
GO_REQUIRED=$(sed -n 's/^go \([0-9][0-9.]*\)$/\1/p' scripts/e2e/stack/go.mod)
PW_REQUIRED=$(jq -r '.devDependencies["@playwright/test"]' scripts/e2e/ui/package.json)
GO_IMAGE="golang:1.26.10-bookworm"
PW_IMAGE="mcr.microsoft.com/playwright:v${PW_REQUIRED}-noble"
[ "$GO_REQUIRED" = "1.26.7" ] || fail "unexpected Go contract $GO_REQUIRED"
[ "$PW_REQUIRED" = "1.66.1" ] || fail "unexpected Playwright contract $PW_REQUIRED"

for file in gitops/e2e/argo-workflows/workflowtemplate-e2e-stack.yaml gitops/e2e/argo-workflows/workflowtemplates-targeted.yaml; do
  mapfile -t go_images < <(sed -n 's/^[[:space:]]*image: \(golang:[^[:space:]]*\).*/\1/p' "$file")
  mapfile -t pw_images < <(sed -n 's/^[[:space:]]*image: \(mcr.microsoft.com\/playwright:[^[:space:]]*\).*/\1/p' "$file")
  [ "${#go_images[@]}" -gt 0 ] || fail "$file has no Go execution image"
  [ "${#pw_images[@]}" -gt 0 ] || fail "$file has no Playwright execution image"
  for image in "${go_images[@]}"; do
    [ "$image" = "$GO_IMAGE" ] || fail "$file Go image $image does not satisfy go.mod $GO_REQUIRED"
  done
  for image in "${pw_images[@]}"; do
    [ "$image" = "$PW_IMAGE" ] || fail "$file Playwright image $image does not match package.json $PW_REQUIRED"
  done
done

printf 'PASS: Argo Go and Playwright runtime pins match source contracts\n'
