#!/usr/bin/env bash
# Issue a development session (AUTH_DEV_SESSIONS=true) and store its cookie jar.
# Usage: scripts/dev-login.sh [terminal] [role] [name]
set -euo pipefail

BASE="${API_URL:-http://127.0.0.1:9200}"
TERMINAL="${1:-s1}"
ROLE="${2:-student}"
NAME="${3:-演示用户}"
JAR="${COOKIE_JAR:-/tmp/tap-${TERMINAL}.cookies}"

curl -sS -c "$JAR" -X POST "$BASE/api/v1/auth/dev-sessions" \
  -H 'Content-Type: application/json' \
  -d "{\"terminal\":\"${TERMINAL}\",\"role\":\"${ROLE}\",\"name\":\"${NAME}\"}"

printf '\ncookie jar: %s\n' "$JAR" >&2
