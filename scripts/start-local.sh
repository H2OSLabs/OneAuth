#!/bin/bash
# OneAuth 本地启动脚本（无 Docker）

set -e

echo "=================================="
echo "OneAuth + Hydra 本地测试启动"
echo "=================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
GRAY='\033[0;37m'
NC='\033[0m' # No Color

# 检查 PostgreSQL
echo -e "\n${YELLOW}[1/6] 检查 PostgreSQL...${NC}"
export PGPASSWORD="postgres"
if psql -U postgres -h localhost -d kratos -c "SELECT 1;" >/dev/null 2>&1; then
    echo -e "${GREEN}✅ PostgreSQL 运行正常${NC}"
else
    echo -e "${RED}❌ PostgreSQL 未运行或数据库不存在${NC}"
    echo -e "${YELLOW}尝试创建数据库...${NC}"
    if psql -U postgres -h localhost -c "CREATE DATABASE kratos;" >/dev/null 2>&1; then
        echo -e "${GREEN}✅ 数据库创建成功${NC}"
    else
        echo -e "${RED}❌ 数据库创建失败${NC}"
        echo -e "${YELLOW}请检查 PostgreSQL 是否运行：${NC}"
        echo -e "${GRAY}  用户: postgres${NC}"
        echo -e "${GRAY}  密码: postgres${NC}"
        echo -e "${GRAY}  端口: 5432${NC}"
        exit 1
    fi
fi

# 检查 Kratos
echo -e "\n${YELLOW}[2/6] 检查 Kratos...${NC}"
KRATOS_CMD=""
if [ -f "bin/kratos" ]; then
    KRATOS_CMD="./bin/kratos"
elif command -v kratos >/dev/null 2>&1; then
    KRATOS_CMD="kratos"
fi

if [ -z "$KRATOS_CMD" ]; then
    echo -e "${RED}❌ 未找到 Kratos${NC}"
    echo -e "${YELLOW}请下载 Kratos: https://github.com/ory/kratos/releases/latest${NC}"
    echo -e "${YELLOW}将 kratos 放到 bin/ 目录${NC}"
    exit 1
fi
echo -e "${GREEN}✅ Kratos 已安装${NC}"

# 检查 Hydra
echo -e "\n${YELLOW}[3/6] 检查 Hydra...${NC}"
HYDRA_CMD=""
if [ -f "bin/hydra" ]; then
    HYDRA_CMD="./bin/hydra"
elif [ -f "bin/hydra.exe" ]; then
    HYDRA_CMD="./bin/hydra.exe"
elif command -v hydra >/dev/null 2>&1; then
    HYDRA_CMD="hydra"
fi

if [ -z "$HYDRA_CMD" ]; then
    echo -e "${RED}❌ 未找到 Hydra${NC}"
    echo -e "${YELLOW}请下载 Hydra: https://github.com/ory/hydra/releases/latest${NC}"
    echo -e "${YELLOW}将 hydra 放到 bin/ 目录${NC}"
    exit 1
fi
echo -e "${GREEN}✅ Hydra 已安装${NC}"

# 初始化数据库
echo -e "\n${YELLOW}[4/6] 初始化数据库...${NC}"

# Kratos 数据库迁移
echo -e "${GRAY}  - Kratos 数据库...${NC}"
export DSN="postgres://postgres:postgres@localhost:5432/kratos?sslmode=disable"
echo -e "${GRAY}    运行: $KRATOS_CMD migrate sql -e --yes --config kratos/kratos.local.yml${NC}"
# 将迁移输出同时写到日志，便于诊断
mkdir -p logs
set +e
$KRATOS_CMD migrate sql -e --yes --config kratos/kratos.local.yml 2>&1 | tee logs/kratos-migrate.log
KRATOS_MIGRATE_EXIT=${PIPESTATUS[0]}
set -e

if [ $KRATOS_MIGRATE_EXIT -ne 0 ]; then
    echo -e "${RED}❌ Kratos 数据库迁移失败${NC}"
    echo -e "${GRAY}查看日志: logs/kratos-migrate.log${NC}"
    tail -n 50 logs/kratos-migrate.log || true
    exit 1
fi

# Hydra 数据库迁移
echo -e "${GRAY}  - Hydra 数据库...${NC}"

# 检查并创建 hydra 数据库
if psql -U postgres -h localhost -d hydra -c "SELECT 1;" >/dev/null 2>&1; then
    echo -e "${GRAY}    hydra 数据库已存在${NC}"
else
    echo -e "${YELLOW}    hydra 数据库不存在，尝试创建...${NC}"
    if psql -U postgres -h localhost -c "CREATE DATABASE hydra;" >/dev/null 2>&1; then
        echo -e "${GREEN}    ✅ hydra 数据库创建成功${NC}"
    else
        echo -e "${RED}    ❌ hydra 数据库创建失败${NC}"
        exit 1
    fi
fi

export DSN="postgres://postgres:postgres@localhost:5432/hydra?sslmode=disable"
echo -e "${GRAY}    运行: $HYDRA_CMD migrate sql -e --yes --config hydra/hydra.local.yml${NC}"
set +e
$HYDRA_CMD migrate sql -e --yes --config hydra/hydra.local.yml 2>&1 | tee logs/hydra-migrate.log
HYDRA_MIGRATE_EXIT=${PIPESTATUS[0]}
set -e

if [ $HYDRA_MIGRATE_EXIT -ne 0 ]; then
    echo -e "${RED}❌ Hydra 数据库迁移失败${NC}"
    echo -e "${GRAY}查看日志: logs/hydra-migrate.log${NC}"
    tail -n 50 logs/hydra-migrate.log || true
    exit 1
fi
echo -e "${GREEN}✅ 数据库初始化完成${NC}"

# 启动 Kratos 和 Hydra
echo -e "\n${YELLOW}[5/6] 启动 Kratos 和 Hydra...${NC}"
export LOG_LEVEL="info"

# 创建日志目录
mkdir -p logs

# 启动 Kratos
echo -e "${GRAY}  - 启动 Kratos...${NC}"
KRATOS_LOG="logs/kratos.log"
export DSN="postgres://postgres:postgres@localhost:5432/kratos?sslmode=disable"
$KRATOS_CMD serve all --config kratos/kratos.local.yml --dev --watch-courier >$KRATOS_LOG 2>&1 &
KRATOS_PID=$!
echo -e "${GRAY}    Kratos PID: $KRATOS_PID${NC}"

# 等待 Kratos 启动
KRATOS_READY=false
echo -n "${GRAY}    等待 Kratos 启动"
for i in {1..15}; do
    sleep 1
    if curl --noproxy "*" -s http://127.0.0.1:4433/health/ready >/dev/null 2>&1; then
        KRATOS_READY=true
        break
    fi
    echo -n "."
done
echo -e "${NC}"

if [ "$KRATOS_READY" = false ]; then
    echo -e "${RED}❌ Kratos 启动超时${NC}"
    echo -e "${GRAY}查看日志: cat $KRATOS_LOG${NC}"
    echo -e "${GRAY}最后 10 行日志:${NC}"
    tail -n 10 $KRATOS_LOG
    
    echo -e "${YELLOW}尝试手动检查连接:${NC}"
    curl --noproxy "*" -v http://127.0.0.1:4433/health/ready || true

    kill $KRATOS_PID 2>/dev/null
    exit 1
fi
echo -e "${GREEN}  ✅ Kratos 已启动 (PID: $KRATOS_PID)${NC}"
echo -e "${GRAY}     http://127.0.0.1:4433 (Public API)${NC}"
echo -e "${GRAY}     http://127.0.0.1:4434 (Admin API)${NC}"
echo -e "${GRAY}     日志文件: $KRATOS_LOG${NC}"

# 启动 Hydra
echo -e "${GRAY}  - 启动 Hydra...${NC}"
HYDRA_LOG="logs/hydra.log"
export DSN="postgres://postgres:postgres@localhost:5432/hydra?sslmode=disable"
$HYDRA_CMD serve all --config hydra/hydra.local.yml --dev >$HYDRA_LOG 2>&1 &
HYDRA_PID=$!
echo -e "${GRAY}    Hydra PID: $HYDRA_PID${NC}"

# 等待 Hydra 启动
HYDRA_READY=false
echo -n "${GRAY}    等待 Hydra 启动"
for i in {1..15}; do
    sleep 1
    if curl --noproxy "*" -s http://127.0.0.1:4444/health/ready >/dev/null 2>&1; then
        HYDRA_READY=true
        break
    fi
    echo -n "."
done
echo -e "${NC}"

if [ "$HYDRA_READY" = false ]; then
    echo -e "${RED}❌ Hydra 启动超时${NC}"
    echo -e "${GRAY}查看日志: cat $HYDRA_LOG${NC}"
    echo -e "${GRAY}最后 10 行日志:${NC}"
    tail -n 10 $HYDRA_LOG

    echo -e "${YELLOW}尝试手动检查连接:${NC}"
    curl --noproxy "*" -v http://127.0.0.1:4444/health/ready || true

    kill $KRATOS_PID 2>/dev/null
    kill $HYDRA_PID 2>/dev/null
    exit 1
fi
echo -e "${GREEN}  ✅ Hydra 已启动 (PID: $HYDRA_PID)${NC}"
echo -e "${GRAY}     http://127.0.0.1:4444 (Public API)${NC}"
echo -e "${GRAY}     http://127.0.0.1:4445 (Admin API)${NC}"
echo -e "${GRAY}     日志文件: $HYDRA_LOG${NC}"

# 启动 OneAuth
echo -e "\n${YELLOW}[6/6] 启动 OneAuth...${NC}"

# 加载环境变量
# 注意: 不能用 `IFS='=' read -r key value` — 当 value 末尾本身含 "="(例如
# base64 padding KEK = "...oB4=")时,bash 会把末尾 "=" 当 IFS 吞掉,导致
# value 少一字符。改用整行读取 + 参数扩展手动按首个 "=" 切分。
if [ -f ".env.local" ]; then
    echo -e "${GRAY}加载 .env.local...${NC}"
    while IFS= read -r line || [ -n "$line" ]; do
        # 跳过注释和空行
        [[ "$line" =~ ^[[:space:]]*# ]] && continue
        [[ -z "$line" ]] && continue
        # 行里必须有 "="
        [[ "$line" != *"="* ]] && continue
        # 按首个 "=" 切分,保留 value 末尾任何 "="(base64 padding 等)
        key="${line%%=*}"
        value="${line#*=}"
        # trim key 两端空白
        key="${key#"${key%%[![:space:]]*}"}"
        key="${key%"${key##*[![:space:]]}"}"
        # 验证 key 是有效变量名(字母/数字/下划线,不能以数字开头)
        [[ ! "$key" =~ ^[a-zA-Z_][a-zA-Z0-9_]*$ ]] && continue
        # 去掉 value 两端的引号(如果整体被包裹)
        if [[ "$value" =~ ^\".*\"$ ]] || [[ "$value" =~ ^\'.*\'$ ]]; then
            value="${value:1:${#value}-2}"
        fi
        export "$key=$value"
    done < ".env.local"
elif [ -f ".env" ]; then
    echo -e "${GRAY}加载 .env...${NC}"
    set -a
    source .env
    set +a
fi

# 设置关键环境变量
export API_ADDR=":8080"
export WEB_ADDR=":8081"
export KRATOS_PUBLIC_URL="http://127.0.0.1:4433"
export KRATOS_ADMIN_URL="http://127.0.0.1:4434"
export HYDRA_PUBLIC_URL="http://127.0.0.1:4444"
export HYDRA_ADMIN_URL="http://127.0.0.1:4445"

# 检测二进制文件
echo -e "${GRAY}检查 OneAuth 二进制文件...${NC}"
ONE_AUTH_BIN=""
if [ -f "bin/one-auth.exe" ]; then
    ONE_AUTH_BIN="./bin/one-auth.exe"
elif [ -f "bin/one-auth" ]; then
    ONE_AUTH_BIN="./bin/one-auth"
fi

if [ -z "$ONE_AUTH_BIN" ]; then
    echo -e "${RED}❌ 未找到 OneAuth 二进制文件${NC}"
    echo -e "${YELLOW}请先运行编译脚本：${NC}"
    echo -e "${GRAY}  ./scripts/build-all.sh${NC}"
    kill $KRATOS_PID 2>/dev/null
    exit 1
fi

echo -e "${GREEN}✅ OneAuth 准备启动${NC}"
echo -e "${GRAY}   Binary: $ONE_AUTH_BIN${NC}"
echo -e "${GRAY}   http://localhost:8080 (API)${NC}"
echo -e "${GRAY}   http://localhost:8081 (Web)${NC}"
echo -e "\n${CYAN}==================================${NC}"
echo -e "${GREEN}所有服务运行中！${NC}"
echo -e "${CYAN}==================================${NC}"
echo -e "${CYAN}Kratos:   http://localhost:4433${NC}"
echo -e "${CYAN}Hydra:    http://localhost:4444${NC}"
echo -e "${CYAN}OneAuth: http://localhost:8081${NC}"
echo -e "${CYAN}==================================${NC}"
echo -e "${YELLOW}按 Ctrl+C 停止${NC}"

# 清理函数
cleanup() {
    echo -e "\n${YELLOW}正在停止服务...${NC}"
    kill $KRATOS_PID 2>/dev/null
    kill $HYDRA_PID 2>/dev/null
    echo -e "${GREEN}✅ 已停止${NC}"
    exit 0
}

# 捕获 Ctrl+C
trap cleanup INT TERM

# 运行 OneAuth（阻塞）
$ONE_AUTH_BIN
