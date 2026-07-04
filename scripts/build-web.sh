#!/bin/bash
set -e

echo "🔨 Building Web Frontend..."

cd web

# 安装依赖（如果需要）
if [ ! -d "node_modules" ]; then
    echo "📦 Installing dependencies..."
    npm install
fi

# 构建前端
echo "🏗️  Building..."
npm run build

echo "✅ Web build complete! Output: cmd/one-auth/embed/dist/"
