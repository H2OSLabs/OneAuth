# 本地启动脚本使用说明

## � 环境诊断（推荐首次运行）

在启动之前，建议先运行诊断脚本：

```bash
chmod +x scripts/diagnose.sh
./scripts/diagnose.sh
```

诊断脚本会检查所有依赖和配置，帮助快速定位问题。

## �🚀 快速使用

### Windows (PowerShell)

```powershell
# 进入项目目录
cd d:\Work\h2os.cloud\one-auth

# 运行启动脚本
.\scripts\start-local.ps1
```

### Linux/macOS (Bash)

```bash
# 进入项目目录
cd ~/path/to/one-auth

# 添加执行权限（首次运行）
chmod +x scripts/start-local.sh

# 运行启动脚本
./scripts/start-local.sh
```

### Git Bash on Windows

```bash
# 进入项目目录
cd /d/Work/h2os.cloud/one-auth

# 添加执行权限（首次运行）
chmod +x scripts/start-local.sh

# 运行启动脚本
./scripts/start-local.sh
```

## 📋 前置要求

启动脚本会自动检查以下依赖：

1. **PostgreSQL** - 必须已安装并运行
   ```bash
   # 检查是否安装
   psql --version
   
   # 检查是否运行
   psql -U postgres -c "SELECT 1;"
   ```

2. **Ory Kratos** - 可执行文件
   - 下载：https://github.com/ory/kratos/releases
   - 放置位置：`bin/kratos` 或 `bin/kratos.exe`
   - 或安装到系统 PATH

3. **Go 1.21+** - 用于编译 One-Auth
   ```bash
   go version
   ```

4. **环境配置** - 短信服务配置
   - 创建 `.env.local` 文件
   - 填写阿里云短信参数

## 🔧 配置环境变量

首次运行前，创建配置文件：

```bash
# 复制模板
cp .env.example .env.local

# 编辑配置（Linux/macOS）
nano .env.local

# 或编辑配置（Windows）
notepad .env.local
```

必填配置：
```bash
SMS_ACCESS_KEY_ID=your_access_key_id
SMS_ACCESS_KEY_SECRET=your_access_key_secret
SMS_SIGN_NAME=your_sign_name
SMS_TEMPLATE_CODE=your_template_code
```

## ✅ 脚本功能

启动脚本会依次执行以下步骤：

1. **检查 PostgreSQL** (1/5)
   - 验证数据库连接
   - 如失败，显示数据库创建命令

2. **检查 Kratos** (2/5)
   - 查找 Kratos 可执行文件
   - 如未找到，提示下载地址

3. **初始化数据库** (3/5)
   - 运行 Kratos 数据库迁移
   - 创建必要的表结构

4. **启动 Kratos** (4/5)
   - 后台启动 Kratos 服务
   - 等待健康检查通过
   - 显示 API 地址

5. **启动 One-Auth** (5/5)
   - 加载环境变量
   - 编译 One-Auth（如需要）
   - 启动 API 和 Web 服务器

## 🌐 服务地址

脚本启动后，可访问：

| 服务 | 地址 | 说明 |
|-----|------|------|
| **One-Auth API** | http://localhost:8080 | SMS 验证 API |
| **One-Auth Web** | http://localhost:8081 | Web 界面 |
| **Kratos Public** | http://localhost:4433 | Kratos 公共 API |
| **Kratos Admin** | http://localhost:4434 | Kratos 管理 API |

## 🛑 停止服务

**方式一：Ctrl+C**
- 在运行脚本的终端按 `Ctrl+C`
- 脚本会自动清理并停止所有服务

**方式二：手动停止**

Windows:
```powershell
# 查找进程
Get-Process | Where-Object {$_.ProcessName -match "kratos|one-auth"}

# 停止进程
Stop-Process -Name kratos -Force
Stop-Process -Name one-auth -Force
```

Linux/macOS:
```bash
# 查找进程
ps aux | grep -E "kratos|one-auth"

# 停止进程
pkill kratos
pkill one-auth
```

## 🧪 测试服务

### 1. 健康检查

```bash
# Kratos
curl http://localhost:4433/health/ready
curl http://localhost:4434/health/ready

# One-Auth
curl http://localhost:8080/health
```

### 2. 发送短信验证码

```bash
curl -X POST http://localhost:8080/api/sms/send \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800138000","purpose":"login"}'
```

### 3. 验证码登录

```bash
curl -X POST http://localhost:8080/api/sms/verify \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800138000","code":"123456"}'
```

## ❓ 常见问题

### Q1: PostgreSQL 连接失败

**错误**: `❌ PostgreSQL 未运行`

**解决**:
```bash
# Windows
Start-Service postgresql-x64-14

# Linux
sudo systemctl start postgresql

# macOS
brew services start postgresql
```

### Q2: Kratos 未找到

**错误**: `❌ 未找到 Kratos`

**解决**:
1. 下载 Kratos: https://github.com/ory/kratos/releases/latest
2. 解压到 `bin/kratos` 或 `bin/kratos.exe`
3. 或安装到系统 PATH

详见：[docs/KRATOS_DOWNLOAD.md](../docs/KRATOS_DOWNLOAD.md)

### Q3: 端口被占用

**错误**: `bind: address already in use`

**解决**:
```bash
# Windows - 查看端口占用
netstat -ano | findstr "4433\|4434\|8080\|8081"

# Linux/macOS - 查看端口占用
lsof -i :4433
lsof -i :4434
lsof -i :8080
lsof -i :8081

# 杀死进程
kill -9 <PID>
```

### Q4: 编译失败

**错误**: `❌ 编译失败`

**解决**:
```bash
# 检查 Go 版本
go version  # 需要 1.21+

# 清理缓存
go clean -modcache
go mod tidy

# 手动编译
go build -o bin/one-auth cmd/one-auth/main.go
```

### Q5: 脚本无法执行（Bash）

**错误**: `Permission denied`

**解决**:
```bash
# 添加执行权限
chmod +x scripts/start-local.sh

# 或直接运行
bash scripts/start-local.sh
```

### Q6: 环境变量未生效

**问题**: SMS 配置未加载

**解决**:
1. 确认 `.env.local` 文件存在
2. 检查文件格式（无 BOM，Unix 换行符）
3. 手动导出环境变量：
   ```bash
   export SMS_ACCESS_KEY_ID=xxx
   export SMS_ACCESS_KEY_SECRET=xxx
   ```

## 📝 开发工作流

```bash
# 1. 启动服务
./scripts/start-local.sh

# 2. 修改代码
# 编辑 internal/ 或 web/ 下的文件

# 3. 重新编译
# Ctrl+C 停止服务
rm bin/one-auth  # 删除旧的二进制
./scripts/start-local.sh  # 重新启动（会自动编译）

# 或使用热重载（需要 air）
go install github.com/cosmtrek/air@latest
air
```

## 🔑 Hydra 客户端管理

### 初始化客户端

```bash
# 创建 OAuth2 客户端（生产环境）
./scripts/init-hydra-clients.sh prod

# 测试环境
./scripts/init-hydra-clients.sh test

# 强制重新创建
./scripts/init-hydra-clients.sh prod --recreate
```

### 导出客户端配置

```bash
# Linux/macOS
./scripts/export-hydra-clients.sh prod

# Windows PowerShell
.\scripts\export-hydra-clients.ps1 -Environment prod

# 自动同步到 .env
.\scripts\export-hydra-clients.ps1 -Environment prod -SyncToEnv
```

**输出文件**:
- `deploy/<环境>/hydra-clients-config.env` - 环境变量格式
- `deploy/<环境>/hydra-clients-config.json` - JSON 格式

### 查看客户端配置

```bash
# 方法 1: 查看 .env 文件
cd deploy/prod
cat .env | grep CLIENT

# 方法 2: 直接查询 Hydra
docker compose exec hydra hydra list clients --endpoint http://localhost:4445

# 方法 3: 查看导出的配置文件
cat deploy/prod/hydra-clients-config.env
```

### 配置到多端应用

```bash
# 1. 导出配置
./scripts/export-hydra-clients.sh prod

# 2. 复制到各端应用
cp deploy/prod/hydra-clients-config.env ../synnovator-collection/frontend/.env.hydra
cp deploy/prod/hydra-clients-config.env ../wechat-mini/.env.hydra

# 3. 在应用的 .env 中引用配置
```

详细说明请查看：
- **[docs/HYDRA_CLIENT_MANAGEMENT.md](../docs/HYDRA_CLIENT_MANAGEMENT.md)** - 完整的客户端管理指南
- **[HYDRA_CLIENT_QUICKREF.md](../HYDRA_CLIENT_QUICKREF.md)** - 快速参考卡片

## 🔗 相关文档

- **[LOCAL_TESTING.md](../LOCAL_TESTING.md)** - 完整的本地测试指南
- **[docs/KRATOS_DOWNLOAD.md](../docs/KRATOS_DOWNLOAD.md)** - Kratos 下载详细说明
- **[docs/HYDRA_CLIENT_MANAGEMENT.md](../docs/HYDRA_CLIENT_MANAGEMENT.md)** - Hydra 客户端管理指南
- **[HYDRA_CLIENT_QUICKREF.md](../HYDRA_CLIENT_QUICKREF.md)** - Hydra 客户端快速参考
- **[DEPLOYMENT_GUIDE.md](../DEPLOYMENT_GUIDE.md)** - 生产环境部署
- **[README.md](../README.md)** - 项目概述

---

**提示**: 如果遇到问题，请查看详细文档或提交 Issue。
