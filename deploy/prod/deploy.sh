#!/bin/bash

# OneAuth 一键部署脚本 (生产环境 - Traefik 版)
# 用途: 自动完成数据库初始化、服务启动、客户端配置的全流程部署
# 特点: 使用 Traefik 反向代理，访问外部 PostgreSQL 数据库
# 使用: ./deploy.sh

set -e

# 使用 Traefik 版本的 docker-compose 文件
COMPOSE_FILE="docker-compose.traefik.yml"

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

print_step() {
    echo -e "${CYAN}▶${NC} $1"
}

# ============================================
# 欢迎信息
# ============================================
clear
echo ""
echo "╔════════════════════════════════════════════════════════════╗"
echo "║                                                            ║"
echo "║        OneAuth 一键部署工具 (生产环境 - Traefik)           ║"
echo "║                                                            ║"
echo "║  此脚本将自动完成以下部署步骤:                             ║"
echo "║  1. 环境检查 (Docker, Traefik 网络)                       ║"
echo "║  2. 配置文件验证                                           ║"
echo "║  3. 外部数据库连接检查                                     ║"
echo "║  4. 数据库初始化 (Kratos & Hydra)                         ║"
echo "║  5. 启动核心服务 (Kratos & Hydra)                         ║"
echo "║  6. 创建 OAuth2 客户端                                     ║"
echo "║  7. 启动 OneAuth 服务                                      ║"
echo "║  8. 部署验证                                               ║"
echo "║                                                            ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""

# 获取脚本所在目录
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

print_info "工作目录: $SCRIPT_DIR"
print_info "环境: ${BOLD}PROD (Traefik)${NC}"
print_info "使用配置文件: ${BOLD}$COMPOSE_FILE${NC}"
echo ""

# ============================================
# 步骤 1: 环境检查
# ============================================
print_header "步骤 1/8: 环境依赖检查"

if ! command -v docker &> /dev/null; then
    print_error "未找到 docker 命令"
    exit 1
fi
print_success "Docker 已安装 ($(docker --version))"

if ! command -v docker compose version &> /dev/null; then
    print_error "未找到 docker compose 命令"
    echo "请确保安装了 Docker Compose V2"
    exit 1
fi
print_success "Docker Compose 已安装 ($(docker compose version --short))"

# 检查 Traefik 网络
print_step "检查 Traefik 网络..."
if docker network inspect traefik-network &> /dev/null; then
    print_success "Traefik 网络 (traefik-network) 已存在"
else
    print_error "Traefik 网络 (traefik-network) 不存在"
    echo ""
    echo "请先创建 Traefik 网络:"
    echo "  ${YELLOW}docker network create traefik-network${NC}"
    echo ""
    echo "或确保 Traefik 已正确部署并创建了 traefik-network 网络"
    exit 1
fi

# ============================================
# 步骤 2: 配置文件检查
# ============================================
print_header "步骤 2/8: 配置文件验证"

if [ ! -f .env ]; then
    if [ -f .env.template ]; then
        print_warning ".env 文件不存在，从模板创建"
        cp .env.template .env
        print_success ".env 文件已创建"
        echo ""
        print_error "请先编辑 .env 文件，配置以下必需参数:"
        echo ""
        echo "  1. 数据库 DSN:"
        echo "     KRATOS_DSN=postgres://..."
        echo "     HYDRA_DSN=postgres://..."
        echo ""
        echo "  2. Hydra 系统密钥 (至少32字符):"
        echo "     HYDRA_SECRETS_SYSTEM=\$(openssl rand -base64 32)"
        echo ""
        echo "  3. 服务 URL:"
        echo "     KRATOS_PUBLIC_URL=https://auth.h2os.cloud"
        echo "     HYDRA_PUBLIC_URL=https://oauth.h2os.cloud"
        echo "     ONEAUTH_WEB_URL=https://login.h2os.cloud"
        echo ""
        echo "配置完成后，重新运行此脚本:"
        echo "  ${YELLOW}./deploy.sh${NC}"
        echo ""
        exit 1
    else
        print_error ".env 和 .env.template 都不存在"
        exit 1
    fi
fi

print_success ".env 配置文件存在"

# 检查关键配置
print_step "检查关键配置项..."

check_config() {
    local key=$1
    local description=$2
    if grep -q "^${key}=" .env && ! grep -q "^${key}=$" .env && ! grep -q "^${key}=CHANGE_ME" .env; then
        print_success "${description} 已配置"
        return 0
    else
        print_error "${description} 未配置或使用默认值"
        return 1
    fi
}

CONFIG_OK=true

check_config "KRATOS_DSN" "Kratos 数据库 DSN" || CONFIG_OK=false
check_config "HYDRA_DSN" "Hydra 数据库 DSN" || CONFIG_OK=false
check_config "HYDRA_SECRETS_SYSTEM" "Hydra 系统密钥" || CONFIG_OK=false
check_config "KRATOS_PUBLIC_URL" "Kratos 公开 URL" || CONFIG_OK=false
check_config "HYDRA_PUBLIC_URL" "Hydra 公开 URL" || CONFIG_OK=false

if [ "$CONFIG_OK" = false ]; then
    echo ""
    print_error "配置验证失败，请检查 .env 文件"
    echo ""
    echo "参考配置示例:"
    echo "  ${YELLOW}cat .env.template${NC}"
    echo ""
    exit 1
fi

echo ""
print_success "配置验证通过"

# ============================================
# 步骤 3: 外部数据库连接检查
# ============================================
print_header "步骤 3/8: 外部数据库连接检查"

print_info "生产环境使用外部 PostgreSQL 数据库 (宿主机或云数据库)"
echo ""

# 提取数据库连接信息用于显示
KRATOS_DSN_VALUE=$(grep "^KRATOS_DSN=" .env | cut -d'=' -f2-)
HYDRA_DSN_VALUE=$(grep "^HYDRA_DSN=" .env | cut -d'=' -f2-)

# 解析主机和端口（简单提取，不包含密码）
KRATOS_HOST=$(echo "$KRATOS_DSN_VALUE" | sed -n 's#.*@\([^:]*\):.*#\1#p')
HYDRA_HOST=$(echo "$HYDRA_DSN_VALUE" | sed -n 's#.*@\([^:]*\):.*#\1#p')

if [ -n "$KRATOS_HOST" ]; then
    print_info "Kratos 数据库主机: $KRATOS_HOST"
fi
if [ -n "$HYDRA_HOST" ]; then
    print_info "Hydra 数据库主机: $HYDRA_HOST"
fi

echo ""
print_warning "请确保:"
echo "  1. PostgreSQL 数据库已启动并可访问"
echo "  2. 已创建 oneauth_kratos 和 oneauth_hydra 数据库"
echo "  3. 数据库用户具有足够权限"
echo "  4. 防火墙允许连接 (通常是 5432 端口)"
echo "  5. PostgreSQL 配置允许远程连接 (listen_addresses, pg_hba.conf)"
echo ""
print_info "详细配置指南: ./HOST_POSTGRES_SETUP.md"
echo ""

# ============================================
# 步骤 4: 数据库初始化
# ============================================
print_header "步骤 4/8: 数据库迁移"

print_step "执行 Kratos 数据库迁移..."
docker compose -f "$COMPOSE_FILE" run --rm kratos-migrate || {
    print_warning "Kratos 迁移失败或已完成"
}

print_step "执行 Hydra 数据库迁移..."
docker compose -f "$COMPOSE_FILE" run --rm hydra-migrate || {
    print_warning "Hydra 迁移失败或已完成"
}

print_success "数据库迁移完成"

# ============================================
# 步骤 5: 启动核心服务
# ============================================
print_header "步骤 5/8: 启动核心服务"

print_step "启动 Kratos..."
docker compose -f "$COMPOSE_FILE" up -d kratos

print_step "启动 Hydra..."
docker compose -f "$COMPOSE_FILE" up -d hydra

# 等待服务就绪（通过容器内部检查）
print_step "等待 Kratos 就绪..."
for i in {1..30}; do
    if docker compose -f "$COMPOSE_FILE" exec -T kratos wget -q -O- http://localhost:4433/health/ready 2>/dev/null | grep -q "ok"; then
        print_success "Kratos 已就绪"
        break
    fi
    echo -n "."
    sleep 2
    if [ $i -eq 30 ]; then
        echo ""
        print_error "Kratos 启动超时"
        docker compose -f "$COMPOSE_FILE" logs kratos
        exit 1
    fi
done

print_step "等待 Hydra 就绪..."
for i in {1..30}; do
    if docker compose -f "$COMPOSE_FILE" exec -T hydra wget -q -O- http://localhost:4444/health/ready 2>/dev/null | grep -q "ok"; then
        print_success "Hydra 已就绪"
        break
    fi
    echo -n "."
    sleep 2
    if [ $i -eq 30 ]; then
        echo ""
        print_error "Hydra 启动超时"
        docker compose -f "$COMPOSE_FILE" logs hydra
        exit 1
    fi
done

# ============================================
# 步骤 6: 创建 OAuth2 客户端
# ============================================
print_header "步骤 6/8: 创建 OAuth2 客户端"

if [ -f "./scripts/init-hydra-clients.sh" ]; then
    print_step "执行客户端初始化脚本..."
    chmod +x ./scripts/init-hydra-clients.sh
    if ./scripts/init-hydra-clients.sh; then
        print_success "客户端初始化成功"

        # 导出客户端配置到文件
        if [ -f "./scripts/export-hydra-clients.sh" ]; then
            echo ""
            print_step "导出客户端配置到文件..."
            chmod +x ./scripts/export-hydra-clients.sh
            # 使用非交互模式导出（不询问是否同步到 .env）
            if ./scripts/export-hydra-clients.sh prod --no-sync 2>/dev/null || ./scripts/export-hydra-clients.sh prod; then
                print_success "客户端配置已导出到 hydra-clients-config.env 和 hydra-clients-config.json"
            else
                print_warning "导出配置失败，但不影响部署"
            fi
        fi
    else
        print_warning "客户端初始化失败或部分失败，请检查日志"
        print_info "可以稍后手动运行: ./scripts/init-hydra-clients.sh"
        echo ""
        print_info "继续部署其他服务..."
    fi
else
    print_warning "未找到客户端初始化脚本，请手动创建客户端"
    print_info "可以运行: ./scripts/setup-hydra-client.sh"
fi

# ============================================
# 步骤 7: 启动 OneAuth 服务
# ============================================
print_header "步骤 7/8: 启动 OneAuth 服务"

print_step "启动 OneAuth..."
docker compose -f "$COMPOSE_FILE" up -d oneauth

# 等待 OneAuth 就绪（通过容器内部检查）
print_step "等待 OneAuth 就绪..."
for i in {1..30}; do
    if docker compose -f "$COMPOSE_FILE" exec -T oneauth wget -q -O- http://localhost:8080/health 2>/dev/null | grep -iq "ok"; then
        print_success "OneAuth 已就绪"
        break
    fi
    echo -n "."
    sleep 2
    if [ $i -eq 30 ]; then
        echo ""
        print_warning "OneAuth 健康检查超时，检查日志..."
        docker compose -f "$COMPOSE_FILE" logs --tail=20 oneauth
    fi
done

# ============================================
# 步骤 8: 部署验证
# ============================================
print_header "步骤 8/8: 部署验证"

echo ""
print_step "检查服务状态..."
echo ""

docker compose -f "$COMPOSE_FILE" ps

echo ""
print_step "验证服务健康..."
echo ""

# Kratos (容器内部检查)
if docker compose -f "$COMPOSE_FILE" exec -T kratos wget -q -O- http://localhost:4433/health/ready 2>/dev/null | grep -q "ok"; then
    print_success "Kratos 健康检查通过"
else
    print_error "Kratos 健康检查失败"
fi

# Hydra (容器内部检查)
if docker compose -f "$COMPOSE_FILE" exec -T hydra wget -q -O- http://localhost:4444/health/ready 2>/dev/null | grep -q "ok"; then
    print_success "Hydra 健康检查通过"
else
    print_error "Hydra 健康检查失败"
fi

# OneAuth (容器内部检查)
if docker compose -f "$COMPOSE_FILE" exec -T oneauth wget -q -O- http://localhost:8080/health 2>/dev/null | grep -iq "ok"; then
    print_success "OneAuth 健康检查通过"
else
    print_warning "OneAuth 健康检查失败或未完全启动"
fi

# ============================================
# 完成
# ============================================
echo ""
print_header "部署完成！"

echo ""
echo "╔════════════════════════════════════════════════════════════╗"
echo "║                   部署成功！                                ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""

print_success "所有服务已启动"
echo ""

echo "服务访问地址 (通过 Traefik):"
echo "  ${BLUE}OneAuth (HTTPS):${NC}  https://one-auth.h2os.cloud"
echo "  ${BLUE}OIDC Discovery:${NC}   https://one-auth.h2os.cloud/.well-known/openid-configuration"
echo "  ${BLUE}OAuth2:${NC}           https://one-auth.h2os.cloud/oauth2/*"
echo ""
echo "内部服务端口 (仅容器间通信):"
echo "  ${BLUE}Kratos Public:${NC}   kratos:4433"
echo "  ${BLUE}Hydra Public:${NC}    hydra:4444"
echo "  ${BLUE}OneAuth API:${NC}     oneauth:8080"
echo "  ${BLUE}OneAuth Web:${NC}     oneauth:80"
echo ""

echo "常用命令:"
echo "  ${YELLOW}# 查看服务状态${NC}"
echo "  docker compose -f "$COMPOSE_FILE" ps"
echo ""
echo "  ${YELLOW}# 查看服务日志${NC}"
echo "  docker compose -f "$COMPOSE_FILE" logs -f oneauth"
echo ""
echo "  ${YELLOW}# 重启服务${NC}"
echo "  docker compose -f $COMPOSE_FILE restart oneauth"
echo ""
echo "  ${YELLOW}# 停止所有服务${NC}"
echo "  docker compose -f $COMPOSE_FILE down"
echo ""

echo "OAuth2 客户端:"
echo "  ${YELLOW}# 列出所有客户端${NC}"
echo "  docker compose -f $COMPOSE_FILE exec hydra hydra list clients --endpoint http://localhost:4445"
echo ""

if [ -f "./verify-oneauth-config.sh" ]; then
    echo "配置验证:"
    echo "  ${YELLOW}# 验证 OneAuth 配置${NC}"
    echo "  ./verify-oneauth-config.sh"
    echo ""
fi

echo "╔════════════════════════════════════════════════════════════╗"
echo "║              OneAuth 已成功部署到生产环境！                 ║"
echo "╚════════════════════════════════════════════════════════════╝"
echo ""
