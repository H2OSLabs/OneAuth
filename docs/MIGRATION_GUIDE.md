# OneAuth 代理架构迁移指南

**版本**: v1.x → v2.0 (代理架构)
**更新日期**: 2026-01-08

---

## 📋 迁移概述

### 架构变更

**v1.x (旧架构)**:
```
客户端 → Nginx → Hydra/Kratos (直接访问)
```

**v2.0 (新架构)**:
```
客户端 → OneAuth Backend → Hydra/Kratos (代理)
```

### 主要变更

| 项目 | 旧架构 (v1.x) | 新架构 (v2.0) |
|------|--------------|--------------|
| **OAuth2 端点** | `https://auth.example.com/oauth2/*` | `https://auth.example.com/api/oauth2/*` |
| **Kratos 端点** | `https://auth.example.com/self-service/*` | `https://auth.example.com/api/kratos/self-service/*` |
| **OIDC Discovery** | `https://auth.example.com/.well-known/*` | `https://auth.example.com/.well-known/*` (✅ 不变) |
| **Hydra 暴露** | ✅ 需要暴露到公网 | ❌ 完全内部化 |
| **Kratos 暴露** | ✅ 需要暴露到公网 | ❌ 完全内部化 |
| **配置复杂度** | 高（多个端点） | 低（统一入口） |

---

## 🎯 谁需要迁移？

### ✅ 需要迁移

1. **Web 前端应用** (SPA)
   - 使用了硬编码的 Hydra/Kratos URL
   - 未使用 OIDC Discovery

2. **移动应用**
   - 配置了具体的授权端点 URL

3. **CLI 工具**
   - 直接访问 Hydra OAuth2 端点

4. **后端服务**
   - Token 验证使用了硬编码的 JWKS URI

5. **Nginx 配置**
   - 需要更新反向代理规则

### ❌ 无需迁移

1. **使用 OIDC Discovery 的客户端**
   - 只要 issuer URL 不变，无需任何修改
   - SDK 会自动从新端点获取配置

2. **使用相对路径的前端应用**
   - 通过 Nginx 代理访问的应用

---

## 📝 迁移步骤

### 步骤 1: 评估现有客户端

列出所有接入 OneAuth 的客户端，确定配置方式：

```bash
# 检查客户端配置
grep -r "oauth2/auth" ./config
grep -r "self-service" ./config
```

### 步骤 2: 备份配置

```bash
# 备份客户端配置
cp config.yaml config.yaml.backup

# 备份 Nginx 配置
cp /etc/nginx/sites-available/oneauth /etc/nginx/sites-available/oneauth.backup
```

### 步骤 3: 更新客户端配置

#### Web 前端 (TypeScript/JavaScript)

**旧配置**:
```typescript
// ❌ v1.x - 硬编码端点
const config = {
  authorization_endpoint: 'https://auth.example.com/oauth2/auth',
  token_endpoint: 'https://auth.example.com/oauth2/token',
  userinfo_endpoint: 'https://auth.example.com/oauth2/userinfo',
};
```

**新配置 (方式 1 - OIDC Discovery，推荐)**:
```typescript
// ✅ v2.0 - 使用 Discovery
import { UserManager } from 'oidc-client-ts';

const userManager = new UserManager({
  authority: 'https://auth.example.com',  // 只需 issuer!
  client_id: 'your-app',
  redirect_uri: 'https://yourapp.com/callback',
  // ... 其他配置
});
```

**新配置 (方式 2 - 手动配置)**:
```typescript
// ✅ v2.0 - 更新端点路径
const config = {
  authorization_endpoint: 'https://auth.example.com/api/oauth2/auth',  // +/api
  token_endpoint: 'https://auth.example.com/api/oauth2/token',          // +/api
  userinfo_endpoint: 'https://auth.example.com/api/oauth2/userinfo',    // +/api
};
```

#### Kratos 前端 SDK

**旧配置**:
```typescript
// ❌ v1.x
import { Configuration, FrontendApi } from '@ory/kratos-client';

const configuration = new Configuration({
  basePath: '',  // Nginx 代理到 /self-service/*
});
```

**新配置**:
```typescript
// ✅ v2.0
import { Configuration, FrontendApi } from '@ory/kratos-client';

const configuration = new Configuration({
  basePath: '/api/kratos',  // 通过 OneAuth 代理
});
```

#### CLI 工具 (Go)

**旧配置**:
```go
// ❌ v1.x
config := oauth2.Config{
    ClientID:     "my-cli",
    RedirectURL:  "http://localhost:8888/callback",
    Endpoint: oauth2.Endpoint{
        AuthURL:  "https://auth.example.com/oauth2/auth",
        TokenURL: "https://auth.example.com/oauth2/token",
    },
    Scopes: []string{"openid", "profile", "offline_access"},
}
```

**新配置**:
```go
// ✅ v2.0 - 使用 OIDC Discovery
import "github.com/coreos/go-oidc/v3/oidc"

ctx := context.Background()
provider, _ := oidc.NewProvider(ctx, "https://auth.example.com")

config := oauth2.Config{
    ClientID:    "my-cli",
    RedirectURL: "http://localhost:8888/callback",
    Endpoint:    provider.Endpoint(),  // 自动获取
    Scopes:      []string{oidc.ScopeOpenID, "profile", "offline_access"},
}
```

#### 移动应用 (iOS)

**旧配置**:
```swift
// ❌ v1.x
let configuration = OIDServiceConfiguration(
    authorizationEndpoint: URL(string: "https://auth.example.com/oauth2/auth")!,
    tokenEndpoint: URL(string: "https://auth.example.com/oauth2/token")!
)
```

**新配置**:
```swift
// ✅ v2.0 - 使用 Discovery
let issuerURL = URL(string: "https://auth.example.com")!

OIDAuthorizationService.discoverConfiguration(forIssuer: issuerURL) { configuration, error in
    guard let config = configuration else { return }
    // 使用自动发现的配置
}
```

#### 后端服务 Token 验证

**旧配置**:
```go
// ❌ v1.x
verifier := provider.Verifier(&oidc.Config{
    ClientID: "backend-service",
    SkipClientIDCheck: false,
})

// 手动配置 JWKS
keySet := oidc.NewRemoteKeySet(ctx, "https://auth.example.com/.well-known/jwks.json")
```

**新配置**:
```go
// ✅ v2.0 - 自动 Discovery
provider, _ := oidc.NewProvider(ctx, "https://auth.example.com")

verifier := provider.Verifier(&oidc.Config{
    ClientID: "backend-service",
})

// JWKS 自动从 Discovery 获取
```

### 步骤 4: 更新 Nginx 配置

#### 旧 Nginx 配置

```nginx
# ❌ v1.x - 直接代理到 Hydra/Kratos
server {
    listen 443 ssl;
    server_name auth.example.com;

    # OneAuth UI
    location / {
        proxy_pass http://oneauth-ui:8081;
    }

    # OneAuth Backend API
    location /api/ {
        proxy_pass http://oneauth-backend:8080;
    }

    # Hydra Public API (直接暴露)
    location /oauth2/ {
        proxy_pass http://hydra:4444;
    }

    # Kratos Public API (直接暴露)
    location /self-service/ {
        proxy_pass http://kratos:4433;
    }

    location /sessions/ {
        proxy_pass http://kratos:4433;
    }
}
```

#### 新 Nginx 配置

```nginx
# ✅ v2.0 - 全部走 OneAuth Backend
server {
    listen 443 ssl;
    server_name auth.example.com;

    # OneAuth UI
    location / {
        proxy_pass http://oneauth-ui:8081;
    }

    # OneAuth Backend API (包含所有代理)
    location /api/ {
        proxy_pass http://oneauth-backend:8080;
    }

    # OIDC Discovery (通过 Backend 代理)
    location /.well-known/ {
        proxy_pass http://oneauth-backend:8080;
    }

    # ❌ 删除 Hydra/Kratos 的直接代理
    # location /oauth2/ { ... }       # 删除
    # location /self-service/ { ... } # 删除
    # location /sessions/ { ... }     # 删除
}
```

### 步骤 5: 更新 OneAuth 后端

#### 拉取最新代码

```bash
cd /path/to/one-auth
git pull origin main
```

#### 重新构建

```bash
# Go 后端
go build -o bin/oneauth cmd/server/main.go

# 前端
cd web
npm install
npm run build
```

#### 重启服务

```bash
# Docker Compose
docker-compose down
docker-compose up -d

# 或直接重启
systemctl restart oneauth
```

### 步骤 6: 验证迁移

#### 测试 OIDC Discovery

```bash
curl https://auth.example.com/.well-known/openid-configuration | jq
```

**预期响应**:
```json
{
  "issuer": "https://auth.example.com",
  "authorization_endpoint": "https://auth.example.com/api/oauth2/auth",
  "token_endpoint": "https://auth.example.com/api/oauth2/token",
  "userinfo_endpoint": "https://auth.example.com/api/oauth2/userinfo",
  "jwks_uri": "https://auth.example.com/.well-known/jwks.json",
  ...
}
```

#### 测试 OAuth2 流程

```bash
# 访问授权端点（应该返回 302 重定向）
curl -I "https://auth.example.com/api/oauth2/auth?client_id=test&redirect_uri=http://localhost/callback&response_type=code&scope=openid&state=test123456789"
```

#### 测试 Kratos 端点

```bash
# 创建登录流程
curl -X GET "https://auth.example.com/api/kratos/self-service/login/browser" \\
  -H "Accept: application/json"
```

#### 测试客户端登录

在客户端应用中执行完整的登录流程：
1. 点击"登录"按钮
2. 跳转到 OneAuth 登录页
3. 输入凭证登录
4. 重定向回客户端
5. 验证 Token

---

## 🔄 回滚方案

如果迁移出现问题，可以快速回滚：

### 1. 恢复 Nginx 配置

```bash
# 恢复旧配置
cp /etc/nginx/sites-available/oneauth.backup /etc/nginx/sites-available/oneauth
nginx -t
systemctl reload nginx
```

### 2. 恢复客户端配置

```bash
# 恢复配置文件
cp config.yaml.backup config.yaml

# 重新部署客户端
npm run build
```

### 3. 回滚 OneAuth 版本

```bash
cd /path/to/one-auth
git checkout v1.x
go build -o bin/oneauth cmd/server/main.go
systemctl restart oneauth
```

---

## ⚠️ 注意事项

### 1. 不兼容的变更

❌ **端点路径变更**:
- 旧: `/oauth2/auth`
- 新: `/api/oauth2/auth`

使用硬编码 URL 的客户端必须更新。

### 2. 兼容的变更

✅ **OIDC Discovery 端点不变**:
- `/.well-known/openid-configuration` 保持不变
- 使用 Discovery 的客户端无需修改

✅ **Token 格式不变**:
- JWT Token 格式和内容完全一致
- 无需更新 Token 验证逻辑

### 3. 灰度发布建议

推荐采用灰度发布策略：

1. **阶段 1**: 测试环境迁移（1天）
   - 更新测试环境配置
   - 运行自动化测试
   - 验证所有功能

2. **阶段 2**: 部分客户端迁移（3天）
   - 选择 1-2 个低风险客户端
   - 监控错误日志
   - 收集用户反馈

3. **阶段 3**: 全量迁移（1周）
   - 逐步迁移所有客户端
   - 保持 v1.x 端点兼容 2 周
   - 最终关闭旧端点

---

## 📊 迁移检查清单

### 准备阶段
- [ ] 列出所有接入客户端
- [ ] 评估每个客户端的配置方式
- [ ] 备份配置文件
- [ ] 准备回滚方案

### OneAuth 后端
- [ ] 更新到 v2.0 代码
- [ ] 测试代理功能
- [ ] 验证 OIDC Discovery
- [ ] 检查日志输出

### Nginx 配置
- [ ] 更新反向代理规则
- [ ] 删除 Hydra/Kratos 直接代理
- [ ] 测试 Nginx 配置
- [ ] 重载 Nginx

### 客户端迁移
- [ ] Web 前端更新配置
- [ ] 移动应用更新配置
- [ ] CLI 工具更新配置
- [ ] 后端服务更新配置

### 验证测试
- [ ] OIDC Discovery 可访问
- [ ] OAuth2 授权流程正常
- [ ] Token 刷新正常
- [ ] 用户信息获取正常
- [ ] Kratos 登录注册正常

### 监控
- [ ] 检查错误日志
- [ ] 监控 API 响应时间
- [ ] 验证 Token 验证成功率
- [ ] 收集用户反馈

---

## 🆘 常见问题

### Q1: 迁移后客户端无法登录

**原因**: 端点 URL 未更新

**解决**:
```typescript
// 检查配置
console.log(config.authorization_endpoint);

// 应该是: https://auth.example.com/api/oauth2/auth
// 而不是: https://auth.example.com/oauth2/auth
```

### Q2: Token 验证失败

**原因**: JWKS URI 错误

**解决**:
使用 OIDC Discovery 自动获取 JWKS URI：
```go
provider, _ := oidc.NewProvider(ctx, "https://auth.example.com")
// JWKS 自动从 Discovery 获取
```

### Q3: CORS 错误

**原因**: OneAuth Backend CORS 配置

**解决**:
检查 OneAuth 配置，确保允许客户端域名：
```yaml
# config.yaml
cors:
  allowed_origins:
    - https://yourapp.com
```

### Q4: Nginx 502 错误

**原因**: OneAuth Backend 未启动或端口错误

**解决**:
```bash
# 检查 Backend 状态
docker ps | grep oneauth-backend
curl http://localhost:8080/health

# 检查 Nginx 日志
tail -f /var/log/nginx/error.log
```

---

## 📚 相关资源

- [客户端接入指南](./CLIENT_INTEGRATION.md)
- [OneAuth 架构文档](../README.md)
- [OIDC 标准规范](https://openid.net/specs/openid-connect-core-1_0.html)

---

**需要帮助？**

如遇到迁移问题，请联系：
- Email: support@oneauth.example.com
- 文档: https://docs.oneauth.example.com

---

**维护者**: OneAuth Team
**最后更新**: 2026-01-08
