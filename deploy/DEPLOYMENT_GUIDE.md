# OneAuth 部署快速指南

## 概述

本指南提供 OneAuth 在测试环境和生产环境的快速部署步骤。

## 环境说明

### 测试环境 (test)
- **路径**: `deploy/test/`
- **用途**: 开发测试、功能验证
- **特点**: 使用 localhost、简化配置、容器数据库

### 生产环境 (prod)
- **路径**: `deploy/prod/`
- **用途**: 正式上线服务
- **特点**: 使用域名、外部数据库、严格安全配置

## 快速部署步骤

### 步骤 1: 准备环境配置

```bash
# 进入部署目录
cd deploy/test  # 或 deploy/prod

# 复制环境配置模板
cp .env.template .env

# 编辑 .env 文件
vi .env  # 或使用其他编辑器
```

#### 必须修改的配置

**数据库 DSN**:
```bash
# Kratos 数据库
KRATOS_DSN=postgres://oneauth:YOUR_STRONG_PASSWORD@host:5432/oneauth_kratos?sslmode=require

# Hydra 数据库
HYDRA_DSN=postgres://oneauth:YOUR_STRONG_PASSWORD@host:5432/oneauth_hydra?sslmode=require
```

**Hydra 系统密钥** (至少 32 字符):
```bash
# 生成强随机密钥
openssl rand -base64 32

# 添加到 .env
HYDRA_SECRETS_SYSTEM=生成的密钥
```

**URL 配置**:
```bash
# 测试环境
KRATOS_PUBLIC_URL=https://auth.agentour.cloud
HYDRA_PUBLIC_URL=https://oauth.agentour.cloud
ONEAUTH_WEB_URL=https://one-auth.agentour.cloud

# 生产环境
KRATOS_PUBLIC_URL=https://auth.h2os.cloud
HYDRA_PUBLIC_URL=https://oauth.h2os.cloud
ONEAUTH_WEB_URL=https://login.h2os.cloud
```

### 步骤 2: 启动数据库（如使用容器数据库）

```bash
# 取消注释 docker-compose.yml 中的 postgres 服务
# 然后启动数据库
docker compose up -d postgres

# 等待数据库就绪
docker compose logs -f postgres
```

### 步骤 3: 启动 Kratos 和 Hydra

```bash
# 启动 Kratos（包括数据库迁移）
docker compose up -d kratos

# 启动 Hydra（包括数据库迁移）
docker compose up -d hydra

# 检查服务状态
docker compose ps

# 查看日志
docker compose logs -f kratos hydra
```

### 步骤 4: 初始化 Hydra OAuth2 客户端

```bash
# 返回项目根目录
cd ../..

# Linux/macOS
chmod +x scripts/init-hydra-clients.sh
./scripts/init-hydra-clients.sh test  # 或 prod

# Windows PowerShell
.\scripts\init-hydra-clients.ps1 -Env test  # 或 prod
```

这个脚本会自动：
- ✅ 创建 oneauth-web 客户端
- ✅ 创建 oneauth-mini 客户端
- ✅ 创建 synnovator-web 客户端
- ✅ 更新 .env 配置文件

详细文档：[scripts/HYDRA_CLIENT_INIT.md](../scripts/HYDRA_CLIENT_INIT.md)

### 步骤 5: 启动 OneAuth 服务

```bash
# 返回部署目录
cd deploy/test  # 或 deploy/prod

# 启动 OneAuth
docker compose up -d oneauth

# 检查服务状态
docker compose ps

# 查看日志
docker compose logs -f oneauth
```

### 步骤 6: 验证部署

#### 健康检查

```bash
# Kratos 健康检查
curl http://localhost:4433/health/ready

# Hydra 健康检查
curl http://localhost:4444/health/ready

# OneAuth 健康检查
curl http://localhost:8080/health
```

#### 访问 Web 界面

- OneAuth Web UI: http://localhost:80 (test) 或 https://login.h2os.cloud (prod)
- 个人中心: http://localhost:80/profile
- 设置页面: http://localhost:80/settings

#### 检查客户端配置

```bash
# 列出所有 OAuth2 客户端
docker compose exec hydra hydra list clients --endpoint http://localhost:4445

# 查看特定客户端
docker compose exec hydra hydra get client oneauth-web --endpoint http://localhost:4445
```

## 常用命令

### 服务管理

```bash
# 启动所有服务
docker compose up -d

# 停止所有服务
docker compose down

# 重启特定服务
docker compose restart oneauth

# 查看服务状态
docker compose ps

# 查看服务日志
docker compose logs -f oneauth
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

# 数据库恢复
cat backup_kratos.sql | docker compose exec -T postgres psql -U oneauth oneauth_kratos
```

### 客户端管理

```bash
# 创建新客户端
docker compose exec hydra hydra create client \
  --endpoint http://localhost:4445 \
  --id my-app \
  --name "My Application" \
  --grant-type authorization_code,refresh_token \
  --response-type code \
  --redirect-uri http://localhost:3000/callback \
  --scope "openid profile email offline" \
  --token-endpoint-auth-method none

# 删除客户端
docker compose exec hydra hydra delete client my-app --endpoint http://localhost:4445

# 更新客户端（需要删除后重新创建）
docker compose exec hydra hydra delete client my-app --endpoint http://localhost:4445
# 然后重新创建...
```

## 故障排查

### 问题 1: 容器无法启动

**检查步骤**:
```bash
# 1. 检查容器日志
docker compose logs kratos
docker compose logs hydra
docker compose logs oneauth

# 2. 检查端口占用
netstat -tuln | grep -E '(4433|4444|8080)'

# 3. 检查 .env 配置
cat .env | grep -E '(DSN|SECRET|URL)'

# 4. 重新构建
docker compose down
docker compose up -d --force-recreate
```

### 问题 2: 数据库连接失败

**检查步骤**:
```bash
# 1. 检查数据库服务
docker compose ps postgres

# 2. 测试数据库连接
docker compose exec postgres psql -U oneauth -d oneauth_kratos -c "SELECT 1"

# 3. 检查 DSN 配置
echo $KRATOS_DSN
echo $HYDRA_DSN

# 4. 查看数据库日志
docker compose logs postgres
```

### 问题 3: OAuth2 客户端未创建

**解决方案**:
```bash
# 1. 检查 Hydra 服务状态
docker compose ps hydra

# 2. 检查 Hydra 健康状态
curl http://localhost:4444/health/ready

# 3. 手动运行初始化脚本
./scripts/init-hydra-clients.sh test --recreate

# 4. 验证客户端
docker compose exec hydra hydra list clients --endpoint http://localhost:4445
```

### 问题 4: Web 界面无法访问

**检查步骤**:
```bash
# 1. 检查 OneAuth 服务
docker compose ps oneauth
docker compose logs oneauth

# 2. 检查端口映射
docker compose ps | grep "80"

# 3. 测试健康检查
curl http://localhost:8080/health

# 4. 检查防火墙规则
# Linux
sudo iptables -L -n | grep 80
# Windows
netsh advfirewall firewall show rule name=all | findstr 80
```

## 安全检查清单

### 生产环境部署前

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

### 配置验证

```bash
# 检查环境变量
docker compose exec oneauth env | grep -E '(KRATOS|HYDRA|LOG_LEVEL)'

# 检查 Kratos 配置
docker compose exec kratos cat /etc/config/kratos/kratos.yml

# 检查 Hydra 配置
docker compose exec hydra cat /etc/config/hydra/hydra.yml

# 检查客户端配置
docker compose exec hydra hydra list clients --endpoint http://localhost:4445
```

## 更新和维护

### 更新服务

```bash
# 1. 拉取最新镜像
docker compose pull

# 2. 重启服务（滚动更新）
docker compose up -d --no-deps oneauth

# 3. 查看日志确认
docker compose logs -f oneauth
```

### 数据库迁移

```bash
# Kratos 迁移
docker compose run --rm kratos-migrate

# Hydra 迁移
docker compose run --rm hydra-migrate
```

### 日志管理

```bash
# 查看实时日志
docker compose logs -f

# 查看最近 100 行
docker compose logs --tail=100

# 导出日志
docker compose logs > oneauth.log

# 清理日志（注意：会丢失历史日志）
docker compose down
docker system prune -a --volumes
```

## 监控和告警

### 健康检查端点

- Kratos: `http://localhost:4433/health/ready`
- Hydra: `http://localhost:4444/health/ready`
- OneAuth: `http://localhost:8080/health`

### Prometheus 监控

如果启用了 Prometheus 监控：

```yaml
# docker-compose.yml 中添加
environment:
  METRICS_ENABLED: "true"
  METRICS_PORT: "9090"
```

然后访问：
- Kratos Metrics: `http://localhost:4434/admin/metrics/prometheus`
- Hydra Metrics: `http://localhost:4445/admin/metrics/prometheus`
- OneAuth Metrics: `http://localhost:9090/metrics`

## 性能优化

### 资源限制

编辑 `docker-compose.yml`，调整资源限制：

```yaml
deploy:
  resources:
    limits:
      cpus: '2'
      memory: 2G
    reservations:
      cpus: '0.5'
      memory: 512M
```

### 数据库优化

PostgreSQL 配置优化（外部数据库）：
```sql
-- 调整连接池
ALTER SYSTEM SET max_connections = 200;

-- 调整共享内存
ALTER SYSTEM SET shared_buffers = '256MB';

-- 调整工作内存
ALTER SYSTEM SET work_mem = '16MB';

-- 重启数据库生效
SELECT pg_reload_conf();
```

## 相关文档

- [Hydra 客户端初始化指南](../scripts/HYDRA_CLIENT_INIT.md)
- [API 文档](../docs/API_DOCUMENTATION.md)
- [用户设置指南](../docs/USER_SETTINGS_GUIDE.md)
- [Ory Kratos 文档](https://www.ory.sh/docs/kratos)
- [Ory Hydra 文档](https://www.ory.sh/docs/hydra)

## 技术支持

- **文档**: [OneAuth 文档](../docs/)
- **GitHub**: [Issues](https://github.com/h2os/one-auth/issues)
- **邮箱**: support@h2os.cloud

---

**维护团队**: OneAuth Team @ H2OS Labs
**最后更新**: 2025-12-08
**版本**: v1.0.0
