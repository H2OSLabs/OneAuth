# Ory Hydra 集成指南

## 📖 概述

One-Auth 当前基于 **Ory Kratos** 提供身份认证和用户管理功能。Kratos 本身**不是 OAuth2/OIDC Provider**，而是专注于身份管理的系统。

如果你需要将 One-Auth 作为标准的 **OAuth2/OIDC Provider**，为其他第三方应用提供统一登录（SSO），你需要集成 **Ory Hydra**。

## 🔄 Kratos vs Hydra

| 功能 | Ory Kratos | Ory Hydra |
|------|-----------|-----------|
| **定位** | 身份管理 (Identity Management) | OAuth2/OIDC 授权服务器 |
| **认证方式** | Session Cookie | OAuth2 Token (Access/Refresh/ID Token) |
| **用户登录** | ✅ 完整的登录、注册、恢复流程 | ❌ 需要外部身份提供者 |
| **OAuth2 Provider** | ❌ 不支持 | ✅ 完整支持 |
| **适用场景** | 单一应用或微服务内部认证 | 多应用 SSO，第三方应用集成 |
| **用户管理** | ✅ 完整的用户数据模型 | ❌ 只管理 OAuth2 客户端 |

## 🏗️ Kratos + Hydra 架构

```
┌─────────────────────────────────────────────────────────────┐
│                      第三方应用                               │
│  (你的其他系统，如 CRM、ERP、内部工具等)                        │
└────────────┬────────────────────────────────────────────────┘
             │
             │ OAuth2/OIDC 授权码流程
             │ (Authorization Code Flow)
             ▼
┌─────────────────────────────────────────────────────────────┐
│                      Ory Hydra                               │
│              (OAuth2/OIDC 授权服务器)                          │
│  • 管理 OAuth2 客户端                                          │
│  • 颁发 Access Token / Refresh Token / ID Token              │
│  • 处理授权请求 (consent/login)                                │
└────────────┬────────────────────────────────────────────────┘
             │
             │ 登录/同意请求委托
             ▼
┌─────────────────────────────────────────────────────────────┐
│                   One-Auth (Kratos)                          │
│                  (身份认证系统)                                │
│  • 用户登录 (密码/验证码/社交登录)                               │
│  • 用户注册                                                    │
│  • 账号恢复                                                    │
│  • 用户信息管理                                                │
└────────────┬────────────────────────────────────────────────┘
             │
             │ 存储用户数据
             ▼
┌─────────────────────────────────────────────────────────────┐
│                      PostgreSQL                              │
│  • Kratos 身份数据 (identities, sessions)                      │
│  • Hydra OAuth2 数据 (clients, tokens, consent)               │
└─────────────────────────────────────────────────────────────┘
```

## 🚀 集成步骤

### 1. 添加 Hydra 到 Docker Compose

编辑 `docker-compose.yml`，添加 Hydra 服务：

```yaml
version: '3.8'

services:
  # ... 现有的 postgres、kratos 服务 ...

  # Hydra 数据库迁移
  hydra-migrate:
    image: oryd/hydra:v25.4.0
    environment:
      DSN: postgres://postgres:postgres@postgres:5432/hydra?sslmode=disable
    command: migrate sql -e --yes
    networks:
      - kratos-network
    depends_on:
      - postgres
    restart: on-failure

  # Hydra 服务
  hydra:
    image: oryd/hydra:v25.4.0
    container_name: hydra
    ports:
      - "4444:4444"  # Public API
      - "4445:4445"  # Admin API
    environment:
      DSN: postgres://postgres:postgres@postgres:5432/hydra?sslmode=disable
      URLS_SELF_ISSUER: http://localhost:4444
      URLS_CONSENT: http://localhost:8081/consent
      URLS_LOGIN: http://localhost:8081/login
      URLS_LOGOUT: http://localhost:8081/logout
      SECRETS_SYSTEM: youReallyNeedToChangeThis
      OIDC_SUBJECT_IDENTIFIERS_SUPPORTED_TYPES: public,pairwise
      OIDC_SUBJECT_IDENTIFIERS_PAIRWISE_SALT: youReallyNeedToChangeThis
      SERVE_COOKIES_SAME_SITE_MODE: Lax
      LOG_LEVEL: debug
    volumes:
      - ./hydra:/etc/config/hydra
    command: serve all --dev
    networks:
      - kratos-network
    depends_on:
      - hydra-migrate
    restart: unless-stopped

networks:
  kratos-network:
    driver: bridge
```

### 2. 配置 Hydra

创建 `hydra/hydra.yml`：

```yaml
version: v2.2.0

dsn: postgres://postgres:postgres@postgres:5432/hydra?sslmode=disable

serve:
  public:
    port: 4444
    cors:
      enabled: true
      allowed_origins:
        - http://localhost:8081
        - http://localhost:3000
      allowed_methods:
        - POST
        - GET
        - PUT
        - PATCH
        - DELETE
      allowed_headers:
        - Authorization
        - Content-Type
      allow_credentials: true
  admin:
    port: 4445

urls:
  self:
    issuer: http://localhost:4444
  consent: http://localhost:8081/consent
  login: http://localhost:8081/login
  logout: http://localhost:8081/logout
  error: http://localhost:8081/error

secrets:
  system:
    - youReallyNeedToChangeThis

oidc:
  subject_identifiers:
    supported_types:
      - public
      - pairwise
    pairwise:
      salt: youReallyNeedToChangeThis

oauth2:
  expose_internal_errors: true
  
log:
  level: debug
  format: json
```

### 3. 实现登录和同意流程

在 One-Auth 前端添加 Hydra 登录和同意页面：

#### 3.1 创建登录挑战处理器

```typescript
// src/pages/HydraLogin/index.tsx
import { useEffect, useState } from 'react';
import { useSearchParams, useNavigate } from 'react-router-dom';
import { LoginForm } from '../../components/LoginForm';

export default function HydraLoginPage() {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();
  const loginChallenge = searchParams.get('login_challenge');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!loginChallenge) {
      navigate('/login');
      return;
    }

    // 检查用户是否已经登录 Kratos
    checkExistingSession();
  }, [loginChallenge]);

  const checkExistingSession = async () => {
    try {
      const response = await fetch('/sessions/whoami', {
        credentials: 'include',
      });

      if (response.ok) {
        const session = await response.json();
        // 用户已登录，直接接受登录挑战
        await acceptLoginChallenge(session.identity);
      } else {
        // 用户未登录，显示登录表单
        setLoading(false);
      }
    } catch (error) {
      setLoading(false);
    }
  };

  const acceptLoginChallenge = async (identity: any) => {
    try {
      // 调用 Hydra Admin API 接受登录
      const response = await fetch(`/api/hydra/login/accept?challenge=${loginChallenge}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          subject: identity.id,
          remember: true,
          remember_for: 3600,
        }),
      });

      const data = await response.json();
      // 重定向回 Hydra
      window.location.href = data.redirect_to;
    } catch (error) {
      console.error('Accept login failed:', error);
    }
  };

  const handleLoginSuccess = async (identity: any) => {
    // 登录成功后接受挑战
    await acceptLoginChallenge(identity);
  };

  if (loading) {
    return <div>Loading...</div>;
  }

  return (
    <div>
      <h2>授权登录</h2>
      <LoginForm onSuccess={handleLoginSuccess} />
    </div>
  );
}
```

#### 3.2 创建同意流程处理器

```typescript
// src/pages/HydraConsent/index.tsx
import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Button, Card, Checkbox } from 'antd';

export default function HydraConsentPage() {
  const [searchParams] = useSearchParams();
  const consentChallenge = searchParams.get('consent_challenge');
  const [consentInfo, setConsentInfo] = useState<any>(null);
  const [selectedScopes, setSelectedScopes] = useState<string[]>([]);

  useEffect(() => {
    if (consentChallenge) {
      fetchConsentInfo();
    }
  }, [consentChallenge]);

  const fetchConsentInfo = async () => {
    const response = await fetch(`/api/hydra/consent?challenge=${consentChallenge}`);
    const data = await response.json();
    setConsentInfo(data);
    setSelectedScopes(data.requested_scope || []);
  };

  const handleAccept = async () => {
    const response = await fetch(`/api/hydra/consent/accept?challenge=${consentChallenge}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        grant_scope: selectedScopes,
        grant_access_token_audience: consentInfo.requested_access_token_audience,
        remember: true,
        remember_for: 3600,
        session: {
          id_token: {
            email: consentInfo.subject.traits?.email,
            username: consentInfo.subject.traits?.username,
          },
        },
      }),
    });

    const data = await response.json();
    window.location.href = data.redirect_to;
  };

  const handleReject = async () => {
    const response = await fetch(`/api/hydra/consent/reject?challenge=${consentChallenge}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        error: 'access_denied',
        error_description: 'User denied access',
      }),
    });

    const data = await response.json();
    window.location.href = data.redirect_to;
  };

  if (!consentInfo) {
    return <div>Loading...</div>;
  }

  return (
    <div className="max-w-2xl mx-auto p-6">
      <Card title={`${consentInfo.client.client_name} 请求访问你的账号`}>
        <p className="mb-4">该应用请求以下权限：</p>
        <Checkbox.Group
          value={selectedScopes}
          onChange={setSelectedScopes}
          className="flex flex-col space-y-2"
        >
          {consentInfo.requested_scope?.map((scope: string) => (
            <Checkbox key={scope} value={scope}>
              {scope}
            </Checkbox>
          ))}
        </Checkbox.Group>

        <div className="mt-6 space-x-2">
          <Button type="primary" onClick={handleAccept}>
            授权
          </Button>
          <Button onClick={handleReject}>
            拒绝
          </Button>
        </div>
      </Card>
    </div>
  );
}
```

### 4. 后端 API 代理

在 One-Auth Go 后端添加 Hydra API 代理：

```go
// internal/hydra/client.go
package hydra

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	AdminURL string
}

func NewClient(adminURL string) *Client {
	return &Client{AdminURL: adminURL}
}

// GetLoginRequest 获取登录请求信息
func (c *Client) GetLoginRequest(challenge string) (map[string]interface{}, error) {
	resp, err := http.Get(fmt.Sprintf("%s/oauth2/auth/requests/login?login_challenge=%s", c.AdminURL, challenge))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// AcceptLoginRequest 接受登录请求
func (c *Client) AcceptLoginRequest(challenge string, body map[string]interface{}) (map[string]interface{}, error) {
	data, _ := json.Marshal(body)
	resp, err := http.NewRequest("PUT",
		fmt.Sprintf("%s/oauth2/auth/requests/login/accept?login_challenge=%s", c.AdminURL, challenge),
		bytes.NewBuffer(data),
	)
	if err != nil {
		return nil, err
	}
	resp.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	response, err := client.Do(resp)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

// 类似地实现 GetConsentRequest, AcceptConsentRequest, RejectConsentRequest
```

### 5. 注册 OAuth2 客户端

使用 Hydra CLI 或 Admin API 注册第三方应用：

```bash
# 创建 OAuth2 客户端
docker-compose exec hydra \
  hydra create client \
    --endpoint http://localhost:4445 \
    --name "我的应用" \
    --grant-types authorization_code,refresh_token \
    --response-types code,id_token \
    --scope openid,profile,email \
    --redirect-uris http://myapp.com/callback \
    --token-endpoint-auth-method client_secret_post
```

响应示例：
```json
{
  "client_id": "my-client-id",
  "client_secret": "my-client-secret",
  "redirect_uris": ["http://myapp.com/callback"],
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code", "id_token"],
  "scope": "openid profile email"
}
```

### 6. 第三方应用集成示例

```javascript
// 第三方应用使用标准 OAuth2 流程
const authUrl = new URL('http://localhost:4444/oauth2/auth');
authUrl.searchParams.set('client_id', 'my-client-id');
authUrl.searchParams.set('response_type', 'code');
authUrl.searchParams.set('scope', 'openid profile email');
authUrl.searchParams.set('redirect_uri', 'http://myapp.com/callback');
authUrl.searchParams.set('state', 'random-state');

// 重定向到授权页面
window.location.href = authUrl.toString();

// 回调处理
const code = new URLSearchParams(window.location.search).get('code');

// 用授权码换取 Token
const tokenResponse = await fetch('http://localhost:4444/oauth2/token', {
  method: 'POST',
  headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
  body: new URLSearchParams({
    grant_type: 'authorization_code',
    code: code,
    redirect_uri: 'http://myapp.com/callback',
    client_id: 'my-client-id',
    client_secret: 'my-client-secret',
  }),
});

const tokens = await tokenResponse.json();
// {
//   "access_token": "...",
//   "refresh_token": "...",
//   "id_token": "...",
//   "token_type": "bearer",
//   "expires_in": 3600
// }
```

## 🔐 安全最佳实践

1. **生产环境必须更改默认密钥**
   ```yaml
   SECRETS_SYSTEM: $(openssl rand -hex 32)
   OIDC_SUBJECT_IDENTIFIERS_PAIRWISE_SALT: $(openssl rand -hex 32)
   ```

2. **使用 HTTPS**
   - 生产环境必须使用 HTTPS
   - 配置 TLS 证书

3. **限制 CORS**
   ```yaml
   serve:
     public:
       cors:
         allowed_origins:
           - https://yourdomain.com
   ```

4. **客户端密钥管理**
   - 使用环境变量存储 client_secret
   - 定期轮换密钥
   - 对于公开客户端使用 PKCE

## 📊 对比：直接使用 Kratos vs Kratos + Hydra

| 场景 | 只使用 Kratos | Kratos + Hydra |
|------|--------------|----------------|
| 单一 Web 应用 | ✅ 推荐 | ❌ 过度设计 |
| 微服务内部认证 | ✅ 推荐 | ⚠️ 可选 |
| 多个第三方应用接入 | ❌ 不支持 | ✅ 推荐 |
| 需要标准 OAuth2 | ❌ 不支持 | ✅ 完整支持 |
| 移动 App + Web + API | ⚠️ 可行但复杂 | ✅ 推荐 |
| 需要 JWT Token | ❌ 只有 Session Cookie | ✅ 支持 |

## 📚 参考资源

- [Ory Hydra 官方文档](https://www.ory.sh/hydra/docs/)
- [Ory Kratos + Hydra 集成示例](https://github.com/ory/kratos-selfservice-ui-node)
- [OAuth 2.0 授权码流程](https://www.rfc-editor.org/rfc/rfc6749#section-4.1)
- [OpenID Connect 规范](https://openid.net/specs/openid-connect-core-1_0.html)

## 🎯 下一步

如果你决定集成 Hydra：

1. ✅ 按照本文档添加 Hydra 到 Docker Compose
2. ✅ 实现登录和同意流程页面
3. ✅ 添加后端 Hydra API 代理
4. ✅ 测试完整的 OAuth2 授权流程
5. ✅ 注册第一个 OAuth2 客户端
6. ✅ 集成到你的第三方应用

如有疑问，请参考 Ory 官方示例项目或联系技术支持。
