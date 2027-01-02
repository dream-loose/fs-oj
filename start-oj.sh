#!/usr/bin/env bash
# Linux / macOS / WSL2 一键启动：前端由后端直接托管，不需要 Node
set -e
cd "$(dirname "$0")"

export OJ_ADDR="${OJ_ADDR:-127.0.0.1:8080}"
export OJ_DB="${OJ_DB:-data/oj.db}"
export OJ_UPLOAD_DIR="${OJ_UPLOAD_DIR:-data/uploads}"
export OJ_WEB_DIR="${OJ_WEB_DIR:-web/dist}"
export OJ_JUDGE_MODE="${OJ_JUDGE_MODE:-native}"
export OJ_WORKERS="${OJ_WORKERS:-2}"
mkdir -p data

if [ ! -x server/oj-backend ]; then
  echo "server/oj-backend 不存在或没有执行权限：chmod +x server/oj-backend"
  exit 1
fi
if [ ! -f web/dist/index.html ]; then
  echo "web/dist 不完整，前端目录缺失"
  exit 1
fi
if [ "$OJ_JUDGE_MODE" = "native" ] && ! command -v "${OJ_CPP_COMPILER:-g++}" >/dev/null; then
  echo "[提示] 找不到 g++，判题会失败（页面能正常用）。"
  echo "       装：sudo apt install g++   或   OJ_JUDGE_MODE=native ./start-oj.sh"
fi

echo "启动 http://$OJ_ADDR   判题模式 $OJ_JUDGE_MODE   Ctrl+C 停止"
exec ./server/oj-backend
