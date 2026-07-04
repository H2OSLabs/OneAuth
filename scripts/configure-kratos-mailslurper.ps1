# 配置 Kratos 使用 MailSlurper（本地开发）
$ErrorActionPreference = "Stop"

Write-Host "=== 配置 Kratos 使用 MailSlurper ===" -ForegroundColor Cyan

$KRATOS_CONFIG = "kratos\kratos.local.yml"

if (-not (Test-Path $KRATOS_CONFIG)) {
    Write-Host "❌ 配置文件不存在: $KRATOS_CONFIG" -ForegroundColor Red
    exit 1
}

Write-Host "正在备份配置文件..." -ForegroundColor Yellow
Copy-Item $KRATOS_CONFIG "$KRATOS_CONFIG.backup.$(Get-Date -Format 'yyyyMMdd_HHmmss')"
Write-Host "✅ 备份完成" -ForegroundColor Green

Write-Host "正在修改 SMTP 配置..." -ForegroundColor Yellow

$config = Get-Content $KRATOS_CONFIG -Raw

# 替换 SMTP 配置为 MailSlurper
$newConfig = $config -replace 'connection_uri:\s*smtps://.*@.*:\d+/\?.*', 'connection_uri: smtp://test:test@localhost:1025/?skip_ssl_verify=true&legacy_ssl=false'

Set-Content -Path $KRATOS_CONFIG -Value $newConfig -Encoding UTF8

Write-Host "✅ 配置已更新" -ForegroundColor Green

Write-Host "`n新的 SMTP 配置:" -ForegroundColor Yellow
Write-Host "  connection_uri: smtp://test:test@localhost:1025/?skip_ssl_verify=true`&legacy_ssl=false" -ForegroundColor Cyan
Write-Host "  from_address: h2oslabs@outlook.com" -ForegroundColor Cyan

Write-Host "`n⚠️  需要重启 Kratos 使配置生效" -ForegroundColor Yellow
Write-Host "1. 停止当前 Kratos 进程" -ForegroundColor Gray
Write-Host "2. 运行: .\scripts\start-local.ps1" -ForegroundColor Gray

Write-Host "`n确认 MailSlurper 正在运行:" -ForegroundColor Yellow
Write-Host "  访问: http://localhost:8080" -ForegroundColor Cyan
Write-Host "  如未启动: .\scripts\start-mailslurper.ps1" -ForegroundColor Cyan

Write-Host "`n=== 配置完成 ===" -ForegroundColor Green
