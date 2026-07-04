# OneAuth 测试环境 Nginx 部署指南

## 域名配置

### 主服务域名
- **域名**: `one-auth.agentour.cloud`
- **用途**: OneAuth Web UI、API、Kratos 自助服务、Hydra OAuth2 服务
- **端口**: 443 (HTTPS)

### 管理服务域名
- **域名**: `one-auth.inside.agentour.cloud`
- **用途**: Kratos Admin API、Hydra Admin API
- **端口**: 443 (HTTPS)
- **访问限制**: 仅内网 IP 可访问

## 服务架构

```
┌─────────────────────────────────────────────────────────────────┐
│                    Nginx 反向代理 (443)                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  one-auth.agentour.cloud (公网访问)                              │
│  ├─ /                          → OneAuth Web UI (8081)         │
│  ├─ /api/*                     → OneAuth API (8080)            │
│  ├─ /self-service/*            → Kratos Public (4433)          │
│  ├─ /sessions/*                → Kratos Public (4433)          │
│  ├─ /kratos/health/*           → Kratos Health Check           │
│  ├─ /oauth2/auth               → Hydra Public (4444)           │
│  ├─ /oauth2/token              → Hydra Public (4444)           │
│  ├─ /oauth2/revoke             → Hydra Public (4444)           │
│  ├─ /oauth2/introspect         → Hydra Public (4444)           │
│  ├─ /.well-known/*             → Hydra OIDC Discovery          │
│  ├─ /userinfo                  → Hydra Userinfo                │
│  └─ /hydra/health/*            → Hydra Health Check            │
│                                                                 │
│  one-auth.inside.agentour.cloud (内网访问)                       │
│  ├─ /kratos/*                  → Kratos Admin (4434)           │
│  ├─ /hydra/*                   → Hydra Admin (4445)            │
│  └─ /health                    → 健康检查                       │
└─────────────────────────────────────────────────────────────────┘
```

## 部署步骤

### 1. DNS 配置

在您的 DNS 服务商处添加以下 A 记录：

```
one-auth.agentour.cloud         A    YOUR_SERVER_IP
one-auth.inside.agentour.cloud  A    YOUR_SERVER_IP
```

验证 DNS 解析：
```bash
nslookup one-auth.agentour.cloud
nslookup one-auth.inside.agentour.cloud
```

### 2. SSL 证书申请

#### 使用 Let's Encrypt (推荐)

```bash
# 安装 Certbot
sudo apt update
sudo apt install certbot python3-certbot-nginx

# 申请证书（会自动验证域名）
sudo certbot certonly --nginx \
  -d one-auth.agentour.cloud \
  -d one-auth.inside.agentour.cloud

# 证书文件位置
# /etc/letsencrypt/live/one-auth.agentour.cloud/fullchain.pem
# /etc/letsencrypt/live/one-auth.agentour.cloud/privkey.pem
```

**修改 Nginx 配置中的证书路径**：
```nginx
# 主服务
ssl_certificate /etc/letsencrypt/live/one-auth.agentour.cloud/fullchain.pem;
ssl_certificate_key /etc/letsencrypt/live/one-auth.agentour.cloud/privkey.pem;

# 管理服务
ssl_certificate /etc/letsencrypt/live/one-auth.inside.agentour.cloud/fullchain.pem;
ssl_certificate_key /etc/letsencrypt/live/one-auth.inside.agentour.cloud/privkey.pem;
```

#### 使用自签名证书（开发测试）

```bash
# 创建证书目录
sudo mkdir -p /etc/nginx/ssl

# 生成主服务证书
sudo openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout /etc/nginx/ssl/one-auth.agentour.cloud.key \
  -out /etc/nginx/ssl/one-auth.agentour.cloud.crt \
  -subj "/CN=one-auth.agentour.cloud"

# 生成管理服务证书
sudo openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout /etc/nginx/ssl/one-auth.inside.agentour.cloud.key \
  -out /etc/nginx/ssl/one-auth.inside.agentour.cloud.crt \
  -subj "/CN=one-auth.inside.agentour.cloud"
```

### 3. 安装 Nginx 配置

```bash
# 复制配置文件
sudo cp oneauth-test.conf /etc/nginx/conf.d/

# 创建日志目录
sudo mkdir -p /var/log/nginx

# 测试配置
sudo nginx -t

# 重载 Nginx
sudo systemctl reload nginx
```

### 4. 配置防火墙

```bash
# 开放 HTTP 和 HTTPS 端口
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp

# 查看状态
sudo ufw status
```

### 5. 更新 Kratos 配置

修改 `deploy/test/config/kratos.yml`：

```yaml
serve:
  public:
    base_url: https://one-auth.agentour.cloud/
    cors:
      enabled: true
      allowed_origins:
        - https://one-auth.agentour.cloud
  admin:
    base_url: https://one-auth.inside.agentour.cloud/kratos/

selfservice:
  default_browser_return_url: https://one-auth.agentour.cloud/
  allowed_return_urls:
    - https://one-auth.agentour.cloud

  flows:
    error:
      ui_url: https://one-auth.agentour.cloud/error
    settings:
      ui_url: https://one-auth.agentour.cloud/settings
    recovery:
      ui_url: https://one-auth.agentour.cloud/recovery
    verification:
      ui_url: https://one-auth.agentour.cloud/verification
    logout:
      after:
        default_browser_return_url: https://one-auth.agentour.cloud/login
    login:
      ui_url: https://one-auth.agentour.cloud/login
    registration:
      ui_url: https://one-auth.agentour.cloud/register
```

### 6. 更新 Hydra 配置

修改 `deploy/test/config/hydra.yml`：

```yaml
serve:
  public:
    cors:
      enabled: true
      allowed_origins:
        - https://one-auth.agentour.cloud
  admin:
    base_url: https://one-auth.inside.agentour.cloud/hydra/

urls:
  self:
    issuer: https://one-auth.agentour.cloud
  consent: https://one-auth.agentour.cloud/consent
  login: https://one-auth.agentour.cloud/login
  logout: https://one-auth.agentour.cloud/logout
  error: https://one-auth.agentour.cloud/error
  post_logout_redirect: https://one-auth.agentour.cloud/
```

### 7. 重启服务

```bash
cd deploy/test
docker-compose down
docker-compose up -d

# 查看日志
docker-compose logs -f
```

## IP 白名单配置

管理服务域名 `one-auth.inside.agentour.cloud` 默认只允许内网访问。

修改 `oneauth-test.conf` 中的 IP 白名单：

```nginx
server {
    server_name one-auth.inside.agentour.cloud;

    # 根据实际情况修改允许的 IP 段
    allow 10.0.0.0/8;           # 内网 A 类
    allow 172.16.0.0/12;        # 内网 B 类
    allow 192.168.0.0/16;       # 内网 C 类
    allow YOUR_OFFICE_IP;       # 添加办公室 IP
    deny all;

    # ...
}
```

重载配置：
```bash
sudo nginx -s reload
```

## 测试验证

### 1. 测试主服务

```bash
# 测试健康检查
curl -I https://one-auth.agentour.cloud/health

# 测试 OIDC Discovery
curl https://one-auth.agentour.cloud/.well-known/openid-configuration

# 测试 Kratos 健康检查
curl https://one-auth.agentour.cloud/kratos/health/ready

# 测试 Hydra 健康检查
curl https://one-auth.agentour.cloud/hydra/health/ready
```

### 2. 测试管理服务（需在内网）

```bash
# 测试健康检查
curl -I https://one-auth.inside.agentour.cloud/health

# 测试 Kratos Admin API
curl https://one-auth.inside.agentour.cloud/kratos/identities

# 测试 Hydra Admin API
curl https://one-auth.inside.agentour.cloud/hydra/clients
```

### 3. 测试 OAuth2 流程

在浏览器中访问：
```
https://one-auth.agentour.cloud/
```

## 监控和日志

### 查看访问日志

```bash
# 主服务访问日志
sudo tail -f /var/log/nginx/oneauth_test_access.log

# 主服务错误日志
sudo tail -f /var/log/nginx/oneauth_test_error.log

# 管理服务访问日志
sudo tail -f /var/log/nginx/oneauth_admin_access.log

# 管理服务错误日志
sudo tail -f /var/log/nginx/oneauth_admin_error.log
```

### 查看服务状态

```bash
# Nginx 状态
sudo systemctl status nginx

# 检查端口监听
sudo netstat -tlnp | grep nginx

# 查看 Docker 服务
cd deploy/test
docker-compose ps
```

## 常见问题

### 502 Bad Gateway

**原因**: 后端服务未启动或端口不正确

**解决方法**:
```bash
# 检查服务状态
cd deploy/test
docker-compose ps

# 检查端口监听
netstat -tlnp | grep -E '8080|8081|4433|4434|4444|4445'

# 查看日志
docker-compose logs -f oneauth
docker-compose logs -f kratos
docker-compose logs -f hydra
```

### SSL 证书错误

**原因**: 证书路径不正确或证书过期

**解决方法**:
```bash
# 检查证书文件
ls -la /etc/nginx/ssl/
# 或
ls -la /etc/letsencrypt/live/one-auth.agentour.cloud/

# 测试 Nginx 配置
sudo nginx -t

# 查看证书有效期
openssl x509 -in /etc/nginx/ssl/one-auth.agentour.cloud.crt -noout -dates
```

### 管理服务 403 Forbidden

**原因**: IP 不在白名单中

**解决方法**:
```bash
# 查看当前 IP
curl ifconfig.me

# 添加 IP 到白名单（修改 oneauth-test.conf）
allow YOUR_CURRENT_IP;

# 重载配置
sudo nginx -s reload
```

### Cookie 问题

**原因**: Cookie 没有正确传递

**解决方法**: 确保 Nginx 配置包含：
```nginx
proxy_set_header Cookie $http_cookie;
proxy_pass_header Set-Cookie;
```

## 日志轮转

创建 `/etc/logrotate.d/oneauth-test`:

```
/var/log/nginx/oneauth_*.log {
    daily
    missingok
    rotate 14
    compress
    delaycompress
    notifempty
    create 0640 www-data www-data
    sharedscripts
    postrotate
        [ -f /var/run/nginx.pid ] && kill -USR1 `cat /var/run/nginx.pid`
    endscript
}
```

测试日志轮转：
```bash
sudo logrotate -f /etc/logrotate.d/oneauth-test
```

## 性能优化

### 启用缓存

在 `http` 块中添加：
```nginx
proxy_cache_path /var/cache/nginx/oneauth
    levels=1:2
    keys_zone=oneauth_cache:10m
    max_size=100m
    inactive=60m;
```

### 启用 Gzip 压缩

在 `http` 块中添加：
```nginx
gzip on;
gzip_vary on;
gzip_min_length 1024;
gzip_proxied any;
gzip_comp_level 6;
gzip_types text/plain text/css text/xml text/javascript
           application/json application/javascript
           application/xml+rss application/rss+xml
           font/truetype font/opentype
           application/vnd.ms-fontobject
           image/svg+xml;
```

### 限流配置

在 `http` 块中添加：
```nginx
# 限制登录请求频率
limit_req_zone $binary_remote_addr zone=login_limit:10m rate=5r/m;

# 限制 API 请求频率
limit_req_zone $binary_remote_addr zone=api_limit:10m rate=100r/m;

server {
    location /self-service/login {
        limit_req zone=login_limit burst=3 nodelay;
        # ...
    }

    location /api/ {
        limit_req zone=api_limit burst=50 nodelay;
        # ...
    }
}
```

## 证书自动续期

Let's Encrypt 证书有效期 90 天，需要定期续期：

```bash
# 测试续期
sudo certbot renew --dry-run

# Certbot 会自动创建 cron job
sudo cat /etc/cron.d/certbot

# 手动续期
sudo certbot renew

# 续期后重载 Nginx
sudo systemctl reload nginx
```

## 安全建议

1. **使用强密码**: 修改 Kratos 和 Hydra 配置中的默认密钥
2. **启用 HTTPS**: 生产环境必须使用 HTTPS
3. **限制管理访问**: 严格控制管理服务的 IP 白名单
4. **定期更新**: 保持 Nginx、Kratos、Hydra 版本更新
5. **监控日志**: 定期检查访问日志和错误日志
6. **备份配置**: 定期备份 Nginx 配置和 SSL 证书

## 参考资料

- [Nginx 官方文档](https://nginx.org/en/docs/)
- [Ory Kratos v25.4.0 文档](https://www.ory.sh/docs/kratos)
- [Ory Hydra v25.4.0 文档](https://www.ory.sh/docs/hydra)
- [Let's Encrypt](https://letsencrypt.org/)

## 支持

如有问题，请查看：
- OneAuth 部署文档：`../README.md`
- Nginx 错误日志：`/var/log/nginx/oneauth_test_error.log`
- Docker 服务日志：`docker-compose logs -f`
