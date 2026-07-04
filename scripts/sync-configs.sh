#!/bin/bash
# 配置同步脚本
# 用途: 将核心配置同步到 dev/test/prod 环境

set -e

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

ENV=$1
if [ -z "$ENV" ]; then
    echo -e "${RED}错误: 请指定环境${NC}"
    echo "用法: ./sync-configs.sh [dev|test|prod|all]"
    exit 1
fi

# 获取脚本所在目录的父目录（项目根目录）
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_ROOT="$( cd "$SCRIPT_DIR/.." && pwd )"

echo -e "${GREEN}OneAuth 配置同步工具${NC}"
echo -e "项目根目录: $PROJECT_ROOT"
echo ""

# 同步到指定环境
sync_to_env() {
    local env=$1
    echo -e "${YELLOW}=== 同步配置到 $env 环境 ===${NC}"

    # 1. UI Config
    echo -n "  ✓ UI Config ... "
    cp "$PROJECT_ROOT/config/ui-config.json" "$PROJECT_ROOT/deploy/$env/config/ui-config.json"
    echo -e "${GREEN}完成${NC}"

    # 2. Kratos Schema
    echo -n "  ✓ Kratos Schema ... "
    if [ "$env" = "dev" ]; then
        cp "$PROJECT_ROOT/kratos/identity.schema.json" "$PROJECT_ROOT/deploy/$env/config/identity.schema.json"
    else
        mkdir -p "$PROJECT_ROOT/deploy/$env/config/kratos"
        cp "$PROJECT_ROOT/kratos/identity.schema.json" "$PROJECT_ROOT/deploy/$env/config/kratos/identity.schema.json"
    fi
    echo -e "${GREEN}完成${NC}"

    # 3. Kratos OIDC Mappers (可选)
    if [ -d "$PROJECT_ROOT/kratos" ]; then
        echo -n "  ✓ Kratos OIDC Mappers ... "
        if [ "$env" = "dev" ]; then
            mkdir -p "$PROJECT_ROOT/deploy/$env/config"
            cp "$PROJECT_ROOT/kratos/oidc."*.jsonnet "$PROJECT_ROOT/deploy/$env/config/" 2>/dev/null || true
        else
            mkdir -p "$PROJECT_ROOT/deploy/$env/config/kratos"
            cp "$PROJECT_ROOT/kratos/oidc."*.jsonnet "$PROJECT_ROOT/deploy/$env/config/kratos/" 2>/dev/null || true
        fi
        echo -e "${GREEN}完成${NC}"
    fi

    # 4. Kratos SMS Body Template
    echo -n "  ✓ Kratos SMS Body Template ... "
    if [ "$env" = "dev" ]; then
        cp "$PROJECT_ROOT/kratos/sms-body.jsonnet" "$PROJECT_ROOT/deploy/$env/config/" 2>/dev/null || true
    else
        mkdir -p "$PROJECT_ROOT/deploy/$env/config/kratos"
        cp "$PROJECT_ROOT/kratos/sms-body.jsonnet" "$PROJECT_ROOT/deploy/$env/config/kratos/" 2>/dev/null || true
    fi
    echo -e "${GREEN}完成${NC}"

    # 5. Kratos Courier Templates
    echo -n "  ✓ Kratos Courier Templates ... "
    if [ -d "$PROJECT_ROOT/kratos/courier-templates" ]; then
        if [ "$env" = "dev" ]; then
            mkdir -p "$PROJECT_ROOT/deploy/$env/config/courier-templates"
            cp -r "$PROJECT_ROOT/kratos/courier-templates/"* "$PROJECT_ROOT/deploy/$env/config/courier-templates/" 2>/dev/null || true
        else
            mkdir -p "$PROJECT_ROOT/deploy/$env/config/kratos/courier-templates"
            cp -r "$PROJECT_ROOT/kratos/courier-templates/"* "$PROJECT_ROOT/deploy/$env/config/kratos/courier-templates/" 2>/dev/null || true
        fi
        echo -e "${GREEN}完成${NC}"
    else
        echo -e "${YELLOW}跳过（不存在）${NC}"
    fi

    echo -e "${GREEN}✅ $env 环境配置同步完成${NC}"
    echo ""
}

# 检查需要手动处理的配置
check_manual_configs() {
    local env=$1
    echo -e "${YELLOW}⚠️  以下配置需要手动检查和调整:${NC}"
    echo "  1. deploy/$env/config/kratos.yml - Kratos 主配置"
    echo "     - 更新 public.base_url"
    echo "     - 更新 selfservice URLs"
    echo "     - 更新 cookies.domain"
    echo "     - 更新 secrets (生产环境必须)"
    echo "     - 更新 SMTP 配置"
    echo ""
    echo "  2. deploy/$env/config/hydra.yml - Hydra 配置"
    echo "     - 更新 public URL"
    echo "     - 更新 secrets (生产环境必须)"
    echo "     - 更新 cookies.domain"
    echo ""
    echo "  3. deploy/$env/.env - 环境变量"
    echo "     - 数据库密码"
    echo "     - SMS 凭据"
    echo "     - SMTP 凭据"
    echo "     - OIDC Client 凭据"
    echo ""
}

# 主逻辑
if [ "$ENV" = "all" ]; then
    sync_to_env "dev"
    sync_to_env "test"
    sync_to_env "prod"
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}所有环境配置同步完成！${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    check_manual_configs "dev/test/prod"
else
    if [ "$ENV" != "dev" ] && [ "$ENV" != "test" ] && [ "$ENV" != "prod" ]; then
        echo -e "${RED}错误: 无效的环境 '$ENV'${NC}"
        echo "支持的环境: dev, test, prod, all"
        exit 1
    fi
    sync_to_env "$ENV"
    check_manual_configs "$ENV"
fi

echo -e "${GREEN}提示:${NC} 查看 DEPLOYMENT_CONFIG_SYNC.md 获取详细的配置说明"
