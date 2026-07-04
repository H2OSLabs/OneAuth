# OneAuth 用户认证流程完整指南

**文档版本**: v1.1
**最后更新**: 2025-12-05
**创建日期**: 2025-12-01
**适用范围**: OneAuth 统一认证平台

---

## 目录

1. [系统架构概览](#系统架构概览)
2. [核心组件职责](#核心组件职责)
3. [用户注册流程](#用户注册流程)
4. [用户登录流程](#用户登录流程)
5. [Token 刷新流程](#token-刷新流程)
6. [用户登出流程](#用户登出流程)
7. [修改密码流程](#修改密码流程)
8. [用户设置流程](#用户设置流程) ✨ 新增
9. [微信登录流程](#微信登录流程)
10. [小程序登录流程](#小程序登录流程)
11. [完整时序图](#完整时序图)

---

## 系统架构概览

OneAuth 是一个统一的认证平台，为所有产品（Synnovator Web、WeChat 小程序等）提供集中的用户认证服务。

### 核心架构

```
┌────────────────────────────────────────────────────────────────┐
│                       OneAuth Platform                          │
│                                                                  │
│  ┌─────────────┐  ┌──────────────┐  ┌──────────────┐          │
│  │   OneAuth   │  │    Kratos    │  │    Hydra     │          │
│  │   Backend   │  │  (Identity)  │  │  (OAuth2)    │          │
│  │   (Go)      │  │              │  │              │          │
│  └──────┬──────┘  └───────┬──────┘  └──────┬───────┘          │
│         │                 │                 │                   │
│         └─────────────────┴─────────────────┘                   │
│                           │                                     │
└───────────────────────────┼─────────────────────────────────────┘
                            │
        ┌───────────────────┼───────────────────┐
        │                   │                   │
┌───────▼────────┐  ┌───────▼────────┐  ┌──────▼──────┐
│  Synnovator    │  │    WeChat      │  │   未来产品   │
│     Web        │  │   Mini App     │  │             │
│   Frontend     │  │                │  │             │
└────────────────┘  └────────────────┘  └─────────────┘
```

---

## 核心组件职责

### 1. **OneAuth Backend** (Go - Port 8080)

**职责**:
- 提供统一的 API 端点（Token 刷新、密码设置等）
- 处理 Hydra OAuth2 流程（Login Challenge、Consent Accept）
- 桥接 Kratos 身份验证和 Hydra OAuth2
- 处理微信登录（Web 扫码、小程序）
- 发送 SMS 验证码（通过阿里云 SMS）

**关键端点**:
```
POST /api/oauth/refresh              -> 统一 Token 刷新
POST /api/kratos/set-password        -> 设置用户密码
POST /api/hydra/login/accept         -> 接受 OAuth2 登录
POST /api/hydra/consent/accept       -> 接受 OAuth2 授权
POST /oauth/native/wechat            -> 小程序登录代理
POST /oauth/token/verify             -> Token 验证（供业务后端使用）
```

---

### 2. **Kratos** (Ory Kratos - Port 4433)

**职责**:
- 用户身份管理（Identity Management）
- 用户注册（Registration）
- 密码登录（Password Authentication）
- 验证码登录（Code-based Authentication: SMS/Email）
- Session 管理
- 社交登录（OIDC: 微信、GitHub 等）

**关键流程**:
- Registration Flow: 用户注册
- Login Flow: 用户登录
- Recovery Flow: 密码找回
- Verification Flow: 邮箱/手机验证
- Settings Flow: 账户设置

---

### 3. **Hydra** (Ory Hydra - Port 4444)

**职责**:
- OAuth2 授权服务器
- 颁发 Access Token、Refresh Token、ID Token
- 管理 OAuth2 Clients
- PKCE 支持
- Token 撤销（Revoke）
- Token 内省（Introspection）

**关键端点**:
```
GET  /oauth2/auth       -> 授权端点
POST /oauth2/token      -> Token 端点
POST /oauth2/revoke     -> 撤销 Token
POST /oauth2/introspect -> Token 内省（验证）
```

---

### 4. **OneAuth Web** (React - Port 80)

**职责**:
- 提供统一登录页面（`/hydra/login`）
- 提供统一注册页面（`/register`）
- 处理 OAuth2 回调
- 展示社交登录按钮（微信扫码）

---

### 5. **Synnovator Frontend** (React/Vue)

**职责**:
- 发起 OAuth2 授权请求（Authorization Code + PKCE）
- 处理 OAuth2 回调并换取 Token
- 管理 Token 生命周期（自动刷新）
- 调用业务 API

---

## 用户注册流程

### 流程概述

用户可以通过 **邮箱验证码** 或 **手机验证码** 进行注册，注册完成后设置密码。

### 详细步骤

#### 1. 用户访问注册页面

```
用户 -> OneAuth Web (/register)
```

#### 2. 初始化注册流程

**Frontend**:
```typescript
// web/src/services/kratos.ts
export async function initRegistrationFlow() {
  const response = await fetch('/self-service/registration/browser', {
    method: 'GET',
    credentials: 'include',
  })
  const flow = await response.json()
  return flow // { id: "flow_xxx", ui: {...} }
}
```

**Backend (Kratos)**:
- 创建 Registration Flow
- 返回 Flow ID 和 UI 配置

---

#### 3. 用户填写注册信息

用户输入:
- 用户名（必填）
- 密码（必填）
- 邮箱或手机号（二选一）
- 姓名（可选）

---

#### 4. 发送验证码

**Frontend**:
```typescript
// web/src/services/kratos.ts
export async function sendKratosRegistrationCode(flowId: string, traits: any) {
  const response = await fetch(`/self-service/registration/flows?id=${flowId}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      method: 'code',
      traits: traits, // { username, email/phone, name }
    }),
  })
  return response
}
```

**Backend 流程**:
```
Frontend -> Kratos (/self-service/registration/flows)
         -> Kratos 生成验证码
         -> Kratos Courier (HTTP Hook)
         -> OneAuth Backend (/api/kratos/courier)
         -> 阿里云 SMS API (手机) 或 Kratos SMTP (邮箱)
```

**关键代码** (`internal/server/api.go:175-251`):
```go
func (s *APIServer) handleKratosCourier(w http.ResponseWriter, r *http.Request) {
    // 验证 API Key
    apiKey := r.Header.Get("X-API-Key")
    if apiKey != "internal-kratos-courier-key" {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    var req struct {
        To   string `json:"to"`   // 接收者（手机号或邮箱）
        Code string `json:"code"` // 验证码
    }
    json.NewDecoder(r.Body).Decode(&req)

    if !strings.Contains(req.To, "@") {
        // 手机号 - 调用阿里云 SMS
        err := s.smsHandler.SendSpecificCode(r.Context(), req.To, "verification", req.Code)
        // ...
    } else {
        // 邮箱 - 由 Kratos SMTP 处理
        // ...
    }
}
```

---

#### 5. 提交验证码完成注册

**Frontend**:
```typescript
export async function submitRegistrationCode(
  flowId: string,
  identifier: string,
  code: string,
  traits: any
) {
  const response = await fetch(`/self-service/registration/flows?id=${flowId}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      method: 'code',
      traits: traits,
      code: code,
    }),
  })
  return await response.json()
}
```

**Kratos 操作**:
1. 验证验证码是否正确且未过期
2. 创建 Identity（用户身份）
3. 自动创建 Kratos Session（用户已登录）
4. 返回 Session 信息

---

#### 6. 设置密码

注册成功后，Frontend 立即调用 OneAuth Backend 设置密码。

**Frontend**:
```typescript
export async function setKratosPassword(password: string, identityId: string) {
  const response = await fetch('/api/kratos/set-password', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      identityId: identityId,
      password: password,
    }),
  })
  return response
}
```

**Backend** (`internal/server/api.go:253-310`):
```go
func (s *APIServer) handleSetPassword(w http.ResponseWriter, r *http.Request) {
    var req struct {
        IdentityID string `json:"identityId"`
        Password   string `json:"password"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // 调用 Kratos Admin API 设置密码
    err := s.kratosClient.SetPassword(r.Context(), req.IdentityID, req.Password)
    if err != nil {
        // 返回错误
        return
    }

    respondJSON(w, http.StatusOK, map[string]interface{}{
        "success": true,
        "message": "密码设置成功",
    })
}
```

---

#### 7. 注册完成

- 用户已创建
- 密码已设置
- Session 已建立（用户已自动登录）
- 跳转到首页或登录页

---

### 注册流程图

```
┌──────────┐
│  用户    │
└────┬─────┘
     │
     │ 1. 访问注册页面
     ▼
┌─────────────┐
│ OneAuth Web │
└──────┬──────┘
       │
       │ 2. 初始化注册流程 (GET /self-service/registration/browser)
       ▼
┌──────────────┐
│   Kratos     │ ─── 返回 Flow ID
└──────┬───────┘
       │
       │ 3. 用户填写表单
       │    (username, password, email/phone)
       ▼
┌─────────────┐
│ Frontend    │
└──────┬──────┘
       │
       │ 4. 发送验证码 (POST /self-service/registration/flows)
       ▼
┌──────────────┐
│   Kratos     │ ─── 生成验证码
└──────┬───────┘
       │
       │ 5. 调用 Courier Hook
       ▼
┌────────────────────┐
│ OneAuth Backend    │ ─── 阿里云 SMS 或 Kratos SMTP
└──────┬─────────────┘
       │
       │ 6. 用户输入验证码并提交
       ▼
┌──────────────┐
│   Kratos     │ ─── 创建 Identity + Session
└──────┬───────┘
       │
       │ 7. 设置密码 (POST /api/kratos/set-password)
       ▼
┌────────────────────┐
│ OneAuth Backend    │ ─── 调用 Kratos Admin API
└──────┬─────────────┘
       │
       │ 8. 注册完成
       ▼
┌──────────┐
│  用户    │ (已登录)
└──────────┘
```

---

## 用户登录流程

OneAuth 支持多种登录方式:
1. **密码登录** (用户名/邮箱/手机号 + 密码)
2. **手机验证码登录**
3. **邮箱验证码登录**
4. **微信扫码登录** (Web)
5. **微信小程序登录**

### 场景 A: Web 端密码登录（OAuth2 流程）

这是最常见的流程，适用于 Synnovator Web 等需要 OAuth2 Token 的产品。

---

#### 1. 用户发起登录

**Frontend** (Synnovator Web):
```javascript
// frontend/src/services/oauth2Service.js
export async function initiateOAuth2Login(returnUrl = '/') {
  // 1. 生成 PKCE 参数
  const codeVerifier = generateRandomString(64)
  const codeChallenge = await generateCodeChallenge(codeVerifier)
  const state = generateRandomString(32)

  // 2. 保存到 sessionStorage
  sessionStorage.setItem('oauth_code_verifier', codeVerifier)
  sessionStorage.setItem('oauth_state', state)

  // 3. 构造授权 URL
  const authorizeUrl = `${HYDRA_URL}/oauth2/auth?` +
    `client_id=oneauth-web&` +
    `redirect_uri=${encodeURIComponent(REDIRECT_URI)}&` +
    `response_type=code&` +
    `scope=openid profile email offline&` +
    `state=${state}&` +
    `code_challenge=${codeChallenge}&` +
    `code_challenge_method=S256`

  // 4. 跳转到 Hydra
  window.location.href = authorizeUrl
}
```

---

#### 2. Hydra 重定向到 OneAuth 登录页

```
Hydra -> OneAuth Web (/hydra/login?login_challenge=xxx)
```

---

#### 3. 用户填写登录信息

**Frontend** (OneAuth Web):

```typescript
// web/src/components/LoginForm/index.tsx

// 初始化登录流程
const flow = await initLoginFlow() // GET /self-service/login/browser

// 用户输入用户名和密码
identifier = "user@example.com"
password = "password123"

// 提交登录
await submitLoginPassword(flow.id, identifier, password)
```

**Backend (Kratos)**:
```
POST /self-service/login/flows?id={flow.id}
Body: {
  "method": "password",
  "identifier": "user@example.com",
  "password": "password123"
}
```

**Kratos 操作**:
1. 验证用户名和密码
2. 创建 Kratos Session
3. 设置 Session Cookie (`ory_kratos_session`)
4. 返回成功响应

---

#### 4. Frontend 接受 Login Challenge

登录成功后，Frontend 调用 OneAuth Backend 接受 Login Challenge。

**Frontend**:
```typescript
// web/src/components/LoginForm/index.tsx (行 42-78)
const handleLoginSuccess = async () => {
  if (loginChallenge) {
    // 调用后端接受登录挑战
    const response = await fetch(
      `/api/hydra/login/accept?challenge=${loginChallenge}`,
      {
        method: 'POST',
        credentials: 'include', // 发送 Kratos Session Cookie
      }
    )
    const data = await response.json()
    // 重定向到 Hydra 的 redirect_to URL
    window.location.href = data.redirect_to
  }
}
```

---

#### 5. OneAuth Backend 接受 Login Challenge

**Backend** (`internal/server/api.go:1101-1175`):
```go
func (s *APIServer) handleWebHydraLoginAccept(w http.ResponseWriter, r *http.Request) {
    challenge := r.URL.Query().Get("challenge")

    // 1. 从请求中获取 Kratos Session Cookie
    sessionCookie, _ := r.Cookie("ory_kratos_session")

    // 2. 调用 Kratos Whoami API 验证 Session
    session, err := s.kratosClient.GetSessionFromToken(r.Context(), sessionCookie.Value)

    // 3. 提取用户信息
    subject := session.Identity.ID // Kratos Identity ID

    // 4. 调用 Hydra Admin API 接受登录请求
    redirectTo, err := s.acceptHydraLoginRequest(
        r.Context(),
        challenge,
        subject,
        3600,              // remember_for: 1小时
        map[string]interface{}{
            "email": session.Identity.Traits["email"],
        },
    )

    // 5. 返回 redirect_to URL
    respondJSON(w, http.StatusOK, map[string]interface{}{
        "redirect_to": redirectTo,
    })
}
```

**Hydra Admin API**:
```
PUT /admin/oauth2/auth/requests/login/accept?login_challenge={challenge}
Body: {
  "subject": "{kratos_identity_id}",
  "remember": true,
  "remember_for": 3600,
  "context": {
    "email": "user@example.com"
  }
}

Response: {
  "redirect_to": "http://localhost:4444/oauth2/auth?client_id=..."
}
```

---

#### 6. Hydra 重定向到 Consent 页面（可能跳过）

如果用户之前已经授权过该 Client，Hydra 会自动跳过 Consent 步骤。

如果需要 Consent，Hydra 重定向到:
```
OneAuth Web (/hydra/consent?consent_challenge=xxx)
```

Frontend 自动调用 `/api/hydra/consent/accept` 接受授权。

---

#### 7. Hydra 重定向回 Synnovator Frontend

```
Hydra -> Synnovator Frontend (/callback?code=xxx&state=xxx)
```

---

#### 8. Frontend 用授权码换取 Token

**Frontend** (Synnovator Web):
```javascript
// frontend/src/services/oauth2Service.js (行 95-171)
export async function handleOAuth2Callback(code, state) {
  // 1. 验证 state
  const savedState = sessionStorage.getItem('oauth_state')
  if (state !== savedState) {
    throw new Error('Invalid state - CSRF attack')
  }

  // 2. 获取 code_verifier
  const codeVerifier = sessionStorage.getItem('oauth_code_verifier')

  // 3. 调用 Backend API 换取 Token
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      code: code,
      state: state,
      code_verifier: codeVerifier,
    }),
  })

  const data = await response.json()

  // 4. 保存 Tokens
  localStorage.setItem('syntrust_access_token', data.access_token)
  localStorage.setItem('syntrust_refresh_token', data.refresh_token)
  localStorage.setItem('syntrust_user', JSON.stringify(data.user))

  return data
}
```

**Backend** (Synnovator Backend):
```elixir
# backend/lib/synnovator_web/controllers/api/v2/auth_controller.ex
def oauth_callback(conn, %{"code" => code, "code_verifier" => code_verifier}) do
  # 1. 调用 Hydra Token Endpoint
  {:ok, token_response} = HydraClient.exchange_code_for_token(code, code_verifier)

  # 2. 提取用户信息 (从 ID Token 或 Hydra Userinfo)
  user = extract_user_from_token(token_response)

  # 3. 在本地数据库中创建或更新用户
  {:ok, local_user} = Users.create_or_update_from_oauth(user)

  # 4. 返回 Tokens 和用户信息
  json(conn, %{
    access_token: token_response["access_token"],
    refresh_token: token_response["refresh_token"],
    user: local_user
  })
end
```

---

#### 9. 登录完成

- 用户已获得 Access Token 和 Refresh Token
- 用户信息已保存到 localStorage
- 可以开始调用业务 API

---

### 登录流程图（OAuth2 + PKCE）

```
┌────────────────┐
│  Synnovator    │
│   Frontend     │
└───────┬────────┘
        │
        │ 1. 发起 OAuth2 登录 (生成 PKCE)
        ▼
┌────────────────┐
│     Hydra      │ /oauth2/auth?client_id=...&code_challenge=...
└───────┬────────┘
        │
        │ 2. 重定向到登录页 (login_challenge)
        ▼
┌────────────────┐
│  OneAuth Web   │ /hydra/login?login_challenge=xxx
└───────┬────────┘
        │
        │ 3. 初始化登录流程
        ▼
┌────────────────┐
│    Kratos      │ GET /self-service/login/browser
└───────┬────────┘
        │
        │ 4. 用户输入用户名密码并提交
        ▼
┌────────────────┐
│    Kratos      │ POST /self-service/login/flows
└───────┬────────┘   (验证成功，创建 Session)
        │
        │ 5. 接受 Login Challenge
        ▼
┌──────────────────┐
│ OneAuth Backend  │ POST /api/hydra/login/accept
└───────┬──────────┘
        │
        │ 6. 调用 Hydra Admin API
        ▼
┌────────────────┐
│     Hydra      │ PUT /admin/oauth2/auth/requests/login/accept
└───────┬────────┘
        │
        │ 7. 重定向回 Client (带 authorization code)
        ▼
┌────────────────┐
│  Synnovator    │ /callback?code=xxx&state=xxx
│   Frontend     │
└───────┬────────┘
        │
        │ 8. 调用 Backend 换取 Token
        ▼
┌────────────────┐
│   Backend      │   { code, code_verifier }
└───────┬────────┘
        │
        │ 9. 调用 Hydra Token Endpoint
        ▼
┌────────────────┐
│     Hydra      │ POST /oauth2/token
└───────┬────────┘   { grant_type=authorization_code, code, code_verifier }
        │
        │ 10. 返回 Tokens
        ▼
┌────────────────┐
│  Synnovator    │ { access_token, refresh_token, id_token }
│   Backend      │
└───────┬────────┘
        │
        │ 11. 创建本地用户，返回完整信息
        ▼
┌────────────────┐
│  Synnovator    │ 保存 Tokens，登录完成
│   Frontend     │
└────────────────┘
```

---

### 场景 B: 手机验证码登录

流程与密码登录类似，区别在于步骤 3-4:

#### 1. 初始化登录流程

```typescript
const flow = await initLoginFlow()
```

#### 2. 发送验证码

```typescript
await sendKratosLoginCode(flow.id, '+8613800138000')
```

**Backend 流程**:
```
Frontend -> Kratos (POST /self-service/login/flows)
         -> Kratos 生成验证码
         -> Kratos Courier
         -> OneAuth Backend (/api/kratos/courier)
         -> 阿里云 SMS
```

#### 3. 提交验证码

```typescript
await submitLoginCode(flow.id, '+8613800138000', '123456')
```

**Kratos 操作**:
- 验证验证码
- 创建 Session
- 返回成功

后续步骤与密码登录相同（接受 Login Challenge → 换取 Token）。

---

## Token 刷新流程

### 统一 Token 刷新服务

所有产品（Web、小程序）统一使用 OneAuth 提供的 Token 刷新 API。

---

### 流程详解

#### 1. Frontend 检测 Token 即将过期

**Frontend** (Synnovator Web):
```javascript
// 在 HTTP 拦截器中自动检测
if (response.status === 401 || isTokenExpired()) {
  // 触发 Token 刷新
  await refreshAccessToken()
}
```

---

#### 2. 调用 OneAuth 统一刷新 API

**Frontend**:
```javascript
// frontend/src/services/oauth2Service.js (行 256-294)
export async function refreshAccessToken(refreshToken) {
  const ONEAUTH_URL = import.meta.env.VITE_ONEAUTH_URL || 'http://localhost:8080'

  const response = await fetch(`${ONEAUTH_URL}/api/oauth/refresh`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      refresh_token: refreshToken,
    }),
  })

  const data = await response.json()

  return {
    access_token: data.access_token,
    refresh_token: data.refresh_token || refreshToken,
    expires_in: data.expires_in,
    token_type: data.token_type || 'Bearer',
  }
}
```

---

#### 3. OneAuth Backend 代理刷新请求

**Backend** (`internal/server/api.go:1291-1433`):
```go
func (s *APIServer) handleOAuthRefresh(w http.ResponseWriter, r *http.Request) {
    // 1. 解析请求
    var req struct {
        RefreshToken string `json:"refresh_token"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // 2. 验证 refresh_token 格式
    if !strings.HasPrefix(req.RefreshToken, "ory_rt_") {
        // 返回错误
        return
    }

    // 3. 调用 Hydra Token Endpoint
    tokenResponse, err := s.refreshHydraToken(r.Context(), req.RefreshToken)

    // 4. 返回新的 Tokens
    respondJSON(w, http.StatusOK, tokenResponse)
}

func (s *APIServer) refreshHydraToken(ctx context.Context, refreshToken string) (map[string]interface{}, error) {
    tokenEndpoint := fmt.Sprintf("%s/oauth2/token", s.config.HydraPublicURL)

    // 构建请求
    formData := url.Values{}
    formData.Set("grant_type", "refresh_token")
    formData.Set("refresh_token", refreshToken)

    req, _ := http.NewRequestWithContext(ctx, http.MethodPost, tokenEndpoint, strings.NewReader(formData.Encode()))
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

    // 发送请求
    resp, err := s.httpClient.Do(req)
    // 解析响应并返回
    // ...
}
```

---

#### 4. Hydra 颁发新 Token

**Hydra Token Endpoint**:
```
POST /oauth2/token
Content-Type: application/x-www-form-urlencoded

grant_type=refresh_token&refresh_token=ory_rt_xxx

Response:
{
  "access_token": "ory_at_new_xxx",
  "refresh_token": "ory_rt_new_xxx",
  "expires_in": 3600,
  "token_type": "Bearer"
}
```

---

#### 5. Frontend 更新 Token

```javascript
localStorage.setItem('syntrust_access_token', data.access_token)
localStorage.setItem('syntrust_refresh_token', data.refresh_token)

// 重试原始请求
return retryOriginalRequest()
```

---

### Token 刷新流程图

```
┌────────────────┐
│   Frontend     │
│ (Web/小程序)   │
└───────┬────────┘
        │
        │ 1. 检测到 401 或 Token 即将过期
        │    refresh_token = "ory_rt_xxx"
        ▼
┌──────────────────┐
│ OneAuth Backend  │ POST /api/oauth/refresh
│   (Port 8080)    │ { "refresh_token": "ory_rt_xxx" }
└───────┬──────────┘
        │
        │ 2. 验证格式，代理到 Hydra
        ▼
┌────────────────┐
│     Hydra      │ POST /oauth2/token
│  (Port 4444)   │ grant_type=refresh_token&refresh_token=ory_rt_xxx
└───────┬────────┘
        │
        │ 3. 验证 refresh_token 有效性
        │    颁发新的 access_token 和 refresh_token
        ▼
┌──────────────────┐
│ OneAuth Backend  │ 返回新 Tokens
└───────┬──────────┘
        │
        │ 4. 返回新 Tokens
        ▼
┌────────────────┐
│   Frontend     │ 保存新 Tokens，重试请求
└────────────────┘
```

---

## 用户登出流程

### 流程概述

登出需要:
1. 撤销 Hydra Tokens (Access Token + Refresh Token)
2. 清除 Kratos Session
3. 清除 Frontend 本地存储

---

### 详细步骤

#### 1. Frontend 发起登出

**Frontend**:
```javascript
// frontend/src/services/oauth2Service.js (行 300-328)
export async function revokeToken(token) {
  const params = new URLSearchParams({
    token: token,
    client_id: OAUTH_CONFIG.clientId,
  })

  const response = await fetch(OAUTH_CONFIG.revokeUrl, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/x-www-form-urlencoded',
    },
    body: params.toString(),
  })

  // Revoke 接口可能返回 200 或 204
  if (!response.ok && response.status !== 204) {
    console.warn('Token revoke failed')
  }
}
```

**Hydra Revoke Endpoint**:
```
POST /oauth2/revoke
Content-Type: application/x-www-form-urlencoded

token={access_token_or_refresh_token}&client_id=oneauth-web
```

---

#### 2. 清除 Kratos Session

**Frontend**:
```javascript
// 调用 Kratos Logout API
await fetch('/self-service/logout/browser', {
  method: 'GET',
  credentials: 'include',
})
```

**Kratos 操作**:
- 使 Session Cookie 失效
- 删除 Session 记录

---

#### 3. 清除本地存储

**Frontend**:
```javascript
localStorage.removeItem('syntrust_access_token')
localStorage.removeItem('syntrust_refresh_token')
localStorage.removeItem('syntrust_user')
localStorage.removeItem('syntrust_login_status')

// 跳转到登录页
window.location.href = '/login'
```

---

### 登出流程图

```
┌────────────────┐
│   Frontend     │
└───────┬────────┘
        │
        │ 1. 用户点击登出
        ▼
┌────────────────┐
│     Hydra      │ POST /oauth2/revoke
└───────┬────────┘   (撤销 Access Token 和 Refresh Token)
        │
        │ 2. 清除 Kratos Session
        ▼
┌────────────────┐
│    Kratos      │ GET /self-service/logout/browser
└───────┬────────┘
        │
        │ 3. 清除本地存储
        ▼
┌────────────────┐
│   Frontend     │ 跳转到登录页
└────────────────┘
```

---

## 修改密码流程

### 场景: 用户已登录，修改密码

---

### 流程详解

#### 1. 初始化 Settings Flow

**Frontend**:
```typescript
const flow = await fetch('/self-service/settings/browser', {
  method: 'GET',
  credentials: 'include',
}).then(r => r.json())
```

---

#### 2. 提交新密码

**Frontend**:
```typescript
const response = await fetch(`/self-service/settings/flows?id=${flow.id}`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  credentials: 'include',
  body: JSON.stringify({
    method: 'password',
    password: newPassword,
  }),
})
```

**Kratos 操作**:
1. 验证用户已登录（检查 Session Cookie）
2. 验证密码强度
3. 更新 Identity 中的密码凭证
4. 返回成功响应

---

#### 3. 完成修改

```typescript
message.success('密码修改成功')
```

---

### 场景: 忘记密码（Recovery Flow）

#### 1. 初始化 Recovery Flow

```typescript
const flow = await fetch('/self-service/recovery/browser', {
  method: 'GET',
}).then(r => r.json())
```

---

#### 2. 提交邮箱或手机号

```typescript
await fetch(`/self-service/recovery/flows?id=${flow.id}`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    method: 'code',
    email: 'user@example.com', // 或 phone: '+8613800138000'
  }),
})
```

**Kratos 操作**:
- 生成 Recovery Code
- 通过 Courier 发送验证码

---

#### 3. 提交验证码和新密码

```typescript
await fetch(`/self-service/recovery/flows?id=${flow.id}`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    method: 'code',
    code: '123456',
    password: 'newPassword123',
  }),
})
```

**Kratos 操作**:
- 验证验证码
- 更新密码
- 创建新 Session（自动登录）

---

## 微信登录流程

### 场景: Web 端微信扫码登录

---

### 流程详解

#### 1. 用户点击微信登录

**Frontend** (OneAuth Web):
```typescript
// web/src/components/SocialLogin/index.tsx
const handleWeChatLogin = () => {
  // 跳转到微信登录端点
  window.location.href = '/wechat/auth?login_challenge=' + loginChallenge
}
```

---

#### 2. OneAuth Backend 重定向到微信

**Backend** (`internal/server/api.go`):
```go
func (s *APIServer) handleWeChatAuth(w http.ResponseWriter, r *http.Request) {
    loginChallenge := r.URL.Query().Get("login_challenge")

    // 构造微信授权 URL
    wechatAuthURL := fmt.Sprintf(
        "https://open.weixin.qq.com/connect/qrconnect?appid=%s&redirect_uri=%s&response_type=code&scope=snsapi_login&state=%s",
        wechatAppID,
        url.QueryEscape(wechatCallbackURL),
        loginChallenge, // 将 login_challenge 放在 state 中
    )

    http.Redirect(w, r, wechatAuthURL, http.StatusFound)
}
```

---

#### 3. 用户扫码授权

微信展示二维码，用户扫码并授权。

---

#### 4. 微信回调 OneAuth

```
WeChat -> OneAuth Backend (/wechat/callback?code=xxx&state=login_challenge)
```

**Backend**:
```go
func (s *APIServer) handleWeChatCallback(w http.ResponseWriter, r *http.Request) {
    wechatCode := r.URL.Query().Get("code")
    loginChallenge := r.URL.Query().Get("state")

    // 1. 用微信 code 换取 access_token
    wechatAccessToken, openID := exchangeWeChatCode(wechatCode)

    // 2. 获取微信用户信息
    userInfo := getWeChatUserInfo(wechatAccessToken, openID)

    // 3. 在 Kratos 中创建或获取用户
    kratosIdentity := createOrGetKratosIdentity(openID, userInfo)

    // 4. 接受 Hydra Login Challenge
    redirectTo := acceptHydraLoginRequest(loginChallenge, kratosIdentity.ID)

    // 5. 重定向到 Hydra
    http.Redirect(w, r, redirectTo, http.StatusFound)
}
```

后续流程与普通登录相同（Hydra 重定向到 Client → 换取 Token）。

---

## 小程序登录流程

### 场景: 微信小程序登录

小程序使用 OneAuth 提供的代理端点进行登录。

---

### 流程详解

#### 1. 小程序获取 wx.code

**Frontend** (WeChat Mini App):
```javascript
// frontend-wechat-app/src/utils/auth.ts
wx.login({
  success: (res) => {
    const wxCode = res.code
    // 调用 OneAuth 代理登录
    loginWithOneAuth(wxCode)
  }
})
```

---

#### 2. 调用 OneAuth 代理登录端点

**Frontend**:
```javascript
const response = await Taro.request({
  url: `${host.oneauth}/oauth/native/wechat`,
  method: 'POST',
  header: {
    'Content-Type': 'application/json',
  },
  data: {
    js_code: wxCode,
    client_id: host.hydraClientId,
    redirect_uri: 'http://localhost/callback',
    scope: 'openid profile offline',
    code_challenge: codeChallenge,
  },
})

const { access_token, refresh_token } = response.data

// 保存 Tokens
Taro.setStorageSync('token', `Bearer ${access_token}`)
Taro.setStorageSync('refreshToken', refresh_token)
```

---

#### 3. OneAuth Backend 处理小程序登录

**Backend** (`internal/server/api.go:1085-1250`):
```go
func (s *APIServer) handleNativeWeChat(w http.ResponseWriter, r *http.Request) {
    var req struct {
        JSCode        string `json:"js_code"`
        ClientID      string `json:"client_id"`
        RedirectURI   string `json:"redirect_uri"`
        Scope         string `json:"scope"`
        CodeChallenge string `json:"code_challenge"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // 1. 用 js_code 换取微信 OpenID
    miniSession, err := s.exchangeMiniProgramCode(r.Context(), req.JSCode)

    // 2. 在 Kratos 中创建或获取用户
    kratosIdentity := createOrGetKratosIdentity(miniSession.OpenID)

    // 3. 发起 Hydra OAuth2 流程（Native）
    loginChallenge := initiateHydraNativeAuth(...)

    // 4. 接受 Login Challenge
    redirectTo := acceptHydraLoginRequest(loginChallenge, kratosIdentity.ID)

    // 5. 跟随重定向，获取 authorization code
    authCode := followRedirectsAndGetCode(redirectTo)

    // 6. 用 authorization code 换取 Token
    tokens := exchangeCodeForToken(authCode, req.CodeVerifier)

    // 7. 返回 Tokens
    respondJSON(w, http.StatusOK, tokens)
}
```

---

#### 4. 小程序保存 Tokens

```javascript
Taro.setStorageSync('token', `Bearer ${access_token}`)
Taro.setStorageSync('refreshToken', refresh_token)
```

---

#### 5. 小程序 Token 刷新

与 Web 端相同，调用 OneAuth 统一刷新 API:

```javascript
const response = await Taro.request({
  url: `${host.oneauth}/api/oauth/refresh`,
  method: 'POST',
  header: { 'Content-Type': 'application/json' },
  data: { refresh_token: refreshToken },
})

const { access_token, refresh_token: newRefreshToken } = response.data
```

---

## 完整时序图

### 多产品统一认证架构

```
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│ Synnovator  │  │   WeChat    │  │   Future    │
│    Web      │  │  Mini App   │  │  Products   │
└──────┬──────┘  └──────┬──────┘  └──────┬──────┘
       │                │                │
       │ OAuth2 + PKCE  │ Native OAuth2  │ OAuth2
       └────────────────┴────────────────┘
                        │
                        ▼
       ┌────────────────────────────────────┐
       │         OneAuth Platform           │
       │                                    │
       │  ┌──────────┐  ┌──────┐  ┌──────┐ │
       │  │ Backend  │  │Kratos│  │Hydra │ │
       │  │   (Go)   │  │      │  │      │ │
       │  └──────────┘  └──────┘  └──────┘ │
       └────────────────────────────────────┘
                        │
                        ▼
       ┌────────────────────────────────────┐
       │      Business Backend APIs         │
       │  (Synnovator, Product2, ...)       │
       └────────────────────────────────────┘
```

---

## 用户设置流程

OneAuth 提供完整的用户设置管理功能，允许用户修改个人信息、密码、邮箱和手机号。

### 8.1 Settings Flow 概述

Kratos 的 Settings Flow 用于管理用户账户设置。OneAuth Web 提供了一个统一的设置页面（`/settings`），集成了所有账户管理功能。

```
┌────────────┐
│   用户     │
└─────┬──────┘
      │ 1. 访问 /settings
      ▼
┌────────────────┐
│  OneAuth Web   │
│  设置页面      │
└─────┬──────────┘
      │ 2. 初始化 Settings Flow
      ▼
┌────────────────┐
│    Kratos      │
│ Settings Flow  │
└─────┬──────────┘
      │ 3. 返回 Flow ID + UI Nodes
      ▼
┌────────────────┐
│  OneAuth Web   │
│  渲染表单      │
└─────┬──────────┘
      │ 4. 用户提交修改
      ▼
┌────────────────┐
│    Kratos      │
│  更新 Traits   │
└─────┬──────────┘
      │ 5. 返回更新结果
      ▼
┌────────────────┐
│  OneAuth Web   │
│  显示成功提示  │
└────────────────┘
```

---

### 8.2 修改个人信息流程

**支持字段**:
- `username`: 用户名（可选，3-30字符，支持字母、数字、`.`、`_`、`-`）
- `display_name`: 显示名称（可选，1-50字符，支持中文、Emoji）
- `name.first`: 名
- `name.last`: 姓

**流程**:

```typescript
// 1. 初始化 Settings Flow
const flow = await initSettingsFlow();

// 2. 提交个人信息修改
await updateProfileTraits(flow.id, {
  username: 'john.doe',
  display_name: 'John Doe',
  name: { first: 'John', last: 'Doe' }
});

// 3. 刷新 Flow 以获取最新数据
const newFlow = await initSettingsFlow();
```

**特点**:
- 所有字段都是可选的
- `username` 必须唯一，符合正则 `^[a-zA-Z0-9._-]+$`
- `display_name` 可以包含任意字符（中文、Emoji 等）
- 修改立即生效，无需验证

---

### 8.3 修改密码流程

**流程**:

```typescript
// 1. 初始化 Settings Flow
const flow = await initSettingsFlow();

// 2. 提交新密码
await changePassword(flow.id, 'NewPassword123!');

// 3. 密码修改成功，下次登录需使用新密码
```

**密码要求**:
- 最少 8 位字符
- 无其他复杂度要求（可根据需求配置）

**安全特性**:
- 需要用户已登录（Session Cookie）
- 旧密码会立即失效
- 不影响当前 Session

---

### 8.4 修改邮箱流程（两步验证）

邮箱修改需要两步验证流程：

**Step 1: 更新 traits.email**

```typescript
// 1. 初始化 Settings Flow
const flow = await initSettingsFlow();

// 2. 更新邮箱地址
await updateEmail(flow.id, 'newemail@example.com');
// 此时 traits.email 已更新，但未验证
```

**Step 2: 发送验证码**

```typescript
// 3. 发送邮箱验证码
const verificationFlow = await sendEmailVerification('newemail@example.com');
// 返回 verificationFlow.id 用于下一步
```

**Step 3: 验证邮箱**

```typescript
// 4. 用户输入验证码
await verifyEmail(verificationFlow.id, '123456');
// 验证成功后，邮箱会被添加到 verified_addresses
```

**时序图**:

```
用户              OneAuth Web         Kratos
 │                    │                  │
 │  填写新邮箱        │                  │
 ├───────────────────>│                  │
 │                    │  Settings Flow   │
 │                    ├─────────────────>│
 │                    │  更新 traits     │
 │                    │<─────────────────┤
 │                    │                  │
 │                    │ Verification Flow│
 │                    ├─────────────────>│
 │                    │  发送验证码      │
 │                    │<─────────────────┤
 │  收到邮件验证码    │                  │
 │<───────────────────┼──────────────────│
 │                    │                  │
 │  输入验证码        │                  │
 ├───────────────────>│                  │
 │                    │  验证码验证      │
 │                    ├─────────────────>│
 │                    │  标记为已验证    │
 │                    │<─────────────────┤
 │  验证成功          │                  │
 │<───────────────────┤                  │
```

**关键点**:
- `traits.email` 立即更新
- `verified_addresses` 需要验证后才更新
- 旧邮箱地址保留在 `verified_addresses` 历史记录中

---

### 8.5 修改手机号流程（两步验证）

手机号修改流程与邮箱类似：

**Step 1: 更新 traits.phone**

```typescript
const flow = await initSettingsFlow();
await updatePhone(flow.id, '+8613900139000');
```

**Step 2: 发送短信验证码**

```typescript
const verificationFlow = await sendPhoneVerification('+8613900139000');
```

**Step 3: 验证手机号**

```typescript
await verifyPhone(verificationFlow.id, '123456');
```

**手机号格式**:
- 使用 E.164 国际标准格式
- 示例：`+8613800138000`（中国）
- 前端会自动进行格式标准化

**速率限制**:
- 60 秒内只能发送一次验证码
- 前端显示倒计时

---

### 8.6 OneAuth Web 设置页面实现

OneAuth Web 提供了完整的设置页面 UI：

**页面结构**:

```tsx
// /settings?tab=profile
<SettingsPage>
  <Tabs>
    <Tab key="profile">
      <ProfileEditForm />        // 修改个人信息
    </Tab>
    <Tab key="password">
      <PasswordChangeForm />     // 修改密码
    </Tab>
    <Tab key="email">
      <EmailChangeForm />        // 修改邮箱（两步）
    </Tab>
    <Tab key="phone">
      <PhoneChangeForm />        // 修改手机号（两步）
    </Tab>
  </Tabs>
</SettingsPage>
```

**组件特性**:
- 使用 Ant Design 组件库
- 表单验证（前端 + 后端）
- 错误提示和成功反馈
- 加载状态管理
- 验证码倒计时

**从个人中心跳转**:

```tsx
// UserProfile 组件提供按钮跳转
<Button onClick={() => navigate('/settings?tab=profile')}>
  编辑个人信息
</Button>
<Button onClick={() => navigate('/settings?tab=password')}>
  修改密码
</Button>
<Button onClick={() => navigate('/settings?tab=email')}>
  绑定/更换邮箱
</Button>
<Button onClick={() => navigate('/settings?tab=phone')}>
  绑定/更换手机号
</Button>
```

---

### 8.7 Settings API 端点汇总

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/settings/profile` | POST | 更新个人信息 |
| `/api/settings/password` | POST | 修改密码 |
| `/api/settings/email` | POST | 更新邮箱地址 |
| `/api/settings/email/verify/send` | POST | 发送邮箱验证码 |
| `/api/settings/email/verify` | POST | 验证邮箱 |
| `/api/settings/phone` | POST | 更新手机号 |
| `/api/settings/phone/verify/send` | POST | 发送短信验证码 |
| `/api/settings/phone/verify` | POST | 验证手机号 |

**注**: 所有端点都需要 Kratos Session Cookie 认证。

---

## 总结

### 核心职责划分

| 组件 | 职责 |
|------|------|
| **Kratos** | 用户身份管理、注册、登录、验证码、Session |
| **Hydra** | OAuth2 授权、Token 颁发、Token 刷新、Token 撤销 |
| **OneAuth Backend** | 桥接 Kratos 和 Hydra、统一 API、微信登录、SMS 发送 |
| **OneAuth Web** | 统一登录/注册页面、OAuth2 UI |
| **产品 Frontend** | 发起 OAuth2 请求、管理 Token、调用业务 API |
| **产品 Backend** | 业务逻辑、Token 验证、用户数据管理 |

---

### 关键流程

1. **注册**: Kratos Code → 创建 Identity → 设置密码 (OneAuth Backend)
2. **登录**: Kratos Password/Code → Hydra OAuth2 → Tokens
3. **刷新**: OneAuth 统一 API → Hydra Token Endpoint
4. **登出**: 撤销 Hydra Tokens + 清除 Kratos Session
5. **用户设置**: Settings Flow → 更新 Traits → Verification Flow（邮箱/手机）
6. **微信登录**: 微信 OAuth → Kratos Identity → Hydra OAuth2

---

### 未来扩展

- 添加更多社交登录（GitHub、Google 等）
- 实现 MFA（多因素认证）
- Token Rotation（自动轮换 Refresh Token）
- Rate Limiting（API 限流）
- Audit Logs（操作审计日志）

---

**文档维护**: OneAuth Architecture Team
**最后更新**: 2025-12-05
**版本**: v1.1

**更新记录**:
- v1.1 (2025-12-05): 新增用户设置流程章节（第8章）
- v1.0 (2025-12-01): 初始版本
