# OneAuth 客户端集成指南

**版本**: v2.1.0
**最后更新**: 2025-12-01
**目标读者**: 前端开发、移动端开发、后端开发

---

## 目录

- [概述](#概述)
- [Web 端集成](#web-端集成)
- [微信小程序集成](#微信小程序集成)
- [Backend 集成](#backend-集成)
- [接口速查表](#接口速查表)

---

## 概述

OneAuth 为不同客户端提供了两种认证方式：

| 客户端类型 | 认证方式 | 集成方式 | Token 类型 | 推荐模式 |
|-----------|---------|---------|-----------|---------|
| **Web 端** | 统一登录页 | 重定向 | Session Cookie **或** OAuth2 Token | **OAuth2 模式** |
| **微信小程序** | Native OAuth API | 直接调用 | Bearer Token (OAuth2) | OAuth2 模式 |
| **Backend** | Token 验证 | Introspection | - | - |

**Web 端支持两种模式**:
- **OAuth2 模式 (推荐)**: Authorization Code + PKCE 流程，获取 Access Token 和 Refresh Token
- **Session Cookie 模式 (兼容)**: 传统方式，使用 Kratos Session Cookie

---

## Web 端集成

### 模式选择

Web 端支持两种集成模式，根据项目需求选择：

| 特性 | OAuth2 模式 | Session Cookie 模式 |
|------|-----------|-------------------|
| **安全性** | ✅ 更高 (Token 可撤销) | ⚠️ 依赖 Cookie 安全设置 |
| **跨域支持** | ✅ 完全支持 | ❌ 受 SameSite 限制 |
| **移动适配** | ✅ 适用于混合应用 | ❌ Cookie 管理复杂 |
| **Token 刷新** | ✅ 统一刷新服务 | ❌ 需要重新登录 |
| **后端验证** | ✅ Token Introspection | ⚠️ 需要转发 Cookie |
| **集成复杂度** | 中等 | 简单 |

**推荐**: 新项目使用 **OAuth2 模式**，旧项目可继续使用 Session Cookie 模式。

---

### OAuth2 模式集成 (推荐)

#### 架构流程

```
┌─────────────┐
│  用户访问   │
│  Frontend   │
└──────┬──────┘
       │
       ▼
┌──────────────────┐
│ 检查 Access Token │
│ (localStorage)    │
└────┬───────┬─────┘
     │       │
  有效      无效/过期
     │       │
     │       ▼
     │  ┌──────────────┐
     │  │ 尝试刷新Token │
     │  │ (Refresh Token)│
     │  └──────┬───────┘
     │         │
     │    失败  │  成功
     │         │   │
     │         ▼   └────┐
     │  ┌──────────────┐│
     │  │ 发起 OAuth2   ││
     │  │ 授权请求      ││
     │  │ (PKCE)        ││
     │  └──────┬────────┘│
     │         │         │
     │         ▼         │
     │  ┌──────────────┐ │
     │  │ 重定向到      │ │
     │  │ OneAuth 登录页│ │
     │  └──────┬───────┘ │
     │         │         │
     │         ▼         │
     │  ┌──────────────┐ │
     │  │ 用户登录      │ │
     │  │ (密码/SMS/微信)│ │
     │  └──────┬───────┘ │
     │         │         │
     │         ▼         │
     │  ┌──────────────┐ │
     │  │ 回调 /callback│ │
     │  │ 获取授权码    │ │
     │  └──────┬───────┘ │
     │         │         │
     │         ▼         │
     │  ┌──────────────┐ │
     │  │ 交换 Token    │ │
     │  │ (PKCE验证)    │ │
     │  └──────┬───────┘ │
     │         │         │
     │         ▼         │
     │  ┌──────────────┐ │
     │  │ 存储 Token    │ │
     │  │ (localStorage)│ │
     │  └──────┬───────┘ │
     │         │         │
     └─────────┴─────────┘
           │
           ▼
    ┌─────────────┐
    │ 显示应用内容 │
    └─────────────┘
```

#### OAuth2 时序图

```mermaid
sequenceDiagram
    participant User as 用户
    participant Frontend as Web Frontend
    participant Hydra as Hydra<br/>(:4444)
    participant OneAuth as OneAuth登录页<br/>(:8081)
    participant Kratos as Kratos<br/>(:4433)
    participant Backend as OneAuth API<br/>(:8080)

    Note over User,Backend: 1️⃣ 发起 OAuth2 授权请求
    User->>Frontend: 访问 https://app.example.com
    Frontend->>Frontend: 检查 localStorage 中的 Token
    Frontend->>Frontend: Token 无效或过期
    Frontend->>Frontend: 生成 PKCE (code_verifier, code_challenge)
    Frontend->>Frontend: 保存 code_verifier 到 sessionStorage
    Frontend->>Hydra: 302 /oauth2/auth?<br/>client_id=oneauth-web<br/>&response_type=code<br/>&code_challenge=xxx<br/>&state=random

    Note over User,Backend: 2️⃣ Hydra 重定向到登录页
    Hydra->>OneAuth: 302 /login?login_challenge=abc123
    OneAuth->>User: 显示登录页面

    Note over User,Backend: 3️⃣ 用户登录（Kratos）
    User->>OneAuth: 提交登录 (密码/SMS)
    OneAuth->>Kratos: POST /self-service/login?flow=xxx
    Kratos-->>OneAuth: 200 OK + Set-Cookie: ory_kratos_session

    Note over User,Backend: 4️⃣ 接受登录挑战
    OneAuth->>Backend: POST /api/hydra/login/accept<br/>Cookie: ory_kratos_session<br/>{login_challenge: "abc123"}
    Backend->>Kratos: GET /sessions/whoami<br/>(转发 Cookie)
    Kratos-->>Backend: 200 {identity: {id: "user-id"}}
    Backend->>Hydra: PUT /admin/oauth2/auth/requests/login/accept<br/>{subject: "user-id"}
    Hydra-->>Backend: {redirect_to: "...consent_challenge=xyz789"}
    Backend-->>OneAuth: {redirect_to: "..."}

    Note over User,Backend: 5️⃣ 自动接受授权
    OneAuth->>Backend: POST /api/hydra/consent/accept<br/>{consent_challenge: "xyz789"}
    Backend->>Hydra: PUT /admin/oauth2/auth/requests/consent/accept<br/>{grant_scope: ["openid","profile","offline"]}
    Hydra-->>Backend: {redirect_to: "/callback?code=ory_ac_xxx&state=..."}
    Backend-->>OneAuth: {redirect_to: "..."}
    OneAuth->>Frontend: 302 /callback?code=ory_ac_xxx&state=...

    Note over User,Backend: 6️⃣ 交换 Token
    Frontend->>Frontend: 验证 state 参数 (CSRF)
    Frontend->>Frontend: 从 sessionStorage 取 code_verifier
    Frontend->>Hydra: POST /oauth2/token<br/>{grant_type: "authorization_code",<br/>code: "ory_ac_xxx",<br/>code_verifier: "..."}<br/>或 OneAuth /api/oauth/web/exchange (静默)
    Hydra->>Hydra: 验证 code_verifier
    Hydra-->>Frontend: {access_token, refresh_token, id_token}

    Note over User,Backend: 7️⃣ 存储 Token 并获取用户信息
    Frontend->>Frontend: 存储到 localStorage
    Frontend->>Kratos: GET /sessions/whoami<br/>Cookie: ory_kratos_session
    Kratos-->>Frontend: 200 {identity: {...}}
    Frontend-->>User: 显示应用首页
```

#### 接口调用说明

##### 1. 发起 OAuth2 授权请求

```javascript
// oauth2Service.js
import { OAUTH_CONFIG } from './config'

export async function initiateOAuth2Login(returnUrl = '/') {
  // 1. 生成 PKCE 参数
  const codeVerifier = generateRandomString(64)
  const codeChallenge = await generateCodeChallenge(codeVerifier)
  const state = generateRandomString(32)

  // 2. 保存到 sessionStorage
  sessionStorage.setItem('oauth_code_verifier', codeVerifier)
  sessionStorage.setItem('oauth_state', state)
  sessionStorage.setItem('oauth_return_url', returnUrl)

  // 3. 构造授权 URL
  const params = new URLSearchParams({
    client_id: OAUTH_CONFIG.clientId,        // oneauth-web
    redirect_uri: OAUTH_CONFIG.redirectUri,  // http://localhost:3000/callback
    response_type: 'code',
    scope: OAUTH_CONFIG.scope,               // openid profile email offline
    state: state,
    code_challenge: codeChallenge,
    code_challenge_method: 'S256',
  })

  // 4. 跳转到 Hydra 授权页面
  window.location.href = `${OAUTH_CONFIG.authorizeUrl}?${params}`
}
```

##### 2. 处理 OAuth2 回调

```javascript
// OAuth2Callback.jsx
import { useEffect } from 'react'
import { useSearchParams, useNavigate } from 'react-router-dom'
import { handleOAuth2Callback } from './oauth2Service'

export function OAuth2Callback() {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()

  useEffect(() => {
    const processCallback = async () => {
      const code = searchParams.get('code')
      const state = searchParams.get('state')

      if (!code || !state) {
        navigate('/login')
        return
      }

      try {
        // 处理回调，交换 Token
        await handleOAuth2Callback(code, state)

        // 获取返回 URL
        const returnUrl = sessionStorage.getItem('oauth_return_url') || '/'
        sessionStorage.removeItem('oauth_return_url')

        navigate(returnUrl, { replace: true })
      } catch (error) {
        console.error('OAuth2 callback failed:', error)
        navigate('/login')
      }
    }

    processCallback()
  }, [searchParams, navigate])

  return <div>Processing authentication...</div>
}
```

##### 3. Token 交换实现

```javascript
// oauth2Service.js
export async function handleOAuth2Callback(code, state) {
  // 1. 验证 state (防止 CSRF)
  const savedState = sessionStorage.getItem('oauth_state')
  if (state !== savedState) {
    throw new Error('Invalid state parameter')
  }

  // 2. 获取 code_verifier
  const codeVerifier = sessionStorage.getItem('oauth_code_verifier')
  if (!codeVerifier) {
    throw new Error('Missing code_verifier')
  }

  // 3. 交换 Token
  const params = new URLSearchParams({
    grant_type: 'authorization_code',
    code: code,
    redirect_uri: OAUTH_CONFIG.redirectUri,
    client_id: OAUTH_CONFIG.clientId,
    code_verifier: codeVerifier,
  })

  const response = await fetch(OAUTH_CONFIG.tokenUrl, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body: params.toString(),
  })

  if (!response.ok) {
    throw new Error('Token exchange failed')
  }

  const tokenData = await response.json()

  // 4. 存储 Token
  localStorage.setItem('access_token', tokenData.access_token)
  localStorage.setItem('refresh_token', tokenData.refresh_token)
  localStorage.setItem('id_token', tokenData.id_token)

  // 5. 清理 sessionStorage
  sessionStorage.removeItem('oauth_code_verifier')
  sessionStorage.removeItem('oauth_state')

  return tokenData
}
```

##### 4. Token 刷新 (✨ 使用 OneAuth 统一服务)

```javascript
// oauth2Service.js
export async function refreshAccessToken() {
  const refreshToken = localStorage.getItem('refresh_token')
  if (!refreshToken) {
    throw new Error('No refresh token available')
  }

  // ✅ 通过 OneAuth 统一服务刷新 token (所有产品统一使用)
  const ONEAUTH_URL = import.meta.env.VITE_ONEAUTH_URL || 'http://localhost:8080'
  const response = await fetch(`${ONEAUTH_URL}/api/oauth/refresh`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify({
      refresh_token: refreshToken,
    }),
  })

  if (!response.ok) {
    // Refresh token 失败，需要重新登录
    localStorage.clear()
    throw new Error('Token refresh failed')
  }

  const tokenData = await response.json()

  // 更新存储
  localStorage.setItem('access_token', tokenData.access_token)
  if (tokenData.refresh_token) {
    localStorage.setItem('refresh_token', tokenData.refresh_token)
  }

  return tokenData
}
```

**接口**: `POST http://localhost:8080/api/oauth/refresh` (OneAuth 统一服务)

**优势**:
- ✅ 统一入口，所有产品使用相同接口
- ✅ 自动处理 Kratos Session 同步
- ✅ 更好的错误处理和日志记录

**详见**: [OneAuth Token 刷新实现文档](./ONEAUTH_TOKEN_REFRESH_SUMMARY.md)

##### 5. 登出 (✨ 使用 OneAuth 统一服务)

```javascript
// oauth2Service.js
export async function logout() {
  const accessToken = localStorage.getItem('access_token')
  const refreshToken = localStorage.getItem('refresh_token')

  try {
    // ✅ 通过 OneAuth 统一服务登出 (所有产品统一使用)
    // 一次调用完成：撤销 Hydra Tokens + 清除 Kratos Session
    const ONEAUTH_URL = import.meta.env.VITE_ONEAUTH_URL || 'http://localhost:8080'
    const response = await fetch(`${ONEAUTH_URL}/api/oauth/logout`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      credentials: 'include', // 发送 Kratos Session Cookie
      body: JSON.stringify({
        access_token: accessToken || '',
        refresh_token: refreshToken || '',
      }),
    })

    const data = await response.json()

    if (data.warnings && data.warnings.length > 0) {
      console.warn('⚠️  Logout completed with warnings:', data.warnings)
    } else {
      console.log('✅ Logout completed successfully')
    }
  } catch (error) {
    console.error('❌ Logout failed:', error)
    // 即使失败也继续清除本地存储
  }

  // 清除本地存储
  localStorage.clear()
  sessionStorage.clear()

  // 跳转到登录页
  window.location.href = '/login'
}
```

**接口**: `POST http://localhost:8080/api/oauth/logout` (OneAuth 统一服务)

**优势**:
- ✅ 一次调用完成所有登出操作
- ✅ 自动撤销 Hydra Access Token 和 Refresh Token
- ✅ 自动清除 Kratos Session
- ✅ 优雅的错误处理（部分失败返回 warnings）

**详见**: [统一登出流程文档](./UNIFIED_LOGOUT_IMPLEMENTATION.md)

#### 环境配置

```bash
# .env.development
VITE_USE_OAUTH2=true
VITE_OAUTH_CLIENT_ID=oneauth-web
VITE_OAUTH_REDIRECT_URI=http://localhost:3000/callback
VITE_OAUTH_SCOPE=openid profile email offline
VITE_HYDRA_AUTHORIZE_URL=http://localhost:4444/oauth2/auth
VITE_HYDRA_TOKEN_URL=http://localhost:4444/oauth2/token
VITE_HYDRA_REVOKE_URL=http://localhost:4444/oauth2/revoke
VITE_KRATOS_PUBLIC_URL=http://localhost:4433
```

---

### Session Cookie 模式集成 (兼容)

#### 架构流程

```
┌─────────────┐
│  用户访问   │
│  Frontend   │
└──────┬──────┘
       │
       ▼
┌─────────────────┐
│ 检查登录状态     │
│ (Session Cookie) │
└────┬───────┬────┘
     │       │
 已登录      未登录
     │       │
     │       ▼
     │  ┌──────────────┐
     │  │ 重定向到      │
     │  │ OneAuth 登录页│
     │  └──────┬───────┘
     │         │
     │         ▼
     │  ┌──────────────┐
     │  │ 用户登录      │
     │  │ (密码/验证码) │
     │  └──────┬───────┘
     │         │
     │         ▼
     │  ┌──────────────┐
     │  │ Kratos 设置   │
     │  │ Session Cookie│
     │  └──────┬───────┘
     │         │
     │         ▼
     │  ┌──────────────┐
     │  │ 重定向回      │
     │  │ Frontend      │
     │  └──────┬───────┘
     │         │
     └─────────┘
           │
           ▼
    ┌─────────────┐
    │ 显示应用内容 │
    └─────────────┘
```

### 时序图

```mermaid
sequenceDiagram
    participant User as 用户
    participant Frontend as Web Frontend
    participant OneAuthWeb as OneAuth 登录页<br/>(:80)
    participant Kratos as Kratos<br/>(:4433)
    participant Backend as Backend<br/>(规划中)

    Note over User,Kratos: 1️⃣ 初始访问
    User->>Frontend: 访问 https://app.example.com
    Frontend->>Kratos: GET /sessions/whoami<br/>(检查 Cookie)
    alt 未登录
        Kratos-->>Frontend: 401 Unauthorized
        Frontend->>User: 重定向到登录页
        Frontend->>OneAuthWeb: 302 http://auth.example.com/login<br/>?return_to=/dashboard
    else 已登录
        Kratos-->>Frontend: 200 {identity: {...}}
        Frontend->>User: 显示应用内容
    end

    Note over User,Kratos: 2️⃣ 登录流程
    User->>OneAuthWeb: 查看登录页
    OneAuthWeb->>Kratos: GET /self-service/login/browser
    Kratos-->>OneAuthWeb: 返回 login flow
    OneAuthWeb-->>User: 渲染登录表单<br/>(用户名/密码/手机号)

    User->>OneAuthWeb: 提交登录<br/>(例：用户名+密码)
    OneAuthWeb->>Kratos: POST /self-service/login?flow=xxx<br/>{method:"password", identifier, password}
    Kratos->>Kratos: 验证凭证
    Kratos-->>OneAuthWeb: 200 OK<br/>Set-Cookie: ory_kratos_session=...
    OneAuthWeb->>Frontend: 302 /dashboard
    Frontend->>User: 显示应用首页

    Note over User,Backend: 3️⃣ 业务请求（规划中）
    User->>Frontend: 操作（如获取数据）
    Frontend->>Backend: GET /api/data<br/>Cookie: ory_kratos_session=...
    Backend->>Kratos: GET /sessions/whoami<br/>(转发 Cookie)
    Kratos-->>Backend: 200 {identity: {...}}
    Backend->>Backend: 业务逻辑处理
    Backend-->>Frontend: 返回数据
    Frontend-->>User: 显示数据
```

### 接口调用说明

#### 1. 检查登录状态

**目的**: 判断用户是否已登录

```javascript
// authService.js
export const checkLoginStatus = async () => {
  try {
    const response = await fetch('http://localhost:4433/sessions/whoami', {
      method: 'GET',
      credentials: 'include', // 🔑 关键：携带 Cookie
      headers: {
        'Accept': 'application/json'
      }
    })

    if (response.ok) {
      const session = await response.json()
      return {
        loggedIn: true,
        user: session.identity
      }
    }
  } catch (error) {
    console.log('Not logged in:', error)
  }

  return { loggedIn: false }
}
```

**接口**: `GET http://localhost:4433/sessions/whoami`

| 项目 | 说明 |
|-----|------|
| **请求头** | `Cookie: ory_kratos_session=...` (自动携带) |
| **成功响应** | 200 OK<br/>`{ "id": "session-id", "identity": {...}, "active": true }` |
| **失败响应** | 401 Unauthorized (未登录) |

#### 2. 重定向到登录页

**目的**: 跳转到 OneAuth 统一登录页

```javascript
// authService.js
export const redirectToLogin = (returnUrl = '/') => {
  const params = new URLSearchParams({
    return_to: returnUrl
  })
  // 重定向到 OneAuth 登录页
  window.location.href = `http://localhost:80/login?${params}`
}
```

**URL**: `http://localhost:80/login?return_to=/dashboard`

| 参数 | 类型 | 必填 | 说明 |
|-----|------|------|------|
| `return_to` | string | 否 | 登录成功后返回的 URL (默认: `/`) |

#### 3. 登出

**目的**: 退出登录并清除会话

```javascript
// authService.js
export const logout = async () => {
  try {
    // 1. 获取登出 URL
    const response = await fetch('http://localhost:4433/self-service/logout/browser', {
      method: 'GET',
      credentials: 'include',
      headers: { 'Accept': 'application/json' }
    })

    const data = await response.json()

    // 2. 重定向到登出 URL
    window.location.href = data.logout_url
  } catch (error) {
    console.error('Logout failed:', error)
    // 降级方案：直接跳转到登录页
    window.location.href = 'http://localhost:80/login'
  }
}
```

**接口**: `GET http://localhost:4433/self-service/logout/browser`

| 项目 | 说明 |
|-----|------|
| **请求头** | `Cookie: ory_kratos_session=...` |
| **响应** | `{ "logout_url": "http://...", "logout_token": "..." }` |

### 完整代码示例

```jsx
// App.jsx
import { useEffect, useState } from 'react'
import { checkLoginStatus, redirectToLogin, logout } from '@/services/authService'

function App() {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    checkLoginStatus().then(({ loggedIn, user }) => {
      if (loggedIn) {
        setUser(user)
      } else {
        // 未登录，重定向到 OneAuth 登录页
        redirectToLogin(window.location.pathname)
      }
      setLoading(false)
    })
  }, [])

  if (loading) {
    return <div>Loading...</div>
  }

  return (
    <div>
      <header>
        <h1>Welcome, {user?.traits?.email || user?.traits?.phone}</h1>
        <button onClick={logout}>登出</button>
      </header>
      <main>
        {/* 应用内容 */}
      </main>
    </div>
  )
}

export default App
```

```javascript
// authService.js
const ONEAUTH_LOGIN_URL = import.meta.env.VITE_ONEAUTH_LOGIN_URL || 'http://localhost:80/login'
const KRATOS_PUBLIC_URL = import.meta.env.VITE_KRATOS_PUBLIC_URL || 'http://localhost:4433'

export const checkLoginStatus = async () => {
  try {
    const response = await fetch(`${KRATOS_PUBLIC_URL}/sessions/whoami`, {
      credentials: 'include'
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

export const redirectToLogin = (returnUrl = '/') => {
  const params = new URLSearchParams({ return_to: returnUrl })
  window.location.href = `${ONEAUTH_LOGIN_URL}?${params}`
}

export const logout = async () => {
  try {
    const response = await fetch(`${KRATOS_PUBLIC_URL}/self-service/logout/browser`, {
      credentials: 'include'
    })
    const data = await response.json()
    window.location.href = data.logout_url
  } catch (error) {
    window.location.href = ONEAUTH_LOGIN_URL
  }
}
```

### 配置说明

```bash
# .env
VITE_ONEAUTH_LOGIN_URL=http://localhost:80/login
VITE_KRATOS_PUBLIC_URL=http://localhost:4433
```

---

## 微信小程序集成

### 架构流程

```
┌─────────────┐
│  用户点击   │
│ "微信登录"  │
└──────┬──────┘
       │
       ▼
┌─────────────────┐
│ wx.login()      │
│ 获取 js_code    │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ wx.getPhoneNumber│
│ 获取 phone_code  │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 生成 PKCE 参数  │
│ code_verifier   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 调用 OneAuth    │
│ Native API      │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 获取 Token      │
│ access_token    │
│ refresh_token   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 保存到本地存储   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 跳转到首页      │
└─────────────────┘
```

### 时序图

```mermaid
sequenceDiagram
    participant User as 用户
    participant MiniApp as 微信小程序
    participant WeChat as 微信服务器
    participant OneAuth as OneAuth API<br/>(:8080)
    participant Hydra as Hydra<br/>(:4444)
    participant Backend as Backend<br/>(:4000)

    Note over User,Hydra: 1️⃣ 微信登录
    User->>MiniApp: 点击"微信登录"按钮
    MiniApp->>WeChat: wx.login()
    WeChat-->>MiniApp: 返回 js_code

    User->>MiniApp: 点击"授权手机号"
    MiniApp->>WeChat: wx.getPhoneNumber()
    WeChat-->>MiniApp: 返回 phone_code

    MiniApp->>MiniApp: 生成 PKCE<br/>code_verifier, code_challenge

    Note over User,Hydra: 2️⃣ OneAuth 代理登录
    MiniApp->>OneAuth: POST /oauth/native/wechat<br/>{js_code, phone_code, code_verifier}
    OneAuth->>WeChat: 用 js_code 换取 openid/unionid
    WeChat-->>OneAuth: {openid, unionid, session_key}
    OneAuth->>WeChat: 用 phone_code 获取手机号
    WeChat-->>OneAuth: {phoneNumber: "+8613800138000"}

    OneAuth->>Hydra: 内部代理 OAuth2 流程
    Note right of OneAuth: 自动完成:<br/>1. 授权请求<br/>2. 登录接受<br/>3. 同意接受<br/>4. Token 交换
    Hydra-->>OneAuth: {access_token, refresh_token, id_token}

    OneAuth-->>MiniApp: 200 OK<br/>{access_token, refresh_token, ...}

    MiniApp->>MiniApp: 保存 Token 到本地存储
    MiniApp->>User: 跳转到首页

    Note over User,Backend: 3️⃣ 业务请求
    User->>MiniApp: 操作（如查看数据）
    MiniApp->>Backend: GET /api/data<br/>Authorization: Bearer {access_token}
    Backend->>Hydra: POST /admin/oauth2/introspect<br/>{token: access_token}
    Hydra-->>Backend: {active: true, sub: "wechat-mini:unionid"}
    Backend->>Backend: 业务逻辑处理
    Backend-->>MiniApp: 返回数据
    MiniApp-->>User: 显示数据

    Note over User,Backend: 4️⃣ Token 刷新
    alt Token 过期
        MiniApp->>Backend: GET /api/data<br/>Authorization: Bearer {expired_token}
        Backend-->>MiniApp: 401 Unauthorized
        MiniApp->>Hydra: POST /oauth2/token<br/>{grant_type: refresh_token}
        Hydra-->>MiniApp: {access_token: new_token, ...}
        MiniApp->>MiniApp: 更新本地存储
        MiniApp->>Backend: 重试请求 (新 Token)
        Backend-->>MiniApp: 返回数据
    end
```

### 接口调用说明

#### 1. 微信小程序登录

**目的**: 使用微信账号登录并获取 OAuth2 Token

```typescript
// apis/oneauth.ts
import Taro from '@tarojs/taro'

export async function wechatMiniLogin(params: {
  jsCode: string
  phoneCode: string
  codeVerifier: string
}) {
  const response = await Taro.request({
    url: 'http://localhost:8080/oauth/native/wechat',
    method: 'POST',
    header: {
      'Content-Type': 'application/json'
    },
    data: {
      client_id: 'oneauth-wechat-mini',
      js_code: params.jsCode,
      phone_code: params.phoneCode,
      code_verifier: params.codeVerifier,
      scope: 'openid profile offline'
    }
  })

  if (response.statusCode === 200) {
    return response.data
  }

  throw new Error('Login failed')
}
```

**接口**: `POST http://localhost:8080/oauth/native/wechat`

**请求体**:
```json
{
  "client_id": "oneauth-wechat-mini",
  "js_code": "061abc2w3xyz789",
  "phone_code": "abcd1234xyz",
  "code_verifier": "dBjftJeZ292sAKC4v...dGGxJZT_cHhE",
  "scope": "openid profile offline"
}
```

**响应** (200 OK):
```json
{
  "access_token": "ory_at_abc123...",
  "refresh_token": "ory_rt_xyz789...",
  "id_token": "eyJhbGciOiJSUzI1NiIs...",
  "token_type": "bearer",
  "expires_in": 3599,
  "scope": "openid profile offline",
  "subject": "wechat-mini:unionid_abc123",
  "wechat_unionid": "unionid_abc123",
  "wechat_openid": "openid_xyz789",
  "phone_number": "+8613800138000",
  "phone_country_code": "86",
  "phone_pure_number": "13800138000"
}
```

#### 2. 查询会话状态

**目的**: 验证 Token 是否有效

```typescript
// apis/oneauth.ts
export async function checkSession(accessToken: string) {
  const response = await Taro.request({
    url: 'http://localhost:8080/oauth/native/session',
    method: 'GET',
    header: {
      'Authorization': `Bearer ${accessToken}`
    }
  })

  return response.data
}
```

**接口**: `GET http://localhost:8080/oauth/native/session`

**请求头**: `Authorization: Bearer {access_token}`

**响应** (200 OK):
```json
{
  "active": true,
  "sub": "wechat-mini:unionid_abc123",
  "client_id": "oneauth-wechat-mini",
  "scope": "openid profile offline",
  "exp": 1732012345,
  "wechat_openid": "openid_xyz789",
  "phone_number": "+8613800138000"
}
```

#### 3. 刷新 Token (✨ 使用 OneAuth 统一服务)

**目的**: 使用 refresh_token 获取新的 access_token

```typescript
// utils/auth.ts
export async function refreshAccessToken(): Promise<string | null> {
  const refreshToken = Taro.getStorageSync('refreshToken')
  if (!refreshToken) return null

  try {
    console.log('🔄 Refreshing access token via OneAuth unified service...')

    // ✅ 通过 OneAuth 统一服务刷新 token (与 Web 端保持一致)
    const response = await Taro.request<{
      access_token?: string
      refresh_token?: string
      token_type?: string
      expires_in?: number
    }>({
      url: `${host.oneauth}/api/oauth/refresh`,
      method: 'POST',
      header: {
        'Content-Type': 'application/json',
      },
      data: {
        refresh_token: refreshToken,
      },
    })

    if (response.statusCode === 200 && response.data.access_token) {
      console.log('✅ Token refreshed successfully via OneAuth')

      const bearer = `${response.data.token_type || 'Bearer'} ${response.data.access_token}`
      Taro.setStorageSync('token', bearer)
      if (response.data.refresh_token) {
        Taro.setStorageSync('refreshToken', response.data.refresh_token)
      }
      return bearer
    }
  } catch (error) {
    console.error('❌ Failed to refresh token via OneAuth:', error)
  }

  clearAuthStorage()
  return null
}
```

**接口**: `POST http://localhost:8080/api/oauth/refresh` (OneAuth 统一服务)

**请求体** (JSON):
```json
{
  "refresh_token": "ory_rt_xyz789..."
}
```

**响应** (200 OK):
```json
{
  "access_token": "ory_at_new123...",
  "refresh_token": "ory_rt_new789...",
  "token_type": "Bearer",
  "expires_in": 3599,
  "scope": "openid profile offline"
}
```

**优势**:
- ✅ 统一入口，与 Web 端使用相同接口
- ✅ 自动处理 Kratos Session 同步
- ✅ 更好的错误处理和日志记录

**详见**: [OneAuth Token 刷新实现文档](./ONEAUTH_TOKEN_REFRESH_SUMMARY.md)

### 完整代码示例

```typescript
// pages/login/login.tsx
import Taro from '@tarojs/taro'
import { View, Button } from '@tarojs/components'
import { wechatMiniLogin } from '@/apis/oneauth'
import { generateCodeVerifier, generateCodeChallenge } from '@/utils/pkce'

export default function LoginPage() {

  // 微信登录
  const handleWechatLogin = async () => {
    try {
      // 1. 微信登录获取 js_code
      const { code: jsCode } = await Taro.login()

      // 2. 生成 PKCE 参数
      const codeVerifier = generateCodeVerifier()

      // 3. 等待用户授权手机号
      Taro.showModal({
        title: '提示',
        content: '需要获取您的手机号以完成登录',
        success: () => {
          // 用户点击"获取手机号"按钮后触发
        }
      })

    } catch (error) {
      Taro.showToast({
        title: '登录失败',
        icon: 'none'
      })
    }
  }

  // 处理手机号授权
  const handleGetPhoneNumber = async (e) => {
    const { code: phoneCode } = e.detail

    if (!phoneCode) {
      Taro.showToast({ title: '需要授权手机号', icon: 'none' })
      return
    }

    try {
      const { code: jsCode } = await Taro.login()
      const codeVerifier = generateCodeVerifier()

      // 4. 调用 OneAuth 登录
      const response = await wechatMiniLogin({
        jsCode,
        phoneCode,
        codeVerifier
      })

      // 5. 保存 Token
      Taro.setStorageSync('token', `Bearer ${response.access_token}`)
      Taro.setStorageSync('refreshToken', response.refresh_token)
      Taro.setStorageSync('userInfo', {
        subject: response.subject,
        phone: response.phone_number,
        unionid: response.wechat_unionid
      })

      // 6. 跳转首页
      Taro.switchTab({ url: '/pages/home/home' })

    } catch (error) {
      Taro.showToast({ title: '登录失败', icon: 'none' })
    }
  }

  return (
    <View className="login-page">
      <View className="logo">Logo</View>
      <Button
        type="primary"
        openType="getPhoneNumber"
        onGetPhoneNumber={handleGetPhoneNumber}
      >
        微信登录
      </Button>
    </View>
  )
}
```

```typescript
// utils/pkce.ts
import crypto from 'crypto-js'

// 生成 Code Verifier (43-128 字符)
export function generateCodeVerifier(): string {
  const array = new Uint8Array(32)
  crypto.lib.WordArray.random(32).words.forEach((word, i) => {
    array[i * 4] = (word >> 24) & 0xff
    array[i * 4 + 1] = (word >> 16) & 0xff
    array[i * 4 + 2] = (word >> 8) & 0xff
    array[i * 4 + 3] = word & 0xff
  })
  return base64UrlEncode(array)
}

// 生成 Code Challenge
export function generateCodeChallenge(verifier: string): string {
  const hash = crypto.SHA256(verifier)
  return base64UrlEncode(hash)
}

function base64UrlEncode(input: any): string {
  return crypto.enc.Base64.stringify(input)
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=/g, '')
}
```

```typescript
// http.ts - 请求拦截器
import Taro from '@tarojs/taro'
import { refreshAccessToken } from '@/utils/auth'

Taro.addInterceptor((chain) => {
  const requestParams = chain.requestParams
  const token = Taro.getStorageSync('token')

  // 自动添加 Authorization header
  if (token) {
    requestParams.header = {
      ...requestParams.header,
      'Authorization': token
    }
  }

  return chain.proceed(requestParams).then((response) => {
    // Token 过期自动刷新
    if (response.statusCode === 401) {
      return refreshAccessToken().then((newToken) => {
        if (newToken) {
          requestParams.header.Authorization = newToken
          return chain.proceed(requestParams)
        } else {
          // 刷新失败，跳转登录页
          Taro.redirectTo({ url: '/pages/login/login' })
          return Promise.reject('Token refresh failed')
        }
      })
    }
    return response
  })
})
```

### 配置说明

```javascript
// host.ts
export default {
  oneauth: 'http://localhost:8080',
  hydra: 'http://localhost:4444',
  backend: 'http://localhost:4000',
  hydraClientId: 'oneauth-wechat-mini',
  scope: 'openid profile offline'
}
```

---

## Backend 集成

### 架构流程

```
┌─────────────┐
│ 客户端请求   │
│ (携带 Token) │
└──────┬──────┘
       │
       ▼
┌─────────────────┐
│ Backend 中间件   │
│ (Token 验证)     │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│ 调用 Hydra      │
│ Introspection   │
└────────┬────────┘
         │
    ┌────┴────┐
    │         │
  有效      无效
    │         │
    │         ▼
    │   ┌──────────┐
    │   │ 返回 401  │
    │   └──────────┘
    │
    ▼
┌─────────────┐
│ 提取用户信息 │
│ 注入上下文   │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 执行业务逻辑 │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ 返回响应     │
└─────────────┘
```

### 时序图

```mermaid
sequenceDiagram
    participant Client as 客户端<br/>(Web/小程序)
    participant Backend as Backend
    participant Hydra as Hydra Admin<br/>(:4445)

    Note over Client,Hydra: 正常请求流程
    Client->>Backend: GET /api/data<br/>Authorization: Bearer {token}
    Backend->>Backend: 提取 Token
    Backend->>Hydra: POST /admin/oauth2/introspect<br/>{token: "ory_at_..."}

    alt Token 有效
        Hydra-->>Backend: 200 OK<br/>{active: true, sub: "user-id", scope: "..."}
        Backend->>Backend: 注入用户信息到上下文<br/>ctx.user_id = "user-id"
        Backend->>Backend: 执行业务逻辑
        Backend-->>Client: 200 OK<br/>{data: [...]}
    else Token 无效
        Hydra-->>Backend: 200 OK<br/>{active: false}
        Backend-->>Client: 401 Unauthorized<br/>{error: "Invalid token"}
    end

    Note over Client,Hydra: Token 过期处理
    Client->>Backend: GET /api/data<br/>Authorization: Bearer {expired_token}
    Backend->>Hydra: POST /admin/oauth2/introspect
    Hydra-->>Backend: {active: false}
    Backend-->>Client: 401 Unauthorized

    Client->>Client: 使用 refresh_token<br/>刷新 access_token
    Client->>Backend: GET /api/data<br/>Authorization: Bearer {new_token}
    Backend->>Hydra: POST /admin/oauth2/introspect
    Hydra-->>Backend: {active: true, ...}
    Backend-->>Client: 200 OK
```

### 接口调用说明

#### Token Introspection

**目的**: 验证 OAuth2 Access Token 是否有效

```elixir
# lib/synnovator/auth/token_verifier.ex
defmodule Synnovator.Auth.TokenVerifier do
  require Logger

  def verify_token(token) do
    hydra_url = System.get_env("HYDRA_ADMIN_URL") || "http://localhost:4445"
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

**接口**: `POST http://localhost:4445/admin/oauth2/introspect`

**请求头**:
```
Content-Type: application/x-www-form-urlencoded
Authorization: Bearer {hydra_admin_token}
```

**请求体** (form-urlencoded):
```
token=ory_at_abc123...
```

**响应** (200 OK) - Token 有效:
```json
{
  "active": true,
  "scope": "openid profile offline",
  "client_id": "oneauth-wechat-mini",
  "sub": "wechat-mini:unionid_abc123",
  "exp": 1732012345,
  "iat": 1732008745,
  "iss": "http://localhost:4444",
  "token_type": "Bearer",
  "token_use": "access_token"
}
```

**响应** (200 OK) - Token 无效:
```json
{
  "active": false
}
```

### 完整代码示例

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
      |> assign(:token_claims, claims)
      |> assign(:user_id, claims["sub"])
      |> assign(:client_id, claims["client_id"])
      |> assign(:scope, claims["scope"])
    else
      _ ->
        conn
        |> put_status(401)
        |> Phoenix.Controller.json(%{error: "Unauthorized"})
        |> halt()
    end
  end
end
```

```elixir
# lib/synnovator_web/router.ex
defmodule SynnovatorWeb.Router do
  use SynnovatorWeb, :router

  pipeline :api do
    plug :accepts, ["json"]
  end

  pipeline :authenticated do
    plug SynnovatorWeb.Plugs.AuthPlug
  end

  scope "/api", SynnovatorWeb do
    pipe_through [:api, :authenticated]

    get "/data", DataController, :index
    get "/profile", ProfileController, :show
  end
end
```

```elixir
# lib/synnovator_web/controllers/data_controller.ex
defmodule SynnovatorWeb.DataController do
  use SynnovatorWeb, :controller

  def index(conn, _params) do
    # 获取当前用户信息
    user_id = conn.assigns.user_id
    claims = conn.assigns.token_claims

    IO.inspect(user_id, label: "User ID")
    IO.inspect(claims, label: "Token Claims")

    # 业务逻辑
    data = %{
      user_id: user_id,
      message: "Hello from backend",
      data: [...]
    }

    json(conn, data)
  end
end
```

### 配置说明

```elixir
# config/runtime.exs
config :synnovator,
  hydra_admin_url: System.get_env("HYDRA_ADMIN_URL") || "http://localhost:4445",
  hydra_admin_token: System.get_env("HYDRA_ADMIN_TOKEN") || ""
```

```bash
# .env
HYDRA_ADMIN_URL=http://localhost:4445
HYDRA_ADMIN_TOKEN=your_admin_token_here
```

---

## Backend 性能优化 ⚡

### ⚠️ 性能问题

**问题**: 每个请求都调用 Hydra Introspection 会导致：
- ❌ 响应延迟增加 (50-100ms)
- ❌ Hydra 服务器负载过高
- ❌ 无法支持高并发
- ❌ 成本增加

### ✅ 推荐方案

#### **方案 1: Token 缓存（快速见效）**

```elixir
# 在 Backend 添加缓存层
# 详见: docs/TOKEN_VERIFICATION_OPTIMIZATION.md

defmodule Synnovator.Auth.TokenCache do
  # 缓存已验证的 Token，避免重复调用 Hydra
  # TTL: 5 分钟
  # 缓存命中率: 90-95%
  # 性能提升: 从 80ms 降至 5ms
end
```

**效果**:
- ✅ 延迟降低 95%
- ✅ Hydra 负载降低 90%
- ✅ 支持并发提升 20 倍

#### **方案 2: JWT 本地验证（终极方案）**

```yaml
# 配置 Hydra 使用 JWT Token
strategies:
  access_token: jwt
```

```elixir
# Backend 本地验证 JWT，无需调用 Hydra
defmodule Synnovator.Auth.JWTVerifier do
  # 完全本地验证，<1ms
  # Hydra 负载: 接近 0
end
```

**效果**:
- ✅ 延迟 <1ms
- ✅ 零 Hydra 负载
- ✅ 支持 10000+ QPS

### 📚 详细文档

完整的性能优化指南，包括代码实现、配置调优、性能测试：
➡️ **[TOKEN_VERIFICATION_OPTIMIZATION.md](./TOKEN_VERIFICATION_OPTIMIZATION.md)**

---

## 接口速查表

### OneAuth API (:8080)

| 接口 | 方法 | 用途 | 客户端 |
|-----|------|------|--------|
| `/oauth/native/wechat` | POST | 微信小程序登录 | 小程序 |
| `/oauth/native/session` | GET | 查询会话状态 | 小程序 |
| `/api/oauth/web/exchange` ✨ | POST | Web 端静默 Token Exchange | Web |
| `/api/oauth/refresh` ✨ | POST | 统一 Token 刷新服务 | Web、小程序 |
| `/api/oauth/logout` ✨ | POST | 统一登出服务 | Web、小程序 |
| `/oauth/token/verify` | POST | Token 验证（简化） | Backend |

### Kratos API (:4433)

| 接口 | 方法 | 用途 | 客户端 |
|-----|------|------|--------|
| `/sessions/whoami` | GET | 查询当前会话 | Web、Backend |
| `/self-service/logout/browser` | GET | 获取登出 URL | Web |

### Hydra API (:4444)

| 接口 | 方法 | 用途 | 客户端 |
|-----|------|------|--------|
| `/oauth2/auth` | GET | OAuth2 授权请求 | Web |
| `/oauth2/token` | POST | Token 交换 | Web |
| `/oauth2/revoke` | POST | Token 撤销 (已废弃) ⚠️ | - |

**注意**: Web 端可使用 OneAuth 静默换取 Token (`/api/oauth/web/exchange`)；Token 刷新和登出请使用统一服务 (`/api/oauth/refresh`, `/api/oauth/logout`)

### Hydra Admin API (:4445)

| 接口 | 方法 | 用途 | 客户端 |
|-----|------|------|--------|
| `/admin/oauth2/introspect` | POST | Token 自省 | Backend |

### OneAuth Web (:80)

| 路径 | 用途 | 客户端 |
|-----|------|--------|
| `/login?return_to=...` | 统一登录页 | Web |
| `/register?return_to=...` | 统一注册页 | Web |

---

## 最佳实践

### Web 端

✅ **DO**:
- 使用 OneAuth 统一登录页，无需自行开发登录界面
- 在每次路由变化时检查登录状态
- 使用 `credentials: 'include'` 自动携带 Cookie
- 登出时使用 Kratos 的 logout_url

❌ **DON'T**:
- 不要尝试手动管理 Session Cookie
- 不要在前端存储敏感的用户信息
- 不要直接调用 Kratos Admin API

### 微信小程序

✅ **DO**:
- 使用 PKCE 保护授权码流程
- 安全存储 Token 和 Refresh Token
- 实现自动 Token 刷新机制
- 在请求拦截器中统一处理 401

❌ **DON'T**:
- 不要在代码中硬编码 client_secret（使用 PKCE 方式）
- 不要忽略 Token 过期处理
- 不要频繁刷新 Token（浪费资源）

### Backend

✅ **DO**:
- 使用中间件统一处理 Token 验证
- 缓存 Introspection 结果（1-5分钟）
- 记录 Token 验证失败日志
- 使用环境变量配置 Hydra 连接

❌ **DON'T**:
- 不要跳过 Token 验证
- 不要信任客户端传递的用户信息（必须验证 Token）
- 不要在响应中泄露 Token 验证细节

---

**文档维护**: OneAuth Team @ H2OS Labs
**最后更新**: 2025-12-01
**版本**: v2.1.0
