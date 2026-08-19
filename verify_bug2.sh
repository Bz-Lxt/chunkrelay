#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-2-$$"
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

BASE="http://127.0.0.1:${PORT}"

# 健康探针必须 200，否则视为环境失败。
HEALTH_CODE=$(curl -s -o /dev/null -m 8 -w "%{http_code}" "${BASE}/health")
if [ "${HEALTH_CODE}" != "200" ]; then
  echo "[EXPECT] /health 200"
  echo "[ACTUAL] /health ${HEALTH_CODE}"
  exit 2
fi

# 段2 走容器对外入口复现：开起一个会话、写一片但不拼合完成，取其汇总视图。
# 禁止 go test、禁止宿主 go build / go run、禁止读隐藏判据。
UP_RESP=$(curl -s -m 8 -X POST "${BASE}/v1/uploads" -d '{"name":"probe.bin","size":32}')
SID=$(printf '%s' "${UP_RESP}" | grep -oE '"id":"[0-9a-f]+"' | head -n1 | sed 's/"id":"//; s/"//')
if [ -z "${SID}" ]; then
  echo "[EXPECT] upload session created"
  echo "[ACTUAL] empty session id from /v1/uploads: ${UP_RESP}"
  exit 2
fi

# 写一片但保持会话未拼合完成（32 字节只落 16）。
curl -s -o /dev/null -m 8 -X POST "${BASE}/v1/parts?id=${SID}&index=0" --data-binary "0123456789abcdef" >/dev/null

# 段3 对外部可观测量断言：未完成会话的汇总视图应回 200（已修复或干净主干）；
# 缺陷下服务端运行时崩溃并关闭连接，http_code 为 000。
MANIFEST_CODE=$(curl -s -o /dev/null -m 8 -w "%{http_code}" "${BASE}/v1/manifest?id=${SID}")

echo "[EXPECT] /v1/manifest 200 (no crash on incomplete session)"
echo "[ACTUAL] /v1/manifest http_code = ${MANIFEST_CODE}"

# 000 = 服务端崩溃关连接（缺陷复现）-> exit 1
# 200 = 已修复 -> exit 0
# 404 = 干净主干无该入口 -> exit 0
# 其它 = 环境/启动异常 -> exit 2
if [ "${MANIFEST_CODE}" = "000" ]; then
  exit 1
fi
if [ "${MANIFEST_CODE}" = "200" ] || [ "${MANIFEST_CODE}" = "404" ]; then
  exit 0
fi
exit 2
