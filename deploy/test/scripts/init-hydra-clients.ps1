# OneAuth Hydra 客户端一键初始化脚本 (PowerShell)
# 用途: 自动创建所有必要的 Hydra OAuth2 客户端，并更新环境配置
# 适用: test 和 prod 环境

param(
    [Parameter(Mandatory=$false)]
    [ValidateSet("test", "prod")]
    [string]$Env,

    [switch]$Recreate,
    [switch]$DryRun
)

# 错误处理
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

function Write-Error {
    param([string]$Text)
    Write-Host "✗ " -ForegroundColor Red -NoNewline
    Write-Host $Text
}

function Write-Warning {
    param([string]$Text)
    Write-Host "! " -ForegroundColor Yellow -NoNewline
    Write-Host $Text
}

function Write-Info {
    param([string]$Text)
    Write-Host "ℹ " -ForegroundColor Blue -NoNewline
    Write-Host $Text
}

# ============================================
# 欢迎信息
# ============================================
Clear-Host
Write-Host ""
Write-Host "╔════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║                                                            ║" -ForegroundColor Cyan
Write-Host "║       OneAuth Hydra 客户端一键初始化工具                   ║" -ForegroundColor Cyan
Write-Host "║                                                            ║" -ForegroundColor Cyan
Write-Host "║  此脚本将自动创建以下 OAuth2 客户端:                       ║" -ForegroundColor Cyan
Write-Host "║  • oneauth-web           - Web 端应用                     ║" -ForegroundColor Cyan
Write-Host "║  • synnovator-wechat-app - 微信小程序                     ║" -ForegroundColor Cyan
Write-Host "║  • synnovator-web        - Synnovator Web 应用            ║" -ForegroundColor Cyan
Write-Host "║                                                            ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""

# ============================================
# 环境配置
# ============================================
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$DeployDir = Split-Path -Parent $ScriptDir

# 自动检测环境（通过目录名）
$DetectedEnv = Split-Path -Leaf $DeployDir
if ($DetectedEnv -ne "test" -and $DetectedEnv -ne "prod") {
    Write-Error "无法检测环境，请确保脚本位于 deploy/test 或 deploy/prod 目录"
    exit 1
}

# 如果未指定环境，使用检测到的环境
if (-not $Env) {
    $Env = $DetectedEnv
}

if (-not (Test-Path $DeployDir)) {
    Write-Error "部署目录不存在: $DeployDir"
    exit 1
}

Set-Location $DeployDir

Write-Info "工作目录: $DeployDir"
Write-Info "环境: $Env"
if ($Recreate) {
    Write-Warning "模式: 强制重新创建"
}
if ($DryRun) {
    Write-Warning "模式: 演练模式 (不实际执行)"
}
Write-Host ""

# ============================================
# 检查依赖
# ============================================
Write-Header "1. 检查环境依赖"

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-Error "未找到 docker 命令"
    exit 1
}
Write-Success "Docker 已安装"

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-Error "未找到 docker compose 命令"
    exit 1
}
Write-Success "Docker Compose 已安装"

# ============================================
# 检查 Hydra 服务
# ============================================
Write-Header "2. 检查 Hydra 服务状态"

$hydraStatus = docker compose ps hydra 2>&1
if ($hydraStatus -notmatch "Up") {
    Write-Error "Hydra 容器未运行"
    Write-Host ""
    Write-Host "请先启动 Hydra 服务:"
    Write-Host "  docker compose up -d hydra" -ForegroundColor Yellow
    Write-Host ""
    exit 1
}
Write-Success "Hydra 容器运行中"

# 等待 Hydra 就绪
Write-Host "等待 Hydra 就绪..." -NoNewline
for ($i = 1; $i -le 30; $i++) {
    try {
        $health = docker compose exec -T hydra wget -q -O- http://localhost:4444/health/ready 2>&1
        if ($health -match "ok") {
            Write-Host ""
            Write-Success "Hydra 已就绪"
            break
        }
    } catch {}

    Write-Host "." -NoNewline
    Start-Sleep -Seconds 2

    if ($i -eq 30) {
        Write-Host ""
        Write-Error "Hydra 就绪超时"
        exit 1
    }
}

# ============================================
# 定义客户端配置
# ============================================
Write-Header "3. 准备客户端配置"

# 根据环境设置回调 URL
if ($Env -eq "prod") {
    $WebRedirectUri = "https://login.h2os.cloud/callback"
    $SynnovatorRedirectUri = "https://synnovator.h2os.cloud/callback"
    $MiniRedirectUri = "oneauth://callback"
} else {
    $WebRedirectUri = "https://one-auth.agentour.cloud/callback"
    $SynnovatorRedirectUri = "https://synnovator-test.agentour.cloud/callback"
    $MiniRedirectUri = "oneauth://callback"
}

# 客户端配置
$Clients = @{
    'oneauth-web' = @{
        client_id = 'oneauth-web'
        client_name = 'OneAuth Web Application'
        grant_types = @('authorization_code', 'refresh_token')
        response_types = @('code')
        redirect_uris = @($WebRedirectUri)
        scope = 'openid profile email offline'
        token_endpoint_auth_method = 'none'
        skip_consent = $true
    }
    'synnovator-wechat-app' = @{
        client_id = 'synnovator-wechat-app'
        client_name = 'Synnovator WeChat Mini Program'
        grant_types = @('authorization_code', 'refresh_token')
        response_types = @('code')
        redirect_uris = @($MiniRedirectUri)
        scope = 'openid profile offline'
        token_endpoint_auth_method = 'none'
        skip_consent = $true
    }
    'synnovator-web' = @{
        client_id = 'synnovator-web'
        client_name = 'Synnovator Web Application'
        grant_types = @('authorization_code', 'refresh_token')
        response_types = @('code')
        redirect_uris = @($SynnovatorRedirectUri)
        scope = 'openid profile email offline'
        token_endpoint_auth_method = 'none'
        skip_consent = $false
    }
}

Write-Info "将创建 $($Clients.Count) 个客户端:"
foreach ($clientId in $Clients.Keys) {
    Write-Host "  • $clientId"
}
Write-Host ""

if ($DryRun) {
    Write-Warning "演练模式: 显示配置但不实际创建"
    Write-Host ""
    foreach ($clientId in $Clients.Keys) {
        Write-Host "━━━ $clientId ━━━" -ForegroundColor Cyan
        $Clients[$clientId] | ConvertTo-Json -Depth 10
        Write-Host ""
    }
    exit 0
}

# ============================================
# 检查 .env 文件
# ============================================
Write-Header "4. 检查配置文件"

if (-not (Test-Path ".env")) {
    if (Test-Path ".env.template") {
        Write-Warning ".env 文件不存在，从模板创建"
        Copy-Item ".env.template" ".env"
        Write-Success ".env 文件已创建"
    } else {
        Write-Error ".env 和 .env.template 都不存在"
        exit 1
    }
}

# 备份 .env
$BackupFile = ".env.backup.$(Get-Date -Format 'yyyyMMdd_HHmmss')"
Copy-Item ".env" $BackupFile
Write-Success ".env 已备份到 $BackupFile"

# ============================================
# 创建客户端函数
# ============================================
function Create-HydraClient {
    param(
        [string]$ClientId,
        [hashtable]$Config
    )

    Write-Host ""
    Write-Info "处理客户端: $ClientId"

    # 检查客户端是否已存在
    $existing = docker compose exec -T hydra hydra get client $ClientId --endpoint http://localhost:4445 2>&1
    if ($LASTEXITCODE -eq 0) {
        if ($Recreate) {
            Write-Warning "客户端已存在，删除并重新创建"
            docker compose exec -T hydra hydra delete client $ClientId --endpoint http://localhost:4445 | Out-Null
            Write-Success "已删除现有客户端"
        } else {
            Write-Warning "客户端已存在，跳过创建"
            return $true
        }
    }

    # 构建创建命令
    $grantTypes = $Config.grant_types -join ","
    $responseTypes = $Config.response_types -join ","
    $redirectUris = $Config.redirect_uris -join ","

    $cmd = "docker compose exec -T hydra hydra create client " +
           "--endpoint http://localhost:4445 " +
           "--id `"$ClientId`" " +
           "--name `"$($Config.client_name)`" " +
           "--grant-type `"$grantTypes`" " +
           "--response-type `"$responseTypes`" " +
           "--redirect-uri `"$redirectUris`" " +
           "--scope `"$($Config.scope)`" " +
           "--token-endpoint-auth-method `"$($Config.token_endpoint_auth_method)`""

    if ($Config.skip_consent) {
        $cmd += " --skip-consent"
    }

    $cmd += " --format json"

    # 执行创建命令
    $output = Invoke-Expression $cmd 2>&1 | Out-String

    if ($LASTEXITCODE -ne 0) {
        Write-Error "创建客户端失败"
        Write-Host $output
        return $false
    }

    Write-Success "客户端创建成功"

    # 解析 client_secret (如果有)
    try {
        $jsonOutput = $output | ConvertFrom-Json
        $clientSecret = $jsonOutput.client_secret
    } catch {
        $clientSecret = $null
    }

    # 更新 .env 文件
    $envPrefix = $ClientId.ToUpper() -replace '-', '_'
    $envContent = Get-Content ".env"

    # 更新 CLIENT_ID
    $pattern = "^${envPrefix}_CLIENT_ID="
    if ($envContent -match $pattern) {
        $envContent = $envContent -replace $pattern + ".*", "${envPrefix}_CLIENT_ID=$ClientId"
    } else {
        $envContent += "${envPrefix}_CLIENT_ID=$ClientId"
    }

    # 更新 CLIENT_SECRET (如果有)
    if ($clientSecret) {
        $pattern = "^${envPrefix}_CLIENT_SECRET="
        if ($envContent -match $pattern) {
            $envContent = $envContent -replace $pattern + ".*", "${envPrefix}_CLIENT_SECRET=$clientSecret"
        } else {
            $envContent += "${envPrefix}_CLIENT_SECRET=$clientSecret"
        }
        Write-Success "已更新 .env: ${envPrefix}_CLIENT_ID 和 ${envPrefix}_CLIENT_SECRET"
    } else {
        Write-Success "已更新 .env: ${envPrefix}_CLIENT_ID (无 secret，使用 PKCE)"
    }

    $envContent | Set-Content ".env" -NoNewline

    # 验证客户端
    $verify = docker compose exec -T hydra hydra get client $ClientId --endpoint http://localhost:4445 2>&1
    if ($LASTEXITCODE -eq 0) {
        Write-Success "客户端验证成功"
        return $true
    } else {
        Write-Error "客户端验证失败"
        return $false
    }
}

# ============================================
# 批量创建客户端
# ============================================
Write-Header "5. 创建 OAuth2 客户端"

$SuccessCount = 0
$FailedCount = 0

foreach ($clientId in $Clients.Keys) {
    if (Create-HydraClient -ClientId $clientId -Config $Clients[$clientId]) {
        $SuccessCount++
    } else {
        $FailedCount++
    }
}

Write-Host ""
Write-Info "创建结果: 成功 $SuccessCount / 失败 $FailedCount"

# ============================================
# 总结
# ============================================
Write-Header "6. 配置完成"

if ($FailedCount -eq 0) {
    Write-Success "所有客户端创建成功！"
} else {
    Write-Warning "部分客户端创建失败，请检查错误信息"
}

Write-Host ""
Write-Host "配置文件:"
Write-Host "  .env           已更新"
Write-Host "  备份:          $BackupFile"
Write-Host ""

# 显示创建的客户端列表
Write-Host "已创建的客户端:"
foreach ($clientId in $Clients.Keys) {
    $check = docker compose exec -T hydra hydra get client $clientId --endpoint http://localhost:4445 2>&1
    if ($LASTEXITCODE -eq 0) {
        Write-Host "  " -NoNewline
        Write-Host "✓" -ForegroundColor Green -NoNewline
        Write-Host " $clientId"
    } else {
        Write-Host "  " -NoNewline
        Write-Host "✗" -ForegroundColor Red -NoNewline
        Write-Host " $clientId"
    }
}

Write-Host ""
Write-Header "7. 下一步操作"

Write-Host "1. 检查 .env 配置:"
Write-Host "   Get-Content .env | Select-String 'CLIENT'" -ForegroundColor Yellow
Write-Host ""
Write-Host "2. 重启服务以应用配置:"
Write-Host "   docker compose restart oneauth" -ForegroundColor Yellow
Write-Host ""
Write-Host "3. 查看服务日志:"
Write-Host "   docker compose logs -f oneauth" -ForegroundColor Yellow
Write-Host ""
Write-Host "4. 列出所有客户端:"
Write-Host "   docker compose exec hydra hydra list clients --endpoint http://localhost:4445" -ForegroundColor Yellow
Write-Host ""

Write-Host "╔════════════════════════════════════════════════════════════╗" -ForegroundColor Cyan
Write-Host "║                   初始化完成！                              ║" -ForegroundColor Cyan
Write-Host "╚════════════════════════════════════════════════════════════╝" -ForegroundColor Cyan
Write-Host ""
