#!/bin/bash
# OneAuth 环境诊断脚本

echo "=================================="
echo "OneAuth 环境诊断"
echo "=================================="

# 颜色
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

check_pass() {
    echo -e "${GREEN}✅ $1${NC}"
}

check_fail() {
    echo -e "${RED}❌ $1${NC}"
}

check_warn() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

echo ""
echo "1. 检查 Go"
if command -v go >/dev/null 2>&1; then
    GO_VERSION=$(go version)
    check_pass "Go 已安装: $GO_VERSION"
else
    check_fail "Go 未安装"
fi

echo ""
echo "2. 检查 Node.js"
if command -v node >/dev/null 2>&1; then
    NODE_VERSION=$(node --version)
    check_pass "Node.js 已安装: $NODE_VERSION"
else
    check_fail "Node.js 未安装"
fi

echo ""
echo "3. 检查 PostgreSQL"
if command -v psql >/dev/null 2>&1; then
    PSQL_VERSION=$(psql --version)
    check_pass "PostgreSQL 已安装: $PSQL_VERSION"
    
    # 测试连接
    if psql -U kratos -d kratos -c "SELECT 1;" >/dev/null 2>&1; then
        check_pass "数据库连接正常"
    else
        check_fail "数据库连接失败（用户: kratos, 数据库: kratos）"
    fi
else
    check_fail "PostgreSQL 未安装"
fi

echo ""
echo "4. 检查 Kratos"
KRATOS_FOUND=false
if [ -f "bin/kratos" ]; then
    check_pass "Kratos 在 bin/kratos"
    KRATOS_CMD="./bin/kratos"
    KRATOS_FOUND=true
elif command -v kratos >/dev/null 2>&1; then
    check_pass "Kratos 在系统 PATH"
    KRATOS_CMD="kratos"
    KRATOS_FOUND=true
else
    check_fail "Kratos 未安装"
    echo "  下载: https://github.com/ory/kratos/releases"
fi

if [ "$KRATOS_FOUND" = true ]; then
    KRATOS_VERSION=$($KRATOS_CMD version 2>&1 | head -n 1)
    echo "  版本: $KRATOS_VERSION"
fi

echo ""
echo "5. 检查项目结构"
REQUIRED_DIRS=(
    "cmd/one-auth"
    "internal/config"
    "internal/sms"
    "internal/kratos"
    "internal/server"
    "kratos"
    "web"
)

for dir in "${REQUIRED_DIRS[@]}"; do
    if [ -d "$dir" ]; then
        check_pass "$dir/"
    else
        check_fail "$dir/ 不存在"
    fi
done

echo ""
echo "6. 检查关键文件"
REQUIRED_FILES=(
    "cmd/one-auth/main.go"
    "go.mod"
    "kratos/kratos.yml"
    "kratos/identity.schema.json"
)

for file in "${REQUIRED_FILES[@]}"; do
    if [ -f "$file" ]; then
        check_pass "$file"
    else
        check_fail "$file 不存在"
    fi
done

echo ""
echo "7. 检查环境变量配置"
if [ -f ".env.local" ]; then
    check_pass ".env.local 存在"
    
    # 检查必需的环境变量
    if grep -q "SMS_ACCESS_KEY_ID" .env.local && \
       grep -q "SMS_ACCESS_KEY_SECRET" .env.local; then
        check_pass "SMS 配置存在"
    else
        check_warn "SMS 配置可能不完整"
    fi
elif [ -f ".env" ]; then
    check_warn ".env 存在（推荐使用 .env.local）"
else
    check_warn "未找到 .env.local 或 .env"
    echo "  运行: cp .env.example .env.local"
fi

echo ""
echo "8. 检查端口占用"
PORTS=(4433 4434 8080 8081)
for port in "${PORTS[@]}"; do
    if lsof -i :$port >/dev/null 2>&1; then
        check_warn "端口 $port 已被占用"
        lsof -i :$port | tail -n +2
    else
        check_pass "端口 $port 可用"
    fi
done

echo ""
echo "9. 检查编译状态"
if [ -f "bin/one-auth" ]; then
    FILE_SIZE=$(ls -lh bin/one-auth | awk '{print $5}')
    FILE_TIME=$(ls -l bin/one-auth | awk '{print $6, $7, $8}')
    check_pass "已编译: bin/one-auth ($FILE_SIZE, $FILE_TIME)"
else
    check_warn "未编译，首次运行时会自动编译"
fi

echo ""
echo "=================================="
echo "诊断完成"
echo "=================================="
echo ""
echo "建议操作:"
echo "1. 如有失败项，请先解决"
echo "2. 如有警告项，建议检查"
echo "3. 运行测试: ./scripts/test-kratos-migrate.sh"
echo "4. 启动服务: ./scripts/start-local.sh"
