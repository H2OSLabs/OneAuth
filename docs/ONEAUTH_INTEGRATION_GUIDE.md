# OneAuth 集成指南

本文件描述 OneAuth 统一认证平台的对外接口规范。其他项目（Web/Mobile/后端服务）应依据本文件完成认证、授权、用户信息获取等对接工作。

---

## 1. 架构概览

OneAuth 基于 Ory Kratos（身份认证）+ Ory Hydra（OAuth2/OIDC）构建，对外统一暴露在一个域名下。

| 组件 | 职责 | 对外 URL |
|------|------|----------|
| OneAuth 主服务 | 路由代理、业务逻辑、Admin API | `https://one-auth.h2os.cloud` |
| Kratos（代理） | 登录/注册/会话管理 | `https://one-auth.h2os.cloud/self-service/*` |
| Hydra（代理） | OAuth2/OIDC 令牌签发 | `https://one-auth.h2os.cloud/oauth2/*` |

> **重要**：Kratos Admin API 和 Hydra Admin API 不对外暴露，所有外部请求通过 OneAuth 代理。

---

## 2. OAuth2 授权码流程（推荐）

适用于：Web 应用、SPA、移动端、第三方系统对接。

### 2.1 前置条件：注册 OAuth2 Client

通过 Admin 面板或 API 创建 Client：

```
POST https://one-auth.h2os.cloud/admin/api/clients/create
Cookie: ory_kratos_session=<admin_session>

{
  "client_name": "My App",
  "redirect_uris": ["https://myapp.com/callback"],
  "response_types": ["code"],
  "grant_types": ["authorization_code", "refresh_token"],
  "token_endpoint_auth_method": "client_secret_basic",
  "scope": "openid profile email phone offline_access"
}
```

返回包含 `client_id` 和 `client_secret`。

### 2.2 授权码流程（PKCE 强制）

**OneAuth 强制所有客户端使用 PKCE**，包括 confidential clients。

```
步骤 1 - 生成 PKCE
  code_verifier  = 随机字符串（43-128 字符）
  code_challenge = BASE64URL(SHA256(code_verifier))

步骤 2 - 跳转授权
  GET https://one-auth.h2os.cloud/oauth2/auth
    ?client_id=<client_id>
    &response_type=code
    &redirect_uri=https://myapp.com/callback
    &scope=openid profile email offline_access
    &state=<random_state>
    &code_challenge=<code_challenge>
    &code_challenge_method=S256

步骤 3 - 用户在 OneAuth 页面完成登录 + 授权同意

步骤 4 - 回调携带 code
  GET https://myapp.com/callback?code=<auth_code>&state=<state>

步骤 5 - 后端用 code 换 token
  POST https://one-auth.h2os.cloud/oauth2/token
  Content-Type: application/x-www-form-urlencoded
  Authorization: Basic base64(client_id:client_secret)

  grant_type=authorization_code
  &code=<auth_code>
  &redirect_uri=https://myapp.com/callback
  &code_verifier=<code_verifier>
```

**返回：**
```json
{
  "access_token": "ory_at_...",
  "token_type": "bearer",
  "expires_in": 3600,
  "refresh_token": "ory_rt_...",
  "id_token": "eyJhbGciOiJSUzI1NiIs...",
  "scope": "openid profile email offline_access"
}
```

### 2.3 令牌 TTL

| 令牌类型 | 有效期 |
|---------|--------|
| Access Token (JWT) | 1 小时 |
| Refresh Token | 30 天（720h） |
| ID Token | 1 小时 |
| Auth Code | 10 分钟 |

---

## 3. 令牌操作

### 3.1 刷新令牌

```
POST https://one-auth.h2os.cloud/api/oauth/refresh
Content-Type: application/json

{
  "grant_type": "refresh_token",
  "refresh_token": "ory_rt_...",
  "client_id": "<client_id>",
  "client_secret": "<client_secret>"
}
```

返回新的 access_token / refresh_token。

### 3.2 验证令牌（后端服务间调用）

业务后端需要验证前端传来的 Access Token：

```
POST https://one-auth.h2os.cloud/oauth/token/verify
Content-Type: application/json

{
  "token": "ory_at_...",
  "token_type_hint": "access_token"
}
```

**返回（有效）：**
```json
{
  "active": true,
  "sub": "kratos-identity-uuid",
  "client_id": "myapp",
  "scope": "openid profile email",
  "exp": 1711468800,
  "iat": 1711465200,
  "email": "user@example.com",
  "email_verified": true,
  "name": "张三",
  "username": "zhangsan",
  "phone": "+8613800138000",
  "phone_verified": true
}
```

**返回（无效/过期）：**
```json
{
  "active": false
}
```

> **推荐**: Access Token 是 JWT（RS256 签名），后端也可以直接用 JWKS 本地验证，减少网络请求。JWKS 地址：`https://one-auth.h2os.cloud/.well-known/jwks.json`

### 3.3 吊销令牌 / 登出

```
POST https://one-auth.h2os.cloud/api/oauth/logout
Content-Type: application/json

{
  "access_token": "ory_at_...",
  "refresh_token": "ory_rt_...",
  "client_id": "<client_id>"
}
```

---

## 4. 获取用户信息

### 4.1 OIDC UserInfo 端点

```
GET https://one-auth.h2os.cloud/userinfo
Authorization: Bearer <access_token>
```

需要 scope 包含 `openid`。

### 4.2 Native Session（移动端/CLI）

```
GET https://one-auth.h2os.cloud/oauth/native/session
Authorization: Bearer <access_token>
```

返回完整的 Kratos Identity 对象（含 traits、metadata 等）。

### 4.3 解析 ID Token

ID Token 是标准 JWT，包含以下 Claims：

| Claim | 说明 | 需要 Scope |
|-------|------|-----------|
| `sub` | 用户唯一 ID（Kratos Identity UUID） | `openid` |
| `email` | 邮箱 | `email` |
| `email_verified` | 邮箱是否已验证 | `email` |
| `name` | 显示名称（display_name） | `profile` |
| `username` | 用户名 | `profile` |
| `phone` | 手机号（E.164 格式） | `phone` |
| `phone_verified` | 手机号是否已验证 | `phone` |
| `wechat_openid` | 微信 OpenID | `profile` |
| `wechat_unionid` | 微信 UnionID | `profile` |

---

## 5. 用户身份结构（Identity Schema）

OneAuth 中的用户 traits 结构：

```json
{
  "email": "user@example.com",
  "phone": "+8613800138000",
  "username": "zhangsan",
  "display_name": "张三",
  "name": {
    "first": "三",
    "last": "张"
  },
  "avatar": "https://cdn.example.com/avatar.jpg",
  "wechat": {
    "sub": "wechat-unique-id"
  }
}
```

**验证规则：**
- email 和 phone 至少填一个（oneOf）
- username 可选，格式：`^[a-zA-Z0-9._-]+$`，3-30 字符
- phone 必须是 E.164 格式：`^\+[1-9]\d{1,14}$`
- email / phone / username 都可作为登录标识符

---

## 6. OIDC Discovery

标准 OIDC Discovery 端点：

```
GET https://one-auth.h2os.cloud/.well-known/openid-configuration
```

返回 issuer、endpoints、supported scopes/claims、JWKS URI 等。可用于自动配置 OIDC 客户端库。

**可用 Scopes：**

| Scope | 说明 |
|-------|------|
| `openid` | 必填，启用 OIDC，返回 id_token |
| `profile` | 用户基本信息（name、username 等） |
| `email` | 邮箱地址 |
| `phone` | 手机号 |
| `offline_access` | 获取 refresh_token |

---

## 7. 特殊集成场景

### 7.1 SPA / Web 前端（同域名下的子应用）

如果子应用部署在 `*.h2os.cloud` 下，可以直接复用 Kratos Session Cookie（`ory_kratos_session`，domain=`.h2os.cloud`），无需走 OAuth2 流程：

```
GET https://one-auth.h2os.cloud/sessions/whoami
Cookie: ory_kratos_session=<session_cookie>
```

返回当前已登录用户的完整 Session（含 Identity）。

若需要 OAuth2 Token（例如调用其他微服务），可用 Session 静默换 Token：

```
POST https://one-auth.h2os.cloud/api/oauth/web/exchange
Cookie: ory_kratos_session=<session_cookie>
Content-Type: application/json

{
  "client_id": "<client_id>",
  "scope": "openid profile email offline_access"
}
```

返回 access_token / refresh_token，无需用户交互。

### 7.2 CLI 工具 / 服务端脚本

不走浏览器的场景，用密码直接换 Token：

```
POST https://one-auth.h2os.cloud/oauth/native/cli
Content-Type: application/json

{
  "identifier": "user@example.com",
  "password": "user-password",
  "client_id": "<client_id>",
  "client_secret": "<client_secret>",
  "scope": "openid profile email"
}
```

返回 OAuth2 Token。

### 7.3 微信小程序

```
POST https://one-auth.h2os.cloud/oauth/native/wechat
Content-Type: application/json

{
  "code": "<wechat-login-code>",
  "client_id": "<client_id>",
  "client_secret": "<client_secret>",
  "scope": "openid profile"
}
```

### 7.4 跨域退出登录（Redirect 方式）

适用于需要同时清除 OneAuth Session + 本应用 Session 的场景：

```
GET https://one-auth.h2os.cloud/api/auth/logout
  ?post_logout_redirect_uri=https://myapp.com/logged-out
  &client_id=<client_id>
```

用户浏览器会被重定向完成 OneAuth 登出，然后跳回指定 URI。

---

## 8. 后端集成代码示例

### 8.1 Go 后端验证 Access Token

```go
import (
    "encoding/json"
    "fmt"
    "net/http"
    "strings"
    "context"
)

const tokenVerifyURL = "https://one-auth.h2os.cloud/oauth/token/verify"

type TokenInfo struct {
    Active   bool   `json:"active"`
    Sub      string `json:"sub"`
    ClientID string `json:"client_id"`
    Scope    string `json:"scope"`
    Email    string `json:"email"`
    Name     string `json:"name"`
    Phone    string `json:"phone"`
}

func VerifyAccessToken(token string) (*TokenInfo, error) {
    body := fmt.Sprintf(`{"token":"%s","token_type_hint":"access_token"}`, token)
    resp, err := http.Post(tokenVerifyURL, "application/json", strings.NewReader(body))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var info TokenInfo
    json.NewDecoder(resp.Body).Decode(&info)
    if !info.Active {
        return nil, fmt.Errorf("token inactive")
    }
    return &info, nil
}

// HTTP 中间件
func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        auth := r.Header.Get("Authorization")
        if !strings.HasPrefix(auth, "Bearer ") {
            http.Error(w, "Unauthorized", 401)
            return
        }
        token := strings.TrimPrefix(auth, "Bearer ")
        info, err := VerifyAccessToken(token)
        if err != nil {
            http.Error(w, "Unauthorized", 401)
            return
        }
        ctx := context.WithValue(r.Context(), "user", info)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

### 8.2 Go 后端 JWT 本地验证（推荐，无网络开销）

```go
import (
    "log"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/MicahParks/keyfunc/v2"
)

var jwks *keyfunc.JWKS

func InitJWKS() {
    var err error
    jwks, err = keyfunc.Get("https://one-auth.h2os.cloud/.well-known/jwks.json", keyfunc.Options{
        RefreshInterval: time.Hour,
    })
    if err != nil {
        log.Fatalf("Failed to get JWKS: %v", err)
    }
}

func VerifyJWT(tokenString string) (jwt.MapClaims, error) {
    token, err := jwt.Parse(tokenString, jwks.Keyfunc,
        jwt.WithIssuer("https://one-auth.h2os.cloud"),
        jwt.WithValidMethods([]string{"RS256"}),
    )
    if err != nil {
        return nil, err
    }
    claims := token.Claims.(jwt.MapClaims)
    return claims, nil
}
```

### 8.3 TypeScript/Node.js 后端

```typescript
import { createRemoteJWKSet, jwtVerify } from 'jose';

const JWKS = createRemoteJWKSet(
  new URL('https://one-auth.h2os.cloud/.well-known/jwks.json')
);

async function verifyToken(token: string) {
  const { payload } = await jwtVerify(token, JWKS, {
    issuer: 'https://one-auth.h2os.cloud',
    algorithms: ['RS256'],
  });
  return payload; // { sub, email, name, scope, ... }
}

// Express 中间件
function authMiddleware(req, res, next) {
  const auth = req.headers.authorization;
  if (!auth?.startsWith('Bearer ')) {
    return res.status(401).json({ error: 'Unauthorized' });
  }
  verifyToken(auth.slice(7))
    .then(user => { req.user = user; next(); })
    .catch(() => res.status(401).json({ error: 'Invalid token' }));
}
```

### 8.4 前端 React/Vue 集成

```typescript
async function generatePKCE() {
  const verifier = crypto.randomUUID() + crypto.randomUUID();
  const encoder = new TextEncoder();
  const data = encoder.encode(verifier);
  const hash = await crypto.subtle.digest('SHA-256', data);
  const challenge = btoa(String.fromCharCode(...new Uint8Array(hash)))
    .replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  return { verifier, challenge };
}

async function login(clientId: string, redirectUri: string, scope: string) {
  const { verifier, challenge } = await generatePKCE();
  const state = crypto.randomUUID();

  sessionStorage.setItem('pkce_verifier', verifier);
  sessionStorage.setItem('oauth_state', state);

  const params = new URLSearchParams({
    client_id: clientId,
    response_type: 'code',
    redirect_uri: redirectUri,
    scope,
    state,
    code_challenge: challenge,
    code_challenge_method: 'S256',
  });
  window.location.href = `https://one-auth.h2os.cloud/oauth2/auth?${params}`;
}

async function handleCallback(code: string, clientId: string, redirectUri: string) {
  const verifier = sessionStorage.getItem('pkce_verifier');
  // code + verifier 发给自己的后端换 token（不要在前端暴露 client_secret）
  const resp = await fetch('/api/auth/callback', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ code, code_verifier: verifier, client_id: clientId, redirect_uri: redirectUri }),
  });
  return resp.json();
}
```

---

## 9. 限流规则（对接方需知）

| 端点类别 | 限制 |
|---------|------|
| 登录 | 20 次/分钟/IP |
| 注册 | 5 次/分钟/IP |
| Token 验证 | 200 次/分钟/IP |
| 全局 | 600 次/分钟/IP |

触发限流返回 HTTP 429。

---

## 10. 常见问题

**Q: CORS 请求被拒绝？**
A: 联系 OneAuth 管理员将你的域名加入 Kratos 和 Hydra 的 CORS allowed_origins 列表。

**Q: 手机号格式要求？**
A: 必须 E.164 格式（如 `+8613800138000`），使用 libphonenumber 库处理。

**Q: Access Token 过期后怎么办？**
A: 用 Refresh Token 调用 `/api/oauth/refresh` 换新 token。Refresh Token 有效期 30 天。

**Q: 如何判断用户是管理员？**
A: Identity 的 `metadata_admin` 字段中包含 `roles` 数组和 `is_superadmin` 标志。普通 API 无法直接获取此信息，需通过 Admin API。

**Q: 测试环境地址？**
A: 替换域名为测试环境对应地址即可，接口路径完全一致。
