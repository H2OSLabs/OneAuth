#!/bin/bash

# Hydra OAuth2 客户端自动配置脚本
# 用途: 在 Hydra 中创建 OneAuth 管理客户端，并更新 .env 配置

set -e

echo "╔════════════════════════════════════════════════════════════╗"
echo "║       Hydra OAuth2 客户端自动配置工具                      ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 切换到正确的目录
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
DEPLOY_DIR="$(dirname "$SCRIPT_DIR")"
cd "$DEPLOY_DIR"

echo "工作目录: $DEPLOY_DIR"
echo ""

# 检查 Hydra 容器是否运行
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "1. 检查 Hydra 服务状态"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

if ! docker compose ps hydra | grep -q "Up"; then
    echo -e "${RED}✗${NC} Hydra 容器未运行"
    echo ""
    echo "请先启动 Hydra 服务:"
    echo "  ${YELLOW}docker compose up -d hydra${NC}"
    exit 1
fi

echo -e "${GREEN}✓${NC} Hydra 容器运行中"
echo ""

# 等待 Hydra 就绪
echo "等待 Hydra 就绪..."
for i in {1..30}; do
    if docker compose exec -T hydra wget -q -O- http://localhost:4444/health/ready 2>/dev/null | grep -q "ok"; then
        echo -e "${GREEN}✓${NC} Hydra 已就绪"
        break
    fi
    echo -n "."
    sleep 2
    if [ $i -eq 30 ]; then
        echo ""
        echo -e "${RED}✗${NC} Hydra 就绪超时"
        exit 1
    fi
done
echo ""

# 配置参数
CLIENT_ID="${HYDRA_ADMIN_CLIENT_ID:-oneauth-admin}"
CLIENT_NAME="OneAuth Admin Client"
GRANT_TYPES="client_credentials"
SCOPE="hydra.admin"
TOKEN_ENDPOINT_AUTH_METHOD="client_secret_post"

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "2. 检查客户端是否已存在"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 检查客户端是否已存在
if docker compose exec -T hydra hydra get client "$CLIENT_ID" --endpoint http://localhost:4445 > /dev/null 2>&1; then
    echo -e "${YELLOW}!${NC} 客户端 ${BLUE}$CLIENT_ID${NC} 已存在"
    echo ""

    read -p "是否删除并重新创建? (yes/no): " recreate
    if [ "$recreate" = "yes" ]; then
        echo ""
        echo "删除现有客户端..."
        docker compose exec -T hydra hydra delete client "$CLIENT_ID" --endpoint http://localhost:4445
        echo -e "${GREEN}✓${NC} 客户端已删除"
        echo ""
    else
        echo ""
        echo "保留现有客户端，尝试获取其配置..."

        # 获取现有客户端信息
        existing_client=$(docker compose exec -T hydra hydra get client "$CLIENT_ID" --endpoint http://localhost:4445 2>/dev/null)

        if [ $? -eq 0 ]; then
            echo -e "${GREEN}✓${NC} 成功获取现有客户端信息"
            echo ""
            echo -e "${YELLOW}注意: 无法获取现有 client_secret，因为 Hydra 不返回已存储的密钥${NC}"
            echo ""
            echo "你有两个选择:"
            echo "  1. 删除并重新创建客户端（推荐）"
            echo "  2. 手动在 .env 中配置现有的 client_secret"
            echo ""
            exit 0
        else
            echo -e "${RED}✗${NC} 无法获取客户端信息"
            exit 1
        fi
    fi
else
    echo -e "${GREEN}✓${NC} 客户端不存在，将创建新客户端"
    echo ""
fi

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "3. 创建 OAuth2 客户端"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

echo "客户端配置:"
echo "  Client ID: ${BLUE}$CLIENT_ID${NC}"
echo "  Client Name: $CLIENT_NAME"
echo "  Grant Types: $GRANT_TYPES"
echo "  Scope: ${BLUE}$SCOPE${NC}"
echo "  Token Endpoint Auth: $TOKEN_ENDPOINT_AUTH_METHOD"
echo ""

# 创建客户端
echo "正在创建客户端..."
create_output=$(docker compose exec -T hydra hydra create client \
    --endpoint http://localhost:4445 \
    --id "$CLIENT_ID" \
    --name "$CLIENT_NAME" \
    --grant-type "$GRANT_TYPES" \
    --scope "$SCOPE" \
    --token-endpoint-auth-method "$TOKEN_ENDPOINT_AUTH_METHOD" \
    --format json 2>&1)

if [ $? -ne 0 ]; then
    echo -e "${RED}✗${NC} 创建客户端失败"
    echo ""
    echo "错误信息:"
    echo "$create_output"
    exit 1
fi

echo -e "${GREEN}✓${NC} 客户端创建成功"
echo ""

# 解析 client_secret
CLIENT_SECRET=$(echo "$create_output" | grep -o '"client_secret":"[^"]*"' | cut -d'"' -f4)

if [ -z "$CLIENT_SECRET" ]; then
    # 尝试另一种解析方式
    CLIENT_SECRET=$(echo "$create_output" | grep -A 1 "client_secret" | tail -1 | tr -d ' ",')
fi

if [ -z "$CLIENT_SECRET" ]; then
    echo -e "${RED}✗${NC} 无法从输出中解析 client_secret"
    echo ""
    echo "完整输出:"
    echo "$create_output"
    echo ""
    echo "请手动从上面的输出中找到 client_secret，并添加到 .env 文件"
    exit 1
fi

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "4. 更新 .env 配置"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 检查 .env 文件
if [ ! -f .env ]; then
    echo -e "${YELLOW}!${NC} .env 文件不存在，从模板创建"
    cp .env.template .env
    echo -e "${GREEN}✓${NC} .env 文件已创建"
    echo ""
fi

# 备份 .env
backup_file=".env.backup.$(date +%Y%m%d_%H%M%S)"
cp .env "$backup_file"
echo -e "${GREEN}✓${NC} .env 已备份到 ${BLUE}$backup_file${NC}"
echo ""

# 更新或添加配置
if grep -q "^HYDRA_ADMIN_CLIENT_ID=" .env; then
    # 更新现有配置
    sed -i "s|^HYDRA_ADMIN_CLIENT_ID=.*|HYDRA_ADMIN_CLIENT_ID=$CLIENT_ID|" .env
    echo -e "${GREEN}✓${NC} 更新 HYDRA_ADMIN_CLIENT_ID"
else
    # 添加新配置
    echo "HYDRA_ADMIN_CLIENT_ID=$CLIENT_ID" >> .env
    echo -e "${GREEN}✓${NC} 添加 HYDRA_ADMIN_CLIENT_ID"
fi

if grep -q "^HYDRA_ADMIN_CLIENT_SECRET=" .env; then
    # 更新现有配置
    sed -i "s|^HYDRA_ADMIN_CLIENT_SECRET=.*|HYDRA_ADMIN_CLIENT_SECRET=$CLIENT_SECRET|" .env
    echo -e "${GREEN}✓${NC} 更新 HYDRA_ADMIN_CLIENT_SECRET"
else
    # 添加新配置
    echo "HYDRA_ADMIN_CLIENT_SECRET=$CLIENT_SECRET" >> .env
    echo -e "${GREEN}✓${NC} 添加 HYDRA_ADMIN_CLIENT_SECRET"
fi

if grep -q "^HYDRA_ADMIN_SCOPE=" .env; then
    sed -i "s|^HYDRA_ADMIN_SCOPE=.*|HYDRA_ADMIN_SCOPE=$SCOPE|" .env
else
    echo "HYDRA_ADMIN_SCOPE=$SCOPE" >> .env
fi

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "5. 验证配置"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 验证客户端
verify_output=$(docker compose exec -T hydra hydra get client "$CLIENT_ID" --endpoint http://localhost:4445 2>&1)

if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓${NC} 客户端验证成功"
    echo ""
    echo "客户端详情:"
    echo "$verify_output" | grep -E "(client_id|grant_types|scope|token_endpoint_auth_method)" | head -10
else
    echo -e "${RED}✗${NC} 客户端验证失败"
    echo "$verify_output"
fi

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "6. 配置摘要"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

echo -e "${GREEN}✓${NC} Hydra 客户端配置完成！"
echo ""
echo "客户端信息:"
echo "  ${BLUE}Client ID:${NC}     $CLIENT_ID"
echo "  ${BLUE}Client Secret:${NC} ${CLIENT_SECRET:0:8}... (已保存到 .env)"
echo "  ${BLUE}Scope:${NC}         $SCOPE"
echo ""
echo "配置文件:"
echo "  ${BLUE}.env${NC}           已更新"
echo "  ${BLUE}备份:${NC}          $backup_file"
echo ""

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "7. 下一步"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

echo "配置已完成，现在可以重启 OneAuth 服务以应用新配置:"
echo ""
echo "  ${YELLOW}docker compose restart oneauth${NC}"
echo ""
echo "验证 OneAuth 配置:"
echo ""
echo "  ${YELLOW}./verify-oneauth-config.sh${NC}"
echo ""
echo "查看 OneAuth 日志:"
echo ""
echo "  ${YELLOW}docker compose logs -f oneauth${NC}"
echo ""

echo "╔════════════════════════════════════════════════════════════╗"
echo "║                   配置完成！                                ║"
echo "╚════════════════════════════════════════════════════════════╝"
