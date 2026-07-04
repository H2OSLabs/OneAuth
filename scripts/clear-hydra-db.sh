#!/bin/bash
# 清空 Hydra 数据库

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
GRAY='\033[0;37m'
NC='\033[0m'

echo -e "${CYAN}==================================${NC}"
echo -e "${CYAN}清空 Hydra 数据库${NC}"
echo -e "${CYAN}==================================${NC}"

echo -e "\n${YELLOW}⚠️  警告: 此操作将删除所有 Hydra 数据！${NC}"
read -p "确认继续？(yes/no): " confirm

if [ "$confirm" != "yes" ]; then
    echo -e "${GRAY}已取消${NC}"
    exit 0
fi

echo -e "\n${YELLOW}正在清空数据库...${NC}"

# 删除并重建数据库
export PGPASSWORD="postgres"
psql -U postgres -h localhost -c "DROP DATABASE IF EXISTS hydra;" >/dev/null 2>&1
psql -U postgres -h localhost -c "CREATE DATABASE hydra;" >/dev/null 2>&1

echo -e "${GREEN}✅ 数据库已清空${NC}"

# 重新运行迁移
echo -e "\n${YELLOW}正在重新初始化数据库...${NC}"
export DSN="postgres://postgres:postgres@localhost:5432/hydra?sslmode=disable"

if [ -f "bin/hydra" ]; then
    ./bin/hydra migrate sql -e --yes --config hydra/hydra.local.yml >/dev/null 2>&1
elif [ -f "bin/hydra.exe" ]; then
    ./bin/hydra.exe migrate sql -e --yes --config hydra/hydra.local.yml >/dev/null 2>&1
else
    hydra migrate sql -e --yes --config hydra/hydra.local.yml >/dev/null 2>&1
fi

echo -e "${GREEN}✅ 数据库初始化完成${NC}"
echo -e "\n${CYAN}现在可以重新启动服务了${NC}"
