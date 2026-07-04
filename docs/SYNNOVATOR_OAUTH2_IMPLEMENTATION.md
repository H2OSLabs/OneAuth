# Synnovator Web OAuth2 完整实现指南

**版本**: v2.1
**最后更新**: 2025-11-30
**状态**: ✅ 已实施并验证（含 PKCE 支持）
**适用项目**:
- Frontend: `synnovator-collection/frontend`
- Backend: `synnovator-collection/backend` (feat/one-auth 分支)

---

## 目录

- [架构概述](#架构概述)
- [完整流程](#完整流程)
- [Frontend 实现](#frontend-实现)
- [Backend 实现](#backend-实现)
- [Hydra Client 配置](#hydra-client-配置)
- [测试验证](#测试验证)
- [故障排查](#故障排查)

---

## 架构概述

### 设计原则

**核心理念**: Backend 作为 OAuth2 的中心枢纽，Frontend 通过 Backend API 完成整个 OAuth2 流程。

```
┌─────────────────────────────────────────────────────────────────┐
│                     OAuth2 Authorization Flow                    │
└─────────────────────────────────────────────────────────────────┘

Frontend (3000)  ←→  Backend (4000)  ←→  Hydra (4444/4445)
                           ↓
                   OneAuth Web (8081)  ←→  Kratos (4433)
```

### 关键特性

1. ✅ **Authorization Code + PKCE**: 符合 OAuth2 最佳实践
2. ✅ **Backend Token 验证**: 支持 Hydra Token Introspection
3. ✅ **自动 Fallback**: OAuth2 失败自动降级到 Session Token
4. ✅ **用户自动映射**: 根据 subject 自动创建/关联用户
5. ✅ **统一认证体验**: Web 端与小程序使用相同的 OAuth2 架构

---

## 完整流程

### 时序图

```mermaid
sequenceDiagram
    participant User as 用户浏览器
    participant Frontend as Frontend<br/>(localhost:3000)
    participant Backend as Backend<br/>(localhost:4000)
    participant Hydra as Hydra<br/>(localhost:4444)
    participant OneAuth as OneAuth Web<br/>(localhost:8081)
    participant Kratos as Kratos<br/>(localhost:4433)

    Note over User,Kratos: 1️⃣ 初始化登录流程
    User->>Frontend: 访问首页
    Frontend->>Frontend: 检查 localStorage token
    Frontend-->>User: 重定向到登录页

    User->>Frontend: 点击登录
    Frontend->>Frontend: 生成 PKCE<br/>(code_verifier, code_challenge, state)
    Frontend->>Hydra: GET /oauth2/auth?<br/>client_id=synnovator-web&<br/>redirect_uri=http://localhost:3000/callback&<br/>code_challenge=...&state=...

    Note over User,Kratos: 2️⃣ OneAuth 登录处理
    Hydra->>OneAuth: 重定向 /login?login_challenge=...
    OneAuth->>Kratos: 检查 Session

    alt 已有 Kratos Session
        OneAuth->>Hydra: POST /admin/oauth2/auth/requests/login/accept
        Hydra->>OneAuth: 返回 redirect_to (跳过登录)
    else 无 Session
        User->>OneAuth: 输入账号密码
        OneAuth->>Kratos: POST /self-service/login?flow_id=...
        Kratos-->>OneAuth: 登录成功，设置 Session Cookie
        OneAuth->>Hydra: POST /admin/oauth2/auth/requests/login/accept
        Hydra-->>OneAuth: 返回 redirect_to
    end

    Note over User,Kratos: 3️⃣ Consent 处理
    OneAuth->>Hydra: 跟随 redirect_to
    Hydra->>OneAuth: 重定向 /consent?consent_challenge=...
    OneAuth->>Hydra: GET /admin/oauth2/auth/requests/consent?challenge=...
    Hydra-->>OneAuth: consent request 详情

    OneAuth->>Kratos: GET /admin/identities/{subject}
    Kratos-->>OneAuth: 用户 Identity (email, phone, name, etc.)

    OneAuth->>Hydra: PUT /admin/oauth2/auth/requests/consent/accept<br/>Body: {<br/>  session: {<br/>    id_token: {sub, email, name, phone, ...}<br/>  }<br/>}
    Hydra-->>OneAuth: 返回 redirect_to (带 code)

    Note over User,Kratos: 4️⃣ Frontend 接收 Authorization Code
    Hydra->>Frontend: 重定向 /callback?code=...&state=...
    Frontend->>Frontend: 验证 state (防 CSRF)

    Note over User,Kratos: 5️⃣ Backend Token 交换 (PKCE)

    Backend->>Hydra: POST /oauth2/token<br/>Body: {<br/>  grant_type: authorization_code,<br/>  code: ...,<br/>  client_id: synnovator-web,<br/>  code_verifier: ...,<br/>  redirect_uri: http://localhost:3000/callback<br/>}
    Note over Backend,Hydra: Hydra 验证 code_verifier<br/>匹配之前的 code_challenge
    Hydra-->>Backend: {access_token, refresh_token, id_token}

    Backend->>Hydra: GET /userinfo<br/>Authorization: Bearer {access_token}
    Hydra-->>Backend: {sub, email, name, phone, ...}

    Backend->>Backend: UserMapper.load_or_create_from_subject(sub)<br/>- 根据 sub 查找用户<br/>- 如不存在，从 Kratos 获取详情并创建

    Backend-->>Frontend: 200 OK<br/>{<br/>  access_token,<br/>  refresh_token,<br/>  expires_in,<br/>  user: {id, email, name, ...}<br/>}

    Note over User,Kratos: 6️⃣ Frontend 保存认证信息
    Frontend->>Frontend: localStorage.setItem('syntrust_access_token', ...)
    Frontend->>Frontend: localStorage.setItem('syntrust_refresh_token', ...)
    Frontend->>Frontend: localStorage.setItem('syntrust_user', ...)
    Frontend-->>User: 重定向到首页

    Note over User,Kratos: 7️⃣ 后续 API 请求
    User->>Frontend: 浏览功能
    Frontend->>Backend: GET /api/v2/users/:id<br/>Authorization: Bearer {access_token}

    Backend->>Hydra: POST /admin/oauth2/introspect<br/>Body: {token: access_token}
    Hydra-->>Backend: {<br/>  active: true,<br/>  sub: "...",<br/>  client_id: "synnovator-web",<br/>  scope: "openid profile email"<br/>}

    Backend->>Backend: UserMapper.load_or_create_from_subject(sub)
    Backend->>Backend: 执行业务逻辑
    Backend-->>Frontend: 200 OK {data}
```

---

## Frontend 实现

### 1. 环境配置

**⚠️ 重要提示**: Frontend 使用 `vite --mode dev` 启动，会加载 `.env.dev` 文件，请确保该文件包含完整配置！

**文件 1**: `frontend/.env.dev` （**开发环境实际使用**）

```bash
# Synnovator 业务 API
VITE_API_BASE_URL=http://localhost:4000/api/v2
VITE_USE_MOCK_DATA=false

# OAuth2 配置 (Web 端全面使用 Authorization Code + PKCE)
VITE_OAUTH_CLIENT_ID=synnovator-web
VITE_OAUTH_REDIRECT_URI=http://localhost:3000/callback
VITE_OAUTH_SCOPE=openid profile email offline

# Hydra OAuth2 Endpoints
VITE_HYDRA_AUTHORIZE_URL=http://localhost:4444/oauth2/auth
VITE_HYDRA_TOKEN_URL=http://localhost:4444/oauth2/token
VITE_HYDRA_REVOKE_URL=http://localhost:4444/oauth2/revoke

# OneAuth Backend API (用于获取用户信息)
VITE_ONEAUTH_API_URL=http://localhost:8080
```

**文件 2**: `frontend/.env.development` （参考配置，内容与 `.env.dev` 相同）

### 2. OAuth2 Service 实现

**文件**: `frontend/src/services/oauth2Service.js`

**关键修改**: 使用 PKCE 流程，将 `code_verifier` 发送给 Backend

```javascript
/**
 * 2. 处理 OAuth2 回调（PKCE 流程）
 *
 * 新流程: Frontend → Backend API → Hydra (PKCE 验证)
 * Backend 使用 code_verifier 完成 token exchange
 */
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

    // 3. 调用 Backend API 进行 OAuth2 callback 处理
    // Backend 会用 code 和 code_verifier 换取 token
    console.log('🔄 Calling backend OAuth callback API with PKCE...')

      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      credentials: 'include',
      body: JSON.stringify({
        code: code,
        state: state,
        code_verifier: codeVerifier  // ✅ PKCE: 发送 code_verifier
      })
    })

    if (!backendResponse.ok) {
      const errorData = await backendResponse.json().catch(() => ({}))
      throw new Error(errorData.error?.message || 'Backend callback failed')
    }

    const backendData = await backendResponse.json()

    // 3. 保存 Backend 返回的 Tokens 到 localStorage
    if (backendData.access_token) {
      localStorage.setItem('syntrust_access_token', backendData.access_token)
    }
    if (backendData.refresh_token) {
      localStorage.setItem('syntrust_refresh_token', backendData.refresh_token)
    }

    // 4. 保存用户信息
    if (backendData.user) {
      localStorage.setItem('syntrust_user', JSON.stringify(backendData.user))
      localStorage.setItem('syntrust_auth_status', 'true')
    }

    // 5. 清理 sessionStorage
    sessionStorage.removeItem('oauth_code_verifier')
    sessionStorage.removeItem('oauth_state')

    return backendData
  } catch (error) {
    console.error('❌ OAuth2 callback failed:', error)
    throw error
  }
}
```

### 3. 路由配置

**文件**: `frontend/src/App.js`

```javascript
import OAuth2Callback from "./pages/OAuth2Callback"

<Routes>
  <Route path="/login" element={<LoginPage />} />
  <Route path="/callback" element={<OAuth2Callback />} />
  {/* ... 其他路由 */}
</Routes>
```

---

## Backend 实现

### 1. 环境配置

**文件**: `backend/.env`

```bash
# ==================== OAuth2 Configuration (Hydra/Kratos) ====================
# Ory Hydra Public URL (for OAuth2 authorization and token endpoints)
HYDRA_PUBLIC_URL=http://localhost:4444
# Ory Hydra Admin URL (for token introspection)
HYDRA_ADMIN_URL=http://localhost:4445

# OAuth2 Client Configuration
OAUTH_CLIENT_ID=synnovator-web
OAUTH_CLIENT_SECRET=<client-secret>
OAUTH_CALLBACK_URI=http://localhost:3000/callback

# Kratos Admin URL (for fetching user identities)
KRATOS_ADMIN_URL=http://localhost:4434
```

### 2. HydraClient 服务

**文件**: `backend/lib/synnovator/services/hydra_client.ex`

**✅ 新增**: 支持 PKCE 流程的 Token 交换

```elixir
defmodule Synnovator.Services.HydraClient do
  @moduledoc """
  Ory Hydra OAuth2 客户端

  支持:
  - Authorization Code Flow (支持 PKCE)
  - Token Introspection (核心功能)
  - Token Refresh
  - UserInfo 获取
  """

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
        Map.put(base_body, :client_secret, get_config(:oauth_client_secret))
      code_verifier ->
        # 使用 PKCE 认证（public client 模式）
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
        {:ok, token_response}

      {:ok, %{status_code: status, body: response_body}} ->
        Logger.error("Token exchange failed with status #{status}: #{response_body}")
        {:error, "Token exchange failed: #{status} - #{response_body}"}

      {:error, reason} ->
        {:error, "HTTP request failed: #{inspect(reason)}"}
    end
  end

  @doc """
  验证 access_token (Introspection)

  ## 参数
  - token: access_token 或 refresh_token

  ## 返回
  - {:ok, introspection}: 包含 active、sub、scope、exp 等
  - {:error, reason}
  """
  def introspect_token(token) do
    url = "#{get_config(:hydra_admin_url)}/admin/oauth2/introspect"

    body = %{token: token}
    headers = [{"Content-Type", "application/x-www-form-urlencoded"}]

    case HTTPoison.post(url, URI.encode_query(body), headers, timeout: 5_000) do
      {:ok, %{status_code: 200, body: body}} ->
        result = Jason.decode!(body)

        if result["active"] do
          {:ok, result}
        else
          {:error, :token_inactive}
        end

      {:ok, %{status_code: status, body: body}} ->
        {:error, "Introspection failed: #{status}"}

      {:error, reason} ->
        {:error, "HTTP request failed: #{inspect(reason)}"}
    end
  end

  # ... 其他方法 (refresh_token, get_userinfo, revoke_token, introspect_token)
end
```

### 3. AuthController OAuth 回调处理

**文件**: `backend/lib/synnovator_web/controllers/api/v2/auth_controller.ex`

**✅ 新增**: 支持接收和处理 PKCE `code_verifier`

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
      [code_verifier: code_verifier]
  end

  with {:ok, token_response} <- HydraClient.exchange_code_for_token(code, exchange_opts),
       {:ok, userinfo} <- HydraClient.get_userinfo(token_response["access_token"]),
       {:ok, user} <- UserMapper.load_or_create_from_subject(userinfo["sub"], userinfo) do

    Logger.info("OAuth login successful", user_id: user.id)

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
      Logger.error("OAuth callback failed", reason: reason)
      ErrorHandler.build_error_response(conn, 5000, "OAuth authentication failed")
  end
end
```

**关键特性**:
- ✅ 自动检测是否使用 PKCE（通过检查 `code_verifier` 参数）
- ✅ 向后兼容传统 `client_secret` 流程
- ✅ 详细的日志记录认证方式

### 4. UserMapper 服务

**文件**: `backend/lib/synnovator/services/user_mapper.ex`

```elixir
defmodule Synnovator.Services.UserMapper do
  @moduledoc """
  OAuth 用户映射
  从 Kratos Identity 映射到 Synnovator User

  ## 工作流程
  1. 通过 external_ids.kratos 查找用户
  2. 如果不存在，从 Kratos Admin API 获取 Identity 详情
  3. 通过 phone/email 去重（Synnovator 业务逻辑）
  4. 创建或更新用户映射
  """

  @doc """
  从 Kratos Identity ID (subject) 加载或创建用户

  ## 参数
  - subject: Kratos Identity UUID (OAuth2 token 的 sub 字段)
  - metadata: introspection 返回的额外信息

  ## 返回
  - {:ok, user}: 用户实体
  - {:error, reason}: 错误信息
  """
  def load_or_create_from_subject(subject, metadata \\ %{}) do
    case parse_subject(subject) do
      {:kratos, kratos_identity_id} ->
        load_or_create_from_kratos_id(kratos_identity_id)

      {:external, provider_key, external_id} ->
        maybe_load_from_external(provider_key, external_id, metadata)

      {:unknown, _} ->
        {:error, :user_not_found}
    end
  end

  # ... 私有方法实现
end
```

### 4. Authenticate Plug (核心认证中间件)

**文件**: `backend/lib/synnovator_web/plugs/authenticate.ex`

```elixir
defmodule SynnovatorWeb.Plugs.Authenticate do
  @moduledoc """
  Authentication plug for API endpoints.

  支持多种认证方式:
  1. OAuth2 Bearer Token (Hydra) - 优先
  2. Session Token (legacy) - Fallback
  3. API Key (system access)
  4. Mock User (development)
  """

  # OAuth2 Bearer Token Authentication
  defp authenticate_with_oauth2(conn, token) do
    # 1. Introspect token with Hydra
    case HydraClient.introspect_token(token) do
      {:ok, introspection} ->
        # 2. Load or create user from OAuth metadata
        case UserMapper.load_or_create_from_subject(introspection["sub"], introspection) do
          {:ok, user} ->
            conn =
              conn
              |> assign(:current_user, user)
              |> assign(:auth_method, :oauth2_bearer)
              |> assign(:introspection, introspection)

            {:ok, conn}

          {:error, reason} ->
            {:error, :user_not_found}
        end

      {:error, :token_inactive} ->
        {:error, :token_expired}

      {:error, reason} ->
        {:error, :invalid_token}
    end
  end

  # Try OAuth2 first, fall back to session token if it fails
  defp authenticate_with_oauth2_or_session(conn, token) do
    case authenticate_with_oauth2(conn, token) do
      {:ok, conn} ->
        conn

      {:error, reason} ->
        # Fallback to session token
        authenticate_with_session_token(conn, token)
    end
  end
end
```

### 5. AuthController OAuth2 Endpoints

**文件**: `backend/lib/synnovator_web/controllers/api/v2/auth_controller.ex`

```elixir
defmodule SynnovatorWeb.Api.V2.AuthController do
  @doc """
  Handles OAuth2 callback from Hydra.


  Body: {code, state}
  Returns: {access_token, refresh_token, expires_in, user}
  """
  def oauth_callback(conn, %{"code" => code} = _params) do
    with {:ok, token_response} <- HydraClient.exchange_code_for_token(code),
         {:ok, userinfo} <- HydraClient.get_userinfo(token_response["access_token"]),
         {:ok, user} <- UserMapper.load_or_create_from_subject(userinfo["sub"], userinfo) do

      json(conn, %{
        access_token: token_response["access_token"],
        refresh_token: token_response["refresh_token"],
        expires_in: token_response["expires_in"],
        token_type: "Bearer",
        user: format_user_response(user)
      })
    else
      {:error, reason} ->
        ErrorHandler.build_error_response(conn, 5000, "OAuth authentication failed")
    end
  end
end
```

### 6. Router 配置

**文件**: `backend/lib/synnovator_web/router.ex`

```elixir
# V2 Authentication endpoints (public)
scope "/api/v2/auth", SynnovatorWeb.Api.V2 do
  pipe_through :api

  # OAuth2 (Hydra) endpoints
  get "/oauth/login", AuthController, :oauth_login
  post "/oauth/callback", AuthController, :oauth_callback
  post "/oauth/refresh", AuthController, :oauth_refresh
end

# V2 Authentication endpoints (protected)
scope "/api/v2/auth", SynnovatorWeb.Api.V2 do
  pipe_through :api_auth

  post "/logout", AuthController, :logout
  get "/me", AuthController, :current_user
end
```

---

## Hydra Client 配置

### 创建/更新 Client

```bash
cd /d/Work/h2os.cloud/one-auth

# 更新 synnovator-web client
./bin/hydra.exe update oauth2-client synnovator-web \
  --endpoint http://localhost:4445 \
  --name "Synnovator Web Application" \
  --grant-type authorization_code \
  --grant-type refresh_token \
  --response-type code \
  --scope "openid" \
  --scope "profile" \
  --scope "email" \
  --scope "phone" \
  --scope "offline" \
  --redirect-uri "http://localhost:3000/callback" \
  --redirect-uri "http://localhost:3000/auth/callback" \
  --token-endpoint-auth-method client_secret_post \
  --format json
```

### Client 配置详情

```json
{
  "client_id": "synnovator-web",
  "client_name": "Synnovator Web Application",
  "client_secret": "a7k6PXFrO3qEBzlS_uxd5tWqpt",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": [
    "http://localhost:3000/callback",
    "http://localhost:3000/auth/callback"
  ],
  "scope": "openid profile email phone offline",
  "token_endpoint_auth_method": "client_secret_post"
}
```

---

## 测试验证

### 1. 启动所有服务

```bash
# 1. Hydra & Kratos (Docker)
cd /d/Work/h2os.cloud/one-auth
docker-compose up -d

# 2. OneAuth Web
cd /d/Work/h2os.cloud/one-auth/web
npm run dev  # http://localhost:8081

# 3. Synnovator Backend
cd /d/Work/h2os.cloud/synnovator-collection/backend
mix phx.server  # http://localhost:4000

# 4. Synnovator Frontend
cd /d/Work/h2os.cloud/synnovator-collection/frontend
npm run dev  # http://localhost:3000
```

### 2. 测试登录流程

1. **访问首页**: `http://localhost:3000`
2. **重定向到登录**: 自动跳转到登录页
3. **点击登录**: 触发 OAuth2 流程
4. **OneAuth 登录**: 跳转到 `http://localhost:8081/login`，输入账号密码
5. **自动 Consent**: OneAuth 自动接受授权
6. **返回 Frontend**: 跳转到 `http://localhost:3000/callback?code=...&state=...`
7. **Token 交换**: Frontend 调用 Backend API
8. **跳转首页**: 登录成功，重定向到首页

### 3. 验证点

✅ **localStorage 检查**:
```javascript
localStorage.getItem('syntrust_access_token')  // ory_at_xxx...
localStorage.getItem('syntrust_refresh_token') // ory_rt_xxx...
localStorage.getItem('syntrust_user')          // {"id":"...","email":"..."}
localStorage.getItem('syntrust_auth_status')   // "true"
```

✅ **Backend 日志检查**:
```
[info] OAuth callback received
[info] Token exchange successful
[info] Token introspection successful
[info] ✓ OAuth2 authentication successful
```

✅ **API 调用验证**:
```bash
# 使用 access_token 调用受保护的 API
curl -H "Authorization: Bearer ory_at_xxx..." \
  http://localhost:4000/api/v2/auth/me
```

---

## 故障排查

### 问题 1: Token 验证失败 (2002 错误)

**症状**: localStorage 没有保存 token，或者 Backend 返回 "Token not found"

**原因**: Frontend 直接保存了 Hydra token，但没有调用 Backend API


---

### 问题 2: Redirect URI Mismatch

**症状**: `error=invalid_request&error_description=redirect_uri mismatch`

**原因**: Frontend 配置的 redirect_uri 与 Hydra client 注册的不一致

**解决**:
1. 检查 Frontend `.env.development` 中的 `VITE_OAUTH_REDIRECT_URI`
2. 检查 Hydra client 的 `redirect_uris` 配置
3. 确保完全匹配（包括端口、路径）

---

### 问题 3: Client Authentication Failed

**症状**: Backend 调用 Hydra token exchange 时返回 401

**原因**: Backend 的 `client_secret` 配置错误

**解决**: 确认 Backend `.env` 中的 `OAUTH_CLIENT_SECRET` 与 Hydra client 的 secret 一致

---

### 问题 4: CORS 错误

**症状**: Frontend 调用 Backend API 时出现 CORS 错误

**原因**: Backend 未正确配置 CORS

**解决**: 检查 Backend 的 CORS 配置，确保允许 `http://localhost:3000`

---

## 总结

### 架构优势

1. ✅ **安全性**: 符合 OAuth2 最佳实践，使用 PKCE 防止授权码拦截
2. ✅ **灵活性**: Backend 支持 OAuth2 token 和 Session token 双模式
3. ✅ **可扩展性**: 统一的 UserMapper 服务，支持多种 identity provider
4. ✅ **一致性**: Web 端与小程序使用相同的 OAuth2 架构

### 关键要点

- **Frontend 职责**: 发起 OAuth2 流程，保存 token，发送认证请求
- **Backend 职责**: Token 交换，Token 验证，用户映射，业务逻辑
- **OneAuth 职责**: 登录 UI，Consent 处理，与 Kratos/Hydra 集成
- **Hydra 职责**: OAuth2/OIDC 协议实现，Token 发行与验证

---

**文档版本**: v2.0
**维护者**: Claude Code
**最后验证**: 2025-11-28
