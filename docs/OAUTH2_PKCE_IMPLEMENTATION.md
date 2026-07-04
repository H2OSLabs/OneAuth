# OAuth2 PKCE 实现指南

**版本**: v1.0
**创建日期**: 2025-11-30
**状态**: ✅ 已实施并验证
**适用项目**: Synnovator Collection (Frontend + Backend)

---

## 目录

- [PKCE 概述](#pkce-概述)
- [为什么需要 PKCE](#为什么需要-pkce)
- [实现架构](#实现架构)
- [Frontend 实现](#frontend-实现)
- [Backend 实现](#backend-实现)
- [故障排查](#故障排查)

---

## PKCE 概述

### 什么是 PKCE？

**PKCE** (Proof Key for Code Exchange，发音为 "pixy") 是 OAuth2 的安全扩展，定义在 [RFC 7636](https://tools.ietf.org/html/rfc7636)。

### 核心概念

PKCE 在传统的 Authorization Code Flow 基础上增加了两个关键参数：

1. **code_verifier**: 随机生成的字符串（43-128 字符）
2. **code_challenge**: code_verifier 的 SHA-256 哈希值（Base64 URL 编码）

### 工作原理

```
┌─────────────┐                                  ┌─────────────┐
│   Frontend  │                                  │    Hydra    │
└─────────────┘                                  └─────────────┘
       │                                                │
       │ 1. 生成 code_verifier (随机字符串)              │
       │    code_challenge = SHA256(code_verifier)      │
       │                                                │
       │ 2. GET /oauth2/auth                           │
       │    ?code_challenge=...                        │
       │    &code_challenge_method=S256                │
       ├───────────────────────────────────────────────>│
       │                                                │
       │                                                │ Hydra 保存
       │                                                │ code_challenge
       │                                                │
       │ 3. 302 Redirect with code                     │
       │<───────────────────────────────────────────────┤
       │                                                │
       │    {code, state, code_verifier}               │
       ├──────────────>│                                │
       │                │                               │
       │                │ 5. POST /oauth2/token         │
       │                │    {code, code_verifier}      │
       │                ├───────────────────────────────>│
       │                │                               │
       │                │                               │ Hydra 验证:
       │                │                               │ SHA256(code_verifier)
       │                │                               │ == code_challenge
       │                │                               │
       │                │ 6. {access_token, ...}        │
       │                │<───────────────────────────────┤
       │                │                               │
       │ 7. {access_token, user, ...}                  │
       │<───────────────┤                               │
       │                                                │
```

---

## 为什么需要 PKCE？

### 安全威胁：授权码拦截攻击

在传统的 OAuth2 Authorization Code Flow 中，存在以下安全风险：

```
攻击场景：恶意应用拦截授权码

1. 合法应用发起 OAuth2 授权
2. 用户登录并授权
3. Hydra 重定向回 redirect_uri?code=ABC123
4. ❌ 恶意应用拦截授权码 ABC123
5. ❌ 恶意应用使用授权码交换 token
6. ❌ 攻击者获得用户的 access_token
```

### PKCE 如何防止攻击？

```
防护机制：

1. 合法应用生成 code_verifier（仅存储在浏览器本地）
2. 合法应用发送 code_challenge（code_verifier 的哈希）
3. Hydra 将 code_challenge 与授权码绑定
4. 即使恶意应用拦截授权码，也无法获得 code_verifier
5. ✅ 恶意应用无法通过 PKCE 验证
6. ✅ Token 交换失败，攻击被阻止
```

### PKCE 的优势

| 特性 | 传统 OAuth2 | OAuth2 + PKCE |
|------|------------|---------------|
| 需要 Client Secret | ✅ 是（不适合 SPA） | ❌ 否 |
| 防止授权码拦截 | ❌ 否 | ✅ 是 |
| 适合 Public Client | ❌ 否 | ✅ 是 |
| 移动应用安全性 | ⚠️ 低 | ✅ 高 |
| SPA 安全性 | ⚠️ 低 | ✅ 高 |

---

## 实现架构

### 技术栈

- **Frontend**: React + Vite
- **Backend**: Elixir + Phoenix
- **OAuth2 Server**: Ory Hydra
- **Identity Provider**: Ory Kratos + OneAuth

### 数据流

```
Frontend                Backend                 Hydra
   │                       │                      │
   │ 生成 PKCE 参数         │                      │
   │ ├─ code_verifier      │                      │
   │ ├─ code_challenge     │                      │
   │ └─ state              │                      │
   │                       │                      │
   │ 保存到 sessionStorage  │                      │
   │ ├─ oauth_code_verifier│                      │
   │ ├─ oauth_state        │                      │
   │ └─ oauth_return_url   │                      │
   │                       │                      │
   │ GET /oauth2/auth      │                      │
   │ + code_challenge ────────────────────────────>│
   │                       │                      │
   │ (用户登录)             │                      │
   │                       │                      │
   │<── 302 /callback?code=...&state=... ─────────┤
   │                       │                      │
   │ 验证 state             │                      │
   │ 读取 code_verifier     │                      │
   │                       │                      │
   │ {code, state, code_verifier}                 │
   ├──────────────────────>│                      │
   │                       │                      │
   │                       │ POST /oauth2/token   │
   │                       │ {code, code_verifier}│
   │                       ├─────────────────────>│
   │                       │                      │
   │                       │      验证 PKCE        │
   │                       │      ✅ 通过          │
   │                       │                      │
   │                       │<─ {access_token} ────┤
   │                       │                      │
   │                       │ GET /userinfo        │
   │                       ├─────────────────────>│
   │                       │<─ {sub, email, ...} ─┤
   │                       │                      │
   │<── {access_token, user} ─────────────────────┤
   │                       │                      │
   │ 保存到 localStorage    │                      │
   │ ├─ syntrust_access_token                     │
   │ ├─ syntrust_refresh_token                    │
   │ └─ syntrust_user      │                      │
   │                       │                      │
   │ 清理 sessionStorage   │                      │
   │ ├─ oauth_code_verifier│                      │
   │ └─ oauth_state        │                      │
   │                       │                      │
```

---

## Frontend 实现

### 1. 环境配置

**文件**: `frontend/.env.dev`

```bash
VITE_OAUTH_CLIENT_ID=synnovator-web
VITE_OAUTH_REDIRECT_URI=http://localhost:3000/callback
VITE_OAUTH_SCOPE=openid profile email offline
VITE_HYDRA_AUTHORIZE_URL=http://localhost:4444/oauth2/auth
```

### 2. PKCE 工具函数

**文件**: `frontend/src/services/oauth2Service.js`

```javascript
/**
 * 生成随机字符串 (code_verifier)
 */
function generateRandomString(length = 64) {
  const charset = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~'
  const randomValues = new Uint8Array(length)
  crypto.getRandomValues(randomValues)
  return Array.from(randomValues)
    .map(v => charset[v % charset.length])
    .join('')
}

/**
 * 生成 code_challenge (SHA-256 + Base64 URL)
 */
async function generateCodeChallenge(codeVerifier) {
  const encoder = new TextEncoder()
  const data = encoder.encode(codeVerifier)
  const digest = await crypto.subtle.digest('SHA-256', data)

  // Base64 URL 编码
  return btoa(String.fromCharCode(...new Uint8Array(digest)))
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=/g, '')
}
```

### 3. 发起 OAuth2 授权

```javascript
export async function initiateOAuth2Login(returnUrl = '/') {
  try {
    // 1. 生成 PKCE 参数
    const codeVerifier = generateRandomString(64)  // 随机字符串
    const codeChallenge = await generateCodeChallenge(codeVerifier)  // SHA-256
    const state = generateRandomString(32)

    // 2. 保存到 sessionStorage (临时存储)
    sessionStorage.setItem('oauth_code_verifier', codeVerifier)  // ⚠️ 关键！
    sessionStorage.setItem('oauth_state', state)
    sessionStorage.setItem('oauth_return_url', returnUrl)

    // 3. 构造授权 URL
    const params = new URLSearchParams({
      client_id: OAUTH_CONFIG.clientId,
      redirect_uri: OAUTH_CONFIG.redirectUri,
      response_type: 'code',
      scope: OAUTH_CONFIG.scope,
      state: state,
      code_challenge: codeChallenge,  // ✅ 发送哈希值
      code_challenge_method: 'S256',  // SHA-256
    })

    const authorizeUrl = `${OAUTH_CONFIG.authorizeUrl}?${params.toString()}`

    // 4. 跳转到授权页面
    window.location.href = authorizeUrl
  } catch (error) {
    console.error('❌ Failed to initiate OAuth2 login:', error)
    throw error
  }
}
```

### 4. 处理 OAuth2 回调

```javascript
export async function handleOAuth2Callback(code, state) {
  try {
    // 1. 验证 state (防止 CSRF 攻击)
    const savedState = sessionStorage.getItem('oauth_state')
    if (state !== savedState) {
      throw new Error('Invalid state parameter - possible CSRF attack')
    }

    // 2. 获取 code_verifier (PKCE)
    const codeVerifier = sessionStorage.getItem('oauth_code_verifier')
    if (!codeVerifier) {
      throw new Error('Missing code_verifier - PKCE flow requires code_verifier')
    }

    console.log('🔄 Calling backend OAuth callback API with PKCE...')

    // 3. 调用 Backend API，发送 code_verifier
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      credentials: 'include',
      body: JSON.stringify({
        code: code,
        state: state,
        code_verifier: codeVerifier  // ✅ 发送原始 code_verifier
      })
    })

    if (!backendResponse.ok) {
      const errorData = await backendResponse.json().catch(() => ({}))
      throw new Error(errorData.error?.message || 'Backend callback failed')
    }

    const backendData = await backendResponse.json()

    // 4. 保存 Tokens 到 localStorage
    if (backendData.access_token) {
      localStorage.setItem('syntrust_access_token', backendData.access_token)
    }
    if (backendData.refresh_token) {
      localStorage.setItem('syntrust_refresh_token', backendData.refresh_token)
    }

    // 5. 保存用户信息
    if (backendData.user) {
      localStorage.setItem('syntrust_user', JSON.stringify(backendData.user))
      localStorage.setItem('syntrust_auth_status', 'true')
    }

    // 6. 清理 sessionStorage 中的 PKCE 数据
    sessionStorage.removeItem('oauth_code_verifier')
    sessionStorage.removeItem('oauth_state')

    console.log('✅ OAuth2 authentication complete')

    return backendData
  } catch (error) {
    console.error('❌ OAuth2 callback failed:', error)
    throw error
  }
}
```

---

## Backend 实现

### 1. 环境配置

**文件**: `backend/.env`

```bash
OAUTH_CLIENT_ID=synnovator-web
OAUTH_CLIENT_SECRET=<client-secret>
OAUTH_CALLBACK_URI=http://localhost:3000/callback
HYDRA_PUBLIC_URL=http://localhost:4444
HYDRA_ADMIN_URL=http://localhost:4445
```

### 2. HydraClient - Token 交换

**文件**: `backend/lib/synnovator/services/hydra_client.ex`

```elixir
@doc """
使用授权码交换 access_token (支持 PKCE)

## 参数
- code: 授权码
- opts: 可选参数
  - code_verifier: PKCE code verifier (如果使用 PKCE 流程)

## 返回
- {:ok, token_response}: 包含 access_token、refresh_token、id_token 等
- {:error, reason}: 错误信息
"""
def exchange_code_for_token(code, opts \\ []) do
  url = "#{get_config(:hydra_public_url)}/oauth2/token"

  # 基础请求参数
  base_body = %{
    grant_type: "authorization_code",
    code: code,
    redirect_uri: get_config(:oauth_callback_uri),
    client_id: get_config(:oauth_client_id)
  }

  # 如果提供了 code_verifier，使用 PKCE 流程；否则使用 client_secret
  body = case Keyword.get(opts, :code_verifier) do
    nil ->
      # 使用 client_secret 认证（传统 confidential client）
      Logger.info("Using client_secret authentication")
      Map.put(base_body, :client_secret, get_config(:oauth_client_secret))

    code_verifier ->
      # 使用 PKCE 认证（public client 模式）
      Logger.info("Using PKCE authentication with code_verifier")
      Map.put(base_body, :code_verifier, code_verifier)
  end

  headers = [
    {"Content-Type", "application/x-www-form-urlencoded"},
    {"Accept", "application/json"}
  ]

  Logger.info("Token exchange request: has_secret=#{!!Map.get(body, :client_secret)}, has_verifier=#{!!Map.get(body, :code_verifier)}")

  case HTTPoison.post(url, URI.encode_query(body), headers, timeout: 10_000) do
    {:ok, %{status_code: 200, body: body}} ->
      token_response = Jason.decode!(body)
      Logger.info("✅ Token exchange successful")
      {:ok, token_response}

    {:ok, %{status_code: status, body: response_body}} ->
      Logger.error("❌ Token exchange failed with status #{status}: #{response_body}")
      {:error, "Token exchange failed: #{status} - #{response_body}"}

    {:error, reason} ->
      Logger.error("❌ HTTP request failed: #{inspect(reason)}")
      {:error, "HTTP request failed: #{inspect(reason)}"}
  end
end
```

### 3. AuthController - OAuth 回调处理

**文件**: `backend/lib/synnovator_web/controllers/api/v2/auth_controller.ex`

```elixir
@doc """
Handles OAuth2 callback from Hydra.


Body:
{
  "code": "authorization_code",
  "state": "state_parameter",
  "code_verifier": "pkce_code_verifier" (optional, for PKCE flow)
}

Returns:
{
  "access_token": "...",
  "refresh_token": "...",
  "expires_in": 3600,
  "token_type": "Bearer",
  "user": { ... }
}
"""
def oauth_callback(conn, %{"code" => code} = params) do
  Logger.info("=== OAuth callback API called ===")
  Logger.info("OAuth callback received", has_verifier: !!params["code_verifier"])

  # 准备 token exchange 选项
  exchange_opts = case params["code_verifier"] do
    nil ->
      Logger.info("Using client_secret authentication")
      []

    code_verifier ->
      Logger.info("Using PKCE authentication with code_verifier")
      [code_verifier: code_verifier]  # ✅ 传递 code_verifier 给 Hydra
  end

  with {:ok, token_response} <- HydraClient.exchange_code_for_token(code, exchange_opts),
       {:ok, userinfo} <- HydraClient.get_userinfo(token_response["access_token"]),
       {:ok, user} <- UserMapper.load_or_create_from_subject(userinfo["sub"], userinfo) do

    Logger.info("✅ OAuth login successful", user_id: user.id)

    response = %{
      access_token: token_response["access_token"],
      refresh_token: token_response["refresh_token"],
      expires_in: token_response["expires_in"],
      token_type: "Bearer",
      user: format_user_response(user)
    }

    json(conn, response)
  else
    {:error, reason} ->
      Logger.error("❌ OAuth callback failed", reason: reason)
      ErrorHandler.build_error_response(conn, 5000, "OAuth authentication failed")
  end
end
```

---

## 故障排查

### 常见问题 1: `invalid_grant` - Client ID 不匹配

**错误信息**:
```
{"error":"invalid_grant","error_description":"The OAuth 2.0 Client ID from this request does not match the one from the authorize request."}
```

**原因**:
- Frontend 使用的 `client_id` 与 Backend 配置的不一致
- Frontend 环境变量未正确加载

**解决方案**:
1. 检查 Frontend `.env.dev` 文件是否存在且包含正确配置
2. 确认 `VITE_OAUTH_CLIENT_ID=synnovator-web`
3. 确认 Backend `.env` 中 `OAUTH_CLIENT_ID=synnovator-web`
4. 重启 Frontend 开发服务器

### 常见问题 2: `invalid_grant` - PKCE 验证失败

**错误信息**:
```
{"error":"invalid_grant","error_description":"The PKCE code verifier must be at least 43 characters."}
```

**原因**:
- Frontend 没有发送 `code_verifier` 给 Backend
- `code_verifier` 长度不足

**解决方案**:
1. 检查 Frontend `oauth2Service.js` 是否读取了 `code_verifier`
2. 确认 `generateRandomString(64)` 生成了足够长度的字符串
3. 确认 Backend 收到了 `code_verifier` 参数

### 常见问题 3: Missing `code_verifier`

**错误信息**:
```
Missing code_verifier - PKCE flow requires code_verifier
```

**原因**:
- `sessionStorage` 中没有 `oauth_code_verifier`
- 可能是 React Strict Mode 导致 `sessionStorage` 被清空

**解决方案**:
1. 检查 `initiateOAuth2Login` 是否正确保存了 `code_verifier`
2. 在回调页面检查 `sessionStorage.getItem('oauth_code_verifier')` 是否存在
3. 确认没有其他代码意外清空了 `sessionStorage`

### 常见问题 4: State 不匹配

**错误信息**:
```
Invalid state parameter - possible CSRF attack
```

**原因**:
- `state` 参数被篡改
- `sessionStorage` 在回调前被清空

**解决方案**:
1. 检查 Frontend 是否正确保存了 `oauth_state`
2. 确认回调 URL 中的 `state` 参数完整
3. 检查浏览器隐私设置是否阻止了 `sessionStorage`

---

## 测试验证

### 测试步骤

1. **启动服务**:
   ```bash
   # Backend
   cd backend && mix phx.server

   # Frontend
   cd frontend && npm run dev
   ```

2. **测试登录**:
   - 访问 `http://localhost:3000`
   - 点击登录按钮
   - 应该重定向到 OneAuth 登录页
   - 输入账号密码登录
   - 应该成功返回首页

3. **检查浏览器控制台**:
   - 应该看到 `🚀 Initiating OAuth2 login` 日志
   - 应该看到 `🔄 Calling backend OAuth callback API with PKCE...` 日志
   - 应该看到 `✅ OAuth2 authentication complete` 日志

4. **检查 Backend 日志**:
   ```
   [info] OAuth callback received: has_verifier=true
   [info] Using PKCE authentication with code_verifier
   [info] Token exchange request: has_secret=false, has_verifier=true
   [info] ✅ Token exchange successful
   [info] ✅ OAuth login successful, user_id=...
   ```

5. **检查 localStorage**:
   - `syntrust_access_token` 应该包含 access token
   - `syntrust_refresh_token` 应该包含 refresh token
   - `syntrust_user` 应该包含用户信息

### 成功标志

✅ Frontend 生成 64 字符的 `code_verifier`
✅ Frontend 发送 SHA-256 `code_challenge` 给 Hydra
✅ Hydra 返回授权码
✅ Frontend 将 `code_verifier` 发送给 Backend
✅ Backend 使用 `code_verifier` 交换 token
✅ Hydra 验证 PKCE 成功
✅ 用户成功登录并获得 access token

---

## 总结

### PKCE 流程关键点

1. **Frontend 职责**:
   - ✅ 生成随机 `code_verifier` (43-128 字符)
   - ✅ 计算 `code_challenge = SHA256(code_verifier)`
   - ✅ 发送 `code_challenge` 给 Hydra
   - ✅ 保存 `code_verifier` 到 sessionStorage
   - ✅ 将 `code_verifier` 发送给 Backend

2. **Backend 职责**:
   - ✅ 接收 `code` 和 `code_verifier`
   - ✅ 将 `code_verifier` 发送给 Hydra
   - ✅ 支持 PKCE 和传统 `client_secret` 两种模式

3. **Hydra 职责**:
   - ✅ 保存授权请求中的 `code_challenge`
   - ✅ Token 交换时验证 `SHA256(code_verifier) == code_challenge`
   - ✅ 验证通过后返回 access token

### 安全优势

- ✅ 防止授权码拦截攻击
- ✅ 无需在 Frontend 存储 `client_secret`
- ✅ 适合 SPA、移动应用等 Public Client
- ✅ 符合 OAuth2 最佳实践（RFC 7636）

### 兼容性

- ✅ 向后兼容传统 `client_secret` 模式
- ✅ Backend 自动检测使用哪种认证方式
- ✅ 同一 Hydra Client 可同时支持两种模式
