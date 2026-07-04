#!/bin/bash

# 修复 PostgreSQL 17 权限问题
# PostgreSQL 15+ 默认不再授予 public schema 的 CREATE 权限

echo "🔧 修复 PostgreSQL 数据库权限..."
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查是否提供了密码参数
POSTGRES_PASSWORD=${1:-"postgres"}

echo "正在连接到数据库..."
echo "数据库: kratos"
echo "用户: postgres"
echo ""

# 授予权限
psql -U postgres -d kratos -c "
-- 授予 kratos 用户对 public schema 的所有权限
GRANT ALL ON SCHEMA public TO kratos;

-- 授予 kratos 用户创建权限
GRANT CREATE ON SCHEMA public TO kratos;

-- 授予 kratos 用户对现有对象的权限
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO kratos;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO kratos;

-- 设置默认权限（对将来创建的对象）
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO kratos;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO kratos;

-- 验证权限
SELECT schema_name, 
       array_agg(privilege_type) as privileges
FROM information_schema.schema_privileges 
WHERE grantee = 'kratos' 
  AND schema_name = 'public'
GROUP BY schema_name;
" 2>&1

EXIT_CODE=$?

if [ $EXIT_CODE -eq 0 ]; then
    echo ""
    echo -e "${GREEN}✅ 权限修复成功！${NC}"
    echo ""
    echo "现在可以运行以下命令："
    echo "  ./scripts/test-kratos-migrate.sh"
    echo "  或"
    echo "  ./scripts/start-local.sh"
else
    echo ""
    echo -e "${RED}❌ 权限修复失败${NC}"
    echo ""
    echo "请尝试以下手动命令："
    echo ""
    echo "psql -U postgres -d kratos << EOF"
    echo "GRANT ALL ON SCHEMA public TO kratos;"
    echo "GRANT CREATE ON SCHEMA public TO kratos;"
    echo "EOF"
fi

exit $EXIT_CODE
