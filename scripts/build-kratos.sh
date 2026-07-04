#!/bin/bash
set -e

echo "🔨 Building OneAuth Go Service..."

# 下载依赖
echo "📦 Downloading Go modules..."
go mod download

# 构建二进制文件
echo "🏗️  Building..."
go build -o bin/one-auth -ldflags="-s -w" cmd/one-auth/main.go

echo "✅ OneAuth build complete! Binary: bin/one-auth"
ls -lh bin/one-auth 2>/dev/null || ls -lh bin/one-auth.exe 2>/dev/null || echo "Binary created"
