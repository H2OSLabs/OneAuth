#!/bin/bash

# OneAuth Hydra 客户端本地初始化脚本
# 用途: 为本地开发环境创建 Hydra OAuth2 客户端（与 test 环境相同的客户端名称）
# 输出: 更新 .env.local 文件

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
echo "║      OneAuth Hydra 本地客户端初始化工具                    ║"
echo "║                                                            ║"
echo "║  此脚本将自动创建以下 OAuth2 客户端:                       ║"
echo "║  • oneauth-web           - Web 端应用 (本地回调)          ║"
echo "║  • synnovator-wechat-app - 微信小程序                     ║"
echo "║  • synnovator-web        - Synnovator Web (本地回调)      ║"
echo "║  • onesystem-cli         - OneSystem CLI (Web+静默登录)    ║"
echo "║                                                            ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""

# ============================================
# 检查参数
# ============================================
RECREATE=false
DRY_RUN=false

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
        --help)
            echo -e "${YELLOW}使用方法:${NC}"
            echo "  $0 [选项]"
            echo ""
            echo -e "${YELLOW}选项:${NC}"
            echo "  --recreate    强制删除并重新创建所有客户端"
            echo "  --dry-run     仅显示将要执行的操作，不实际创建"
            echo "  --help        显示此帮助信息"
            echo ""
            echo -e "${YELLOW}示例:${NC}"
            echo "  $0"
            echo "  $0 --recreate"
            echo "  $0 --dry-run"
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
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_ROOT"

print_info "工作目录: $PROJECT_ROOT"
print_info "环境: ${BOLD}本地开发${NC}"
if $RECREATE; then
    print_warning "模式: 强制重新创建"
fi
if $DRY_RUN; then
    print_warning "模式: 演练模式 (不实际执行)"
fi
echo ""

# ============================================
# 检查 Hydra 命令
# ============================================
print_header "1. 检查 Hydra 工具"

HYDRA_CMD=""
if [ -f "bin/hydra" ]; then
    HYDRA_CMD="./bin/hydra"
elif [ -f "bin/hydra.exe" ]; then
    HYDRA_CMD="./bin/hydra.exe"
elif command -v hydra >/dev/null 2>&1; then
    HYDRA_CMD="hydra"
fi

if [ -z "$HYDRA_CMD" ]; then
    print_error "未找到 Hydra 工具"
    echo ""
    echo "请下载 Hydra: https://github.com/ory/hydra/releases/latest"
    echo "将 hydra 二进制文件放到 bin/ 目录"
    echo ""
    exit 1
fi

print_success "Hydra 已安装: $HYDRA_CMD"

# ============================================
# 检查 Hydra 服务
# ============================================
print_header "2. 检查 Hydra 服务状态"

HYDRA_ADMIN_URL="http://localhost:4445"

# 检查 Hydra 是否运行
if ! curl -s "$HYDRA_ADMIN_URL/health/ready" >/dev/null 2>&1; then
    print_error "Hydra 服务未运行"
    echo ""
    echo "请先启动 Hydra 服务:"
    echo "  ${YELLOW}./scripts/start-local.sh${NC}"
    echo ""
    echo "或者单独启动 Hydra:"
    echo "  ${YELLOW}export DSN=\"postgres://postgres:postgres@localhost:5432/hydra?sslmode=disable\"${NC}"
    echo "  ${YELLOW}$HYDRA_CMD serve all --config hydra/hydra.local.yml --dev${NC}"
    echo ""
    exit 1
fi

print_success "Hydra 服务运行中"

# ============================================
# 定义客户端配置
# ============================================
print_header "3. 准备客户端配置"

# 本地开发环境的回调 URL
WEB_REDIRECT_URI="http://localhost:8081/callback"
SYNNOVATOR_REDIRECT_URI="http://localhost:3000/callback"
MINI_REDIRECT_URI="oneauth://callback"
ONESYSTEM_REDIRECT_URI="http://localhost:8888/callback"
CLI_REDIRECT_URI="http://localhost:8081/oauth/native/callback"

# 客户端配置 JSON 字符串
CLIENT_ONEAUTH_ADMIN=$(cat <<EOF
{
  "client_id": "oneauth-admin",
  "client_name": "OneAuth System Admin",
  "grant_types": ["client_credentials"],
  "response_types": ["token"],
  "redirect_uris": [],
  "scope": "hydra.admin",
  "token_endpoint_auth_method": "client_secret_post",
  "skip_consent": true
}
EOF
)

CLIENT_ONEAUTH_WEB=$(cat <<EOF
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

CLIENT_WECHAT_APP=$(cat <<EOF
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

CLIENT_SYNNOVATOR_WEB=$(cat <<EOF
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

CLIENT_ONESYSTEM_CLI=$(cat <<EOF
{
  "client_id": "onesystem-cli",
  "client_name": "OneSystem CLI",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": ["$ONESYSTEM_REDIRECT_URI", "$CLI_REDIRECT_URI"],
  "scope": "openid profile email offline",
  "token_endpoint_auth_method": "none",
  "skip_consent": true
}
EOF
)

print_info "将创建 5 个客户端"

if $DRY_RUN; then
    print_warning "演练模式: 显示配置但不实际创建"
    echo ""
    echo "━━━ oneauth-admin ━━━"
    echo "$CLIENT_ONEAUTH_ADMIN"
    echo "━━━ oneauth-web ━━━"
    echo "$CLIENT_ONEAUTH_WEB"
    echo "━━━ synnovator-wechat-app ━━━"
    echo "$CLIENT_WECHAT_APP"
    echo "━━━ synnovator-web ━━━"
    echo "$CLIENT_SYNNOVATOR_WEB"
    echo "━━━ onesystem-cli ━━━"
    echo "$CLIENT_ONESYSTEM_CLI"
    exit 0
fi

# ============================================
# 检查 .env.local 文件
# ============================================
print_header "4. 检查配置文件"

ENV_FILE=".env.local"

if [ ! -f "$ENV_FILE" ]; then
    if [ -f ".env" ]; then
        print_warning "$ENV_FILE 不存在，从 .env 创建"
        cp .env "$ENV_FILE"
        print_success "$ENV_FILE 已创建"
    else
        print_warning "$ENV_FILE 不存在，创建新文件"
        touch "$ENV_FILE"
        print_success "$ENV_FILE 已创建"
    fi
fi

# 备份 .env.local
BACKUP_FILE="${ENV_FILE}.backup.$(date +%Y%m%d_%H%M%S)"
cp "$ENV_FILE" "$BACKUP_FILE"
print_success "$ENV_FILE 已备份到 ${BLUE}$BACKUP_FILE${NC}"

# ============================================
# 创建客户端函数
# ============================================
create_client() {
    local client_id=$1
    local config=$2

    echo ""
    print_info "处理客户端: ${BOLD}$client_id${NC}"

    # 检查客户端是否已存在
    if $HYDRA_CMD get client "$client_id" --endpoint "$HYDRA_ADMIN_URL" > /dev/null 2>&1; then
        if $RECREATE; then
            print_warning "客户端已存在，删除并重新创建"
            $HYDRA_CMD delete client "$client_id" --endpoint "$HYDRA_ADMIN_URL" > /dev/null 2>&1
            print_success "已删除现有客户端"
        else
            print_warning "客户端已存在，跳过创建"
            return 0
        fi
    fi

    # 通过 Hydra Admin API 直接创建（无需 jq，无需临时文件）
    create_output=$(curl -s -X POST "$HYDRA_ADMIN_URL/admin/clients" \
        -H "Content-Type: application/json" \
        -d "$config" 2>&1)

    # 检查是否创建成功（响应中包含 client_id 即为成功）
    local exit_code=0
    if ! echo "$create_output" | grep -q "\"client_id\""; then
        exit_code=1
    fi

    if [ $exit_code -ne 0 ]; then
        print_error "创建客户端失败"
        echo "$create_output"
        return 1
    fi

    print_success "客户端创建成功"

    # 解析 client_secret (grep，无需 jq)
    local client_secret=""
    client_secret=$(echo "$create_output" | grep -o '"client_secret":"[^"]*"' | head -1 | cut -d'"' -f4 2>/dev/null)

    # 更新 .env.local 文件
    local env_prefix=$(echo "$client_id" | tr '[:lower:]-' '[:upper:]_')

    # 更新 CLIENT_ID
    if grep -q "^${env_prefix}_CLIENT_ID=" "$ENV_FILE"; then
        sed -i "s|^${env_prefix}_CLIENT_ID=.*|${env_prefix}_CLIENT_ID=$client_id|" "$ENV_FILE"
    else
        echo "${env_prefix}_CLIENT_ID=$client_id" >> "$ENV_FILE"
    fi

    # 更新 CLIENT_SECRET (如果有)
    if [ -n "$client_secret" ] && [ "$client_secret" != "null" ]; then
        if grep -q "^${env_prefix}_CLIENT_SECRET=" "$ENV_FILE"; then
            sed -i "s|^${env_prefix}_CLIENT_SECRET=.*|${env_prefix}_CLIENT_SECRET=$client_secret|" "$ENV_FILE"
        else
            echo "${env_prefix}_CLIENT_SECRET=$client_secret" >> "$ENV_FILE"
        fi
        print_success "已更新 $ENV_FILE: ${env_prefix}_CLIENT_ID 和 ${env_prefix}_CLIENT_SECRET"
    else
        print_success "已更新 $ENV_FILE: ${env_prefix}_CLIENT_ID (无 secret，使用 PKCE)"
    fi

    # 验证客户端
    if $HYDRA_CMD get client "$client_id" --endpoint "$HYDRA_ADMIN_URL" > /dev/null 2>&1; then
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

if create_client "oneauth-admin" "$CLIENT_ONEAUTH_ADMIN"; then ((++SUCCESS_COUNT)); else ((++FAILED_COUNT)); fi
if create_client "oneauth-web" "$CLIENT_ONEAUTH_WEB"; then ((++SUCCESS_COUNT)); else ((++FAILED_COUNT)); fi
if create_client "synnovator-wechat-app" "$CLIENT_WECHAT_APP"; then ((++SUCCESS_COUNT)); else ((++FAILED_COUNT)); fi
if create_client "synnovator-web" "$CLIENT_SYNNOVATOR_WEB"; then ((++SUCCESS_COUNT)); else ((++FAILED_COUNT)); fi
if create_client "onesystem-cli" "$CLIENT_ONESYSTEM_CLI"; then ((++SUCCESS_COUNT)); else ((++FAILED_COUNT)); fi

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
echo "  ${BLUE}$ENV_FILE${NC}      已更新"
echo "  ${BLUE}备份:${NC}         $BACKUP_FILE"
echo ""

# 显示创建的客户端列表
echo "已创建的客户端:"
for client_id in "oneauth-admin" "oneauth-web" "synnovator-wechat-app" "synnovator-web" "onesystem-cli"; do
    if $HYDRA_CMD get client "$client_id" --endpoint "$HYDRA_ADMIN_URL" > /dev/null 2>&1; then
        echo "  ${GREEN}✓${NC} $client_id"
    else
        echo "  ${RED}✗${NC} $client_id"
    fi
done


echo ""
print_header "7. 下一步操作"

echo "1. 检查环境配置:"
echo "   ${YELLOW}cat $ENV_FILE | grep -E '(CLIENT_ID|CLIENT_SECRET)'${NC}"
echo ""
echo "2. 如果 OneAuth 正在运行，请重启:"
echo "   ${YELLOW}# 停止当前运行的 OneAuth${NC}"
echo "   ${YELLOW}# 然后重新运行 ./scripts/start-local.sh${NC}"
echo ""
echo "3. 列出所有客户端:"
echo "   ${YELLOW}$HYDRA_CMD list clients --endpoint $HYDRA_ADMIN_URL${NC}"
echo ""
echo "4. 查看特定客户端详情:"
echo "   ${YELLOW}$HYDRA_CMD get client oneauth-web --endpoint $HYDRA_ADMIN_URL${NC}"
echo ""

echo "╔════════════════════════════════════════════════════════════╗"
echo "║                   初始化完成！                              ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""
