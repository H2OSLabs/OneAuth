#!/bin/bash
# 同步主题和 UI 配置到部署目录
# 用法: ./scripts/sync-themes.sh [test|prod|all]

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

SOURCE_THEMES="$ROOT_DIR/config/themes"
SOURCE_UI_CONFIG="$ROOT_DIR/config/ui-config.json"

sync_to_env() {
    local env=$1
    local dest_dir="$ROOT_DIR/deploy/$env/config"

    echo "📦 Syncing to deploy/$env..."

    # 创建目录
    mkdir -p "$dest_dir/themes/fonts"

    # 同步主题 CSS
    cp "$SOURCE_THEMES/base.css" "$dest_dir/themes/"
    cp "$SOURCE_THEMES/default.css" "$dest_dir/themes/"
    cp "$SOURCE_THEMES/synnovator.css" "$dest_dir/themes/"

    # 同步字体
    if [ -d "$SOURCE_THEMES/fonts" ]; then
        cp -r "$SOURCE_THEMES/fonts/"* "$dest_dir/themes/fonts/" 2>/dev/null || true
    fi

    # 同步 UI 配置
    cp "$SOURCE_UI_CONFIG" "$dest_dir/"

    echo "✅ Synced to deploy/$env"
}

case "${1:-all}" in
    test)
        sync_to_env "test"
        ;;
    prod)
        sync_to_env "prod"
        ;;
    all)
        sync_to_env "test"
        sync_to_env "prod"
        ;;
    *)
        echo "Usage: $0 [test|prod|all]"
        exit 1
        ;;
esac

echo ""
echo "🎉 Theme sync complete!"
echo ""
echo "Synced files:"
echo "  - themes/base.css"
echo "  - themes/default.css"
echo "  - themes/synnovator.css"
echo "  - themes/fonts/OPPOSans-H.ttf"
echo "  - ui-config.json"
