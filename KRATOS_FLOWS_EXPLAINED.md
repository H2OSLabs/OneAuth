# Kratos 登录注册流程详解

## 概述

Ory Kratos v1.3 支持多种身份验证方法,每种方法有其特定的设计目的和使用场景。

## 支持的认证方法

### 1. Password 方法 (密码认证)
**用途**: 传统的用户名/邮箱/手机号 + 密码登录

**注册流程**:
```
1. 初始化注册 flow: GET /self-service/registration/browser
2. 提交注册数据: POST /self-service/registration?flow={id}
   {
     "method": "password",
     "password": "your-password",
     "traits": {
       "username": "john",
       "email": "john@example.com"
     }
   }
3. Kratos 创建 identity 和 password credentials
4. 可选: 显示验证UI(需配置 show_verification_ui hook)
```

**登录流程**:
```
1. 初始化登录 flow: GET /self-service/login/browser
2. 提交登录数据: POST /self-service/login?flow={id}
   {
     "method": "password",
     "identifier": "john" | "john@example.com" | "+8613800138000",
     "password": "your-password"
   }
3. Kratos 验证密码并创建 session
```

**特点**:
- ✅ 用户可以立即用密码登录
- ✅ 支持多种identifier (username/email/phone)
- ✅ 密码存储在 identity credentials 中
- ⚠️ 需要用户记住密码

---

### 2. Code 方法 (验证码认证/无密码登录)

**设计目的**: **无密码(passwordless)**身份验证

**注册流程**:
```
1. 初始化注册 flow: GET /self-service/registration/browser
2. 请求发送验证码: POST /self-service/registration?flow={id}
   {
     "method": "code",
     "traits": {
       "email": "john@example.com"
     }
   }
3. Kratos 返回 400 + state: "sent_email" (正常行为)
4. Kratos 发送验证码到邮箱
5. 提交验证码: POST /self-service/registration?flow={id}
   {
     "method": "code",
     "identifier": "john@example.com",
     "code": "123456",
     "traits": {
       "email": "john@example.com"
     }
   }
6. Kratos 验证成功后创建 identity + session (自动登录)
```

**登录流程** (⚠️ 重要限制):
```
Kratos code 方法的登录设计:
- code 方法**不会默认显示在 login UI 中**
- code login 主要用于**已经使用 code 注册的用户**
- 每次登录都需要重新发送验证码

理论流程:
1. 初始化登录 flow: GET /self-service/login/browser
   (UI中可能没有 code 方法的节点!)
2. 如果要用 code 登录,前端主动发送: POST /self-service/login?flow={id}
   {
     "method": "code",
     "identifier": "john@example.com"
   }
3. Kratos 返回 400 + state: "sent_email"
4. Kratos 发送验证码到邮箱
5. 提交验证码: POST /self-service/login?flow={id}
   {
     "method": "code",
     "identifier": "john@example.com",
     "code": "123456"
   }
6. Kratos 创建 session
```

**关键限制**:
- ❌ **code 方法注册不支持同时设置密码**
- ❌ code 方法注册的用户**不能用密码登录**(除非后续添加密码)
- ❌ code login UI节点默认不显示
- ⚠️ 主要设计用于**纯无密码**的应用场景

---

### 3. OIDC 方法 (社交登录)
**用途**: 通过第三方OAuth2/OIDC提供商登录(Google, GitHub等)

**流程**:
```
1. 初始化登录/注册 flow
2. 点击社交登录按钮: POST /self-service/{login|registration}?flow={id}
   {
     "provider": "google" | "github"
   }
3. Kratos 重定向到第三方授权页面
4. 用户授权后,第三方重定向回 Kratos
5. Kratos 创建/更新 identity + session
```

---

## 常见使用场景

### 场景1: 传统密码登录
**配置**: 只启用 password 方法
```yaml
selfservice:
  methods:
    password:
      enabled: true
```
**用户体验**: 注册填写用户名+密码,之后用用户名+密码登录

---

### 场景2: 纯无密码登录
**配置**: 只启用 code 方法
```yaml
selfservice:
  methods:
    code:
      enabled: true
```
**用户体验**: 每次登录都发送验证码,无需记密码

---

### 场景3: 密码 + 验证码混合 ⚠️ (你的需求)
**期望**:
- 注册时用验证码注册并设置用户名和密码
- 登录时可以选择:
  - 用户名+密码登录
  - 邮箱/手机验证码登录

**Kratos 限制**:
❌ **code 方法不支持在注册时设置密码**
❌ **code 方法注册的用户没有 password credentials**

**解决方案**:
1. **方案A**: 注册时使用 password 方法
   - 用户填写: username + password + email/phone
   - 后端发送验证码验证邮箱/手机
   - 注册时使用 password 方法创建账户
   - 登录时:
     - 可以用 password 方法登录
     - 如需验证码登录,使用 recovery flow 或自定义验证码登录

2. **方案B**: 注册时使用 code 方法 + 后续添加密码
   - 用户填写: username + email/phone + password
   - 使用 code 方法注册(验证码验证)
   - **注册成功后,通过 Admin API 添加 password credentials**
   - 登录时两种方式都可用

---

## 当前项目的问题

### 问题描述
- 使用 code 方法注册
- 期望注册时设置密码
- 期望之后能用密码登录
- **实际结果**: 用户注册后无法用密码登录

### 根本原因
Kratos code 方法**设计目标是无密码**,不支持在注册时创建 password credentials

### 400 错误原因
Login flow 中没有 code 方法的 UI 节点,因为:
1. Code 方法默认不显示在 login UI 中
2. Code 方法主要用于无密码场景
3. 如果要用 code 登录,需要前端主动触发

### 错误消息解读
```json
{
  "ui": {
    "messages": [
      {
        "id": 4010002,
        "text": "Could not find a strategy to log you in with. Did you fill out the form correctly?",
        "type": "error"
      }
    ]
  },
  "state": "choose_method"
}
```
这表示 Kratos 无法找到匹配的认证策略,因为 login flow 没有启用 code 方法节点

---

## 推荐解决方案

### 方案1: 使用 Password 方法注册 (推荐)
```typescript
// 1. 前端发送验证码(使用自定义API或Kratos verification flow)
await sendVerificationCode(email); // 自定义实现

// 2. 用户输入验证码,前端验证
await verifyCode(email, code);

// 3. 验证通过后,使用 password 方法注册
await kratosApi.post(`/self-service/registration?flow=${flowId}`, {
  method: 'password',
  password: password,
  traits: {
    username: username,
    email: email
  }
});
```

**优点**:
- ✅ 符合 Kratos 设计
- ✅ 用户可以立即用密码登录
- ✅ 可以同时支持密码登录和验证码登录(通过recovery flow)

**缺点**:
- 需要自行实现验证码发送和验证逻辑

---

### 方案2: Code注册 + Admin API添加密码 (当前方案)
```typescript
// 1. 使用 code 方法注册
const response = await submitRegistrationCode(flowId, email, code, traits);
const identityId = response.identity.id;

// 2. 注册成功后,调用后端API添加密码
await oneAuthApi.post('/api/kratos/set-password', {
  identityId: identityId,
  password: password
});
```

**优点**:
- ✅ 使用 Kratos 原生验证码
- ✅ 最终用户同时拥有两种凭据

**缺点**:
- 需要实现 Admin API endpoint
- 两步操作,有失败风险

---

### 方案3: 完全无密码
使用 code 方法注册和登录,不设置密码

**优点**:
- ✅ 完全符合 Kratos code 方法设计
- ✅ 用户无需记密码

**缺点**:
- 每次登录都需要验证码
- 不符合您的需求(需要密码登录)

---

## 总结

**Kratos 的设计哲学**:
- Password 方法 = 有密码的传统登录
- Code 方法 = 无密码的现代登录
- 这两种方法是**互斥的设计模式**,不是设计成混用的

**您的需求**:
- 用验证码验证注册(安全性)
- 同时支持密码登录(便利性)
- 同时支持验证码登录(灵活性)

**最佳实践**: 使用方案1 (Password 注册 + 自定义验证码验证)

这是最符合 Kratos 设计的方案,也是最稳定的方案。
