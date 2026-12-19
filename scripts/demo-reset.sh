#!/usr/bin/env bash
# Restore the synthetic demo tenant to its initial state within the 60s target.
set -euo pipefail
cd "$(dirname "$0")/.."

DEMO_TENANT_ID=${DEMO_TENANT_ID:-22222222-2222-4222-8222-222222222222}
PSQL_BIN=${PSQL_BIN:-psql}
CLEAR_AUDIT=0
RUN_SEED=1

while [[ $# -gt 0 ]]; do
  case "$1" in
    --clear-audit) CLEAR_AUDIT=1 ;;
    --no-seed) RUN_SEED=0 ;;
    -h|--help)
      cat <<'USAGE'
Usage: scripts/demo-reset.sh [--clear-audit] [--no-seed]

  --clear-audit  Also remove auth.demo_session audit rows for the demo tenant.
  --no-seed      Only clean runtime data; do not re-apply seed-dev.sql.

Env: DATABASE_URL (required), DEMO_TENANT_ID, PSQL_BIN
USAGE
      exit 0
      ;;
    *)
      echo "unknown argument: $1" >&2
      exit 2
      ;;
  esac
  shift
done

if [[ -z "${DATABASE_URL:-}" ]]; then
  echo "DATABASE_URL is required" >&2
  exit 1
fi

start=$SECONDS

echo "== clean demo runtime data =="
"$PSQL_BIN" "$DATABASE_URL" -v ON_ERROR_STOP=1 -v tenant_id="$DEMO_TENANT_ID" -v clear_audit="$CLEAR_AUDIT" \
  -f scripts/demo-reset.sql

if [[ "$RUN_SEED" == "1" ]]; then
  echo "== re-apply seed =="
  "$PSQL_BIN" "$DATABASE_URL" -v ON_ERROR_STOP=1 -f scripts/seed-dev.sql
fi

echo "demo-reset: ok ($((SECONDS - start))s)"
