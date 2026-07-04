# One-Auth 生产环境部署方案

本文档描述如何在生产环境使用 Docker Compose 部署 One-Auth 系统，包括 Ory Kratos v25.4.0、Ory Hydra v25.4.0，通过 Traefik 反向代理对外提供服务。

## 系统架构

```
Internet
    │
    └──> Traefik (宿主机)
            │
            ├──> One-Auth API (Docker)
            ├──> Kratos Public API (Docker)
            ├──> Kratos Admin API (Docker)
            ├──> Hydra Public API (Docker)
            └──> Hydra Admin API (Docker)
                     │
                     └──> PostgreSQL (宿主机)
                     └──> Redis (Docker)
```

## 前置条件

### 1. 宿主机要求

- Docker Engine 24.0+
- Docker Compose v2.20+
- PostgreSQL 14+ (已安装在宿主机)
- Traefik v2.10+ (已部署并运行)
- 域名解析已配置

### 2. PostgreSQL 数据库准备

在宿主机 PostgreSQL 中创建所需数据库：

```sql
-- 连接到 PostgreSQL
psql -U postgres

-- 创建 Kratos 数据库
CREATE DATABASE kratos;
CREATE USER kratos WITH ENCRYPTED PASSWORD 'your_secure_password_here';
GRANT ALL PRIVILEGES ON DATABASE kratos TO kratos;

-- 创建 Hydra 数据库
CREATE DATABASE hydra;
CREATE USER hydra WITH ENCRYPTED PASSWORD 'your_secure_password_here';
GRANT ALL PRIVILEGES ON DATABASE hydra TO hydra;

-- 退出
\q
```

### 3. 网络配置

确保 Traefik 已配置外部网络：

```bash
# 创建 Traefik 外部网络（如果不存在）
docker network create traefik-public
```

## 部署步骤

### 1. 准备配置文件

#### 1.1 创建生产环境配置文件

创建 `.env.production` 文件：

```bash
# ====================================
# 域名配置
# ====================================
DOMAIN=auth.example.com
KRATOS_PUBLIC_DOMAIN=auth.example.com
KRATOS_ADMIN_DOMAIN=auth-admin.example.com
HYDRA_PUBLIC_DOMAIN=oauth.example.com
HYDRA_ADMIN_DOMAIN=oauth-admin.example.com

# ====================================
# PostgreSQL 数据库配置 (宿主机)
# ====================================
# 宿主机 IP (Docker 容器访问宿主机数据库)
# Linux: 使用 host.docker.internal 或宿主机实际 IP
# Windows/Mac: 使用 host.docker.internal
DB_HOST=host.docker.internal
DB_PORT=5432

# Kratos 数据库
KRATOS_DB_USER=kratos
KRATOS_DB_PASSWORD=your_secure_password_here
KRATOS_DB_NAME=kratos

# Hydra 数据库
HYDRA_DB_USER=hydra
HYDRA_DB_PASSWORD=your_secure_password_here
HYDRA_DB_NAME=hydra

# ====================================
# Hydra 密钥配置 (务必修改!)
# ====================================
# 生成方式: openssl rand -hex 32
HYDRA_SYSTEM_SECRET=change_me_to_random_32_chars_hex
HYDRA_COOKIE_SECRET=change_me_to_random_32_chars_hex

# ====================================
# One-Auth API 配置
# ====================================
API_ADDR=:8080
WEB_ADDR=:80

# Kratos 内部 URL
KRATOS_PUBLIC_URL=http://kratos:4433
KRATOS_ADMIN_URL=http://kratos:4434

# Hydra 内部 URL
HYDRA_PUBLIC_URL=http://hydra:4444
HYDRA_ADMIN_URL=http://hydra:4445

# ====================================
# 阿里云短信配置
# ====================================
SMS_ACCESS_KEY_ID=your_access_key_id
SMS_ACCESS_KEY_SECRET=your_access_key_secret
SMS_SIGN_NAME=YourSignName
SMS_TEMPLATE_CODE=SMS_123456789

# SMS 验证码配置
SMS_CODE_LENGTH=6
SMS_CODE_EXPIRATION=300
SMS_RATE_LIMIT_PER_HOUR=10

# ====================================
# WeChat 网站登录配置
# ====================================
WECHAT_APP_ID=your_wechat_app_id
WECHAT_APP_SECRET=your_wechat_app_secret
WECHAT_REDIRECT_URL=https://${DOMAIN}/wechat/callback

# ====================================
# WeChat 小程序配置
# ====================================
WECHAT_MINI_APP_ID=your_mini_app_id
WECHAT_MINI_APP_SECRET=your_mini_app_secret

# Native OAuth 配置
NATIVE_OAUTH_CLIENT_ID=oneauth-wechat-mini
NATIVE_OAUTH_REDIRECT_URI=https://${DOMAIN}/oauth/native/callback
NATIVE_OAUTH_SCOPE=openid profile email offline
NATIVE_OAUTH_REMEMBER_FOR=86400

# Token introspection
TOKEN_INTROSPECTION_ENABLED=true

# ====================================
# Traefik 标签配置
# ====================================
TRAEFIK_NETWORK=traefik-public

# TLS 配置
TRAEFIK_CERT_RESOLVER=letsencrypt

# ====================================
# 日志配置
# ====================================
LOG_LEVEL=info
KRATOS_LOG_LEVEL=info
HYDRA_LOG_LEVEL=info
```

#### 1.2 生成 Hydra 密钥

```bash
# 生成 HYDRA_SYSTEM_SECRET
openssl rand -hex 32

# 生成 HYDRA_COOKIE_SECRET
openssl rand -hex 32
```

将生成的密钥填入 `.env.production` 文件。

### 2. 创建生产环境 Docker Compose 配置

创建 `docker-compose.production.yml` 文件：

```yaml
version: '3.8'

services:
  # ====================================
  # Redis 缓存
  # ====================================
  redis:
    image: redis:7-alpine
    container_name: oneauth-redis
    volumes:
      - redis-data:/data
    networks:
      - oneauth-internal
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 3
    command: redis-server --appendonly yes --maxmemory 256mb --maxmemory-policy allkeys-lru

  # ====================================
  # Kratos 数据库迁移
  # ====================================
  kratos-migrate:
    image: oryd/kratos:v25.4.0
    container_name: oneauth-kratos-migrate
    environment:
      DSN: postgres://${KRATOS_DB_USER}:${KRATOS_DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${KRATOS_DB_NAME}?sslmode=disable
    volumes:
      - ./kratos:/etc/config/kratos:ro
    command: -c /etc/config/kratos/kratos.yml migrate sql -e --yes
    networks:
      - oneauth-internal
    restart: on-failure
    extra_hosts:
      - "host.docker.internal:host-gateway"

  # ====================================
  # Ory Kratos - 身份认证服务
  # ====================================
  kratos:
    image: oryd/kratos:v25.4.0
    container_name: oneauth-kratos
    environment:
      DSN: postgres://${KRATOS_DB_USER}:${KRATOS_DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${KRATOS_DB_NAME}?sslmode=disable
      LOG_LEVEL: ${KRATOS_LOG_LEVEL:-info}
      SERVE_PUBLIC_BASE_URL: https://${KRATOS_PUBLIC_DOMAIN}
      SERVE_ADMIN_BASE_URL: https://${KRATOS_ADMIN_DOMAIN}
      SELFSERVICE_DEFAULT_BROWSER_RETURN_URL: https://${DOMAIN}
      SELFSERVICE_ALLOWED_RETURN_URLS: https://${DOMAIN}
    volumes:
      - ./kratos:/etc/config/kratos:ro
    command: serve -c /etc/config/kratos/kratos.yml
    networks:
      - oneauth-internal
      - traefik-public
    depends_on:
      kratos-migrate:
        condition: service_completed_successfully
      redis:
        condition: service_healthy
    restart: unless-stopped
    extra_hosts:
      - "host.docker.internal:host-gateway"
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:4433/health/ready"]
      interval: 10s
      timeout: 3s
      retries: 5
      start_period: 30s
    labels:
      # Public API
      - "traefik.enable=true"
      - "traefik.http.routers.kratos-public.rule=Host(`${KRATOS_PUBLIC_DOMAIN}`)"
      - "traefik.http.routers.kratos-public.entrypoints=websecure"
      - "traefik.http.routers.kratos-public.tls=true"
      - "traefik.http.routers.kratos-public.tls.certresolver=${TRAEFIK_CERT_RESOLVER}"
      - "traefik.http.routers.kratos-public.service=kratos-public"
      - "traefik.http.services.kratos-public.loadbalancer.server.port=4433"

      # Admin API
      - "traefik.http.routers.kratos-admin.rule=Host(`${KRATOS_ADMIN_DOMAIN}`)"
      - "traefik.http.routers.kratos-admin.entrypoints=websecure"
      - "traefik.http.routers.kratos-admin.tls=true"
      - "traefik.http.routers.kratos-admin.tls.certresolver=${TRAEFIK_CERT_RESOLVER}"
      - "traefik.http.routers.kratos-admin.service=kratos-admin"
      - "traefik.http.services.kratos-admin.loadbalancer.server.port=4434"

      # IP 白名单 (可选，保护 Admin API)
      # - "traefik.http.routers.kratos-admin.middlewares=admin-ipwhitelist"
      # - "traefik.http.middlewares.admin-ipwhitelist.ipwhitelist.sourcerange=10.0.0.0/8,172.16.0.0/12,192.168.0.0/16"

  # ====================================
  # Hydra 数据库迁移
  # ====================================
  hydra-migrate:
    image: oryd/hydra:v25.4.0
    container_name: oneauth-hydra-migrate
    environment:
      DSN: postgres://${HYDRA_DB_USER}:${HYDRA_DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${HYDRA_DB_NAME}?sslmode=disable
    command: migrate sql -e --yes
    networks:
      - oneauth-internal
    restart: on-failure
    extra_hosts:
      - "host.docker.internal:host-gateway"

  # ====================================
  # Ory Hydra - OAuth2/OIDC 服务
  # ====================================
  hydra:
    image: oryd/hydra:v25.4.0
    container_name: oneauth-hydra
    environment:
      DSN: postgres://${HYDRA_DB_USER}:${HYDRA_DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${HYDRA_DB_NAME}?sslmode=disable
      URLS_SELF_ISSUER: https://${HYDRA_PUBLIC_DOMAIN}
      URLS_CONSENT: https://${DOMAIN}/consent
      URLS_LOGIN: https://${DOMAIN}/login
      URLS_LOGOUT: https://${DOMAIN}/logout
      URLS_ERROR: https://${DOMAIN}/error
      SECRETS_SYSTEM: ${HYDRA_SYSTEM_SECRET}
      SECRETS_COOKIE: ${HYDRA_COOKIE_SECRET}
      LOG_LEVEL: ${HYDRA_LOG_LEVEL:-info}
      OIDC_SUBJECT_IDENTIFIERS_SUPPORTED_TYPES: public,pairwise
      OIDC_SUBJECT_IDENTIFIERS_PAIRWISE_SALT: ${HYDRA_SYSTEM_SECRET}
      SERVE_COOKIES_SAME_SITE_MODE: Lax
      SERVE_COOKIES_SAME_SITE_LEGACY_WORKAROUND: "true"
    command: serve all --dev
    networks:
      - oneauth-internal
      - traefik-public
    depends_on:
      hydra-migrate:
        condition: service_completed_successfully
    restart: unless-stopped
    extra_hosts:
      - "host.docker.internal:host-gateway"
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:4444/health/ready"]
      interval: 10s
      timeout: 3s
      retries: 5
      start_period: 30s
    labels:
      # Public API
      - "traefik.enable=true"
      - "traefik.http.routers.hydra-public.rule=Host(`${HYDRA_PUBLIC_DOMAIN}`)"
      - "traefik.http.routers.hydra-public.entrypoints=websecure"
      - "traefik.http.routers.hydra-public.tls=true"
      - "traefik.http.routers.hydra-public.tls.certresolver=${TRAEFIK_CERT_RESOLVER}"
      - "traefik.http.routers.hydra-public.service=hydra-public"
      - "traefik.http.services.hydra-public.loadbalancer.server.port=4444"

      # Admin API
      - "traefik.http.routers.hydra-admin.rule=Host(`${HYDRA_ADMIN_DOMAIN}`)"
      - "traefik.http.routers.hydra-admin.entrypoints=websecure"
      - "traefik.http.routers.hydra-admin.tls=true"
      - "traefik.http.routers.hydra-admin.tls.certresolver=${TRAEFIK_CERT_RESOLVER}"
      - "traefik.http.routers.hydra-admin.service=hydra-admin"
      - "traefik.http.services.hydra-admin.loadbalancer.server.port=4445"

      # IP 白名单 (可选，保护 Admin API)
      # - "traefik.http.routers.hydra-admin.middlewares=admin-ipwhitelist"

  # ====================================
  # One-Auth 服务
  # ====================================
  one-auth:
    build:
      context: .
      dockerfile: Dockerfile
    image: h2oslabs/one-auth:latest
    container_name: oneauth-api
    environment:
      # 服务地址
      API_ADDR: ${API_ADDR}
      WEB_ADDR: ${WEB_ADDR}

      # Kratos URLs (内部)
      KRATOS_PUBLIC_URL: ${KRATOS_PUBLIC_URL}
      KRATOS_ADMIN_URL: ${KRATOS_ADMIN_URL}

      # Hydra URLs (内部)
      HYDRA_PUBLIC_URL: ${HYDRA_PUBLIC_URL}
      HYDRA_ADMIN_URL: ${HYDRA_ADMIN_URL}

      # WeChat 配置
      WECHAT_APP_ID: ${WECHAT_APP_ID}
      WECHAT_APP_SECRET: ${WECHAT_APP_SECRET}
      WECHAT_REDIRECT_URL: ${WECHAT_REDIRECT_URL}
      WECHAT_MINI_APP_ID: ${WECHAT_MINI_APP_ID}
      WECHAT_MINI_APP_SECRET: ${WECHAT_MINI_APP_SECRET}

      # Native OAuth
      NATIVE_OAUTH_CLIENT_ID: ${NATIVE_OAUTH_CLIENT_ID}
      NATIVE_OAUTH_REDIRECT_URI: ${NATIVE_OAUTH_REDIRECT_URI}
      NATIVE_OAUTH_SCOPE: ${NATIVE_OAUTH_SCOPE}
      NATIVE_OAUTH_REMEMBER_FOR: ${NATIVE_OAUTH_REMEMBER_FOR}

      # Token introspection
      TOKEN_INTROSPECTION_ENABLED: ${TOKEN_INTROSPECTION_ENABLED}

      # 阿里云短信
      SMS_ACCESS_KEY_ID: ${SMS_ACCESS_KEY_ID}
      SMS_ACCESS_KEY_SECRET: ${SMS_ACCESS_KEY_SECRET}
      SMS_SIGN_NAME: ${SMS_SIGN_NAME}
      SMS_TEMPLATE_CODE: ${SMS_TEMPLATE_CODE}
      SMS_CODE_LENGTH: ${SMS_CODE_LENGTH}
      SMS_CODE_EXPIRATION: ${SMS_CODE_EXPIRATION}
      SMS_RATE_LIMIT_PER_HOUR: ${SMS_RATE_LIMIT_PER_HOUR}

      # Web 代理配置
      API_PROXY_URL: http://localhost:8080
      KRATOS_PROXY_URL: ${KRATOS_PUBLIC_URL}

      # Redis
      REDIS_URL: redis://redis:6379/0

      # 日志
      LOG_LEVEL: ${LOG_LEVEL:-info}
    networks:
      - oneauth-internal
      - traefik-public
    depends_on:
      kratos:
        condition: service_healthy
      hydra:
        condition: service_healthy
      redis:
        condition: service_healthy
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/health"]
      interval: 10s
      timeout: 3s
      retries: 3
      start_period: 10s
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.oneauth.rule=Host(`${DOMAIN}`)"
      - "traefik.http.routers.oneauth.entrypoints=websecure"
      - "traefik.http.routers.oneauth.tls=true"
      - "traefik.http.routers.oneauth.tls.certresolver=${TRAEFIK_CERT_RESOLVER}"
      - "traefik.http.routers.oneauth.service=oneauth"
      - "traefik.http.services.oneauth.loadbalancer.server.port=80"

      # 安全头
      - "traefik.http.routers.oneauth.middlewares=oneauth-headers"
      - "traefik.http.middlewares.oneauth-headers.headers.stsSeconds=31536000"
      - "traefik.http.middlewares.oneauth-headers.headers.stsIncludeSubdomains=true"
      - "traefik.http.middlewares.oneauth-headers.headers.stsPreload=true"
      - "traefik.http.middlewares.oneauth-headers.headers.contentTypeNosniff=true"
      - "traefik.http.middlewares.oneauth-headers.headers.browserXssFilter=true"
      - "traefik.http.middlewares.oneauth-headers.headers.frameDeny=true"

# ====================================
# Volumes
# ====================================
volumes:
  redis-data:
    driver: local

# ====================================
# Networks
# ====================================
networks:
  oneauth-internal:
    driver: bridge
  traefik-public:
    external: true
```

### 3. 构建和部署

#### 3.1 构建 One-Auth 镜像

```bash
# 构建镜像
docker compose -f docker-compose.production.yml build one-auth

# 或者使用自定义标签
docker build -t h2oslabs/one-auth:v1.0.0 .
```

#### 3.2 启动服务

```bash
# 使用生产环境配置启动
docker compose -f docker-compose.production.yml --env-file .env.production up -d

# 查看日志
docker compose -f docker-compose.production.yml logs -f

# 查看特定服务日志
docker compose -f docker-compose.production.yml logs -f one-auth
docker compose -f docker-compose.production.yml logs -f kratos
docker compose -f docker-compose.production.yml logs -f hydra
```

#### 3.3 验证服务状态

```bash
# 检查所有服务状态
docker compose -f docker-compose.production.yml ps

# 检查健康状态
docker compose -f docker-compose.production.yml ps | grep healthy
```

### 4. 初始化 OAuth2 客户端

创建用于 WeChat 小程序的 Hydra OAuth2 客户端：

```bash
# 进入 Hydra 容器
docker exec -it oneauth-hydra sh

# 创建 OAuth2 客户端
hydra create client \
  --endpoint http://localhost:4445 \
  --id oneauth-wechat-mini \
  --name "WeChat Mini Program" \
  --secret your_client_secret_here \
  --grant-types authorization_code,refresh_token \
  --response-types code,id_token \
  --scope openid,profile,email,offline \
  --callbacks https://your-domain.com/oauth/native/callback \
  --token-endpoint-auth-method client_secret_post

# 创建 BFF 客户端（前端使用）
hydra create client \
  --endpoint http://localhost:4445 \
  --id oneauth-bff \
  --name "OneAuth BFF Client" \
  --secret your_bff_client_secret_here \
  --grant-types authorization_code,refresh_token \
  --response-types code,id_token \
  --scope openid,profile,email,offline \
  --callbacks https://your-domain.com/callback \
  --token-endpoint-auth-method client_secret_post

# 退出容器
exit
```

或使用提供的脚本：

```bash
# 为 WeChat 小程序创建客户端
chmod +x scripts/create-hydra-mini-client.sh
./scripts/create-hydra-mini-client.sh

# 为 BFF 创建客户端
chmod +x scripts/create-hydra-bff-client.sh
./scripts/create-hydra-bff-client.sh
```

## 服务访问地址

部署完成后，服务将通过以下 URL 访问：

| 服务 | URL | 说明 |
|------|-----|------|
| One-Auth Web UI | `https://auth.example.com` | 用户登录/注册界面 |
| One-Auth API | `https://auth.example.com/api/*` | SMS API 和其他业务接口 |
| Kratos Public API | `https://auth.example.com` (由 One-Auth 代理) | 身份认证公开接口 |
| Kratos Admin API | `https://auth-admin.example.com` | Kratos 管理接口（内部使用） |
| Hydra Public API | `https://oauth.example.com` | OAuth2/OIDC 公开接口 |
| Hydra Admin API | `https://oauth-admin.example.com` | Hydra 管理接口（内部使用） |

## 安全加固

### 1. Admin API 访问控制

取消注释 Traefik 标签中的 IP 白名单配置，限制 Admin API 访问：

```yaml
labels:
  - "traefik.http.routers.kratos-admin.middlewares=admin-ipwhitelist"
  - "traefik.http.middlewares.admin-ipwhitelist.ipwhitelist.sourcerange=YOUR_OFFICE_IP/32,YOUR_VPN_IP/24"
```

### 2. 数据库访问控制

在 PostgreSQL 配置 `pg_hba.conf` 中限制连接来源：

```conf
# 只允许 Docker 网桥和本地连接
host    kratos    kratos    172.16.0.0/12    md5
host    hydra     hydra     172.16.0.0/12    md5
host    all       all       127.0.0.1/32     md5
```

### 3. 环境变量保护

```bash
# 设置 .env.production 权限
chmod 600 .env.production

# 确保敏感文件不被提交
echo ".env.production" >> .gitignore
```

### 4. 启用 HTTPS 和 HSTS

确保 Traefik 配置了 Let's Encrypt：

```yaml
# traefik.yml
certificatesResolvers:
  letsencrypt:
    acme:
      email: your-email@example.com
      storage: /letsencrypt/acme.json
      httpChallenge:
        entryPoint: web
```

## 监控和日志

### 1. 查看实时日志

```bash
# 所有服务
docker compose -f docker-compose.production.yml logs -f

# 特定服务
docker compose -f docker-compose.production.yml logs -f one-auth
docker compose -f docker-compose.production.yml logs -f kratos
docker compose -f docker-compose.production.yml logs -f hydra
```

### 2. 日志收集（可选）

集成到 ELK、Loki 或其他日志系统：

```yaml
# 添加到服务配置
logging:
  driver: "json-file"
  options:
    max-size: "10m"
    max-file: "3"
    labels: "service,environment"
```

### 3. 健康检查

```bash
# One-Auth
curl https://auth.example.com/health

# Kratos
curl https://auth.example.com/health/ready

# Hydra
curl https://oauth.example.com/health/ready
```

## 备份和恢复

### 1. 数据库备份

```bash
# 备份 Kratos 数据库
pg_dump -U kratos -h localhost kratos > kratos_backup_$(date +%Y%m%d).sql

# 备份 Hydra 数据库
pg_dump -U hydra -h localhost hydra > hydra_backup_$(date +%Y%m%d).sql
```

### 2. Redis 数据备份

```bash
# 触发 Redis 快照
docker exec oneauth-redis redis-cli BGSAVE

# 复制 dump.rdb
docker cp oneauth-redis:/data/dump.rdb ./redis_backup_$(date +%Y%m%d).rdb
```

### 3. 配置文件备份

```bash
# 备份配置目录
tar -czf oneauth_config_backup_$(date +%Y%m%d).tar.gz \
  .env.production \
  docker-compose.production.yml \
  kratos/
```

## 更新和维护

### 1. 更新服务

```bash
# 拉取最新镜像
docker compose -f docker-compose.production.yml pull

# 重新构建 One-Auth
docker compose -f docker-compose.production.yml build one-auth

# 重启服务（滚动更新）
docker compose -f docker-compose.production.yml up -d --no-deps --build one-auth
```

### 2. 数据库迁移

Kratos 和 Hydra 的数据库迁移会在启动时自动执行。如需手动执行：

```bash
# Kratos 迁移
docker compose -f docker-compose.production.yml run --rm kratos-migrate

# Hydra 迁移
docker compose -f docker-compose.production.yml run --rm hydra-migrate
```

### 3. 清理未使用资源

```bash
# 清理未使用的镜像
docker image prune -a

# 清理未使用的卷
docker volume prune
```

## 故障排查

### 1. 服务无法启动

```bash
# 查看服务状态
docker compose -f docker-compose.production.yml ps

# 查看详细日志
docker compose -f docker-compose.production.yml logs --tail=100 [service-name]

# 检查数据库连接
docker exec -it oneauth-kratos sh
wget -O- http://host.docker.internal:5432
```

### 2. 数据库连接问题

```bash
# 测试宿主机数据库连接
psql -h localhost -U kratos -d kratos

# 检查 PostgreSQL 是否监听所有接口
netstat -an | grep 5432

# 修改 postgresql.conf
listen_addresses = '*'
```

### 3. Traefik 路由问题

```bash
# 查看 Traefik 日志
docker logs traefik

# 检查路由配置
docker exec traefik traefik version
curl http://localhost:8080/api/http/routers  # 需要启用 API
```

## 性能优化

### 1. Redis 调优

```yaml
redis:
  command: |
    redis-server
    --appendonly yes
    --maxmemory 512mb
    --maxmemory-policy allkeys-lru
    --save 60 1000
```

### 2. PostgreSQL 连接池

在 Kratos/Hydra 环境变量中配置连接池：

```bash
DSN: postgres://user:pass@host/db?sslmode=disable&max_conns=20&max_idle_conns=5
```

### 3. 资源限制

```yaml
services:
  one-auth:
    deploy:
      resources:
        limits:
          cpus: '1.0'
          memory: 512M
        reservations:
          cpus: '0.5'
          memory: 256M
```

## 参考文档

- [Ory Kratos Documentation](https://www.ory.sh/docs/kratos)
- [Ory Hydra Documentation](https://www.ory.sh/docs/hydra)
- [Traefik Documentation](https://doc.traefik.io/traefik/)
- [Docker Compose Documentation](https://docs.docker.com/compose/)

## 支持

如有问题，请查看项目 GitHub Issues 或联系技术支持。
