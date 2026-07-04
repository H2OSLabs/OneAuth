# OneAuth 对接开发规约

> 将本文件复制到你的项目 `.claude/skills/oneauth-integration.md`

## 规则

所有对接 OneAuth 的认证/授权代码必须遵循以下规范。

- **OneAuth 地址**：`https://one-auth.h2os.cloud`（生产），其他环境替换域名即可
- **Issuer**：`https://one-auth.h2os.cloud`
- **OIDC Discovery**：`/.well-known/openid-configuration`
- **JWKS**：`/.well-known/jwks.json`
- **签名算法**：RS256

---

## 1. OAuth2 授权码流程必须使用 PKCE

OneAuth 强制所有客户端（含 confidential）使用 PKCE。不带 `code_challenge` 的授权请求会被拒绝。

```typescript
// ✅ 正确：生成 PKCE 后发起授权
const verifier = crypto.randomUUID() + crypto.randomUUID();
const challenge = base64url(sha256(verifier));

redirect(`https://one-auth.h2os.cloud/oauth2/auth?${new URLSearchParams({
  client_id: CLIENT_ID,
  response_type: 'code',
  redirect_uri: REDIRECT_URI,
  scope: 'openid profile email offline_access',
  state: crypto.randomUUID(),
  code_challenge: challenge,
  code_challenge_method: 'S256',
})}`);

// 换 token 时带上 code_verifier
POST /oauth2/token  { grant_type: 'authorization_code', code, redirect_uri, code_verifier: verifier }
```

```typescript
// ❌ 禁止：不带 PKCE 的授权请求
redirect(`/oauth2/auth?client_id=${id}&response_type=code&redirect_uri=${uri}&scope=openid`);

// ❌ 禁止：使用 plain code_challenge_method
code_challenge_method: 'plain'
```

---

## 2. Token 验证必须验签

后端验证 Access Token 有两种方式，选其一即可。禁止仅检查 token 是否非空就放行。

### 方式 A：JWT 本地验签（推荐）

```go
// ✅ Go：用 JWKS 本地验证
jwks, _ := keyfunc.Get("https://one-auth.h2os.cloud/.well-known/jwks.json", keyfunc.Options{
    RefreshInterval: time.Hour,
})
token, err := jwt.Parse(tokenStr, jwks.Keyfunc,
    jwt.WithIssuer("https://one-auth.h2os.cloud"),
    jwt.WithValidMethods([]string{"RS256"}),
)
```

```typescript
// ✅ Node.js：用 jose 库
import { createRemoteJWKSet, jwtVerify } from 'jose';
const JWKS = createRemoteJWKSet(new URL('https://one-auth.h2os.cloud/.well-known/jwks.json'));
const { payload } = await jwtVerify(token, JWKS, {
  issuer: 'https://one-auth.h2os.cloud',
  algorithms: ['RS256'],
});
```

### 方式 B：远程 Introspection

```
POST https://one-auth.h2os.cloud/oauth/token/verify
Content-Type: application/json
{"token": "ory_at_...", "token_type_hint": "access_token"}
-> {"active": true, "sub": "uuid", "email": "...", ...}
```

```go
// ❌ 禁止：仅检查 token 非空
if r.Header.Get("Authorization") != "" {
    next.ServeHTTP(w, r)
}

// ❌ 禁止：手动 base64 解码 JWT 不验签
parts := strings.Split(token, ".")
payload, _ := base64.Decode(parts[1])
```

---

## 3. client_secret 不得出现在前端

```typescript
// ✅ 前端只发 code + code_verifier 给自己的后端
await fetch('/api/auth/callback', {
  method: 'POST',
  body: JSON.stringify({ code, code_verifier: verifier }),
});
// 后端持有 client_secret，负责调用 /oauth2/token
```

```typescript
// ❌ 禁止：前端代码中硬编码或使用 client_secret
const resp = await fetch('https://one-auth.h2os.cloud/oauth2/token', {
  body: `client_secret=${SECRET}&...`,
});
```

---

## 4. 手机号必须 E.164 格式

与 OneAuth 交互的手机号必须是 E.164 格式（如 `+8613800138000`）。使用 libphonenumber 系列库处理。

```typescript
// ✅ 用 libphonenumber-js
import { parsePhoneNumberFromString } from 'libphonenumber-js';
const phone = parsePhoneNumberFromString(input, 'CN')?.format('E.164');
```

```typescript
// ❌ 禁止：手动拼接区号
const phone = '+86' + input;

// ❌ 禁止：手写正则验证
/^\+?[1-9]\d{10,14}$/.test(phone);
```

---

## 5. Scope 按需申请

| Scope | 返回内容 | 何时用 |
|-------|---------|--------|
| `openid` | id_token + sub | 必填 |
| `profile` | name, username | 需要显示用户名时 |
| `email` | email, email_verified | 需要邮箱时 |
| `phone` | phone, phone_verified | 需要手机号时 |
| `offline_access` | refresh_token | 需要长期离线访问时 |

```typescript
// ✅ 按需声明
scope: 'openid profile email offline_access'

// ❌ 禁止：申请不需要的 scope（如不用手机号却申请 phone）
```

---

## 6. Token TTL 与刷新

| Token | TTL | 说明 |
|-------|-----|------|
| Access Token | 1h | JWT，可本地验签 |
| Refresh Token | 30d | 用于续期 |
| ID Token | 1h | 用户身份信息 |

```typescript
// ✅ Access Token 过期时用 Refresh Token 续期
POST /api/oauth/refresh
{ "grant_type": "refresh_token", "refresh_token": "ory_rt_...", "client_id": "..." }
```

```typescript
// ❌ 禁止：Access Token 过期后重新弹登录页（应该先尝试 refresh）
// ❌ 禁止：将 Refresh Token 存在 localStorage（应使用 HttpOnly Cookie 或 Keychain）
```

---

## 7. 用户身份结构

通过 Token Claims 或 `/userinfo` 获取到的用户信息结构：

```json
{
  "sub": "kratos-identity-uuid",
  "email": "user@example.com",
  "email_verified": true,
  "name": "张三",
  "username": "zhangsan",
  "phone": "+8613800138000",
  "phone_verified": true
}
```

- `sub` 是用户唯一标识（UUID），用于关联业务数据
- email/phone 至少一个存在
- `name` 对应 OneAuth 中的 `display_name`

---

## 8. 特殊场景端点速查

| 场景 | 端点 | 说明 |
|------|------|------|
| 标准 OAuth2 授权 | `GET /oauth2/auth` | 浏览器跳转 |
| 换取 Token | `POST /oauth2/token` | 后端调用 |
| 刷新 Token | `POST /api/oauth/refresh` | 后端调用 |
| 验证 Token | `POST /oauth/token/verify` | 后端调用 |
| OIDC UserInfo | `GET /userinfo` | Bearer Token |
| 同域 Session 换 Token | `POST /api/oauth/web/exchange` | 仅 *.h2os.cloud |
| CLI/脚本登录 | `POST /oauth/native/cli` | 密码换 Token |
| 微信小程序登录 | `POST /oauth/native/wechat` | wx.login code 换 Token |
| 完整用户信息 | `GET /oauth/native/session` | Bearer Token |
| 浏览器登出 | `GET /api/auth/logout` | 重定向方式 |
| API 登出 | `POST /api/oauth/logout` | 吊销 Token |

---

## 9. 限流（对接方需知）

| 端点 | 限制 |
|------|------|
| 登录 | 20/min/IP |
| 注册 | 5/min/IP |
| Token 验证 | 200/min/IP |
| 全局 | 600/min/IP |

触发返回 HTTP 429，客户端应实现退避重试。
