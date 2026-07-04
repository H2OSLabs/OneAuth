#!/bin/bash

# OneAuth 测试环境部署包打包脚本
# 用途: 打包核心部署文件，用于上传到服务器

set -e

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

PACKAGE_NAME="oneauth-test-deploy-$(date +%Y%m%d-%H%M%S).tar.gz"

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "OneAuth 测试环境部署包打包工具"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 核心文件列表
FILES=(
    "deploy.sh"
    "deploy.ps1"
    "docker-compose.yml"
    ".env.template"
    "DEPLOY_README.md"
    "README.md"
    "config/"
    "scripts/"
)

echo "打包核心部署文件..."
echo ""

# 创建临时目录
TEMP_DIR=$(mktemp -d)
# 使用 test 作为目录名，更简洁且兼容环境检测
DEPLOY_DIR="$TEMP_DIR/test"
mkdir -p "$DEPLOY_DIR"

# 复制文件
for file in "${FILES[@]}"; do
    if [ -e "$file" ]; then
        echo "  ✓ $file"
        if [ -d "$file" ]; then
            cp -r "$file" "$DEPLOY_DIR/"
        else
            # 保留目录结构复制单个文件
            target_dir=$(dirname "$DEPLOY_DIR/$file")
            mkdir -p "$target_dir"
            cp "$file" "$DEPLOY_DIR/$file"
        fi
    else
        echo "  ✗ $file (不存在)"
    fi
done

# 清理不需要的文件（备份文件等）
echo ""
echo "清理备份文件..."
find "$DEPLOY_DIR/config" -name "*.bak" -type f -delete 2>/dev/null || true
echo "  ✓ 已清理 .bak 文件"

# 转换 Windows 换行符 (CRLF) 为 Linux 换行符 (LF)
echo ""
echo "转换换行符为 Linux 格式..."
if command -v dos2unix &> /dev/null; then
    find "$DEPLOY_DIR" -type f \( -name "*.sh" -o -name "*.yml" -o -name "*.yaml" -o -name "*.json" -o -name "*.jsonnet" -o -name "*.toml" -o -name "*.env*" -o -name "*.md" -o -name "*.conf" -o -name "*.txt" \) -exec dos2unix -q {} \;
    echo "  ✓ 已使用 dos2unix 转换"
else
    # 如果没有 dos2unix，使用 sed 替代
    find "$DEPLOY_DIR" -type f \( -name "*.sh" -o -name "*.yml" -o -name "*.yaml" -o -name "*.json" -o -name "*.jsonnet" -o -name "*.toml" -o -name "*.env*" -o -name "*.md" -o -name "*.conf" -o -name "*.txt" \) -exec sed -i 's/\r$//' {} \;
    echo "  ✓ 已使用 sed 转换"
fi

echo ""
echo "创建压缩包..."

# 打包
cd "$TEMP_DIR"
tar -czf "$SCRIPT_DIR/$PACKAGE_NAME" test/

# 清理临时目录
rm -rf "$TEMP_DIR"

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✓ 打包完成！"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "部署包: $PACKAGE_NAME"
echo "大小: $(du -h "$PACKAGE_NAME" | cut -f1)"
echo ""
echo "上传到服务器:"
echo "  scp $PACKAGE_NAME user@server:/opt/"
echo ""
echo "在服务器上解压:"
echo "  cd /opt"
echo "  tar -xzf $PACKAGE_NAME"
echo "  cd test"
echo "  cp .env.template .env"
echo "  vi .env"
echo "  ./deploy.sh"
echo ""
echo "💡 提示: 解压后目录名为 'test'，可根据需要重命名，但需手动指定环境:"
echo "  mv test oneauth-test"
echo "  cd oneauth-test"
echo "  ./scripts/init-hydra-clients.sh test  # 手动指定环境"
echo ""
