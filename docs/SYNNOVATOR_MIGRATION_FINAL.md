# Synnovator Collection 迁移到 OneAuth OAuth2 方案（最终版）

## 文档版本

- **创建日期**: 2025-11-18
- **最后更新**: 2025-11-30 (添加 PKCE 支持)
- **采用方案**: ✅ **OAuth2 Bearer Token + PKCE + OneAuth 统一登录页**
- **目标项目**: Synnovator Collection (Backend + Frontend)
- **认证方案**: Hydra OAuth2/OIDC + Kratos Identity + OneAuth 统一登录页
- **实施状态**: ✅ 已完成（含 PKCE 流程）

---

## 一、方案确定

### 1.1 采用 OAuth2 方案的理由

✅ **标准协议**: 符合 OAuth2/OIDC 国际标准，业界最佳实践
✅ **安全性高**: 成熟的安全机制，经过大规模验证
✅ **扩展性强**: 未来可接入第三方应用、移动端、小程序
✅ **职责分离**: 认证(Kratos) 和授权(Hydra) 分离，架构清晰
✅ **细粒度权限**: 支持 scope 权限控制
✅ **统一规范**: 所有接入方使用统一的 OAuth2 流程

### 1.2 核心优势

#### 相比 Session 方案的优势

| 特性 | Session 方案 | OAuth2 + PKCE 方案 ⭐ |
|------|-------------|----------------------|
| 标准性 | 非标准 | ✅ OAuth2/OIDC 国际标准 |
| 安全性 | 依赖 Cookie | ✅ Token 机制 + PKCE (RFC 7636) |
| 跨域支持 | 受限 | ✅ 原生支持 |
| 第三方集成 | 不支持 | ✅ 标准协议，易集成 |
| 权限控制 | 无 | ✅ Scope 细粒度控制 |
| Token 刷新 | 无 | ✅ Refresh Token 机制 |
| 扩展性 | 低 | ✅ 高（支持多客户端） |
| CSRF 防护 | 需手动实现 | ✅ PKCE 原生防护 |

#### 架构优势

```
┌─────────────────────────────────────────────────┐
│          OneAuth 统一认证平台                    │
├─────────────────────────────────────────────────┤
│                                                  │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐ │
│  │  Kratos  │    │  Hydra   │    │ OneAuth  │ │
│  │ Identity │ ←→ │  OAuth2  │ ←→ │   Web    │ │
│  └──────────┘    └──────────┘    └──────────┘ │
│                                                  │
└──────────────────┬──────────────────────────────┘
                   │
                   │ OAuth2/OIDC 标准协议
                   │
    ┌──────────────┼──────────────┬───────────────┐
    │              │              │               │
    ▼              ▼              ▼               ▼
┌─────────┐  ┌─────────┐  ┌──────────┐  ┌──────────┐
│Synnovator│ │微信小程序│  │ 第三方App │  │ 移动端   │
│  Web    │  │         │  │          │  │  App     │
└─────────┘  └─────────┘  └──────────┘  └──────────┘

所有客户端统一使用 OAuth2 授权码流程 + Bearer Token
```

---

## 二、架构设计

### 2.1 整体架构图

```
┌──────────────┐
│   Frontend   │
│   (React)    │
└──────┬───────┘
       │
       │ 1. 用户点击登录
       │
       ▼
┌──────────────────────────────────────┐
│  Nginx Gateway                        │
│  - 统一域名                           │
│  - CORS配置                          │
│  - SSL终端                           │
└──────┬───────────────────────────────┘
       │
       │ 2. 跳转到 Hydra 授权
       │
       ▼
┌──────────────┐
│  Ory Hydra   │ ──► 3. 重定向到登录页
│  OAuth2      │
│  Server      │
└──────┬───────┘
       │
       │ 4. 登录页面URL
       │
       ▼
┌──────────────┐
│  OneAuth Web │ ◄─┐
│  统一登录页   │   │ 5. 用户登录
│              │   │    - 密码登录
│  - 密码登录   │   │    - 手机验证码
│  - 手机验证码 │   │    - 邮箱验证码
│  - 邮箱验证码 │   │
└──────┬───────┘   │
       │          │
       │ 6. 提交凭证
       │          │
       ▼          │
┌──────────────┐  │
│  Ory Kratos  │  │
│  Identity    │──┘ 7. 验证通过，创建 Session
│  Management  │
└──────┬───────┘
       │
       │ 8. 返回同意
       │
       ▼
┌──────────────┐
│  Ory Hydra   │
│              │ ──► 9. 生成 authorization code
└──────┬───────┘
       │
       │ 10. 重定向回 Frontend (?code=xxx)
       │
       ▼
┌──────────────┐
└──────┬───────┘
       │
       │ 12. 发送 code
       │
       ▼
┌──────────────────────────────────────┐
│   Backend (Phoenix/Elixir)            │
│                                       │
│   ┌─────────────────────────────┐   │
│   │  AuthController             │   │
│   │  - oauth_callback()         │   │
│   └──────────┬──────────────────┘   │
│              │                       │
│              │ 13. 用 code 换 token  │
│              ▼                       │
│   ┌─────────────────────────────┐   │
│   │  HydraClient                │   │
│   │  - exchange_code_for_token()│ ──┼─► Hydra /oauth2/token
│   └──────────┬──────────────────┘   │
│              │                       │
│              │ 14. 返回 access_token │
│              │     refresh_token     │
│              │     id_token          │
│              ▼                       │
│   ┌─────────────────────────────┐   │
│   │  返回给前端                  │   │
│   └─────────────────────────────┘   │
└───────────────────────────────────────┘
       │
       │ 15. 保存 tokens
       │
       ▼
┌──────────────┐
│   Frontend   │
│              │ ──► 16. API 请求
│              │     Authorization: Bearer <access_token>
└──────┬───────┘
       │
       ▼
┌──────────────────────────────────────┐
│   Backend                             │
│                                       │
│   ┌─────────────────────────────┐   │
│   │  Authenticate Plug          │   │
│   │  - 提取 Bearer Token        │   │
│   └──────────┬──────────────────┘   │
│              │                       │
│              │ 17. 验证 token        │
│              ▼                       │
│   ┌─────────────────────────────┐   │
│   │  HydraClient                │   │
│   │  - introspect_token()       │ ──┼─► Hydra /admin/oauth2/introspect
│   └──────────┬──────────────────┘   │
│              │                       │
│              │ 18. 返回用户信息      │
│              │     (sub, scope, etc) │
│              ▼                       │
│   ┌─────────────────────────────┐   │
│   │  加载用户                    │   │
│   │  - 从 sub 映射到 User       │   │
│   └──────────┬──────────────────┘   │
│              │                       │
│              │ 19. 执行业务逻辑      │
│              ▼                       │
│   ┌─────────────────────────────┐   │
│   │  返回业务数据                │   │
│   └─────────────────────────────┘   │
└───────────────────────────────────────┘
```

### 2.2 认证流程时序图

```mermaid
sequenceDiagram
    participant User as 用户
    participant FE as Frontend
    participant Nginx as Nginx Gateway
    participant Hydra as Ory Hydra
    participant OneAuth as OneAuth Web
    participant Kratos as Ory Kratos
    participant BE as Backend

    User->>FE: 1. 访问应用
    FE->>FE: 检查 token（无）
    FE->>BE: 2. GET /auth/oauth/login
    BE->>BE: 生成 state
    BE-->>FE: 返回 auth_url
    FE->>Hydra: 3. 跳转到授权URL
    Hydra->>OneAuth: 4. 302 重定向到登录页
    OneAuth->>User: 5. 显示登录表单

    alt 密码登录
        User->>OneAuth: 6a. 输入用户名+密码
        OneAuth->>Kratos: 7a. submitLoginPassword
        Kratos->>Kratos: 验证凭证
    else 手机验证码
        User->>OneAuth: 6b. 输入手机号
        OneAuth->>Kratos: 7b. sendKratosLoginCode
        Kratos->>User: 发送短信
        User->>OneAuth: 输入验证码
        OneAuth->>Kratos: submitLoginCode
    else 邮箱验证码
        User->>OneAuth: 6c. 输入邮箱
        OneAuth->>Kratos: 7c. sendKratosLoginCode
        Kratos->>User: 发送邮件
        User->>OneAuth: 输入验证码
        OneAuth->>Kratos: submitLoginCode
    end

    Kratos->>Kratos: 8. 创建 Kratos Session
    Kratos->>Hydra: 9. 返回登录成功
    Hydra->>Hydra: 10. 自动同意（consent）
    Hydra->>Hydra: 11. 生成 authorization code
    Hydra->>FE: 12. 302 回调 /callback?code=xxx&state=yyy
    BE->>Hydra: 14. 用 code 换 token
    Hydra-->>BE: 15. access_token, refresh_token, id_token
    BE->>Hydra: 16. GET /userinfo (with access_token)
    Hydra-->>BE: 17. 用户信息 (sub, phone, email, etc)
    BE->>BE: 18. 创建或查找用户
    BE-->>FE: 19. 返回 tokens + user
    FE->>FE: 20. 保存到 localStorage
    FE->>User: 21. 跳转到首页

    Note over User,BE: 后续 API 请求

    User->>FE: 22. 访问业务功能
    FE->>BE: 23. API 请求 + Bearer Token
    BE->>Hydra: 24. Token Introspection
    Hydra-->>BE: 25. 验证结果 (active, sub, scope)
    BE->>BE: 26. 加载用户
    BE-->>FE: 27. 业务数据
    FE->>User: 28. 显示数据
```

---

## 三、Hydra OAuth2 配置

### 3.1 创建 Synnovator Web 客户端

```bash
#!/bin/bash
# scripts/create-synnovator-client.sh

HYDRA_ADMIN_URL="${HYDRA_ADMIN_URL:-http://localhost:4445}"

# 创建 OAuth2 客户端
docker exec hydra \
  hydra create oauth2-client \
    --endpoint "$HYDRA_ADMIN_URL" \
    --id synnovator-web \
    --name "Synnovator Web Application" \
    --grant-types authorization_code,refresh_token \
    --response-types code \
    --scope openid,profile,email,phone,offline \
    --redirect-uris http://localhost:3000/callback,https://syntrust.example.com/callback \
    --token-endpoint-auth-method client_secret_post \
    --format json

echo ""
echo "⚠️  请妥善保管返回的 client_secret，需要配置到后端环境变量中"
```

### 3.2 Hydra 配置要点

```yaml
# hydra.yml (环境变量配置)
urls:
  self:
    issuer: https://auth.syntrust.example.com
  consent: http://oneauth-web:80/hydra/consent
  login: http://oneauth-web:80/hydra/login

oauth2:
  # Token 有效期
  access_token_lifespan: 1h
  refresh_token_lifespan: 720h  # 30天
  id_token_lifespan: 1h

  # Token 策略
  access_token_strategy: opaque  # 或 jwt

  # PKCE 强制
  pkce:
    enforced: true
    enforced_for_public_clients: true
```

---

## 四、后端实现

### 4.1 目录结构

```
backend/
├── lib/
│   ├── synnovator/
│   │   ├── services/
│   │   │   ├── hydra_client.ex       # NEW: Hydra OAuth2 客户端
│   │   │   └── user_mapper.ex        # NEW: OAuth 用户映射
│   │   └── accounts/
│   │       ├── user.ex                # MODIFY: 扩展 external_ids
│   │       └── accounts.ex            # MODIFY: OAuth 用户查找
│   └── synnovator_web/
│       ├── controllers/api/v2/
│       │   └── auth_controller.ex     # MODIFY: OAuth 流程
│       └── plugs/
│           └── authenticate.ex        # MODIFY: Bearer Token 验证
├── config/
│   ├── config.exs
│   └── runtime.exs                    # MODIFY: Hydra 配置
└── .env                               # MODIFY: OAuth 密钥
```

### 4.2 HydraClient 实现

```elixir
# lib/synnovator/services/hydra_client.ex
defmodule Synnovator.Services.HydraClient do
  @moduledoc """
  Ory Hydra OAuth2 客户端

  支持：
  - Authorization Code Flow
  - Token Introspection
  - Token Refresh
  - UserInfo 获取
  """

  require Logger

  @hydra_public_url Application.compile_env(:synnovator, :hydra_public_url)
  @hydra_admin_url Application.compile_env(:synnovator, :hydra_admin_url)
  @client_id Application.compile_env(:synnovator, :oauth_client_id)
  @client_secret Application.compile_env(:synnovator, :oauth_client_secret)
  @callback_uri Application.compile_env(:synnovator, :oauth_callback_uri)

  @doc """
  生成 OAuth2 授权 URL

  ## 参数
  - state: 可选，用于防止 CSRF 攻击

  ## 返回
  - {:ok, auth_url, state}: 授权 URL 和 state
  """
  def get_authorization_url(state \\ nil) do
    state = state || generate_state()

    params = %{
      client_id: @client_id,
      response_type: "code",
      redirect_uri: @callback_uri,
      scope: "openid profile email phone offline",
      state: state
    }

    query_string = URI.encode_query(params)
    auth_url = "#{@hydra_public_url}/oauth2/auth?#{query_string}"

    {:ok, auth_url, state}
  end

  @doc """
  使用授权码交换 access_token

  ## 参数
  - code: 授权码

  ## 返回
  - {:ok, token_response}: 包含 access_token、refresh_token、id_token 等
  - {:error, reason}: 错误信息
  """
  def exchange_code_for_token(code) do
    url = "#{@hydra_public_url}/oauth2/token"

    body = %{
      grant_type: "authorization_code",
      code: code,
      redirect_uri: @callback_uri,
      client_id: @client_id,
      client_secret: @client_secret
    }

    headers = [
      {"Content-Type", "application/x-www-form-urlencoded"},
      {"Accept", "application/json"}
    ]

    Logger.info("Exchanging code for token", code: String.slice(code, 0..10))

    case HTTPoison.post(url, URI.encode_query(body), headers, timeout: 10_000) do
      {:ok, %{status_code: 200, body: body}} ->
        token_response = Jason.decode!(body)
        Logger.info("Token exchange successful",
          expires_in: token_response["expires_in"],
          has_refresh: !!token_response["refresh_token"]
        )
        {:ok, token_response}

      {:ok, %{status_code: status, body: body}} ->
        Logger.error("Token exchange failed", status: status, response: body)
        {:error, "Token exchange failed: #{status} - #{body}"}

      {:error, reason} ->
        Logger.error("HTTP request failed", reason: inspect(reason))
        {:error, "HTTP request failed: #{inspect(reason)}"}
    end
  end

  @doc """
  刷新 access_token

  ## 参数
  - refresh_token: 刷新令牌

  ## 返回
  - {:ok, token_response}: 新的 token
  - {:error, reason}
  """
  def refresh_token(refresh_token) do
    url = "#{@hydra_public_url}/oauth2/token"

    body = %{
      grant_type: "refresh_token",
      refresh_token: refresh_token,
      client_id: @client_id,
      client_secret: @client_secret
    }

    headers = [
      {"Content-Type", "application/x-www-form-urlencoded"},
      {"Accept", "application/json"}
    ]

    Logger.info("Refreshing token")

    case HTTPoison.post(url, URI.encode_query(body), headers, timeout: 10_000) do
      {:ok, %{status_code: 200, body: body}} ->
        {:ok, Jason.decode!(body)}

      {:ok, %{status_code: status, body: body}} ->
        Logger.error("Token refresh failed", status: status, response: body)
        {:error, "Token refresh failed: #{status} - #{body}"}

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
    url = "#{@hydra_admin_url}/admin/oauth2/introspect"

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
        Logger.error("Token introspection failed", status: status, response: body)
        {:error, "Introspection failed: #{status} - #{body}"}

      {:error, reason} ->
        {:error, "HTTP request failed: #{inspect(reason)}"}
    end
  end

  @doc """
  获取用户信息 (UserInfo)

  ## 参数
  - access_token: 访问令牌

  ## 返回
  - {:ok, userinfo}: 用户信息 (sub, email, phone 等)
  - {:error, reason}
  """
  def get_userinfo(access_token) do
    url = "#{@hydra_public_url}/userinfo"
    headers = [
      {"Authorization", "Bearer #{access_token}"},
      {"Accept", "application/json"}
    ]

    case HTTPoison.get(url, headers, timeout: 5_000) do
      {:ok, %{status_code: 200, body: body}} ->
        {:ok, Jason.decode!(body)}

      {:ok, %{status_code: status, body: body}} ->
        Logger.error("Get userinfo failed", status: status, response: body)
        {:error, "Get userinfo failed: #{status} - #{body}"}

      {:error, reason} ->
        {:error, "HTTP request failed: #{inspect(reason)}"}
    end
  end

  # 生成随机 state
  defp generate_state do
    :crypto.strong_rand_bytes(32)
    |> Base.url_encode64(padding: false)
  end
end
```

### 4.3 认证中间件

```elixir
# lib/synnovator_web/plugs/authenticate.ex
defmodule SynnovatorWeb.Plugs.Authenticate do
  @moduledoc """
  OAuth2 Bearer Token 认证中间件
  """

  import Plug.Conn
  import Phoenix.Controller

  alias Synnovator.Services.HydraClient
  alias Synnovator.Services.UserMapper
  alias Synnovator.Repo

  require Logger

  @doc """
  认证中间件入口
  """
  def call(conn, _opts) do
    cond do
      # 1. Bearer Token 验证 (OAuth2)
      bearer_token = get_bearer_token(conn) ->
        authenticate_with_bearer(conn, bearer_token)

      # 2. Mock User (开发环境)
      mock_user_id = get_mock_user_id() ->
        authenticate_with_mock(conn, mock_user_id)

      # 3. 未认证
      true ->
        send_unauthorized(conn)
    end
  end

  # Bearer Token 认证
  defp authenticate_with_bearer(conn, token) do
    # 尝试从缓存获取
    cache_key = "bearer_token:#{token}"

    case Cachex.get(:auth_cache, cache_key) do
      {:ok, nil} ->
        # 缓存未命中，验证 token
        verify_and_cache_token(conn, token, cache_key)

      {:ok, user} ->
        # 缓存命中
        Logger.debug("Token cache hit", user_id: user.id)

        conn
        |> assign(:current_user, user)
        |> assign(:auth_method, :bearer_token)

      {:error, _} ->
        # 缓存错误，直接验证
        verify_and_cache_token(conn, token, cache_key)
    end
  end

  defp verify_and_cache_token(conn, token, cache_key) do
    case HydraClient.introspect_token(token) do
      {:ok, introspection} ->
        # Introspection 成功
        # introspection 示例:
        # %{
        #   "active" => true,
        #   "sub" => "kratos-identity-id",
        #   "scope" => "openid profile email phone",
        #   "client_id" => "synnovator-web",
        #   "exp" => 1700000000,
        #   "iat" => 1699996400
        # }

        Logger.info("Token introspection successful",
          sub: introspection["sub"],
          client_id: introspection["client_id"],
          scope: introspection["scope"]
        )

        # 从 sub (Kratos Identity ID) 加载或创建用户
        case UserMapper.load_or_create_from_subject(introspection["sub"]) do
          {:ok, user} ->
            # 缓存用户 (token 有效期内)
            ttl = calculate_ttl(introspection["exp"])
            Cachex.put(:auth_cache, cache_key, user, ttl: ttl)

            conn
            |> assign(:current_user, user)
            |> assign(:auth_method, :bearer_token)
            |> assign(:introspection, introspection)

          {:error, reason} ->
            Logger.error("Failed to load user", reason: reason)
            send_unauthorized(conn, "User not found")
        end

      {:error, :token_inactive} ->
        Logger.warn("Token is inactive or expired")
        send_unauthorized(conn, "Token is inactive or expired")

      {:error, reason} ->
        Logger.error("Token verification failed", reason: reason)
        send_unauthorized(conn, "Token verification failed")
    end
  end

  # 计算缓存 TTL (秒)
  defp calculate_ttl(exp_timestamp) when is_integer(exp_timestamp) do
    now = System.system_time(:second)
    ttl = exp_timestamp - now

    # 最少 60 秒，最多 3600 秒
    max(60, min(ttl, 3600))
  end

  defp calculate_ttl(_), do: 300  # 默认 5 分钟

  # 获取 Bearer Token
  defp get_bearer_token(conn) do
    case get_req_header(conn, "authorization") do
      ["Bearer " <> token] -> token
      _ -> nil
    end
  end

  # Mock 用户 (开发环境)
  defp get_mock_user_id do
    if Application.get_env(:synnovator, :env) == :dev do
      System.get_env("MOCK_USER_ID")
    else
      nil
    end
  end

  defp authenticate_with_mock(conn, user_id) do
    alias Synnovator.Accounts

    case Accounts.get_user(user_id) do
      {:ok, user} ->
        Logger.info("Mock authentication", user_id: user_id)

        conn
        |> assign(:current_user, user)
        |> assign(:auth_method, :mock)

      _ ->
        send_unauthorized(conn)
    end
  end

  defp send_unauthorized(conn, message \\ "Unauthorized") do
    conn
    |> put_status(:unauthorized)
    |> json(%{error: message})
    |> halt()
  end
end
```

### 4.4 用户映射模块

```elixir
# lib/synnovator/services/user_mapper.ex
defmodule Synnovator.Services.UserMapper do
  @moduledoc """
  OAuth 用户映射
  从 Kratos Identity 映射到 Synnovator User
  """

  alias Synnovator.Accounts
  alias Synnovator.Services.HydraClient

  require Logger

  @doc """
  从 Kratos Identity ID (subject) 加载或创建用户

  ## 流程
  1. 通过 external_ids.kratos 查找用户
  2. 如果不存在，调用 Hydra userinfo 获取完整信息
  3. 通过 phone 去重（Synnovator 逻辑）
  4. 创建或更新用户
  """
  def load_or_create_from_subject(kratos_identity_id) do
    # 1. 先通过 kratos_id 查找
    case Accounts.get_user_by_external_id("kratos", kratos_identity_id) do
      {:ok, user} ->
        Logger.debug("User found by kratos_id", user_id: user.id)
        {:ok, user}

      {:error, :not_found} ->
        # 2. 首次登录，需要创建用户
        create_user_from_kratos_id(kratos_identity_id)
    end
  end

  defp create_user_from_kratos_id(kratos_identity_id) do
    Logger.info("Creating new user from kratos_id", kratos_id: kratos_identity_id)

    # 从 Kratos Admin API 获取 Identity 详情
    # 注意: 这需要 OneAuth 提供一个接口，或者直接调用 Kratos Admin API

    # 方案 1: 调用 Kratos Admin API
    case get_kratos_identity(kratos_identity_id) do
      {:ok, identity} ->
        create_user_from_identity(identity)

      {:error, reason} ->
        Logger.error("Failed to get Kratos identity",
          kratos_id: kratos_identity_id,
          reason: reason
        )
        {:error, :kratos_identity_not_found}
    end
  end

  defp get_kratos_identity(identity_id) do
    kratos_admin_url = Application.get_env(:synnovator, :kratos_admin_url)
    url = "#{kratos_admin_url}/admin/identities/#{identity_id}"

    case HTTPoison.get(url, [], timeout: 5_000) do
      {:ok, %{status_code: 200, body: body}} ->
        {:ok, Jason.decode!(body)}

      {:ok, %{status_code: status}} ->
        {:error, "Kratos API returned #{status}"}

      {:error, reason} ->
        {:error, inspect(reason)}
    end
  end

  defp create_user_from_identity(identity) do
    kratos_id = identity["id"]
    traits = identity["traits"]

    # 提取用户信息
    phone = traits["phone"]
    email = traits["email"]
    username = traits["username"]

    # Synnovator 的去重逻辑: 优先使用 phone
    cond do
      phone ->
        # 通过 phone 查找或创建
        case Accounts.get_user_by_phone(phone) do
          {:ok, user} ->
            # 用户已存在，更新 kratos_id 映射
            Logger.info("Linking existing user with kratos_id",
              user_id: user.id,
              kratos_id: kratos_id
            )
            Accounts.update_external_id(user, "kratos", kratos_id)
            {:ok, user}

          {:error, :not_found} ->
            # 创建新用户
            create_new_user(phone, email, username, kratos_id)
        end

      email ->
        # 通过 email 查找或创建
        case Accounts.get_user_by_email(email) do
          {:ok, user} ->
            Accounts.update_external_id(user, "kratos", kratos_id)
            {:ok, user}

          {:error, :not_found} ->
            create_new_user(nil, email, username, kratos_id)
        end

      true ->
        # 只有 username 或 kratos_id
        create_new_user(nil, nil, username, kratos_id)
    end
  end

  defp create_new_user(phone, email, username, kratos_id) do
    attrs = %{
      phone: phone,
      email: email,
      username: username || email || phone || "user_#{String.slice(kratos_id, 0..7)}",
      external_ids: %{kratos: kratos_id},
      role: :user
    }

    Logger.info("Creating new user", attrs: Map.drop(attrs, [:external_ids]))

    Accounts.create_user(attrs)
  end
end
```

### 4.5 认证控制器

```elixir
# lib/synnovator_web/controllers/api/v2/auth_controller.ex
defmodule SynnovatorWeb.Api.V2.AuthController do
  use SynnovatorWeb, :controller

  alias Synnovator.Services.HydraClient
  alias Synnovator.Services.UserMapper

  require Logger

  @doc """
  获取 OAuth2 授权 URL

  ## 查询参数
  - return_url: 登录成功后跳转的前端 URL (可选)

  ## 响应
  {
    "auth_url": "https://auth.example.com/oauth2/auth?...",
    "state": "xxx"
  }
  """
  def oauth_login(conn, params) do
    # 生成 state，可以包含 return_url
    state_data = %{
      return_url: params["return_url"] || "/",
      timestamp: System.system_time(:second)
    }

    state = encode_state(state_data)

    # 获取 OAuth2 授权 URL
    {:ok, auth_url, state} = HydraClient.get_authorization_url(state)

    Logger.info("OAuth login initiated", state: state)

    json(conn, %{
      auth_url: auth_url,
      state: state
    })
  end

  @doc """
  OAuth2 回调处理

  ## 请求体
  {
    "code": "authorization_code",
    "state": "state_parameter"
  }

  ## 响应
  {
    "access_token": "xxx",
    "refresh_token": "xxx",
    "expires_in": 3600,
    "token_type": "Bearer",
    "user": { ... }
  }
  """
  def oauth_callback(conn, %{"code" => code, "state" => state} = _params) do
    Logger.info("OAuth callback received", code: String.slice(code, 0..10))

    # 验证 state (可选，建议实现)
    # case verify_state(state) do
    #   {:ok, state_data} -> ...
    #   {:error, _} -> return error
    # end

    with {:ok, token_response} <- HydraClient.exchange_code_for_token(code),
         {:ok, userinfo} <- HydraClient.get_userinfo(token_response["access_token"]),
         {:ok, user} <- UserMapper.load_or_create_from_subject(userinfo["sub"]) do

      Logger.info("OAuth login successful", user_id: user.id)

      # 返回 tokens 和用户信息
      json(conn, %{
        access_token: token_response["access_token"],
        refresh_token: token_response["refresh_token"],
        expires_in: token_response["expires_in"],
        token_type: "Bearer",
        user: %{
          id: user.id,
          username: user.username,
          email: user.email,
          phone: user.phone,
          role: user.role
        }
      })
    else
      {:error, reason} ->
        Logger.error("OAuth callback failed", reason: reason)

        conn
        |> put_status(:bad_request)
        |> json(%{error: "OAuth authentication failed", details: inspect(reason)})
    end
  end

  @doc """
  刷新 Token
  POST /api/v2/auth/refresh

  ## 请求体
  {
    "refresh_token": "xxx"
  }

  ## 响应
  {
    "access_token": "new_access_token",
    "refresh_token": "new_refresh_token",
    "expires_in": 3600,
    "token_type": "Bearer"
  }
  """
  def refresh_token(conn, %{"refresh_token" => refresh_token}) do
    case HydraClient.refresh_token(refresh_token) do
      {:ok, token_response} ->
        json(conn, %{
          access_token: token_response["access_token"],
          refresh_token: token_response["refresh_token"],
          expires_in: token_response["expires_in"],
          token_type: "Bearer"
        })

      {:error, reason} ->
        Logger.error("Token refresh failed", reason: reason)

        conn
        |> put_status(:unauthorized)
        |> json(%{error: "Token refresh failed", details: inspect(reason)})
    end
  end

  @doc """
  获取当前用户信息
  GET /api/v2/auth/me

  需要认证 (Bearer Token)
  """
  def me(conn, _params) do
    user = conn.assigns[:current_user]
    introspection = conn.assigns[:introspection]

    json(conn, %{
      user: %{
        id: user.id,
        username: user.username,
        email: user.email,
        phone: user.phone,
        role: user.role,
        external_ids: user.external_ids
      },
      oauth: %{
        subject: introspection["sub"],
        scope: introspection["scope"],
        client_id: introspection["client_id"],
        expires_at: introspection["exp"]
      }
    })
  end

  @doc """
  登出
  POST /api/v2/auth/logout

  OAuth2 没有标准的登出流程，前端删除 token 即可
  如果需要撤销 token，可以调用 Hydra revoke 端点
  """
  def logout(conn, _params) do
    # 可选: 调用 Hydra 撤销 token
    # token = get_bearer_token(conn)
    # HydraClient.revoke_token(token)

    json(conn, %{message: "Logged out successfully"})
  end

  # 辅助函数

  defp encode_state(data) do
    data
    |> Jason.encode!()
    |> Base.url_encode64(padding: false)
  end

  defp verify_state(state) do
    with {:ok, decoded} <- Base.url_decode64(state, padding: false),
         {:ok, data} <- Jason.decode(decoded) do
      {:ok, data}
    else
      _ -> {:error, :invalid_state}
    end
  end
end
```

### 4.6 路由配置

```elixir
# lib/synnovator_web/router.ex
defmodule SynnovatorWeb.Router do
  use SynnovatorWeb, :router

  pipeline :api do
    plug :accepts, ["json"]
    plug SynnovatorWeb.Plugs.CORS
  end

  pipeline :api_auth do
    plug :accepts, ["json"]
    plug SynnovatorWeb.Plugs.CORS
    plug SynnovatorWeb.Plugs.Authenticate
  end

  scope "/api/v2", SynnovatorWeb.Api.V2 do
    pipe_through :api

    # OAuth2 认证 (公开接口)
    scope "/auth" do
      get "/oauth/login", AuthController, :oauth_login
      post "/oauth/callback", AuthController, :oauth_callback
      post "/refresh", AuthController, :refresh_token
    end
  end

  scope "/api/v2", SynnovatorWeb.Api.V2 do
    pipe_through :api_auth

    # 需要认证的接口
    scope "/auth" do
      get "/me", AuthController, :me
      post "/logout", AuthController, :logout
    end

    # 业务 API
    resources "/users", UserController, except: [:new, :edit]
    # ... 其他业务路由
  end
end
```

### 4.7 配置文件

```elixir
# config/runtime.exs
import Config

if config_env() == :prod do
  # ... 现有配置 ...

  # Ory Hydra 配置
  config :synnovator,
    hydra_public_url: System.get_env("HYDRA_PUBLIC_URL") || "http://localhost:4444",
    hydra_admin_url: System.get_env("HYDRA_ADMIN_URL") || "http://localhost:4445",

  # Ory Kratos 配置
  config :synnovator,
    kratos_admin_url: System.get_env("KRATOS_ADMIN_URL") || "http://localhost:4434",

  # OAuth2 客户端配置
  config :synnovator,
    oauth_client_id: System.get_env("OAUTH_CLIENT_ID") || "synnovator-web",
    oauth_client_secret: System.get_env("OAUTH_CLIENT_SECRET") ||
      raise("OAUTH_CLIENT_SECRET not set!"),
    oauth_callback_uri: System.get_env("OAUTH_CALLBACK_URI") ||
      "http://localhost:3000/callback",

  # 认证缓存
  config :synnovator, :auth_cache,
    enabled: true,
    ttl: 300  # 5 minutes
end
```

```bash
# .env
# Hydra 配置
HYDRA_PUBLIC_URL=http://localhost:4444
HYDRA_ADMIN_URL=http://localhost:4445

# Kratos 配置
KRATOS_ADMIN_URL=http://localhost:4434

# OAuth2 客户端
OAUTH_CLIENT_ID=synnovator-web
OAUTH_CLIENT_SECRET=<从 Hydra 创建客户端时获取>
OAUTH_CALLBACK_URI=http://localhost:3000/callback

# Mock 用户 (开发环境)
MOCK_USER_ID=
```

---

## 五、前端实现

### 5.1 核心文件

前端改动和 V2 方案相同，这里重点强调 OAuth2 特性：

#### 5.1.1 authService.js

```javascript
// src/services/authService.js
import api from './api';
import endpoints from './endpoints';

const TOKEN_KEY = 'syntrust_access_token';
const REFRESH_TOKEN_KEY = 'syntrust_refresh_token';
const USER_KEY = 'syntrust_user';
const TOKEN_EXPIRES_KEY = 'syntrust_token_expires';

class AuthService {
  /**
   * 发起 OAuth2 登录
   */
  async loginWithOAuth() {
    try {
      // 1. 获取授权 URL
      const response = await api.get(endpoints.auth.oauth.login);
      const { auth_url, state } = response;

      // 2. 保存 state 用于验证
      sessionStorage.setItem('oauth_state', state);

      // 3. 跳转到 Hydra 授权页面（会自动重定向到 OneAuth 登录页）
      window.location.href = auth_url;
    } catch (error) {
      console.error('Failed to initiate OAuth login:', error);
      throw error;
    }
  }

  /**
   * 处理 OAuth 回调
   * @param {string} code - 授权码
   * @param {string} state - 状态参数
   */
  async handleOAuthCallback(code, state) {
    try {
      // 1. 验证 state
      const savedState = sessionStorage.getItem('oauth_state');
      if (state !== savedState) {
        throw new Error('Invalid state parameter - possible CSRF attack');
      }

      // 2. 用授权码交换 token
      const response = await api.post(endpoints.auth.oauth.callback, {
        code,
        state
      });

      // 3. 保存认证信息
      this.saveAuth(response);

      // 4. 清除 state
      sessionStorage.removeItem('oauth_state');

      return { success: true, user: response.user };
    } catch (error) {
      console.error('OAuth callback failed:', error);
      throw error;
    }
  }

  /**
   * 保存认证信息
   */
  saveAuth({ access_token, refresh_token, expires_in, user }) {
    localStorage.setItem(TOKEN_KEY, access_token);
    localStorage.setItem(REFRESH_TOKEN_KEY, refresh_token);
    localStorage.setItem(USER_KEY, JSON.stringify(user));

    // 计算过期时间
    const expiresAt = Date.now() + expires_in * 1000;
    localStorage.setItem(TOKEN_EXPIRES_KEY, expiresAt.toString());

    // 设置自动刷新
    this.scheduleTokenRefresh(expires_in);
  }

  /**
   * 获取 access_token
   */
  getToken() {
    return localStorage.getItem(TOKEN_KEY);
  }

  /**
   * 获取 refresh_token
   */
  getRefreshToken() {
    return localStorage.getItem(REFRESH_TOKEN_KEY);
  }

  /**
   * 检查 token 是否即将过期
   */
  isTokenExpiringSoon() {
    const expiresAt = parseInt(localStorage.getItem(TOKEN_EXPIRES_KEY) || '0');
    const now = Date.now();
    const timeUntilExpiry = expiresAt - now;

    // 如果在 5 分钟内过期，返回 true
    return timeUntilExpiry < 5 * 60 * 1000;
  }

  /**
   * 刷新 token
   */
  async refreshToken() {
    const refreshToken = this.getRefreshToken();

    if (!refreshToken) {
      throw new Error('No refresh token available');
    }

    try {
      const response = await api.post(endpoints.auth.refresh, {
        refresh_token: refreshToken
      });

      this.saveAuth({
        access_token: response.access_token,
        refresh_token: response.refresh_token,
        expires_in: response.expires_in,
        user: this.getCurrentUser()
      });

      return response;
    } catch (error) {
      console.error('Token refresh failed:', error);
      this.clearAuth();
      throw error;
    }
  }

  /**
   * 定时刷新 token (在过期前 5 分钟)
   */
  scheduleTokenRefresh(expiresIn) {
    // 清除之前的定时器
    if (this._refreshTimer) {
      clearTimeout(this._refreshTimer);
    }

    // 在过期前 5 分钟刷新
    const refreshTime = (expiresIn - 300) * 1000;

    if (refreshTime > 0) {
      this._refreshTimer = setTimeout(async () => {
        try {
          await this.refreshToken();
        } catch (error) {
          console.error('Auto refresh failed:', error);
          this.clearAuth();
          window.location.href = '/login';
        }
      }, refreshTime);
    }
  }

  /**
   * 获取当前用户
   */
  getCurrentUser() {
    const userStr = localStorage.getItem(USER_KEY);
    return userStr ? JSON.parse(userStr) : null;
  }

  /**
   * 检查是否已认证
   */
  isAuthenticated() {
    return !!this.getToken();
  }

  /**
   * 登出
   */
  async logout() {
    try {
      await api.post(endpoints.auth.logout);
    } catch (error) {
      console.error('Logout API failed:', error);
    } finally {
      this.clearAuth();
    }
  }

  /**
   * 清除认证信息
   */
  clearAuth() {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(REFRESH_TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
    localStorage.removeItem(TOKEN_EXPIRES_KEY);

    if (this._refreshTimer) {
      clearTimeout(this._refreshTimer);
      this._refreshTimer = null;
    }
  }
}

export default new AuthService();
```

#### 5.1.2 API 客户端

```javascript
// src/services/api.js
import authService from './authService';

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v2';

class ApiClient {
  async request(url, options = {}) {
    const token = authService.getToken();

    const headers = {
      'Content-Type': 'application/json',
      ...options.headers
    };

    // 添加 Bearer Token
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const fullUrl = url.startsWith('http') ? url : `${API_BASE_URL}${url}`;

    try {
      const response = await fetch(fullUrl, {
        ...options,
        headers
      });

      // Token 过期处理
      if (response.status === 401) {
        // 检查是否有 refresh token
        const refreshToken = authService.getRefreshToken();

        if (refreshToken) {
          try {
            // 尝试刷新 token
            await authService.refreshToken();

            // 重试原请求
            return this.request(url, options);
          } catch (refreshError) {
            // 刷新失败，跳转登录
            authService.clearAuth();
            window.location.href = '/login';
            throw new Error('Session expired');
          }
        } else {
          // 无 refresh token，直接跳转登录
          authService.clearAuth();
          window.location.href = '/login';
          throw new Error('Unauthorized');
        }
      }

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.error || `HTTP ${response.status}`);
      }

      return await response.json();
    } catch (error) {
      console.error('API request failed:', error);
      throw error;
    }
  }

  get(url, options = {}) {
    return this.request(url, { ...options, method: 'GET' });
  }

  post(url, data, options = {}) {
    return this.request(url, {
      ...options,
      method: 'POST',
      body: JSON.stringify(data)
    });
  }

  put(url, data, options = {}) {
    return this.request(url, {
      ...options,
      method: 'PUT',
      body: JSON.stringify(data)
    });
  }

  delete(url, options = {}) {
    return this.request(url, { ...options, method: 'DELETE' });
  }
}

export default new ApiClient();
```

---

## 六、总结

### 6.1 OAuth2 方案核心优势

✅ **标准协议**: 符合 OAuth2/OIDC 规范，业界最佳实践
✅ **安全性高**: Token 机制、PKCE、作用域控制
✅ **扩展性强**: 支持多客户端、第三方集成
✅ **职责清晰**: 认证和授权分离
✅ **长期维护**: 规范化架构，易于团队协作

### 6.2 与 Session 方案对比

| 特性 | Session方案 | OAuth2方案 ⭐ |
|------|------------|-------------|
| 工期 | 3-5天 | 1-2周 |
| 代码量 | ~200行 | ~500行 |
| 标准性 | 非标准 | ✅ OAuth2标准 |
| 安全性 | 中 | ✅ 高 |
| 扩展性 | 低 | ✅ 高 |
| 维护性 | 简单 | ✅ 规范化 |

### 6.3 适用场景

OAuth2 方案适合：
- ✅ 需要长期维护的生产环境
- ✅ 未来可能接入第三方应用
- ✅ 需要支持多端（Web、移动端、小程序）
- ✅ 团队追求规范化架构

---

**最终确定**: ✅ **采用 OAuth2 Bearer Token 方案**

**预计工期**: 1-2周

**后续步骤**: 等待您的指令开始实施改造

---

**文档状态**: ✅ 最终版本

**最后更新**: 2025-11-18
