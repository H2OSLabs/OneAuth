# OneAuth 系统实现文档

**版本**: v2.2.0
**最后更新**: 2025-12-01
**状态**: ✅ 生产就绪

---

## 目录

- [系统概述](#系统概述)
- [整体架构](#整体架构)
- [核心组件](#核心组件)
- [API 接口](#api-接口)
- [集成方案](#集成方案)
- [认证流程](#认证流程)
- [时序图](#时序图)
- [部署架构](#部署架构)
- [扩展策略](#扩展策略)

---

## 系统概述

OneAuth 是基于 **Ory Kratos** 和 **Ory Hydra** 构建的统一身份认证系统，为 Synnovator 项目提供：

- **多端认证**：Web 端、微信小程序端
- **多种登录方式**：密码登录、短信验证码登录、微信登录
- **标准协议**：OAuth2/OIDC、Session Cookie
- **灵活扩展**：SMS、微信等第三方集成

### 技术栈

| 组件 | 技术 | 版本 | 说明 |
|------|------|------|------|
| OneAuth | Go | 1.21+ | 扩展服务（SMS、微信） |
| Kratos | Ory Kratos | 25.4.0 | 身份认证管理 |
| Hydra | Ory Hydra | 25.4.0 | OAuth2/OIDC Provider |
| Frontend | React + Vite | - | Web 前端 |
| Frontend-WeChat | Taro + React | 4.1.2 | 微信小程序 |
| Backend | Elixir/Phoenix | - | 业务后端 |
| Database | PostgreSQL | 14+ | 数据存储 |

---

## 整体架构

### 1. 系统架构图

```
┌─────────────────────────────────────────────────────────────────────┐
│                           客户端层                                    │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐                │
│  │   Web 端    │  │  小程序端   │  │  业务后端   │                │
│  │  (React)    │  │   (Taro)    │  │  (Elixir)   │                │
│  └─────────────┘  └─────────────┘  └─────────────┘                │
└─────────────────────────────────────────────────────────────────────┘
           │                 │                 │
           │                 │                 │
           ▼                 ▼                 ▼
┌─────────────────────────────────────────────────────────────────────┐
│                        OneAuth 服务层                                │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │                    OneAuth-Web (:80)                         │  │
│  │  • 静态文件服务                                                │  │
│  │  • 登录/注册 UI                                                │  │
│  │  • Kratos 代理                                                 │  │
│  └──────────────────────────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────────────────────────┐  │
│  │                    OneAuth API (:8080)                       │  │
│  │  • SMS 短信集成 (/api/sms/*)                                   │  │
│  │  • 微信 OAuth (/wechat/*)                                      │  │
│  │  • 小程序登录 (/oauth/native/wechat)                           │  │
│  │  • Web OAuth2 (/api/hydra/login/accept,                       │  │
│  │                /api/hydra/consent/accept)                      │  │
│  │  • ✨ 统一 Token 刷新 (/api/oauth/refresh)                     │  │
│  │  • ✨ 统一登出服务 (/api/oauth/logout)                         │  │
│  │  • Token 验证 (/oauth/token/verify)                            │  │
│  │  • Kratos Courier (/api/kratos/courier)                       │  │
│  │  • Hydra Broker (/hydra/login, /hydra/consent)                │  │
│  └──────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
           │                 │                 │
           ▼                 ▼                 ▼
┌─────────────────────────────────────────────────────────────────────┐
│                        核心认证层                                     │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐             │
│  │   Kratos     │  │    Hydra     │  │  Aliyun SMS  │             │
│  │   (:4433)    │  │   (:4444)    │  │              │             │
│  │   (:4434)    │  │   (:4445)    │  │              │             │
│  └──────────────┘  └──────────────┘  └──────────────┘             │
└─────────────────────────────────────────────────────────────────────┘
           │                 │
           ▼                 ▼
┌─────────────────────────────────────────────────────────────────────┐
│                        数据存储层                                     │
│  ┌──────────────┐  ┌──────────────┐                                │
│  │  Kratos DB   │  │   Hydra DB   │                                │
│  │ (PostgreSQL) │  │ (PostgreSQL) │                                │
│  └──────────────┘  └──────────────┘                                │
└─────────────────────────────────────────────────────────────────────┘
```

### 2. 组件关系图

```
┌────────────────────────────────────────────────────────────────┐
│                        Frontend (Web)                          │
│  • React + Vite                                                │
│  • ✅ OAuth2 Authorization Code + PKCE (已实现，推荐)           │
│  • ✅ Bearer Token 认证 (localStorage)                          │
│  • ✅ 通过 OneAuth 统一登录页完成 Kratos 认证                    │
│  • ✅ Backend 代理模式：Token 交换由 Backend 完成                │
│  • Session Cookie 模式（兼容）                                   │
└────────────────────────────────────────────────────────────────┘
                           │
                           │ OAuth2 授权流程
                           │ (Hydra → OneAuth 登录页)
                           ▼
┌────────────────────────────────────────────────────────────────┐
│                    OneAuth-Web (:8081)                         │
│  • 统一登录/注册页面                                             │
│  • Kratos Flow UI                                              │
│  • 密码登录、验证码登录、微信扫码登录                              │
│  • 登录后处理 OAuth2 login/consent challenge                    │
└────────────────────────────────────────────────────────────────┘
                           │
                           ▼
                    ┌─────────────┐
                    │   Kratos    │
                    │   + Hydra   │
                    └─────────────┘


┌────────────────────────────────────────────────────────────────┐
│                    Frontend-WeChat-App (小程序)                 │
│  • Taro + React                                                │
│  • 微信小程序原生登录                                             │
│  • OAuth2 Native API + PKCE                                    │
│  • Bearer Token 认证                                            │
│  • API: http://oneauth:8080/oauth/native/wechat                │
└────────────────────────────────────────────────────────────────┘
                           │
                           │ OAuth2 Token
                           │ (access_token)
                           ▼
┌────────────────────────────────────────────────────────────────┐
│                      Backend (Elixir)                          │
│  • Phoenix Framework                                           │
│  • Token Introspection (Hydra Admin API)                       │
│  • API: http://hydra:4445/admin/oauth2/introspect              │
│  • ✅ 支持 Web OAuth2 Token 验证                                │
│  • ✅ 代理 Token 交换：接收 code + code_verifier，返回完整 Token│
│  • ⚠️ Session Cookie 模式（兼容，需转发到 Kratos）               │
└────────────────────────────────────────────────────────────────┘

注：
- Frontend (Web) 和 Frontend-WeChat-App 是平级关系
- **Web 端支持两种模式**:
  - **✅ OAuth2 模式 (推荐，已实现)**: Authorization Code + PKCE 流程，使用 Bearer Token
    - Frontend 生成 PKCE 参数，发起授权请求
    - OneAuth 统一登录页完成 Kratos 认证
    - Backend 使用 code + code_verifier 向 Hydra 交换 Token
    - Backend 返回 access_token、refresh_token 和用户信息
  - **Session Cookie 模式 (兼容)**: 使用 OneAuth 统一登录页，通过 Session Cookie 认证
- 小程序端直接调用 OAuth2 Native API，通过 Bearer Token 认证
- ✅ **Backend OAuth2 集成已完成**：Web 端和小程序端均已完成 Token 验证集成
```

---

## 核心组件

### 1. OneAuth 服务

**职责**：提供 Kratos/Hydra 不支持的扩展功能

**配置文件**：[config.go](d:/Work/h2os.cloud/one-auth/internal/config/config.go:1)

**核心配置**：

```go
type Config struct {
    // 服务端口
    APIAddr string // :8080
    WebAddr string // :80

    // Kratos 连接
    KratosPublicURL string // http://kratos:4433
    KratosAdminURL  string // http://kratos:4434

    // Hydra 连接
    HydraAdminURL   string // http://hydra:4445
    HydraPublicURL  string // http://hydra:4444
    HydraAdminToken string

    // 微信配置
    WeChat     *WeChatConfig      // 网页版
    WeChatMini *WeChatMiniConfig  // 小程序

    // Native OAuth
    NativeOAuth *NativeOAuthConfig

    // SMS 配置
    SMS *SMSConfig
}
```

**启动流程**：[main.go](d:/Work/h2os.cloud/one-auth/cmd/one-auth/main.go:21-82)

```
1. 加载配置 (环境变量)
2. 验证配置 (SMS/WeChat 凭证)
3. 启动 API 服务器 (:8080)
4. 启动 Web 服务器 (:80)
5. 优雅关闭
```

### 2. Ory Kratos

**职责**：身份管理、认证流程

**端口**：
- Public API: `:4433` (客户端直接调用)
- Admin API: `:4434` (OneAuth 内部调用)

**核心功能**：
- 登录流程 (`/self-service/login/*`)
- 注册流程 (`/self-service/registration/*`)
- 密码方法 (password)
- 验证码方法 (code)
- 会话管理 (`/sessions/whoami`)

**Kratos 配置示例**：

```yaml
# kratos.yml
selfservice:
  flows:
    login:
      enabled: true
      ui_url: http://localhost:80/login
    registration:
      enabled: true
      ui_url: http://localhost:80/registration

  methods:
    password:
      enabled: true
    code:
      enabled: true
      config:
        # SMS 通过 OneAuth Courier 发送
        courier:
          http:
            url: http://oneauth:8080/api/kratos/courier
            headers:
              X-API-Key: internal-kratos-courier-key
```

### 3. Ory Hydra

**职责**：OAuth2/OIDC Provider

**端口**：
- Public API: `:4444` (OAuth2 端点)
- Admin API: `:4445` (管理接口)

**核心功能**：
- 授权端点 (`/oauth2/auth`)
- Token 端点 (`/oauth2/token`)
- Token 自省 (`/admin/oauth2/introspect`)
- 客户端管理 (`/admin/clients`)

**Hydra OAuth2 Clients**：

```bash
# Web 应用客户端
hydra clients create \
  --endpoint http://hydra:4445 \
  --id oneauth-web \
  --secret <secret> \
  --grant-types authorization_code,refresh_token \
  --response-types code,id_token \
  --scope openid,profile,email,offline \
  --callbacks http://localhost:3000/callback

# 小程序客户端 (PKCE)
hydra clients create \
  --endpoint http://hydra:4445 \
  --id oneauth-wechat-mini \
  --grant-types authorization_code,refresh_token \
  --response-types code,id_token \
  --scope openid,profile,offline \
  --callbacks https://oneauth.local/oauth/native/callback \
  --token-endpoint-auth-method none
```

### 4. Frontend (Web)

**技术栈**：React + Vite

**认证方式**：使用 **OneAuth 统一登录页**

**集成方式**：

Frontend 不直接集成 Kratos SDK，而是使用 OneAuth 提供的统一登录页面：

```javascript
// authService.js

const ONEAUTH_LOGIN_URL = 'http://localhost:80/login'

// 跳转到 OneAuth 统一登录页
export const redirectToLogin = (returnUrl = '/') => {
  const params = new URLSearchParams({
    return_to: returnUrl
  })
  window.location.href = `${ONEAUTH_LOGIN_URL}?${params}`
}

// 检查登录状态（通过 Kratos Session）
export const checkLoginStatus = async () => {
  try {
    const response = await fetch('http://localhost:4433/sessions/whoami', {
      credentials: 'include' // 携带 Cookie
    })
    if (response.ok) {
      const session = await response.json()
      return { loggedIn: true, user: session.identity }
    }
  } catch (error) {
    console.log('Not logged in')
  }
  return { loggedIn: false }
}

// 登出
export const logout = async () => {
  // 创建登出流程
  const logoutFlow = await fetch('http://localhost:4433/self-service/logout/browser', {
    credentials: 'include'
  }).then(r => r.json())

  // 执行登出
  window.location.href = logoutFlow.logout_url
}
```

**OneAuth 登录页特性**：
- 密码登录
- 短信验证码登录
- 微信扫码登录
- 统一的 UI/UX

**认证方式**：
- ✅ **OAuth2 Bearer Token (推荐，已实现)**：通过 Backend 代理完成 Token 交换
- Session Cookie (HttpOnly, Secure, SameSite) - 兼容模式

**Backend 集成状态**：
- ✅ 小程序端已通过 OAuth2 Token 访问 Backend
- ✅ **Web 端通过 OAuth2 访问 Backend（已实现）**
  - Backend 向 Hydra 交换 Token 并验证 PKCE
  - Backend 返回 Token 和用户信息给 Frontend
  - Frontend 后续请求携带 `Authorization: Bearer <token>`
- ⚠️ 兼容模式：Web 端使用 Session Cookie，Backend 需要转发 Cookie 到 Kratos 验证

### 5. Frontend-WeChat-App (小程序)

**技术栈**：Taro + React

**认证流程**：[oneauth.ts](D:/Work/h2os.cloud/synnovator-collection/frontend-wechat-app/src/apis/oneauth.ts:13-35)

**核心方法**：

```typescript
import Taro from '@tarojs/taro'

// 微信小程序登录
export async function nativeWechatLogin(params: {
  jsCode: string
  phoneCode: string
  codeVerifier: string
}): Promise<NativeLoginResponse> {
  const response = await Taro.request({
    url: `${host.oneauth}/oauth/native/wechat`,
    method: 'POST',
    data: {
      client_id: 'oneauth-wechat-mini',
      js_code: params.jsCode,
      phone_code: params.phoneCode,
      code_verifier: params.codeVerifier,
      scope: 'openid profile offline',
    },
  })
  return response.data
}
```

**认证方式**：Bearer Token (OAuth2 Access Token)

### 6. Backend (Elixir)

**技术栈**：Phoenix Framework

**Token 验证**：

```elixir
# 业务后端中间件伪代码
defmodule SynnovatorWeb.Auth.TokenVerifier do
  def verify_token(token) do
    # 调用 Hydra Token Introspection
    case HTTPoison.post(
      "http://hydra:4445/admin/oauth2/introspect",
      {:form, [token: token]},
      [{"Authorization", "Bearer #{hydra_admin_token}"}]
    ) do
      {:ok, %{status_code: 200, body: body}} ->
        %{"active" => true, "sub" => subject} = Jason.decode!(body)
        {:ok, subject}
      _ ->
        {:error, :invalid_token}
    end
  end
end
```

---

## API 接口

### 1. Kratos API (Frontend 使用)

**Base URL**: `http://localhost:4433`

#### 登录流程

```http
# 1. 创建登录流程
GET /self-service/login/browser?return_to=/dashboard
Response: { "id": "flow-id", "ui": {...} }

# 2. 提交登录
POST /self-service/login?flow=flow-id
Body: {
  "method": "password",
  "identifier": "user@example.com",
  "password": "Password123!",
  "csrf_token": "..."
}

# 3. 获取会话
GET /sessions/whoami
Cookie: ory_kratos_session=...
Response: { "identity": {...}, "active": true }
```

#### 验证码登录

```http
# 1. 创建登录流程
GET /self-service/login/browser

# 2. 提交手机号（触发 SMS 发送）
POST /self-service/login?flow=flow-id
Body: {
  "method": "code",
  "identifier": "+8613800138000"
}

# 3. 提交验证码
POST /self-service/login?flow=flow-id
Body: {
  "method": "code",
  "code": "123456"
}
```

### 2. OneAuth API

**Base URL**: `http://localhost:8080`

#### SMS 短信接口

```http
# Kratos Courier 内部调用（OneAuth 自动处理）
POST /api/kratos/courier
Headers:
  X-API-Key: internal-kratos-courier-key
Body: {
  "to": "+8613800138000",
  "code": "123456"
}
```

#### 微信小程序登录

```http
POST /oauth/native/wechat
Body: {
  "client_id": "oneauth-wechat-mini",
  "js_code": "061abc2w3xyz789",
  "phone_code": "abcd1234xyz",
  "code_verifier": "dBjftJeZ292sAKC4v...",
  "scope": "openid profile offline"
}

Response: {
  "access_token": "ory_at_abc123...",
  "refresh_token": "ory_rt_xyz789...",
  "id_token": "eyJhbGciOiJSUzI1NiIs...",
  "expires_in": 3599,
  "subject": "wechat-mini:unionid_abc123",
  "phone_number": "+8613800138000"
}
```

#### Token 验证（业务后端使用）

```http
POST /oauth/token/verify
Body: {
  "token": "ory_at_abc123..."
}

Response: {
  "active": true,
  "sub": "wechat-mini:unionid_abc123",
  "client_id": "oneauth-wechat-mini",
  "scope": "openid profile offline",
  "exp": 1732012345,
  "phone_number": "+8613800138000"
}
```

### 3. Hydra API

**Public URL**: `http://localhost:4444`
**Admin URL**: `http://localhost:4445`

#### OAuth2 授权码流程（标准）

```http
# 1. 授权端点
GET /oauth2/auth?client_id=oneauth-web
  &redirect_uri=http://localhost:3000/callback
  &response_type=code
  &scope=openid profile email
  &state=random-state
  &code_challenge=E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM
  &code_challenge_method=S256

# 2. Token 端点
POST /oauth2/token
Body: {
  "grant_type": "authorization_code",
  "code": "auth_code_from_callback",
  "redirect_uri": "http://localhost:3000/callback",
  "client_id": "oneauth-web",
  "code_verifier": "dBjftJeZ292sAKC4v..."
}

Response: {
  "access_token": "ory_at_...",
  "refresh_token": "ory_rt_...",
  "id_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "bearer",
  "expires_in": 3599
}
```

#### Token 自省（业务后端）

```http
POST /admin/oauth2/introspect
Headers:
  Authorization: Bearer <hydra_admin_token>
Body: {
  "token": "ory_at_..."
}

Response: {
  "active": true,
  "scope": "openid profile",
  "client_id": "oneauth-web",
  "sub": "user-uuid-123",
  "exp": 1732012345,
  "iat": 1732008745
}
```

---

## 集成方案

### 1. Web 端集成 (React)

Web 端支持两种集成模式：

#### 模式 A: OAuth2 模式 (✅ 推荐，已全面实现)

**完整流程图** (Synnovator 实现):

```
1. 业务前端 (Synnovator :3000)
   └─ 点击登录 → initiateOAuth2Login()
      └─ 生成 PKCE (code_verifier + code_challenge)
      └─ 保存 code_verifier 到 sessionStorage
      └─ 跳转 → http://localhost:4444/oauth2/auth?client_id=synnovator-web&...

2. Hydra OAuth2 Server (:4444)
   └─ 检查 login_challenge
   └─ 重定向 → http://localhost:8081/login?login_challenge=xxx

3. OneAuth 统一登录页 (:8081)
   └─ 用户输入密码/短信验证码/邮箱验证码/微信扫码
   └─ Kratos (:4433) 验证身份 → 获得 Session Cookie
   └─ 登录成功后 → LoginForm 检测 login_challenge 参数
   └─ 前端调用 → POST /api/hydra/login/accept?login_challenge=xxx
      └─ OneAuth API (:8080) 读取 Kratos Session Cookie
      └─ 调用 Hydra Admin API 接受登录挑战
      └─ 返回 { redirect_to: "hydra_url" }
   └─ 前端跳转 → window.location.href = redirect_to

4. Hydra Consent Flow (自动跳过)
   └─ skip_consent: true (客户端配置)
   └─ 自动生成授权码
   └─ 回调 → http://localhost:3000/callback?code=xxx&state=yyy

5. ✅ 业务前端 OAuth2Callback 组件 (Backend 代理模式)
   └─ 验证 state 参数 (CSRF 保护)
   └─ 从 sessionStorage 获取 code_verifier
   └─ ✅ 调用 Backend API (而不是直接调用 Hydra)
         └─ Body: { code, state, code_verifier }  ✅ PKCE
   └─ ✅ Backend (Elixir) 处理：
      └─ 用 code + code_verifier 向 Hydra 交换 Token
      └─ 调用 Hydra Userinfo API 获取用户详情
      └─ 可选：在 Backend 数据库中创建/更新用户记录
      └─ 返回：{ access_token, refresh_token, user, ... }
   └─ 前端保存 Token 和用户信息到 localStorage
      └─ syntrust_access_token
      └─ syntrust_refresh_token
      └─ syntrust_user
      └─ syntrust_login_status
   └─ 清理 sessionStorage (code_verifier, state)
   └─ 跳转到业务首页

6. 后续 API 请求
   └─ Authorization: Bearer <access_token>
   └─ Backend 通过 Hydra Token Introspection 验证
   └─ Token 过期时 Frontend 使用 refresh_token 刷新
```

**关键改进**：
- ✅ **Backend 代理 Token 交换**：增强安全性，Frontend 无需直接访问 Hydra
- ✅ **完整 PKCE 流程**：Frontend 生成 verifier，Backend 验证
- ✅ **用户信息集成**：Backend 调用 Userinfo，返回完整用户数据
- ✅ **灵活扩展**：Backend 可选择性地管理会话、权限等

**环境配置** (Synnovator 实现):

```bash
# 业务前端 (.env.dev - 注意 Vite 使用 .env.dev 而非 .env.development)
VITE_OAUTH_CLIENT_ID=synnovator-web  # 业务系统的 Hydra 客户端 ID
VITE_OAUTH_REDIRECT_URI=http://localhost:3000/callback
VITE_OAUTH_SCOPE=openid profile email offline
VITE_HYDRA_AUTHORIZE_URL=http://localhost:4444/oauth2/auth
VITE_HYDRA_TOKEN_URL=http://localhost:4444/oauth2/token  # 未使用，由 Backend 代理
VITE_HYDRA_REVOKE_URL=http://localhost:4444/oauth2/revoke
VITE_ONEAUTH_API_URL=http://localhost:8080
VITE_API_BASE_URL=http://localhost:4000/api/v2  # Backend API 地址

# 业务后端 (.env)
OAUTH_CALLBACK_URI=http://localhost:3000/callback  # 与前端一致
OAUTH_CLIENT_ID=synnovator-web
HYDRA_PUBLIC_URL=http://localhost:4444
HYDRA_ADMIN_URL=http://localhost:4445
CORS_ALLOWED_ORIGINS=http://localhost:3000  # ✅ CORS 配置
```

**关键配置** (Synnovator 实现):

```yaml
# Hydra 配置 (hydra/hydra.local.yml)
urls:
  login: http://localhost:8081/login        # OneAuth 统一登录页
  consent: http://localhost:8081/consent    # OneAuth consent 页（通常跳过）

# Hydra 客户端配置 (synnovator-web)
client_id: synnovator-web                   # 业务系统客户端
token_endpoint_auth_method: none            # ✅ 公共客户端，仅使用 PKCE
skip_consent: true                          # 跳过 consent 页面
redirect_uris:
  - http://localhost:3000/callback
  - http://localhost:3000/auth/callback     # 兼容旧路径
grant_types:
  - authorization_code
  - refresh_token
response_types:
  - code
  - id_token
scopes:
  - openid
  - profile
  - email
  - offline
```

**创建客户端命令**:
```bash
./bin/hydra.exe update oauth2-client synnovator-web \
  --endpoint http://127.0.0.1:4445 \
  --grant-type authorization_code \
  --grant-type refresh_token \
  --response-type code \
  --scope openid --scope profile --scope email --scope offline \
  --redirect-uri "http://localhost:3000/callback" \
  --token-endpoint-auth-method none  # ✅ PKCE only
```

**✅ 实现状态** (2025-11-30):
- ✅ **Synnovator 前端**：
  - `oauth2Service.js`: 完整 PKCE 实现，initiateOAuth2Login(), handleOAuth2Callback()
  - `OAuth2Callback.jsx`: 处理回调，调用 Backend API
  - `LoginPage.js`: 修复 returnUrl 提取 pathname
- ✅ **Synnovator 后端**：
  - `hydra_client.ex`: 支持 PKCE，exchange_code_for_token(code, code_verifier: verifier)
  - `endpoint.ex`: CORS 配置支持 credentials: true
- ✅ **OneAuth 统一登录页**：
  - LoginForm 处理 login_challenge (完整实现)
  - 支持所有登录方式：密码、短信验证码、邮箱验证码、微信扫码
- ✅ **OneAuth 后端 API**：
  - `/api/hydra/login/accept` (完整实现)
  - `/api/hydra/consent/accept` (可选，Synnovator 使用 skip_consent)
- ✅ **Hydra 客户端**：
  - `synnovator-web` 配置正确
  - `token_endpoint_auth_method: none` (PKCE only)
  - `skip_consent: true`
- ✅ **安全措施**：
  - PKCE (RFC 7636)：64字符 code_verifier，S256 code_challenge
  - State 参数：CSRF 保护
  - Token 刷新：refresh_token 支持
  - CORS：credentials: true，指定 allowed_origins

#### 模式 B: Session Cookie 模式 (兼容)

**架构**：

```
Frontend (React)
    ├─ 重定向到 OneAuth 统一登录页 (:80/login)
    ├─ Session Cookie → 登录后自动设置
    ├─ 检查登录状态 → Kratos /sessions/whoami (携带 Cookie)
    └─ API Requests → Backend (携带 Cookie，需转发到 Kratos 验证)
```

**登录流程代码示例**：

参考 [CLIENT_INTEGRATION_GUIDE.md - Session Cookie 模式](./CLIENT_INTEGRATION_GUIDE.md#session-cookie-模式集成-兼容) 获取完整代码示例。

**核心差异对比**：

| 项目 | OAuth2 模式 | Session Cookie 模式 |
|------|-----------|-------------------|
| **Token 存储** | localStorage | Cookie (HttpOnly) |
| **API 请求头** | `Authorization: Bearer <token>` | 自动携带 Cookie |
| **登录检查** | 验证 Token 有效期 | `GET /sessions/whoami` |
| **Token 刷新** | Refresh Token 自动刷新 | Session 过期需重新登录 |
| **跨域支持** | ✅ 完全支持 | ❌ 受 SameSite 限制 |
| **登录流程** | OAuth2 授权码 + PKCE | 直接跳转登录页 |

**OneAuth 统一登录页特性**（两种模式通用）：
- ✅ 密码登录
- ✅ 短信验证码登录
- ✅ 微信扫码登录
- ✅ 统一的 UI/UX，无需前端开发登录页

**Backend 集成状态**：
- ✅ 小程序端已通过 OAuth2 Token 访问 Backend
- ✅ **Web 端通过 OAuth2 访问 Backend（已实现，2025-11-30）**
  - 接收 Frontend 的 code + code_verifier (PKCE)
  - 向 Hydra 交换 Token 并验证 PKCE
  - 返回 access_token、refresh_token 和用户信息
- ⚠️ Session Cookie 模式下，Backend 需转发 Cookie 到 Kratos 验证（兼容方案）

### 2. 小程序端集成 (Taro)

**架构**：

```
Frontend-WeChat-App (Taro)
    ├─ wx.login() → 获取 js_code
    ├─ wx.getPhoneNumber() → 获取 phone_code
    ├─ OneAuth Native API → /oauth/native/wechat
    └─ Bearer Token → 后续请求携带
```

**登录流程代码**：

```tsx
// login.tsx
import Taro from '@tarojs/taro'
import { nativeWechatLogin } from '@/apis/oneauth'
import { generateCodeVerifier, generateCodeChallenge } from '@/utils/pkce'

async function handleWechatLogin() {
  try {
    // 1. 微信登录获取 js_code
    const { code: jsCode } = await Taro.login()

    // 2. 获取手机号授权码（用户点击按钮触发）
    const { code: phoneCode } = await getPhoneNumber()

    // 3. 生成 PKCE 参数
    const codeVerifier = generateCodeVerifier()
    const codeChallenge = generateCodeChallenge(codeVerifier)

    // 4. 调用 OneAuth 登录
    const response = await nativeWechatLogin({
      jsCode,
      phoneCode,
      codeVerifier,
      codeChallenge,
    })

    // 5. 保存 Token
    Taro.setStorageSync('token', `Bearer ${response.access_token}`)
    Taro.setStorageSync('refreshToken', response.refresh_token)
    Taro.setStorageSync('identitySubject', response.subject)

    // 6. 跳转首页
    Taro.switchTab({ url: '/pages/home/home' })
  } catch (error) {
    Taro.showToast({ title: '登录失败', icon: 'none' })
  }
}

// 获取手机号授权码
async function getPhoneNumber(): Promise<{ code: string }> {
  return new Promise((resolve, reject) => {
    // 需要在 button 组件中触发
    // <button open-type="getPhoneNumber" onGetPhoneNumber={...} />
  })
}
```

**API 请求拦截器**：

```typescript
// http.ts
import Taro from '@tarojs/taro'
import { refreshAccessToken } from '@/utils/auth'

Taro.addInterceptor((chain) => {
  const { requestParams } = chain
  const token = Taro.getStorageSync('token')

  // 自动添加 Authorization header
  if (token) {
    requestParams.header = {
      ...requestParams.header,
      Authorization: token,
    }
  }

  return chain.proceed(requestParams).then((response) => {
    // Token 过期自动刷新
    if (response.statusCode === 401) {
      return refreshAccessToken().then((newToken) => {
        requestParams.header.Authorization = newToken
        return chain.proceed(requestParams)
      })
    }
    return response
  })
})
```

### 3. 业务后端集成 (Elixir)

**架构**：

```
Backend (Elixir/Phoenix)
    ├─ Token 验证中间件
    ├─ Hydra Introspection → /admin/oauth2/introspect
    └─ 业务逻辑处理
```

**Token 验证伪代码**：

```elixir
# lib/synnovator_web/plugs/auth_plug.ex
defmodule SynnovatorWeb.Plugs.AuthPlug do
  import Plug.Conn
  alias Synnovator.Auth.TokenVerifier

  def init(opts), do: opts

  def call(conn, _opts) do
    with ["Bearer " <> token] <- get_req_header(conn, "authorization"),
         {:ok, claims} <- TokenVerifier.verify_token(token) do
      conn
      |> assign(:current_user, claims)
      |> assign(:user_id, claims["sub"])
    else
      _ ->
        conn
        |> put_status(401)
        |> Phoenix.Controller.json(%{error: "Unauthorized"})
        |> halt()
    end
  end
end

# lib/synnovator/auth/token_verifier.ex
defmodule Synnovator.Auth.TokenVerifier do
  def verify_token(token) do
    hydra_url = System.get_env("HYDRA_ADMIN_URL") || "http://hydra:4445"
    admin_token = System.get_env("HYDRA_ADMIN_TOKEN")

    case HTTPoison.post(
      "#{hydra_url}/admin/oauth2/introspect",
      {:form, [token: token]},
      [
        {"Content-Type", "application/x-www-form-urlencoded"},
        {"Authorization", "Bearer #{admin_token}"}
      ]
    ) do
      {:ok, %{status_code: 200, body: body}} ->
        case Jason.decode(body) do
          {:ok, %{"active" => true} = claims} ->
            {:ok, claims}
          {:ok, %{"active" => false}} ->
            {:error, :token_inactive}
          _ ->
            {:error, :invalid_response}
        end

      {:ok, %{status_code: status}} ->
        {:error, {:http_error, status}}

      {:error, reason} ->
        {:error, reason}
    end
  end
end
```

---

## 认证流程

### 1. Web 端 OAuth2 登录（推荐）

完整的 OAuth2 + PKCE 流程，参考 [CLIENT_INTEGRATION_GUIDE.md - OAuth2 时序图](./CLIENT_INTEGRATION_GUIDE.md#oauth2-时序图)。

**核心步骤**：

1. **发起授权** - Frontend 生成 PKCE 参数，跳转到 Hydra
2. **登录认证** - Hydra 重定向到 OneAuth 登录页，用户完成 Kratos 登录
3. **接受挑战** - OneAuth 前端调用 `/api/hydra/login/accept`，携带 Kratos Session Cookie
4. **自动授权** - OneAuth 前端调用 `/api/hydra/consent/accept`，自动授予权限
5. **交换 Token** - Frontend 回调页面用授权码 + code_verifier 交换 Token
6. **存储使用** - Token 存储在 localStorage，后续 API 请求携带 Bearer Token

**优势**：
- ✅ 标准 OAuth2 协议，跨域友好
- ✅ Token 可刷新，用户体验好
- ✅ Backend 通过 Token Introspection 验证，无需转发 Cookie
- ✅ 适用于 SPA、移动应用、混合应用

### 1.1 Web 端 Session Cookie 登录（兼容）

```mermaid
sequenceDiagram
    participant User as 用户
    participant Frontend as Frontend
    participant OneAuthWeb as OneAuth-Web
    participant Kratos as Kratos
    participant Backend as Backend

    User->>Frontend: 1. 访问应用 (未登录)
    Frontend->>Frontend: 2. 检查登录状态<br/>(Cookie 不存在)
    Frontend->>OneAuthWeb: 3. 302 重定向到 /login?return_to=/dashboard
    OneAuthWeb->>Kratos: 4. GET /self-service/login/browser
    Kratos-->>OneAuthWeb: 5. 返回 flow (含 CSRF token)
    OneAuthWeb-->>User: 6. 渲染统一登录页<br/>(密码/验证码/微信登录)

    User->>OneAuthWeb: 7. 输入用户名/密码
    OneAuthWeb->>Kratos: 8. POST /self-service/login?flow=xxx<br/>{method: "password", identifier, password}
    Kratos->>Kratos: 9. 验证密码
    Kratos-->>OneAuthWeb: 10. 设置 Session Cookie (ory_kratos_session)
    OneAuthWeb->>Frontend: 11. 302 重定向到 /dashboard
    Frontend-->>User: 12. 显示应用首页

    Note over Frontend,Backend: 后续业务请求（兼容方案）
    User->>Frontend: 13. 请求业务数据
    Frontend->>Backend: 14. GET /api/data (携带 Session Cookie)
    Backend->>Kratos: 15. GET /sessions/whoami (转发 Cookie)
    Kratos-->>Backend: 16. 返回 session {identity, active: true}
    Backend-->>Frontend: 17. 返回业务数据
    Frontend-->>User: 18. 渲染页面
```

**说明**：
- 传统 Cookie 模式，适用于同域部署场景
- Backend 需要转发 Cookie 到 Kratos 进行验证
- 推荐迁移到 OAuth2 模式以获得更好的跨域和扩展性

### 2. Web 端短信验证码登录（OAuth2 + OneAuth 统一登录页）

```mermaid
sequenceDiagram
    participant User as 用户
    participant Frontend as Frontend
    participant OneAuthWeb as OneAuth-Web
    participant Kratos as Kratos
    participant OneAuth as OneAuth API
    participant AliyunSMS as 阿里云 SMS

    User->>Frontend: 1. 访问应用 (未登录)
    Frontend->>OneAuthWeb: 2. 302 重定向到 /login?return_to=/dashboard
    OneAuthWeb->>Kratos: 3. GET /self-service/login/browser
    Kratos-->>OneAuthWeb: 4. 返回 flow
    OneAuthWeb-->>User: 5. 渲染登录页（选择验证码登录）

    User->>OneAuthWeb: 6. 输入手机号 +8613800138000
    OneAuthWeb->>Kratos: 7. POST /self-service/login?flow=xxx<br/>{method: "code", identifier: "+8613800138000"}
    Kratos->>OneAuth: 8. POST /api/kratos/courier<br/>{to: "+8613800138000", code: "123456"}
    Note over Kratos,OneAuth: Kratos Courier HTTP Integration
    OneAuth->>AliyunSMS: 9. 发送短信验证码
    AliyunSMS-->>User: 10. 收到短信 "123456"
    OneAuth-->>Kratos: 11. 返回成功
    Kratos-->>OneAuthWeb: 12. 返回 flow (等待验证码)
    OneAuthWeb-->>User: 13. 显示验证码输入框

    User->>OneAuthWeb: 14. 输入验证码 "123456"
    OneAuthWeb->>Kratos: 15. POST /self-service/login?flow=xxx<br/>{method: "code", code: "123456"}
    Kratos->>Kratos: 16. 验证验证码
    Kratos-->>OneAuthWeb: 17. 设置 Session Cookie
    OneAuthWeb->>Frontend: 18. 302 重定向到 /dashboard
    Frontend-->>User: 19. 登录成功，显示首页
```

**说明**：
- **OAuth2 模式和 Cookie 模式均支持短信验证码登录**
- 所有登录交互都在 OneAuth 统一登录页完成
- Kratos 通过 Courier 集成自动触发 SMS 发送
- OneAuth API 负责实际的 SMS 发送（调用阿里云 SMS）
- 上图显示的是底层 Kratos 认证流程，外层会包裹 OAuth2 授权流程（如启用 OAuth2 模式）

### 3. 微信小程序登录

```mermaid
sequenceDiagram
    participant User as 用户
    participant MiniApp as 小程序
    participant WeChat as 微信服务器
    participant OneAuth as OneAuth
    participant Hydra as Hydra
    participant Backend as Backend

    User->>MiniApp: 1. 点击"微信登录"
    MiniApp->>WeChat: 2. wx.login()
    WeChat-->>MiniApp: 3. 返回 js_code

    User->>MiniApp: 4. 点击"授权手机号"
    MiniApp->>WeChat: 5. getPhoneNumber()
    WeChat-->>MiniApp: 6. 返回 phone_code

    MiniApp->>MiniApp: 7. 生成 PKCE (code_verifier, code_challenge)

    MiniApp->>OneAuth: 8. POST /oauth/native/wechat<br/>{js_code, phone_code, code_verifier}
    OneAuth->>WeChat: 9. 用 js_code 换取 openid/unionid
    WeChat-->>OneAuth: 10. 返回 {openid, unionid, session_key}
    OneAuth->>WeChat: 11. 用 phone_code 获取手机号
    WeChat-->>OneAuth: 12. 返回 {phoneNumber, countryCode}

    OneAuth->>Hydra: 13. 发起 OAuth2 授权 (内部代理)
    Note over OneAuth,Hydra: OneAuth 代理完整 OAuth2 流程
    Hydra->>Hydra: 14. 登录 + 同意 (自动接受)
    Hydra-->>OneAuth: 15. 返回授权码
    OneAuth->>Hydra: 16. 用授权码换取 Token
    Hydra-->>OneAuth: 17. 返回 {access_token, refresh_token, id_token}

    OneAuth-->>MiniApp: 18. 返回 Token + 用户信息<br/>{access_token, phone_number, subject}
    MiniApp->>MiniApp: 19. 保存 Token 到本地存储
    MiniApp-->>User: 20. 跳转首页

    User->>MiniApp: 21. 请求业务数据
    MiniApp->>Backend: 22. GET /api/data<br/>Authorization: Bearer <access_token>
    Backend->>Hydra: 23. POST /admin/oauth2/introspect<br/>{token: <access_token>}
    Hydra-->>Backend: 24. 返回 {active: true, sub, scope, ...}
    Backend-->>MiniApp: 25. 返回业务数据
    MiniApp-->>User: 26. 渲染页面
```

### 4. 微信网页版登录（扫码）

```mermaid
sequenceDiagram
    participant User as 用户
    participant Browser as 浏览器
    participant OneAuth as OneAuth
    participant WeChat as 微信开放平台
    participant Hydra as Hydra

    User->>Browser: 1. 访问登录页
    Browser->>Hydra: 2. GET /oauth2/auth?client_id=xxx
    Hydra->>OneAuth: 3. 302 /hydra/login?login_challenge=xxx
    OneAuth-->>Browser: 4. 展示登录页面（含微信登录按钮）

    User->>Browser: 5. 点击"微信登录"
    Browser->>OneAuth: 6. POST /hydra/login/accept<br/>{login_challenge}
    OneAuth->>OneAuth: 7. 重定向到 /wechat/auth
    OneAuth->>WeChat: 8. 302 微信二维码页面<br/>state=login_challenge
    WeChat-->>Browser: 9. 展示二维码

    User->>User: 10. 用手机扫码并授权
    WeChat->>OneAuth: 11. 回调 /wechat/callback?code=xxx&state=xxx
    OneAuth->>WeChat: 12. 用 code 换取 access_token
    WeChat-->>OneAuth: 13. 返回 {access_token, openid, unionid}
    OneAuth->>WeChat: 14. 获取用户信息
    WeChat-->>OneAuth: 15. 返回 {nickname, headimgurl}

    OneAuth->>Hydra: 16. 接受登录请求<br/>PUT /admin/oauth2/auth/requests/login/accept<br/>{subject: "wechat:unionid"}
    Hydra-->>OneAuth: 17. 返回 redirect_to (consent URL)
    OneAuth->>Browser: 18. 302 到同意页面

    OneAuth->>Hydra: 19. 自动接受同意<br/>PUT /admin/oauth2/auth/requests/consent/accept
    Hydra-->>OneAuth: 20. 返回 redirect_to (callback URL)
    OneAuth->>Browser: 21. 302 到客户端 callback
    Browser->>Hydra: 22. 用授权码换取 Token
    Hydra-->>Browser: 23. 返回 {access_token, id_token}
    Browser-->>User: 24. 登录成功
```

---

## 时序图

### Token 刷新流程

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant Backend as Backend
    participant Hydra as Hydra

    Client->>Backend: 1. GET /api/data<br/>Authorization: Bearer <expired_token>
    Backend->>Hydra: 2. POST /admin/oauth2/introspect<br/>{token: <expired_token>}
    Hydra-->>Backend: 3. {active: false}
    Backend-->>Client: 4. 401 Unauthorized

    Client->>Hydra: 5. POST /oauth2/token<br/>{grant_type: "refresh_token", refresh_token}
    Hydra->>Hydra: 6. 验证 refresh_token
    Hydra-->>Client: 7. {access_token, refresh_token (new), expires_in}

    Client->>Backend: 8. GET /api/data<br/>Authorization: Bearer <new_token>
    Backend->>Hydra: 9. POST /admin/oauth2/introspect
    Hydra-->>Backend: 10. {active: true, sub, scope}
    Backend-->>Client: 11. 返回数据
```

### Kratos 注册流程

```mermaid
sequenceDiagram
    participant User as 用户
    participant Frontend as Frontend
    participant Kratos as Kratos
    participant OneAuth as OneAuth

    User->>Frontend: 1. 访问注册页
    Frontend->>Kratos: 2. GET /self-service/registration/browser
    Kratos-->>Frontend: 3. 返回 flow

    User->>Frontend: 4. 输入手机号
    Frontend->>Kratos: 5. POST /self-service/registration?flow=xxx<br/>{method: "code", traits: {phone: "+86138..."}}
    Kratos->>OneAuth: 6. POST /api/kratos/courier (发送验证码)
    OneAuth-->>User: 7. 收到短信验证码
    OneAuth-->>Kratos: 8. 发送成功
    Kratos-->>Frontend: 9. 等待验证码

    User->>Frontend: 10. 输入验证码
    Frontend->>Kratos: 11. POST /self-service/registration?flow=xxx<br/>{method: "code", code: "123456"}
    Kratos->>Kratos: 12. 验证并创建 Identity
    Kratos-->>Frontend: 13. 设置 Session Cookie
    Frontend-->>User: 14. 注册成功，跳转

    Note over User,Kratos: 可选：设置密码
    User->>Frontend: 15. 设置密码（可选）
    Frontend->>OneAuth: 16. POST /api/kratos/set-password<br/>{password: "xxx"}
    OneAuth->>Kratos: 17. 调用 Admin API 设置密码
    Kratos-->>OneAuth: 18. 密码设置成功
    OneAuth-->>Frontend: 19. 返回成功
```

---

## 部署架构

### 1. Docker Compose 部署

```yaml
# docker-compose.yml
version: '3.8'

services:
  # PostgreSQL 数据库
  postgres:
    image: postgres:14-alpine
    environment:
      POSTGRES_USER: oneauth
      POSTGRES_PASSWORD: secret
      POSTGRES_DB: oneauth
    volumes:
      - postgres_data:/var/lib/postgresql/data
    networks:
      - oneauth-net

  # Ory Kratos
  kratos-migrate:
    image: oryd/kratos:v25.4.0
    command: migrate sql -e --yes
    environment:
      DSN: postgres://oneauth:secret@postgres:5432/oneauth?sslmode=disable
    depends_on:
      - postgres
    networks:
      - oneauth-net

  kratos:
    image: oryd/kratos:v25.4.0
    command: serve -c /etc/config/kratos/kratos.yml --dev --watch-courier
    ports:
      - "4433:4433"  # Public API
      - "4434:4434"  # Admin API
    environment:
      DSN: postgres://oneauth:secret@postgres:5432/oneauth?sslmode=disable
      LOG_LEVEL: debug
    volumes:
      - ./config/kratos:/etc/config/kratos:ro
    depends_on:
      - kratos-migrate
    networks:
      - oneauth-net

  # Ory Hydra
  hydra-migrate:
    image: oryd/hydra:v25.4.0
    command: migrate sql -e --yes
    environment:
      DSN: postgres://oneauth:secret@postgres:5432/oneauth?sslmode=disable
    depends_on:
      - postgres
    networks:
      - oneauth-net

  hydra:
    image: oryd/hydra:v25.4.0
    command: serve all --dev
    ports:
      - "4444:4444"  # Public API
      - "4445:4445"  # Admin API
    environment:
      DSN: postgres://oneauth:secret@postgres:5432/oneauth?sslmode=disable
      URLS_SELF_ISSUER: http://localhost:4444
      URLS_LOGIN: http://localhost:8080/hydra/login
      URLS_CONSENT: http://localhost:8080/hydra/consent
      URLS_LOGOUT: http://localhost:8080/hydra/logout
      SECRETS_SYSTEM: youReallyNeedToChangeThis
      LOG_LEVEL: debug
    depends_on:
      - hydra-migrate
    networks:
      - oneauth-net

  # OneAuth 服务
  oneauth:
    build: .
    ports:
      - "80:80"      # Web UI
      - "8080:8080"  # API
    environment:
      # Kratos
      KRATOS_PUBLIC_URL: http://kratos:4433
      KRATOS_ADMIN_URL: http://kratos:4434

      # Hydra
      HYDRA_PUBLIC_URL: http://hydra:4444
      HYDRA_ADMIN_URL: http://hydra:4445
      HYDRA_ADMIN_TOKEN: admin_token_here

      # WeChat
      WECHAT_APP_ID: wx1234567890
      WECHAT_APP_SECRET: secret
      WECHAT_REDIRECT_URL: http://localhost:8080/wechat/callback

      WECHAT_MINI_APP_ID: wx0987654321
      WECHAT_MINI_APP_SECRET: secret

      # Native OAuth
      NATIVE_OAUTH_CLIENT_ID: oneauth-wechat-mini
      NATIVE_OAUTH_REDIRECT_URI: https://oneauth.local/oauth/native/callback
      NATIVE_OAUTH_SCOPE: "openid profile offline"

      # SMS
      SMS_PROVIDER: aliyun
      ALIYUN_ACCESS_KEY_ID: LTAI...
      ALIYUN_ACCESS_KEY_SECRET: xxxxx
      ALIYUN_SMS_SIGN_NAME: 签名
      ALIYUN_SMS_TEMPLATE_CODE: SMS_123456
    depends_on:
      - kratos
      - hydra
    networks:
      - oneauth-net

  # Frontend (Web)
  frontend:
    build: ../synnovator-collection/frontend
    ports:
      - "3000:80"
    environment:
      VITE_KRATOS_PUBLIC_URL: http://localhost:4433
      VITE_ONEAUTH_URL: http://localhost:8080
      VITE_BACKEND_URL: http://localhost:4000
    networks:
      - oneauth-net

  # Backend (Elixir)
  backend:
    build: ../synnovator-collection/backend
    ports:
      - "4000:4000"
    environment:
      DATABASE_URL: ecto://oneauth:secret@postgres:5432/synnovator
      HYDRA_ADMIN_URL: http://hydra:4445
      HYDRA_ADMIN_TOKEN: admin_token_here
    depends_on:
      - postgres
    networks:
      - oneauth-net

networks:
  oneauth-net:
    driver: bridge

volumes:
  postgres_data:
```

### 2. 网络拓扑

```
┌─────────────────────────────────────────────────────────────────┐
│                       Internet / LAN                            │
└─────────────────────────────────────────────────────────────────┘
                           │
                           │
        ┌──────────────────┼──────────────────┐
        │                  │                  │
        ▼                  ▼                  ▼
┌───────────────┐  ┌───────────────┐  ┌───────────────┐
│   Frontend    │  │  Frontend-    │  │   Backend     │
│     :3000     │  │  WeChat-App   │  │    :4000      │
│  (React Web)  │  │  (小程序)      │  │   (Elixir)    │
└───────────────┘  └───────────────┘  └───────────────┘
        │                  │                  │
        │                  │                  │
        └──────────────────┼──────────────────┘
                           │
                ┌──────────┴──────────┐
                │                     │
                ▼                     ▼
        ┌──────────────┐      ┌──────────────┐
        │   OneAuth    │      │    Kratos    │
        │  :80 / :8080 │◄────►│ :4433/:4434  │
        └──────────────┘      └──────────────┘
                │                     │
         ┌──────┴──────┐       ┌──────┴──────┐
         │             │       │             │
         ▼             ▼       ▼             ▼
  ┌─────────────┐ ┌─────────────┐     ┌──────────────┐
  │ 阿里云 SMS  │ │ 微信开放平台 │     │    Hydra     │
  │             │ │             │     │ :4444/:4445  │
  └─────────────┘ └─────────────┘     └──────────────┘
                                             │
                                             │
                                      ┌──────┴──────┐
                                      │             │
                                      ▼             ▼
                               ┌──────────────────────┐
                               │    PostgreSQL        │
                               │      :5432           │
                               │                      │
                               │ • Kratos DB (身份)    │
                               │ • Hydra DB (OAuth2)  │
                               └──────────────────────┘

说明：
• Frontend (Web) 重定向到 OneAuth-Web 统一登录页
• Frontend-WeChat-App 直接调用 OneAuth API
• OneAuth 连接阿里云 SMS 和微信开放平台（处理扩展功能）
• Kratos 和 Hydra 都连接 PostgreSQL（存储各自的数据）
• Kratos 通过 OneAuth Courier 间接使用 SMS
• Hydra 不直接连接外部服务（SMS/微信）
```

---

## 扩展策略

### 1. 添加新的 OAuth Provider

**示例：Google 登录**

**Step 1**: 配置 OneAuth

```go
// internal/config/config.go
type Config struct {
    // ... 现有配置
    Google *GoogleConfig
}

type GoogleConfig struct {
    ClientID     string
    ClientSecret string
    RedirectURL  string
}

// Load() 中添加
Google: &GoogleConfig{
    ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
    ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
    RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/google/callback"),
},
```

**Step 2**: 添加 API Handler

```go
// internal/server/api.go

// 注册路由
mux.HandleFunc("/google/auth", apiServer.handleGoogleAuth)
mux.HandleFunc("/google/callback", apiServer.handleGoogleCallback)

// 处理 Google 授权
func (s *APIServer) handleGoogleAuth(w http.ResponseWriter, r *http.Request) {
    loginChallenge := r.URL.Query().Get("login_challenge")
    googleURL := fmt.Sprintf(
        "https://accounts.google.com/o/oauth2/v2/auth?"+
        "client_id=%s&redirect_uri=%s&response_type=code&scope=openid profile email&state=%s",
        url.QueryEscape(s.config.Google.ClientID),
        url.QueryEscape(s.config.Google.RedirectURL),
        url.QueryEscape(loginChallenge),
    )
    http.Redirect(w, r, googleURL, http.StatusFound)
}

// 处理 Google 回调
func (s *APIServer) handleGoogleCallback(w http.ResponseWriter, r *http.Request) {
    code := r.URL.Query().Get("code")
    state := r.URL.Query().Get("state") // login_challenge

    // 1. 用 code 换取 access_token
    tokenResp, err := s.exchangeGoogleToken(r.Context(), code)
    if err != nil {
        http.Error(w, "google token exchange failed", http.StatusBadGateway)
        return
    }

    // 2. 获取用户信息
    userInfo, err := s.fetchGoogleUserInfo(r.Context(), tokenResp.AccessToken)
    if err != nil {
        http.Error(w, "google userinfo failed", http.StatusBadGateway)
        return
    }

    // 3. 接受 Hydra 登录请求
    subject := fmt.Sprintf("google:%s", userInfo.Sub)
    s.acceptHydraLoginAndRedirect(w, r, state, subject, userInfo)
}
```

### 2. 添加新的认证方法

**示例：指纹/Face ID 登录**

**Step 1**: Kratos 配置

```yaml
# kratos.yml
selfservice:
  methods:
    webauthn:
      enabled: true
      config:
        rp:
          display_name: OneAuth
          id: localhost
          origin: http://localhost:80
```

**Step 2**: Frontend 集成

```javascript
// authService.js

export const registerWebAuthn = async (flowId) => {
  // 1. 初始化 WebAuthn 注册流程
  const flow = await kratos.createBrowserRegistrationFlow()

  // 2. 获取 WebAuthn 挑战
  const challenge = flow.ui.nodes.find(n => n.group === 'webauthn')

  // 3. 调用浏览器 WebAuthn API
  const credential = await navigator.credentials.create({
    publicKey: challenge.attributes.publicKey
  })

  // 4. 提交凭证
  await kratos.updateRegistrationFlow({
    flow: flowId,
    updateRegistrationFlowBody: {
      method: 'webauthn',
      webauthn_register: btoa(JSON.stringify(credential))
    }
  })
}

export const loginWithWebAuthn = async (flowId) => {
  // 类似流程，使用 navigator.credentials.get()
}
```

### 3. 添加业务扩展接口

**示例：绑定第三方账号**

```go
// internal/server/api.go

// 注册路由
mux.HandleFunc("/api/extensions/account/bind", apiServer.handleBindAccount)

// 绑定账号
func (s *APIServer) handleBindAccount(w http.ResponseWriter, r *http.Request) {
    // 1. 验证当前会话
    identityID, err := s.identityIDFromSession(r)
    if err != nil {
        respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
            "success": false,
            "message": "未登录",
        })
        return
    }

    var req struct {
        Provider     string `json:"provider"`      // "google", "github", etc.
        ProviderCode string `json:"provider_code"` // OAuth code
    }
    json.NewDecoder(r.Body).Decode(&req)

    // 2. 用 code 换取 provider 用户信息
    providerUser, err := s.fetchProviderUserInfo(r.Context(), req.Provider, req.ProviderCode)
    if err != nil {
        respondJSON(w, http.StatusBadGateway, map[string]interface{}{
            "success": false,
            "message": "第三方账号获取失败",
        })
        return
    }

    // 3. 更新 Kratos Identity metadata
    err = s.kratosClient.UpdateIdentityMetadata(r.Context(), identityID, map[string]interface{}{
        fmt.Sprintf("%s_id", req.Provider): providerUser.ID,
        fmt.Sprintf("%s_name", req.Provider): providerUser.Name,
    })
    if err != nil {
        respondJSON(w, http.StatusInternalServerError, map[string]interface{}{
            "success": false,
            "message": "绑定失败",
        })
        return
    }

    respondJSON(w, http.StatusOK, map[string]interface{}{
        "success": true,
        "message": "绑定成功",
    })
}
```

### 4. 自定义 Token Claims

**Hydra Consent 阶段注入自定义 Claims**：

```go
// internal/server/api.go

func (s *APIServer) acceptHydraConsentRequest(...) (string, error) {
    // 从业务数据库查询用户额外信息
    userProfile, err := s.fetchUserProfile(ctx, subject)
    if err != nil {
        return "", err
    }

    payload := map[string]interface{}{
        "grant_scope": scopes,
        "grant_access_token_audience": []string{},
        "remember": rememberFor > 0,
        "session": map[string]interface{}{
            "access_token": map[string]interface{}{
                // 自定义 claims（注入到 access_token）
                "user_id": userProfile.ID,
                "username": userProfile.Username,
                "role": userProfile.Role,
                "department": userProfile.Department,
                "permissions": userProfile.Permissions,
            },
            "id_token": map[string]interface{}{
                // 自定义 claims（注入到 id_token）
                "name": userProfile.Name,
                "picture": userProfile.Avatar,
                "email": userProfile.Email,
            },
        },
    }

    // 调用 Hydra Admin API
    // ...
}
```

**业务后端读取自定义 Claims**：

```elixir
# Token Introspection 响应包含自定义字段
defmodule Synnovator.Auth do
  def get_current_user(conn) do
    claims = conn.assigns.token_claims
    %{
      user_id: claims["user_id"],
      username: claims["username"],
      role: claims["role"],
      department: claims["department"],
      permissions: claims["permissions"]
    }
  end
end
```

---

## 最佳实践

### 1. 安全建议

- **使用 HTTPS**：生产环境必须使用 HTTPS
- **CSRF 保护**：Kratos 自动处理 CSRF token
- **PKCE**：小程序/移动端必须使用 PKCE
- **Token 过期**：Access Token 设置较短过期时间（1小时）
- **Refresh Token**：设置长过期时间（7天），支持 Token 刷新
- **Rate Limiting**：SMS 发送添加速率限制
- **日志脱敏**：敏感信息（密码、token）不记录日志

### 2. 性能优化

- **Token 缓存**：业务后端缓存 Introspection 结果（1-5分钟）
- **连接池**：Hydra/Kratos 客户端使用连接池
- **并发控制**：限制并发 OAuth2 流程数量
- **数据库索引**：Identity 查询添加索引

### 3. 监控与日志

**关键指标**：

- Kratos 登录成功率/失败率
- SMS 发送成功率
- Token 刷新频率
- API 响应时间
- 微信登录成功率

**日志示例**：

```log
[OneAuth] SMS sent to +8613800138000 via Aliyun
[Kratos] Login flow created: flow-123
[Hydra] OAuth2 token issued: client=oneauth-web, sub=user-123
[Backend] Token introspection: active=true, sub=user-123, scope=openid profile
```

### 4. 故障恢复

**Kratos 不可用**：
- Frontend 显示友好错误提示
- 提供备用登录方式（如直接 SMS 验证）

**Hydra 不可用**：
- 小程序登录失败，提示稍后重试
- 业务后端使用缓存的 Token 验证结果

**SMS 服务不可用**：
- 降级到邮箱验证码
- 或临时禁用验证码登录

---

## 总结

### 系统优势

✅ **标准化**：基于 OAuth2/OIDC 标准，兼容第三方应用
✅ **可扩展**：OneAuth 只做必要扩展，不重复造轮子
✅ **多端支持**：Web（Session Cookie）+ 小程序（Bearer Token）
✅ **安全可靠**：Ory 开源方案成熟稳定，社区活跃
✅ **易于维护**：Kratos/Hydra 官方 SDK，自动跟随上游更新

### 核心理念

**OneAuth = Kratos + Hydra + 扩展**

- Kratos 负责身份管理（密码、验证码）
- Hydra 负责 OAuth2/OIDC（Token 管理）
- OneAuth 负责扩展（SMS、微信、业务定制）

**不重复造轮子，只做必要扩展！**

---

**文档维护**: OneAuth Team @ H2OS Labs
**最后更新**: 2025-11-30
**版本**: v2.1.0
**状态**: ✅ 生产就绪

---

## 更新记录

| 版本 | 日期 | 说明 |
|------|------|------|
| v2.1.0 | 2025-11-30 | 更新 Web OAuth2 实现状态为已完成 (Backend 代理 + PKCE) |
| v2.0.0 | 2025-11-26 | 更新 Web OAuth2 架构和流程 |
| v1.0.0 | 2025-11-19 | 初始版本 |
