# 创建 Hydra Web 应用 OAuth2 Client (PowerShell)
# 用于 Web 端 (synnovator-collection/frontend) OAuth2 授权码流程

param(
    [string]$HydraAdminUrl = "http://localhost:4445",
    [string]$ClientId = "oneauth-web",
    [string]$RedirectUri = "http://localhost:3000/callback"
)

Write-Host "=========================================" -ForegroundColor Cyan
Write-Host "Creating Hydra OAuth2 Client for Web" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Configuration:"
Write-Host "  HYDRA_ADMIN_URL: $HydraAdminUrl"
Write-Host "  CLIENT_ID:       $ClientId"
Write-Host "  REDIRECT_URI:    $RedirectUri"
Write-Host ""

# 检查 hydra 命令
if (-not (Test-Path ".\bin\hydra.exe")) {
    Write-Host "❌ Error: hydra.exe not found at .\bin\hydra.exe" -ForegroundColor Red
    Write-Host "Please run: make download-hydra" -ForegroundColor Yellow
    exit 1
}

# 创建 OAuth2 Client
Write-Host "Creating OAuth2 client..." -ForegroundColor Green

$result = & .\bin\hydra.exe create client `
  --endpoint $HydraAdminUrl `
  --name "OneAuth Web Application" `
  --client-id $ClientId `
  --grant-types authorization_code,refresh_token `
  --response-types code `
  --scope "openid,profile,email,offline" `
  --redirect-uris $RedirectUri `
  --token-endpoint-auth-method none `
  --format json

Write-Host $result

Write-Host ""
Write-Host "✅ Web Client created successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host "Next Steps" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "1. Update Frontend .env file:" -ForegroundColor Yellow
Write-Host "   VITE_OAUTH_CLIENT_ID=$ClientId"
Write-Host "   VITE_OAUTH_REDIRECT_URI=$RedirectUri"
Write-Host ""
Write-Host "2. Update OneAuth .env file:" -ForegroundColor Yellow
Write-Host "   WEB_OAUTH_CLIENT_ID=$ClientId"
Write-Host ""
Write-Host "3. Start the services:" -ForegroundColor Yellow
Write-Host "   docker-compose up -d"
Write-Host ""
Write-Host "4. Test OAuth2 login:" -ForegroundColor Yellow
Write-Host "   http://localhost:3000/login"
Write-Host ""
