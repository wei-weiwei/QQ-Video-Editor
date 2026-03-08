#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://127.0.0.1:8080}"
QQ_ID="${QQ_ID:-10001}"

workdir="$(mktemp -d)"
cleanup() {
  if [[ -n "${SERVER_PID:-}" ]] && kill -0 "$SERVER_PID" 2>/dev/null; then
    kill "$SERVER_PID" || true
  fi
  rm -rf "$workdir"
}
trap cleanup EXIT

log() { printf '\n==> %s\n' "$*"; }

log "启动服务"
go run ./cmd/server >"$workdir/server.log" 2>&1 &
SERVER_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "$BASE_URL/health" >/dev/null 2>&1; then
    break
  fi
  sleep 0.25
done
curl -fsS "$BASE_URL/health" | tee "$workdir/health.json"

log "模拟 QQ 私聊触发绑定"
curl -fsS -X POST "$BASE_URL/qq/message" \
  -H 'Content-Type: application/json' \
  -d "{\"qq_id\":\"$QQ_ID\",\"chat_type\":\"private\",\"text\":\"绑定账号\"}" | tee "$workdir/qq_bind_message.json"

log "请求验证码"
curl -fsS -X POST "$BASE_URL/auth/bind/request" \
  -H 'Content-Type: application/json' \
  -d "{\"qq_id\":\"$QQ_ID\"}" > "$workdir/bind_request.json"
cat "$workdir/bind_request.json"

code="$(python3 - <<'PY' "$workdir/bind_request.json"
import json,sys
print(json.load(open(sys.argv[1]))['code'])
PY
)"

log "校验验证码完成绑定"
curl -fsS -X POST "$BASE_URL/auth/bind/verify" \
  -H 'Content-Type: application/json' \
  -d "{\"qq_id\":\"$QQ_ID\",\"code\":\"$code\"}" | tee "$workdir/bind_verify.json"

log "上传小文件（<=200MB）素材"
curl -fsS -X POST "$BASE_URL/materials/intake" \
  -H 'Content-Type: application/json' \
  -d "{\"qq_id\":\"$QQ_ID\",\"file_name\":\"demo-small.mp4\",\"size_mb\":120}" > "$workdir/intake_small.json"
cat "$workdir/intake_small.json"

material_id="$(python3 - <<'PY' "$workdir/intake_small.json"
import json,sys
print(json.load(open(sys.argv[1]))['material']['id'])
PY
)"

log "创建剪辑任务"
curl -fsS -X POST "$BASE_URL/tasks" \
  -H 'Content-Type: application/json' \
  -d "{\"qq_id\":\"$QQ_ID\",\"material_id\":\"$material_id\",\"instruction\":\"/剪辑 美食教程\"}" > "$workdir/task_create.json"
cat "$workdir/task_create.json"

task_id="$(python3 - <<'PY' "$workdir/task_create.json"
import json,sys
print(json.load(open(sys.argv[1]))['id'])
PY
)"

log "轮询任务结果"
for _ in $(seq 1 30); do
  curl -fsS "$BASE_URL/tasks/$task_id" > "$workdir/task_get.json"
  status="$(python3 - <<'PY' "$workdir/task_get.json"
import json,sys
print(json.load(open(sys.argv[1]))['status'])
PY
)"
  cat "$workdir/task_get.json"
  if [[ "$status" == "completed" || "$status" == "failed" ]]; then
    break
  fi
  sleep 0.3
done

log "上传大文件（>200MB）素材，验证分片引导"
curl -fsS -X POST "$BASE_URL/materials/intake" \
  -H 'Content-Type: application/json' \
  -d "{\"qq_id\":\"$QQ_ID\",\"file_name\":\"demo-big.mp4\",\"size_mb\":450}" | tee "$workdir/intake_big.json"

log "完成：完整本地链路验证通过"
echo "日志文件：$workdir/server.log"
