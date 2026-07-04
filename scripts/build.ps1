# PowerShell 构建脚本 - OneAuth
# 用于 Windows 开发环境本地编译

$ErrorActionPreference = "Stop"  # 遇到错误立即退出

Write-Host "============================================" -ForegroundColor Cyan
Write-Host "OneAuth 本地构建脚本 (Windows)" -ForegroundColor Cyan
Write-Host "============================================" -ForegroundColor Cyan

# 项目根目录
$PROJECT_ROOT = Split-Path -Parent $PSScriptRoot
Set-Location $PROJECT_ROOT

Write-Host "项目目录: $PROJECT_ROOT" -ForegroundColor Gray

# ============================================
# Step 1: 构建前端
# ============================================
Write-Host ""
Write-Host "[1/3] 构建前端..." -ForegroundColor Yellow
Set-Location "web"

if (-not (Test-Path "node_modules")) {
    Write-Host "首次运行，安装前端依赖..." -ForegroundColor Gray
    npm install --legacy-peer-deps
}

Write-Host "运行前端构建..." -ForegroundColor Gray
npm run build

if (-not (Test-Path "dist")) {
    Write-Host "❌ 前端构建失败：未找到 dist 目录" -ForegroundColor Red
    exit 1
}

Write-Host "✅ 前端构建成功" -ForegroundColor Green

# ============================================
# Step 2: 复制前端产物到 embed 目录
# ============================================
Write-Host ""
Write-Host "[2/3] 复制前端产物..." -ForegroundColor Yellow
Set-Location $PROJECT_ROOT

$EMBED_DIR = "cmd\one-auth\embed\dist"
if (Test-Path $EMBED_DIR) {
    Remove-Item -Recurse -Force $EMBED_DIR
}
New-Item -ItemType Directory -Path $EMBED_DIR -Force | Out-Null

Copy-Item -Path "web\dist\*" -Destination $EMBED_DIR -Recurse -Force

Write-Host "✅ 前端文件已复制到 $EMBED_DIR" -ForegroundColor Green

# ============================================
# Step 3: 编译 Go 后端
# ============================================
Write-Host ""
Write-Host "[3/3] 编译 Go 后端..." -ForegroundColor Yellow

# 确保依赖已下载
Write-Host "检查 Go 依赖..." -ForegroundColor Gray
go mod tidy

Set-Location "cmd\one-auth"

# 编译
Write-Host "正在编译 OneAuth..." -ForegroundColor Gray
go build -ldflags="-w -s" -o "..\..\bin\one-auth.exe" .

Set-Location $PROJECT_ROOT

if (-not (Test-Path "bin\one-auth.exe")) {
    Write-Host "❌ Go 编译失败：未找到二进制文件" -ForegroundColor Red
    exit 1
}

Write-Host "✅ Go 编译成功" -ForegroundColor Green

# ============================================
# 完成
# ============================================
Write-Host ""
Write-Host "============================================" -ForegroundColor Cyan
Write-Host "✅ 构建完成！" -ForegroundColor Green
Write-Host "============================================" -ForegroundColor Cyan
Write-Host "OneAuth 二进制: bin\one-auth.exe" -ForegroundColor Gray
Write-Host ""
Write-Host "运行方式：" -ForegroundColor Yellow
Write-Host '  $env:SMS_ACCESS_KEY_ID="your_key"' -ForegroundColor Gray
Write-Host '  $env:SMS_ACCESS_KEY_SECRET="your_secret"' -ForegroundColor Gray
Write-Host '  $env:KRATOS_PUBLIC_URL="http://localhost:4433"' -ForegroundColor Gray
Write-Host '  $env:KRATOS_ADMIN_URL="http://localhost:4434"' -ForegroundColor Gray
Write-Host "  .\bin\one-auth.exe" -ForegroundColor Gray
Write-Host ""
