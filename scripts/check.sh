#!/usr/bin/env bash
# Local gate: formatting, vet, unit tests and contract drift.
set -euo pipefail
cd "$(dirname "$0")/.."

echo "== gofmt =="
unformatted=$(gofmt -l services)
if [[ -n "$unformatted" ]]; then
  echo "$unformatted"
  exit 1
fi

echo "== python =="
python3 -m py_compile scripts/gen-openapi.py scripts/smoke-p2.py

echo "== go vet =="
(cd services && go vet ./...)

echo "== go test =="
(cd services && go test ./...)

echo "== openapi drift =="
python3 scripts/gen-openapi.py --check

if [[ "${SKIP_REDOCLY:-0}" != "1" ]] && command -v npx >/dev/null 2>&1; then
  echo "== redocly lint =="
  npx --yes @redocly/cli@2 lint contracts/openapi/tap.v1.yaml
fi

echo "check: ok"
