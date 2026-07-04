# OneAuth 本地启动脚本（无 Docker）

Write-Host "==================================" -ForegroundColor Cyan
Write-Host "OneAuth + Hydra 本地测试启动" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan

# 检查 PostgreSQL
Write-Host "`n[1/6] 检查 PostgreSQL..." -ForegroundColor Yellow
try {
    $null = & psql -U kratos -d kratos -c "SELECT 1;" 2>&1
    if ($LASTEXITCODE -ne 0) { throw }
    Write-Host "✅ PostgreSQL 运行正常" -ForegroundColor Green
} catch {
    Write-Host "❌ PostgreSQL 未运行" -ForegroundColor Red
    Write-Host "请先启动 PostgreSQL 并创建数据库：" -ForegroundColor Yellow
    Write-Host "  psql -U postgres" -ForegroundColor Gray
    Write-Host "  CREATE DATABASE kratos;" -ForegroundColor Gray
    Write-Host "  CREATE USER kratos WITH PASSWORD 'secret';" -ForegroundColor Gray
    Write-Host "  GRANT ALL PRIVILEGES ON DATABASE kratos TO kratos;" -ForegroundColor Gray
    exit 1
}

# 检查 Kratos
Write-Host "`n[2/6] 检查 Kratos..." -ForegroundColor Yellow
$kratosCmd = $null
if (Test-Path "bin\kratos.exe") {
    $kratosCmd = ".\bin\kratos.exe"
} elseif (Get-Command kratos -ErrorAction SilentlyContinue) {
    $kratosCmd = "kratos"
}

if (-not $kratosCmd) {
    Write-Host "❌ 未找到 Kratos" -ForegroundColor Red
    Write-Host "请下载 Kratos: https://github.com/ory/kratos/releases/latest" -ForegroundColor Yellow
    Write-Host "将 kratos.exe 放到 bin/ 目录" -ForegroundColor Yellow
    exit 1
}
Write-Host "✅ Kratos 已安装" -ForegroundColor Green

# 检查 Hydra
Write-Host "`n[3/6] 检查 Hydra..." -ForegroundColor Yellow
$hydraCmd = $null
if (Test-Path "bin\hydra.exe") {
    $hydraCmd = ".\bin\hydra.exe"
} elseif (Get-Command hydra -ErrorAction SilentlyContinue) {
    $hydraCmd = "hydra"
}

if (-not $hydraCmd) {
    Write-Host "❌ 未找到 Hydra" -ForegroundColor Red
    Write-Host "请下载 Hydra: https://github.com/ory/hydra/releases/latest" -ForegroundColor Yellow
    Write-Host "将 hydra.exe 放到 bin/ 目录" -ForegroundColor Yellow
    exit 1
}
Write-Host "✅ Hydra 已安装" -ForegroundColor Green

# 初始化数据库
Write-Host "`n[4/6] 初始化数据库..." -ForegroundColor Yellow

# Kratos 数据库迁移
Write-Host "  - Kratos 数据库..." -ForegroundColor Gray
$env:DSN = "postgres://postgres:postgres@localhost:5432/kratos?sslmode=disable"
& $kratosCmd migrate sql -e --yes --config kratos/kratos.local.yml 2>&1 | Out-Null
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Kratos 数据库迁移失败" -ForegroundColor Red
    exit 1
}

# Hydra 数据库迁移
Write-Host "  - Hydra 数据库..." -ForegroundColor Gray
$env:DSN = "postgres://postgres:postgres@localhost:5432/hydra?sslmode=disable"
& $hydraCmd migrate sql -e --yes --config hydra/hydra.local.yml 2>&1 | Out-Null
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Hydra 数据库迁移失败" -ForegroundColor Red
    exit 1
}
Write-Host "✅ 数据库初始化完成" -ForegroundColor Green

# 启动 Kratos
Write-Host "`n[5/6] 启动 Kratos 和 Hydra..." -ForegroundColor Yellow

# 启动 Kratos
Write-Host "  - 启动 Kratos..." -ForegroundColor Gray
$env:DSN = "postgres://postgres:postgres@localhost:5432/kratos?sslmode=disable"
$kratosJob = Start-Job -ScriptBlock {
    param($cmd, $dsn, $configPath)
    $env:DSN = $dsn
    $env:LOG_LEVEL = "info"
    Set-Location $using:PWD
    & $cmd serve all --config $configPath --dev --watch-courier 2>&1
} -ArgumentList $kratosCmd, $env:DSN, "kratos/kratos.local.yml"

# 等待 Kratos 启动
$kratosReady = $false
for ($i = 0; $i -lt 15; $i++) {
    Start-Sleep -Seconds 1
    try {
        $response = Invoke-WebRequest -Uri "http://127.0.0.1:4433/health/ready" -TimeoutSec 1 -ErrorAction Stop -Proxy $null
        if ($response.StatusCode -eq 200) {
            $kratosReady = $true
            break
        }
    } catch {
        Write-Host "." -NoNewline -ForegroundColor Gray
    }
}
Write-Host ""

if (-not $kratosReady) {
    Write-Host "❌ Kratos 启动超时" -ForegroundColor Red
    Stop-Job $kratosJob -ErrorAction SilentlyContinue
    Remove-Job $kratosJob -ErrorAction SilentlyContinue
    exit 1
}
Write-Host "  ✅ Kratos 已启动" -ForegroundColor Green
Write-Host "     http://127.0.0.1:4433 (Public API)" -ForegroundColor Gray
Write-Host "     http://127.0.0.1:4434 (Admin API)" -ForegroundColor Gray

# 启动 Hydra
Write-Host "  - 启动 Hydra..." -ForegroundColor Gray
$env:DSN = "postgres://postgres:postgres@localhost:5432/hydra?sslmode=disable"
$hydraJob = Start-Job -ScriptBlock {
    param($cmd, $dsn, $configPath)
    $env:DSN = $dsn
    $env:LOG_LEVEL = "info"
    Set-Location $using:PWD
    & $cmd serve all --config $configPath --dev 2>&1
} -ArgumentList $hydraCmd, $env:DSN, "hydra/hydra.local.yml"

# 等待 Hydra 启动
$hydraReady = $false
for ($i = 0; $i -lt 15; $i++) {
    Start-Sleep -Seconds 1
    try {
        $response = Invoke-WebRequest -Uri "http://127.0.0.1:4444/health/ready" -TimeoutSec 1 -ErrorAction Stop -Proxy $null
        if ($response.StatusCode -eq 200) {
            $hydraReady = $true
            break
        }
    } catch {
        Write-Host "." -NoNewline -ForegroundColor Gray
    }
}
Write-Host ""

if (-not $hydraReady) {
    Write-Host "❌ Hydra 启动超时" -ForegroundColor Red
    Stop-Job $kratosJob -ErrorAction SilentlyContinue
    Remove-Job $kratosJob -ErrorAction SilentlyContinue
    Stop-Job $hydraJob -ErrorAction SilentlyContinue
    Remove-Job $hydraJob -ErrorAction SilentlyContinue
    exit 1
}
Write-Host "  ✅ Hydra 已启动" -ForegroundColor Green
Write-Host "     http://127.0.0.1:4444 (Public API)" -ForegroundColor Gray
Write-Host "     http://127.0.0.1:4445 (Admin API)" -ForegroundColor Gray

# 启动 OneAuth
Write-Host "`n[6/6] 启动 OneAuth..." -ForegroundColor Yellow

# 加载环境变量
if (Test-Path ".env.local") {
    Get-Content .env.local | ForEach-Object {
        if ($_ -match '^([^#][^=]+)=(.*)$') {
            [Environment]::SetEnvironmentVariable($matches[1].Trim(), $matches[2].Trim(), "Process")
        }
    }
} elseif (Test-Path ".env") {
    Get-Content .env | ForEach-Object {
        if ($_ -match '^([^#][^=]+)=(.*)$') {
            [Environment]::SetEnvironmentVariable($matches[1].Trim(), $matches[2].Trim(), "Process")
        }
    }
}

# 设置关键环境变量
$env:API_ADDR = ":8080"
$env:WEB_ADDR = ":8081"
$env:KRATOS_PUBLIC_URL = "http://127.0.0.1:4433"
$env:KRATOS_ADMIN_URL = "http://127.0.0.1:4434"
$env:HYDRA_PUBLIC_URL = "http://127.0.0.1:4444"
$env:HYDRA_ADMIN_URL = "http://127.0.0.1:4445"

# 检查是否需要编译
if (-not (Test-Path "bin\one-auth.exe")) {
    Write-Host "首次运行，正在编译..." -ForegroundColor Gray
    go build -o bin\one-auth.exe cmd\one-auth\main.go
    if ($LASTEXITCODE -ne 0) {
        Write-Host "❌ 编译失败" -ForegroundColor Red
        Stop-Job $kratosJob -ErrorAction SilentlyContinue
        Remove-Job $kratosJob -ErrorAction SilentlyContinue
        exit 1
    }
}

Write-Host "✅ OneAuth 已启动" -ForegroundColor Green
Write-Host "   http://localhost:8080 (API)" -ForegroundColor Gray
Write-Host "   http://localhost:8081 (Web)" -ForegroundColor Gray
Write-Host "`n==================================" -ForegroundColor Cyan
Write-Host "所有服务运行中！" -ForegroundColor Green
Write-Host "==================================" -ForegroundColor Cyan
Write-Host "Kratos:   http://localhost:4433" -ForegroundColor Cyan
Write-Host "Hydra:    http://localhost:4444" -ForegroundColor Cyan
Write-Host "OneAuth: http://localhost:8081" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan
Write-Host "按 Ctrl+C 停止" -ForegroundColor Yellow

# 运行 OneAuth（阻塞）
try {
    & .\bin\one-auth.exe
} finally {
    Write-Host "`n正在停止服务..." -ForegroundColor Yellow
    Stop-Job $kratosJob -ErrorAction SilentlyContinue
    Remove-Job $kratosJob -ErrorAction SilentlyContinue
    Stop-Job $hydraJob -ErrorAction SilentlyContinue
    Remove-Job $hydraJob -ErrorAction SilentlyContinue
    Write-Host "✅ 已停止" -ForegroundColor Green
}
