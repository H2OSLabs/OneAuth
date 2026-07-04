#!/usr/bin/env pwsh
# 清空 Kratos 数据库脚本
# 用途：删除所有用户数据，保留表结构，用于测试

Write-Host "================================" -ForegroundColor Cyan
Write-Host "清空 Kratos 数据库" -ForegroundColor Cyan
Write-Host "================================" -ForegroundColor Cyan
Write-Host ""

# 确认操作
$confirmation = Read-Host "此操作将删除所有用户数据！是否继续？(y/N)"
if ($confirmation -ne 'y' -and $confirmation -ne 'Y') {
    Write-Host "操作已取消" -ForegroundColor Yellow
    exit 0
}

Write-Host ""
Write-Host "正在清空数据库..." -ForegroundColor Yellow

# 设置 PostgreSQL 密码
$env:PGPASSWORD = 'postgres'

# 执行 TRUNCATE 命令
$result = psql -U postgres -h localhost -p 5432 -d kratos -c @"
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
"@ 2>&1

if ($LASTEXITCODE -eq 0) {
    Write-Host ""
    Write-Host "✅ 数据库清空成功！" -ForegroundColor Green
    Write-Host ""
    
    # 验证清空结果
    Write-Host "验证数据..." -ForegroundColor Yellow
    psql -U postgres -h localhost -p 5432 -d kratos -c @"
SELECT 
  'identities' as table_name, COUNT(*) as count FROM identities 
UNION ALL 
SELECT 'sessions', COUNT(*) FROM sessions 
UNION ALL 
SELECT 'courier_messages', COUNT(*) FROM courier_messages 
UNION ALL 
SELECT 'flows', COUNT(*) FROM selfservice_registration_flows;
"@
    
    Write-Host ""
    Write-Host "数据库已准备好进行新的测试" -ForegroundColor Green
} else {
    Write-Host ""
    Write-Host "❌ 清空失败！" -ForegroundColor Red
    Write-Host "错误信息：$result" -ForegroundColor Red
    exit 1
}
