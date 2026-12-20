#!/usr/bin/env bash
set -e
cd "$(dirname "$0")"
mkdir -p data
export OJ_JWT_SECRET="${OJ_JWT_SECRET:-local-oj-dev-secret-change-me}"
echo "启动 FS OJ 后端 http://127.0.0.1:8080  接口前缀 /api/v1"
echo "演示账号 admin/admin123 、 demo/123456"
if [ -x ./oj-backend ]; then exec ./oj-backend; else exec go run .; fi
