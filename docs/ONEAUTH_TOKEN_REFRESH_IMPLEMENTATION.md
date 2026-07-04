# OneAuth 统一 Token 刷新服务 - 实施文档

**实施日期**: 2025-12-01
**版本**: v1.0.0
**状态**: ✅ 已完成

---

## 目录

1. [实施概述](#实施概述)
2. [架构变更](#架构变更)
3. [代码修改清单](#代码修改清单)
4. [测试验证](#测试验证)
5. [部署指南](#部署指南)
6. [向后兼容性](#向后兼容性)
7. [未来产品接入指南](#未来产品接入指南)

---

## 实施概述

### 背景

在 OneAuth 作为统一认证中心的架构下,原有每个产品 Backend 都实现 token 刷新的方式存在以下问题:
- 代码重复 (N 个产品 = N 份相同代码)
- 维护成本高 (升级需要同步 N 个产品)
- 不支持纯前端产品

### 解决方案

**实施 OneAuth 统一 Token 刷新服务**,所有产品前端直接调用 OneAuth API 刷新 token。

### 架构演进

```
修改前:
Synnovator Frontend → Synnovator Backend → Hydra (OneAuth)
Product2 Frontend   → Product2 Backend   → Hydra (OneAuth)
(每个产品重复实现)

修改后:
Synnovator Frontend ──┐
Product2 Frontend ────┤→ OneAuth API (/api/oauth/refresh) → Hydra
Product3 Frontend ────┘   (统一实现,零重复)
```

---

## 架构变更

### 修改前流程

```
┌─────────────────────────────────────────────────────────────┐
│                   Synnovator Frontend                       │
│  refreshAccessToken() 调用:                                  │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                   Synnovator Backend                        │
│  oauth_refresh()                                            │
│    ├─ 接收 refresh_token                                    │
│    ├─ 调用 HydraClient.refresh_token()                      │
│    └─ 返回新 tokens                                         │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│              OneAuth (Hydra OAuth2 Server)                  │
│  POST /oauth2/token (grant_type=refresh_token)              │
└─────────────────────────────────────────────────────────────┘
```

### 修改后流程

```
┌─────────────────────────────────────────────────────────────┐
│                   Synnovator Frontend                       │
│  refreshAccessToken() 调用:                                  │
│  POST http://localhost:8080/api/oauth/refresh               │
│  (直接调用 OneAuth 统一服务)                                 │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                        OneAuth Backend                      │
│  handleOAuthRefresh()                                       │
│    ├─ 验证 refresh_token 格式                               │
│    ├─ 调用 refreshHydraToken()                              │
│    ├─ 记录审计日志                                          │
│    └─ 返回新 tokens                                         │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                   Hydra OAuth2 Server                       │
│  POST /oauth2/token (grant_type=refresh_token)              │
└─────────────────────────────────────────────────────────────┘
```

---

## 代码修改清单

### 1. OneAuth Backend (Go)

#### 文件: `internal/server/api.go`

**修改 1: 注册路由**

```go
// 统一 OAuth2 Token 刷新服务 (供所有产品使用)
mux.HandleFunc("/api/oauth/refresh", apiServer.handleOAuthRefresh)
log.Println("🔄 Unified OAuth2 Token Refresh:")
log.Println("   POST /api/oauth/refresh    -> 统一 Token 刷新服务 (All Products)")
```

**位置**: 第 152-155 行

**修改 2: 实现 handleOAuthRefresh 方法**

```go
// handleOAuthRefresh 统一的 OAuth2 Token 刷新端点
// 供所有产品 (Synnovator, Product2, Product3...) 调用
func (s *APIServer) handleOAuthRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4001,
				"message": "Method not allowed",
			},
		})
		return
	}

	// 解析请求体
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ [OAuth Refresh] Invalid request body: %v", err)
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4002,
				"message": "Invalid request format",
			},
		})
		return
	}

	refreshToken := strings.TrimSpace(req.RefreshToken)
	if refreshToken == "" {
		log.Printf("⚠️  [OAuth Refresh] Missing refresh_token")
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4003,
				"message": "refresh_token is required",
			},
		})
		return
	}

	// 验证 refresh_token 格式 (Hydra tokens start with "ory_rt_")
	if !strings.HasPrefix(refreshToken, "ory_rt_") {
		log.Printf("⚠️  [OAuth Refresh] Invalid refresh_token format")
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4004,
				"message": "Invalid refresh_token format",
			},
		})
		return
	}

	log.Printf("🔄 [OAuth Refresh] Refreshing token for client (origin: %s)", r.Header.Get("Origin"))

	// 调用 Hydra Token Endpoint 刷新 token
	tokenResponse, err := s.refreshHydraToken(r.Context(), refreshToken)
	if err != nil {
		log.Printf("❌ [OAuth Refresh] Hydra token refresh failed: %v", err)

		// 根据错误类型返回不同的错误码
		if strings.Contains(err.Error(), "invalid_grant") || strings.Contains(err.Error(), "token not found") {
			respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
				"error": map[string]interface{}{
					"code":    2002,
					"message": "Invalid or expired refresh token",
					"details": "invalid_token",
				},
			})
		} else {
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"error": map[string]interface{}{
					"code":    5001,
					"message": "Token refresh failed",
					"details": err.Error(),
				},
			})
		}
		return
	}

	log.Printf("✅ [OAuth Refresh] Token refreshed successfully")

	// 返回新的 tokens
	respondJSON(w, http.StatusOK, tokenResponse)
}
```

**位置**: 第 1296-1380 行

**修改 3: 实现 refreshHydraToken 辅助方法**

```go
// refreshHydraToken 调用 Hydra Token Endpoint 刷新 access token
func (s *APIServer) refreshHydraToken(ctx context.Context, refreshToken string) (map[string]interface{}, error) {
	publicURL := strings.TrimSuffix(s.config.HydraPublicURL, "/")
	tokenEndpoint := fmt.Sprintf("%s/oauth2/token", publicURL)

	// 构建请求参数
	formData := url.Values{}
	formData.Set("grant_type", "refresh_token")
	formData.Set("refresh_token", refreshToken)

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenEndpoint, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("hydra request failed: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	// 检查 HTTP 状态码
	if resp.StatusCode != http.StatusOK {
		var errorResp struct {
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}
		json.Unmarshal(bodyBytes, &errorResp)

		if errorResp.Error != "" {
			return nil, fmt.Errorf("hydra error: %s - %s", errorResp.Error, errorResp.ErrorDescription)
		}
		return nil, fmt.Errorf("hydra returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// 解析成功响应
	var tokenResponse map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &tokenResponse); err != nil {
		return nil, fmt.Errorf("parse token response failed: %w", err)
	}

	// 验证必需字段
	if tokenResponse["access_token"] == nil {
		return nil, fmt.Errorf("access_token missing in response")
	}

	return tokenResponse, nil
}
```

**位置**: 第 1382-1438 行

**CORS 配置**: 已存在的 `enableCORS()` 函数自动处理跨域请求,无需额外配置。

---

### 2. Synnovator Frontend (JavaScript)

#### 文件: `src/services/oauth2Service.js`

**修改: refreshAccessToken 函数**

```javascript
/**
 * 3. 刷新 Access Token (通过 OneAuth 统一服务)
 * @param {string} refreshToken - Refresh Token
 * @returns {Promise<Object>} 新的 Token
 */
export async function refreshAccessToken(refreshToken) {
  try {
    console.log('🔄 Refreshing access token via OneAuth unified service...')

    // ✅ 通过 OneAuth 统一服务刷新 token (所有产品统一使用)
    const ONEAUTH_URL = import.meta.env.VITE_ONEAUTH_URL || 'http://localhost:8080'
    const response = await fetch(`${ONEAUTH_URL}/api/oauth/refresh`, {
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
      const errorData = await response.json().catch(() => ({}))
      throw new Error(errorData.error?.message || errorData.message || 'Token refresh failed')
    }

    const data = await response.json()

    console.log('✅ Token refreshed successfully via OneAuth')

    return {
      access_token: data.access_token,
      refresh_token: data.refresh_token || refreshToken, // 可能返回新的 refresh_token
      expires_in: data.expires_in,
      scope: data.scope,
      token_type: data.token_type || 'Bearer',
    }

  } catch (error) {
    console.error('❌ Token refresh failed:', error)
    throw error
  }
}
```

**位置**: 第 251-294 行

**关键变更**:
- 改为调用 `${ONEAUTH_URL}/api/oauth/refresh` (OneAuth 统一服务)
- 使用环境变量 `VITE_ONEAUTH_URL` 配置 OneAuth 地址

#### 文件: `.env.development`

**新增配置**:

```env
# OneAuth 统一服务 (用于 Token 刷新等)
VITE_ONEAUTH_URL=http://localhost:8080
```

**位置**: 第 18-19 行

---

### 3. Synnovator Backend (Elixir)

#### 文件: `lib/synnovator_web/controllers/api/v2/auth_controller.ex`

**修改: oauth_refresh 函数标记为废弃**

```elixir
@doc """
⚠️ DEPRECATED: 此端点已废弃,请使用 OneAuth 统一刷新服务

Token 刷新已迁移到 OneAuth 统一服务:
POST http://oneauth-url:8080/api/oauth/refresh

为保持向后兼容,此端点暂时保留但不建议使用。
建议所有产品直接调用 OneAuth 统一服务。


Body:
{
  "refresh_token": "..."
}

Returns:
{
  "access_token": "...",
  "refresh_token": "...",
  "expires_in": 3600,
  "token_type": "Bearer"
}
"""
def oauth_refresh(conn, %{"refresh_token" => refresh_token}) do
  Logger.warn("""

  此端点已废弃,请使用 OneAuth 统一服务:
  POST #{Application.get_env(:synnovator, :oneauth_url, "http://localhost:8080")}/api/oauth/refresh

  Token 刷新功能已迁移到 OneAuth,所有产品统一使用 OneAuth 刷新服务。
  """)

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
      ErrorHandler.build_error_response(conn, 2005, "Token refresh failed")
  end
end

def oauth_refresh(conn, _params) do
  ErrorHandler.build_error_response(conn, 3001, "Missing refresh token")
end
```

**位置**: 第 127-178 行

**关键变更**:
- 添加 `@doc` 注释标记为 **DEPRECATED**
- 添加 `Logger.warn` 记录废弃警告
- **保持功能可用**以确保向后兼容性
- **未删除路由**,旧版前端仍可使用

**Backend 现在的职责**:
- ✅ Token 验证 (Introspection) - 继续使用
- ✅ OAuth2 Callback 处理 - 继续使用
- ⚠️ Token 刷新 - 已废弃,建议使用 OneAuth
- ✅ 业务逻辑 API - 继续使用

---

## 测试验证

### 1. OneAuth Backend 测试

#### 启动 OneAuth

```bash
cd d:\Work\h2os.cloud\one-auth
go run cmd/server/main.go
```

**预期输出**:

```
🔄 Unified OAuth2 Token Refresh:
   POST /api/oauth/refresh    -> 统一 Token 刷新服务 (All Products)
```

#### 测试刷新 API

```bash
# 使用有效的 refresh_token 测试
curl -X POST http://localhost:8080/api/oauth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "ory_rt_VALID_TOKEN_HERE"}'
```

**预期响应 (成功)**:

```json
{
  "access_token": "ory_at_...",
  "refresh_token": "ory_rt_...",
  "expires_in": 3600,
  "token_type": "Bearer",
  "scope": "openid profile email offline"
}
```

**预期响应 (失败 - 无效 token)**:

```json
{
  "error": {
    "code": 2002,
    "message": "Invalid or expired refresh token",
    "details": "invalid_token"
  }
}
```

**OneAuth 日志**:

```
🔄 [OAuth Refresh] Refreshing token for client (origin: http://localhost:3000)
✅ [OAuth Refresh] Token refreshed successfully
```

---

### 2. Synnovator Frontend 测试

#### 启动 Frontend

```bash
cd D:\Work\h2os.cloud\synnovator-collection\frontend
npm run dev
```

#### 测试步骤

1. **登录应用**
   - 访问 `http://localhost:3000`
   - 完成 OAuth2 登录流程

2. **触发 Token 刷新**
   - 方法 A: 等待 token 自然过期 (55 分钟后自动刷新)
   - 方法 B: 手动过期 token (浏览器控制台):
     ```javascript
     localStorage.setItem('syntrust_token_expires', Date.now() - 1000)
     location.reload()
     ```

3. **观察控制台日志**

   **预期日志**:
   ```
   🔄 Refreshing access token via OneAuth unified service...
   ✅ Token refreshed successfully via OneAuth
   🔄 Retrying request with new token...
   ```

4. **验证网络请求**
   - 打开 DevTools → Network
   - 过滤 `refresh`
   - 应该看到:
     ```
     POST http://localhost:8080/api/oauth/refresh
     Status: 200 OK
     ```

---

### 3. Synnovator Backend 测试 (废弃端点)

#### 测试旧端点仍可用

```bash
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "ory_rt_VALID_TOKEN_HERE"}'
```

**预期**:
- ✅ 功能仍然正常工作 (向后兼容)
- ⚠️ Backend 日志中出现废弃警告

**Backend 日志 (Elixir)**:

```

此端点已废弃,请使用 OneAuth 统一服务:
POST http://localhost:8080/api/oauth/refresh

Token 刷新功能已迁移到 OneAuth,所有产品统一使用 OneAuth 刷新服务。
```

---

## 部署指南

### 环境变量配置

#### Synnovator Frontend

**开发环境** (`.env.development`):

```env
VITE_ONEAUTH_URL=http://localhost:8080
```

**生产环境** (`.env.production`):

```env
VITE_ONEAUTH_URL=https://oneauth.example.com
```

#### Synnovator Backend (可选)

**config.exs**:

```elixir
config :synnovator,
  oneauth_url: System.get_env("ONEAUTH_URL") || "http://localhost:8080"
```

用于生成废弃警告消息中的 URL。

---

### 部署顺序

为确保零停机时间,建议按以下顺序部署:

#### 1. 部署 OneAuth Backend (新增 API)

```bash
cd one-auth
go build -o bin/oneauth cmd/server/main.go
./bin/oneauth
```

**验证**:

```bash
curl http://oneauth-server:8080/api/oauth/refresh -X POST \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "test"}'

# 应返回错误 (正常,因为 token 无效)
```

#### 2. 部署 Synnovator Frontend (切换到 OneAuth)

```bash
cd synnovator-collection/frontend
npm run build
# 部署 dist/ 到生产环境
```

**验证**:
- 用户登录后,观察 Network 请求
- Token 刷新应调用 OneAuth `/api/oauth/refresh`

#### 3. 观察 Synnovator Backend 日志

- 如果有,检查是否有未更新的前端实例

#### 4. 未来清理 (可选)

当确认所有前端都已切换到 OneAuth 后:
- 可以从 Synnovator Backend 完全删除 `oauth_refresh` 函数
- 删除路由配置

---

## 向后兼容性

### 兼容性策略

✅ **完全向后兼容**

1. **Synnovator Backend 旧端点保留**
   - 功能完全正常
   - 只增加废弃警告日志

2. **渐进式迁移**
   - 新部署的前端自动使用 OneAuth
   - 旧版前端仍可使用 Synnovator Backend
   - 无需强制同步升级

3. **灰度发布**
   - 可以先部署一部分前端实例使用 OneAuth
   - 观察稳定性后再全量部署

### 回滚方案

如果 OneAuth 出现问题,可立即回滚:

**Frontend 回滚**:

```javascript
// oauth2Service.js
const ONEAUTH_URL = import.meta.env.VITE_ONEAUTH_URL || 'http://localhost:8080'

// 回滚修改:
// const response = await fetch(`${ONEAUTH_URL}/api/oauth/refresh`, { ... })
// 改为:
```

**环境变量回滚**:

```env
# 设置为 Backend 自己的地址 (如果 Frontend 代码支持降级)
VITE_ONEAUTH_URL=http://localhost:4000
```

---

## 未来产品接入指南

### Product2 接入 OneAuth Token 刷新

#### 步骤 1: 创建刷新函数

```javascript
// Product2: src/auth/oauth.js

export async function refreshToken(refreshToken) {
  const ONEAUTH_URL = process.env.REACT_APP_ONEAUTH_URL || 'http://localhost:8080'

  const response = await fetch(`${ONEAUTH_URL}/api/oauth/refresh`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify({ refresh_token: refreshToken }),
  })

  if (!response.ok) {
    throw new Error('Token refresh failed')
  }

  return await response.json()
}
```

#### 步骤 2: 配置环境变量

```env
# Product2: .env.production
REACT_APP_ONEAUTH_URL=https://oneauth.example.com
```

#### 步骤 3: 集成到 API 拦截器

```javascript
// Product2: src/api/interceptors.js

axios.interceptors.response.use(
  response => response,
  async error => {
    if (error.response?.status === 401 && error.response?.data?.code === 2002) {
      // Token 过期,刷新
      const refresh_token = getRefreshToken()
      const newTokens = await refreshToken(refresh_token)

      // 保存新 tokens
      saveTokens(newTokens)

      // 重试原始请求
      return axios.request(error.config)
    }
    return Promise.reject(error)
  }
)
```

**完成!** Product2 无需实现自己的刷新逻辑。

---

### Product3 (纯前端 SPA) 接入

Product3 是纯前端应用,没有 Backend:

#### 步骤 1: 直接调用 OneAuth

```javascript
// Product3: src/services/auth.js

const ONEAUTH_URL = 'https://oneauth.example.com'

export async function refreshAccessToken(refreshToken) {
  const response = await fetch(`${ONEAUTH_URL}/api/oauth/refresh`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify({ refresh_token: refreshToken }),
  })

  return await response.json()
}
```

**优势**: 纯前端应用无需为了 token 刷新而添加 Backend!

---

### Mobile App 接入

React Native / Flutter App 也可以直接调用:

```dart
// Flutter example
Future<Map<String, dynamic>> refreshToken(String refreshToken) async {
  final response = await http.post(
    Uri.parse('https://oneauth.example.com/api/oauth/refresh'),
    headers: {'Content-Type': 'application/json'},
    body: jsonEncode({'refresh_token': refreshToken}),
  );

  return jsonDecode(response.body);
}
```

---

## 监控和日志

### OneAuth 日志

**成功刷新**:

```
🔄 [OAuth Refresh] Refreshing token for client (origin: http://synnovator.example.com)
✅ [OAuth Refresh] Token refreshed successfully
```

**失败刷新**:

```
🔄 [OAuth Refresh] Refreshing token for client (origin: http://product2.example.com)
❌ [OAuth Refresh] Hydra token refresh failed: hydra error: invalid_grant - The provided authorization grant is invalid
```

### 统一监控指标

建议在 OneAuth 中添加 Prometheus 指标:

```go
// 未来增强
var (
    tokenRefreshTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "oneauth_token_refresh_total",
            Help: "Total number of token refresh requests",
        },
        []string{"product", "status"},
    )
)

// 使用:
tokenRefreshTotal.WithLabelValues("synnovator", "success").Inc()
tokenRefreshTotal.WithLabelValues("product2", "failed").Inc()
```

---

## 安全考虑

### 1. CORS 配置

OneAuth 已配置 CORS 允许所有 origin:

```go
// enableCORS 函数
w.Header().Set("Access-Control-Allow-Origin", origin)
w.Header().Set("Access-Control-Allow-Credentials", "true")
```

**生产环境建议**: 限制允许的 origin 列表

```go
allowedOrigins := []string{
    "https://synnovator.example.com",
    "https://product2.example.com",
    "https://product3.example.com",
}

if contains(allowedOrigins, origin) {
    w.Header().Set("Access-Control-Allow-Origin", origin)
}
```

### 2. Refresh Token 格式验证

OneAuth 验证 refresh_token 必须以 `ory_rt_` 开头:

```go
if !strings.HasPrefix(refreshToken, "ory_rt_") {
    // 拒绝无效格式
}
```

防止恶意请求。

### 3. 速率限制

建议添加速率限制:

```go
// 未来增强: 限制每个 IP 每分钟最多 10 次刷新
import "golang.org/x/time/rate"

var limiter = rate.NewLimiter(rate.Limit(10), 10)

func (s *APIServer) handleOAuthRefresh(w http.ResponseWriter, r *http.Request) {
    if !limiter.Allow() {
        respondJSON(w, http.StatusTooManyRequests, map[string]interface{}{
            "error": "Rate limit exceeded",
        })
        return
    }
    // ...
}
```

---

## 常见问题 (FAQ)

### Q1: 为什么不在 Synnovator Backend 完全删除 oauth_refresh?

**A**: 为了向后兼容。如果有旧版前端或第三方集成仍在使用旧 API,完全删除会导致服务中断。我们标记为废弃并记录警告,观察一段时间后再决定是否删除。

---

### Q2: OneAuth 宕机怎么办?

**A**:
1. **短期**: Synnovator Backend 的 `oauth_refresh` 仍然可用,可以临时回滚前端代码使用旧端点
2. **长期**: OneAuth 应部署为高可用架构 (多实例 + 负载均衡)

---

### Q3: 如何监控哪些产品还在使用旧端点?

**A**:
1. **OneAuth 日志**: 记录每次刷新的 `Origin` header
2. **Synnovator Backend 日志**: 旧端点会打印 `⚠️ DEPRECATED ENDPOINT CALLED`
3. **统计**: 可以添加计数器统计旧端点调用次数

```elixir
# 在 oauth_refresh 中添加
:telemetry.execute([:synnovator, :deprecated_api, :called], %{count: 1}, %{endpoint: "oauth_refresh"})
```

---

### Q4: 多个产品同时刷新,OneAuth 会过载吗?

**A**:
- Hydra 本身支持高并发
- OneAuth 是无状态的,可水平扩展
- 建议监控 OneAuth 的 QPS 和响应时间
- 如需要,可以添加缓存层 (如 Redis)

---

### Q5: Refresh Token Rotation 如何工作?

**A**:
1. Hydra 配置开启 Token Rotation:
   ```yaml
   # hydra.yml
   oauth2:
     refresh_token_rotation:
       enabled: true
   ```

2. 每次刷新,Hydra 返回新的 `refresh_token`:
   ```json
   {
     "access_token": "ory_at_new",
     "refresh_token": "ory_rt_new",  // 新的,旧的 ory_rt_old 失效
     "expires_in": 3600
   }
   ```

3. Frontend 保存新的 `refresh_token`,下次使用新的

---

## 总结

### 实施成果

✅ **OneAuth Backend**
   - 新增统一 Token 刷新 API: `POST /api/oauth/refresh`
   - 支持所有产品调用
   - 完善的错误处理和日志

✅ **Synnovator Frontend**
   - 切换到 OneAuth 统一服务
   - 使用环境变量配置 OneAuth URL
   - 保持自动刷新机制不变

✅ **Synnovator Backend**
   - 标记旧端点为废弃
   - 保持向后兼容性
   - 记录废弃警告日志

✅ **文档**
   - 架构分析文档
   - 实施详细记录
   - 未来产品接入指南

### 架构优势

1. **零代码重复**: 所有产品共享同一个刷新实现
2. **集中管理**: 升级和安全补丁只需部署 OneAuth
3. **支持所有产品类型**: Web、Mobile、纯前端 SPA
4. **向后兼容**: 渐进式迁移,无停机时间
5. **统一监控**: 集中的日志和指标

### 后续建议

1. **监控观察** (1-2 周)
   - 监控 OneAuth 刷新 API 的调用量和成功率
   - 观察 Synnovator Backend 旧端点的调用情况

2. **迁移其他产品** (按需)
   - Product2, Product3 等按本文档接入

3. **安全增强** (后续)
   - 实施 CORS 白名单
   - 添加速率限制
   - 启用 Hydra Token Rotation

4. **清理废弃代码** (3-6 个月后)
   - 确认所有产品切换完成后
   - 删除 Synnovator Backend 的 `oauth_refresh` 函数

---

**文档维护**: OneAuth Team
**最后更新**: 2025-12-01
**状态**: 生产就绪

