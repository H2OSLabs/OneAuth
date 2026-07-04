#!/usr/bin/env pwsh
# 创建 Hydra OAuth2 客户端脚本

param(
    [Parameter(Mandatory=$true)]
    [string]$Name,
    
    [Parameter(Mandatory=$true)]
    [string]$RedirectUri,
    
    [string]$Scope = "openid profile email phone",
    
    [string]$HydraAdminUrl = "http://localhost:4445"
)

Write-Host "==================================" -ForegroundColor Cyan
Write-Host "创建 Hydra OAuth2 客户端" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan

$body = @{
    client_name = $Name
    grant_types = @("authorization_code", "refresh_token")
    response_types = @("code", "id_token")
    scope = $Scope
    redirect_uris = @($RedirectUri)
    token_endpoint_auth_method = "client_secret_post"
} | ConvertTo-Json

Write-Host "`n请求参数:" -ForegroundColor Yellow
Write-Host $body -ForegroundColor Gray

try {
    $response = Invoke-RestMethod -Uri "$HydraAdminUrl/admin/clients" `
        -Method POST `
        -ContentType "application/json" `
        -Body $body
    
    Write-Host "`n✅ 客户端创建成功！" -ForegroundColor Green
    Write-Host "`n客户端信息:" -ForegroundColor Cyan
    Write-Host "==================================" -ForegroundColor Cyan
    Write-Host "Client ID:     $($response.client_id)" -ForegroundColor White
    Write-Host "Client Secret: $($response.client_secret)" -ForegroundColor White
    Write-Host "Client Name:   $($response.client_name)" -ForegroundColor White
    Write-Host "Redirect URIs: $($response.redirect_uris -join ', ')" -ForegroundColor White
    Write-Host "Grant Types:   $($response.grant_types -join ', ')" -ForegroundColor White
    Write-Host "Scope:         $($response.scope)" -ForegroundColor White
    Write-Host "==================================" -ForegroundColor Cyan
    
    Write-Host "`n⚠️  请妥善保存 Client Secret，它只会显示一次！" -ForegroundColor Yellow
    
    Write-Host "`n测试授权流程:" -ForegroundColor Cyan
    $authUrl = "$HydraAdminUrl".Replace("4445", "4444") + "/oauth2/auth"
    $testUrl = "${authUrl}?client_id=$($response.client_id)&response_type=code&scope=openid+profile+email&redirect_uri=$RedirectUri&state=test"
    Write-Host $testUrl -ForegroundColor Gray
    
    # 保存到文件
    $clientInfo = @{
        client_id = $response.client_id
        client_secret = $response.client_secret
        client_name = $response.client_name
        redirect_uris = $response.redirect_uris
        grant_types = $response.grant_types
        scope = $response.scope
        created_at = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    }
    
    $outputFile = "hydra-client-$($response.client_id).json"
    $clientInfo | ConvertTo-Json | Out-File -FilePath $outputFile -Encoding UTF8
    Write-Host "`n✅ 客户端信息已保存到: $outputFile" -ForegroundColor Green
    
} catch {
    Write-Host "`n❌ 创建失败！" -ForegroundColor Red
    Write-Host "错误信息: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.ErrorDetails.Message) {
        Write-Host "详细信息: $($_.ErrorDetails.Message)" -ForegroundColor Red
    }
    exit 1
}
