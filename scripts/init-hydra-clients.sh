#!/bin/bash

# OneAuth Hydra 客户端一键初始化脚本
# 用途: 自动创建所有必要的 Hydra OAuth2 客户端，并更新环境配置
# 适用: test 和 prod 环境

set -e

# ============================================
# 颜色定义
# ============================================
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m' # No Color

# ============================================
# 辅助函数
# ============================================
print_header() {
    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo -e "${BOLD}$1${NC}"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo ""
}

print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}!${NC} $1"
}

print_info() {
    echo -e "${BLUE}ℹ${NC} $1"
}

# ============================================
# 欢迎信息
# ============================================
clear
echo ""
echo "╔════════════════════════════════════════════════════════════╗"
echo "║                                                            ║"
echo "║       OneAuth Hydra 客户端一键初始化工具                   ║"
echo "║                                                            ║"
echo "║  此脚本将自动创建以下 OAuth2 客户端:                       ║"
echo "║  • oneauth-web           - Web 端应用                     ║"
echo "║  • synnovator-wechat-app - 微信小程序                     ║"
echo "║  • synnovator-web        - Synnovator Web 应用            ║"
echo "║                                                            ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""

# ============================================
# 检查参数
# ============================================
if [ $# -eq 0 ]; then
    echo -e "${YELLOW}使用方法:${NC}"
    echo "  $0 <环境> [选项]"
    echo ""
    echo -e "${YELLOW}环境:${NC}"
    echo "  test    - 测试环境 (deploy/test)"
    echo "  prod    - 生产环境 (deploy/prod)"
    echo ""
    echo -e "${YELLOW}选项:${NC}"
    echo "  --recreate    强制删除并重新创建所有客户端"
    echo "  --dry-run     仅显示将要执行的操作，不实际创建"
    echo ""
    echo -e "${YELLOW}示例:${NC}"
    echo "  $0 test"
    echo "  $0 prod --recreate"
    echo "  $0 test --dry-run"
    echo ""
    exit 1
fi

ENV=$1
RECREATE=false
DRY_RUN=false

# 解析选项
shift
while [[ $# -gt 0 ]]; do
    case $1 in
        --recreate)
            RECREATE=true
            shift
            ;;
        --dry-run)
            DRY_RUN=true
            shift
            ;;
        *)
            print_error "未知选项: $1"
            exit 1
            ;;
    esac
done

# 验证环境参数
if [[ "$ENV" != "test" && "$ENV" != "prod" ]]; then
    print_error "无效的环境: $ENV"
    echo "请使用 'test' 或 'prod'"
    exit 1
fi

# ============================================
# 环境配置
# ============================================
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
DEPLOY_DIR="$PROJECT_ROOT/deploy/$ENV"

if [ ! -d "$DEPLOY_DIR" ]; then
    print_error "部署目录不存在: $DEPLOY_DIR"
    exit 1
fi

cd "$DEPLOY_DIR"

print_info "工作目录: $DEPLOY_DIR"
print_info "环境: ${BOLD}$ENV${NC}"
if $RECREATE; then
    print_warning "模式: 强制重新创建"
fi
if $DRY_RUN; then
    print_warning "模式: 演练模式 (不实际执行)"
fi
echo ""

# ============================================
# 检查 Docker Compose
# ============================================
print_header "1. 检查环境依赖"

if ! command -v docker &> /dev/null; then
    print_error "未找到 docker 命令"
    exit 1
fi
print_success "Docker 已安装"

if ! command -v docker compose version &> /dev/null; then
    print_error "未找到 docker compose 命令"
    echo "请确保安装了 Docker Compose V2"
    exit 1
fi
print_success "Docker Compose 已安装"

# ============================================
# 检查 Hydra 服务
# ============================================
print_header "2. 检查 Hydra 服务状态"

if ! docker compose ps hydra | grep -q "Up"; then
    print_error "Hydra 容器未运行"
    echo ""
    echo "请先启动 Hydra 服务:"
    echo "  ${YELLOW}cd $DEPLOY_DIR${NC}"
    echo "  ${YELLOW}docker compose up -d hydra${NC}"
    echo ""
    exit 1
fi
print_success "Hydra 容器运行中"

# 等待 Hydra 就绪
echo "等待 Hydra 就绪..."
for i in {1..30}; do
    if docker compose exec -T hydra wget -q -O- http://localhost:4444/health/ready 2>/dev/null | grep -q "ok"; then
        print_success "Hydra 已就绪"
        break
    fi
    echo -n "."
    sleep 2
    if [ $i -eq 30 ]; then
        echo ""
        print_error "Hydra 就绪超时"
        exit 1
    fi
done

# ============================================
# 定义客户端配置
# ============================================
print_header "3. 准备客户端配置"

# 根据环境设置回调 URL
if [ "$ENV" = "prod" ]; then
    # 生产环境 - 使用生产域名
    WEB_REDIRECT_URI="https://login.h2os.cloud/callback"
    SYNNOVATOR_REDIRECT_URI="https://synnovator.h2os.cloud/callback"
    MINI_REDIRECT_URI="oneauth://callback"
else
    # 测试环境 - 使用测试域名
    WEB_REDIRECT_URI="https://one-auth.agentour.cloud/callback"
    SYNNOVATOR_REDIRECT_URI="https://test.synnovator.agentour.cloud/callback"
    MINI_REDIRECT_URI="oneauth://callback"
fi

# 客户端配置数组
declare -A CLIENTS

# OneAuth Web 客户端
CLIENTS['oneauth-web']=$(cat <<EOF
{
  "client_id": "oneauth-web",
  "client_name": "OneAuth Web Application",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": ["$WEB_REDIRECT_URI"],
  "scope": "openid profile email offline",
  "token_endpoint_auth_method": "none",
  "skip_consent": true
}
EOF
)

# 微信小程序客户端
CLIENTS['synnovator-wechat-app']=$(cat <<EOF
{
  "client_id": "synnovator-wechat-app",
  "client_name": "Synnovator WeChat Mini Program",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": ["$MINI_REDIRECT_URI"],
  "scope": "openid profile offline",
  "token_endpoint_auth_method": "none",
  "skip_consent": true
}
EOF
)

# Synnovator Web 客户端
CLIENTS['synnovator-web']=$(cat <<EOF
{
  "client_id": "synnovator-web",
  "client_name": "Synnovator Web Application",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": ["$SYNNOVATOR_REDIRECT_URI"],
  "scope": "openid profile email offline",
  "token_endpoint_auth_method": "none",
  "skip_consent": false
}
EOF
)

print_info "将创建 ${BOLD}${#CLIENTS[@]}${NC} 个客户端:"
for client_id in "${!CLIENTS[@]}"; do
    echo "  • $client_id"
done
echo ""

if $DRY_RUN; then
    print_warning "演练模式: 显示配置但不实际创建"
    echo ""
    for client_id in "${!CLIENTS[@]}"; do
        echo "━━━ $client_id ━━━"
        echo "${CLIENTS[$client_id]}" | jq '.' 2>/dev/null || echo "${CLIENTS[$client_id]}"
        echo ""
    done
    exit 0
fi

# ============================================
# 检查 .env 文件
# ============================================
print_header "4. 检查配置文件"

if [ ! -f .env ]; then
    if [ -f .env.template ]; then
        print_warning ".env 文件不存在，从模板创建"
        cp .env.template .env
        print_success ".env 文件已创建"
    else
        print_error ".env 和 .env.template 都不存在"
        exit 1
    fi
fi

# 备份 .env
BACKUP_FILE=".env.backup.$(date +%Y%m%d_%H%M%S)"
cp .env "$BACKUP_FILE"
print_success ".env 已备份到 ${BLUE}$BACKUP_FILE${NC}"

# ============================================
# 创建客户端函数
# ============================================
create_client() {
    local client_id=$1
    local config=$2

    echo ""
    print_info "处理客户端: ${BOLD}$client_id${NC}"

    # 检查客户端是否已存在
    if docker compose exec -T hydra hydra get client "$client_id" --endpoint http://localhost:4445 > /dev/null 2>&1; then
        if $RECREATE; then
            print_warning "客户端已存在，删除并重新创建"
            docker compose exec -T hydra hydra delete client "$client_id" --endpoint http://localhost:4445 > /dev/null 2>&1
            print_success "已删除现有客户端"
        else
            print_warning "客户端已存在，跳过创建"
            return 0
        fi
    fi

    # 从 JSON 配置中提取参数
    local client_name=$(echo "$config" | jq -r '.client_name')
    local grant_types=$(echo "$config" | jq -r '.grant_types | join(",")')
    local response_types=$(echo "$config" | jq -r '.response_types | join(",")')
    local redirect_uris=$(echo "$config" | jq -r '.redirect_uris | join(",")')
    local scope=$(echo "$config" | jq -r '.scope')
    local token_auth_method=$(echo "$config" | jq -r '.token_endpoint_auth_method')
    local skip_consent=$(echo "$config" | jq -r '.skip_consent')

    # 构建创建命令
    local cmd="docker compose exec -T hydra hydra create client \
        --endpoint http://localhost:4445 \
        --id '$client_id' \
        --name '$client_name' \
        --grant-type '$grant_types' \
        --response-type '$response_types' \
        --redirect-uri '$redirect_uris' \
        --scope '$scope' \
        --token-endpoint-auth-method '$token_auth_method'"

    if [ "$skip_consent" = "true" ]; then
        cmd="$cmd --skip-consent"
    fi

    cmd="$cmd --format json"

    # 执行创建命令
    create_output=$(eval $cmd 2>&1)

    if [ $? -ne 0 ]; then
        print_error "创建客户端失败"
        echo "$create_output"
        return 1
    fi

    print_success "客户端创建成功"

    # 解析 client_secret (如果有)
    local client_secret=$(echo "$create_output" | jq -r '.client_secret // empty' 2>/dev/null)

    if [ -z "$client_secret" ]; then
        client_secret=$(echo "$create_output" | grep -o '"client_secret":"[^"]*"' | cut -d'"' -f4)
    fi

    # 更新 .env 文件
    local env_prefix=$(echo "$client_id" | tr '[:lower:]-' '[:upper:]_')

    # 更新 CLIENT_ID
    if grep -q "^${env_prefix}_CLIENT_ID=" .env; then
        sed -i "s|^${env_prefix}_CLIENT_ID=.*|${env_prefix}_CLIENT_ID=$client_id|" .env
    else
        echo "${env_prefix}_CLIENT_ID=$client_id" >> .env
    fi

    # 更新 CLIENT_SECRET (如果有)
    if [ -n "$client_secret" ] && [ "$client_secret" != "null" ]; then
        if grep -q "^${env_prefix}_CLIENT_SECRET=" .env; then
            sed -i "s|^${env_prefix}_CLIENT_SECRET=.*|${env_prefix}_CLIENT_SECRET=$client_secret|" .env
        else
            echo "${env_prefix}_CLIENT_SECRET=$client_secret" >> .env
        fi
        print_success "已更新 .env: ${env_prefix}_CLIENT_ID 和 ${env_prefix}_CLIENT_SECRET"
    else
        print_success "已更新 .env: ${env_prefix}_CLIENT_ID (无 secret，使用 PKCE)"
    fi

    # 验证客户端
    if docker compose exec -T hydra hydra get client "$client_id" --endpoint http://localhost:4445 > /dev/null 2>&1; then
        print_success "客户端验证成功"
    else
        print_error "客户端验证失败"
        return 1
    fi

    return 0
}

# ============================================
# 批量创建客户端
# ============================================
print_header "5. 创建 OAuth2 客户端"

SUCCESS_COUNT=0
FAILED_COUNT=0

for client_id in "${!CLIENTS[@]}"; do
    if create_client "$client_id" "${CLIENTS[$client_id]}"; then
        ((SUCCESS_COUNT++))
    else
        ((FAILED_COUNT++))
    fi
done

echo ""
print_info "创建结果: ${GREEN}成功 $SUCCESS_COUNT${NC} / ${RED}失败 $FAILED_COUNT${NC}"

# ============================================
# 总结
# ============================================
print_header "6. 配置完成"

if [ $FAILED_COUNT -eq 0 ]; then
    echo -e "${GREEN}✓${NC} 所有客户端创建成功！"
else
    echo -e "${YELLOW}!${NC} 部分客户端创建失败，请检查错误信息"
fi

echo ""
echo "配置文件:"
echo "  ${BLUE}.env${NC}           已更新"
echo "  ${BLUE}备份:${NC}          $BACKUP_FILE"
echo ""

# 显示创建的客户端列表
echo "已创建的客户端:"
for client_id in "${!CLIENTS[@]}"; do
    if docker compose exec -T hydra hydra get client "$client_id" --endpoint http://localhost:4445 > /dev/null 2>&1; then
        echo "  ${GREEN}✓${NC} $client_id"
    else
        echo "  ${RED}✗${NC} $client_id"
    fi
done

echo ""
print_header "7. 下一步操作"

echo "1. 检查 .env 配置:"
echo "   ${YELLOW}cat .env | grep -E '(CLIENT_ID|CLIENT_SECRET)'${NC}"
echo ""
echo "2. 重启服务以应用配置:"
echo "   ${YELLOW}docker compose restart oneauth${NC}"
echo ""
echo "3. 查看服务日志:"
echo "   ${YELLOW}docker compose logs -f oneauth${NC}"
echo ""
echo "4. 列出所有客户端:"
echo "   ${YELLOW}docker compose exec hydra hydra list clients --endpoint http://localhost:4445${NC}"
echo ""

echo "╔════════════════════════════════════════════════════════════╗"
echo "║                   初始化完成！                              ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""
