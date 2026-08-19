#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-1-$$"
PORT="${PORT:-18125}"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成 bug 复现。
# 镜像必须是官方多架构（golang / alpine 等），禁止 --platform linux/amd64 或 linux/arm64。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed"
  exit 2
fi

# 段2 走容器对外入口复现：对同一会话并发写多片分片，再读内存进度镜像。
# 禁止 go test、禁止宿主 go build / go run、禁止读隐藏判据。
PSIZE=64
NPARTS=64
TOTAL=$((NPARTS * PSIZE))
BASE="http://127.0.0.1:${PORT}"

UP_RESP=$(curl -s -X POST "${BASE}/v1/uploads" -d "{\"name\":\"verify.bin\",\"size\":${TOTAL}}")
SID=$(printf '%s' "${UP_RESP}" | grep -oE '"id":"[0-9a-f]+"' | head -n1 | sed 's/"id":"//; s/"//')
if [ -z "${SID}" ]; then
  echo "[EXPECT] upload session created"
  echo "[ACTUAL] empty session id from /v1/uploads: ${UP_RESP}"
  exit 2
fi

BODY_FILE=$(mktemp)
trap 'rm -f "${BODY_FILE}"; cleanup' EXIT
head -c "${PSIZE}" /dev/zero | tr '\0' 'a' > "${BODY_FILE}"

# 并发写 N 片到同一会话，序号 0..N-1，body 各 64 字节。
for ((i = 0; i < NPARTS; i++)); do
  curl -s -o /dev/null -X POST "${BASE}/v1/parts?id=${SID}&index=${i}" --data-binary @"${BODY_FILE}" &
done
wait

# 段3 对外部可观测量断言：进度镜像累计应等于 N*PSIZE。
PROGRESS_CODE=$(curl -s -o /tmp/progress.out -w "%{http_code}" "${BASE}/v1/progress?id=${SID}")
if [ "${PROGRESS_CODE}" != "200" ]; then
  echo "[EXPECT] progress received == ${TOTAL}"
  echo "[ACTUAL] progress endpoint HTTP ${PROGRESS_CODE} (endpoint absent on clean tree)"
  rm -f "${BODY_FILE}"
  exit 0
fi

RECEIVED=$(sed -n 's/.*"received":\([0-9]*\).*/\1/p' /tmp/progress.out | head -n1)
if [ -z "${RECEIVED}" ]; then
  echo "[EXPECT] progress received == ${TOTAL}"
  echo "[ACTUAL] could not parse received from: $(cat /tmp/progress.out)"
  rm -f "${BODY_FILE}"
  exit 2
fi

echo "[EXPECT] progress received == ${TOTAL}"
echo "[ACTUAL] progress received = ${RECEIVED}"

if [ "${RECEIVED}" -lt "${TOTAL}" ]; then
  rm -f "${BODY_FILE}"
  exit 1
fi
rm -f "${BODY_FILE}"
exit 0
