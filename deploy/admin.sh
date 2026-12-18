#!/usr/bin/env bash
# Noopsy 测试环境运维入口：状态、健康、版本列表、回滚、日志
set -euo pipefail

INSTANCE="test"
REMOTE_HOST="${REMOTE_HOST:-47.237.147.103}"
REMOTE_PORT="${REMOTE_PORT:-36000}"
REMOTE_USER="${REMOTE_USER:-ops}"
SERVICE_DIR="${SERVICE_DIR:-/usr/local/services/noopsy}"
FRONTEND_ROOT="${FRONTEND_ROOT:-/data/web/noopsy-dev}"
API_PORT="${API_PORT:-9200}"
CURL_AUTH="${CURL_AUTH:-}"
APPS=(portal s1 s2 s3 s4a s4b s5 s6)

usage() {
  cat <<'USAGE'
用法:
  bash deploy/admin.sh [-i test] <命令>

命令:
  status                 查看 8 个站点 HTTP 状态
  health                 API 健康检查
  releases <app>         查看某端发布历史
  rollback <app>         回滚到上一版本（app 可为 api）
  logs [行数]            查看 API 日志
  follow                 持续跟踪 API 日志

覆盖变量: REMOTE_HOST REMOTE_PORT REMOTE_USER SERVICE_DIR FRONTEND_ROOT API_PORT CURL_AUTH BASE_HOST
USAGE
}

die() { echo "错误: $*" >&2; exit 1; }

while [[ $# -gt 0 ]]; do
  case "$1" in
    -i|--instance) [[ $# -ge 2 ]] || die "-i 缺少参数"; INSTANCE="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) break ;;
  esac
done
[[ "${INSTANCE}" == "test" ]] || die "仅支持 test 环境"
CMD="${1:-}"; [[ -n "${CMD}" ]] || { usage; exit 1; }; shift || true

REMOTE_TARGET="${REMOTE_USER}@${REMOTE_HOST}"
SSH_ARGS=(-F /dev/null -p "${REMOTE_PORT}" -o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new)
AUTH=(); [[ -z "${CURL_AUTH}" ]] || AUTH=(-u "${CURL_AUTH}")

BASE_HOST="${BASE_HOST:-noopsy-dev.fornai.im}"

path_for() {
  case "$1" in
    portal) echo "/" ;;
    s1) echo "/student/" ;;
    s2) echo "/parent/" ;;
    s3) echo "/staff/" ;;
    s4a) echo "/school/" ;;
    s4b) echo "/district/" ;;
    s5) echo "/counselor/" ;;
    s6) echo "/ops/" ;;
    api) echo "/api/" ;;
    *) return 1 ;;
  esac
}

case "${CMD}" in
  status)
    for app in "${APPS[@]}"; do
      path="$(path_for "${app}")"
      url="https://${BASE_HOST}${path}"
      code="$(curl -sS --max-time 8 "${AUTH[@]}" -o /dev/null -w '%{http_code}' "${url}" || true)"
      printf '%-8s %-46s %s\n' "${app}" "${url}" "${code:-000}"
    done
    ;;
  health)
    curl -fsS --max-time 8 "http://${REMOTE_HOST}:${API_PORT}/healthz" 2>/dev/null || {
      ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" curl -fsS "http://127.0.0.1:${API_PORT}/healthz"
    }
    echo
    ;;
  releases)
    app="${1:-}"; [[ -n "${app}" ]] || die "用法: releases <app>"
    if [[ "${app}" == "api" ]]; then
      ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" "ls -1dt ${SERVICE_DIR}/bin/releases/* 2>/dev/null | head -20; echo '---'; readlink ${SERVICE_DIR}/bin/current || true"
    else
      ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" "ls -1dt ${FRONTEND_ROOT}/${app}/releases/* 2>/dev/null | head -20; echo '---'; readlink ${FRONTEND_ROOT}/${app}/current || true"
    fi
    ;;
  rollback)
    app="${1:-}"; [[ -n "${app}" ]] || die "用法: rollback <app|api>"
    if [[ "${app}" == "api" ]]; then
      BASE="${SERVICE_DIR}/bin"
    else
      BASE="${FRONTEND_ROOT}/${app}"
    fi
    ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" bash -s -- "${BASE}" "${app}" <<'REMOTE'
set -euo pipefail
base="$1"; app="$2"
[[ -d "${base}/releases" ]] || { echo "没有发布记录: ${base}" >&2; exit 1; }
cur="$(readlink -f "${base}/current" || true)"
prev="$(find "${base}/releases" -mindepth 1 -maxdepth 1 -type d -printf '%T@ %p\n' \
  | sort -nr | awk '{print $2}' | while read -r d; do
      [[ "$(readlink -f "$d")" == "${cur}" ]] && continue
      echo "$d"; break
    done)"
[[ -n "${prev}" ]] || { echo "没有可回滚版本" >&2; exit 1; }
echo "回滚 ${app}: $(basename "${cur:-none}") -> $(basename "${prev}")"
ln -sfn "releases/$(basename "${prev}")" "${base}/current.tmp"
mv -Tf "${base}/current.tmp" "${base}/current"
if [[ "${app}" == "api" ]]; then
  /usr/local/services/noopsy/script/run-api.sh restart
fi
REMOTE
    ;;
  logs)
    n="${1:-100}"
    ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" "tail -n ${n} ${SERVICE_DIR}/log/api.log"
    ;;
  follow)
    ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" "tail -f ${SERVICE_DIR}/log/api.log"
    ;;
  *)
    usage; exit 1
    ;;
esac
