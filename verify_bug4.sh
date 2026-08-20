#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-4-$$"
PORT="${PORT:-18125}"
BASE="http://127.0.0.1:${PORT}"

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

# 健康探针：up --wait 已通过 healthcheck，这里再确认对外可达，否则判环境失败。
code="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$BASE/health" || true)"
if [ "$code" != "200" ]; then
  echo "[EXPECT] health endpoint returns 200"
  echo "[ACTUAL] health endpoint returned $code"
  exit 2
fi

# 段2 走容器对外入口复现：读取一个从未落盘的内容寻址对象。
# 禁止 go test、禁止宿主 go build / go run、禁止读隐藏判据。
code="$(curl -s -o /tmp/bug4_body -w '%{http_code}' --max-time 10 "$BASE/v1/objects/deadbeef" || true)"

# 段3 对外部可观测量断言：不存在的对象应回 404，而非 500。
echo "[EXPECT] GET /v1/objects/deadbeef -> 404"
echo "[ACTUAL] GET /v1/objects/deadbeef -> $code (body: $(cat /tmp/bug4_body 2>/dev/null))"

# 解析不到状态码说明响应异常，判环境失败，不能当成 bug 复现。
if [ -z "$code" ]; then
  exit 2
fi

# 复现到 bug（不存在的对象被升级成 500 服务端故障） -> exit 1
# 未复现（已修复或 main 干净，回 404） -> exit 0
# 环境/构建/启动失败走段1的 exit 2。
if [ "$code" = "404" ]; then
  exit 0
fi
exit 1
