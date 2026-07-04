#!/usr/bin/env pwsh
# 清空 Hydra 数据库

Write-Host "==================================" -ForegroundColor Cyan
Write-Host "清空 Hydra 数据库" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan

Write-Host "`n⚠️  警告: 此操作将删除所有 Hydra 数据！" -ForegroundColor Yellow
$confirm = Read-Host "确认继续？(yes/no)"

if ($confirm -ne "yes") {
    Write-Host "已取消" -ForegroundColor Gray
    exit 0
}

try {
    Write-Host "`n正在清空数据库..." -ForegroundColor Yellow
    
    # 删除并重建数据库
    $env:PGPASSWORD = "postgres"
    psql -U postgres -h localhost -c "DROP DATABASE IF EXISTS hydra;" 2>&1 | Out-Null
    psql -U postgres -h localhost -c "CREATE DATABASE hydra;" 2>&1 | Out-Null
    
    Write-Host "✅ 数据库已清空" -ForegroundColor Green
    
    # 重新运行迁移
    Write-Host "`n正在重新初始化数据库..." -ForegroundColor Yellow
    $env:DSN = "postgres://postgres:postgres@localhost:5432/hydra?sslmode=disable"
    
    if (Test-Path "bin\hydra.exe") {
        & .\bin\hydra.exe migrate sql -e --yes --config hydra/hydra.local.yml 2>&1 | Out-Null
    } else {
        & hydra migrate sql -e --yes --config hydra/hydra.local.yml 2>&1 | Out-Null
    }
    
    Write-Host "✅ 数据库初始化完成" -ForegroundColor Green
    Write-Host "`n现在可以重新启动服务了" -ForegroundColor Cyan
    
} catch {
    Write-Host "❌ 操作失败！" -ForegroundColor Red
    Write-Host "错误: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}
