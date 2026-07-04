# 启动 MailSlurper
$ErrorActionPreference = "Stop"

$MAILSLURPER_DIR = "bin\mailslurper"
$MAILSLURPER_EXE = "$MAILSLURPER_DIR\mailslurper.exe"

if (-not (Test-Path $MAILSLURPER_EXE)) {
    Write-Host "❌ MailSlurper 未安装" -ForegroundColor Red
    Write-Host "请先运行: .\scripts\setup-mailslurper.ps1" -ForegroundColor Yellow
    exit 1
}

Write-Host "=== 启动 MailSlurper ===" -ForegroundColor Cyan
Write-Host "SMTP 端口: 1025" -ForegroundColor Gray
Write-Host "Web UI: http://localhost:8080" -ForegroundColor Gray
Write-Host "按 Ctrl+C 停止" -ForegroundColor Gray
Write-Host ""

# 切换到 MailSlurper 目录（因为它需要读取 config.json）
Push-Location $MAILSLURPER_DIR
try {
    & .\mailslurper.exe
} finally {
    Pop-Location
}
