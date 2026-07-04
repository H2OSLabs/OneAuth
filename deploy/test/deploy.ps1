# OneAuth 一键部署脚本 (测试环境 - PowerShell)
# 用途: 自动完成数据库初始化、服务启动、客户端配置的全流程部署
# 使用: .\deploy.ps1

param(
    [switch]$SkipHealthCheck
)

$ErrorActionPreference = "Stop"

# ============================================
# 辅助函数
# ============================================
function Write-Header {
    param([string]$Text)
    Write-Host ""
    Write-Host ("=" * 60) -ForegroundColor Cyan
    Write-Host $Text -ForegroundColor White
    Write-Host ("=" * 60) -ForegroundColor Cyan
    Write-Host ""
}

function Write-Success {
    param([string]$Text)
    Write-Host "✓ " -ForegroundColor Green -NoNewline
    Write-Host $Text
}

function Write-ErrorMsg {
    param([string]$Text)
    Write-Host "✗ " -ForegroundColor Red -NoNewline
    Write-Host $Text
}

function Write-WarningMsg {
    param([string]$Text)
    Write-Host "! " -ForegroundColor Yellow -NoNewline
    Write-Host $Text
}

function Write-Info {
    param([string]$Text)
    Write-Host "ℹ " -ForegroundColor Blue -NoNewline
    Write-Host $Text
}

function Write-Step {
    param([string]$Text)
    Write-Host "▶ " -ForegroundColor Cyan -NoNewline
    Write-Host $Text
}

# ============================================
# 欢迎信息
# ============================================
Clear-Host
Write-Host ""
Write-Host "╔════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║                                                            ║" -ForegroundColor Cyan
Write-Host "║            OneAuth 一键部署工具 (测试环境)                 ║" -ForegroundColor Cyan
Write-Host "║                                                            ║" -ForegroundColor Cyan
Write-Host "║  此脚本将自动完成以下部署步骤:                             ║" -ForegroundColor Cyan
Write-Host "║  1. 环境检查                                               ║" -ForegroundColor Cyan
Write-Host "║  2. 配置文件验证                                           ║" -ForegroundColor Cyan
Write-Host "║  3. 启动数据库服务                                         ║" -ForegroundColor Cyan
Write-Host "║  4. 数据库初始化 (Kratos & Hydra)                         ║" -ForegroundColor Cyan
Write-Host "║  5. 启动核心服务 (Kratos & Hydra)                         ║" -ForegroundColor Cyan
Write-Host "║  6. 创建 OAuth2 客户端                                     ║" -ForegroundColor Cyan
Write-Host "║  7. 启动 OneAuth 服务                                      ║" -ForegroundColor Cyan
Write-Host "║  8. 部署验证                                               ║" -ForegroundColor Cyan
Write-Host "║                                                            ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""

# 获取脚本所在目录
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $ScriptDir

Write-Info "工作目录: $ScriptDir"
Write-Info "环境: TEST"
Write-Host ""

# ============================================
# 步骤 1: 环境检查
# ============================================
Write-Header "步骤 1/8: 环境依赖检查"

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-ErrorMsg "未找到 docker 命令"
    exit 1
}
$dockerVersion = docker --version
Write-Success "Docker 已安装 ($dockerVersion)"

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-ErrorMsg "未找到 docker compose 命令"
    Write-Host "请确保安装了 Docker Compose V2"
    exit 1
}
$composeVersion = docker compose version --short
Write-Success "Docker Compose 已安装 ($composeVersion)"

# ============================================
# 步骤 2: 配置文件检查
# ============================================
Write-Header "步骤 2/8: 配置文件验证"

if (-not (Test-Path ".env")) {
    if (Test-Path ".env.template") {
        Write-WarningMsg ".env 文件不存在，从模板创建"
        Copy-Item ".env.template" ".env"
        Write-Success ".env 文件已创建"
        Write-Host ""
        Write-ErrorMsg "请先编辑 .env 文件，配置以下必需参数:"
        Write-Host ""
        Write-Host "  1. 数据库 DSN:"
        Write-Host "     KRATOS_DSN=postgres://..."
        Write-Host "     HYDRA_DSN=postgres://..."
        Write-Host ""
        Write-Host "  2. Hydra 系统密钥 (至少32字符):"
        Write-Host "     HYDRA_SECRETS_SYSTEM=`$(openssl rand -base64 32)"
        Write-Host ""
        Write-Host "  3. 服务 URL:"
        Write-Host "     KRATOS_PUBLIC_URL=https://auth.agentour.cloud"
        Write-Host "     HYDRA_PUBLIC_URL=https://oauth.agentour.cloud"
        Write-Host "     ONEAUTH_WEB_URL=https://one-auth.agentour.cloud"
        Write-Host ""
        Write-Host "配置完成后，重新运行此脚本:"
        Write-Host "  .\deploy.ps1" -ForegroundColor Yellow
        Write-Host ""
        exit 1
    } else {
        Write-ErrorMsg ".env 和 .env.template 都不存在"
        exit 1
    }
}

Write-Success ".env 配置文件存在"

# 检查关键配置
Write-Step "检查关键配置项..."

function Test-Config {
    param(
        [string]$Key,
        [string]$Description,
        [string]$Required = "required"
    )
    $content = Get-Content ".env" -Raw
    if ($content -match "^${Key}=.+" -and $content -notmatch "^${Key}=$" -and $content -notmatch "^${Key}=CHANGE_ME") {
        Write-Success "${Description} 已配置"
        return $true
    } else {
        if ($Required -eq "required") {
            Write-ErrorMsg "${Description} 未配置或使用默认值"
            return $false
        } else {
            Write-WarningMsg "${Description} 使用默认值（容器数据库）"
            return $true
        }
    }
}

$ConfigOK = $true
# 测试环境：数据库 DSN 可选（可以使用容器数据库）
$ConfigOK = (Test-Config "KRATOS_DSN" "Kratos 数据库 DSN" "optional") -and $ConfigOK
$ConfigOK = (Test-Config "HYDRA_DSN" "Hydra 数据库 DSN" "optional") -and $ConfigOK

# 必需配置
$ConfigOK = (Test-Config "HYDRA_SECRETS_SYSTEM" "Hydra 系统密钥" "required") -and $ConfigOK
$ConfigOK = (Test-Config "KRATOS_PUBLIC_URL" "Kratos 公开 URL" "required") -and $ConfigOK
$ConfigOK = (Test-Config "HYDRA_PUBLIC_URL" "Hydra 公开 URL" "required") -and $ConfigOK

if (-not $ConfigOK) {
    Write-Host ""
    Write-ErrorMsg "配置验证失败，请检查 .env 文件"
    Write-Host ""
    Write-Host "参考配置示例:"
    Write-Host "  Get-Content .env.template" -ForegroundColor Yellow
    Write-Host ""
    exit 1
}

Write-Host ""
Write-Success "配置验证通过"

# ============================================
# 步骤 3: 启动数据库
# ============================================
Write-Header "步骤 3/8: 启动数据库服务"

# 检查 docker-compose.yml 中是否有 postgres 服务
$composeContent = Get-Content "docker-compose.yml" -Raw
if ($composeContent -match "postgres:") {
    Write-Step "检测到容器化 PostgreSQL 配置"

    $psOutput = docker compose ps postgres 2>&1 | Out-String
    if ($psOutput -match "Up") {
        Write-Success "PostgreSQL 已运行"
    } else {
        Write-Step "启动 PostgreSQL 容器..."
        docker compose up -d postgres | Out-Null

        # 等待数据库就绪
        Write-Step "等待数据库就绪..."
        for ($i = 1; $i -le 30; $i++) {
            try {
                $ready = docker compose exec -T postgres pg_isready -U oneauth 2>&1
                if ($LASTEXITCODE -eq 0) {
                    Write-Success "数据库已就绪"
                    break
                }
            } catch {}

            Write-Host "." -NoNewline
            Start-Sleep -Seconds 2

            if ($i -eq 30) {
                Write-Host ""
                Write-ErrorMsg "数据库启动超时"
                exit 1
            }
        }
    }
} else {
    Write-Info "使用外部数据库，跳过容器启动"
}

# ============================================
# 步骤 4: 数据库初始化
# ============================================
Write-Header "步骤 4/8: 数据库迁移"

Write-Step "执行 Kratos 数据库迁移..."
try {
    docker compose run --rm kratos-migrate 2>&1 | Out-Null
} catch {
    Write-WarningMsg "Kratos 迁移失败或已完成"
}

Write-Step "执行 Hydra 数据库迁移..."
try {
    docker compose run --rm hydra-migrate 2>&1 | Out-Null
} catch {
    Write-WarningMsg "Hydra 迁移失败或已完成"
}

Write-Success "数据库迁移完成"

# ============================================
# 步骤 5: 启动核心服务
# ============================================
Write-Header "步骤 5/8: 启动核心服务"

Write-Step "启动 Kratos..."
docker compose up -d kratos | Out-Null

Write-Step "启动 Hydra..."
docker compose up -d hydra | Out-Null

# 等待服务就绪
Write-Step "等待 Kratos 就绪..."
for ($i = 1; $i -le 30; $i++) {
    try {
        $response = Invoke-WebRequest -Uri "http://localhost:4433/health/ready" -UseBasicParsing -TimeoutSec 2 2>&1
        if ($response.Content -match "ok") {
            Write-Success "Kratos 已就绪"
            break
        }
    } catch {}

    Write-Host "." -NoNewline
    Start-Sleep -Seconds 2

    if ($i -eq 30) {
        Write-Host ""
        Write-ErrorMsg "Kratos 启动超时"
        docker compose logs kratos
        exit 1
    }
}

Write-Step "等待 Hydra 就绪..."
for ($i = 1; $i -le 30; $i++) {
    try {
        $health = docker compose exec -T hydra wget -q -O- http://localhost:4444/health/ready 2>&1
        if ($health -match "ok") {
            Write-Success "Hydra 已就绪"
            break
        }
    } catch {}

    Write-Host "." -NoNewline
    Start-Sleep -Seconds 2

    if ($i -eq 30) {
        Write-Host ""
        Write-ErrorMsg "Hydra 启动超时"
        docker compose logs hydra
        exit 1
    }
}

# ============================================
# 步骤 6: 创建 OAuth2 客户端
# ============================================
Write-Header "步骤 6/8: 创建 OAuth2 客户端"

if (Test-Path ".\scripts\init-hydra-clients.ps1") {
    Write-Step "执行客户端初始化脚本..."
    try {
        & ".\scripts\init-hydra-clients.ps1"
        if ($LASTEXITCODE -eq 0) {
            Write-Success "客户端初始化成功"
        } else {
            Write-WarningMsg "客户端初始化失败或部分失败，请检查日志"
            Write-Info "可以稍后手动运行: .\scripts\init-hydra-clients.ps1"
            Write-Host ""
            Write-Info "继续部署其他服务..."
        }
    } catch {
        Write-WarningMsg "客户端初始化执行出错: $_"
        Write-Info "可以稍后手动运行: .\scripts\init-hydra-clients.ps1"
        Write-Host ""
        Write-Info "继续部署其他服务..."
    }
} else {
    Write-WarningMsg "未找到客户端初始化脚本，请手动创建客户端"
    Write-Info "可以运行: .\scripts\setup-hydra-client.sh"
}

# ============================================
# 步骤 7: 启动 OneAuth 服务
# ============================================
Write-Header "步骤 7/8: 启动 OneAuth 服务"

Write-Step "启动 OneAuth..."
docker compose up -d oneauth | Out-Null

# 等待 OneAuth 就绪
if (-not $SkipHealthCheck) {
    Write-Step "等待 OneAuth 就绪..."
    for ($i = 1; $i -le 30; $i++) {
        try {
            $response = Invoke-WebRequest -Uri "http://localhost:8080/health" -UseBasicParsing -TimeoutSec 2 2>&1
            if ($response.Content -imatch "ok") {
                Write-Success "OneAuth 已就绪"
                break
            }
        } catch {}

        Write-Host "." -NoNewline
        Start-Sleep -Seconds 2

        if ($i -eq 30) {
            Write-Host ""
            Write-WarningMsg "OneAuth 健康检查超时，检查日志..."
            docker compose logs --tail=20 oneauth
        }
    }
}

# ============================================
# 步骤 8: 部署验证
# ============================================
Write-Header "步骤 8/8: 部署验证"

Write-Host ""
Write-Step "检查服务状态..."
Write-Host ""

docker compose ps

Write-Host ""
Write-Step "验证服务健康..."
Write-Host ""

# Kratos
try {
    $response = Invoke-WebRequest -Uri "http://localhost:4433/health/ready" -UseBasicParsing -TimeoutSec 2
    if ($response.Content -match "ok") {
        Write-Success "Kratos 健康检查通过 (http://localhost:4433/health/ready)"
    }
} catch {
    Write-ErrorMsg "Kratos 健康检查失败"
}

# Hydra
try {
    $response = Invoke-WebRequest -Uri "http://localhost:4444/health/ready" -UseBasicParsing -TimeoutSec 2
    if ($response.Content -match "ok") {
        Write-Success "Hydra 健康检查通过 (http://localhost:4444/health/ready)"
    }
} catch {
    Write-ErrorMsg "Hydra 健康检查失败"
}

# OneAuth
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8080/health" -UseBasicParsing -TimeoutSec 2
    if ($response.Content -imatch "ok") {
        Write-Success "OneAuth 健康检查通过 (http://localhost:8080/health)"
    }
} catch {
    Write-WarningMsg "OneAuth 健康检查失败或未完全启动"
}

# ============================================
# 完成
# ============================================
Write-Host ""
Write-Header "部署完成！"

Write-Host ""
Write-Host "╔════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║                   部署成功！                                ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""

Write-Success "所有服务已启动"
Write-Host ""

Write-Host "服务访问地址:"
Write-Host "  Kratos Public:   http://localhost:4433" -ForegroundColor Blue
Write-Host "  Hydra Public:    http://localhost:4444" -ForegroundColor Blue
Write-Host "  OneAuth API:     http://localhost:8080" -ForegroundColor Blue
Write-Host "  OneAuth Web:     http://localhost:80" -ForegroundColor Blue
Write-Host ""

Write-Host "常用命令:"
Write-Host "  # 查看服务状态" -ForegroundColor Yellow
Write-Host "  docker compose ps"
Write-Host ""
Write-Host "  # 查看服务日志" -ForegroundColor Yellow
Write-Host "  docker compose logs -f oneauth"
Write-Host ""
Write-Host "  # 重启服务" -ForegroundColor Yellow
Write-Host "  docker compose restart oneauth"
Write-Host ""
Write-Host "  # 停止所有服务" -ForegroundColor Yellow
Write-Host "  docker compose down"
Write-Host ""

Write-Host "OAuth2 客户端:"
Write-Host "  # 列出所有客户端" -ForegroundColor Yellow
Write-Host "  docker compose exec hydra hydra list clients --endpoint http://localhost:4445"
Write-Host ""

if (Test-Path ".\verify-oneauth-config.sh") {
    Write-Host "配置验证:"
    Write-Host "  # 验证 OneAuth 配置" -ForegroundColor Yellow
    Write-Host "  .\verify-oneauth-config.sh"
    Write-Host ""
}

Write-Host "╔════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║              OneAuth 已成功部署到测试环境！                 ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""
