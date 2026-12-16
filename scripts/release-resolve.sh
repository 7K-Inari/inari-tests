#!/usr/bin/env bash
# Resolve exact stable components from the selected bundle's chart pins.
# Only bundle charts have an RC channel; components remain ordinary stable releases.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec node "$SCRIPT_DIR/release-resolve.mjs" "$@"
