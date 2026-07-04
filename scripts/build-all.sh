#!/bin/bash
set -e

echo "🚀 Building OneAuth (Web + Go Service)..."
echo ""

# 构建前端
bash ./scripts/build-web.sh

echo ""

# 检查前端构建产物
echo "🔍 Verifying web build output..."
DIST_DIR="cmd/one-auth/embed/dist"
if [ ! -d "$DIST_DIR" ]; then
    echo "❌ Error: Web dist directory not found: $DIST_DIR"
    exit 1
fi

INDEX_HTML="$DIST_DIR/index.html"
if [ ! -f "$INDEX_HTML" ]; then
    echo "❌ Error: index.html not found in $DIST_DIR"
    exit 1
fi

# 获取最新的 JS 文件
LATEST_JS=$(ls -t $DIST_DIR/assets/index-*.js 2>/dev/null | head -1)
if [ -z "$LATEST_JS" ]; then
    echo "❌ Error: No JS bundle found in $DIST_DIR/assets/"
    exit 1
fi

JS_FILENAME=$(basename "$LATEST_JS")
echo "✅ Found web bundle: $JS_FILENAME"
echo "   Modified: $(date -r "$LATEST_JS" '+%Y-%m-%d %H:%M:%S' 2>/dev/null || stat -c %y "$LATEST_JS" 2>/dev/null || echo 'unknown')"

echo ""

# 构建 Go 服务
bash ./scripts/build.sh

echo ""

# 验证 embed 是否包含最新文件
echo "🔍 Verifying embedded files..."
BINARY="bin/one-auth"
if [ -f "bin/one-auth.exe" ]; then
    BINARY="bin/one-auth.exe"
fi

if [ ! -f "$BINARY" ]; then
    echo "❌ Error: Binary not found"
    exit 1
fi

# 使用 strings 或 grep 检查 JS 文件名是否在二进制中
if command -v strings >/dev/null 2>&1; then
    if strings "$BINARY" 2>/dev/null | grep -q "$JS_FILENAME"; then
        echo "✅ Binary includes web bundle: $JS_FILENAME"
    else
        echo "⚠️  Warning: Cannot verify if $JS_FILENAME is embedded"
        echo "   Binary may not include the latest web bundle"
    fi
else
    echo "✅ Binary rebuilt (cannot verify embed without 'strings' tool)"
fi

echo ""
echo "🎉 Full build complete!"
echo "   Binary: $BINARY"
echo "   Web Bundle: $JS_FILENAME"
echo "   Size: $(du -h "$BINARY" 2>/dev/null | cut -f1 || echo 'N/A')"
echo ""
echo "Start with:"
echo "  ./scripts/start-local.sh"
