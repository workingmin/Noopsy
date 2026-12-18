#!/usr/bin/env bash
# 构建静态前端产物。当前仓库只有 HTML 原型；真实前端接入后可用
# FRONTEND_SRC_<APP> 指向其构建目录，脚本会原样同步。
set -euo pipefail

PROJECT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_ROOT="${OUT_ROOT:-/tmp/noopsy-dist}"
PROTO_DIR="${PROJECT_DIR}/docs/prototypes"

APPS=(portal s1 s2 s3 s4a s4b s5 s6)

usage() {
  cat <<'USAGE'
用法: bash deploy/build-static.sh [--app <portal|s1|s2|s3|s4a|s4b|s5|s6|all>] [--out-root DIR]

覆盖变量:
  OUT_ROOT                 产物根目录，默认 /tmp/noopsy-dist
  FRONTEND_SRC_<APP>       指定某端的构建目录（如 FRONTEND_SRC_S1=apps/s1-student/dist）
USAGE
}

die() { echo "错误: $*" >&2; exit 1; }

APP=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --app) [[ $# -ge 2 ]] || die "--app 缺少参数"; APP="$2"; shift 2 ;;
    --out-root) [[ $# -ge 2 ]] || die "--out-root 缺少参数"; OUT_ROOT="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) die "未知参数: $1" ;;
  esac
done
[[ -n "${APP}" ]] || die "必须指定 --app"

COMMIT="$(git -C "${PROJECT_DIR}" rev-parse HEAD 2>/dev/null || echo unknown)"
BUILT_AT="$(date -u '+%Y-%m-%dT%H:%M:%SZ')"

build_one() {
  local app="$1"
  local out="${OUT_ROOT}/${app}"
  local override_var="FRONTEND_SRC_${app^^}"
  local override="${!override_var:-}"

  rm -rf "${out}"
  mkdir -p "${out}"

  if [[ -n "${override}" ]]; then
    [[ -d "${override}" ]] || die "${override_var} 不是目录: ${override}"
    rsync -a "${override}/" "${out}/"
  else
    case "${app}" in
      portal)
        cp "${PROTO_DIR}/index.html" "${out}/index.html"
        # 部署后的入口页走路径路由；源码 index.html 仍保留文件链接供 MPE 预览。
        sed -i \
          -e 's#./student-app.html#student/#g' \
          -e 's#./parent-miniapp.html#parent/#g' \
          -e 's#./staff-web.html#staff/#g' \
          -e 's#./school-admin-web.html#school/#g' \
          -e 's#./district-console.html#district/#g' \
          -e 's#./counselor-console.html#counselor/#g' \
          -e 's#./ops-console.html#ops/#g' \
          "${out}/index.html"
        ;;
      s1)  cp "${PROTO_DIR}/student-app.html"       "${out}/index.html" ;;
      s2)  cp "${PROTO_DIR}/parent-miniapp.html"    "${out}/index.html" ;;
      s3)  cp "${PROTO_DIR}/staff-web.html"         "${out}/index.html" ;;
      s4a) cp "${PROTO_DIR}/school-admin-web.html"  "${out}/index.html" ;;
      s4b) cp "${PROTO_DIR}/district-console.html"  "${out}/index.html" ;;
      s5)  cp "${PROTO_DIR}/counselor-console.html" "${out}/index.html" ;;
      s6)  cp "${PROTO_DIR}/ops-console.html"       "${out}/index.html" ;;
      *) die "不支持的 app: ${app}" ;;
    esac
  fi

  [[ -s "${out}/index.html" ]] || die "${app} 缺少 index.html"
  cat > "${out}/BUILD_INFO" <<INFO
app=${app}
commit=${COMMIT}
built_at=${BUILT_AT}
source=${override:-prototype}
INFO
  echo "==> 构建完成: ${app} -> ${out}"
}

if [[ "${APP}" == "all" ]]; then
  for app in "${APPS[@]}"; do build_one "${app}"; done
else
  case "${APP}" in portal|s1|s2|s3|s4a|s4b|s5|s6) build_one "${APP}" ;;
    *) die "不支持的 app: ${APP}" ;;
  esac
fi
