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
echo "║  • onesystem-cli         - OneSystem CLI (Web+静默登录)   ║"
echo "║                                                            ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""

# ============================================
# 检查参数
# ============================================
ENV=""
RECREATE=false
DRY_RUN=false

# 解析参数
while [[ $# -gt 0 ]]; do
    case $1 in
        test|prod)
            ENV=$1
            shift
            ;;
        --recreate)
            RECREATE=true
            shift
            ;;
        --dry-run)
            DRY_RUN=true
            shift
            ;;
        --help|-h)
            echo -e "${YELLOW}使用方法:${NC}"
            echo "  $0 [环境] [选项]"
            echo ""
            echo -e "${YELLOW}环境（可选，会自动检测）:${NC}"
            echo "  test    - 测试环境"
            echo "  prod    - 生产环境"
            echo ""
            echo -e "${YELLOW}选项:${NC}"
            echo "  --recreate    强制删除并重新创建所有客户端"
            echo "  --dry-run     仅显示将要执行的操作，不实际创建"
            echo ""
            echo -e "${YELLOW}示例:${NC}"
            echo "  $0              # 自动检测环境"
            echo "  $0 test         # 指定测试环境"
            echo "  $0 --recreate   # 自动检测环境并强制重新创建"
            echo ""
            exit 0
            ;;
        *)
            print_error "未知选项: $1"
            echo "使用 --help 查看帮助"
            exit 1
            ;;
    esac
done

# ============================================
# 环境配置
# ============================================
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
DEPLOY_DIR="$(dirname "$SCRIPT_DIR")"

# 自动检测环境（多种方式）
DETECTED_ENV=""

# 方式1: 通过目录名检测（兼容 *-test / *-prod 形式）
DEPLOY_BASENAME=$(basename "$DEPLOY_DIR")
case "$DEPLOY_BASENAME" in
    test|*-test)
        DETECTED_ENV="test"
        ;;
    prod|*-prod|production|*-production)
        DETECTED_ENV="prod"
        ;;
esac

# 方式2: 如果方式1失败，尝试检测 .env 文件中的 ENV 变量
if [ -z "$DETECTED_ENV" ] && [ -f "$DEPLOY_DIR/.env" ]; then
    if grep -q "^ENV=production" "$DEPLOY_DIR/.env" 2>/dev/null; then
        DETECTED_ENV="prod"
        print_warning "通过 .env 文件检测到生产环境"
    elif grep -q "^ENV=test" "$DEPLOY_DIR/.env" 2>/dev/null; then
        DETECTED_ENV="test"
        print_warning "通过 .env 文件检测到测试环境"
    fi
fi

# 方式3: 如果都失败，提示用户手动指定
if [ -z "$DETECTED_ENV" ]; then
    print_error "无法自动检测环境 (目录名: $DEPLOY_BASENAME)"
    echo ""
    echo "请手动指定环境:"
    echo "  ${YELLOW}$0 test${NC}    # 测试环境"
    echo "  ${YELLOW}$0 prod${NC}    # 生产环境"
    echo ""
    exit 1
fi

# 如果未指定环境，使用检测到的环境
if [ -z "$ENV" ]; then
    ENV="$DETECTED_ENV"
fi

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
    WEB_REDIRECT_URI="https://one-auth.h2os.cloud/callback"
    SYNNOVATOR_REDIRECT_URIS="https://synnovator.com/callback,https://synnovator.com/auth/callback"
    MINI_REDIRECT_URI="oneauth://callback"
    ONESYSTEM_CLI_REDIRECT_URIS="http://localhost:8888/callback,https://one-auth.h2os.cloud/oauth/native/callback"
else
    # 测试环境 - 使用测试域名和本地开发
    WEB_REDIRECT_URI="https://one-auth.agentour.cloud/callback"
    # Synnovator Web: 支持生产域名、测试域名和本地开发
    SYNNOVATOR_REDIRECT_URIS="https://test.synnovator.agentour.cloud/callback,https://test.synnovator.agentour.cloud/auth/callback,http://localhost:3000/callback,http://localhost:3000/auth/callback,http://localhost:5173/callback,http://localhost:5173/auth/callback"
    MINI_REDIRECT_URI="oneauth://callback"
    ONESYSTEM_CLI_REDIRECT_URIS="http://localhost:8888/callback,https://one-auth.agentour.cloud/oauth/native/callback"
fi

# 客户端配置数组
declare -A CLIENTS

# OneAuth Admin 客户端 (用于后端服务管理 Hydra)
CLIENTS['oneauth-admin']=$(cat <<EOF
{
  "client_id": "oneauth-admin",
  "client_name": "OneAuth Admin Service",
  "grant_types": ["client_credentials"],
  "response_types": ["token"],
  "scope": "hydra.admin",
  "token_endpoint_auth_method": "client_secret_post",
  "client_secret": "please-change-in-production"
}
EOF
)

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

# Synnovator Web 客户端（使用 PKCE，无 client_secret）
CLIENTS['synnovator-web']=$(cat <<EOF
{
  "client_id": "synnovator-web",
  "client_name": "Synnovator Web Application",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": $(echo "$SYNNOVATOR_REDIRECT_URIS" | jq -R 'split(",")'),
  "scope": "openid profile email phone offline",
  "token_endpoint_auth_method": "none",
  "skip_consent": true
}
EOF
)

# OneSystem CLI 客户端（统一 Web 跳转登录 + 静默登录）
CLIENTS['onesystem-cli']=$(cat <<EOF
{
  "client_id": "onesystem-cli",
  "client_name": "OneSystem CLI",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": $(echo "$ONESYSTEM_CLI_REDIRECT_URIS" | jq -R 'split(",")'),
  "scope": "openid profile email offline",
  "token_endpoint_auth_method": "none",
  "skip_consent": true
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
    local scope=$(echo "$config" | jq -r '.scope')
    local token_auth_method=$(echo "$config" | jq -r '.token_endpoint_auth_method')
    local skip_consent=$(echo "$config" | jq -r '.skip_consent')

    # 构建 redirect URIs 参数（每个 URI 需要单独的 --redirect-uri 标志）
    local redirect_uri_args=""
    # 临时禁用 set -e 以防止 jq 管道错误导致脚本退出
    set +e
    while IFS= read -r uri; do
        redirect_uri_args="$redirect_uri_args --redirect-uri '$uri'"
    done < <(echo "$config" | jq -r '.redirect_uris[]' 2>/dev/null)
    set -e

    # 构建创建命令
    local cmd="docker compose exec -T hydra hydra create client \
        --endpoint http://localhost:4445 \
        --id '$client_id' \
        --name '$client_name' \
        --grant-type '$grant_types' \
        --response-type '$response_types' \
        $redirect_uri_args \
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

    # 特殊处理 oneauth-admin -> HYDRA_ADMIN (保持与 docker-compose 命名一致)
    if [ "$client_id" = "oneauth-admin" ]; then
        env_prefix="HYDRA_ADMIN"
    elif [ "$client_id" = "oneauth-web" ]; then
        env_prefix="WEB_OAUTH"
    elif [ "$client_id" = "synnovator-wechat-app" ]; then
        env_prefix="NATIVE_OAUTH"
    fi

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
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    if create_client "$client_id" "${CLIENTS[$client_id]}"; then
        SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
    else
        FAILED_COUNT=$((FAILED_COUNT + 1))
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
