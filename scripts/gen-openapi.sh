#!/usr/bin/env bash
# Regenerate contracts/openapi/tap.v1.yaml from docs/engineering/api-spec.md.
set -euo pipefail
cd "$(dirname "$0")/.."
exec python3 scripts/gen-openapi.py "$@"
