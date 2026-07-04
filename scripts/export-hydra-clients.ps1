# OneAuth Hydra 客户端配置导出脚本 (PowerShell)
# 用途: 导出所有 Hydra OAuth2 客户端的 ID 和 Secret 到文件
# 使用: .\export-hydra-clients.ps1 -Environment <env>

param(
    [Parameter(Mandatory=$true)]
    [ValidateSet("test", "prod", "dev")]
    [string]$Environment,

    [switch]$SyncToEnv = $false
)

# ============================================
# 辅助函数
# ============================================
function Write-Success {
    param([string]$Message)
    Write-Host "✓ $Message" -ForegroundColor Green
}

function Write-Error-Custom {
    param([string]$Message)
    Write-Host "✗ $Message" -ForegroundColor Red
}

function Write-Info {
    param([string]$Message)
    Write-Host "ℹ $Message" -ForegroundColor Blue
}

function Write-Warning-Custom {
    param([string]$Message)
    Write-Host "! $Message" -ForegroundColor Yellow
}

function Write-Header {
    param([string]$Message)
    Write-Host ""
    Write-Host ("━" * 60) -ForegroundColor Cyan
    Write-Host $Message -ForegroundColor White
    Write-Host ("━" * 60) -ForegroundColor Cyan
    Write-Host ""
}

# ============================================
# 环境配置
# ============================================
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Split-Path -Parent $ScriptDir
$DeployDir = Join-Path $ProjectRoot "deploy\$Environment"

if (-not (Test-Path $DeployDir)) {
    Write-Error-Custom "部署目录不存在: $DeployDir"
    exit 1
}

Set-Location $DeployDir

# 输出文件
$OutputFile = "hydra-clients-config.env"
$OutputJson = "hydra-clients-config.json"
$Timestamp = Get-Date -Format "yyyyMMdd_HHmmss"

Write-Info "工作目录: $DeployDir"
Write-Info "环境: $Environment"
Write-Host ""

# ============================================
# 检查 Docker 和 Hydra 服务
# ============================================
Write-Info "检查 Docker 和 Hydra 服务..."

try {
    $composePs = docker compose ps hydra 2>&1
    if ($LASTEXITCODE -ne 0) {
        Write-Error-Custom "无法连接到 Docker Compose"
        exit 1
    }

    if ($composePs -notmatch "Up") {
        Write-Error-Custom "Hydra 容器未运行"
        Write-Host ""
        Write-Host "请先启动 Hydra 服务:"
        Write-Host "  cd $DeployDir" -ForegroundColor Yellow
        Write-Host "  docker compose up -d hydra" -ForegroundColor Yellow
        Write-Host ""
        exit 1
    }

    Write-Success "Hydra 容器运行中"
} catch {
    Write-Error-Custom "检查 Hydra 服务失败: $_"
    exit 1
}

# ============================================
# 获取客户端列表
# ============================================
Write-Info "获取客户端列表..."

try {
    $clientListJson = docker compose exec -T hydra hydra list clients --endpoint http://localhost:4445 --format json 2>&1

    if ($LASTEXITCODE -ne 0) {
        Write-Error-Custom "无法获取客户端列表"
        exit 1
    }

    $clientList = $clientListJson | ConvertFrom-Json
    $clientIds = $clientList.items.client_id

    if ($null -eq $clientIds -or $clientIds.Count -eq 0) {
        Write-Warning-Custom "未找到任何客户端"
        exit 0
    }

    Write-Success "找到 $($clientIds.Count) 个客户端"
    Write-Host ""
} catch {
    Write-Error-Custom "解析客户端列表失败: $_"
    exit 1
}

# ============================================
# 导出客户端配置
# ============================================
Write-Info "正在导出客户端配置..."
Write-Host ""

# 初始化输出内容
$envContent = @"
# OneAuth Hydra 客户端配置
# 生成时间: $(Get-Date -Format "yyyy-MM-dd HH:mm:ss")
# 环境: $Environment

"@

$jsonClients = @()

# 遍历每个客户端
foreach ($clientId in $clientIds) {
    Write-Info "处理客户端: $clientId"

    try {
        # 获取客户端详细信息
        $clientInfoJson = docker compose exec -T hydra hydra get client $clientId --endpoint http://localhost:4445 --format json 2>&1

        if ($LASTEXITCODE -ne 0) {
            Write-Warning-Custom "无法获取客户端 $clientId 的详细信息"
            continue
        }

        $clientInfo = $clientInfoJson | ConvertFrom-Json

        # 提取信息
        $clientName = $clientInfo.client_name
        $clientSecret = $clientInfo.client_secret
        $redirectUris = ($clientInfo.redirect_uris -join ",")
        $grantTypes = ($clientInfo.grant_types -join ",")
        $scope = $clientInfo.scope

        # 转换 client_id 为环境变量格式
        $envPrefix = $clientId.ToUpper() -replace '-', '_'

        # 添加到 .env 内容
        $envContent += "`n# $clientName`n"
        $envContent += "${envPrefix}_CLIENT_ID=$clientId`n"

        if ($clientSecret -and $clientSecret -ne "null") {
            $envContent += "${envPrefix}_CLIENT_SECRET=$clientSecret`n"
            Write-Success "  ✓ Client ID: $clientId (with secret)"
        } else {
            $envContent += "# ${envPrefix}_CLIENT_SECRET=<no-secret-using-pkce>`n"
            Write-Success "  ✓ Client ID: $clientId (PKCE, no secret)"
        }

        $envContent += "${envPrefix}_REDIRECT_URI=$redirectUris`n"

        # 添加到 JSON 数组
        $clientObj = [PSCustomObject]@{
            client_id = $clientId
            client_name = $clientName
            client_secret = if ($clientSecret -and $clientSecret -ne "null") { $clientSecret } else { $null }
            auth_method = if ($clientSecret -and $clientSecret -ne "null") { "client_secret_basic" } else { "none (PKCE)" }
            redirect_uris = $redirectUris
            grant_types = $grantTypes
            scope = $scope
        }

        $jsonClients += $clientObj

    } catch {
        Write-Warning-Custom "处理客户端 $clientId 时出错: $_"
        continue
    }
}

# ============================================
# 保存配置文件
# ============================================
Write-Host ""
Write-Info "保存配置文件..."

# 保存 .env 格式
$envContent | Out-File -FilePath $OutputFile -Encoding UTF8
Write-Success "已保存: $OutputFile"

# 保存 JSON 格式
$jsonOutput = [PSCustomObject]@{
    environment = $Environment
    generated_at = (Get-Date -Format "yyyy-MM-ddTHH:mm:ssZ")
    clients = $jsonClients
}

$jsonOutput | ConvertTo-Json -Depth 10 | Out-File -FilePath $OutputJson -Encoding UTF8
Write-Success "已保存: $OutputJson"

# ============================================
# 同步到 .env 文件
# ============================================
if ($SyncToEnv) {
    Write-Host ""
    Write-Info "同步配置到 .env 文件..."

    if (Test-Path ".env") {
        $backupFile = ".env.backup.$Timestamp"
        Copy-Item ".env" $backupFile
        Write-Success ".env 已备份到: $backupFile"
    }

    # 读取导出的配置
    $configLines = Get-Content $OutputFile

    foreach ($line in $configLines) {
        # 跳过注释和空行
        if ($line -match '^\s*#' -or $line -match '^\s*$') {
            continue
        }

        # 提取键值对
        if ($line -match '^([^=]+)=(.*)$') {
            $key = $matches[1]
            $value = $matches[2]

            # 检查 .env 中是否已存在该配置
            if (Test-Path ".env") {
                $envContent_current = Get-Content ".env" -Raw

                if ($envContent_current -match "(?m)^$key=.*$") {
                    # 更新现有配置
                    $envContent_current = $envContent_current -replace "(?m)^$key=.*$", "$key=$value"
                    $envContent_current | Out-File -FilePath ".env" -Encoding UTF8 -NoNewline
                } else {
                    # 添加新配置
                    Add-Content -Path ".env" -Value "$key=$value"
                }
            } else {
                # 创建新的 .env 文件
                "$key=$value" | Out-File -FilePath ".env" -Encoding UTF8
            }
        }
    }

    Write-Success "配置已同步到 .env 文件"
}

# ============================================
# 完成
# ============================================
Write-Host ""
Write-Header "导出完成！"

Write-Success "配置已导出到以下文件:"
Write-Host "  1. $OutputFile    (环境变量格式)" -ForegroundColor Blue
Write-Host "  2. $OutputJson    (JSON 格式)" -ForegroundColor Blue
Write-Host ""

Write-Host "使用方法:" -ForegroundColor White
Write-Host ""
Write-Host "1. 查看配置:"
Write-Host "   cat $OutputFile" -ForegroundColor Yellow
Write-Host ""
Write-Host "2. 在应用中使用 (复制到各端应用的 .env 文件):"
Write-Host "   # 例如: Synnovator Web 应用" -ForegroundColor Yellow
Write-Host "   cp $OutputFile /path/to/your/app/.env.hydra" -ForegroundColor Yellow
Write-Host ""
Write-Host "3. 查看 JSON 格式:"
Write-Host "   Get-Content $OutputJson | ConvertFrom-Json" -ForegroundColor Yellow
Write-Host ""
Write-Host "4. 同步到 .env 文件 (如果之前没有使用 -SyncToEnv):"
Write-Host "   .\export-hydra-clients.ps1 -Environment $Environment -SyncToEnv" -ForegroundColor Yellow
Write-Host ""

# 显示配置预览
Write-Host "配置预览:" -ForegroundColor White
Write-Host ("━" * 60) -ForegroundColor Cyan
Get-Content $OutputFile | Where-Object { $_ -notmatch '^\s*#' -and $_ -notmatch '^\s*$' } | ForEach-Object {
    Write-Host $_
}
Write-Host ("━" * 60) -ForegroundColor Cyan
Write-Host ""

Write-Info "提示: 该配置文件会在每次运行时被覆盖，请注意备份重要配置"
Write-Host ""
