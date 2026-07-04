# OneAuth 客户端接入指南

**版本**: v2.0 (代理架构)
**更新日期**: 2026-01-08

---

## 📋 目录

1. [架构概述](#架构概述)
2. [接入方式](#接入方式)
3. [Web 应用接入](#web-应用接入)
4. [移动应用接入](#移动应用接入)
5. [CLI 工具接入](#cli-工具接入)
6. [后端服务接入](#后端服务接入)
7. [环境配置](#环境配置)
8. [常见问题](#常见问题)

---

## 🏗️ 架构概述

### OneAuth 统一代理架构

```
┌─────────────────────────────────────────────────────┐
│              OneAuth 统一入口                        │
│         https://auth.yourdomain.com                 │
├─────────────────────────────────────────────────────┤
│                                                      │
│  /.well-known/openid-configuration                  │
│  ├─ OIDC Discovery (自动获取端点)                    │
│  └─ 客户端通过此端点自动配置                          │
│                                                      │
│  /api/oauth2/*                                       │
│  ├─ /api/oauth2/auth (授权端点)                      │
│  ├─ /api/oauth2/token (Token 端点)                   │
│  ├─ /api/oauth2/revoke (撤销端点)                    │
│  ├─ /api/oauth2/userinfo (用户信息)                  │
│  └─ 代理到 Hydra Public API                         │
│                                                      │
│  /api/kratos/*                                       │
│  ├─ /api/kratos/self-service/* (登录/注册流程)       │
│  ├─ /api/kratos/sessions/* (会话管理)                │
│  └─ 代理到 Kratos Public API                        │
│                                                      │
│  /api/* (OneAuth 自定义 API)                         │
│  ├─ /api/oauth/refresh (统一 Token 刷新)             │
│  ├─ /api/oauth/logout (统一登出)                     │
│  └─ /api/oauth/web/exchange (静默登录)               │
│                                                      │
└─────────────────────────────────────────────────────┘
                         │
                         ├─→ Hydra (内部)
                         ├─→ Kratos (内部)
                         └─→ OneAuth Backend (内部)
```

### 核心优势

✅ **单一入口**: 所有客户端只需知道一个 URL
✅ **OIDC 标准**: 支持标准 OIDC Discovery，自动配置
✅ **统一管理**: 认证和授权逻辑集中管理
✅ **安全可控**: Hydra/Kratos 不对外暴露

---

## 🔌 接入方式

### 方式 1: OIDC Discovery (推荐)

**适用于**: 所有支持 OIDC 的客户端

```typescript
// 客户端配置
const config = {
  issuer: 'https://auth.yourdomain.com',  // 只需一个 URL!
  clientId: 'your-client-id',
  redirectUri: 'https://yourapp.com/callback',
  scope: 'openid profile email offline_access',
};

// SDK 会自动从 /.well-known/openid-configuration 获取端点
```

**自动获取的端点**:
- `authorization_endpoint`: `https://auth.yourdomain.com/api/oauth2/auth`
- `token_endpoint`: `https://auth.yourdomain.com/api/oauth2/token`
- `userinfo_endpoint`: `https://auth.yourdomain.com/api/oauth2/userinfo`
- `jwks_uri`: `https://auth.yourdomain.com/.well-known/jwks.json`
- 等等...

### 方式 2: 手动配置端点

**适用于**: 不支持 OIDC Discovery 的客户端

```yaml
oauth2:
  authorization_endpoint: https://auth.yourdomain.com/api/oauth2/auth
  token_endpoint: https://auth.yourdomain.com/api/oauth2/token
  userinfo_endpoint: https://auth.yourdomain.com/api/oauth2/userinfo
  revoke_endpoint: https://auth.yourdomain.com/api/oauth2/revoke
```

---

## 🌐 Web 应用接入

### TypeScript/JavaScript (推荐)

#### 1. 安装依赖

```bash
npm install oidc-client-ts
```

#### 2. 配置 OIDC 客户端

```typescript
// auth-config.ts
import { UserManager } from 'oidc-client-ts';

const userManager = new UserManager({
  // ✅ 只需配置 issuer，自动 Discovery
  authority: 'https://auth.yourdomain.com',
  client_id: 'your-web-app',
  redirect_uri: 'https://yourapp.com/callback',
  post_logout_redirect_uri: 'https://yourapp.com',
  response_type: 'code',
  scope: 'openid profile email offline_access',

  // PKCE (推荐)
  automaticSilentRenew: true,
  loadUserInfo: true,
});

export default userManager;
```

#### 3. 登录流程

```typescript
// Login.tsx
import userManager from './auth-config';

// 跳转到登录页
async function login() {
  await userManager.signinRedirect();
}

// 处理回调
async function handleCallback() {
  const user = await userManager.signinRedirectCallback();
  console.log('登录成功:', user);

  // 获取 tokens
  console.log('Access Token:', user.access_token);
  console.log('ID Token:', user.id_token);
  console.log('Refresh Token:', user.refresh_token);
}

// 登出
async function logout() {
  await userManager.signoutRedirect();
}
```

#### 4. 使用 Access Token 调用 API

```typescript
// api-client.ts
import userManager from './auth-config';

async function callAPI(endpoint: string) {
  const user = await userManager.getUser();

  if (!user || user.expired) {
    throw new Error('未登录或 Token 已过期');
  }

  const response = await fetch(`https://api.yourapp.com${endpoint}`, {
    headers: {
      'Authorization': `Bearer ${user.access_token}`,
    },
  });

  return response.json();
}
```

#### 5. 自动刷新 Token

```typescript
// oidc-client-ts 会自动刷新，也可以手动刷新
async function refreshToken() {
  const user = await userManager.signinSilent();
  console.log('Token 已刷新:', user.access_token);
}
```

---

### React 示例

```typescript
// useAuth.ts
import { useEffect, useState } from 'react';
import userManager from './auth-config';
import type { User } from 'oidc-client-ts';

export function useAuth() {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    // 加载用户
    userManager.getUser().then((user) => {
      setUser(user);
      setLoading(false);
    });

    // 监听用户变化
    const onUserLoaded = (user: User) => setUser(user);
    const onUserUnloaded = () => setUser(null);

    userManager.events.addUserLoaded(onUserLoaded);
    userManager.events.addUserUnloaded(onUserUnloaded);

    return () => {
      userManager.events.removeUserLoaded(onUserLoaded);
      userManager.events.removeUserUnloaded(onUserUnloaded);
    };
  }, []);

  return {
    user,
    loading,
    login: () => userManager.signinRedirect(),
    logout: () => userManager.signoutRedirect(),
    isAuthenticated: user && !user.expired,
  };
}

// App.tsx
import { useAuth } from './useAuth';

function App() {
  const { user, loading, login, logout, isAuthenticated } = useAuth();

  if (loading) return <div>Loading...</div>;

  return (
    <div>
      {isAuthenticated ? (
        <>
          <h1>欢迎, {user?.profile.name}</h1>
          <button onClick={logout}>登出</button>
        </>
      ) : (
        <button onClick={login}>登录</button>
      )}
    </div>
  );
}
```

---

## 📱 移动应用接入

### iOS (Swift)

#### 1. 安装 AppAuth

```ruby
# Podfile
pod 'AppAuth'
```

#### 2. 配置和登录

```swift
import AppAuth

class AuthManager {
    var authState: OIDAuthState?

    func login(viewController: UIViewController) {
        // 通过 Discovery 自动配置
        let issuerURL = URL(string: "https://auth.yourdomain.com")!

        OIDAuthorizationService.discoverConfiguration(forIssuer: issuerURL) { configuration, error in
            guard let config = configuration else {
                print("Error: \\(error?.localizedDescription ?? "Unknown")")
                return
            }

            // 创建授权请求
            let request = OIDAuthorizationRequest(
                configuration: config,
                clientId: "your-mobile-app",
                scopes: ["openid", "profile", "email", "offline_access"],
                redirectURL: URL(string: "yourapp://callback")!,
                responseType: OIDResponseTypeCode,
                additionalParameters: nil
            )

            // 发起授权
            let appDelegate = UIApplication.shared.delegate as! AppDelegate
            appDelegate.currentAuthorizationFlow = OIDAuthState.authState(
                byPresenting: request,
                presenting: viewController
            ) { authState, error in
                if let authState = authState {
                    self.authState = authState
                    print("Access Token: \\(authState.lastTokenResponse?.accessToken ?? "")")
                } else {
                    print("Error: \\(error?.localizedDescription ?? "Unknown")")
                }
            }
        }
    }

    func callAPI(endpoint: String, completion: @escaping (Data?) -> Void) {
        guard let accessToken = authState?.lastTokenResponse?.accessToken else {
            completion(nil)
            return
        }

        var request = URLRequest(url: URL(string: "https://api.yourapp.com\\(endpoint)")!)
        request.setValue("Bearer \\(accessToken)", forHTTPHeaderField: "Authorization")

        URLSession.shared.dataTask(with: request) { data, response, error in
            completion(data)
        }.resume()
    }
}
```

### Android (Kotlin)

#### 1. 添加依赖

```gradle
// build.gradle
implementation 'net.openid:appauth:0.11.1'
```

#### 2. 配置和登录

```kotlin
import net.openid.appauth.*

class AuthManager(private val context: Context) {
    private var authState: AuthState? = null

    fun login(activity: Activity) {
        // 通过 Discovery 自动配置
        val issuerUri = Uri.parse("https://auth.yourdomain.com")

        AuthorizationServiceConfiguration.fetchFromIssuer(issuerUri) { serviceConfig, ex ->
            if (ex != null) {
                Log.e("Auth", "Failed to fetch configuration", ex)
                return@fetchFromIssuer
            }

            // 创建授权请求
            val authRequest = AuthorizationRequest.Builder(
                serviceConfig!!,
                "your-mobile-app",
                ResponseTypeValues.CODE,
                Uri.parse("yourapp://callback")
            ).setScopes("openid", "profile", "email", "offline_access")
             .build()

            // 发起授权
            val authService = AuthorizationService(context)
            val authIntent = authService.getAuthorizationRequestIntent(authRequest)
            activity.startActivityForResult(authIntent, AUTH_REQUEST_CODE)
        }
    }

    fun handleAuthResponse(data: Intent?, callback: (String?) -> Unit) {
        val response = AuthorizationResponse.fromIntent(data!!)
        val ex = AuthorizationException.fromIntent(data)

        authState = AuthState(response, ex)

        if (response != null) {
            val authService = AuthorizationService(context)
            authService.performTokenRequest(response.createTokenExchangeRequest()) { tokenResponse, ex ->
                if (tokenResponse != null) {
                    authState?.update(tokenResponse, ex)
                    callback(tokenResponse.accessToken)
                } else {
                    callback(null)
                }
            }
        }
    }
}
```

---

## 🖥️ CLI 工具接入

### Go 示例

```go
package main

import (
    "context"
    "fmt"
    "net/http"

    "github.com/coreos/go-oidc/v3/oidc"
    "golang.org/x/oauth2"
)

func main() {
    ctx := context.Background()

    // ✅ 通过 OIDC Discovery 自动配置
    provider, err := oidc.NewProvider(ctx, "https://auth.yourdomain.com")
    if err != nil {
        panic(err)
    }

    // OAuth2 配置
    config := oauth2.Config{
        ClientID:     "onesystem-cli",
        RedirectURL:  "http://localhost:8888/callback",
        Endpoint:     provider.Endpoint(),  // 自动获取端点
        Scopes:       []string{oidc.ScopeOpenID, "profile", "offline_access"},
    }

    // 生成授权 URL
    authURL := config.AuthCodeURL("state", oauth2.AccessTypeOffline)
    fmt.Printf("请访问: %s\\n", authURL)

    // 启动本地服务器接收回调
    http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
        code := r.URL.Query().Get("code")

        // 交换 Token
        token, err := config.Exchange(ctx, code)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        fmt.Printf("Access Token: %s\\n", token.AccessToken)
        fmt.Printf("Refresh Token: %s\\n", token.RefreshToken)

        w.Write([]byte("登录成功！"))
    })

    http.ListenAndServe(":8888", nil)
}
```

### Python 示例

```python
from authlib.integrations.requests_client import OAuth2Session

# OIDC Discovery 配置
client = OAuth2Session(
    client_id='your-python-app',
    redirect_uri='http://localhost:8000/callback',
    scope='openid profile email offline_access',
)

# 自动发现端点
client.register_client_and_fetch_metadata('https://auth.yourdomain.com')

# 生成授权 URL
authorization_url, state = client.create_authorization_url(
    'https://auth.yourdomain.com/api/oauth2/auth'
)

print(f'请访问: {authorization_url}')

# 处理回调
def callback(request):
    token = client.fetch_token(
        'https://auth.yourdomain.com/api/oauth2/token',
        authorization_response=request.url,
    )

    print(f'Access Token: {token["access_token"]}')
    return token
```

---

## 🔧 后端服务接入

### Token 验证

#### 方式 1: JWT 本地验证 (推荐，高性能)

```go
package main

import (
    "context"
    "github.com/coreos/go-oidc/v3/oidc"
)

func verifyToken(token string) (*oidc.IDToken, error) {
    ctx := context.Background()

    // 配置 OIDC Provider
    provider, err := oidc.NewProvider(ctx, "https://auth.yourdomain.com")
    if err != nil {
        return nil, err
    }

    // 配置 Verifier
    verifier := provider.Verifier(&oidc.Config{
        ClientID: "your-backend-service",
    })

    // 验证 Token
    idToken, err := verifier.Verify(ctx, token)
    if err != nil {
        return nil, err
    }

    return idToken, nil
}
```

#### 方式 2: Token Introspection (实时验证)

```bash
curl -X POST https://auth.yourdomain.com/api/oauth2/introspect \\
  -u "your-client-id:your-client-secret" \\
  -d "token=<access_token>"

# 响应
{
  "active": true,
  "scope": "openid profile email",
  "client_id": "your-client-id",
  "sub": "user-id",
  "exp": 1736380800
}
```

---

## ⚙️ 环境配置

### 开发环境

```yaml
# .env.development
ONEAUTH_ISSUER=http://localhost:8080
ONEAUTH_CLIENT_ID=your-dev-app
ONEAUTH_CLIENT_SECRET=dev-secret
ONEAUTH_REDIRECT_URI=http://localhost:3000/callback
```

### 测试环境

```yaml
# .env.test
ONEAUTH_ISSUER=https://auth-test.yourdomain.com
ONEAUTH_CLIENT_ID=your-test-app
ONEAUTH_CLIENT_SECRET=test-secret
ONEAUTH_REDIRECT_URI=https://test.yourapp.com/callback
```

### 生产环境

```yaml
# .env.production
ONEAUTH_ISSUER=https://auth.yourdomain.com
ONEAUTH_CLIENT_ID=your-prod-app
ONEAUTH_CLIENT_SECRET=<strong-secret>
ONEAUTH_REDIRECT_URI=https://yourapp.com/callback
```

---

## ❓ 常见问题

### Q1: 如何注册客户端？

联系 OneAuth 管理员创建 OAuth2 Client，提供：
- 应用名称
- 回调 URL
- 需要的 Scopes
- 是否需要 Client Secret (Public/Confidential)

### Q2: Token 过期怎么办？

使用 Refresh Token 刷新：

```bash
curl -X POST https://auth.yourdomain.com/api/oauth2/token \\
  -d "grant_type=refresh_token" \\
  -d "refresh_token=<your_refresh_token>" \\
  -d "client_id=<your_client_id>" \\
  -d "client_secret=<your_client_secret>"
```

### Q3: 如何获取用户信息？

```bash
curl https://auth.yourdomain.com/api/oauth2/userinfo \\
  -H "Authorization: Bearer <access_token>"
```

### Q4: 支持哪些 Scopes？

- `openid`: 必需，启用 OIDC
- `profile`: 用户基本信息 (name, username)
- `email`: 邮箱地址
- `phone`: 手机号
- `offline_access`: 获取 Refresh Token

### Q5: PKCE 是强制的吗？

- 公开客户端（SPA、移动应用、CLI）: **强制**
- 机密客户端（后端服务）: 可选，但推荐

---

## 📚 相关文档

- [OIDC 标准](https://openid.net/connect/)
- [OAuth 2.0 RFC](https://oauth.net/2/)
- [PKCE RFC](https://oauth.net/2/pkce/)
- [OneAuth 迁移指南](./MIGRATION_GUIDE.md)

---

**维护者**: OneAuth Team
**最后更新**: 2026-01-08
