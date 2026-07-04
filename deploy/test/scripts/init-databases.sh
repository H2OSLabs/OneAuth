#!/bin/bash
set -e

# PostgreSQL 多数据库初始化脚本
# 用于在单个 PostgreSQL 实例中创建多个数据库

# 从环境变量读取数据库列表
IFS=',' read -ra DATABASES <<< "$POSTGRES_MULTIPLE_DATABASES"

echo "Creating multiple databases: ${DATABASES[@]}"

for DB in "${DATABASES[@]}"; do
    DB_TRIMMED=$(echo "$DB" | xargs)  # 去除空格
    if [ -n "$DB_TRIMMED" ]; then
        echo "Creating database: $DB_TRIMMED"
        psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" <<-EOSQL
            SELECT 'CREATE DATABASE $DB_TRIMMED'
            WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = '$DB_TRIMMED')\gexec
            GRANT ALL PRIVILEGES ON DATABASE $DB_TRIMMED TO $POSTGRES_USER;
EOSQL
        echo "Database $DB_TRIMMED created successfully"
    fi
done

echo "All databases created successfully"
