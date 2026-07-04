# OneAuth 统一认证中心 - Token 刷新策略分析

**创建日期**: 2025-12-01
**版本**: v2.0.0

---

## 架构背景

OneAuth 是统一认证中心,为多个产品提供:
- 用户注册
- 用户登录
- OAuth2 授权
- Token 管理

**当前产品**:
- Synnovator (已集成)
- Product2 (规划中)
- Product3 (规划中)
- ...

---

## 问题

**Token 刷新应该走哪个路径?**

### 方案 A: 走各产品 Backend 代理
```
Synnovator Frontend → Synnovator Backend → Hydra (OneAuth)
Product2 Frontend → Product2 Backend → Hydra (OneAuth)
Product3 Frontend → Product3 Backend → Hydra (OneAuth)
```

### 方案 B: 走 OneAuth 统一刷新服务
```
Synnovator Frontend ──┐
Product2 Frontend ────┤
Product3 Frontend ────┤→ OneAuth API → Hydra
```

---

## 详细对比

### 方案 A: 各产品 Backend 代理刷新

#### 架构图

```
┌─────────────────────────────────────────────────────────────┐
│                   Synnovator Frontend                       │
│  • 登录: 跳转 OneAuth                                        │
│  • 回调: 通过 Synnovator Backend                            │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                   Synnovator Backend                        │
│    ├─ 接收 refresh_token                                    │
│    ├─ 调用 Hydra Token Endpoint                             │
│    └─ 返回新 access_token + refresh_token                   │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                        OneAuth                              │
│  ┌─────────────────────────────────────┐                    │
│  │   Hydra (OAuth2 Server)             │                    │
│  │   POST /oauth2/token                │                    │
│  │   grant_type=refresh_token          │                    │
│  └─────────────────────────────────────┘                    │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│                   Product2 Frontend                         │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                   Product2 Backend                          │
│    ├─ 接收 refresh_token (重复实现)                         │
│    ├─ 调用 Hydra Token Endpoint (重复实现)                  │
│    └─ 返回新 access_token + refresh_token (重复实现)        │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
                        OneAuth Hydra
```

#### 优点

✅ **当前架构一致性**
   - 登录和刷新都走各产品 Backend
   - 无需修改现有代码

✅ **产品独立性**
   - 各产品可以独立部署
   - Backend 可以添加产品特定逻辑

#### 缺点

❌ **代码重复** (严重)
```elixir
# Synnovator Backend
def oauth_refresh(conn, %{"refresh_token" => refresh_token}) do
  case HydraClient.refresh_token(refresh_token) do
    {:ok, token_response} -> json(conn, token_response)
  end
end

# Product2 Backend - 完全相同的代码
def oauth_refresh(conn, %{"refresh_token" => refresh_token}) do
  case HydraClient.refresh_token(refresh_token) do
    {:ok, token_response} -> json(conn, token_response)
  end
end

# Product3 Backend - 再次重复
def oauth_refresh(conn, %{"refresh_token" => refresh_token}) do
  case HydraClient.refresh_token(refresh_token) do
    {:ok, token_response} -> json(conn, token_response)
  end
end
```

❌ **维护成本高**
   - N 个产品 = N 份相同代码
   - 升级需要同步 N 个产品
   - 安全补丁需要部署 N 次

❌ **违反 DRY 原则**
   - Don't Repeat Yourself
   - Token 刷新是**通用功能**,不应重复实现

❌ **不支持纯前端产品**
   - 如果 Product4 是纯 SPA (无 Backend)
   - 必须为了 token 刷新而添加 Backend
   - 增加架构复杂度

❌ **违反单一职责**
   - 产品 Backend 的职责应该是**业务逻辑**
   - Token 刷新是**认证逻辑**,属于 OneAuth

---

### 方案 B: OneAuth 统一刷新服务 ⭐⭐⭐⭐⭐

#### 架构图

```
┌──────────────────────────────────────────────────────────────┐
│                        OneAuth 认证中心                       │
│                                                              │
│  ┌────────────────────────────────────────────────────────┐ │
│  │  Hydra (OAuth2 Server) - 内网 localhost:4444          │ │
│  │  • 仅 OneAuth Backend 可访问                          │ │
│  │  • 外部产品不可见                                      │ │
│  └────────────────────────────────────────────────────────┘ │
│                           ▲                                  │
│                           │                                  │
│  ┌────────────────────────┴───────────────────────────────┐ │
│  │  OneAuth Backend API (公开服务)                        │ │
│  │                                                         │ │
│  │  POST /api/oauth/refresh                               │ │
│  │  ├─ 接收 refresh_token                                 │ │
│  │  ├─ 验证 refresh_token                                 │ │
│  │  ├─ 调用 Hydra Token Endpoint (内网)                   │ │
│  │  ├─ 可选: Token Rotation                               │ │
│  │  ├─ 可选: 审计日志                                      │ │
│  │  └─ 返回新 tokens                                      │ │
│  │                                                         │ │
│  │  其他统一服务:                                          │ │
│  │  POST /api/oauth/login                                 │ │
│  │  POST /api/oauth/web/exchange                          │ │
│  │  POST /api/oauth/logout                                │ │
│  │  POST /api/oauth/revoke                                │ │
│  └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────┬────────────────────────────────┘
                              │
                              │ CORS 配置允许的域名:
                              │ - synnovator.example.com
                              │ - product2.example.com
                              │ - product3.example.com
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
        ▼                     ▼                     ▼
┌───────────────┐     ┌───────────────┐     ┌───────────────┐
│  Synnovator   │     │   Product2    │     │   Product3    │
│   Frontend    │     │   Frontend    │     │   Frontend    │
│               │     │               │     │               │
│ fetch(        │     │ fetch(        │     │ fetch(        │
│  'oneauth.    │     │  'oneauth.    │     │  'oneauth.    │
│  com/api/     │     │  com/api/     │     │  com/api/     │
│  oauth/       │     │  oauth/       │     │  oauth/       │
│  refresh'     │     │  refresh'     │     │  refresh'     │
│ )             │     │ )             │     │ )             │
└───────────────┘     └───────────────┘     └───────────────┘
```

#### OneAuth API 实现示例

```elixir
# OneAuth Backend: lib/one_auth_web/controllers/api/oauth_controller.ex
defmodule OneAuthWeb.Api.OAuthController do
  use OneAuthWeb, :controller

  @doc """
  统一的 Token 刷新端点
  供所有产品调用
  """
  def refresh(conn, %{"refresh_token" => refresh_token}) do
    # 1. 验证 refresh_token 格式
    with {:ok, _} <- validate_refresh_token(refresh_token),
         # 2. 调用 Hydra Token Endpoint
         {:ok, token_response} <- HydraClient.refresh_token(refresh_token),
         # 3. 可选: 记录审计日志
         :ok <- log_token_refresh(conn, token_response) do

      # 4. 返回新 tokens
      json(conn, %{
        access_token: token_response["access_token"],
        refresh_token: token_response["refresh_token"],
        expires_in: token_response["expires_in"],
        token_type: "Bearer"
      })
    else
      {:error, :invalid_token} ->
        ErrorHandler.build_error_response(conn, 2002, "Invalid refresh token")
      {:error, :expired_token} ->
        ErrorHandler.build_error_response(conn, 2003, "Refresh token expired")
      {:error, reason} ->
        ErrorHandler.build_error_response(conn, 2005, "Token refresh failed")
    end
  end

  # 私有辅助函数
  defp validate_refresh_token(token) do
    if String.starts_with?(token, "ory_rt_") do
      {:ok, token}
    else
      {:error, :invalid_token}
    end
  end

  defp log_token_refresh(conn, token_response) do
    # 记录刷新事件到审计日志
    Logger.info("Token refreshed", %{
      user_agent: get_req_header(conn, "user-agent"),
      ip: conn.remote_ip,
      timestamp: DateTime.utc_now()
    })
    :ok
  end
end
```

#### OneAuth 路由配置

```elixir
# OneAuth: lib/one_auth_web/router.ex
defmodule OneAuthWeb.Router do
  use OneAuthWeb, :router

  pipeline :api do
    plug :accepts, ["json"]
    plug CORSPlug,
      origin: [
        "https://synnovator.example.com",
        "https://product2.example.com",
        "https://product3.example.com"
      ],
      credentials: true
  end

  scope "/api/oauth", OneAuthWeb.Api do
    pipe_through :api

    post "/refresh", OAuthController, :refresh  # 统一刷新端点
    post "/revoke", OAuthController, :revoke    # 统一撤销端点
    # ... 其他 OAuth 端点
  end
end
```

#### 产品端调用示例

```javascript
// Synnovator Frontend: src/services/oauth2Service.js
export async function refreshAccessToken(refreshToken) {
  console.log('🔄 Refreshing token via OneAuth...')

  // ✅ 直接调用 OneAuth 统一服务
  const response = await fetch('https://oneauth.example.com/api/oauth/refresh', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    credentials: 'include',
    body: JSON.stringify({
      refresh_token: refreshToken,
    }),
  })

  if (!response.ok) {
    throw new Error('Token refresh failed')
  }

  return await response.json()
}
```

```javascript
// Product2 Frontend: src/auth/oauth.js
export async function refreshToken(refreshToken) {
  console.log('🔄 Refreshing token via OneAuth...')

  // ✅ 完全相同的调用方式
  const response = await fetch('https://oneauth.example.com/api/oauth/refresh', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify({ refresh_token: refreshToken }),
  })

  return await response.json()
}
```

#### 优点

✅ **零代码重复**
   - 只在 OneAuth 实现一次
   - 所有产品复用同一个 API

✅ **集中管理和升级**
   - 升级只需部署 OneAuth 一次
   - 安全补丁立即生效于所有产品
   - 统一的错误处理和日志

✅ **支持所有产品类型**
   - ✅ 有 Backend 的产品 (Synnovator)
   - ✅ 纯前端产品 (SPA)
   - ✅ 移动 App (React Native, Flutter)
   - ✅ 桌面应用 (Electron)

✅ **符合职责分离**
   - OneAuth: 认证和授权
   - 产品 Backend: 业务逻辑

✅ **统一监控和审计**
   - 所有 token 刷新集中记录
   - 便于检测异常行为
   - 统一的安全策略

✅ **灵活性**
   - 可以为不同产品返回不同的 token 策略
   - 可以实施速率限制
   - 可以黑名单某些 token

✅ **未来扩展性**
   - 添加新产品无需实现刷新逻辑
   - 可以统一实施 Token Rotation
   - 可以统一添加 MFA (多因素认证)

#### 缺点

❌ **需要 CORS 配置**
   - 需要配置允许的域名列表
   - 增加一点配置复杂度
   - **解决方案**: 使用环境变量管理

❌ **跨域请求延迟**
   - 如果 OneAuth 和产品在不同域名
   - 可能增加一点网络延迟 (~10-50ms)
   - **影响**: 可忽略,用户无感知

❌ **OneAuth 成为单点**
   - OneAuth 宕机影响所有产品刷新
   - **解决方案**: OneAuth 高可用部署 (负载均衡 + 多实例)

---

## 综合评分

| 维度 | 方案 A: 各产品代理 | 方案 B: OneAuth 统一 |
|------|-------------------|---------------------|
| **代码重复** | ⭐ (N 份重复代码) | ⭐⭐⭐⭐⭐ (零重复) |
| **维护成本** | ⭐ (N 次升级) | ⭐⭐⭐⭐⭐ (一次升级) |
| **支持纯前端产品** | ❌ 不支持 | ✅ 完全支持 |
| **职责分离** | ⭐⭐ (混淆) | ⭐⭐⭐⭐⭐ (清晰) |
| **统一监控** | ⭐ (分散) | ⭐⭐⭐⭐⭐ (集中) |
| **安全性** | ⭐⭐⭐ (分散管理) | ⭐⭐⭐⭐⭐ (统一管理) |
| **扩展性** | ⭐⭐ (每次重复) | ⭐⭐⭐⭐⭐ (即插即用) |
| **实施成本** | ⭐⭐⭐⭐⭐ (无需改动) | ⭐⭐⭐ (需要迁移) |
| **架构一致性** | ⭐⭐⭐ (当前一致) | ⭐⭐⭐⭐ (未来一致) |
| **网络延迟** | ⭐⭐⭐⭐⭐ (无额外) | ⭐⭐⭐⭐ (略增) |

**方案 A 总分**: 20/50 (40%)
**方案 B 总分**: 45/50 (90%)

---

## 推荐方案

### ⭐⭐⭐⭐⭐ 强烈推荐: 方案 B (OneAuth 统一刷新服务)

**核心理由**:

1. **OneAuth 的定位就是统一认证中心**
   - Token 刷新是认证的一部分
   - 应该由 OneAuth 统一提供

2. **避免重复造轮子**
   - 不应该让每个产品都实现相同的逻辑
   - DRY 原则至关重要

3. **未来产品扩展**
   - 新产品开箱即用
   - 无需重复实现刷新逻辑

4. **架构清晰**
   ```
   OneAuth 职责:
   ├─ 用户注册
   ├─ 用户登录
   ├─ OAuth2 授权
   ├─ Token 刷新    ← 属于认证逻辑
   └─ Token 撤销

   产品 Backend 职责:
   ├─ 业务逻辑
   ├─ 数据管理
   └─ 业务 API
   ```

---

## 实施方案

### 阶段 1: OneAuth 端实施 (1 天)

#### 1.1 创建刷新端点

```elixir
# OneAuth: lib/one_auth_web/controllers/api/oauth_controller.ex
defmodule OneAuthWeb.Api.OAuthController do
  use OneAuthWeb, :controller

  def refresh(conn, %{"refresh_token" => refresh_token}) do
    case HydraClient.refresh_token(refresh_token) do
      {:ok, token_response} ->
        json(conn, %{
          access_token: token_response["access_token"],
          refresh_token: token_response["refresh_token"],
          expires_in: token_response["expires_in"],
          token_type: "Bearer"
        })
      {:error, reason} ->
        conn
        |> put_status(:unauthorized)
        |> json(%{
          error: %{
            code: 2005,
            message: "Token refresh failed",
            details: reason
          }
        })
    end
  end
end
```

#### 1.2 配置路由

```elixir
# OneAuth: lib/one_auth_web/router.ex
scope "/api/oauth", OneAuthWeb.Api do
  pipe_through :api

  post "/refresh", OAuthController, :refresh
end
```

#### 1.3 配置 CORS

```elixir
# OneAuth: config/config.exs
config :one_auth, OneAuthWeb.Endpoint,
  http: [port: 4000],
  url: [host: "oneauth.example.com"],
  cors_origins: [
    "https://synnovator.example.com",
    "https://product2.example.com",
    # ... 其他产品域名
  ]
```

### 阶段 2: Synnovator 端迁移 (0.5 天)

#### 2.1 修改刷新函数

```javascript
// Synnovator Frontend: src/services/oauth2Service.js

// 修改前:

// 修改后:
const ONEAUTH_URL = import.meta.env.VITE_ONEAUTH_URL || 'https://oneauth.example.com'
const response = await fetch(`${ONEAUTH_URL}/api/oauth/refresh`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  credentials: 'include',
  body: JSON.stringify({ refresh_token: refreshToken }),
})
```

#### 2.2 环境变量配置

```env
# Synnovator: .env.production
VITE_ONEAUTH_URL=https://oneauth.example.com
```

#### 2.3 删除 Backend 刷新端点 (可选)

```elixir
# Synnovator Backend: lib/synnovator_web/controllers/api/v2/auth_controller.ex
# ❌ 删除或标记为废弃
# def oauth_refresh(conn, params) do
#   # 已迁移到 OneAuth 统一服务
# end
```

### 阶段 3: 测试验证 (0.5 天)

#### 3.1 单元测试

```elixir
# OneAuth: test/one_auth_web/controllers/api/oauth_controller_test.exs
defmodule OneAuthWeb.Api.OAuthControllerTest do
  use OneAuthWeb.ConnCase

  describe "POST /api/oauth/refresh" do
    test "success with valid refresh_token", %{conn: conn} do
      conn = post(conn, "/api/oauth/refresh", %{
        refresh_token: "ory_rt_valid_token"
      })

      assert %{
        "access_token" => _,
        "refresh_token" => _,
        "expires_in" => _
      } = json_response(conn, 200)
    end

    test "error with invalid refresh_token", %{conn: conn} do
      conn = post(conn, "/api/oauth/refresh", %{
        refresh_token: "invalid_token"
      })

      assert %{"error" => %{"code" => 2005}} = json_response(conn, 401)
    end
  end
end
```

#### 3.2 集成测试

1. Synnovator 登录成功
2. 手动过期 access_token
3. 发起 API 请求,观察自动刷新
4. 验证刷新请求走 OneAuth
5. 验证重试成功

---

## 迁移路径

### 当前状态 (Synnovator)

```
Synnovator Frontend
    → Synnovator Backend
      → Hydra (OneAuth)
```

### 迁移后 (短期)

```
Synnovator Frontend
  → POST https://oneauth.example.com/api/oauth/refresh
    → OneAuth Backend
      → Hydra (OneAuth)
```

### 最终状态 (长期 - 所有产品)

```
Synnovator Frontend ──┐
Product2 Frontend ────┤
Product3 Frontend ────┤→ POST https://oneauth.example.com/api/oauth/refresh
Mobile App ───────────┤     → OneAuth Backend
Desktop App ──────────┘         → Hydra (OneAuth)
```

---

## 安全考虑

### 1. CORS 安全

```elixir
# OneAuth: 严格控制允许的域名
config :cors_plug,
  origin: fn origin, _conn ->
    allowed_origins = [
      "https://synnovator.example.com",
      "https://product2.example.com"
    ]
    origin in allowed_origins
  end,
  credentials: true,
  max_age: 86400
```

### 2. 速率限制

```elixir
# OneAuth: 防止暴力刷新
plug Plug.RateLimiter,
  name: :token_refresh,
  max_requests: 10,
  interval_seconds: 60
```

### 3. Token Rotation

```yaml
# Hydra: 启用 refresh token rotation
oauth2:
  refresh_token_rotation:
    enabled: true
```

---

## 监控和日志

### OneAuth 统一监控

```elixir
# OneAuth: 记录所有刷新请求
defmodule OneAuthWeb.Api.OAuthController do
  def refresh(conn, %{"refresh_token" => refresh_token}) do
    Logger.info("Token refresh request", %{
      product: get_product_from_origin(conn),
      user_agent: get_req_header(conn, "user-agent"),
      ip: conn.remote_ip,
      timestamp: DateTime.utc_now()
    })

    # ... 刷新逻辑
  end
end
```

### 统一指标 (Metrics)

```
oneauth.token.refresh.total{product="synnovator"}
oneauth.token.refresh.total{product="product2"}
oneauth.token.refresh.failed{reason="expired"}
oneauth.token.refresh.failed{reason="invalid"}
```

---

## 结论

### 最终建议

✅ **立即实施方案 B: OneAuth 统一刷新服务**

**理由总结**:

1. **符合 OneAuth 定位**: 统一认证中心应该统一管理 token 刷新
2. **零代码重复**: DRY 原则,避免 N 份相同代码
3. **易于扩展**: 新产品开箱即用
4. **集中管理**: 统一升级、监控、安全策略
5. **长期收益**: 维护成本显著降低

**实施成本**: 约 2 天 (1 天 OneAuth + 0.5 天 Synnovator + 0.5 天测试)

**长期收益**:
- 每增加一个新产品,节省 1-2 天开发时间
- 升级和安全补丁节省 80% 时间
- 统一监控和审计

---

**文档维护**: OneAuth Architecture Team
**最后更新**: 2025-12-01
