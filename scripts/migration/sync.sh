#!/bin/bash
#
# Backend 用户同步到 Kratos 的便捷脚本
#
# 用法:
#   ./scripts/migration/sync.sh          # 正式执行
#   ./scripts/migration/sync.sh --dry-run  # 模拟运行
#

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

cd "$PROJECT_ROOT"

# 检查依赖
if ! command -v tsx &> /dev/null; then
    echo "❌ tsx 未安装，正在安装..."
    npm install -g tsx
fi

# 检查 node_modules
if [ ! -d "node_modules" ]; then
    echo "📦 安装项目依赖..."
    npm install
fi

# 检查必需的包
if [ ! -d "node_modules/pg" ] || [ ! -d "node_modules/@ory/kratos-client" ]; then
    echo "📦 安装迁移脚本依赖..."
    npm install pg @ory/kratos-client dotenv
fi

# 设置模拟运行模式
if [ "$1" == "--dry-run" ]; then
    export DRY_RUN=true
    echo "🔍 模拟运行模式"
else
    export DRY_RUN=false
    echo "⚡ 正式执行模式"
    echo "⚠️  将实际修改数据库！按 Ctrl+C 取消..."
    sleep 3
fi

# 运行同步脚本
tsx scripts/migration/sync-backend-users-to-kratos.ts
