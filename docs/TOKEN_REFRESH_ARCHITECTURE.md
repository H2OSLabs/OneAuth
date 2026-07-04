# OAuth2 Token 刷新架构设计分析

**创建日期**: 2025-12-01
**版本**: v1.0.0

---

## 问题背景

在 OAuth2 + PKCE 架构中,**Token 过期处理应该由 Frontend 处理还是 Backend 处理?**

这是一个关键的架构设计问题,直接影响系统的安全性、用户体验和维护成本。

---

## 当前实现分析

### 当前架构

```
┌─────────────────────────────────────────────────────────────────┐
│                         Frontend (React)                        │
│  • 检测 Token 过期 (401 + code: 2002)                           │
│  • 重试原始请求                                                  │
│  • 管理 access_token 和 refresh_token (localStorage)            │
└─────────────────────────────────────────────────────────────────┘
                              │
                              │ { refresh_token }
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Backend (Elixir/Phoenix)                     │
│  • 接收 refresh_token                                           │
│  • 调用 Hydra Token Endpoint                                    │
│  • 返回新的 access_token + refresh_token                        │
│  • ✅ 不主动刷新,只响应刷新请求                                  │
└─────────────────────────────────────────────────────────────────┘
                              │
                              │ POST /oauth2/token
                              │ grant_type=refresh_token
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Hydra (OAuth2 Server)                       │
│  • 验证 refresh_token                                           │
│  • 生成新的 access_token                                        │
│  • 可选：返回新的 refresh_token (rotation)                      │
└─────────────────────────────────────────────────────────────────┘
```

### 当前实现特点

1. **Frontend 主动刷新**:
   - Frontend 检测 401 错误 (code: 2002)
   - Frontend 调用 Backend 刷新 API
   - Frontend 管理 token 生命周期

2. **Backend 被动响应**:
   - Backend 不主动刷新 token
   - Backend 在每次请求时验证 token (Introspection)

---

## 三种架构方案对比

### 方案 A: Frontend 主动刷新 (当前实现)

#### 架构图

```
Frontend                Backend                 Hydra
   │                       │                      │
   │ API Request           │                      │
   │─────────────────────→ │                      │
   │                       │ Introspect Token     │
   │                       │─────────────────────→│
   │                       │ ← Token Expired      │
   │ ← 401 (code: 2002)    │                      │
   │                       │                      │
   │ POST /oauth/refresh   │                      │
   │─────────────────────→ │                      │
   │                       │ POST /oauth2/token   │
   │                       │─────────────────────→│
   │                       │ ← New Tokens         │
   │ ← New Tokens          │                      │
   │                       │                      │
   │ Retry Original Request│                      │
   │─────────────────────→ │                      │
   │ ← Success             │                      │
```

#### 优点

✅ **清晰的职责分离**
   - Frontend: Token 管理,用户体验
   - Backend: 业务逻辑,Token 代理

✅ **符合 OAuth2 最佳实践**
   - RFC 6749 规定 Client 负责 Token 刷新
   - Frontend 是 OAuth2 Client

✅ **灵活的用户体验控制**
   - Frontend 可以决定何时刷新
   - 可以实现预防性刷新 (提前 5 分钟)
   - 可以在后台静默刷新

✅ **减少 Backend 复杂度**
   - Backend 不需要管理 Token 状态
   - Backend 只需提供刷新 API
   - 无状态设计,易于扩展

✅ **性能优势**
   - 只在需要时刷新
   - 避免每次请求都检查是否需要刷新
   - Frontend 可以批量处理刷新 (防并发)

#### 缺点

❌ **安全性考虑**
   - refresh_token 存储在 localStorage (XSS 风险)
   - Frontend 代码可被查看

❌ **需要 Frontend 正确实现**
   - 需要处理并发刷新
   - 需要处理刷新失败
   - 增加 Frontend 复杂度

---

### 方案 B: Backend 主动刷新 (自动代理)

#### 架构图

```
Frontend                Backend                 Hydra
   │                       │                      │
   │ API Request           │                      │
   │─────────────────────→ │                      │
   │                       │ Introspect Token     │
   │                       │─────────────────────→│
   │                       │ ← Token Expired      │
   │                       │                      │
   │                       │ Auto Refresh         │
   │                       │─────────────────────→│
   │                       │ ← New Tokens         │
   │                       │                      │
   │                       │ Process Request      │
   │ ← Success + New Token │                      │
```

#### 优点

✅ **对 Frontend 透明**
   - Frontend 无需知道刷新逻辑
   - 简化 Frontend 实现

✅ **集中管理**
   - Backend 统一处理刷新
   - 便于监控和日志

#### 缺点

❌ **违反 OAuth2 职责分离**
   - Backend 不是 OAuth2 Client
   - 混淆了 Resource Server 和 Client 角色

❌ **需要 Backend 存储 refresh_token**
   - 需要 Session 或数据库存储
   - 增加状态管理复杂度
   - 影响水平扩展

❌ **性能开销**
   - 每次请求都需要检查是否需要刷新
   - 增加请求延迟

❌ **无法预防性刷新**
   - 只能在 token 过期后刷新
   - 用户会感知到延迟

---

### 方案 C: 混合模式 (Backend 辅助)

#### 架构图

```
Frontend                Backend                 Hydra
   │                       │                      │
   │ 1. 主动刷新 (定时)     │                      │
   │─────────────────────→ │                      │
   │ ← New Tokens          │                      │
   │                       │                      │
   │ 2. 被动刷新 (过期时)   │                      │
   │ API Request           │                      │
   │─────────────────────→ │                      │
   │                       │ Token Expired        │
   │                       │ Auto Refresh (可选)  │
   │ ← 401 or Auto Success │                      │
```

#### 优点

✅ **最佳用户体验**
   - 预防性刷新 + 自动降级

✅ **灵活性**
   - 可以配置刷新策略

#### 缺点

❌ **复杂度高**
   - 需要维护两套刷新逻辑
   - 容易出现竞态条件

---

## 推荐方案

### ✅ 推荐：方案 A (Frontend 主动刷新)

**理由**:

1. **符合 OAuth2 RFC 6749 标准**
   - Section 1.5: Refresh Token 由 Client 使用
   - Section 6: Refreshing an Access Token 流程

2. **清晰的架构边界**
   ```
   Frontend (OAuth2 Client)
     ├─ Token 获取 (Authorization Code Flow)
     ├─ Token 存储 (localStorage/sessionStorage)
     ├─ Token 刷新 (Refresh Token Grant)
     └─ Token 使用 (Bearer Token)

   Backend (Resource Server)
     ├─ Token 验证 (Introspection)
     ├─ 资源保护
     └─ 业务逻辑
   ```

3. **安全性可控**
   - 可以使用 HttpOnly Cookie (更安全的替代方案)
   - 可以实现 Token Rotation
   - 可以设置短过期时间

4. **性能最优**
   - 预防性刷新 (过期前 5 分钟)
   - 避免用户感知延迟
   - 减少 Backend 压力

5. **行业最佳实践**
   - Google OAuth2: Client 负责刷新
   - GitHub OAuth2: Client 负责刷新
   - Auth0: Client 负责刷新

---

## 安全性增强建议

### 当前安全风险

1. **refresh_token 存储在 localStorage**
   - XSS 攻击可以窃取 token
   - 恶意脚本可以读取

2. **没有 Token Rotation**
   - refresh_token 长期有效
   - 被盗后难以检测

### 推荐改进

#### 改进 1: 使用 HttpOnly Cookie 存储 refresh_token

**Frontend 改进**:
```javascript
// ❌ 当前实现
localStorage.setItem('syntrust_refresh_token', data.refresh_token)

// ✅ 改进实现
// Backend 设置 HttpOnly Cookie,Frontend 无需存储
```

**Backend 改进**:
```elixir
def oauth_callback(conn, params) do
  # ... 交换 token

  conn
  |> put_resp_cookie("refresh_token", refresh_token,
    http_only: true,
    secure: true,
    same_site: "Lax",
    max_age: 60 * 60 * 24 * 30  # 30 天
  )
  |> json(%{
    access_token: access_token,
    expires_in: expires_in,
    # ❌ 不返回 refresh_token 给 Frontend
  })
end
```

**刷新 API 改进**:
```elixir
def oauth_refresh(conn, _params) do
  # ✅ 从 Cookie 读取 refresh_token
  refresh_token = conn.cookies["refresh_token"]

  case HydraClient.refresh_token(refresh_token) do
    {:ok, token_response} ->
      # 更新 Cookie
      conn
      |> put_resp_cookie("refresh_token", token_response["refresh_token"],
        http_only: true,
        secure: true
      )
      |> json(%{
        access_token: token_response["access_token"],
        expires_in: token_response["expires_in"]
      })
  end
end
```

**优点**:
- ✅ XSS 无法读取 refresh_token
- ✅ 自动随请求发送
- ✅ Backend 控制过期时间

**缺点**:
- ❌ 需要配置 CORS credentials
- ❌ 跨域场景复杂

---

#### 改进 2: Token Rotation (刷新时更新 refresh_token)

**Hydra 配置**:
```yaml
# hydra/hydra.yml
oauth2:
  refresh_token_rotation:
    enabled: true  # ✅ 启用 Refresh Token Rotation
```

**工作流程**:
```
1. 用户登录 → 获得 refresh_token_v1
2. 刷新 Token → 获得 refresh_token_v2 (v1 失效)
3. 再次刷新 → 获得 refresh_token_v3 (v2 失效)
...
```

**优点**:
- ✅ 泄漏的 refresh_token 只能用一次
- ✅ 可以检测 Token 被盗 (重放攻击)

---

#### 改进 3: 短过期时间 + 频繁刷新

**当前配置**:
```
access_token 有效期: 1 小时
refresh_token 有效期: 30 天
```

**推荐配置**:
```
access_token 有效期: 15 分钟
refresh_token 有效期: 7 天
预防性刷新: 过期前 3 分钟
```

**优点**:
- ✅ 减少 access_token 泄漏风险窗口
- ✅ 强制定期刷新
- ✅ 用户无感知 (自动刷新)

---

## 实施建议

### 短期 (保持当前方案 A)

✅ **当前实现已经是正确的架构**
   - Frontend 主动刷新
   - Backend 提供刷新 API
   - 符合 OAuth2 标准

✅ **需要修复的问题** (已在本次修复中完成)
   - ✅ 刷新 API 使用 Backend 代理 (已修复)
   - ✅ 自动重试机制 (已实现)
   - ✅ 防并发刷新 (已实现)
   - ✅ 预防性刷新 (已实现)

### 中期 (安全性增强)

🔄 **推荐实施 HttpOnly Cookie**
   1. Backend 设置 refresh_token Cookie
   2. Frontend 刷新时自动携带 Cookie
   3. Backend 从 Cookie 读取 refresh_token

🔄 **启用 Token Rotation**
   1. Hydra 配置开启 rotation
   2. Backend 每次返回新 refresh_token
   3. 旧 refresh_token 自动失效

### 长期 (最佳实践)

🔄 **考虑 BFF (Backend For Frontend) 模式**
   ```
   Frontend → BFF → Backend APIs
               ↓
             Hydra
   ```
   - BFF 管理所有 OAuth2 流程
   - Frontend 只与 BFF 通信
   - 最高安全性

---

## 结论

### 当前架构评估

| 维度 | 评分 | 说明 |
|------|------|------|
| 符合标准 | ⭐⭐⭐⭐⭐ | 完全符合 OAuth2 RFC 6749 |
| 架构清晰 | ⭐⭐⭐⭐⭐ | 职责分离明确 |
| 性能 | ⭐⭐⭐⭐⭐ | 预防性刷新,无延迟 |
| 安全性 | ⭐⭐⭐ | localStorage 有 XSS 风险 |
| 用户体验 | ⭐⭐⭐⭐⭐ | 自动刷新,无感知 |
| 可维护性 | ⭐⭐⭐⭐ | Frontend 逻辑稍复杂 |

**总分**: 27/30 (90%)

### 最终建议

✅ **保持当前 Frontend 主动刷新架构**
   - 这是正确的设计
   - 符合行业标准
   - 性能和体验最优

🔄 **短期内实施安全增强**
   - 实施 HttpOnly Cookie 存储 refresh_token
   - 启用 Hydra Token Rotation
   - 缩短 access_token 有效期

📝 **更新文档**
   - 记录架构决策
   - 说明安全最佳实践
   - 提供迁移指南

---

## 参考资料

- [RFC 6749: OAuth 2.0](https://datatracker.ietf.org/doc/html/rfc6749)
- [RFC 7636: PKCE](https://datatracker.ietf.org/doc/html/rfc7636)
- [OAuth 2.0 Security Best Practices](https://datatracker.ietf.org/doc/html/draft-ietf-oauth-security-topics)
- [Auth0: Token Storage](https://auth0.com/docs/secure/security-guidance/data-security/token-storage)

---

**文档维护**: OneAuth Architecture Team
**最后更新**: 2025-12-01
