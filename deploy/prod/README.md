# OneAuth 生产环境部署包

## 📦 部署包说明

此目录是 OneAuth 生产环境的**完整独立部署包**，包含所有必要的配置文件和脚本。

### 适用场景

✅ 直接拷贝到服务器进行部署
✅ 修改 `.env` 后一键启动所有服务
✅ 自动完成数据库初始化和客户端配置
✅ 无需依赖项目源代码

## 🚀 快速部署

### 部署方案选择

OneAuth 生产环境支持两种反向代理方案:

| 方案 | 配置文件 | 适用场景 | SSL 管理 |
|------|---------|----------|----------|
| **Nginx** | `docker-compose.yml` | 独立部署,使用 Nginx | 需手动配置 Let's Encrypt |
| **Traefik** | `docker-compose.traefik.yml` | 已有 Traefik 环境 | Traefik 自动管理 SSL |

---

### 方案 A: 使用 Traefik (推荐 - 生产环境默认)

适用于已有 Traefik 部署的环境,自动管理 SSL 证书和路由。**生产环境 `deploy.sh` 脚本默认使用此方案。**

#### 一键部署（推荐）

```bash
# 1. 配置环境变量
cp .env.template .env
vi .env  # 修改所有 CHANGE_ME_ 配置

# 2. 确保 traefik-network 存在
docker network create traefik-network

# 3. 确保外部 PostgreSQL 已就绪（参考 HOST_POSTGRES_SETUP.md）

# 4. 执行一键部署（自动使用 docker-compose.traefik.yml）
chmod +x deploy.sh
./deploy.sh
```

#### 手动分步部署

```bash
# 1. 配置环境变量
cp .env.template .env
vi .env

# 2. 确保 traefik-network 存在
docker network create traefik-network

# 3. 启动服务
docker compose -f docker-compose.traefik.yml up -d

# 4. 初始化 OAuth2 客户端
./scripts/init-hydra-clients.sh

# 5. 验证部署
curl https://one-auth.h2os.cloud/health
```

📚 详细文档:
- [Traefik 部署指南](./TRAEFIK_DEPLOYMENT.md)
- [宿主机 PostgreSQL 配置](./HOST_POSTGRES_SETUP.md)

---

### 方案 B: 使用 Nginx (备选方案)

适用于独立部署,需要手动配置 Nginx 和 SSL 证书。**注意：生产环境默认使用 Traefik 方案。**

#### 手动分步部署

**注意**：如需使用 Nginx 方案，请手动执行以下命令（`deploy.sh` 默认使用 Traefik）。

**Linux/macOS**

```bash
# 1. 编辑配置文件
cp .env.template .env
vi .env  # 配置数据库 DSN、密钥等

# 2. 使用 docker-compose.yml（不是 deploy.sh）
docker compose -f docker-compose.yml up -d
```

**Windows PowerShell**

```powershell
# 1. 编辑配置文件
Copy-Item .env.template .env
notepad .env  # 配置数据库 DSN、密钥等

# 2. 使用 docker-compose.yml
docker compose -f docker-compose.yml up -d
```

**注意事项**：
- Nginx 方案需要手动配置反向代理和 SSL 证书
- 生产环境推荐使用 Traefik 方案（方案 A）
- 如使用容器 PostgreSQL，需取消注释 `docker-compose.yml` 中的 postgres 服务
- 生产环境强烈建议使用外部 PostgreSQL（宿主机或云数据库）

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

#### 3. 服务 URL（生产环境）

```bash
KRATOS_PUBLIC_URL=https://auth.h2os.cloud
HYDRA_PUBLIC_URL=https://oauth.h2os.cloud
ONEAUTH_WEB_URL=https://login.h2os.cloud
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

### deploy.sh（生产环境 - Traefik 版本）

**注意**：生产环境的 `deploy.sh` 脚本默认使用 `docker-compose.traefik.yml` 配置文件。

一键部署脚本会自动完成以下步骤：

1. ✅ 环境依赖检查（Docker、Docker Compose、Traefik 网络）
2. ✅ 配置文件验证（检查必需的环境变量）
3. ✅ 外部数据库连接检查（提示检查 PostgreSQL 可访问性）
4. ✅ 执行数据库迁移（Kratos & Hydra）
5. ✅ 启动核心服务（Kratos & Hydra）
6. ✅ 创建 OAuth2 客户端
   - `oneauth-web` - Web 应用客户端
   - `oneauth-mini` - 微信小程序客户端
   - `synnovator-web` - Synnovator Web 客户端
7. ✅ 启动 OneAuth 服务
8. ✅ 部署验证（健康检查）

**关键特性**：
- 自动使用 `docker-compose.traefik.yml`
- 不启动 postgres 容器（使用外部数据库）
- 检查 `traefik-network` 网络是否存在
- 通过容器内部健康检查验证服务（不依赖 localhost 端口）

### 执行示例

```bash
# Linux/macOS（生产环境 - 默认 Traefik）
./deploy.sh
```

**部署前准备**：
1. 确保 Traefik 已部署并运行
2. 创建 Traefik 网络：`docker network create traefik-network`
3. 确保外部 PostgreSQL 已就绪（参考 [HOST_POSTGRES_SETUP.md](./HOST_POSTGRES_SETUP.md)）
4. 配置 `.env` 文件中的数据库 DSN 使用 `host.docker.internal`

### 脚本输出示例

```
╔════════════════════════════════════════════════════════════╗
║        OneAuth 一键部署工具 (生产环境 - Traefik)           ║
╚════════════════════════════════════════════════════════════╝

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
步骤 1/8: 环境依赖检查
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

✓ Docker 已安装 (Docker version 24.0.5)
✓ Docker Compose 已安装 (v2.20.2)
✓ Traefik 网络 (traefik-network) 已存在

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
步骤 2/8: 配置文件验证
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

✓ .env 配置文件存在
✓ Kratos 数据库 DSN 已配置
✓ Hydra 数据库 DSN 已配置
✓ Hydra 系统密钥 已配置
✓ Kratos 公开 URL 已配置
✓ Hydra 公开 URL 已配置

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
步骤 3/8: 外部数据库连接检查
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

ℹ 生产环境使用外部 PostgreSQL 数据库 (宿主机或云数据库)
ℹ Kratos 数据库主机: host.docker.internal
ℹ Hydra 数据库主机: host.docker.internal

! 请确保:
  1. PostgreSQL 数据库已启动并可访问
  2. 已创建 oneauth_kratos 和 oneauth_hydra 数据库
  3. 数据库用户具有足够权限
  4. 防火墙允许连接 (通常是 5432 端口)
  5. PostgreSQL 配置允许远程连接 (listen_addresses, pg_hba.conf)

...
```

## 📋 常用命令

### 服务管理

**注意**：生产环境使用 `docker-compose.traefik.yml`，命令需要添加 `-f` 参数。

```bash
# 查看服务状态
docker compose -f docker-compose.traefik.yml ps

# 查看服务日志
docker compose -f docker-compose.traefik.yml logs -f oneauth
docker compose -f docker-compose.traefik.yml logs -f kratos
docker compose -f docker-compose.traefik.yml logs -f hydra

# 重启服务
docker compose -f docker-compose.traefik.yml restart oneauth

# 停止所有服务
docker compose -f docker-compose.traefik.yml down

# 停止并删除数据（谨慎操作）
docker compose -f docker-compose.traefik.yml down -v
```

**如使用 Nginx 方案（docker-compose.yml）**，将命令中的 `-f docker-compose.traefik.yml` 替换为 `-f docker-compose.yml` 或省略该参数。

### 健康检查

**Traefik 方案（通过 HTTPS 访问）**：

```bash
# OneAuth（通过 Traefik）
curl https://one-auth.h2os.cloud/health

# OIDC Discovery
curl https://one-auth.h2os.cloud/.well-known/openid-configuration

# 容器内部检查
docker compose -f docker-compose.traefik.yml exec kratos wget -q -O- http://localhost:4433/health/ready
docker compose -f docker-compose.traefik.yml exec hydra wget -q -O- http://localhost:4444/health/ready
docker compose -f docker-compose.traefik.yml exec oneauth wget -q -O- http://localhost:8080/health
```

**Nginx 方案（本地端口访问）**：

```bash
# Kratos
curl http://localhost:4433/health/ready

# Hydra
curl http://localhost:4444/health/ready

# OneAuth
curl http://localhost:8080/health
```

### OAuth2 客户端管理

**Traefik 方案**：

```bash
# 列出所有客户端
docker compose -f docker-compose.traefik.yml exec hydra hydra list clients --endpoint http://localhost:4445

# 查看特定客户端
docker compose -f docker-compose.traefik.yml exec hydra hydra get client oneauth-web --endpoint http://localhost:4445

# 重新创建客户端
cd scripts
./init-hydra-clients.sh --recreate
cd ..
```

**Nginx 方案**：

```bash
# 列出所有客户端
docker compose exec hydra hydra list clients --endpoint http://localhost:4445

# 查看特定客户端
docker compose exec hydra hydra get client oneauth-web --endpoint http://localhost:4445

# 重新创建客户端
cd scripts
./init-hydra-clients.sh --recreate
cd ..
```

### 数据库管理

**生产环境（外部 PostgreSQL）**：

```bash
# 连接到宿主机 PostgreSQL
psql -h localhost -U oneauth -d oneauth_kratos
psql -h localhost -U oneauth -d oneauth_hydra

# 数据库备份
pg_dump -h localhost -U oneauth oneauth_kratos > backup_kratos_$(date +%Y%m%d).sql
pg_dump -h localhost -U oneauth oneauth_hydra > backup_hydra_$(date +%Y%m%d).sql

# 数据库恢复
psql -h localhost -U oneauth -d oneauth_kratos < backup_kratos.sql
psql -h localhost -U oneauth -d oneauth_hydra < backup_hydra.sql
```

**如使用容器 PostgreSQL（仅测试环境）**：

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

**Traefik 方案**：

```bash
# 检查容器日志
docker compose -f docker-compose.traefik.yml logs kratos
docker compose -f docker-compose.traefik.yml logs hydra
docker compose -f docker-compose.traefik.yml logs oneauth

# 检查 Traefik 网络
docker network inspect traefik-network

# 检查服务是否在 Traefik 网络中
docker compose -f docker-compose.traefik.yml ps

# 重新构建
docker compose -f docker-compose.traefik.yml down
docker compose -f docker-compose.traefik.yml up -d --force-recreate
```

**Nginx 方案**：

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

**生产环境（外部 PostgreSQL）**：

```bash
# 检查宿主机 PostgreSQL 服务状态
systemctl status postgresql  # Linux
# 或
brew services list | grep postgresql  # macOS

# 测试数据库连接
psql -h localhost -U oneauth -d oneauth_kratos -c "SELECT 1"

# 从容器内测试连接
docker compose -f docker-compose.traefik.yml exec kratos sh -c 'apk add postgresql-client && psql "$DSN" -c "SELECT 1"'

# 检查 DSN 配置
cat .env | grep DSN

# 检查防火墙
sudo ufw status | grep 5432  # Ubuntu
sudo firewall-cmd --list-ports | grep 5432  # CentOS

# 检查 PostgreSQL 配置
cat /etc/postgresql/*/main/pg_hba.conf | grep host
cat /etc/postgresql/*/main/postgresql.conf | grep listen_addresses
```

**详细配置指南**：参考 [HOST_POSTGRES_SETUP.md](./HOST_POSTGRES_SETUP.md)

**容器 PostgreSQL（仅测试）**：

```bash
# 检查数据库服务
docker compose ps postgres

# 测试数据库连接
docker compose exec postgres psql -U oneauth -d oneauth_kratos -c "SELECT 1"

# 检查 DSN 配置
cat .env | grep DSN
```

### 问题 3: OAuth2 客户端未创建

**Traefik 方案**：

```bash
# 检查 Hydra 服务状态
docker compose -f docker-compose.traefik.yml ps hydra

# 检查 Hydra 健康状态（容器内部）
docker compose -f docker-compose.traefik.yml exec hydra wget -q -O- http://localhost:4444/health/ready

# 或通过 Traefik 访问
curl https://one-auth.h2os.cloud/.well-known/openid-configuration

# 手动运行初始化脚本
cd scripts
./init-hydra-clients.sh --recreate
cd ..
```

**Nginx 方案**：

```bash
# 检查 Hydra 服务状态
docker compose ps hydra

# 检查 Hydra 健康状态
curl http://localhost:4444/health/ready

# 手动运行初始化脚本
cd scripts
./init-hydra-clients.sh --recreate
cd ..
```

### 问题 4: Web 界面无法访问

**Traefik 方案**：

```bash
# 检查 OneAuth 服务
docker compose -f docker-compose.traefik.yml ps oneauth
docker compose -f docker-compose.traefik.yml logs oneauth

# 检查 Traefik 路由
docker compose -f docker-compose.traefik.yml logs traefik | grep oneauth

# 检查 DNS 解析
nslookup one-auth.h2os.cloud

# 测试健康检查（容器内部）
docker compose -f docker-compose.traefik.yml exec oneauth wget -q -O- http://localhost:8080/health

# 测试外部访问
curl -I https://one-auth.h2os.cloud/health
curl https://one-auth.h2os.cloud/.well-known/openid-configuration
```

**常见问题**：
- Traefik 未运行或配置错误
- traefik-network 网络未创建或容器未加入
- DNS 未正确解析到服务器 IP
- SSL 证书未正确配置

**Nginx 方案**：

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

### 生产环境 - Traefik 方案（推荐）

**外部访问（通过 Traefik HTTPS）**：
- **OneAuth Web**: https://one-auth.h2os.cloud
- **OIDC Discovery**: https://one-auth.h2os.cloud/.well-known/openid-configuration
- **OAuth2 授权**: https://one-auth.h2os.cloud/oauth2/auth
- **OAuth2 令牌**: https://one-auth.h2os.cloud/oauth2/token

**容器内部访问**：
- **Kratos Public**: http://kratos:4433
- **Hydra Public**: http://hydra:4444
- **OneAuth API**: http://oneauth:8080

**管理 API（仅容器内网访问，不对外暴露）**：
- **Kratos Admin**: http://kratos:4434
- **Hydra Admin**: http://hydra:4445

---

### 生产环境 - Nginx 方案（备选）

**本地端口访问（需配置 Nginx 反向代理）**：
- **OneAuth Web**: http://localhost:80
- **OneAuth API**: http://localhost:8080
- **Kratos Public**: http://localhost:4433
- **Hydra Public**: http://localhost:4444

**管理 API（localhost only）**：
- **Kratos Admin**: http://localhost:4434
- **Hydra Admin**: http://localhost:4445

## 🛡️ 安全检查清单

### Traefik 方案部署前检查：

- [ ] 所有默认密码已修改为强随机密码
- [ ] `HYDRA_SECRETS_SYSTEM` 使用强随机密钥（至少 32 字符）
- [ ] `KRATOS_COURIER_API_KEY` 使用强随机密钥
- [ ] 使用外部数据库（宿主机 PostgreSQL 或云数据库）
- [ ] 数据库启用 SSL/TLS (`sslmode=require` 或 `sslmode=verify-full`)
- [ ] PostgreSQL 配置了访问控制 (pg_hba.conf)
- [ ] Traefik 已正确配置 Let's Encrypt 自动 SSL 证书
- [ ] traefik-network 网络已创建
- [ ] Admin API 不对外暴露（仅容器内网访问）
- [ ] 配置防火墙规则（仅开放 80、443、5432 端口）
- [ ] 设置资源限制（CPU、内存，已在 docker-compose 中配置）
- [ ] 配置日志收集和监控
- [ ] 使用具体版本号的镜像（不使用 latest）
- [ ] 配置数据库自动备份策略
- [ ] 设置告警通知
- [ ] DNS 已正确解析到服务器 IP
- [ ] 测试 OIDC Discovery 端点可访问

### Nginx 方案额外检查：

- [ ] Nginx 已配置为反向代理
- [ ] Nginx SSL 证书已配置（Let's Encrypt 或其他）
- [ ] Nginx 配置了正确的 upstream 和 proxy_pass

## 📚 相关文档

### 部署相关
- [Traefik 部署指南](./TRAEFIK_DEPLOYMENT.md) - **生产环境推荐**
- [宿主机 PostgreSQL 配置](./HOST_POSTGRES_SETUP.md) - **生产环境必读**
- [OneAuth 部署快速指南](./DEPLOYMENT_GUIDE.md)
- [Hydra 客户端初始化指南](../../scripts/HYDRA_CLIENT_INIT.md)

### API 和开发
- [API 文档](../../docs/API_DOCUMENTATION.md)
- [客户端 API 文档](../../docs/CLIENT_API_DOCUMENTATION.md)
- [用户设置指南](../../docs/USER_SETTINGS_GUIDE.md)

## 🆘 技术支持

- **文档**: [OneAuth 文档](../../docs/)
- **GitHub**: [Issues](https://github.com/h2os/one-auth/issues)
- **邮箱**: support@h2os.cloud

---

## 🔄 版本历史

### v1.1.0 (2026-01-13)
- 生产环境默认使用 Traefik 方案
- deploy.sh 自动使用 docker-compose.traefik.yml
- 移除 docker-compose 文件中的 version 属性（遵循 Docker Compose 新规范）
- 增强外部 PostgreSQL 支持和文档
- 更新所有部署命令和故障排查指南

### v1.0.0 (2025-12-09)
- 初始生产环境部署包
- 支持 Nginx 和 Traefik 两种反向代理方案
- 完整的一键部署脚本

---

**维护团队**: OneAuth Team @ H2OS Labs
**最后更新**: 2026-01-13
**版本**: v1.1.0
