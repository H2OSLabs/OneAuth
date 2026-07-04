# OneAuth 部署目录

本目录包含 OneAuth 的完整部署配置，支持测试环境和生产环境的一键部署。

## 📁 目录结构

```
deploy/
├── test/                          # 测试环境部署包
│   ├── deploy.sh                 # 一键部署脚本 (Linux/macOS)
│   ├── deploy.ps1                # 一键部署脚本 (Windows)
│   ├── docker-compose.yml        # Docker Compose 配置
│   ├── .env.template             # 环境变量模板
│   ├── DEPLOY_README.md          # 测试环境部署说明
│   ├── config/                   # 服务配置文件
│   │   ├── kratos/
│   │   └── hydra/
│   └── scripts/                  # 部署辅助脚本
│       ├── init-hydra-clients.sh
│       └── init-hydra-clients.ps1
│
├── prod/                          # 生产环境部署包
│   ├── deploy.sh                 # 一键部署脚本 (Linux/macOS)
│   ├── deploy.ps1                # 一键部署脚本 (Windows)
│   ├── docker-compose.yml        # Docker Compose 配置
│   ├── .env.template             # 环境变量模板
│   ├── DEPLOY_README.md          # 生产环境部署说明
│   ├── config/                   # 服务配置文件
│   │   ├── kratos/
│   │   └── hydra/
│   └── scripts/                  # 部署辅助脚本
│       ├── init-hydra-clients.sh
│       └── init-hydra-clients.ps1
│
├── DEPLOYMENT_GUIDE.md            # 通用部署指南
└── README.md                      # 本文件
```

## 🚀 快速开始

### 测试环境部署

```bash
# 1. 进入测试环境目录
cd deploy/test

# 2. 查看部署说明
cat DEPLOY_README.md

# 3. 配置环境变量
cp .env.template .env
vi .env  # 修改数据库DSN、密钥等

# 4. 一键部署
./deploy.sh
```

### 生产环境部署

```bash
# 1. 进入生产环境目录
cd deploy/prod

# 2. 查看部署说明
cat DEPLOY_README.md

# 3. 配置环境变量
cp .env.template .env
vi .env  # 修改数据库DSN、密钥等

# 4. 一键部署
./deploy.sh
```

## 🎯 部署包特性

### ✅ 自包含性

每个环境目录（test/prod）都是**完全独立的部署包**：

- ✅ 不依赖项目源代码
- ✅ 包含所有必要的配置文件
- ✅ 包含所有部署和初始化脚本
- ✅ 可直接拷贝到服务器使用

### ✅ 一键部署

`deploy.sh` / `deploy.ps1` 脚本自动完成：

1. 环境依赖检查（Docker、Docker Compose）
2. 配置文件验证
3. 数据库启动和初始化
4. 核心服务启动（Kratos、Hydra）
5. OAuth2 客户端创建
6. OneAuth 服务启动
7. 部署验证

### ✅ 跨平台支持

- **Linux/macOS**: 使用 `deploy.sh`
- **Windows**: 使用 `deploy.ps1` (PowerShell)

### ✅ 环境隔离

测试环境和生产环境完全隔离：

- 不同的配置文件
- 不同的服务 URL
- 不同的 OAuth2 回调地址

## 📋 部署前准备

### 必需配置项

#### 1. 数据库 DSN

```bash
# Kratos 数据库
KRATOS_DSN=postgres://oneauth:PASSWORD@host:5432/oneauth_kratos?sslmode=require

# Hydra 数据库
HYDRA_DSN=postgres://oneauth:PASSWORD@host:5432/oneauth_hydra?sslmode=require
```

#### 2. Hydra 系统密钥

```bash
# 生成强随机密钥（至少 32 字符）
openssl rand -base64 32

# 添加到 .env
HYDRA_SECRETS_SYSTEM=生成的密钥
```

#### 3. 服务 URL

**测试环境**:
```bash
KRATOS_PUBLIC_URL=https://auth.agentour.cloud
HYDRA_PUBLIC_URL=https://oauth.agentour.cloud
ONEAUTH_WEB_URL=https://one-auth.agentour.cloud
```

**生产环境**:
```bash
KRATOS_PUBLIC_URL=https://auth.h2os.cloud
HYDRA_PUBLIC_URL=https://oauth.h2os.cloud
ONEAUTH_WEB_URL=https://login.h2os.cloud
```

## 🔄 环境配置对比

| 配置项 | 测试环境 (test) | 生产环境 (prod) |
|--------|----------------|----------------|
| OneAuth Web | https://one-auth.agentour.cloud | https://login.h2os.cloud |
| Kratos Public | https://auth.agentour.cloud | https://auth.h2os.cloud |
| Hydra Public | https://oauth.agentour.cloud | https://oauth.h2os.cloud |
| 数据库 | 外部或容器 | 外部（RDS/云数据库） |
| SSL/TLS | 可选 | 必须 |
| 日志级别 | debug/info | info/warn |

## 📦 部署到服务器

### 方式一：直接拷贝部署包

```bash
# 在开发机上打包测试环境
cd one-auth
tar -czf oneauth-test-deploy.tar.gz deploy/test/

# 上传到服务器
scp oneauth-test-deploy.tar.gz user@server:/opt/

# 在服务器上解压
ssh user@server
cd /opt
tar -xzf oneauth-test-deploy.tar.gz
cd deploy/test

# 配置并部署
cp .env.template .env
vi .env
./deploy.sh
```

### 方式二：使用 Git

```bash
# 在服务器上克隆代码
git clone https://github.com/your-org/one-auth.git
cd one-auth/deploy/test

# 配置并部署
cp .env.template .env
vi .env
./deploy.sh
```

## 🛠️ 常用操作

### 查看服务状态

```bash
cd deploy/test  # 或 deploy/prod
docker compose ps
```

### 查看服务日志

```bash
docker compose logs -f oneauth
docker compose logs -f kratos
docker compose logs -f hydra
```

### 重启服务

```bash
docker compose restart oneauth
```

### 停止所有服务

```bash
docker compose down
```

### 重新创建 OAuth2 客户端

```bash
cd scripts
./init-hydra-clients.sh --recreate
```

## 🔍 故障排查

### 问题：配置文件不正确

```bash
# 检查 .env 配置
cat .env | grep -E '(DSN|SECRET|URL)'

# 对比模板
diff .env .env.template
```

### 问题：服务无法启动

```bash
# 查看容器日志
docker compose logs kratos
docker compose logs hydra
docker compose logs oneauth

# 检查容器状态
docker compose ps

# 重新创建容器
docker compose down
docker compose up -d --force-recreate
```

### 问题：OAuth2 客户端未创建

```bash
# 进入脚本目录
cd scripts

# 重新运行初始化脚本
./init-hydra-clients.sh --recreate

# 验证客户端
cd ..
docker compose exec hydra hydra list clients --endpoint http://localhost:4445
```

## 📚 相关文档

- **[测试环境部署说明](test/DEPLOY_README.md)** - 测试环境详细部署指南
- **[生产环境部署说明](prod/DEPLOY_README.md)** - 生产环境详细部署指南
- **[部署快速指南](DEPLOYMENT_GUIDE.md)** - 通用部署步骤
- **[Hydra 客户端初始化](../scripts/HYDRA_CLIENT_INIT.md)** - OAuth2 客户端配置
- **[API 文档](../docs/API_DOCUMENTATION.md)** - OneAuth API 接口文档

## 🔐 安全建议

### 测试环境

- [ ] 修改所有默认密码
- [ ] 使用外部数据库（推荐）
- [ ] 配置防火墙规则
- [ ] 限制 Admin API 访问

### 生产环境

- [ ] 使用强随机密钥（至少 32 字符）
- [ ] 使用外部数据库（RDS/云数据库）
- [ ] 启用数据库 SSL/TLS (`sslmode=require`)
- [ ] Admin API 仅内网访问
- [ ] 启用 HTTPS
- [ ] 配置防火墙和安全组
- [ ] 设置资源限制（CPU、内存）
- [ ] 配置日志收集和监控
- [ ] 使用具体版本号的镜像
- [ ] 配置自动备份策略
- [ ] 设置告警通知

## 🆘 技术支持

- **GitHub Issues**: https://github.com/h2os/one-auth/issues
- **邮箱**: support@h2os.cloud
- **文档**: [OneAuth Documentation](../docs/)

---

---

## 🆕 最新更新 (2026-01-04)

### Hydra OAuth2 客户端配置升级

✅ **已完成更新**:
- synnovator-web 客户端改用 PKCE 流程 (`token_endpoint_auth_method: none`)
- scope 修正为 `offline` (符合 Hydra v25.4.0 标准)
- 支持多 redirect_uri (生产域名 + 本地开发)
- 脚本bug修复 (支持批量创建所有客户端)

详细文档:
- [Hydra 客户端初始化更新日志](./test/scripts/HYDRA_CLIENT_INIT_CHANGELOG.md)
- [生产环境部署指南](./prod/DEPLOYMENT_GUIDE.md)
- [环境配置对比](./ENVIRONMENTS_COMPARISON.md)

---

**维护团队**: OneAuth Team @ H2OS Labs
**最后更新**: 2026-01-04
**版本**: v1.1.0
