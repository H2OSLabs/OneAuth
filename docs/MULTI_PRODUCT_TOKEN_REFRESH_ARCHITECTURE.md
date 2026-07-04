# 多产品架构下的 Token 刷新设计

**创建日期**: 2025-12-01
**版本**: v1.0.0
**架构**: OneAuth 统一认证中心 + 多产品

---

## 架构背景

### 当前架构定位

```
┌─────────────────────────────────────────────────────────────────┐
│                     OneAuth 认证中心                             │
│  • 统一注册/登录                                                 │
│  • OAuth2 Authorization Server (Hydra)                         │
│  • Identity Management (Kratos)                                │
│  • 为所有产品提供认证服务                                         │
└─────────────────────────────────────────────────────────────────┘
                            │
              ┌─────────────┼─────────────┬─────────────┐
              ▼             ▼             ▼             ▼
      ┌──────────┐   ┌──────────┐  ┌──────────┐  ┌──────────┐
      │Synnovator│   │ Product2 │  │ Product3 │  │ Product4 │
      │  (产品1)  │   │  (产品2)  │  │  (产品3)  │  │  (产品4)  │
      └──────────┘   └──────────┘  └──────────┘  └──────────┘
```

### 产品分类

**产品 1: Synnovator** (当前)
- Frontend: React SPA
- Backend: Elixir/Phoenix
- OAuth2 Client ID: `synnovator-web`

**产品 2-N: 未来产品**
- 可能是不同技术栈
- 可能有独立的 Backend
- 可能是纯前端应用

---

## 关键问题重新审视

### 核心问题

在多产品架构下,Token 刷新应该:
1. **由各产品 Backend 代理?**
2. **由 OneAuth 统一提供刷新服务?**
3. **Frontend 直接调用 Hydra?**

---

## 方案对比 (多产品视角)

### 方案 A: 各产品 Backend 独立代理 (当前 Synnovator 实现)

```
┌──────────────────────────────────────────────────────────────┐
│                      OneAuth                                 │
│  ┌────────┐                                                  │
│  │ Hydra  │ ← 不对外暴露                                      │
│  └────────┘                                                  │
└──────────────────────────────────────────────────────────────┘
         ▲              ▲              ▲              ▲
         │              │              │              │
    ┌────┴───┐     ┌────┴───┐     ┌────┴───┐     ┌────┴───┐
    │Backend │     │Backend │     │Backend │     │Backend │
    │   1    │     │   2    │     │   3    │     │   4    │
    └────────┘     └────────┘     └────────┘     └────────┘
         ▲              ▲              ▲              ▲
         │              │              │              │
    ┌────┴───┐     ┌────┴───┐     ┌────┴───┐     ┌────┴───┐
    │Frontend│     │Frontend│     │Frontend│     │Frontend│
    │   1    │     │   2    │     │   3    │     │   4    │
    └────────┘     └────────┘     └────────┘     └────────┘
```

**实现**:
```javascript
// Synnovator Frontend
  → Synnovator Backend
    → Hydra

// Product2 Frontend
  → Product2 Backend
    → Hydra
```

**优点**:
- ✅ 各产品完全独立
- ✅ Backend 可以添加产品特定逻辑
- ✅ 符合微服务架构

**缺点**:
- ❌ 每个产品都要实现刷新逻辑 (重复代码)
- ❌ Hydra 需要对所有产品 Backend 开放
- ❌ 维护成本高 (N 个产品 = N 套代码)

---

### 方案 B: OneAuth 统一刷新服务 (推荐)

```
┌──────────────────────────────────────────────────────────────┐
│                      OneAuth                                 │
│  ┌────────┐              ┌──────────────┐                    │
│  │ Hydra  │ ←───────────│ OneAuth API  │                    │
│  │(内网)   │              │ /oauth/refresh│ ← 唯一对外接口   │
│  └────────┘              └──────────────┘                    │
└──────────────────────────────────┬───────────────────────────┘
                                   │
                    ┌──────────────┼──────────────┬─────────────┐
                    ▼              ▼              ▼             ▼
    ┌──────────────────┐  ┌──────────────┐  ┌──────────────┐ ┌──────────────┐
    │   Synnovator     │  │  Product2    │  │  Product3    │ │  Product4    │
    │                  │  │              │  │              │ │              │
    │ Frontend + Backend│  │ Frontend     │  │ Frontend +   │ │ Pure Frontend│
    │                  │  │ (No Backend) │  │   Backend    │ │ (Serverless) │
    └──────────────────┘  └──────────────┘  └──────────────┘ └──────────────┘
```

**实现**:

```javascript
// 所有产品 Frontend 统一调用
fetch('https://oneauth.example.com/api/oauth/refresh', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ refresh_token })
})
```

**OneAuth API**:
```elixir
# lib/oneauth_web/controllers/oauth_controller.ex
defmodule OneAuthWeb.OAuthController do
  @moduledoc """
  统一 OAuth2 刷新服务
  服务所有产品的 Token 刷新请求
  """

  def refresh(conn, %{"refresh_token" => refresh_token}) do
    # 1. ✅ 验证请求来源 (CORS)
    # 2. ✅ Rate Limiting (防滥用)
    # 3. ✅ 调用 Hydra 刷新 Token
    # 4. ✅ 审计日志

    case HydraClient.refresh_token(refresh_token) do
      {:ok, token_response} ->
        json(conn, %{
          access_token: token_response["access_token"],
          refresh_token: token_response["refresh_token"],
          expires_in: token_response["expires_in"],
          token_type: "Bearer"
        })

      {:error, reason} ->
        ErrorHandler.handle_oauth_error(conn, reason)
    end
  end
end
```

**路由配置**:
```elixir
# lib/oneauth_web/router.ex
scope "/api/oauth", OneAuthWeb do
  pipe_through :api

  # ✅ 统一的刷新端点,服务所有产品
  post "/refresh", OAuthController, :refresh
end
```

**CORS 配置**:
```elixir
# lib/oneauth_web/endpoint.ex
plug Corsica,
  origins: [
    "https://synnovator.example.com",   # 产品1
    "https://product2.example.com",     # 产品2
    "https://product3.example.com",     # 产品3
    ~r/https:\/\/.*\.example\.com$/     # 所有子域名
  ],
  allow_headers: ["content-type", "authorization"],
  allow_methods: ["POST"]
```

**优点**:
- ✅ **统一管理**: 所有产品使用同一个刷新服务
- ✅ **零重复代码**: 每个产品 Frontend 调用同一个 API
- ✅ **支持无 Backend 产品**: Pure Frontend 应用可直接调用
- ✅ **集中安全控制**: OneAuth 统一实施安全策略
- ✅ **易于升级**: 只需更新 OneAuth,所有产品受益
- ✅ **统一监控**: 所有刷新请求集中记录
- ✅ **Hydra 完全内网**: 只有 OneAuth 能访问

**缺点**:
- ⚠️ OneAuth 成为单点 (可通过高可用解决)
- ⚠️ 需要配置 CORS (但只需配置一次)

---

### 方案 C: Frontend 直接调用 Hydra

```
┌──────────────────────────────────────────────────────────────┐
│                      OneAuth                                 │
│  ┌────────┐                                                  │
│  │ Hydra  │ ← 必须暴露到公网 ❌                               │
│  └────────┘                                                  │
└───────┬──────────────────────────────────────────────────────┘
        │
        └────┬────────────┬────────────┬─────────────┐
             ▼            ▼            ▼             ▼
        Frontend1     Frontend2    Frontend3    Frontend4
```

**优点**:
- ✅ 最简单 (每个产品独立)

**缺点**:
- ❌ **Hydra 必须暴露到公网** (严重安全问题)
- ❌ 每个产品都要实现刷新逻辑
- ❌ 无法集中控制
- ❌ 增加攻击面

---

## 详细对比 (多产品视角)

### 1. 代码复用性

#### 方案 A: 各产品 Backend 代理

```elixir
# ❌ Synnovator Backend
def oauth_refresh(conn, params) do
  HydraClient.refresh_token(...)
end

# ❌ Product2 Backend (重复代码!)
def oauth_refresh(conn, params) do
  HydraClient.refresh_token(...)  # 完全相同!
end

# ❌ Product3 Backend (重复代码!)
def oauth_refresh(conn, params) do
  HydraClient.refresh_token(...)  # 完全相同!
end
```

**问题**:
- 每个产品都要实现 `HydraClient`
- 每个产品都要处理相同的错误
- 维护成本: O(N) (N = 产品数量)

#### 方案 B: OneAuth 统一服务

```elixir
# ✅ OneAuth (唯一实现)
def refresh(conn, params) do
  HydraClient.refresh_token(...)
end
```

```javascript
// ✅ 所有产品 Frontend (统一调用)
const refreshToken = async (token) => {
  return fetch('https://oneauth.example.com/api/oauth/refresh', {
    body: JSON.stringify({ refresh_token: token })
  })
}
```

**优势**:
- 只需实现一次
- 所有产品受益
- 维护成本: O(1)

---

### 2. 新产品接入成本

#### 方案 A: 各产品 Backend 代理

**新产品接入步骤**:
1. ❌ 实现 Backend 刷新 API
2. ❌ 实现 HydraClient
3. ❌ 配置 Hydra 访问权限
4. ❌ 实现错误处理
5. ❌ 实现日志记录
6. ❌ 编写测试

**开发时间**: 1-2 天

#### 方案 B: OneAuth 统一服务

**新产品接入步骤**:
1. ✅ 在 Frontend 调用 OneAuth API (5 分钟)
2. ✅ 配置 CORS (OneAuth 团队添加域名)

**开发时间**: 10 分钟

---

### 3. 纯前端产品支持

#### 场景: Product4 是纯静态站点

**方案 A**: ❌ 无法支持
```
Product4 (Pure Frontend, 无 Backend)
  ↓
  ❌ 需要 Backend 才能代理刷新
  ❌ 必须额外搭建 Backend 或 Serverless
```

**方案 B**: ✅ 完美支持
```
Product4 (Pure Frontend)
  ↓
  ✅ 直接调用 OneAuth 刷新 API
  ✅ 无需任何 Backend
```

---

### 4. 安全性对比

#### 方案 A: 各产品 Backend 代理

```
Hydra (内网)
  ↑
  ├─ Product1 Backend (需要访问权限)
  ├─ Product2 Backend (需要访问权限)
  ├─ Product3 Backend (需要访问权限)
  └─ Product4 Backend (需要访问权限)
```

**问题**:
- Hydra 需要对 N 个 Backend 开放
- N 个潜在安全漏洞点
- 难以实施统一安全策略

#### 方案 B: OneAuth 统一服务

```
Hydra (内网)
  ↑
  └─ OneAuth (唯一访问点)
       ↑
       └─ 统一 CORS、Rate Limiting、审计
```

**优势**:
- Hydra 只对 OneAuth 开放
- 单一安全边界
- 集中安全控制

---

### 5. 监控与审计

#### 方案 A: 各产品 Backend 代理

**监控**:
- 需要监控 N 个 Backend
- 日志分散在多个系统
- 难以统计全局刷新量

**审计日志**:
```
Product1 Backend: User X refreshed at 10:00
Product2 Backend: User Y refreshed at 10:05
Product3 Backend: User Z refreshed at 10:10
```
❌ 日志分散,难以关联

#### 方案 B: OneAuth 统一服务

**监控**:
- 单一监控点
- 全局统计一目了然

**审计日志**:
```
OneAuth: User X (product: synnovator) refreshed at 10:00
OneAuth: User Y (product: product2) refreshed at 10:05
OneAuth: User Z (product: product3) refreshed at 10:10
```
✅ 集中日志,易于分析

---

### 6. 升级与维护

#### 场景: Hydra API 升级

**方案 A**: ❌ 每个产品都要更新
```bash
# 需要更新 N 次
git clone product1 && update hydra_client.ex
git clone product2 && update hydra_client.ex
git clone product3 && update hydra_client.ex
git clone product4 && update hydra_client.ex
```

**方案 B**: ✅ 只需更新 OneAuth
```bash
# 只需更新 1 次
cd oneauth && update hydra_client.ex
# 所有产品自动受益,无需任何修改
```

---

## 推荐架构 (多产品场景)

### ✅ 方案 B: OneAuth 统一刷新服务

### 架构图

```
┌──────────────────────────────────────────────────────────────────────┐
│                          OneAuth 认证中心                             │
│                                                                      │
│  ┌──────────────┐        ┌────────────────────────────────┐         │
│  │   Hydra      │ ◀──────│  OneAuth API                   │         │
│  │  (OAuth2)    │        │                                │         │
│  │  内网部署     │        │  POST /api/oauth/refresh       │         │
│  │  仅 OneAuth   │        │  • CORS 配置                   │         │
│  │  可访问       │        │  • Rate Limiting               │         │
│  └──────────────┘        │  • 审计日志                     │         │
│                          │  • 统一错误处理                  │         │
│                          └────────────────────────────────┘         │
└────────────────────────────────────┬─────────────────────────────────┘
                                     │ HTTPS (Public)
                      ┌──────────────┼──────────────┬──────────────┐
                      ▼              ▼              ▼              ▼
          ┌─────────────────┐ ┌─────────────┐ ┌─────────────┐ ┌──────────┐
          │  Synnovator     │ │  Product2   │ │  Product3   │ │ Product4 │
          │                 │ │             │ │             │ │          │
          │  Frontend       │ │  Frontend   │ │  Frontend   │ │ Frontend │
          │    +            │ │   (Pure)    │ │    +        │ │  (Pure)  │
          │  Backend        │ │             │ │  Backend    │ │          │
          │                 │ │             │ │             │ │          │
          │ (Elixir)        │ │ (静态站点)   │ │ (Go)        │ │(Jamstack)│
          └─────────────────┘ └─────────────┘ └─────────────┘ └──────────┘
```

### 实现细节

#### OneAuth 端点

```elixir
# lib/oneauth_web/controllers/api/oauth_controller.ex
defmodule OneAuthWeb.Api.OAuthController do
  use OneAuthWeb, :controller
  alias OneAuth.Services.HydraClient
  require Logger

  @doc """
  统一 Token 刷新服务
  服务所有产品的刷新请求
  """
  def refresh(conn, %{"refresh_token" => refresh_token, "client_id" => client_id}) do
    Logger.info("Token refresh request",
      client_id: client_id,
      origin: get_req_header(conn, "origin") |> List.first(),
      ip: get_client_ip(conn)
    )

    with :ok <- validate_rate_limit(conn),
         {:ok, token_response} <- HydraClient.refresh_token(refresh_token, client_id) do

      Logger.info("Token refresh successful", client_id: client_id)

      json(conn, %{
        access_token: token_response["access_token"],
        refresh_token: token_response["refresh_token"],
        expires_in: token_response["expires_in"],
        token_type: "Bearer"
      })
    else
      {:error, :rate_limit_exceeded} ->
        conn
        |> put_status(:too_many_requests)
        |> json(%{error: "Rate limit exceeded"})

      {:error, reason} ->
        Logger.error("Token refresh failed", reason: reason, client_id: client_id)

        conn
        |> put_status(:unauthorized)
        |> json(%{error: "Token refresh failed"})
    end
  end

  defp validate_rate_limit(conn) do
    # 实施 Rate Limiting
    # 例如: 每个 IP 每分钟最多 10 次刷新
    :ok
  end

  defp get_client_ip(conn) do
    case get_req_header(conn, "x-forwarded-for") do
      [ip | _] -> ip
      _ -> to_string(conn.remote_ip)
    end
  end
end
```

#### 路由配置

```elixir
# lib/oneauth_web/router.ex
scope "/api/oauth", OneAuthWeb.Api do
  pipe_through [:api, :cors]

  # ✅ 统一刷新端点
  post "/refresh", OAuthController, :refresh
end
```

#### CORS 配置

```elixir
# lib/oneauth_web/endpoint.ex
plug Corsica,
  origins: [
    # 生产环境域名
    "https://synnovator.example.com",
    "https://product2.example.com",
    "https://product3.example.com",

    # 开发环境
    ~r/^http:\/\/localhost:\d+$/,

    # 支持所有子域名
    ~r/^https:\/\/.*\.example\.com$/
  ],
  allow_credentials: true,
  allow_headers: ["content-type", "authorization"],
  allow_methods: ["POST", "OPTIONS"]
```

#### 产品 Frontend 统一实现

```javascript
// 所有产品统一的刷新实现
export async function refreshAccessToken(refreshToken, clientId) {
  const response = await fetch('https://oneauth.example.com/api/oauth/refresh', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    credentials: 'include',
    body: JSON.stringify({
      refresh_token: refreshToken,
      client_id: clientId  // 'synnovator-web', 'product2-web', etc.
    })
  })

  if (!response.ok) {
    throw new Error('Token refresh failed')
  }

  return response.json()
}
```

---

## 迁移方案

### 从当前架构 (方案 A) 迁移到推荐架构 (方案 B)

#### Step 1: OneAuth 实现统一刷新 API

```bash
cd one-auth
# 创建 OAuth Controller
mix phx.gen.context OAuth Token
# 实现刷新端点
```

#### Step 2: 配置 CORS

```elixir
# lib/oneauth_web/endpoint.ex
plug Corsica, origins: [
  "http://localhost:3000",  # Synnovator 开发环境
  "https://synnovator.example.com"  # 生产环境
]
```

#### Step 3: Synnovator Frontend 切换

```javascript
// ❌ 旧实现 (Backend 代理)
  body: JSON.stringify({ refresh_token })
})

// ✅ 新实现 (OneAuth 统一服务)
const response = await fetch('http://localhost:8080/api/oauth/refresh', {
  body: JSON.stringify({
    refresh_token,
    client_id: 'synnovator-web'
  })
})
```

#### Step 4: 测试验证

```bash
# 测试刷新功能
curl -X POST http://localhost:8080/api/oauth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"xxx","client_id":"synnovator-web"}'
```

#### Step 5: 移除 Synnovator Backend 刷新代码

```bash
cd synnovator-collection/backend
```

---

## 最终建议

### ✅ 强烈推荐: OneAuth 统一刷新服务 (方案 B)

**核心理由**:

1. **符合统一认证中心定位**
   - OneAuth 作为认证中心,应该提供完整的认证服务
   - Token 刷新是认证服务的一部分

2. **零重复代码**
   - 只需在 OneAuth 实现一次
   - 所有产品受益

3. **支持所有产品类型**
   - 有 Backend 的产品 ✅
   - 纯前端产品 ✅
   - Serverless 产品 ✅

4. **最佳安全性**
   - Hydra 完全内网
   - 单一安全边界
   - 集中控制

5. **最低维护成本**
   - 统一升级
   - 统一监控
   - 统一审计

### 实施建议

1. **短期** (保持当前 Synnovator 实现)
   - 当前 Backend 代理模式可以继续使用
   - 等 OneAuth 实现统一服务后再迁移

2. **中期** (实施 OneAuth 统一服务)
   - OneAuth 添加 `/api/oauth/refresh` 端点
   - Synnovator 切换到 OneAuth API
   - 移除 Synnovator Backend 刷新代码

3. **长期** (所有新产品使用统一服务)
   - 新产品直接调用 OneAuth
   - 无需实现任何 Backend 刷新逻辑

---

**文档维护**: OneAuth Architecture Team
**最后更新**: 2025-12-01
**架构决策**: ✅ OneAuth 统一刷新服务 (多产品场景)
