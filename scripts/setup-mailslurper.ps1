# MailSlurper 二进制安装脚本（Windows）
# 下载地址: https://github.com/mailslurper/mailslurper/releases

$ErrorActionPreference = "Stop"

Write-Host "=== MailSlurper 安装向导 ===" -ForegroundColor Cyan

# 配置
$MAILSLURPER_VERSION = "1.14.1"
$MAILSLURPER_DIR = "bin"
$MAILSLURPER_DOWNLOAD_URL = "https://github.com/mailslurper/mailslurper/releases/download/$MAILSLURPER_VERSION/mailslurper-$MAILSLURPER_VERSION-windows.zip"
$ZIP_FILE = "$MAILSLURPER_DIR/mailslurper.zip"
$EXTRACT_DIR = "$MAILSLURPER_DIR/mailslurper"

Write-Host "`n步骤 1: 检查是否已下载..." -ForegroundColor Yellow

if (Test-Path "$EXTRACT_DIR/mailslurper.exe") {
    Write-Host "✅ MailSlurper 已存在: $EXTRACT_DIR/mailslurper.exe" -ForegroundColor Green
} else {
    Write-Host "📥 需要下载 MailSlurper..." -ForegroundColor Gray
    
    # 创建目录
    if (-not (Test-Path $MAILSLURPER_DIR)) {
        New-Item -ItemType Directory -Path $MAILSLURPER_DIR | Out-Null
    }
    
    Write-Host "下载地址: $MAILSLURPER_DOWNLOAD_URL" -ForegroundColor Gray
    Write-Host "正在下载..." -ForegroundColor Yellow
    
    try {
        # 下载
        Invoke-WebRequest -Uri $MAILSLURPER_DOWNLOAD_URL -OutFile $ZIP_FILE -UseBasicParsing
        Write-Host "✅ 下载完成" -ForegroundColor Green
        
        # 解压
        Write-Host "正在解压..." -ForegroundColor Yellow
        Expand-Archive -Path $ZIP_FILE -DestinationPath $EXTRACT_DIR -Force
        Write-Host "✅ 解压完成" -ForegroundColor Green
        
        # 清理 zip 文件
        Remove-Item $ZIP_FILE
        
    } catch {
        Write-Host "❌ 下载失败: $_" -ForegroundColor Red
        Write-Host "`n请手动下载:" -ForegroundColor Yellow
        Write-Host "1. 访问: https://github.com/mailslurper/mailslurper/releases" -ForegroundColor Cyan
        Write-Host "2. 下载: mailslurper-$MAILSLURPER_VERSION-windows.zip" -ForegroundColor Cyan
        Write-Host "3. 解压到: $EXTRACT_DIR" -ForegroundColor Cyan
        exit 1
    }
}

Write-Host "`n步骤 2: 创建配置文件..." -ForegroundColor Yellow

$CONFIG_FILE = "$EXTRACT_DIR/config.json"
$CONFIG_CONTENT = @"
{
  "wwwAddress": "0.0.0.0",
  "wwwPort": 8080,
  "serviceAddress": "0.0.0.0",
  "servicePort": 8085,
  "smtpAddress": "0.0.0.0",
  "smtpPort": 1025,
  "dbEngine": "SQLite",
  "dbHost": "",
  "dbPort": 0,
  "dbDatabase": "./mailslurper.db",
  "dbUserName": "",
  "dbPassword": "",
  "maxWorkers": 1000,
  "autoStartBrowser": false,
  "keyFile": "",
  "certFile": "",
  "adminKeyFile": "",
  "adminCertFile": ""
}
"@

Set-Content -Path $CONFIG_FILE -Value $CONFIG_CONTENT -Encoding UTF8
Write-Host "✅ 配置文件已创建: $CONFIG_FILE" -ForegroundColor Green

Write-Host "`n步骤 3: MailSlurper 配置信息" -ForegroundColor Yellow
Write-Host "SMTP 端口: 1025 (Kratos 将发送邮件到这里)" -ForegroundColor Cyan
Write-Host "Web UI: http://localhost:8080 (查看邮件)" -ForegroundColor Cyan
Write-Host "API 端口: 8085 (服务API)" -ForegroundColor Cyan

Write-Host "`n=== 安装完成 ===" -ForegroundColor Green
Write-Host "`n启动 MailSlurper 命令:" -ForegroundColor Yellow
Write-Host "  cd $EXTRACT_DIR" -ForegroundColor Cyan
Write-Host "  .\mailslurper.exe" -ForegroundColor Cyan
Write-Host "`n或使用快捷脚本:" -ForegroundColor Yellow
Write-Host "  .\scripts\start-mailslurper.ps1" -ForegroundColor Cyan

Write-Host "`n下一步: 修改 Kratos 配置使用 MailSlurper" -ForegroundColor Yellow
Write-Host "  运行: .\scripts\configure-kratos-mailslurper.ps1" -ForegroundColor Cyan
