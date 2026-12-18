#!/usr/bin/env bash
# Noopsy API 进程管理（参考 mitang run.sh 的 start/stop/status 结构）
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORKDIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
BIN="${WORKDIR}/bin/current/noopsy-api"
CONF="${WORKDIR}/conf/config.yaml"
ENVFILE="${WORKDIR}/conf/env"
LOG="${WORKDIR}/log/api.log"
PORT="${API_PORT:-9200}"

GREEN='\033[32m'; RED='\033[31m'; YELLOW='\033[33m'; NC='\033[0m'

health() { curl -fsS --max-time 3 "http://127.0.0.1:${PORT}/healthz" >/dev/null 2>&1; }
find_pids() { pgrep -f "^${BIN} -c ${CONF}$" || true; }

wait_health() {
  local i
  for ((i=1; i<=40; i++)); do health && return 0; sleep 0.5; done
  return 1
}

wait_stop() {
  local i
  for ((i=1; i<=40; i++)); do [[ -z "$(find_pids)" ]] && return 0; sleep 0.5; done
  return 1
}

start() {
  if health; then echo -e "${YELLOW}API 已运行${NC}"; return 0; fi
  local pids; pids="$(find_pids)"
  if [[ -n "${pids}" ]]; then
    echo -e "${YELLOW}清理残留进程: ${pids}${NC}"
    kill -TERM ${pids} >/dev/null 2>&1 || true
    wait_stop || kill -9 ${pids} >/dev/null 2>&1 || true
    wait_stop || { echo -e "${RED}残留进程无法清理${NC}"; return 1; }
  fi
  [[ -x "${BIN}" ]] || { echo -e "${RED}二进制不可执行: ${BIN}${NC}"; return 1; }
  [[ -f "${CONF}" ]] || { echo -e "${RED}配置缺失: ${CONF}${NC}"; return 1; }

  if [[ -f "${ENVFILE}" ]]; then set -a; . "${ENVFILE}"; set +a; fi
  mkdir -p "${WORKDIR}/log"
  cd "${WORKDIR}"
  setsid nohup "${BIN}" -c "${CONF}" >> "${LOG}" 2>&1 < /dev/null &
  disown || true
  if wait_health; then echo -e "${GREEN}API 启动成功 (:${PORT})${NC}"; return 0; fi
  echo -e "${RED}API 启动失败${NC}"; tail -n 30 "${LOG}" || true; return 1
}

stop() {
  local pids; pids="$(find_pids)"
  [[ -n "${pids}" ]] || { echo -e "${GREEN}API 已停止${NC}"; return 0; }
  kill -TERM ${pids} >/dev/null 2>&1 || true
  if ! wait_stop; then
    echo -e "${YELLOW}TERM 超时，强制结束${NC}"
    kill -9 ${pids} >/dev/null 2>&1 || true
    wait_stop || { echo -e "${RED}停止失败${NC}"; return 1; }
  fi
  echo -e "${GREEN}API 已停止${NC}"
}

status() {
  if health; then
    echo -e "${GREEN}API 运行中 (:${PORT}, pid $(find_pids | tr '\n' ' '))${NC}"
  else
    echo -e "${RED}API 未运行${NC}"; return 1
  fi
}

case "${1:-}" in
  start) start ;;
  stop) stop ;;
  restart) stop; start ;;
  status) status ;;
  logs) tail -n "${2:-100}" "${LOG}" ;;
  follow) tail -f "${LOG}" ;;
  *) echo "用法: $0 {start|stop|restart|status|logs [n]|follow}" >&2; exit 1 ;;
esac
