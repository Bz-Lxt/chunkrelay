#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-3-$$"
BASE="http://127.0.0.1:18125"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。构建/启动失败必须 exit 2，不能当成 bug 复现。
# 镜像必须是官方多架构（golang / alpine 等），禁止 --platform linux/amd64 或 linux/arm64。
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait >/dev/null 2>&1; then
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

# 段2 走容器对外入口复现：上传 5 个内容互异的对象，每个走 开启→写片→拼合。
# 禁止 go test、禁止宿主 go build / go run、禁止读隐藏判据。
uploaded=0
for i in 1 2 3 4 5; do
  body="body-for-object-${i}"
  size="${#body}"
  up="$(curl -s --max-time 10 -X POST "$BASE/v1/uploads" \
    -H 'Content-Type: application/json' \
    -d "{\"name\":\"o${i}\",\"size\":${size}}" || true)"
  id="$(printf '%s' "$up" | grep -oE '"id":"[^"]+"' | head -n1 | sed 's/"id":"//; s/"$//')"
  if [ -z "$id" ]; then
    echo "[EXPECT] POST /v1/uploads returns a session id"
    echo "[ACTUAL] upload $i response: $up"
    exit 2
  fi
  rc="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 \
    -X POST "$BASE/v1/parts?id=${id}&index=0" --data-binary "$body" || true)"
  if [ "$rc" != "201" ]; then
    echo "[EXPECT] POST /v1/parts -> 201"
    echo "[ACTUAL] part $i http=$rc"
    exit 2
  fi
  rc="$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 \
    -X POST "$BASE/v1/complete?id=${id}" || true)"
  if [ "$rc" != "200" ]; then
    echo "[EXPECT] POST /v1/complete -> 200"
    echo "[ACTUAL] complete $i http=$rc"
    exit 2
  fi
  uploaded=$((uploaded + 1))
done

if [ "$uploaded" -ne 5 ]; then
  echo "[EXPECT] 5 objects uploaded"
  echo "[ACTUAL] uploaded=$uploaded"
  exit 2
fi

# 段3 对外部可观测量断言：按 limit=3 取对象索引，应返回最近 3 个对象。
list="$(curl -s --max-time 10 "$BASE/v1/objects?limit=3" || true)"
count="$(printf '%s' "$list" | grep -oE '"digest":"' | wc -l | tr -d ' ')"
if [ -z "$count" ] || [ "$count" = "0" ]; then
  count="$(printf '%s' "$list" | grep -oE '"origin":"' | wc -l | tr -d ' ')"
fi

echo "[EXPECT] GET /v1/objects?limit=3 -> 3 objects"
echo "[ACTUAL] GET /v1/objects?limit=3 -> ${count:-0} objects (body: ${list:-<empty>})"

# 解析不到任何对象说明响应异常，判环境失败，不能当成 bug 复现。
if [ -z "$count" ] || [ "$count" = "0" ]; then
  exit 2
fi

# 复现到 bug（返回的比请求的 limit 少 1） -> exit 1
# 未复现（已修复或 main 干净，恰好返回 limit 个） -> exit 0
# 环境/构建/启动失败走段1的 exit 2。
if [ "$count" = "3" ]; then
  exit 0
fi
exit 1
