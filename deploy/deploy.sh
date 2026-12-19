#!/usr/bin/env bash
# Noopsy 测试环境发布脚本（参考 mitang deploy.sh 的构建/原子发布/健康检查结构）
set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
INSTANCE="test"
APP=""
DEPLOY_FRONTEND=0
DEPLOY_BACKEND=0
BUILD=1
VERIFY=1
DRY_RUN=0

REMOTE_HOST="${REMOTE_HOST:-47.237.147.103}"
REMOTE_PORT="${REMOTE_PORT:-36000}"
REMOTE_USER="${REMOTE_USER:-ops}"
SERVICE_DIR="${SERVICE_DIR:-/usr/local/services/noopsy}"
FRONTEND_ROOT="${FRONTEND_ROOT:-/data/web/noopsy-dev}"
BUILD_ROOT="${BUILD_ROOT:-/tmp/noopsy-deploy/test}"
API_PORT="${API_PORT:-9200}"
API_HEALTH_PATH="${API_HEALTH_PATH:-/healthz}"
RUN_API_SCRIPT="${RUN_API_SCRIPT:-${SERVICE_DIR}/script/run-api.sh}"
KEEP_RELEASES="${KEEP_RELEASES:-5}"
CURL_AUTH="${CURL_AUTH:-}"

APPS=(portal s1 s2 s3 s4a s4b s5 s6)

usage() {
  cat <<'USAGE'
用法:
  bash deploy/deploy.sh -i test --app <portal|s1|s2|s3|s4a|s4b|s5|s6|api|all> <--all|--frontend-only|--backend-only> [选项]

示例:
  bash deploy/deploy.sh -i test --app all --all
  bash deploy/deploy.sh -i test --app s1 --frontend-only
  bash deploy/deploy.sh -i test --app api --backend-only

选项:
  --skip-build       使用已有产物（BUILD_ROOT/<app>）
  --no-verify        跳过公网健康检查
  --dry-run          只打印计划，不连接远端

覆盖变量:
  REMOTE_HOST REMOTE_PORT REMOTE_USER SERVICE_DIR FRONTEND_ROOT
  BUILD_ROOT API_PORT API_HEALTH_PATH RUN_API_SCRIPT KEEP_RELEASES BASE_HOST
  API_BIN            直接指定后端二进制（默认构建 ./services/cmd/api）
  CURL_AUTH          形如 "user:pass"，用于测试环境 Basic Auth
  GOPROXY GO_BIN
USAGE
}

die() { echo "错误: $*" >&2; exit 1; }
require_cmd() { command -v "$1" >/dev/null 2>&1 || die "缺少命令: $1"; }

while [[ $# -gt 0 ]]; do
  case "$1" in
    --instance|-i) [[ $# -ge 2 ]] || die "--instance 缺少参数"; INSTANCE="$2"; shift 2 ;;
    --app) [[ $# -ge 2 ]] || die "--app 缺少参数"; APP="$2"; shift 2 ;;
    --all) DEPLOY_FRONTEND=1; DEPLOY_BACKEND=1; shift ;;
    --frontend-only) DEPLOY_FRONTEND=1; DEPLOY_BACKEND=0; shift ;;
    --backend-only) DEPLOY_FRONTEND=0; DEPLOY_BACKEND=1; shift ;;
    --skip-build) BUILD=0; shift ;;
    --no-verify) VERIFY=0; shift ;;
    --dry-run) DRY_RUN=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "未知参数: $1" ;;
  esac
done

[[ "${INSTANCE}" == "test" ]] || die "当前仅开放 test 环境；生产发布流程另行审批"
[[ -n "${APP}" ]] || die "必须指定 --app"
[[ "${DEPLOY_FRONTEND}" == "1" || "${DEPLOY_BACKEND}" == "1" ]] ||
  die "必须指定 --all、--frontend-only 或 --backend-only"

case "${APP}" in
  portal|s1|s2|s3|s4a|s4b|s5|s6|api|all) ;;
  *) die "不支持的 app: ${APP}" ;;
esac
if [[ "${APP}" == "api" && "${DEPLOY_FRONTEND}" == "1" ]]; then
  die "api 只有后端，请使用 --backend-only"
fi
if [[ "${APP}" != "api" && "${APP}" != "all" && "${DEPLOY_BACKEND}" == "1" ]]; then
  die "${APP} 只有前端，请使用 --frontend-only"
fi
if [[ "${APP}" == "all" ]]; then
  DEPLOY_FRONTEND=1
  # all 默认包含 API；后端未实现时自动跳过
fi

require_cmd git
require_cmd rsync
require_cmd ssh
require_cmd curl
[[ "${DRY_RUN}" == "1" ]] || require_cmd ssh

CURRENT_BRANCH="$(git -C "${PROJECT_DIR}" branch --show-current 2>/dev/null || true)"
[[ "${CURRENT_BRANCH}" == "main" ]] || die "test 发布必须从 main 分支执行（当前: ${CURRENT_BRANCH:-unknown}）"

if [[ "${DRY_RUN}" == "0" ]]; then
  WORKTREE_STATUS="$(git -C "${PROJECT_DIR}" status --porcelain)"
  [[ -z "${WORKTREE_STATUS}" ]] || {
    echo "部署前要求工作区干净:" >&2
    printf '%s\n' "${WORKTREE_STATUS}" >&2
    exit 1
  }
  git -C "${PROJECT_DIR}" fetch origin main:refs/remotes/origin/main
  git -C "${PROJECT_DIR}" merge --ff-only origin/main
fi
LOCAL_COMMIT="$(git -C "${PROJECT_DIR}" rev-parse HEAD)"
RELEASE_ID="$(date '+%Y%m%d%H%M%S')-$(git -C "${PROJECT_DIR}" rev-parse --short HEAD)"

REMOTE_TARGET="${REMOTE_USER}@${REMOTE_HOST}"
SSH_ARGS=(-F /dev/null -p "${REMOTE_PORT}" -o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new)
RSYNC_SSH="ssh -F /dev/null -p ${REMOTE_PORT} -o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new"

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

marker_for() {
  case "$1" in
    portal) echo 'name="noopsy-app" content="portal"' ;;
    s1) echo 'name="noopsy-app" content="s1"' ;;
    s2) echo 'name="noopsy-app" content="s2"' ;;
    s3) echo 'name="noopsy-app" content="s3"' ;;
    s4a) echo 'name="noopsy-app" content="s4a"' ;;
    s4b) echo 'name="noopsy-app" content="s4b"' ;;
    s5) echo 'name="noopsy-app" content="s5"' ;;
    s6) echo 'name="noopsy-app" content="s6"' ;;
    *) echo "" ;;
  esac
}

verify_static() {
  local app="$1" url marker code
  url="https://${BASE_HOST}$(path_for "${app}")"
  marker="$(marker_for "${app}")"
  [[ "${VERIFY}" == "1" ]] || return 0
  local auth=()
  [[ -z "${CURL_AUTH}" ]] || auth=(-u "${CURL_AUTH}")
  code="$(curl -fsS --max-time 15 "${auth[@]}" -o /tmp/noopsy-verify-$$.html -w '%{http_code}' "${url}" || true)"
  if [[ "${code}" != "200" ]]; then
    echo "健康检查失败: ${url} HTTP ${code:-000}" >&2
    rm -f "/tmp/noopsy-verify-$$.html"
    return 1
  fi
  grep -qF -- "${marker}" "/tmp/noopsy-verify-$$.html" || {
    echo "健康检查失败: ${url} 未找到页面标记「${marker}」" >&2
    rm -f "/tmp/noopsy-verify-$$.html"
    return 1
  }
  rm -f "/tmp/noopsy-verify-$$.html"
  echo "==> 健康检查通过: ${url}"
}

deploy_frontend() {
  local app="$1" build_dir remote_dir
  build_dir="${BUILD_ROOT}/${app}"
  remote_dir="${FRONTEND_ROOT}/${app}"

  if [[ "${BUILD}" == "1" ]]; then
    echo "==> 构建前端: ${app}"
    OUT_ROOT="${BUILD_ROOT}" bash "${PROJECT_DIR}/deploy/build-static.sh" --app "${app}" --out-root "${BUILD_ROOT}"
  fi
  [[ -s "${build_dir}/index.html" ]] || die "前端产物不存在: ${build_dir}/index.html"

  if [[ "${DRY_RUN}" == "1" ]]; then
    echo "[dry-run] rsync ${build_dir}/ -> ${REMOTE_TARGET}:${remote_dir}/releases/${RELEASE_ID}/"
    echo "[dry-run] 切换 ${remote_dir}/current -> releases/${RELEASE_ID}"
    return 0
  fi

  ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" mkdir -p "${remote_dir}/releases/${RELEASE_ID}"
  rsync -a --delete -e "${RSYNC_SSH}" "${build_dir}/" \
    "${REMOTE_TARGET}:${remote_dir}/releases/${RELEASE_ID}/"

  ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" bash -s -- \
    "${remote_dir}" "${RELEASE_ID}" "${KEEP_RELEASES}" <<'REMOTE'
set -euo pipefail
dir="$1"; release="$2"; keep="$3"
cd "${dir}"
ln -sfn "releases/${release}" current.tmp
mv -Tf current.tmp current
cur="$(readlink -f current || true)"
find releases -mindepth 1 -maxdepth 1 -type d -printf '%T@ %p\n' \
  | sort -n | awk '{print $2}' | while read -r old; do
      [[ -n "${old}" ]] || continue
      count="$(find releases -mindepth 1 -maxdepth 1 -type d | wc -l)"
      [[ "${count}" -le "${keep}" ]] && break
      [[ "$(readlink -f "${old}")" == "${cur}" ]] && continue
      case "$(basename "${old}")" in
        "${release}") continue ;;
      esac
      rm -rf -- "${old}"
    done
REMOTE

  verify_static "${app}" || die "${app} 发布后健康检查失败；可用 deploy/admin.sh rollback ${app} 回滚"
}

deploy_api() {
  local build_dir="${BUILD_ROOT}/api" bin="${BUILD_ROOT}/api/noopsy-api"
  if [[ -n "${API_BIN:-}" ]]; then
    [[ -x "${API_BIN}" || -f "${API_BIN}" ]] || die "API_BIN 不存在: ${API_BIN}"
    mkdir -p "${build_dir}"
    cp -f "${API_BIN}" "${bin}"
    chmod +x "${bin}"
  elif [[ -d "${PROJECT_DIR}/services/cmd/api" ]]; then
    command -v go >/dev/null 2>&1 || die "未找到 go，无法构建 API"
    mkdir -p "${build_dir}"
    (cd "${PROJECT_DIR}/services" && GOPROXY="${GOPROXY:-off}" go build -ldflags "-X main.buildCommit=${LOCAL_COMMIT}" -o "${bin}" ./cmd/api)
  elif [[ -d "${PROJECT_DIR}/cmd/api" ]]; then
    command -v go >/dev/null 2>&1 || die "未找到 go，无法构建 API"
    mkdir -p "${build_dir}"
    (cd "${PROJECT_DIR}" && GOPROXY="${GOPROXY:-off}" go build -ldflags "-X main.buildCommit=${LOCAL_COMMIT}" -o "${bin}" ./cmd/api)
  else
    echo "==> 跳过 API：未找到 services/cmd/api，且未提供 API_BIN"
    return 0
  fi

  if [[ "${DRY_RUN}" == "1" ]]; then
    echo "[dry-run] rsync ${bin} -> ${REMOTE_TARGET}:${SERVICE_DIR}/bin/releases/${RELEASE_ID}/noopsy-api"
    echo "[dry-run] 切换 ${SERVICE_DIR}/bin/current 并重启 ${RUN_API_SCRIPT}"
    return 0
  fi

  ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" mkdir -p \
    "${SERVICE_DIR}/bin/releases/${RELEASE_ID}" "${SERVICE_DIR}/log"
  rsync -a -e "${RSYNC_SSH}" "${bin}" \
    "${REMOTE_TARGET}:${SERVICE_DIR}/bin/releases/${RELEASE_ID}/noopsy-api"

  ssh "${SSH_ARGS[@]}" "${REMOTE_TARGET}" bash -s -- \
    "${SERVICE_DIR}" "${RELEASE_ID}" "${RUN_API_SCRIPT}" "${API_PORT}" "${API_HEALTH_PATH}" "${VERIFY}" "${LOCAL_COMMIT}" <<'REMOTE'
set -euo pipefail
service_dir="$1"; release="$2"; run_script="$3"; port="$4"; health_path="$5"; verify="$6"; commit="$7"
bin_dir="${service_dir}/bin"
new_bin="${bin_dir}/releases/${release}/noopsy-api"
chmod +x "${new_bin}"
test -x "${run_script}" || { echo "缺少运行脚本: ${run_script}" >&2; exit 1; }

prev=""
[[ -L "${bin_dir}/current" ]] && prev="$(readlink "${bin_dir}/current")"
ln -sfn "releases/${release}" "${bin_dir}/current.tmp"
mv -Tf "${bin_dir}/current.tmp" "${bin_dir}/current"

rollback() {
  echo "新版本启动失败，回滚 API" >&2
  if [[ -n "${prev}" ]]; then
    ln -sfn "${prev}" "${bin_dir}/current.tmp"
    mv -Tf "${bin_dir}/current.tmp" "${bin_dir}/current"
    "${run_script}" restart || true
  fi
}

if ! "${run_script}" restart; then rollback; exit 1; fi
if [[ "${verify}" == "1" ]]; then
  payload="$(curl -fsS "http://127.0.0.1:${port}${health_path}")" || { rollback; exit 1; }
  if [[ "${payload}" != *"${commit}"* ]]; then
    echo "警告: /healthz 未返回当前 commit ${commit}，请确认健康接口实现" >&2
  fi
fi
REMOTE
  echo "==> API 发布完成: ${REMOTE_TARGET}:${SERVICE_DIR}"
}

if [[ "${APP}" == "all" ]]; then
  if [[ "${DEPLOY_FRONTEND}" == "1" ]]; then
    for one in "${APPS[@]}"; do deploy_frontend "${one}"; done
  fi
  [[ "${DEPLOY_BACKEND}" != "1" ]] || deploy_api
elif [[ "${APP}" == "api" ]]; then
  deploy_api
else
  deploy_frontend "${APP}"
fi

echo "==> 发布完成: ${APP} (${RELEASE_ID})"
