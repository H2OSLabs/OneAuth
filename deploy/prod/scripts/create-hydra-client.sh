#!/bin/bash

# ============================================
# Hydra OAuth2 客户端注册工具
# 用途: 交互式创建单个 Hydra OAuth2 客户端
# 适用: prod 环境 (docker compose)
# ============================================

set -e

# ============================================
# 颜色定义
# ============================================
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
DIM='\033[2m'
BOLD='\033[1m'
NC='\033[0m'

print_success() { echo -e "${GREEN}✓${NC} $1"; }
print_error()   { echo -e "${RED}✗${NC} $1"; }
print_warning() { echo -e "${YELLOW}!${NC} $1"; }
print_info()    { echo -e "${BLUE}ℹ${NC} $1"; }

# ============================================
# 默认值
# ============================================
HYDRA_ENDPOINT="http://localhost:4445"
CLIENT_ID=""
CLIENT_NAME=""
CLIENT_SECRET=""
GRANT_TYPES="authorization_code,refresh_token"
RESPONSE_TYPES="code"
SCOPE="openid profile email"
REDIRECT_URIS=""
TOKEN_AUTH_METHOD=""
SKIP_CONSENT=false
DRY_RUN=false
INTERACTIVE=true
USE_DOCKER=true

# ============================================
# 帮助信息
# ============================================
show_help() {
    cat <<'HELP'

╔══════════════════════════════════════════════════════════╗
║          Hydra OAuth2 客户端注册工具                     ║
╚══════════════════════════════════════════════════════════╝

用法:
  ./create-hydra-client.sh [选项]
  ./create-hydra-client.sh                  # 交互式创建
  ./create-hydra-client.sh --id my-app ...  # 命令行参数创建

选项:
  --id <client_id>            客户端 ID (必需，唯一标识)
                              例: teleport-hub-prod, my-web-app

  --name <client_name>        客户端显示名称
                              例: "Teleport Hub Production"

  --secret <client_secret>    客户端密钥 (不指定则自动生成)
                              留空 + --auth-method none 则使用 PKCE 模式

  --grant-types <types>       授权类型 (逗号分隔)
                              默认: authorization_code,refresh_token
                              可选值:
                                authorization_code  - 标准授权码流程 (Web 应用推荐)
                                refresh_token       - 支持刷新令牌
                                client_credentials  - 服务端 M2M 通信
                                implicit            - 隐式授权 (不推荐)

  --response-types <types>    响应类型 (逗号分隔)
                              默认: code
                              可选值: code, token, id_token

  --scope <scopes>            权限范围 (逗号分隔)
                              默认: openid,profile,email
                              可选值:
                                openid   - OpenID Connect (必需)
                                profile  - 用户基本信息 (姓名等)
                                email    - 邮箱地址
                                phone    - 手机号
                                groups   - 用户组信息
                                offline  - 离线访问 (获取 refresh_token)

  --redirect-uris <uris>     回调地址 (逗号分隔, authorization_code 必需)
                              例: https://myapp.com/callback,https://myapp.com/auth/cb

  --auth-method <method>      Token 端点认证方式
                              默认: 根据是否有 secret 自动选择
                              可选值:
                                client_secret_post  - POST body 传 secret (推荐)
                                client_secret_basic - HTTP Basic Auth
                                none                - 无密钥 (PKCE 公共客户端)

  --skip-consent              跳过用户授权确认页 (自有应用推荐)
  --dry-run                   仅显示请求内容，不实际创建
  --endpoint <url>            Hydra Admin API 地址
                              默认: http://localhost:4445
  --no-docker                 不通过 docker compose exec，直接调用 API
  -y, --yes                   跳过交互确认
  -h, --help                  显示此帮助

常见场景示例:

  1) Web 应用 (PKCE，无 secret):
     ./create-hydra-client.sh \
       --id my-web-app \
       --name "My Web App" \
       --auth-method none \
       --scope openid,profile,email,offline \
       --redirect-uris https://myapp.com/callback \
       --skip-consent

  2) 后端服务 (带 secret):
     ./create-hydra-client.sh \
       --id my-backend \
       --name "My Backend Service" \
       --secret my-secure-secret-123 \
       --auth-method client_secret_post \
       --scope openid,profile,email \
       --redirect-uris https://myapp.com/callback

  3) 服务间通信 (M2M, client_credentials):
     ./create-hydra-client.sh \
       --id my-service \
       --name "Internal Service" \
       --secret service-secret-456 \
       --grant-types client_credentials \
       --response-types token \
       --scope hydra.admin \
       --auth-method client_secret_post

  4) 第三方应用 (需要用户授权确认):
     ./create-hydra-client.sh \
       --id third-party-app \
       --name "Third Party App" \
       --secret tp-secret-789 \
       --scope openid,profile,email,groups \
       --redirect-uris https://thirdparty.com/oidc/callback

HELP
}

# ============================================
# 解析命令行参数
# ============================================
while [[ $# -gt 0 ]]; do
    case $1 in
        --id)               CLIENT_ID="$2"; INTERACTIVE=false; shift 2 ;;
        --name)             CLIENT_NAME="$2"; shift 2 ;;
        --secret)           CLIENT_SECRET="$2"; shift 2 ;;
        --grant-types)      GRANT_TYPES="$2"; shift 2 ;;
        --response-types)   RESPONSE_TYPES="$2"; shift 2 ;;
        --scope)            SCOPE="$2"; shift 2 ;;
        --redirect-uris)    REDIRECT_URIS="$2"; shift 2 ;;
        --auth-method)      TOKEN_AUTH_METHOD="$2"; shift 2 ;;
        --skip-consent)     SKIP_CONSENT=true; shift ;;
        --dry-run)          DRY_RUN=true; shift ;;
        --endpoint)         HYDRA_ENDPOINT="$2"; shift 2 ;;
        --no-docker)        USE_DOCKER=false; shift ;;
        -y|--yes)           INTERACTIVE=false; shift ;;
        -h|--help)          show_help; exit 0 ;;
        *)
            print_error "未知选项: $1"
            echo "使用 --help 查看帮助"
            exit 1
            ;;
    esac
done

# ============================================
# 交互式输入
# ============================================
prompt_input() {
    local var_name=$1
    local prompt_text=$2
    local default_value=$3
    local required=$4

    local current_value="${!var_name}"
    if [ -n "$current_value" ]; then
        return
    fi

    if [ -n "$default_value" ]; then
        echo -en "${CYAN}$prompt_text${NC} ${DIM}[$default_value]${NC}: "
    else
        echo -en "${CYAN}$prompt_text${NC}: "
    fi
    read -r input

    if [ -n "$input" ]; then
        eval "$var_name='$input'"
    elif [ -n "$default_value" ]; then
        eval "$var_name='$default_value'"
    elif [ "$required" = "true" ]; then
        print_error "$prompt_text 不能为空"
        exit 1
    fi
}

if [ -z "$CLIENT_ID" ]; then
    echo ""
    echo "╔══════════════════════════════════════════════════════════╗"
    echo "║          Hydra OAuth2 客户端注册工具                     ║"
    echo "╚══════════════════════════════════════════════════════════╝"
    echo ""
    print_info "请按提示输入参数，按 Enter 使用 [默认值]"
    print_info "使用 --help 查看完整参数说明"
    echo ""

    INTERACTIVE=true

    prompt_input CLIENT_ID       "客户端 ID (唯一标识)" "" true
    prompt_input CLIENT_NAME     "客户端名称"           "$CLIENT_ID" false
    prompt_input CLIENT_SECRET   "客户端密钥 (留空=自动生成, 输入 none=PKCE 无密钥)" "" false

    echo ""
    print_info "授权类型说明:"
    echo -e "  ${DIM}authorization_code  - Web 应用标准流程 (推荐)${NC}"
    echo -e "  ${DIM}refresh_token       - 支持刷新令牌${NC}"
    echo -e "  ${DIM}client_credentials  - 服务间 M2M 通信${NC}"
    prompt_input GRANT_TYPES     "授权类型 (逗号分隔)"  "authorization_code,refresh_token" false

    prompt_input RESPONSE_TYPES  "响应类型 (逗号分隔)"  "code" false

    echo ""
    print_info "权限范围说明:"
    echo -e "  ${DIM}openid   - OpenID Connect 身份验证 (必需)${NC}"
    echo -e "  ${DIM}profile  - 用户基本信息${NC}"
    echo -e "  ${DIM}email    - 邮箱地址${NC}"
    echo -e "  ${DIM}phone    - 手机号码${NC}"
    echo -e "  ${DIM}groups   - 用户组${NC}"
    echo -e "  ${DIM}offline  - 离线访问 (refresh_token)${NC}"
    prompt_input SCOPE           "权限范围 (逗号分隔)"  "openid,profile,email" false

    prompt_input REDIRECT_URIS   "回调地址 (逗号分隔)"  "" false

    echo ""
    print_info "认证方式说明:"
    echo -e "  ${DIM}client_secret_post  - POST body 传密钥 (后端应用推荐)${NC}"
    echo -e "  ${DIM}client_secret_basic - HTTP Basic Auth${NC}"
    echo -e "  ${DIM}none                - 无密钥/PKCE (前端应用推荐)${NC}"
    prompt_input TOKEN_AUTH_METHOD "Token 认证方式"      "" false

    echo -en "${CYAN}跳过授权确认页? (自有应用建议 yes)${NC} ${DIM}[no]${NC}: "
    read -r skip_input
    if [[ "$skip_input" =~ ^(y|yes|Y|YES)$ ]]; then
        SKIP_CONSENT=true
    fi
fi

# ============================================
# 参数处理
# ============================================

# 客户端名称默认值
if [ -z "$CLIENT_NAME" ]; then
    CLIENT_NAME="$CLIENT_ID"
fi

# secret 处理
if [ "$CLIENT_SECRET" = "none" ]; then
    CLIENT_SECRET=""
    if [ -z "$TOKEN_AUTH_METHOD" ]; then
        TOKEN_AUTH_METHOD="none"
    fi
fi

# 认证方式自动推断
if [ -z "$TOKEN_AUTH_METHOD" ]; then
    if [ -n "$CLIENT_SECRET" ]; then
        TOKEN_AUTH_METHOD="client_secret_post"
    else
        TOKEN_AUTH_METHOD="none"
    fi
fi

# ============================================
# 构建 JSON 请求体
# ============================================

# scope: 逗号转空格
SCOPE_STR=$(echo "$SCOPE" | tr ',' ' ')

# grant_types -> JSON array
GRANT_TYPES_JSON=$(echo "$GRANT_TYPES" | tr ',' '\n' | jq -R . | jq -s .)

# response_types -> JSON array
RESPONSE_TYPES_JSON=$(echo "$RESPONSE_TYPES" | tr ',' '\n' | jq -R . | jq -s .)

# redirect_uris -> JSON array
if [ -n "$REDIRECT_URIS" ]; then
    REDIRECT_URIS_JSON=$(echo "$REDIRECT_URIS" | tr ',' '\n' | jq -R . | jq -s .)
else
    REDIRECT_URIS_JSON="[]"
fi

# 构建 JSON
JSON_BODY=$(jq -n \
    --arg client_id "$CLIENT_ID" \
    --arg client_name "$CLIENT_NAME" \
    --argjson grant_types "$GRANT_TYPES_JSON" \
    --argjson response_types "$RESPONSE_TYPES_JSON" \
    --argjson redirect_uris "$REDIRECT_URIS_JSON" \
    --arg scope "$SCOPE_STR" \
    --arg token_endpoint_auth_method "$TOKEN_AUTH_METHOD" \
    '{
        client_id: $client_id,
        client_name: $client_name,
        grant_types: $grant_types,
        response_types: $response_types,
        redirect_uris: $redirect_uris,
        scope: $scope,
        token_endpoint_auth_method: $token_endpoint_auth_method
    }')

# 添加可选字段
if [ -n "$CLIENT_SECRET" ]; then
    JSON_BODY=$(echo "$JSON_BODY" | jq --arg s "$CLIENT_SECRET" '. + {client_secret: $s}')
fi

if $SKIP_CONSENT; then
    JSON_BODY=$(echo "$JSON_BODY" | jq '. + {skip_consent: true}')
fi

# ============================================
# 确认信息
# ============================================
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "${BOLD}客户端配置预览${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "$JSON_BODY" | jq '.'
echo ""

if $DRY_RUN; then
    print_warning "演练模式: 仅显示配置，不实际创建"
    echo ""
    echo -e "${DIM}对应的 curl 命令:${NC}"
    echo "curl -X POST ${HYDRA_ENDPOINT}/admin/clients \\"
    echo "  -H 'Content-Type: application/json' \\"
    echo "  -d '$(echo "$JSON_BODY" | jq -c .)'"
    echo ""
    exit 0
fi

if $INTERACTIVE; then
    echo -en "${CYAN}确认创建? [Y/n]${NC}: "
    read -r confirm
    if [[ "$confirm" =~ ^(n|N|no|NO)$ ]]; then
        print_warning "已取消"
        exit 0
    fi
fi

# ============================================
# 执行创建
# ============================================
echo ""
print_info "正在创建客户端 ${BOLD}$CLIENT_ID${NC} ..."

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
DEPLOY_DIR="$(dirname "$SCRIPT_DIR")"

if $USE_DOCKER; then
    # 通过 docker compose 调用 Hydra Admin API
    RESULT=$(cd "$DEPLOY_DIR" && docker compose exec -T hydra \
        wget -q -O- \
        --header="Content-Type: application/json" \
        --post-data="$(echo "$JSON_BODY" | jq -c .)" \
        "http://localhost:4445/admin/clients" 2>&1) || true
else
    # 直接调用 Hydra Admin API
    RESULT=$(curl -s -X POST "${HYDRA_ENDPOINT}/admin/clients" \
        -H "Content-Type: application/json" \
        -d "$(echo "$JSON_BODY" | jq -c .)" 2>&1) || true
fi

# ============================================
# 处理结果
# ============================================

# 检查返回是否为有效 JSON
if ! echo "$RESULT" | jq . > /dev/null 2>&1; then
    print_error "创建失败，Hydra 返回非 JSON 响应:"
    echo "$RESULT"
    exit 1
fi

# 检查是否有错误
ERROR_MSG=$(echo "$RESULT" | jq -r '.error // empty' 2>/dev/null)
if [ -n "$ERROR_MSG" ]; then
    print_error "创建失败:"
    echo "$RESULT" | jq '.'
    exit 1
fi

# 成功
CREATED_ID=$(echo "$RESULT" | jq -r '.client_id')
CREATED_SECRET=$(echo "$RESULT" | jq -r '.client_secret // empty')

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "${GREEN}${BOLD}客户端创建成功！${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo -e "  Client ID:     ${BOLD}$CREATED_ID${NC}"
if [ -n "$CREATED_SECRET" ] && [ "$CREATED_SECRET" != "null" ]; then
    echo -e "  Client Secret: ${BOLD}$CREATED_SECRET${NC}"
    echo ""
    print_warning "请妥善保存 Client Secret，它不会再次显示！"
else
    echo -e "  Client Secret: ${DIM}(无, PKCE 公共客户端)${NC}"
fi
echo ""

# 显示下一步
echo -e "${BOLD}下一步:${NC}"
echo ""
echo "  1. 将以下配置添加到客户端应用的 .env 中:"
echo ""
echo -e "     ${YELLOW}OAUTH2_CLIENT_ID=$CREATED_ID${NC}"
if [ -n "$CREATED_SECRET" ] && [ "$CREATED_SECRET" != "null" ]; then
    echo -e "     ${YELLOW}OAUTH2_CLIENT_SECRET=$CREATED_SECRET${NC}"
fi
echo -e "     ${YELLOW}OAUTH2_ISSUER=https://one-auth.h2os.cloud${NC}"
echo ""
echo "  2. 验证客户端:"
if $USE_DOCKER; then
    echo -e "     ${YELLOW}cd $DEPLOY_DIR && docker compose exec hydra hydra get client $CREATED_ID --endpoint http://localhost:4445${NC}"
else
    echo -e "     ${YELLOW}curl ${HYDRA_ENDPOINT}/admin/clients/$CREATED_ID${NC}"
fi
echo ""
echo "  3. 列出所有客户端:"
if $USE_DOCKER; then
    echo -e "     ${YELLOW}cd $DEPLOY_DIR && docker compose exec hydra hydra list clients --endpoint http://localhost:4445${NC}"
else
    echo -e "     ${YELLOW}curl ${HYDRA_ENDPOINT}/admin/clients${NC}"
fi
echo ""
