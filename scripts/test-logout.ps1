# 跨域登出测试脚本 (PowerShell)

$ONEAUTH_URL = "http://localhost:8080"

Write-Host "=========================================" -ForegroundColor Cyan
Write-Host "OneAuth 跨域登出功能测试" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host ""

# 测试1: 使用 session_token 登出 (跨域场景)
Write-Host "测试1: 跨域场景 - 使用 session_token" -ForegroundColor Yellow
Write-Host "-----------------------------------" -ForegroundColor Yellow
$body1 = @{
    access_token = "ory_at_test_token"
    refresh_token = "ory_rt_test_token"
    session_token = "test_session_token"
} | ConvertTo-Json

try {
    $response1 = Invoke-RestMethod -Uri "$ONEAUTH_URL/api/oauth/logout" `
        -Method POST `
        -Headers @{
            "Content-Type" = "application/json"
            "Origin" = "https://external-app.com"
        } `
        -Body $body1
    Write-Host "✅ 响应:" -ForegroundColor Green
    $response1 | ConvertTo-Json
} catch {
    Write-Host "❌ 错误: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""
Write-Host ""

# 测试2: 使用 Cookie 登出 (同域场景)
Write-Host "测试2: 同域场景 - 使用 Cookie" -ForegroundColor Yellow
Write-Host "-----------------------------------" -ForegroundColor Yellow
$body2 = @{
    access_token = "ory_at_test_token"
    refresh_token = "ory_rt_test_token"
} | ConvertTo-Json

try {
    $session = New-Object Microsoft.PowerShell.Commands.WebRequestSession
    $cookie = New-Object System.Net.Cookie
    $cookie.Name = "ory_kratos_session"
    $cookie.Value = "test_cookie_session"
    $cookie.Domain = "localhost"
    $session.Cookies.Add($cookie)

    $response2 = Invoke-RestMethod -Uri "$ONEAUTH_URL/api/oauth/logout" `
        -Method POST `
        -Headers @{
            "Content-Type" = "application/json"
            "Origin" = "http://localhost:8080"
        } `
        -Body $body2 `
        -WebSession $session
    Write-Host "✅ 响应:" -ForegroundColor Green
    $response2 | ConvertTo-Json
} catch {
    Write-Host "❌ 错误: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""
Write-Host ""

# 测试3: 不提供任何 session 信息
Write-Host "测试3: 无Session场景 - 只撤销tokens" -ForegroundColor Yellow
Write-Host "-----------------------------------" -ForegroundColor Yellow
$body3 = @{
    access_token = "ory_at_test_token"
    refresh_token = "ory_rt_test_token"
} | ConvertTo-Json

try {
    $response3 = Invoke-RestMethod -Uri "$ONEAUTH_URL/api/oauth/logout" `
        -Method POST `
        -Headers @{
            "Content-Type" = "application/json"
        } `
        -Body $body3
    Write-Host "✅ 响应:" -ForegroundColor Green
    $response3 | ConvertTo-Json
} catch {
    Write-Host "❌ 错误: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""
Write-Host ""

# 测试4: session_token 优先级测试
Write-Host "测试4: 优先级测试 - session_token 优先于 Cookie" -ForegroundColor Yellow
Write-Host "-----------------------------------" -ForegroundColor Yellow
$body4 = @{
    access_token = "ory_at_test_token"
    refresh_token = "ory_rt_test_token"
    session_token = "body_session_token"
} | ConvertTo-Json

try {
    $session4 = New-Object Microsoft.PowerShell.Commands.WebRequestSession
    $cookie4 = New-Object System.Net.Cookie
    $cookie4.Name = "ory_kratos_session"
    $cookie4.Value = "cookie_session"
    $cookie4.Domain = "localhost"
    $session4.Cookies.Add($cookie4)

    $response4 = Invoke-RestMethod -Uri "$ONEAUTH_URL/api/oauth/logout" `
        -Method POST `
        -Headers @{
            "Content-Type" = "application/json"
        } `
        -Body $body4 `
        -WebSession $session4
    Write-Host "✅ 响应:" -ForegroundColor Green
    $response4 | ConvertTo-Json
} catch {
    Write-Host "❌ 错误: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host "测试完成" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "请检查 OneAuth 日志,确认:" -ForegroundColor White
Write-Host "  - 测试1: 显示 '🔑 Using session_token from request body'" -ForegroundColor White
Write-Host "  - 测试2: 显示 '🍪 Using session from cookie'" -ForegroundColor White
Write-Host "  - 测试3: 显示 'ℹ️  No session token provided'" -ForegroundColor White
Write-Host "  - 测试4: 显示 '🔑 Using session_token from request body'" -ForegroundColor White
