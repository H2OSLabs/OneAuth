# OneAuth 快速部署指南

本指南帮助您快速部署 OneAuth 到不同环境。

## 📋 前置要求

- Docker 20.10+
- Docker Compose 2.0+
- 至少 2GB 可用内存
- 至少 10GB 可用磁盘空间

## 🚀 5 分钟快速开始（开发环境）

```bash
# 1. 进入开发环境目录
cd deploy/dev

# 2. 直接启动（使用默认配置）
docker-compose up -d

# 3. 等待服务启动（约 30 秒）
docker-compose logs -f

# 4. 访问服务
# - OneAuth Web: http://localhost:8081
# - OneAuth API: http://localhost:8080
# - Kratos API: http://localhost:4433
# - Hydra API: http://localhost:4444
```

### 验证部署

```bash
# 检查所有服务状态
docker-compose ps

# 健康检查
curl http://localhost:8080/health
curl http://localhost:4433/health/ready
curl http://localhost:4444/health/ready
```

## 🧪 测试环境部署

### 步骤 1: 准备配置

```bash
cd deploy/test

# 复制环境变量模板
cp .env.template .env

# 编辑配置文件
vim .env
```

### 步骤 2: 修改关键配置

编辑 `.env` 文件，至少修改以下项：

```bash
# 数据库密码
POSTGRES_PASSWORD=your-strong-password

# Hydra 系统密钥（至少 32 字符）
HYDRA_SECRETS_SYSTEM=your-strong-random-string-at-least-32-chars

# 镜像版本（使用 test 标签）
ONEAUTH_IMAGE=oneauth/one-auth:test
```

### 步骤 3: 启动服务

```bash
# 拉取镜像
docker-compose pull

# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f
```

### 步骤 4: 验证部署

```bash
# 检查服务状态
docker-compose ps

# 健康检查
curl http://localhost:8080/health
```

## 🏭 生产环境部署

### 步骤 1: 准备基础设施

#### 数据库

生产环境强烈建议使用外部数据库：

- **推荐**: 云数据库服务（RDS、Aurora 等）
- 至少 PostgreSQL 13+
- 需要两个数据库：
  - `oneauth_kratos`（Kratos 使用）
  - `oneauth_hydra`（Hydra 使用）

#### 域名和 SSL

准备以下域名和 SSL 证书：

- `auth.example.com` - Kratos Public API
- `oauth.example.com` - Hydra Public API
- `login.example.com` - OneAuth Web UI

### 步骤 2: 配置环境变量

```bash
cd deploy/prod

# 复制环境变量模板
cp .env.template .env

# 编辑配置
vim .env
```

**必须修改的配置**:

```bash
# 镜像版本（使用具体版本号）
ONEAUTH_IMAGE=oneauth/one-auth:v1.0.0

# 数据库 DSN（使用外部数据库）
KRATOS_DSN=postgres://user:password@db.example.com:5432/oneauth_kratos?sslmode=require
HYDRA_DSN=postgres://user:password@db.example.com:5432/oneauth_hydra?sslmode=require

# Hydra 系统密钥（生成强随机字符串）
HYDRA_SECRETS_SYSTEM=$(openssl rand -base64 32)

# 生产域名
KRATOS_PUBLIC_URL=https://auth.example.com
HYDRA_PUBLIC_URL=https://oauth.example.com
ONEAUTH_WEB_URL=https://login.example.com

# 日志级别
LOG_LEVEL=warn
```

### 步骤 3: 配置反向代理

生产环境建议使用 Nginx 或 Traefik 作为反向代理。

#### Nginx 示例配置

```nginx
# /etc/nginx/sites-available/oneauth

# OneAuth Web UI
server {
    listen 443 ssl http2;
    server_name login.example.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:80;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}

# Kratos Public API
server {
    listen 443 ssl http2;
    server_name auth.example.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:4433;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}

# Hydra Public API
server {
    listen 443 ssl http2;
    server_name oauth.example.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://localhost:4444;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### 步骤 4: 初始化数据库

```bash
# 仅运行数据库迁移
docker-compose up kratos-migrate hydra-migrate

# 等待迁移完成后，启动所有服务
docker-compose up -d
```

### 步骤 5: 创建 OAuth2 客户端

```bash
# 方式 1: 使用 hydra CLI
docker-compose exec hydra hydra create client \
    --endpoint http://localhost:4445 \
    --id oneauth-web \
    --secret change-me \
    --grant-type authorization_code,refresh_token \
    --response-type code \
    --scope openid,profile,email,offline \
    --redirect-uri https://your-app.example.com/callback

# 方式 2: 使用脚本（推荐）
# 参考 scripts/create-hydra-web-client.sh
```

### 步骤 6: 验证部署

```bash
# 检查服务状态
docker-compose ps

# 健康检查（通过反向代理）
curl https://login.example.com/health
curl https://auth.example.com/health/ready
curl https://oauth.example.com/health/ready
```

## 📊 监控和日志

### 查看实时日志

```bash
# 所有服务
docker-compose logs -f

# 特定服务
docker-compose logs -f oneauth
docker-compose logs -f kratos
docker-compose logs -f hydra
```

### 日志持久化

日志默认使用 JSON 格式，配置了轮转策略：

- **开发环境**: 无限制
- **测试环境**: 最大 10MB × 3 个文件
- **生产环境**: 最大 100MB × 10 个文件

查看日志文件位置：

```bash
docker inspect <container_name> | grep LogPath
```

### 健康检查

```bash
# OneAuth
curl http://localhost:8080/health

# Kratos
curl http://localhost:4433/health/ready
curl http://localhost:4433/health/alive

# Hydra
curl http://localhost:4444/health/ready
curl http://localhost:4444/health/alive
```

## 🔒 安全检查清单

生产环境部署前，请确认：

- [ ] 所有密码已修改为强随机字符串
- [ ] 使用外部数据库（不使用容器内数据库）
- [ ] 数据库启用 SSL 连接 (`sslmode=require`)
- [ ] Hydra 和 Kratos Admin API 仅内网访问
- [ ] 所有外部访问通过 HTTPS（已配置 SSL 证书）
- [ ] 配置了防火墙规则
- [ ] 日志级别设置为 `warn` 或 `error`
- [ ] 关闭了调试模式和敏感信息泄露
- [ ] 配置了健康检查和自动重启
- [ ] 设置了资源限制（CPU、内存）
- [ ] 配置了数据库备份策略
- [ ] 配置了监控告警

## 🔄 更新和维护

### 更新镜像

```bash
# 1. 备份数据库
pg_dump ...

# 2. 拉取新镜像
docker-compose pull

# 3. 滚动更新
docker-compose up -d --no-deps oneauth

# 4. 验证新版本
curl http://localhost:8080/health
```

### 回滚版本

```bash
# 1. 修改 .env 中的镜像版本
ONEAUTH_IMAGE=oneauth/one-auth:v1.0.0  # 回到旧版本

# 2. 重新拉取并启动
docker-compose pull
docker-compose up -d
```

### 数据库备份

```bash
# 手动备份
docker-compose exec postgres pg_dump -U oneauth oneauth > backup_$(date +%Y%m%d).sql

# 定时备份（添加到 crontab）
0 2 * * * cd /path/to/deploy/prod && docker-compose exec postgres pg_dump -U oneauth oneauth > /backup/oneauth_$(date +\%Y\%m\%d).sql
```

## ❓ 常见问题

### 服务无法启动

**症状**: 容器不断重启

**排查**:
```bash
# 查看容器日志
docker-compose logs <service_name>

# 查看容器状态
docker-compose ps

# 检查资源使用
docker stats
```

### 数据库连接失败

**症状**: `connection refused` 或 `connection timeout`

**排查**:
```bash
# 测试数据库连接
docker-compose exec postgres psql -U oneauth -d oneauth -c "SELECT 1;"

# 检查 DSN 配置
echo $KRATOS_DSN
echo $HYDRA_DSN

# 检查网络连接
docker network ls
docker network inspect oneauth-prod_oneauth-net
```

### 端口冲突

**症状**: `port is already allocated`

**解决**:
```bash
# 查看端口占用
netstat -tulpn | grep <port>

# 方式 1: 停止占用端口的服务
# 方式 2: 修改 docker-compose.yml 中的端口映射
```

## 📚 更多资源

- [完整部署文档](README.md)
- [配置参考](../docs/PRODUCTION_DEPLOYMENT.md)
- [API 文档](../docs/API_DOCUMENTATION.md)
- [故障排查](../docs/TROUBLESHOOTING.md)
