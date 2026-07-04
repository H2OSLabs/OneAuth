#!/bin/bash

# OneAuth Hydra 客户端配置导出脚本
# 用途: 导出所有 Hydra OAuth2 客户端的 ID 和 Secret 到文件
# 使用: ./export-hydra-clients.sh <环境>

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
NC='\033[0m'

# ============================================
# 辅助函数
# ============================================
print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
}

print_info() {
    echo -e "${BLUE}ℹ${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}!${NC} $1"
}

# ============================================
# 检查参数
# ============================================
if [ $# -eq 0 ]; then
    echo -e "${YELLOW}使用方法:${NC}"
    echo "  $0 <环境>"
    echo ""
    echo -e "${YELLOW}环境:${NC}"
    echo "  test    - 测试环境 (deploy/test)"
    echo "  prod    - 生产环境 (deploy/prod)"
    echo "  dev     - 开发环境 (deploy/dev)"
    echo ""
    echo -e "${YELLOW}示例:${NC}"
    echo "  $0 test"
    echo "  $0 prod"
    echo ""
    exit 1
fi

ENV=$1

# 验证环境参数
if [[ "$ENV" != "test" && "$ENV" != "prod" && "$ENV" != "dev" ]]; then
    print_error "无效的环境: $ENV"
    echo "请使用 'test'、'prod' 或 'dev'"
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

# 输出文件
OUTPUT_FILE="hydra-clients-config.env"
OUTPUT_JSON="hydra-clients-config.json"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)

print_info "工作目录: $DEPLOY_DIR"
print_info "环境: ${BOLD}$ENV${NC}"

NO_SYNC=false
# 检查是否传入 --no-sync 参数
for arg in "$@"; do
    if [ "$arg" = "--no-sync" ]; then
        NO_SYNC=true
    fi
done

echo ""

# ============================================
# 检查 Hydra 服务
# ============================================
print_info "检查 Hydra 服务状态..."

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

# ============================================
# 获取客户端列表
# ============================================
print_info "获取客户端列表..."

# 获取所有客户端
CLIENT_LIST=$(docker compose exec -T hydra hydra list clients --endpoint http://localhost:4445 --format json 2>/dev/null)

if [ $? -ne 0 ] || [ -z "$CLIENT_LIST" ]; then
    print_error "无法获取客户端列表"
    exit 1
fi

# 提取客户端 ID
CLIENT_IDS=$(echo "$CLIENT_LIST" | jq -r '.items[].client_id' 2>/dev/null)

if [ -z "$CLIENT_IDS" ]; then
    print_warning "未找到任何客户端"
    exit 0
fi

print_success "找到 $(echo "$CLIENT_IDS" | wc -l) 个客户端"
echo ""

# ============================================
# 导出客户端配置
# ============================================
print_info "正在导出客户端配置..."
echo ""

# 清空输出文件
echo "# OneAuth Hydra 客户端配置" > "$OUTPUT_FILE"
echo "# 生成时间: $(date '+%Y-%m-%d %H:%M:%S')" >> "$OUTPUT_FILE"
echo "# 环境: $ENV" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

# JSON 输出
echo "{" > "$OUTPUT_JSON"
echo "  \"environment\": \"$ENV\"," >> "$OUTPUT_JSON"
echo "  \"generated_at\": \"$(date -u '+%Y-%m-%dT%H:%M:%SZ')\"," >> "$OUTPUT_JSON"
echo "  \"clients\": [" >> "$OUTPUT_JSON"

FIRST=true

# 遍历每个客户端
while IFS= read -r client_id; do
    print_info "处理客户端: ${BOLD}$client_id${NC}"

    # 获取客户端详细信息
    CLIENT_INFO=$(docker compose exec -T hydra hydra get client "$client_id" --endpoint http://localhost:4445 --format json 2>/dev/null)

    if [ $? -ne 0 ]; then
        print_warning "无法获取客户端 $client_id 的详细信息"
        continue
    fi

    # 提取信息
    CLIENT_NAME=$(echo "$CLIENT_INFO" | jq -r '.client_name // ""')
    CLIENT_SECRET=$(echo "$CLIENT_INFO" | jq -r '.client_secret // ""')
    REDIRECT_URIS=$(echo "$CLIENT_INFO" | jq -r '.redirect_uris[] // ""' | tr '\n' ',' | sed 's/,$//')
    GRANT_TYPES=$(echo "$CLIENT_INFO" | jq -r '.grant_types[] // ""' | tr '\n' ',' | sed 's/,$//')
    SCOPE=$(echo "$CLIENT_INFO" | jq -r '.scope // ""')

    # 转换 client_id 为环境变量格式
    ENV_PREFIX=$(echo "$client_id" | tr '[:lower:]-' '[:upper:]_')

    # 写入 .env 格式
    echo "# $CLIENT_NAME" >> "$OUTPUT_FILE"
    echo "${ENV_PREFIX}_CLIENT_ID=$client_id" >> "$OUTPUT_FILE"

    if [ -n "$CLIENT_SECRET" ] && [ "$CLIENT_SECRET" != "null" ]; then
        echo "${ENV_PREFIX}_CLIENT_SECRET=$CLIENT_SECRET" >> "$OUTPUT_FILE"
        print_success "  ✓ Client ID: $client_id (with secret)"
    else
        echo "# ${ENV_PREFIX}_CLIENT_SECRET=<no-secret-using-pkce>" >> "$OUTPUT_FILE"
        print_success "  ✓ Client ID: $client_id (PKCE, no secret)"
    fi

    echo "${ENV_PREFIX}_REDIRECT_URI=$REDIRECT_URIS" >> "$OUTPUT_FILE"
    echo "" >> "$OUTPUT_FILE"

    # 写入 JSON 格式
    if [ "$FIRST" = false ]; then
        echo "    }," >> "$OUTPUT_JSON"
    fi
    FIRST=false

    echo "    {" >> "$OUTPUT_JSON"
    echo "      \"client_id\": \"$client_id\"," >> "$OUTPUT_JSON"
    echo "      \"client_name\": \"$CLIENT_NAME\"," >> "$OUTPUT_JSON"

    if [ -n "$CLIENT_SECRET" ] && [ "$CLIENT_SECRET" != "null" ]; then
        echo "      \"client_secret\": \"$CLIENT_SECRET\"," >> "$OUTPUT_JSON"
        echo "      \"auth_method\": \"client_secret_basic\"," >> "$OUTPUT_JSON"
    else
        echo "      \"client_secret\": null," >> "$OUTPUT_JSON"
        echo "      \"auth_method\": \"none (PKCE)\"," >> "$OUTPUT_JSON"
    fi

    echo "      \"redirect_uris\": \"$REDIRECT_URIS\"," >> "$OUTPUT_JSON"
    echo "      \"grant_types\": \"$GRANT_TYPES\"," >> "$OUTPUT_JSON"
    echo "      \"scope\": \"$SCOPE\"" >> "$OUTPUT_JSON"

done <<< "$CLIENT_IDS"

# 完成 JSON 文件
echo "    }" >> "$OUTPUT_JSON"
echo "  ]" >> "$OUTPUT_JSON"
echo "}" >> "$OUTPUT_JSON"

# ============================================
# 同步到 .env 文件
# ============================================
echo ""

# 根据 NO_SYNC 标志决定是否同步
SHOULD_SYNC=false
if [ "$NO_SYNC" = false ]; then
    print_info "是否要将配置同步到 .env 文件？"
    echo "  当前 .env 文件会被备份"
    read -p "继续? (y/N): " -n 1 -r
    echo

    if [[ $REPLY =~ ^[Yy]$ ]]; then
        SHOULD_SYNC=true
    fi
else
    print_info "跳过同步到 .env 文件 (--no-sync)"
fi

if [ "$SHOULD_SYNC" = true ]; then
    if [ -f .env ]; then
        BACKUP_FILE=".env.backup.$TIMESTAMP"
        cp .env "$BACKUP_FILE"
        print_success ".env 已备份到: $BACKUP_FILE"
    fi

    # 从导出的配置中提取并更新 .env
    while IFS= read -r line; do
        # 跳过注释和空行
        if [[ "$line" =~ ^#.*$ ]] || [ -z "$line" ]; then
            continue
        fi

        # 提取键值对
        KEY=$(echo "$line" | cut -d= -f1)
        VALUE=$(echo "$line" | cut -d= -f2-)

        if [ -n "$KEY" ]; then
            # 检查 .env 中是否已存在该配置
            if grep -q "^${KEY}=" .env 2>/dev/null; then
                # 更新现有配置
                sed -i "s|^${KEY}=.*|${KEY}=$VALUE|" .env
            else
                # 添加新配置
                echo "${KEY}=$VALUE" >> .env
            fi
        fi
    done < "$OUTPUT_FILE"

    print_success "配置已同步到 .env 文件"
else
    print_info "跳过同步到 .env 文件"
fi

# ============================================
# 完成
# ============================================
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "${BOLD}导出完成！${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
print_success "配置已导出到以下文件:"
echo "  ${BLUE}1. $OUTPUT_FILE${NC}    (环境变量格式)"
echo "  ${BLUE}2. $OUTPUT_JSON${NC}    (JSON 格式)"
echo ""

echo "使用方法:"
echo ""
echo "1. 查看配置:"
echo "   ${YELLOW}cat $OUTPUT_FILE${NC}"
echo ""
echo "2. 在应用中使用 (复制到各端应用的 .env 文件):"
echo "   ${YELLOW}# 例如: Synnovator Web 应用${NC}"
echo "   ${YELLOW}cp $OUTPUT_FILE /path/to/your/app/.env.hydra${NC}"
echo ""
echo "3. 查看 JSON 格式 (适合程序化读取):"
echo "   ${YELLOW}cat $OUTPUT_JSON | jq '.'${NC}"
echo ""
echo "4. 提取特定客户端配置:"
echo "   ${YELLOW}cat $OUTPUT_JSON | jq '.clients[] | select(.client_id==\"oneauth-web\")'${NC}"
echo ""

# 显示配置预览
echo "配置预览:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
cat "$OUTPUT_FILE" | grep -v "^#" | grep -v "^$"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

print_info "提示: 该配置文件会在每次运行时被覆盖，请注意备份重要配置"
echo ""
