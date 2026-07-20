#!/bin/bash
set -e

echo "=== 构建前端 ==="
cd frontend
npm run build

echo "=== 复制前端静态文件到后端 ==="
mkdir -p ../backend/cmd/server/webui
cp -r dist/* ../backend/cmd/server/webui/

echo "=== 构建后端二进制 ==="
cd ../backend
go build -o megate cmd/server/main.go

echo "=== 完成 ==="
echo "输出: backend/megate"
