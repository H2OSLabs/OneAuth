#!/bin/bash

# OneAuth 生产环境配置检查脚本
# 用途: 验证 .env 文件中的配置是否完整且安全
# 使用: ./scripts/check-env.sh

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m' # No Color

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

# 检查 .env 文件是否存在
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
DEPLOY_DIR="$(dirname "$SCRIPT_DIR")"
cd "$DEPLOY_DIR"

if [ ! -f .env ]; then
    print_error ".env 文件不存在!"
    echo ""
    echo "请先复制模板:"
    echo "  ${YELLOW}cp .env.template .env${NC}"
    echo ""
    exit 1
fi

print_header "OneAuth 生产环境配置检查"
print_info "检查目录: $DEPLOY_DIR"
echo ""

# 计数器
ERRORS=0
WARNINGS=0
OK=0

# 检查函数
check_required() {
    local key=$1
    local description=$2
    local value=$(grep "^${key}=" .env 2>/dev/null | cut -d'=' -f2- | tr -d '"' | tr -d "'")

    if [ -z "$value" ]; then
        print_error "$description ($key) 未配置"
        ((ERRORS++))
        return 1
    fi

    # 检查是否还是默认值
    if [[ "$value" =~ CHANGE_ME|example\.com|your_|please-change ]]; then
        print_warning "$description ($key) 仍使用默认值: $value"
        ((WARNINGS++))
        return 1
    fi

    print_success "$description ($key) 已配置"
    ((OK++))
    return 0
}

check_optional() {
    local key=$1
    local description=$2
    local value=$(grep "^${key}=" .env 2>/dev/null | cut -d'=' -f2- | tr -d '"' | tr -d "'")

    if [ -z "$value" ]; then
        print_info "$description ($key) 未配置 (可选)"
        return 0
    fi

    if [[ "$value" =~ CHANGE_ME|example\.com|your_ ]]; then
        print_warning "$description ($key) 使用默认值: $value"
        ((WARNINGS++))
        return 1
    fi

    print_success "$description ($key) 已配置"
    ((OK++))
    return 0
}

check_length() {
    local key=$1
    local min_length=$2
    local description=$3
    local value=$(grep "^${key}=" .env 2>/dev/null | cut -d'=' -f2- | tr -d '"' | tr -d "'")

    if [ -z "$value" ]; then
        print_error "$description ($key) 未配置"
        ((ERRORS++))
        return 1
    fi

    local length=${#value}
    if [ $length -lt $min_length ]; then
        print_error "$description ($key) 长度不足 (需要至少 $min_length 字符,当前 $length)"
        ((ERRORS++))
        return 1
    fi

    print_success "$description ($key) 长度合格 ($length 字符)"
    ((OK++))
    return 0
}

# ============================================
# 开始检查
# ============================================

print_header "1. 必需配置检查"

check_required "COMPOSE_PROJECT_NAME" "项目名称"
check_required "ONEAUTH_IMAGE" "OneAuth 镜像"
check_required "KRATOS_IMAGE" "Kratos 镜像"
check_required "HYDRA_IMAGE" "Hydra 镜像"

print_header "2. 安全密钥检查"

check_length "HYDRA_SECRETS_SYSTEM" 32 "Hydra 系统密钥"
check_required "KRATOS_COURIER_API_KEY" "Kratos Courier API 密钥"

print_header "3. 数据库配置检查"

# 检查是否使用外部数据库
KRATOS_DSN=$(grep "^KRATOS_DSN=" .env 2>/dev/null | cut -d'=' -f2- | tr -d '"' | tr -d "'")
if [[ "$KRATOS_DSN" =~ postgres:// ]]; then
    print_success "使用外部数据库 (推荐)"
    check_required "KRATOS_DSN" "Kratos 数据库 DSN"
    check_required "HYDRA_DSN" "Hydra 数据库 DSN"
else
    print_warning "未配置外部数据库,将使用容器数据库 (生产环境不推荐)"
    ((WARNINGS++))
    check_required "POSTGRES_USER" "PostgreSQL 用户"
    check_required "POSTGRES_PASSWORD" "PostgreSQL 密码"
fi

print_header "4. URL 配置检查"

check_required "KRATOS_PUBLIC_URL" "Kratos 公开 URL"
check_required "HYDRA_PUBLIC_URL" "Hydra 公开 URL"
check_required "ONEAUTH_WEB_URL" "OneAuth Web URL"

# 检查 URL 是否使用 HTTPS
KRATOS_URL=$(grep "^KRATOS_PUBLIC_URL=" .env | cut -d'=' -f2)
if [[ ! "$KRATOS_URL" =~ ^https:// ]]; then
    print_error "Kratos URL 必须使用 HTTPS (当前: $KRATOS_URL)"
    ((ERRORS++))
else
    print_success "Kratos URL 使用 HTTPS"
    ((OK++))
fi

print_header "5. 短信配置检查 (SMS)"

check_required "SMS_PROVIDER" "短信提供商"
check_required "SMS_ACCESS_KEY_ID" "阿里云 AccessKey ID"
check_required "SMS_ACCESS_KEY_SECRET" "阿里云 AccessKey Secret"
check_required "SMS_SIGN_NAME" "短信签名"
check_required "SMS_TEMPLATE_CODE" "短信模板代码"

print_header "6. 微信配置检查 (可选)"

check_optional "WECHAT_APP_ID" "微信 App ID"
check_optional "WECHAT_APP_SECRET" "微信 App Secret"
check_optional "WECHAT_MINI_APP_ID" "微信小程序 App ID"
check_optional "WECHAT_MINI_APP_SECRET" "微信小程序 App Secret"

print_header "7. 日志级别检查"

LOG_LEVEL=$(grep "^LOG_LEVEL=" .env 2>/dev/null | cut -d'=' -f2- | tr -d '"' | tr -d "'")
if [[ "$LOG_LEVEL" == "debug" ]] || [[ "$LOG_LEVEL" == "info" ]]; then
    print_warning "生产环境建议使用 warn 或 error 日志级别 (当前: $LOG_LEVEL)"
    ((WARNINGS++))
else
    print_success "日志级别合适 (当前: $LOG_LEVEL)"
    ((OK++))
fi

print_header "8. 安全检查"

# 检查是否暴露了不必要的端口
if grep -q "^KRATOS_ADMIN_PORT=" .env && [ "$(grep '^KRATOS_ADMIN_PORT=' .env | cut -d'=' -f2)" != "" ]; then
    print_warning "Kratos Admin 端口已配置,请确保仅内网访问"
    ((WARNINGS++))
fi

if grep -q "^HYDRA_ADMIN_PORT=" .env && [ "$(grep '^HYDRA_ADMIN_PORT=' .env | cut -d'=' -f2)" != "" ]; then
    print_warning "Hydra Admin 端口已配置,请确保仅内网访问"
    ((WARNINGS++))
fi

# ============================================
# 总结
# ============================================
print_header "检查结果汇总"

echo -e "${GREEN}✓ 通过:${NC} $OK"
echo -e "${YELLOW}! 警告:${NC} $WARNINGS"
echo -e "${RED}✗ 错误:${NC} $ERRORS"
echo ""

if [ $ERRORS -gt 0 ]; then
    print_error "发现 $ERRORS 个错误,请修复后再部署!"
    echo ""
    echo "修复步骤:"
    echo "  1. 编辑 .env 文件: ${YELLOW}vi .env${NC}"
    echo "  2. 修正所有标记为 ${RED}✗${NC} 的配置项"
    echo "  3. 重新运行检查: ${YELLOW}./scripts/check-env.sh${NC}"
    echo ""
    exit 1
fi

if [ $WARNINGS -gt 0 ]; then
    print_warning "发现 $WARNINGS 个警告,建议修复后再部署"
    echo ""
    echo "可以选择:"
    echo "  1. 修复警告项 (推荐): ${YELLOW}vi .env${NC}"
    echo "  2. 忽略警告继续部署: ${YELLOW}docker compose up -d${NC}"
    echo ""
    exit 0
fi

print_success "所有配置检查通过! 可以开始部署"
echo ""
echo "下一步:"
echo "  1. 启动服务: ${YELLOW}docker compose up -d${NC}"
echo "  2. 初始化客户端: ${YELLOW}./scripts/init-hydra-clients.sh${NC}"
echo "  3. 验证部署: ${YELLOW}curl https://one-auth.h2os.cloud/health${NC}"
echo ""
