#!/bin/bash
# 本地构建脚本 - OneAuth
# 用于开发环境本地编译

set -e  # 遇到错误立即退出

echo "============================================"
echo "OneAuth 本地构建脚本"
echo "============================================"

# 项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$PROJECT_ROOT"

echo "项目目录: $PROJECT_ROOT"

# ============================================
# Step 1: 构建前端
# ============================================
echo ""
echo "[1/3] 构建前端..."
cd web

if [ ! -d "node_modules" ]; then
    echo "首次运行，安装前端依赖..."
    npm install --legacy-peer-deps
fi

echo "运行前端构建..."
npm run build

# Vite 直接输出到 cmd/one-auth/embed/dist，不需要检查 web/dist
echo "✅ 前端构建成功"

# ============================================
# Step 2: 检查前端产物
# ============================================
echo ""
echo "[2/3] 检查前端产物..."
cd "$PROJECT_ROOT"

EMBED_DIR="cmd/one-auth/embed/dist"

if [ ! -d "$EMBED_DIR" ] || [ ! -f "$EMBED_DIR/index.html" ]; then
    echo "❌ 前端产物未找到，请确保 vite.config.ts 输出到 $EMBED_DIR"
    exit 1
fi

echo "✅ 前端文件位于 $EMBED_DIR"

# ============================================
# Step 3: 编译 Go 后端
# ============================================
echo ""
echo "[3/3] 编译 Go 后端..."

# 确保依赖已下载
go mod tidy

# 编译（根据操作系统自动添加 .exe 扩展名）
echo "正在编译 OneAuth..."
go build -ldflags="-w -s" -o bin/one-auth cmd/one-auth/main.go

# 检查二进制文件
BINARY=""
if [ -f "bin/one-auth.exe" ]; then
    BINARY="bin/one-auth.exe"
elif [ -f "bin/one-auth" ]; then
    BINARY="bin/one-auth"
else
    echo "❌ Go 编译失败：未找到二进制文件"
    exit 1
fi

echo "✅ Go 编译成功: $BINARY"

# ============================================
# 完成
# ============================================
echo ""
echo "============================================"
echo "✅ 构建完成！"
echo "============================================"
echo "OneAuth 二进制: bin/one-auth"
echo ""
echo "运行方式："
echo "  export SMS_ACCESS_KEY_ID=your_key"
echo "  export SMS_ACCESS_KEY_SECRET=your_secret"
echo "  export KRATOS_PUBLIC_URL=http://localhost:4433"
echo "  export KRATOS_ADMIN_URL=http://localhost:4434"
echo "  ./bin/one-auth"
echo ""
