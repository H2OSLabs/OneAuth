# OneAuth 瀹屾暣鏋勫缓鑴氭湰 (PowerShell)
# 鐢ㄤ簬 Windows 寮€鍙戠幆澧?

Write-Host "============================================" -ForegroundColor Cyan
Write-Host "OneAuth 瀹屾暣鏋勫缓" -ForegroundColor Cyan
Write-Host "============================================" -ForegroundColor Cyan
Write-Host ""

$ErrorActionPreference = "Stop"

# ============================================
# Step 1: 鏋勫缓鍓嶇
# ============================================
Write-Host "[1/2] 鏋勫缓鍓嶇..." -ForegroundColor Yellow
Write-Host ""

Set-Location web

if (-not (Test-Path "node_modules")) {
    Write-Host "棣栨杩愯锛屽畨瑁呭墠绔緷璧?.." -ForegroundColor Gray
    npm install
}

Write-Host "杩愯鍓嶇鏋勫缓..." -ForegroundColor Gray
npm run build

if ($LASTEXITCODE -ne 0) {
    Write-Host "鉂?鍓嶇鏋勫缓澶辫触" -ForegroundColor Red
    exit 1
}

Set-Location ..

# 妫€鏌ヨ緭鍑?
if (-not (Test-Path "cmd/one-auth/embed/dist/index.html")) {
    Write-Host "鉂?鍓嶇浜х墿鏈壘鍒? -ForegroundColor Red
    exit 1
}

Write-Host "鉁?鍓嶇鏋勫缓鎴愬姛" -ForegroundColor Green
Write-Host ""

# ============================================
# Step 2: 缂栬瘧 Go 鍚庣
# ============================================
Write-Host "[2/2] 缂栬瘧 Go 鍚庣..." -ForegroundColor Yellow
Write-Host ""

Write-Host "涓嬭浇 Go 渚濊禆..." -ForegroundColor Gray
go mod download

Write-Host "缂栬瘧 OneAuth..." -ForegroundColor Gray
go build -ldflags="-w -s" -o bin/one-auth.exe cmd/one-auth/main.go

if ($LASTEXITCODE -ne 0) {
    Write-Host "鉂?Go 缂栬瘧澶辫触" -ForegroundColor Red
    exit 1
}

if (-not (Test-Path "bin/one-auth.exe")) {
    Write-Host "鉂?浜岃繘鍒舵枃浠舵湭鐢熸垚" -ForegroundColor Red
    exit 1
}

Write-Host "鉁?Go 缂栬瘧鎴愬姛" -ForegroundColor Green
Write-Host ""

# ============================================
# 瀹屾垚
# ============================================
Write-Host "============================================" -ForegroundColor Cyan
Write-Host "鉁?鏋勫缓瀹屾垚锛? -ForegroundColor Green
Write-Host "============================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "OneAuth 二进制: bin/one-auth.exe" -ForegroundColor White
$fileSize = (Get-Item "bin/one-auth.exe").Length / 1MB
Write-Host "鏂囦欢澶у皬: $([math]::Round($fileSize, 2)) MB" -ForegroundColor White
Write-Host ""
Write-Host "杩愯鏂瑰紡:" -ForegroundColor Yellow
Write-Host "  .\scripts\start-local.ps1" -ForegroundColor Gray
Write-Host "  鎴? -ForegroundColor Gray
Write-Host "  .\bin\one-auth.exe" -ForegroundColor Gray
Write-Host ""

