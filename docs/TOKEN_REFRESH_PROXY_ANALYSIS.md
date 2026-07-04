# Token 刷新：Backend 代理 vs 直接调用 Hydra

**创建日期**: 2025-12-01
**版本**: v1.0.0

---

## 问题

在 OAuth2 Token 刷新时,Frontend 应该:
- **方案 A**: 通过 Backend 代理调用 Hydra
- **方案 B**: 直接调用 Hydra Token Endpoint

哪种更合理?

---

## 方案对比

### 方案 A: Backend 代理模式 (当前实现)

```
Frontend                Backend                 Hydra
   │                       │                      │
   │ POST /api/v2/auth/    │                      │
   │      oauth/refresh    │                      │
   │ {refresh_token}       │                      │
   │─────────────────────→ │                      │
   │                       │ POST /oauth2/token   │
   │                       │ grant_type=refresh   │
   │                       │ client_id=xxx        │
   │                       │ refresh_token=xxx    │
   │                       │─────────────────────→│
   │                       │                      │
   │                       │ ← access_token       │
   │                       │ ← refresh_token      │
   │ ← New Tokens          │                      │
```

**代码示例** (当前实现):
```javascript
// Frontend
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ refresh_token: refreshToken })
})
```

```elixir
# Backend
def oauth_refresh(conn, %{"refresh_token" => refresh_token}) do
  case HydraClient.refresh_token(refresh_token) do
    {:ok, token_response} ->
      json(conn, %{
        access_token: token_response["access_token"],
        refresh_token: token_response["refresh_token"],
        expires_in: token_response["expires_in"]
      })
  end
end
```

---

### 方案 B: 直接调用 Hydra

```
Frontend                                        Hydra
   │                                              │
   │ POST http://localhost:4444/oauth2/token     │
   │ grant_type=refresh_token                    │
   │ client_id=synnovator-web                    │
   │ refresh_token=xxx                           │
   │─────────────────────────────────────────────→│
   │                                              │
   │ ← access_token                               │
   │ ← refresh_token                              │
```

**代码示例**:
```javascript
// Frontend 直接调用
const params = new URLSearchParams({
  grant_type: 'refresh_token',
  refresh_token: refreshToken,
  client_id: 'synnovator-web'
})

const response = await fetch('http://localhost:4444/oauth2/token', {
  method: 'POST',
  headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
  body: params.toString()
})
```

---

## 详细对比分析

### 1. 架构一致性

#### Backend 代理 ✅

**优点**:
- ✅ **与 OAuth2 Callback 一致**
  ```
  登录: Frontend → Backend → Hydra
  刷新: Frontend → Backend → Hydra  (一致)
  ```
- ✅ **统一的 Token 来源**
  - 所有 token 都从 Backend API 返回
  - Frontend 无需知道 Hydra 地址
- ✅ **统一的错误处理**
  - Backend 可以统一处理 Hydra 错误
  - 统一的日志和监控

**代码一致性对比**:
```javascript
// ✅ 登录 - Backend 代理
  body: JSON.stringify({ code, code_verifier })
})

// ✅ 刷新 - Backend 代理 (一致!)
  body: JSON.stringify({ refresh_token })
})
```

#### 直接调用 ❌

**缺点**:
- ❌ **架构不一致**
  ```
  登录: Frontend → Backend → Hydra
  刷新: Frontend → Hydra  (不一致!)
  ```
- ❌ **Frontend 需要知道 Hydra 地址**
  - 硬编码 `http://localhost:4444`
  - 生产环境需要暴露 Hydra 到公网
- ❌ **错误处理不统一**
  - Hydra 错误格式与 Backend 不同

---

### 2. 安全性

#### Backend 代理 ✅

**优点**:

✅ **Hydra 不暴露到公网**
```
Frontend (公网)
    ↓
Backend (公网) ← 唯一对外接口
    ↓
Hydra (内网) ← 不对外暴露
```

✅ **集中的安全控制**
```elixir
# Backend 可以添加额外验证
def oauth_refresh(conn, %{"refresh_token" => refresh_token}) do
  # 1. ✅ 验证 IP 白名单
  # 2. ✅ 验证请求频率 (Rate Limiting)
  # 3. ✅ 记录审计日志
  # 4. ✅ 检测异常行为

  case HydraClient.refresh_token(refresh_token) do
    {:ok, token_response} -> ...
  end
end
```

✅ **Client Secret 保护** (如果需要)
```elixir
# Backend 可以安全地使用 Client Secret
def refresh_token(refresh_token) do
  body = %{
    grant_type: "refresh_token",
    refresh_token: refresh_token,
    client_id: @client_id,
    client_secret: @client_secret  # ✅ Frontend 无法获取
  }
end
```

✅ **灵活的 Token 管理**
```elixir
# Backend 可以选择性返回 token
def oauth_refresh(conn, params) do
  # 可以实施 Token Rotation
  # 可以注入额外的 claims
  # 可以实施黑名单机制
end
```

#### 直接调用 ❌

**缺点**:

❌ **必须暴露 Hydra 到公网**
```
Frontend (浏览器) → Internet → Hydra (4444端口)
                                  ↑
                            必须公网可访问
```

❌ **无法集中控制**
```javascript
// Frontend 直接调用,Backend 无法干预
fetch('https://hydra.example.com/oauth2/token', ...)
```

❌ **Client Secret 无法使用**
```javascript
// ❌ 如果需要 Client Secret,只能暴露在前端代码
const params = {
  client_id: 'synnovator-web',
  client_secret: 'xxx'  // ❌ 暴露在前端!
}
```

❌ **增加攻击面**
- Hydra 直接暴露到公网
- DDoS 风险增加
- 无法实施 IP 白名单

---

### 3. 灵活性与扩展性

#### Backend 代理 ✅

**优点**:

✅ **可以实施额外逻辑**
```elixir
def oauth_refresh(conn, %{"refresh_token" => refresh_token}) do
  with {:ok, token_response} <- HydraClient.refresh_token(refresh_token),
       # ✅ 可以添加自定义逻辑
       {:ok, user} <- load_user_from_token(token_response),
       :ok <- check_user_active(user),
       :ok <- update_user_stats(user) do

    json(conn, %{
      access_token: token_response["access_token"],
      refresh_token: token_response["refresh_token"],
      user: user  # ✅ 可以返回额外数据
    })
  end
end
```

✅ **支持 Multi-Hydra 部署**
```elixir
# Backend 可以路由到不同的 Hydra 实例
def oauth_refresh(conn, params) do
  hydra_url = select_hydra_instance()  # 负载均衡
  HydraClient.refresh_token(refresh_token, hydra_url)
end
```

✅ **支持 Token 格式转换**
```elixir
# 可以将 Hydra token 转换为内部 token 格式
def oauth_refresh(conn, params) do
  with {:ok, hydra_token} <- HydraClient.refresh_token(refresh_token) do
    # 转换为内部格式
    internal_token = convert_to_internal_format(hydra_token)
    json(conn, internal_token)
  end
end
```

✅ **支持迁移到其他 OAuth Provider**
```elixir
# 未来可以切换到 Keycloak/Auth0 而不影响 Frontend
def oauth_refresh(conn, params) do
  case get_oauth_provider() do
    :hydra -> HydraClient.refresh_token(refresh_token)
    :keycloak -> KeycloakClient.refresh_token(refresh_token)
    :auth0 -> Auth0Client.refresh_token(refresh_token)
  end
end
```

#### 直接调用 ❌

**缺点**:

❌ **完全依赖 Hydra**
```javascript
// Frontend 硬编码 Hydra URL
const HYDRA_URL = 'https://hydra.example.com'

// ❌ 如果要切换 Provider,必须修改 Frontend
```

❌ **无法添加业务逻辑**
```javascript
// Frontend 只能原样返回 Hydra 的响应
// 无法添加用户信息、统计等
```

❌ **难以实施高可用**
```javascript
// Frontend 只知道一个 Hydra URL
// 无法实施负载均衡或故障转移
```

---

### 4. 开发与调试

#### Backend 代理 ✅

**优点**:

✅ **统一的日志和监控**
```elixir
def oauth_refresh(conn, params) do
  Logger.info("Token refresh requested",
    user_id: get_user_id(refresh_token),
    ip: get_client_ip(conn)
  )

  case HydraClient.refresh_token(refresh_token) do
    {:ok, response} ->
      Logger.info("Token refresh successful")
    {:error, reason} ->
      Logger.error("Token refresh failed", reason: reason)
  end
end
```

✅ **统一的错误处理**
```elixir
# Backend 可以将 Hydra 错误转换为统一格式
def oauth_refresh(conn, params) do
  case HydraClient.refresh_token(refresh_token) do
    {:error, :invalid_token} ->
      ErrorHandler.build_error_response(conn, 2005, "无效的刷新令牌")
    {:error, :token_expired} ->
      ErrorHandler.build_error_response(conn, 2006, "刷新令牌已过期")
  end
end
```

✅ **便于调试**
```elixir
# Backend 可以添加详细的调试信息
Logger.debug("Refreshing token",
  refresh_token: String.slice(refresh_token, 0..10),
  hydra_url: @hydra_url,
  client_id: @client_id
)
```

#### 直接调用 ❌

**缺点**:

❌ **前后端日志分散**
```javascript
// Frontend 日志
console.log("Refreshing token...")

// Backend 不知道刷新发生
// 无法关联前后端日志
```

❌ **错误格式不统一**
```javascript
// Hydra 错误格式
{
  "error": "invalid_grant",
  "error_description": "..."
}

// Backend API 错误格式
{
  "code": 2005,
  "message": "...",
  "details": "..."
}

// ❌ Frontend 需要处理两种格式
```

---

### 5. 性能

#### Backend 代理

**中性** ⚖️

**额外开销**:
```
Frontend → Backend (5-10ms)
Backend → Hydra (5-10ms)
─────────────────────────
总延迟: 10-20ms
```

**优化手段**:
```elixir
# 1. Backend 可以缓存 Hydra 连接
# 2. Backend 可以批量处理刷新请求
# 3. Backend 可以预热连接池
```

**实际影响**:
- Token 刷新频率: 每 55 分钟 1 次
- 额外延迟: 10-20ms
- **用户感知**: 无 (后台刷新)

#### 直接调用

**稍快** ⬆️

**延迟**:
```
Frontend → Hydra (5-10ms)
─────────────────────────
总延迟: 5-10ms
```

**但是**:
- ❌ 需要暴露 Hydra 到公网 (CDN/负载均衡开销)
- ❌ CORS 预检请求开销
- ❌ 实际性能差异可能不明显

---

### 6. 部署与运维

#### Backend 代理 ✅

**优点**:

✅ **Hydra 内网部署**
```yaml
# docker-compose.yml
services:
  hydra:
    networks:
      - internal  # ✅ 仅内网访问
    # 不需要映射公网端口

  backend:
    networks:
      - internal
      - external  # 对外服务
    ports:
      - "4000:4000"
```

✅ **简化 CORS 配置**
```elixir
# Backend 只需配置一次 CORS
# Hydra 不需要配置 CORS
```

✅ **统一的域名管理**
```
用户访问: https://api.example.com
  └─ /api/v2/...

# ✅ 不需要额外的 Hydra 域名
```

✅ **统一的 SSL 证书**
```
只需要一个证书: api.example.com
不需要额外的证书: hydra.example.com
```

#### 直接调用 ❌

**缺点**:

❌ **Hydra 必须公网部署**
```yaml
# docker-compose.yml
services:
  hydra:
    networks:
      - external  # ❌ 必须对外
    ports:
      - "4444:4444"  # ❌ 暴露到公网
```

❌ **需要配置 Hydra CORS**
```yaml
# Hydra 配置
serve:
  public:
    cors:
      enabled: true
      allowed_origins:
        - https://app.example.com  # ❌ 需要配置
      allowed_methods:
        - POST
        - OPTIONS
```

❌ **需要额外域名和证书**
```
用户访问:
  - https://api.example.com  (Backend)
  - https://hydra.example.com  (Hydra)  # ❌ 额外成本

需要管理两个证书:
  - api.example.com
  - hydra.example.com
```

---

### 7. OAuth2 标准符合性

#### Backend 代理 ✅

**完全符合 RFC 6749**

RFC 6749 Section 1.1 定义的角色:
```
┌──────────────────────────────────────────────┐
│ Resource Owner (用户)                        │
└──────────────────────────────────────────────┘
                │
                ▼
┌──────────────────────────────────────────────┐
│ Client (Frontend)                            │
│  - 获取 authorization code                   │
│  - 通过 Backend 代理交换 token               │ ✅
│  - 通过 Backend 代理刷新 token               │ ✅
└──────────────────────────────────────────────┘
                │
                ▼
┌──────────────────────────────────────────────┐
│ Backend (Client-Side Component)              │
│  - 代理 Client 的敏感操作                    │ ✅
│  - 保护 Client Credentials                   │ ✅
└──────────────────────────────────────────────┘
                │
                ▼
┌──────────────────────────────────────────────┐
│ Authorization Server (Hydra)                 │
│  - 发放 token                                │
│  - 验证 token                                │
└──────────────────────────────────────────────┘
```

**RFC 6749 Section 10.4: Refresh Tokens**
> The authorization server MUST:
> - Require client authentication for confidential clients
> - Authenticate the client whenever possible

✅ Backend 代理允许实施 Client Authentication
❌ 直接调用无法使用 Client Secret

#### 直接调用 ⚖️

**符合标准,但安全性较低**

```
Frontend (Public Client)
    │
    └─ 直接调用 Hydra
           │
           └─ 无法使用 Client Secret
           └─ 只能依赖 PKCE (刷新时不适用)
```

**RFC 6749 Section 2.1: Client Types**
- Public Client: 无法安全存储 credentials
- Confidential Client: 可以安全存储 credentials

❌ Frontend 直接调用 = Public Client
✅ Backend 代理 = Confidential Client (更安全)

---

## 行业实践分析

### 主流 OAuth2 Provider 的推荐

#### Auth0 ✅ 推荐 Backend 代理

**文档**: [Token Storage Best Practices](https://auth0.com/docs/secure/tokens/token-storage)

> "For SPAs, it's recommended to use a backend proxy for token refresh to avoid exposing refresh tokens in the browser."

**架构**:
```
SPA → Backend (BFF) → Auth0
```

#### Google OAuth2 ✅ 推荐 Backend 代理

**文档**: [OAuth 2.0 for Web Server Applications](https://developers.google.com/identity/protocols/oauth2/web-server)

> "Your server exchanges the authorization code for tokens."

**架构**:
```
Frontend → Backend → Google OAuth2
```

#### Keycloak ⚖️ 两种都支持

**默认推荐**: Backend 代理 (confidential clients)
**备选**: 直接调用 (public clients with PKCE)

#### Ory Hydra (我们的选择) ⚖️ 两种都支持

**官方示例**:
- Reference Implementation: Backend 代理
- SPA Examples: 两种都有

---

## 综合评分

| 维度 | Backend 代理 | 直接调用 |
|------|-------------|---------|
| 架构一致性 | ⭐⭐⭐⭐⭐ | ⭐⭐ |
| 安全性 | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |
| 灵活性 | ⭐⭐⭐⭐⭐ | ⭐⭐ |
| 可扩展性 | ⭐⭐⭐⭐⭐ | ⭐⭐ |
| 开发调试 | ⭐⭐⭐⭐⭐ | ⭐⭐⭐ |
| 性能 | ⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| 运维复杂度 | ⭐⭐⭐⭐⭐ | ⭐⭐ |
| 符合标准 | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐ |
| **总分** | **39/40** | **23/40** |

---

## 结论与建议

### ✅ 强烈推荐：Backend 代理模式 (当前实现)

**核心理由**:

1. **与 OAuth2 Callback 保持架构一致**
   ```
   登录: Frontend → Backend → Hydra
   刷新: Frontend → Backend → Hydra  ✅ 一致!
   ```

2. **最高安全性**
   - Hydra 不暴露到公网
   - 可以使用 Client Secret
   - 集中安全控制

3. **最佳灵活性**
   - 可以添加业务逻辑
   - 支持 Provider 迁移
   - 统一错误处理

4. **最优运维**
   - 统一域名管理
   - 简化 SSL 证书
   - 统一日志监控

5. **性能差异可忽略**
   - 额外延迟: 10-20ms
   - 刷新频率: 每小时 1 次
   - 用户无感知

### 当前实现评估

✅ **完全正确的架构选择**

```javascript
// ✅ 当前实现 - Backend 代理
  method: 'POST',
  body: JSON.stringify({ refresh_token })
})
```

**无需修改!** 这正是最佳实践。

---

## 特殊场景分析

### 场景 1: 移动 App (Native Client)

**推荐**: 可以直接调用 Hydra

```
Mobile App (Native) → Hydra
```

**理由**:
- Native App 可以安全存储 credentials
- 不涉及浏览器 CORS 问题
- 可以使用操作系统的安全存储 (Keychain)

### 场景 2: Serverless/Jamstack

**推荐**: Backend 代理 (Serverless Functions)

```
Frontend → Serverless Function → Hydra
```

**理由**:
- Serverless Function 充当 Backend 角色
- 仍然避免暴露 Hydra
- 可以使用环境变量存储 credentials

### 场景 3: 纯静态站点 (无 Backend)

**只能**: 直接调用

```
Static Site → Hydra (Public)
```

**但建议**:
- 添加一个最小的 Backend (如 Cloudflare Workers)
- 或使用 BFF (Backend For Frontend) 模式

---

## 参考架构图

### ✅ 推荐架构 (当前实现)

```
┌─────────────────────────────────────────────────────────────┐
│ Internet                                                    │
│   │                                                         │
│   └─→ https://app.example.com (Frontend)                   │
│   └─→ https://api.example.com (Backend)                    │
│                                                             │
│   ❌ https://hydra.example.com (不暴露!)                    │
└─────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────────────┐
│ DMZ (Demilitarized Zone)                                    │
│                                                             │
│   ┌──────────────┐           ┌──────────────┐              │
│   │   Nginx      │           │   Backend    │              │
│   │   (Reverse   │──────────→│   (Phoenix)  │              │
│   │    Proxy)    │           │              │              │
│   └──────────────┘           └──────────────┘              │
│         ▲                            │                      │
└─────────│────────────────────────────│──────────────────────┘
          │                            │
          │                            ▼
┌─────────│────────────────────────────────────────────────────┐
│         │         Internal Network                           │
│         │                                                     │
│         │                     ┌──────────────┐               │
│         └─────────────────────│   Hydra      │               │
│                               │   (:4444)    │               │
│                               └──────────────┘               │
│                                      │                       │
│                               ┌──────────────┐               │
│                               │  PostgreSQL  │               │
│                               └──────────────┘               │
└─────────────────────────────────────────────────────────────┘
```

**关键点**:
- ✅ Hydra 仅在内网
- ✅ Backend 在 DMZ
- ✅ 用户只访问 Backend
- ✅ 统一的安全边界

---

## 最终建议

### 对于您的项目 (Synnovator)

✅ **保持当前实现** - Backend 代理模式

**理由**:
1. 与 OAuth2 Callback 架构一致
2. 最高安全性
3. 最佳灵活性
4. 行业最佳实践
5. 性能差异可忽略

### 无需修改代码

当前实现已经是最佳方案:
```javascript
// ✅ 正确的实现
refreshAccessToken(refreshToken) {
    body: JSON.stringify({ refresh_token: refreshToken })
  })
}
```

### 文档建议

在文档中明确说明:
1. 为什么选择 Backend 代理
2. 与直接调用的对比
3. 安全性优势

---

**文档维护**: OneAuth Architecture Team
**最后更新**: 2025-12-01
**决策状态**: ✅ 已确认 - Backend 代理模式
