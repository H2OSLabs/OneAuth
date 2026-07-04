# 本地测试指南（无 Docker）

本指南帮助你在没有 Docker 的环境中测试 One-Auth 项目。

## 🔧 前置要求

### 必需软件

1. **Go 1.21+**
   ```powershell
   go version
   ```

2. **Node.js 18+**
   ```powershell
   node --version
   npm --version
   ```

3. **PostgreSQL 14+**
   - 下载：https://www.postgresql.org/download/windows/
   - 或使用便携版：https://www.enterprisedb.com/download-postgresql-binaries

4. **Ory Kratos 可执行文件**
   - 下载地址：https://github.com/ory/kratos/releases
   - Windows: `kratos_xxx_windows_amd64.zip`
   - 或使用 Chocolatey: `choco install ory-kratos`
   - **详细下载指南**: [docs/KRATOS_DOWNLOAD.md](docs/KRATOS_DOWNLOAD.md)

## 📥 安装步骤

### 1. 安装 PostgreSQL

```powershell
# 使用 Chocolatey (推荐)
choco install postgresql14 -y

# 或手动下载安装
# https://www.postgresql.org/download/windows/

# 创建数据库
psql -U postgres
CREATE DATABASE kratos;
CREATE USER kratos WITH PASSWORD 'secret';
GRANT ALL PRIVILEGES ON DATABASE kratos TO kratos;
\q
```

### 2. 下载 Kratos 可执行文件

**方式 A: 直接下载**

```powershell
# 访问 https://github.com/ory/kratos/releases
# 下载 kratos_xxx_windows_amd64.zip

# 解压到项目目录
Expand-Archive kratos_xxx_windows_amd64.zip -DestinationPath bin/
Rename-Item bin/kratos_xxx_windows_amd64.exe bin/kratos.exe
```

**方式 B: 使用 Chocolatey**

```powershell
choco install ory-kratos -y
# Kratos 会安装到系统 PATH
```

**方式 C: 从源码编译**

```powershell
git clone https://github.com/ory/kratos.git
cd kratos
go build -tags sqlite -o kratos.exe .
```

### 3. 验证安装

```powershell
# 检查 Kratos 版本
kratos version
# 或
.\bin\kratos.exe version

# 检查 PostgreSQL
psql -U kratos -d kratos -c "SELECT version();"
```

## 🚀 启动服务

### 环境诊断（推荐首次运行）

在启动之前，建议先运行诊断脚本检查环境：

```bash
chmod +x scripts/diagnose.sh
./scripts/diagnose.sh
```

诊断脚本会检查：
- ✅ Go, Node.js, PostgreSQL 安装状态
- ✅ Kratos 可执行文件
- ✅ 数据库连接
- ✅ 项目结构完整性
- ✅ 环境变量配置
- ✅ 端口占用情况

### 快速启动（推荐）

我们提供了自动化启动脚本：

**Windows (PowerShell)**
```powershell
.\scripts\start-local.ps1
```

**Linux/macOS (Bash)**
```bash
chmod +x scripts/start-local.sh
./scripts/start-local.sh
```

脚本会自动：
- ✅ 检查依赖
- ✅ 初始化数据库
- ✅ 启动 Kratos
- ✅ 启动 One-Auth
- ✅ 优雅停止

**如果启动失败**，查看生成的日志：
```bash
cat logs/kratos.log
```

如需手动启动，继续阅读以下步骤。

---

### 手动启动步骤

#### Step 1: 配置环境变量

创建 `.env.local` 文件：

```bash
# 复制模板
cp .env.example .env.local
```

编辑 `.env.local`：

```bash
# PostgreSQL 配置
DSN=postgres://kratos:secret@localhost:5432/kratos?sslmode=disable

# Kratos URLs
KRATOS_PUBLIC_URL=http://localhost:4433
KRATOS_ADMIN_URL=http://localhost:4434

# One-Auth 服务地址
API_ADDR=:8080
WEB_ADDR=:8081  # 改为 8081，避免需要管理员权限

# 阿里云短信配置
SMS_ACCESS_KEY_ID=your_access_key_id
SMS_ACCESS_KEY_SECRET=your_access_key_secret
SMS_SIGN_NAME=your_sign_name
SMS_TEMPLATE_CODE=your_template_code
```

### Step 2: 初始化 Kratos 数据库

```powershell
# 设置环境变量
$env:DSN="postgres://kratos:secret@localhost:5432/kratos?sslmode=disable"

# 运行数据库迁移
kratos migrate sql -e --yes --config kratos/kratos.yml
# 或
.\bin\kratos.exe migrate sql -e --yes --config kratos/kratos.yml
```

### Step 3: 启动 Kratos 服务

**终端 1: Kratos**

```powershell
# 设置环境变量
$env:DSN="postgres://kratos:secret@localhost:5432/kratos?sslmode=disable"
$env:LOG_LEVEL="debug"

# 启动 Kratos
kratos serve all --config kratos/kratos.yml --dev
# 或
.\bin\kratos.exe serve all --config kratos/kratos.yml --dev
```

服务启动后：
- Public API: http://localhost:4433
- Admin API: http://localhost:4434

### Step 4: 构建前端

**终端 2: 前端构建**

```powershell
# 进入前端目录
cd web

# 安装依赖（首次运行）
npm install

# 构建前端
npm run build

# 复制到 embed 目录
Copy-Item -Recurse -Force dist/* ../cmd/one-auth/embed/dist/
```

### Step 5: 启动 One-Auth 服务

**终端 3: One-Auth**

```powershell
# 返回项目根目录
cd ..

# 加载环境变量
Get-Content .env.local | ForEach-Object {
    if ($_ -match '^([^#][^=]+)=(.*)$') {
        [Environment]::SetEnvironmentVariable($matches[1], $matches[2])
    }
}

# 或手动设置
$env:API_ADDR=":8080"
$env:WEB_ADDR=":8081"
$env:KRATOS_PUBLIC_URL="http://localhost:4433"
$env:KRATOS_ADMIN_URL="http://localhost:4434"
$env:SMS_ACCESS_KEY_ID="your_key"
$env:SMS_ACCESS_KEY_SECRET="your_secret"
$env:SMS_SIGN_NAME="your_sign"
$env:SMS_TEMPLATE_CODE="your_template"

# 编译并运行
go run cmd/one-auth/main.go
# 或使用已编译的二进制
.\bin\one-auth.exe
```

服务启动后：
- API Server: http://localhost:8080
- Web Server: http://localhost:8081

## 🧪 测试服务

### 1. 测试健康检查

```powershell
# Kratos
curl http://localhost:4433/health/ready
curl http://localhost:4434/health/ready

# One-Auth
curl http://localhost:8080/health
curl http://localhost:8081/
```

### 2. 测试 SMS API

**发送验证码**

```powershell
curl -X POST http://localhost:8080/api/sms/send `
  -H "Content-Type: application/json" `
  -d '{\"phone\":\"13800138000\",\"purpose\":\"login\"}'
```

**验证码登录**

```powershell
curl -X POST http://localhost:8080/api/sms/verify `
  -H "Content-Type: application/json" `
  -d '{\"phone\":\"13800138000\",\"code\":\"123456\"}'
```

### 3. 测试 Web 界面

打开浏览器访问：
- http://localhost:8081

### 4. 测试 Kratos API

**创建用户**

```powershell
curl -X POST http://localhost:4434/admin/identities `
  -H "Content-Type: application/json" `
  -d '{
    \"schema_id\": \"default\",
    \"traits\": {
      \"email\": \"test@example.com\",
      \"phone\": \"13800138000\"
    }
  }'
```

**查询用户**

```powershell
curl http://localhost:4434/admin/identities
```

## 📋 完整启动脚本

创建 `start-local.ps1`:

```powershell
# One-Auth 本地启动脚本

Write-Host "==================================" -ForegroundColor Cyan
Write-Host "One-Auth 本地测试启动脚本" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan

# 检查 PostgreSQL
Write-Host "`n[1/5] 检查 PostgreSQL..." -ForegroundColor Yellow
$pgStatus = & psql -U kratos -d kratos -c "SELECT 1;" 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ PostgreSQL 未运行或连接失败" -ForegroundColor Red
    Write-Host "请先启动 PostgreSQL 服务" -ForegroundColor Red
    exit 1
}
Write-Host "✅ PostgreSQL 运行正常" -ForegroundColor Green

# 检查 Kratos
Write-Host "`n[2/5] 检查 Kratos..." -ForegroundColor Yellow
if (Test-Path "bin\kratos.exe") {
    $kratosCmd = "bin\kratos.exe"
} elseif (Get-Command kratos -ErrorAction SilentlyContinue) {
    $kratosCmd = "kratos"
} else {
    Write-Host "❌ 未找到 Kratos 可执行文件" -ForegroundColor Red
    Write-Host "请下载: https://github.com/ory/kratos/releases" -ForegroundColor Yellow
    exit 1
}
Write-Host "✅ Kratos 已安装: $kratosCmd" -ForegroundColor Green

# 初始化数据库
Write-Host "`n[3/5] 初始化 Kratos 数据库..." -ForegroundColor Yellow
$env:DSN = "postgres://kratos:secret@localhost:5432/kratos?sslmode=disable"
& $kratosCmd migrate sql -e --yes --config kratos/kratos.yml 2>&1 | Out-Null
Write-Host "✅ 数据库迁移完成" -ForegroundColor Green

# 启动 Kratos
Write-Host "`n[4/5] 启动 Kratos 服务..." -ForegroundColor Yellow
$kratosJob = Start-Job -ScriptBlock {
    param($cmd, $dsn)
    $env:DSN = $dsn
    $env:LOG_LEVEL = "info"
    & $cmd serve all --config kratos/kratos.yml --dev
} -ArgumentList $kratosCmd, $env:DSN

Start-Sleep -Seconds 3

# 检查 Kratos 启动状态
$kratosReady = $false
for ($i = 0; $i -lt 10; $i++) {
    try {
        $response = Invoke-WebRequest -Uri "http://localhost:4433/health/ready" -TimeoutSec 1 -ErrorAction SilentlyContinue
        if ($response.StatusCode -eq 200) {
            $kratosReady = $true
            break
        }
    } catch {}
    Start-Sleep -Seconds 1
}

if (-not $kratosReady) {
    Write-Host "❌ Kratos 启动失败" -ForegroundColor Red
    Stop-Job $kratosJob
    Remove-Job $kratosJob
    exit 1
}
Write-Host "✅ Kratos 运行中 (PID: $($kratosJob.Id))" -ForegroundColor Green
Write-Host "   Public API: http://localhost:4433" -ForegroundColor Gray
Write-Host "   Admin API:  http://localhost:4434" -ForegroundColor Gray

# 加载环境变量
Write-Host "`n[5/5] 启动 One-Auth 服务..." -ForegroundColor Yellow
if (Test-Path ".env.local") {
    Get-Content .env.local | ForEach-Object {
        if ($_ -match '^([^#][^=]+)=(.*)$') {
            [Environment]::SetEnvironmentVariable($matches[1], $matches[2], "Process")
        }
    }
}

# 确保关键环境变量
$env:API_ADDR = ":8080"
$env:WEB_ADDR = ":8081"
$env:KRATOS_PUBLIC_URL = "http://localhost:4433"
$env:KRATOS_ADMIN_URL = "http://localhost:4434"

# 检查是否需要编译
if (-not (Test-Path "bin\one-auth.exe") -or 
    ((Get-Item "cmd\one-auth\main.go").LastWriteTime -gt (Get-Item "bin\one-auth.exe").LastWriteTime)) {
    Write-Host "编译 One-Auth..." -ForegroundColor Gray
    go build -o bin\one-auth.exe cmd\one-auth\main.go
}

Write-Host "✅ 启动 One-Auth..." -ForegroundColor Green
Write-Host "   API Server: http://localhost:8080" -ForegroundColor Gray
Write-Host "   Web Server: http://localhost:8081" -ForegroundColor Gray
Write-Host "`n按 Ctrl+C 停止所有服务" -ForegroundColor Yellow
Write-Host "==================================" -ForegroundColor Cyan

# 运行 One-Auth
try {
    & .\bin\one-auth.exe
} finally {
    Write-Host "`n正在停止服务..." -ForegroundColor Yellow
    Stop-Job $kratosJob -ErrorAction SilentlyContinue
    Remove-Job $kratosJob -ErrorAction SilentlyContinue
    Write-Host "✅ 所有服务已停止" -ForegroundColor Green
}
```

使用方式：

```powershell
# 赋予执行权限
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser

# 运行启动脚本
.\start-local.ps1
```

## 🔧 故障排查

### PostgreSQL 连接失败

```powershell
# 检查 PostgreSQL 服务
Get-Service postgresql*

# 启动服务
Start-Service postgresql-x64-14

# 测试连接
psql -U postgres -c "SELECT 1;"
```

### Kratos 端口占用

```powershell
# 查看端口占用
netstat -ano | findstr "4433"
netstat -ano | findstr "4434"

# 杀死进程
Stop-Process -Id <PID> -Force
```

### One-Auth 编译失败

```powershell
# 清理依赖
go clean -modcache
go mod tidy

# 重新编译
go build -o bin\one-auth.exe cmd\one-auth\main.go
```

## 📝 开发工作流

```powershell
# 1. 修改代码
# 编辑 internal/ 或 web/ 下的文件

# 2. 重新构建
.\scripts\build.ps1

# 3. 重启服务
# Ctrl+C 停止当前服务
.\bin\one-auth.exe

# 或使用热重载（需要安装 air）
go install github.com/cosmtrek/air@latest
air
```

## 🎯 下一步

- [ ] 配置真实的阿里云短信参数
- [ ] 测试完整的 SMS 登录流程
- [ ] 开发前端登录页面
- [ ] 编写单元测试

## 📚 参考资料

- [Ory Kratos 文档](https://www.ory.sh/docs/kratos)
- [PostgreSQL Windows 安装](https://www.postgresql.org/download/windows/)
- [Go 安装指南](https://go.dev/doc/install)
