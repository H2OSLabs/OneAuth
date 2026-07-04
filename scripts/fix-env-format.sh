#!/bin/bash

# .env 文件格式修复脚本
# 用途: 修复常见的 .env 文件格式问题
# 使用: ./scripts/fix-env-format.sh [env-file-path]

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

print_error() {
    echo -e "${RED}✗${NC} $1"
}

print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}!${NC} $1"
}

print_info() {
    echo -e "${YELLOW}ℹ${NC} $1"
}

# 检查参数
ENV_FILE=${1:-.env}

if [ ! -f "$ENV_FILE" ]; then
    print_error "文件不存在: $ENV_FILE"
    exit 1
fi

print_info "检查文件: $ENV_FILE"
echo ""

# 备份原文件
BACKUP_FILE="${ENV_FILE}.backup.$(date +%Y%m%d_%H%M%S)"
cp "$ENV_FILE" "$BACKUP_FILE"
print_success "已备份到: $BACKUP_FILE"

# 问题计数
ISSUES_FOUND=0

# 1. 检查 Windows 换行符 (CRLF)
if grep -q $'\r' "$ENV_FILE"; then
    print_warning "发现 Windows 换行符 (CRLF)，正在转换为 Unix 格式 (LF)..."
    sed -i 's/\r$//' "$ENV_FILE"
    ((ISSUES_FOUND++))
    print_success "已转换换行符"
else
    print_success "换行符格式正确 (LF)"
fi

# 2. 检查并修复常见的语法错误
echo ""
print_info "检查语法错误..."

# 创建临时文件
TEMP_FILE=$(mktemp)

line_num=0
while IFS= read -r line; do
    ((line_num++))

    # 跳过空行和注释
    if [[ -z "$line" ]] || [[ "$line" =~ ^[[:space:]]*# ]]; then
        echo "$line" >> "$TEMP_FILE"
        continue
    fi

    # 检查是否是有效的环境变量行
    if [[ "$line" =~ ^[[:space:]]*([A-Za-z_][A-Za-z0-9_]*)=(.*)$ ]]; then
        var_name="${BASH_REMATCH[1]}"
        var_value="${BASH_REMATCH[2]}"

        # 检查变量值是否包含特殊字符但没有引号
        if [[ "$var_value" =~ [[:space:]] ]] && [[ ! "$var_value" =~ ^[\"\']. ]]; then
            print_warning "行 $line_num: 值包含空格但未使用引号: $var_name"
            # 自动添加引号
            echo "${var_name}=\"${var_value}\"" >> "$TEMP_FILE"
            ((ISSUES_FOUND++))
        else
            echo "$line" >> "$TEMP_FILE"
        fi
    else
        # 不是有效的环境变量行
        if [[ ! "$line" =~ ^[[:space:]]*$ ]]; then
            print_warning "行 $line_num: 无效的格式: $line"
            # 注释掉这一行
            echo "# INVALID LINE: $line" >> "$TEMP_FILE"
            ((ISSUES_FOUND++))
        else
            echo "$line" >> "$TEMP_FILE"
        fi
    fi
done < "$ENV_FILE"

# 替换原文件
mv "$TEMP_FILE" "$ENV_FILE"

# 3. 检查 BOM (Byte Order Mark)
if file "$ENV_FILE" | grep -q "with BOM"; then
    print_warning "发现 BOM 标记，正在移除..."
    sed -i '1s/^\xEF\xBB\xBF//' "$ENV_FILE"
    ((ISSUES_FOUND++))
    print_success "已移除 BOM"
fi

# 4. 删除行尾空格
sed -i 's/[[:space:]]*$//' "$ENV_FILE"

# 5. 验证最终文件
echo ""
print_info "验证修复后的文件..."

# 尝试加载环境变量
if bash -c "set -a; source \"$ENV_FILE\"; set +a" 2>/dev/null; then
    print_success "文件格式验证通过!"
else
    print_error "文件仍存在问题，请手动检查"
    echo ""
    echo "尝试加载时的错误:"
    bash -c "set -a; source \"$ENV_FILE\"; set +a" 2>&1 || true
    echo ""
    echo "可以恢复备份:"
    echo "  mv \"$BACKUP_FILE\" \"$ENV_FILE\""
    exit 1
fi

# 总结
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
if [ $ISSUES_FOUND -eq 0 ]; then
    print_success "未发现问题，文件格式正确"
else
    print_success "已修复 $ISSUES_FOUND 个问题"
fi
echo ""
echo "备份文件: $BACKUP_FILE"
echo "如需恢复: mv \"$BACKUP_FILE\" \"$ENV_FILE\""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
