# OneAuth 自定义 UI 快速参考

**适用对象**: 业务系统前端开发者（如 Synnovator）
**版本**: v1.0.0
**更新日期**: 2026-01-07

---

## 🚀 快速开始

OneAuth 支持通过 URL 参数自定义登录和注册页面的显示内容。只需在跳转 URL 中添加参数即可。

---

## 📋 常用场景速查

### 场景 1: 仅手机号登录（最简化）

```javascript
const params = new URLSearchParams({
  login_methods: 'phone',
  enable_social: 'false',
  return_to: window.location.href,
});
window.location.href = `http://localhost:8081/login?${params}`;
```

**效果**:
- ✅ 只显示手机验证码登录
- ❌ 隐藏密码登录
- ❌ 隐藏邮箱验证码登录
- ❌ 隐藏社交登录

---

### 场景 2: 仅邮箱注册（无确认密码）

```javascript
const params = new URLSearchParams({
  verify_method: 'email',
  confirm_password: 'false',
  require_username: 'false',
  require_name: 'false',
  return_to: window.location.href,
});
window.location.href = `http://localhost:8081/register?${params}`;
```

**效果**:
- ✅ 只需邮箱和密码
- ✅ 密码只需输入一次
- ❌ 不显示用户名字段
- ❌ 不显示姓名字段

---

### 场景 3: 密码登录 + 微信登录

```javascript
const params = new URLSearchParams({
  login_methods: 'password',
  enable_social: 'true',
  return_to: window.location.href,
});
window.location.href = `http://localhost:8081/login?${params}`;
```

**效果**:
- ✅ 显示密码登录
- ✅ 显示社交登录（微信等）
- ❌ 隐藏手机验证码登录
- ❌ 隐藏邮箱验证码登录

---

### 场景 4: 企业注册（完整字段）

```javascript
const params = new URLSearchParams({
  require_username: 'true',
  verify_method: 'both',        // 邮箱和手机都支持
  confirm_password: 'true',
  require_name: 'true',
  return_to: window.location.href,
});
window.location.href = `http://localhost:8081/register?${params}`;
```

**效果**:
- ✅ 显示用户名字段
- ✅ 用户可选择邮箱或手机验证
- ✅ 需要确认密码
- ✅ 显示姓名字段（姓、名）

---

## 📝 完整参数列表

### 登录页参数

| 参数 | 类型 | 默认值 | 说明 | 示例 |
|------|------|--------|------|------|
| `login_methods` | string | `password,phone,email` | 启用的登录方式 | `phone` 或 `password,email` |
| `enable_social` | boolean | `true` | 是否显示社交登录 | `true` 或 `false` |
| `default_method` | string | `password` | 默认选中的方式 | `password` \| `phone` \| `email` |
| `return_to` | string | - | 登录成功后跳转 | `http://localhost:3000/` |
| `mode` | string | `normal` | 显示模式 | `popup` \| `normal` |

### 注册页参数

| 参数 | 类型 | 默认值 | 说明 | 示例 |
|------|------|--------|------|------|
| `require_username` | boolean | `false` | 是否显示用户名 | `true` 或 `false` |
| `verify_method` | enum | `email` | 验证方式 | `email` \| `phone` \| `both` |
| `confirm_password` | boolean | `true` | 是否需要确认密码 | `true` 或 `false` |
| `require_name` | boolean | `false` | 是否显示姓名 | `true` 或 `false` |
| `return_to` | string | - | 注册成功后跳转 | `http://localhost:3000/welcome` |
| `mode` | string | `normal` | 显示模式 | `popup` \| `normal` |

---

## 🛡️ 重要约束

### 登录页

⚠️ **至少启用一种登录方式**

```javascript
// ❌ 错误：没有登录方式
login_methods: ''

// ✅ 正确：至少一种
login_methods: 'phone'
login_methods: 'password,email'
```

### 注册页

⚠️ **至少启用一种验证方式**

```javascript
// ❌ 错误：无效的验证方式
verify_method: ''

// ✅ 正确
verify_method: 'email'
verify_method: 'phone'
verify_method: 'both'
```

---

## 💡 实用技巧

### 技巧 1: 封装跳转函数

**推荐做法**: 在 Synnovator 项目中创建统一的跳转函数

```javascript
// src/utils/auth-redirect.js
const ONEAUTH_BASE_URL = process.env.REACT_APP_ONEAUTH_URL || 'http://localhost:8081';

export function redirectToLogin(options = {}) {
  const params = new URLSearchParams({
    login_methods: options.methods || 'phone',
    enable_social: options.social !== undefined ? options.social : 'false',
    return_to: options.returnTo || window.location.href,
  });
  window.location.href = `${ONEAUTH_BASE_URL}/login?${params}`;
}

export function redirectToRegister(options = {}) {
  const params = new URLSearchParams({
    verify_method: options.verifyMethod || 'email',
    confirm_password: options.confirmPassword !== undefined ? options.confirmPassword : 'false',
    require_username: options.requireUsername !== undefined ? options.requireUsername : 'false',
    require_name: options.requireName !== undefined ? options.requireName : 'false',
    return_to: options.returnTo || window.location.href,
  });
  window.location.href = `${ONEAUTH_BASE_URL}/register?${params}`;
}
```

**使用示例**:

```javascript
import { redirectToLogin, redirectToRegister } from '@/utils/auth-redirect';

// 跳转到登录页
redirectToLogin({ methods: 'phone', social: false });

// 跳转到注册页
redirectToRegister({ verifyMethod: 'email', confirmPassword: false });
```

### 技巧 2: 环境变量配置

```env
# .env.development
REACT_APP_ONEAUTH_URL=http://localhost:8081

# .env.production
REACT_APP_ONEAUTH_URL=https://auth.yourdomain.com
```

### 技巧 3: 保持 URL 参数

如果你的业务系统 URL 中也有参数，可以合并参数：

```javascript
export function redirectToLogin() {
  const currentParams = new URLSearchParams(window.location.search);
  const returnUrl = `${window.location.origin}${window.location.pathname}?${currentParams}`;

  const authParams = new URLSearchParams({
    login_methods: 'phone',
    enable_social: 'false',
    return_to: returnUrl,
  });

  window.location.href = `http://localhost:8081/login?${authParams}`;
}
```

---

## 🔗 完整 URL 示例

### 登录页

```bash
# 最小化（仅密码）
http://localhost:8081/login?login_methods=password&enable_social=false

# 手机验证码 + 微信登录
http://localhost:8081/login?login_methods=phone&enable_social=true&return_to=http://localhost:3000/

# 密码和邮箱验证码，默认选中邮箱
http://localhost:8081/login?login_methods=password,email&default_method=email&enable_social=false

# 弹窗模式 + 手机登录
http://localhost:8081/login?mode=popup&login_methods=phone&enable_social=false
```

### 注册页

```bash
# 最小化（仅邮箱+密码，无确认）
http://localhost:8081/register?verify_method=email&confirm_password=false

# 手机号注册（无确认密码）
http://localhost:8081/register?verify_method=phone&confirm_password=false

# 完整注册（用户名+邮箱/手机+确认密码+姓名）
http://localhost:8081/register?require_username=true&verify_method=both&confirm_password=true&require_name=true

# 弹窗模式 + 简化注册
http://localhost:8081/register?mode=popup&verify_method=email&confirm_password=false
```

---

## 🔄 OAuth2 完整流程示例

### Synnovator Web 应用集成

```javascript
// Step 1: 用户点击登录
export function initiateLogin() {
  const params = new URLSearchParams({
    login_methods: 'phone',           // 仅手机验证码
    enable_social: 'false',           // 不显示社交登录
    login_challenge: getHydraChallenge(), // 从 OAuth2 流程获取
    return_to: window.location.href,
  });

  window.location.href = `http://localhost:8081/login?${params}`;
}

// Step 2: OneAuth 完成登录，跳转回 callback
// callback URL: http://localhost:3000/callback?code=xxx&state=yyy

// Step 3: 业务后端用 code 换取 Token
export async function handleOAuth2Callback(code) {
  const response = await fetch('/api/auth/callback', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ code }),
  });

  const data = await response.json();
  // { access_token, refresh_token, user, ... }

  // 保存 Token
  localStorage.setItem('access_token', data.access_token);
  localStorage.setItem('refresh_token', data.refresh_token);

  // 跳转到业务页面
  window.location.href = '/dashboard';
}
```

---

## ❓ 常见问题

### Q1: 如何只显示微信登录（无其他登录方式）？

**A**: 目前不支持。至少需要启用一种基础登录方式（密码/手机/邮箱）。建议组合使用：

```javascript
// 最接近的方案：密码登录 + 微信登录
login_methods: 'password'
enable_social: 'true'
```

### Q2: 如何同时支持邮箱和手机注册？

**A**: 使用 `verify_method=both`

```javascript
verify_method: 'both'  // 用户可选择邮箱或手机
```

### Q3: 如何预填充邮箱或手机号？

**A**: 使用 `email` 或 `phone` 参数

```javascript
// 登录页预填充
http://localhost:8081/login?email=user@example.com

// 注册页预填充
http://localhost:8081/register?email=user@example.com&verify_method=email
```

### Q4: 参数大小写敏感吗？

**A**: 是的。参数名和值都区分大小写。

```javascript
// ✅ 正确
login_methods: 'password'
enable_social: 'true'

// ❌ 错误
Login_Methods: 'PASSWORD'
Enable_Social: 'TRUE'
```

### Q5: 如何获取当前 OneAuth 版本？

**A**: 访问健康检查端点

```bash
curl http://localhost:8080/health
# 响应: OK

# 查看版本信息
curl http://localhost:8080/health
```

---

## 📚 相关文档

- [完整设计文档](./CUSTOMIZABLE_LOGIN_REGISTER_DESIGN.md) - 技术实现细节
- [API 文档](./API_DOCUMENTATION.md) - 所有 API 端点说明
- [前端重定向指南](./FRONTEND_REDIRECT_GUIDE.md) - `return_to` 参数详解
- [客户端集成指南](./CLIENT_INTEGRATION_GUIDE.md) - OAuth2 完整流程

---

## 🆘 获取帮助

- **技术支持**: OneAuth Team @ H2OS Labs
- **GitHub Issues**: https://github.com/h2os/one-auth/issues
- **内部沟通**: 联系 OneAuth 开发团队

---

**文档版本**: v1.0.0
**最后更新**: 2026-01-07
**维护团队**: OneAuth Team @ H2OS Labs
