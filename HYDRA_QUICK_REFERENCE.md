# Hydra 快速参考

## 服务端口

- **Kratos Public:** http://localhost:4433
- **Kratos Admin:** http://localhost:4434
- **Hydra Public:** http://localhost:4444
- **Hydra Admin:** http://localhost:4445
- **One-Auth Web:** http://localhost:8081
- **One-Auth API:** http://localhost:8080

## 快速启动

```powershell
# Windows PowerShell
.\scripts\start-local.ps1
```

```bash
# Linux/Mac
./scripts/start-local.sh
```

## 创建 OAuth2 客户端

### 使用脚本（推荐）

```powershell
# Windows
.\scripts\create-hydra-client.ps1 -Name "我的应用" -RedirectUri "http://localhost:3000/callback"
```

```bash
# Linux/Mac
./scripts/create-hydra-client.sh "我的应用" "http://localhost:3000/callback"
```

### 手动创建

```bash
# 使用 Hydra CLI
./bin/hydra create client \
  --endpoint http://localhost:4445 \
  --name "我的应用" \
  --grant-types authorization_code,refresh_token \
  --response-types code,id_token \
  --scope openid,profile,email,phone \
  --redirect-uris http://localhost:3000/callback \
  --token-endpoint-auth-method client_secret_post

# 使用 curl
curl -X POST http://localhost:4445/admin/clients \
  -H "Content-Type: application/json" \
  -d '{
    "client_name": "我的应用",
    "grant_types": ["authorization_code", "refresh_token"],
    "response_types": ["code", "id_token"],
    "scope": "openid profile email phone",
    "redirect_uris": ["http://localhost:3000/callback"],
    "token_endpoint_auth_method": "client_secret_post"
  }'
```

## OAuth2 授权流程测试

### 1. 发起授权请求

```bash
# 浏览器访问
http://localhost:4444/oauth2/auth?client_id=YOUR_CLIENT_ID&response_type=code&scope=openid+profile+email&redirect_uri=http://localhost:3000/callback&state=random-state
```

### 2. 用户登录

系统会自动重定向到 One-Auth 登录页面（http://localhost:8081/login）

### 3. 授权同意

登录成功后会跳转到同意页面（http://localhost:8081/consent）

### 4. 获取授权码

用户同意后会重定向到 `redirect_uri`，并携带 `code` 参数

### 5. 换取 Token

```bash
curl -X POST http://localhost:4444/oauth2/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=authorization_code" \
  -d "code=YOUR_AUTH_CODE" \
  -d "redirect_uri=http://localhost:3000/callback" \
  -d "client_id=YOUR_CLIENT_ID" \
  -d "client_secret=YOUR_CLIENT_SECRET"
```

响应示例：
```json
{
  "access_token": "ory_at_...",
  "refresh_token": "ory_rt_...",
  "id_token": "eyJhbGci...",
  "token_type": "bearer",
  "expires_in": 3599
}
```

## 常用命令

### 查看所有客户端

```bash
curl http://localhost:4445/admin/clients
```

### 查看特定客户端

```bash
curl http://localhost:4445/admin/clients/YOUR_CLIENT_ID
```

### 删除客户端

```bash
curl -X DELETE http://localhost:4445/admin/clients/YOUR_CLIENT_ID
```

### 撤销 Token

```bash
curl -X POST http://localhost:4444/oauth2/revoke \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=YOUR_TOKEN" \
  -d "client_id=YOUR_CLIENT_ID" \
  -d "client_secret=YOUR_CLIENT_SECRET"
```

### 内省 Token（验证）

```bash
curl -X POST http://localhost:4445/admin/oauth2/introspect \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "token=YOUR_ACCESS_TOKEN"
```

## 故障排查

### 检查服务状态

```bash
# Kratos
curl http://localhost:4433/health/ready

# Hydra
curl http://localhost:4444/health/ready
```

### 查看日志

```bash
# Kratos
tail -f logs/kratos.log

# Hydra
tail -f logs/hydra.log
```

### 数据库连接

```bash
# 连接 Kratos 数据库
psql -U postgres -d kratos

# 连接 Hydra 数据库
psql -U postgres -d hydra
```

### 重置数据库

```powershell
# Windows
.\scripts\clear-hydra-db.ps1
```

```bash
# Linux/Mac
./scripts/clear-hydra-db.sh
```

## 配置文件位置

- Kratos: `kratos/kratos.local.yml`
- Hydra: `hydra/hydra.local.yml`
- Identity Schema: `kratos/identity.schema.json`

## OIDC Discovery

查看 OIDC 配置端点：

```bash
curl http://localhost:4444/.well-known/openid-configuration
```

## 安全注意事项

⚠️ **生产环境必须修改以下配置：**

1. 修改 `hydra.local.yml` 中的密钥：
   ```yaml
   secrets:
     system:
       - $(openssl rand -hex 32)
     cookie:
       - $(openssl rand -hex 32)
   oidc:
     subject_identifiers:
       pairwise:
         salt: $(openssl rand -hex 32)
   ```

2. 启用 HTTPS
3. 配置正确的 CORS 域名
4. 使用强密码保护 PostgreSQL
5. 定期轮换客户端密钥

## 更多资源

- [Ory Hydra 文档](https://www.ory.sh/hydra/docs/)
- [OAuth 2.0 RFC](https://www.rfc-editor.org/rfc/rfc6749)
- [OpenID Connect 规范](https://openid.net/specs/openid-connect-core-1_0.html)
- [HYDRA_INTEGRATION.md](./HYDRA_INTEGRATION.md) - 详细集成指南
