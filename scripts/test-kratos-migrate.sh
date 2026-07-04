 #!/bin/bash
# 测试 Kratos 数据库迁移

echo "=================================="
echo "测试 Kratos 数据库迁移"
echo "=================================="

# 检查 Kratos
if [ -f "bin/kratos" ]; then
    KRATOS_CMD="./bin/kratos"
elif command -v kratos >/dev/null 2>&1; then
    KRATOS_CMD="kratos"
else
    echo "❌ 未找到 Kratos"
    exit 1
fi

echo "使用 Kratos: $KRATOS_CMD"
echo ""

# 检查版本
echo "Kratos 版本:"
$KRATOS_CMD version
echo ""

# 设置 DSN
export DSN="postgres://postgres:postgres@localhost:5432/kratos?sslmode=disable"
echo "DSN: $DSN"
echo ""

# 测试数据库连接
echo "测试数据库连接..."
psql -U postgres -d kratos -c "SELECT version();"
if [ $? -ne 0 ]; then
    echo "❌ 数据库连接失败"
    exit 1
fi
echo ""

# 运行迁移
echo "运行数据库迁移..."
echo "命令: $KRATOS_CMD migrate sql -e --yes --config kratos/kratos.local.yml"
echo ""

$KRATOS_CMD migrate sql -e --yes --config kratos/kratos.local.yml

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ 迁移成功"
else
    echo ""
    echo "❌ 迁移失败"
    exit 1
fi
