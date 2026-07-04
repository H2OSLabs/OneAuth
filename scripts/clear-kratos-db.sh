#!/bin/bash
# 清空 Kratos 数据库脚本（Bash 版本）
# 用途：删除所有用户数据，保留表结构，用于测试

set -e

echo "================================"
echo "清空 Kratos 数据库"
echo "================================"
echo ""

# 确认操作
read -p "此操作将删除所有用户数据！是否继续？(y/N) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "操作已取消"
    exit 0
fi

echo ""
echo "正在清空数据库..."

# 设置 PostgreSQL 密码
export PGPASSWORD='postgres'

# 执行 TRUNCATE 命令
if psql -U postgres -h localhost -p 5432 -d kratos -c "
TRUNCATE TABLE 
  identities, 
  identity_credentials, 
  identity_credential_identifiers, 
  identity_verifiable_addresses, 
  identity_recovery_addresses, 
  identity_recovery_codes, 
  identity_recovery_tokens, 
  identity_verification_codes, 
  identity_verification_tokens, 
  sessions, 
  session_devices, 
  selfservice_login_flows, 
  selfservice_registration_flows, 
  selfservice_recovery_flows, 
  selfservice_settings_flows, 
  selfservice_verification_flows, 
  courier_messages, 
  courier_message_dispatches, 
  continuity_containers, 
  session_token_exchanges 
CASCADE;
"; then
    echo ""
    echo "✅ 数据库清空成功！"
    echo ""
    
    # 验证清空结果
    echo "验证数据..."
    psql -U postgres -h localhost -p 5432 -d kratos -c "
SELECT 
  'identities' as table_name, COUNT(*) as count FROM identities 
UNION ALL 
SELECT 'sessions', COUNT(*) FROM sessions 
UNION ALL 
SELECT 'courier_messages', COUNT(*) FROM courier_messages 
UNION ALL 
SELECT 'flows', COUNT(*) FROM selfservice_registration_flows;
"
    
    echo ""
    echo "数据库已准备好进行新的测试"
else
    echo ""
    echo "❌ 清空失败！"
    exit 1
fi
