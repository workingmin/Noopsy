#!/usr/bin/env bash
# Load repeatable development fixtures into the database pointed by DATABASE_URL.
set -euo pipefail
cd "$(dirname "$0")/.."

if [[ -z "${DATABASE_URL:-}" ]]; then
  echo "DATABASE_URL is required" >&2
  exit 1
fi

PSQL_BIN=${PSQL_BIN:-psql}
"$PSQL_BIN" "$DATABASE_URL" -v ON_ERROR_STOP=1 -f scripts/seed-dev.sql
echo "seed: ok"
