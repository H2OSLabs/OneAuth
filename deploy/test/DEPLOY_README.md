# OneAuth 测试环境部署包

## 📦 部署包说明

此目录是 OneAuth 测试环境的**完整独立部署包**，包含所有必要的配置文件和脚本。

### 适用场景

✅ 直接拷贝到服务器进行部署
✅ 修改 `.env` 后一键启动所有服务
✅ 自动完成数据库初始化和客户端配置
✅ 无需依赖项目源代码

## 🚀 快速部署

### 方式一：一键部署（推荐）

#### Linux/macOS

```bash
# 1. 编辑配置文件
cp .env.template .env
vi .env  # 配置数据库 DSN、密钥等

# 2. 执行一键部署
chmod +x deploy.sh
./deploy.sh
```

#### Windows PowerShell

```powershell
# 1. 编辑配置文件
Copy-Item .env.template .env
notepad .env  # 配置数据库 DSN、密钥等

# 2. 执行一键部署
.\deploy.ps1
```

### 方式二：分步部署

```bash
# 1. 启动数据库（如使用容器数据库）
docker compose up -d postgres

# 2. 数据库迁移
docker compose run --rm kratos-migrate
docker compose run --rm hydra-migrate

# 3. 启动核心服务
docker compose up -d kratos hydra

# 4. 创建 OAuth2 客户端
cd scripts
chmod +x init-hydra-clients.sh
./init-hydra-clients.sh  # 自动检测测试环境
cd ..

# 5. 启动 OneAuth
docker compose up -d oneauth

# 6. 验证部署
curl http://localhost:4433/health/ready  # Kratos
curl http://localhost:4444/health/ready  # Hydra
curl http://localhost:8080/health        # OneAuth
```

## 📝 配置说明

### 必须配置的环境变量

编辑 `.env` 文件，配置以下关键参数：

#### 1. 数据库连接

```bash
# Kratos 数据库
KRATOS_DSN=postgres://oneauth:YOUR_PASSWORD@db-host:5432/oneauth_kratos?sslmode=require

# Hydra 数据库
HYDRA_DSN=postgres://oneauth:YOUR_PASSWORD@db-host:5432/oneauth_hydra?sslmode=require
```

#### 2. Hydra 系统密钥

```bash
# 生成强随机密钥（至少 32 字符）
openssl rand -base64 32

# 添加到 .env
HYDRA_SECRETS_SYSTEM=生成的密钥
```

#### 3. 服务 URL（测试环境）

```bash
KRATOS_PUBLIC_URL=https://auth.agentour.cloud
HYDRA_PUBLIC_URL=https://oauth.agentour.cloud
ONEAUTH_WEB_URL=https://one-auth.agentour.cloud
```

### 完整配置模板

参考 `.env.template` 文件查看所有可配置项。

## 🗂️ 目录结构

```
deploy/test/
├── deploy.sh                    # 一键部署脚本 (Linux/macOS)
├── deploy.ps1                   # 一键部署脚本 (Windows)
├── docker-compose.yml           # Docker Compose 配置
├── .env.template                # 环境变量模板
├── .env                         # 环境变量配置（需手动创建）
├── config/                      # 服务配置文件
│   ├── kratos/
│   │   └── kratos.yml          # Kratos 配置
│   └── hydra/
│       └── hydra.yml           # Hydra 配置
├── scripts/                     # 部署辅助脚本
│   ├── init-hydra-clients.sh   # OAuth2 客户端初始化 (Bash)
│   ├── init-hydra-clients.ps1  # OAuth2 客户端初始化 (PowerShell)
│   └── setup-hydra-client.sh   # 管理客户端设置
└── DEPLOY_README.md            # 本文件
```

## 🔧 一键部署脚本说明

### deploy.sh / deploy.ps1

一键部署脚本会自动完成以下步骤：

1. ✅ 环境依赖检查（Docker、Docker Compose）
2. ✅ 配置文件验证（检查必需的环境变量）
3. ✅ 启动数据库服务（如使用容器数据库）
4. ✅ 执行数据库迁移（Kratos & Hydra）
5. ✅ 启动核心服务（Kratos & Hydra）
6. ✅ 创建 OAuth2 客户端
   - `oneauth-web` - Web 应用客户端
   - `oneauth-mini` - 微信小程序客户端
   - `synnovator-web` - Synnovator Web 客户端
7. ✅ 启动 OneAuth 服务
8. ✅ 部署验证（健康检查）

### 执行示例

```bash
# Linux/macOS
./deploy.sh

# Windows PowerShell
.\deploy.ps1
```

### 脚本输出示例

```
╔════════════════════════════════════════════════════════════╗
║            OneAuth 一键部署工具 (测试环境)                 ║
╚════════════════════════════════════════════════════════════╝

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
步骤 1/8: 环境依赖检查
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

✓ Docker 已安装 (Docker version 24.0.5)
✓ Docker Compose 已安装 (v2.20.2)

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
步骤 2/8: 配置文件验证
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

✓ .env 配置文件存在
✓ Kratos 数据库 DSN 已配置
✓ Hydra 数据库 DSN 已配置
✓ Hydra 系统密钥 已配置
✓ Kratos 公开 URL 已配置
✓ Hydra 公开 URL 已配置

...
```

## 📋 常用命令

### 服务管理

```bash
# 查看服务状态
docker compose ps

# 查看服务日志
docker compose logs -f oneauth
docker compose logs -f kratos
docker compose logs -f hydra

# 重启服务
docker compose restart oneauth

# 停止所有服务
docker compose down

# 停止并删除数据
docker compose down -v
```

### 健康检查

```bash
# Kratos
curl http://localhost:4433/health/ready

# Hydra
curl http://localhost:4444/health/ready

# OneAuth
curl http://localhost:8080/health
```

### OAuth2 客户端管理

```bash
# 列出所有客户端
docker compose exec hydra hydra list clients --endpoint http://localhost:4445

# 查看特定客户端
docker compose exec hydra hydra get client oneauth-web --endpoint http://localhost:4445

# 重新创建客户端
cd scripts
./init-hydra-clients.sh --recreate
```

### 数据库管理

```bash
# 连接到 Kratos 数据库
docker compose exec postgres psql -U oneauth -d oneauth_kratos

# 连接到 Hydra 数据库
docker compose exec postgres psql -U oneauth -d oneauth_hydra

# 数据库备份
docker compose exec postgres pg_dump -U oneauth oneauth_kratos > backup_kratos.sql
docker compose exec postgres pg_dump -U oneauth oneauth_hydra > backup_hydra.sql
```

## 🔍 故障排查

### 问题 1: 容器无法启动

```bash
# 检查容器日志
docker compose logs kratos
docker compose logs hydra
docker compose logs oneauth

# 检查端口占用
netstat -tuln | grep -E '(4433|4444|8080)'

# 重新构建
docker compose down
docker compose up -d --force-recreate
```

### 问题 2: 数据库连接失败

```bash
# 检查数据库服务
docker compose ps postgres

# 测试数据库连接
docker compose exec postgres psql -U oneauth -d oneauth_kratos -c "SELECT 1"

# 检查 DSN 配置
cat .env | grep DSN
```

### 问题 3: OAuth2 客户端未创建

```bash
# 检查 Hydra 服务状态
docker compose ps hydra

# 检查 Hydra 健康状态
curl http://localhost:4444/health/ready

# 手动运行初始化脚本
cd scripts
./init-hydra-clients.sh --recreate
```

### 问题 4: Web 界面无法访问

```bash
# 检查 OneAuth 服务
docker compose ps oneauth
docker compose logs oneauth

# 检查端口映射
docker compose ps | grep "80"

# 测试健康检查
curl http://localhost:8080/health
```

## 🌐 服务访问地址

### 测试环境（外网）

- **OneAuth Web**: https://one-auth.agentour.cloud
- **Kratos Public API**: https://auth.agentour.cloud
- **Hydra Public API**: https://oauth.agentour.cloud

### 内部管理（仅内网）

- **Kratos Admin API**: http://localhost:4434 (不对外暴露)
- **Hydra Admin API**: http://localhost:4445 (不对外暴露)

### 本地开发

- **OneAuth API**: http://localhost:8080
- **Kratos Public**: http://localhost:4433
- **Hydra Public**: http://localhost:4444

## 🛡️ 安全检查清单

部署前请确认：

- [ ] 所有默认密码已修改为强随机密码
- [ ] `HYDRA_SECRETS_SYSTEM` 使用强随机密钥（至少 32 字符）
- [ ] 使用外部数据库（RDS、云数据库等）
- [ ] 数据库启用 SSL/TLS (`sslmode=require`)
- [ ] Admin API 仅内网访问（不对外暴露 4434、4445 端口）
- [ ] 启用 HTTPS（使用 Let's Encrypt 或其他 SSL 证书）
- [ ] 配置防火墙规则
- [ ] 设置资源限制（CPU、内存）
- [ ] 配置日志收集和监控
- [ ] 使用具体版本号的镜像（不使用 latest）
- [ ] 配置自动备份策略
- [ ] 设置告警通知

## 📚 相关文档

- [OneAuth 部署快速指南](../DEPLOYMENT_GUIDE.md)
- [Hydra 客户端初始化指南](../../scripts/HYDRA_CLIENT_INIT.md)
- [API 文档](../../docs/API_DOCUMENTATION.md)
- [用户设置指南](../../docs/USER_SETTINGS_GUIDE.md)

## 🆘 技术支持

- **文档**: [OneAuth 文档](../../docs/)
- **GitHub**: [Issues](https://github.com/h2os/one-auth/issues)
- **邮箱**: support@h2os.cloud

---

**维护团队**: OneAuth Team @ H2OS Labs
**最后更新**: 2025-12-09
**版本**: v1.0.0
