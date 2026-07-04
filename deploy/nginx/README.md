# OneAuth Nginx 配置说明

本目录包含 OneAuth（Kratos + Hydra）的 Nginx 反向代理配置模板。

## 目录结构

```
nginx/
├── README.md           # 本文件
└── oneauth.conf        # Nginx 配置模板
```

## 服务架构

OneAuth 系统由以下服务组成：

```
┌─────────────────────────────────────────────────────────┐
│                      Nginx (反向代理)                      │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  auth.example.com                                       │
│  ├─ /                    → OneAuth Web UI (8081)       │
│  ├─ /api/*               → OneAuth API (8080)          │
│  ├─ /self-service/*      → Kratos Public (4433)        │
│  ├─ /sessions/*          → Kratos Public (4433)        │
│  └─ /kratos/health/*     → Kratos Health Check         │
│                                                         │
│  oauth.example.com                                      │
│  ├─ /oauth2/auth         → Hydra Public (4444)         │
│  ├─ /oauth2/token        → Hydra Public (4444)         │
│  ├─ /.well-known/*       → Hydra Public (4444)         │
│  └─ /health/*            → Hydra Health Check          │
│                                                         │
│  localhost:4434 (仅内网)                                 │
│  └─ /*                   → Kratos Admin API            │
│                                                         │
│  localhost:4445 (仅内网)                                 │
│  └─ /*                   → Hydra Admin API             │
└─────────────────────────────────────────────────────────┘
```

## 快速开始

### 1. 安装 Nginx

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install nginx
```

**CentOS/RHEL:**
```bash
sudo yum install nginx
```

**Docker:**
```bash
docker run -d \
  --name nginx \
  -p 80:80 \
  -p 443:443 \
  -v $(pwd)/oneauth.conf:/etc/nginx/conf.d/oneauth.conf:ro \
  nginx:alpine
```

### 2. 配置域名

修改 `oneauth.conf` 中的域名：

```nginx
# OneAuth 服务
server_name auth.example.com;

# OAuth2 服务
server_name oauth.example.com;
```

替换为您的实际域名，例如：
- `auth.yourdomain.com`
- `oauth.yourdomain.com`

### 3. 安装配置文件

```bash
# 复制配置文件到 Nginx 目录
sudo cp oneauth.conf /etc/nginx/conf.d/

# 测试配置
sudo nginx -t

# 重载 Nginx
sudo nginx -s reload
```

### 4. 配置 DNS

将域名解析到 Nginx 服务器的 IP 地址：

```
auth.example.com    A    YOUR_SERVER_IP
oauth.example.com   A    YOUR_SERVER_IP
```

### 5. 启动 OneAuth 服务

确保 OneAuth、Kratos 和 Hydra 服务正在运行：

```bash
cd ../test  # 或 prod
docker-compose up -d
```

## 生产环境配置

### 1. 启用 HTTPS

#### 使用 Let's Encrypt

```bash
# 安装 Certbot
sudo apt install certbot python3-certbot-nginx

# 自动配置 SSL
sudo certbot --nginx -d auth.example.com -d oauth.example.com
```

#### 使用自己的证书

1. 取消注释 `oneauth.conf` 中的 HTTPS 配置
2. 将证书文件放置在指定位置：
   ```bash
   /etc/nginx/ssl/auth.example.com.crt
   /etc/nginx/ssl/auth.example.com.key
   /etc/nginx/ssl/oauth.example.com.crt
   /etc/nginx/ssl/oauth.example.com.key
   ```

3. 启用 HTTP 到 HTTPS 重定向：
   ```nginx
   server {
       listen 80;
       server_name auth.example.com;
       return 301 https://$server_name$request_uri;
   }
   ```

### 2. 安全加固

#### 限制请求频率

在 `http` 块中添加：

```nginx
# 限制请求频率
limit_req_zone $binary_remote_addr zone=login_limit:10m rate=5r/m;
limit_req_zone $binary_remote_addr zone=api_limit:10m rate=100r/m;

server {
    # 登录端点限流
    location /self-service/login {
        limit_req zone=login_limit burst=3 nodelay;
        # ...
    }

    # API 限流
    location /api/ {
        limit_req zone=api_limit burst=50 nodelay;
        # ...
    }
}
```

#### 添加 WAF 规则

```nginx
# 阻止常见攻击
if ($request_method !~ ^(GET|HEAD|POST|PUT|DELETE|OPTIONS)$ ) {
    return 444;
}

# SQL 注入防护
if ($query_string ~* "union.*select|insert.*into|delete.*from") {
    return 403;
}

# XSS 防护
if ($query_string ~* "<script|javascript:|eval\(") {
    return 403;
}
```

### 3. 性能优化

#### 启用缓存

```nginx
# 添加缓存配置
proxy_cache_path /var/cache/nginx levels=1:2 keys_zone=oneauth_cache:10m max_size=100m inactive=60m;

server {
    # 静态资源缓存
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2)$ {
        proxy_pass http://oneauth_web;
        proxy_cache oneauth_cache;
        proxy_cache_valid 200 1d;
        proxy_cache_use_stale error timeout updating http_500 http_502 http_503 http_504;
        expires 1d;
        add_header Cache-Control "public, immutable";
    }
}
```

#### 启用 Gzip 压缩

```nginx
# 在 http 块中添加
gzip on;
gzip_vary on;
gzip_min_length 1024;
gzip_proxied any;
gzip_comp_level 6;
gzip_types text/plain text/css text/xml text/javascript application/json application/javascript application/xml+rss application/rss+xml font/truetype font/opentype application/vnd.ms-fontobject image/svg+xml;
```

### 4. 日志管理

#### 日志轮转

创建 `/etc/logrotate.d/oneauth`:

```
/var/log/nginx/oneauth_*.log {
    daily
    missingok
    rotate 14
    compress
    delaycompress
    notifempty
    create 0640 nginx nginx
    sharedscripts
    postrotate
        [ -f /var/run/nginx.pid ] && kill -USR1 `cat /var/run/nginx.pid`
    endscript
}
```

#### 访问日志格式

```nginx
log_format oneauth_access '$remote_addr - $remote_user [$time_local] '
                         '"$request" $status $body_bytes_sent '
                         '"$http_referer" "$http_user_agent" '
                         '$request_time $upstream_response_time';

access_log /var/log/nginx/oneauth_access.log oneauth_access;
```

## 配置说明

### 上游服务器

```nginx
upstream oneauth_web {
    server localhost:8081;      # OneAuth Web UI
    keepalive 32;               # 保持连接池
}
```

- `keepalive`: 保持与后端的连接，减少连接建立开销

### 代理设置

```nginx
proxy_set_header Host $host;
proxy_set_header X-Real-IP $remote_addr;
proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
proxy_set_header X-Forwarded-Proto $scheme;
```

这些头信息确保后端服务能够获取真实的客户端信息。

### Cookie 处理

```nginx
proxy_set_header Cookie $http_cookie;
proxy_pass_header Set-Cookie;
```

Kratos 和 Hydra 依赖 Cookie 进行会话管理，必须正确传递。

### CORS 配置

对于需要跨域访问的 API，配置已包含 OPTIONS 预检请求处理：

```nginx
if ($request_method = 'OPTIONS') {
    add_header 'Access-Control-Allow-Origin' '$http_origin' always;
    add_header 'Access-Control-Allow-Credentials' 'true' always;
    return 204;
}
```

## 监控和调试

### 查看日志

```bash
# 实时查看访问日志
sudo tail -f /var/log/nginx/oneauth_access.log

# 查看错误日志
sudo tail -f /var/log/nginx/oneauth_error.log

# 查看 Kratos 管理日志
sudo tail -f /var/log/nginx/kratos_admin_access.log

# 查看 Hydra 公共 API 日志
sudo tail -f /var/log/nginx/hydra_public_access.log
```

### 测试配置

```bash
# 测试 Nginx 配置
sudo nginx -t

# 检查端口监听
sudo netstat -tlnp | grep nginx

# 测试端点
curl -I http://auth.example.com/health
curl -I http://oauth.example.com/health/ready
```

### 常见问题

#### 502 Bad Gateway

- 检查后端服务是否运行：`docker-compose ps`
- 检查端口是否正确：`netstat -tlnp | grep -E '8080|8081|4433|4444'`
- 查看错误日志：`tail -f /var/log/nginx/oneauth_error.log`

#### Cookie 问题

确保 Nginx 配置中包含：
```nginx
proxy_set_header Cookie $http_cookie;
proxy_pass_header Set-Cookie;
```

#### CORS 错误

检查 Kratos 和 Hydra 配置中的 CORS 设置是否包含前端域名。

## 高可用配置

### 负载均衡

```nginx
upstream oneauth_api {
    least_conn;                    # 最少连接算法
    server 10.0.0.1:8080 weight=1 max_fails=3 fail_timeout=30s;
    server 10.0.0.2:8080 weight=1 max_fails=3 fail_timeout=30s;
    server 10.0.0.3:8080 backup;   # 备份服务器
    keepalive 32;
}
```

### 健康检查

```nginx
location /health {
    access_log off;
    proxy_pass http://oneauth_api/health;

    # 健康检查超时
    proxy_connect_timeout 2s;
    proxy_read_timeout 2s;
}
```

## 参考资料

- [Nginx 官方文档](https://nginx.org/en/docs/)
- [Ory Kratos 文档](https://www.ory.sh/docs/kratos)
- [Ory Hydra 文档](https://www.ory.sh/docs/hydra)
- [Let's Encrypt](https://letsencrypt.org/)

## 支持

如有问题，请查看：
- OneAuth 部署文档：`../README.md`
- Nginx 错误日志：`/var/log/nginx/oneauth_error.log`
- 后端服务日志：`docker-compose logs -f`
