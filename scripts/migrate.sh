#!/usr/bin/env bash
# Apply migrations/ with the same runner used by cmd/api.
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ -z "${DATABASE_URL:-}" ]]; then
  echo "DATABASE_URL is required" >&2
  exit 1
fi

cd services
exec go run ./cmd/api -migrate
