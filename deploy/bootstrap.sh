#!/usr/bin/env bash
# 首次初始化测试环境目录与可选 Caddy 配置。幂等，可重复执行。
set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REMOTE_HOST="${REMOTE_HOST:-47.237.147.103}"
REMOTE_PORT="${REMOTE_PORT:-36000}"
REMOTE_USER="${REMOTE_USER:-ops}"
FRONTEND_ROOT="${FRONTEND_ROOT:-/data/web/noopsy-dev}"
SERVICE_DIR="${SERVICE_DIR:-/usr/local/services/noopsy}"
CADDY_CONF_DIR="${CADDY_CONF_DIR:-/usr/local/caddy/conf}"
CADDY_BIN="${CADDY_BIN:-/usr/local/caddy/bin/caddy}"
WITH_CADDY=0
DRY_RUN=0

APPS=(portal s1 s2 s3 s4a s4b s5 s6)

usage() {
  cat <<'USAGE'
用法: bash deploy/bootstrap.sh [--with-caddy] [--dry-run]

  --with-caddy   安装 vhost 配置并 reload Caddy（会影响同机所有站点，需确认）
  --dry-run      只打印动作

覆盖变量: REMOTE_HOST REMOTE_PORT REMOTE_USER FRONTEND_ROOT SERVICE_DIR CADDY_CONF_DIR CADDY_BIN
USAGE
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --with-caddy) WITH_CADDY=1; shift ;;
    --dry-run) DRY_RUN=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "未知参数: $1" >&2; exit 1 ;;
  esac
done

REMOTE_TARGET="${REMOTE_USER}@${REMOTE_HOST}"
SSH_ARGS=(-F /dev/null -p "${REMOTE_PORT}" -o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new)
RSYNC_SSH="ssh -F /dev/null -p ${REMOTE_PORT} -o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new"

if [[ "${DRY_RUN}" == "1" ]]; then
  echo "[dry-run] 创建 ${FRONTEND_ROOT}/{$(IFS=,; echo "${APPS[*]}")}"
  echo "[dry-run] 创建 ${SERVICE_DIR}/{bin/releases,conf,log,script}"
  echo "[dry-run] 安装 script/run-api.sh 与 conf/env（不覆盖已有）"
  [[ "${WITH_CADDY}" == "1" ]] && echo "[dry-run] 安装 ${CADDY_CONF_DIR}/vhost/noopsy-dev.fornai.im.caddy 并 reload"
  exit 0
fi

echo "==> 检查远端连接"
ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" 'echo "connected: $(hostname) as $(id -un)"'

echo "==> 创建目录（sudo）"
ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" bash -s -- \
  "${FRONTEND_ROOT}" "${SERVICE_DIR}" "${APPS[*]}" <<'REMOTE'
set -euo pipefail
root="$1"; service="$2"; apps="$3"
sudo mkdir -p "${root}" "${service}/bin/releases" "${service}/conf" "${service}/log" "${service}/script"
for app in ${apps}; do sudo mkdir -p "${root}/${app}/releases"; done
sudo chown -R "$(id -un):$(id -gn)" "${root}" "${service}"
REMOTE

echo "==> 安装运行脚本与变量模板"
rsync -a -e "${RSYNC_SSH}" "${PROJECT_DIR}/deploy/script/run-api.sh" \
  "${REMOTE_TARGET}:${SERVICE_DIR}/script/run-api.sh"
rsync -a -e "${RSYNC_SSH}" "${PROJECT_DIR}/deploy/conf/env.example" \
  "${REMOTE_TARGET}:${SERVICE_DIR}/conf/env.example"
ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" bash -s -- "${SERVICE_DIR}" <<'REMOTE'
set -euo pipefail
service="$1"
chmod +x "${service}/script/run-api.sh"
if [[ ! -f "${service}/conf/env" ]]; then
  cp "${service}/conf/env.example" "${service}/conf/env"
fi
[[ -f "${service}/conf/env" ]] || echo "提示: 请手动创建 ${service}/conf/env（参考 deploy/conf/env.example）"
chmod 600 "${service}/conf/env" 2>/dev/null || true
REMOTE

if [[ "${WITH_CADDY}" == "1" ]]; then
  echo "==> 安装 Caddy vhost"
  rsync -a -e "${RSYNC_SSH}" "${PROJECT_DIR}/deploy/caddy/noopsy-dev.fornai.im.caddy" \
    "${REMOTE_TARGET}:/tmp/noopsy-dev.fornai.im.caddy"
  ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" bash -s -- "${CADDY_CONF_DIR}" "${CADDY_BIN}" <<'REMOTE'
set -euo pipefail
conf_dir="$1"; caddy_bin="$2"
sudo install -m 0644 /tmp/noopsy-dev.fornai.im.caddy "${conf_dir}/vhost/noopsy-dev.fornai.im.caddy"
sudo "${caddy_bin}" validate --config "${conf_dir}/Caddyfile" --adapter caddyfile
sudo "${caddy_bin}" reload --config "${conf_dir}/Caddyfile"
echo "Caddy 已 reload"
REMOTE
fi

echo "==> 初始化完成"
echo "下一步: bash deploy/deploy.sh -i test --app all --all"
