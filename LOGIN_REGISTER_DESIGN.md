# 登录和注册设计方案 V4.0

## 概述

支持三种登录方式和灵活的注册流程，完全基于 Kratos 原生能力。

---

## 登录页面设计

### 三种登录方式

```
┌─────────────────────────────────────────────┐
│          欢迎登录 H2OS Cloud                 │
└─────────────────────────────────────────────┘
┌─────────────────────────────────────────────┐
│  [密码登录] [手机验证码] [邮箱验证码]         │
└─────────────────────────────────────────────┘

Tab 1: 密码登录
┌─────────────────────────────────────────────┐
│  用户名 / 邮箱 / 手机号                       │
│  [____________________________________]      │
│                                             │
│  密码                                        │
│  [____________________________________]      │
│                                             │
│  [          登录          ]                 │
└─────────────────────────────────────────────┘

Tab 2: 手机验证码登录
┌─────────────────────────────────────────────┐
│  手机号 (+86 格式)                           │
│  [____________________________________]      │
│                                             │
│  验证码                                      │
│  [_____________________] [发送验证码/60s]    │
│                                             │
│  [          登录          ]                 │
└─────────────────────────────────────────────┘

Tab 3: 邮箱验证码登录
┌─────────────────────────────────────────────┐
│  邮箱地址                                    │
│  [____________________________________]      │
│                                             │
│  验证码                                      │
│  [_____________________] [发送验证码/60s]    │
│                                             │
│  [          登录          ]                 │
└─────────────────────────────────────────────┘

[还没有账号？立即注册] | [忘记密码？]
```

### 实现方式

#### 1. 密码登录
```typescript
// 使用 Kratos password 方法
async function passwordLogin(identifier: string, password: string) {
  const flow = await initLoginFlow();
  await submitLoginPassword(flow.id, identifier, password);
  // ✅ Kratos 创建 session
}
```

**特点**：
- ✅ identifier 支持：用户名、邮箱、手机号（+86 格式）
- ✅ Kratos 原生 password 方法
- ✅ 最传统的登录方式

#### 2. 手机验证码登录
```typescript
// 使用 Kratos code 方法 (via sms)
async function smsLogin(phone: string) {
  // Step 1: 初始化 code login flow
  const flow = await initCodeLogin();
  
  // Step 2: 请求发送验证码
  // Kratos → one-auth courier → Aliyun SMS
  await sendKratosLoginCode(flow.id, phone);
  
  // Step 3: 用户输入验证码
  const code = getUserInput();
  
  // Step 4: 提交验证码
  await submitLoginCode(flow.id, phone, code);
  // ✅ Kratos 验证成功，创建 session
}
```

**特点**：
- ✅ 无密码登录
- ✅ Kratos 生成和验证验证码
- ✅ one-auth 作为 SMS courier

#### 3. 邮箱验证码登录
```typescript
// 使用 Kratos code 方法 (via email)
async function emailCodeLogin(email: string) {
  // Step 1: 初始化 code login flow
  const flow = await initCodeLogin();
  
  // Step 2: 请求发送验证码
  // Kratos → SMTP → MailSlurper/真实邮箱
  await sendKratosLoginCode(flow.id, email);
  
  // Step 3: 用户输入验证码
  const code = getUserInput();
  
  // Step 4: 提交验证码
  await submitLoginCode(flow.id, email, code);
  // ✅ Kratos 验证成功，创建 session
}
```

**特点**：
- ✅ 无密码登录
- ✅ Kratos 原生 email code 支持
- ✅ 使用 SMTP 发送（不需要自定义 courier）

---

## 注册页面设计

### 要求

- ✅ 邮箱或手机二选一验证
- ✅ 默认邮箱验证
- ✅ 验证通过后才能注册
- ✅ 可选设置密码（无密码也可以用验证码登录）

### UI 设计

```
┌─────────────────────────────────────────────┐
│              注册 H2OS Cloud                 │
└─────────────────────────────────────────────┘

验证方式
[●] 邮箱验证  [ ] 手机验证

邮箱地址
[____________________________________]

验证码
[_____________________] [发送验证码/60s]

用户名（可选）
[____________________________________]

密码（可选，留空则使用验证码登录）
[____________________________________]

确认密码
[____________________________________]

[          注册          ]

[已有账号？立即登录]
```

### 注册流程

#### 流程 A：邮箱注册（默认）

```
1. 用户选择"邮箱验证"
   ↓
2. 输入邮箱
   ↓
3. 点击"发送验证码"
   → 初始化 Kratos registration flow
   → Kratos 发送邮箱验证码
   ↓
4. 用户输入验证码
   ↓
5. 填写其他信息（用户名、密码可选）
   ↓
6. 提交注册
   → 使用 Kratos registration code 方法
   → Kratos 验证 code
   → 创建 Identity
   → 自动登录（创建 session）
   ↓
7. ✅ 注册成功，跳转首页
```

#### 流程 B：手机注册

```
1. 用户选择"手机验证"
   ↓
2. 输入手机号（+86 格式）
   ↓
3. 点击"发送验证码"
   → 初始化 Kratos registration flow
   → Kratos → one-auth courier → Aliyun SMS
   ↓
4. 用户输入验证码
   ↓
5. 填写其他信息（用户名、密码可选）
   ↓
6. 提交注册
   → 使用 Kratos registration code 方法
   → Kratos 验证 code
   → 创建 Identity
   → 自动登录（创建 session）
   ↓
7. ✅ 注册成功，跳转首页
```

### 实现代码

```typescript
// 邮箱注册
async function registerWithEmail(email: string, code: string, password?: string) {
  // 1. 初始化 registration flow
  const flow = await initRegistrationFlow();
  
  // 2. 请求发送邮箱验证码
  await sendKratosRegistrationCode(flow.id, email);
  
  // 3. 用户输入验证码后，提交注册
  await submitRegistrationCode(flow.id, {
    traits: {
      email: email,
      // username: optional
    },
    code: code,
    password: password, // optional
    method: 'code'
  });
  
  // ✅ Kratos 验证 code，创建 identity 和 session
}

// 手机注册
async function registerWithPhone(phone: string, code: string, password?: string) {
  // 1. 初始化 registration flow
  const flow = await initRegistrationFlow();
  
  // 2. 请求发送手机验证码
  // Kratos → one-auth courier → Aliyun SMS
  await sendKratosRegistrationCode(flow.id, phone);
  
  // 3. 用户输入验证码后，提交注册
  await submitRegistrationCode(flow.id, {
    traits: {
      phone: normalizePhone(phone), // +8613800138000
      // username: optional
    },
    code: code,
    password: password, // optional
    method: 'code'
  });
  
  // ✅ Kratos 验证 code，创建 identity 和 session
}
```

---

## 忘记密码设计

### 要求

- ✅ 支持邮箱找回
- ✅ 支持手机找回
- ✅ 默认邮箱

### UI 设计

```
┌─────────────────────────────────────────────┐
│              找回密码                         │
└─────────────────────────────────────────────┘

找回方式
[●] 邮箱找回  [ ] 手机找回

邮箱地址
[____________________________________]

验证码
[_____________________] [发送验证码/60s]

新密码
[____________________________________]

确认密码
[____________________________________]

[          重置密码          ]

[返回登录]
```

### 找回流程

#### 流程 A：邮箱找回（默认）

```
1. 用户选择"邮箱找回"
   ↓
2. 输入注册时的邮箱
   ↓
3. 点击"发送验证码"
   → 初始化 Kratos recovery flow
   → Kratos 发送邮箱验证码
   ↓
4. 用户输入验证码
   ↓
5. 输入新密码
   ↓
6. 提交
   → Kratos 验证 code
   → 更新密码
   ↓
7. ✅ 密码重置成功，跳转登录页
```

#### 流程 B：手机找回

```
1. 用户选择"手机找回"
   ↓
2. 输入注册时的手机号
   ↓
3. 点击"发送验证码"
   → 初始化 Kratos recovery flow
   → Kratos → one-auth courier → Aliyun SMS
   ↓
4. 用户输入验证码
   ↓
5. 输入新密码
   ↓
6. 提交
   → Kratos 验证 code
   → 更新密码
   ↓
7. ✅ 密码重置成功，跳转登录页
```

### 实现代码

```typescript
// 邮箱找回密码
async function recoveryWithEmail(email: string, code: string, newPassword: string) {
  // 1. 初始化 recovery flow
  const flow = await initRecoveryFlow();
  
  // 2. 请求发送验证码
  await sendKratosRecoveryCode(flow.id, email);
  
  // 3. 提交验证码和新密码
  await submitRecoveryCode(flow.id, {
    email: email,
    code: code,
    method: 'code'
  });
  
  // 4. 设置新密码
  const settingsFlow = await initSettingsFlow();
  await changePassword(settingsFlow.id, newPassword);
  
  // ✅ 密码重置成功
}

// 手机找回密码
async function recoveryWithPhone(phone: string, code: string, newPassword: string) {
  // 1. 初始化 recovery flow
  const flow = await initRecoveryFlow();
  
  // 2. 请求发送验证码
  // Kratos → one-auth courier → Aliyun SMS
  await sendKratosRecoveryCode(flow.id, phone);
  
  // 3. 提交验证码和新密码
  await submitRecoveryCode(flow.id, {
    phone: normalizePhone(phone),
    code: code,
    method: 'code'
  });
  
  // 4. 设置新密码
  const settingsFlow = await initSettingsFlow();
  await changePassword(settingsFlow.id, newPassword);
  
  // ✅ 密码重置成功
}
```

---

## Kratos 配置

### kratos.yml

```yaml
selfservice:
  methods:
    # 密码登录
    password:
      enabled: true
      config:
        min_password_length: 8
        identifier_similarity_check_enabled: true
    
    # 验证码登录（邮箱和手机）
    code:
      enabled: true
      config:
        lifespan: 15m
  
  flows:
    login:
      ui_url: http://localhost:5173/login
      lifespan: 10m
      after:
        default_browser_return_url: http://localhost:5173/
    
    registration:
      ui_url: http://localhost:5173/register
      lifespan: 10m
      after:
        code:
          hooks:
            - hook: session  # 注册成功自动登录
    
    recovery:
      enabled: true
      ui_url: http://localhost:5173/recovery
      use: code
      after:
        default_browser_return_url: http://localhost:5173/login

courier:
  # SMTP 配置（邮箱验证码）
  smtp:
    connection_uri: smtps://test:test@mailslurper:1025/?skip_ssl_verify=true
    from_address: noreply@h2os.cloud
    from_name: H2OS Labs
  
  # SMS 配置（手机验证码）
  sms:
    enabled: true
    request_config:
      url: http://localhost:8085/api/kratos/courier
      method: POST
      headers:
        Content-Type: application/json
        X-API-Key: internal-kratos-courier-key
```

### identity.schema.json

```json
{
  "properties": {
    "traits": {
      "properties": {
        "email": {
          "type": "string",
          "format": "email",
          "ory.sh/kratos": {
            "credentials": {
              "password": { "identifier": true },
              "code": { "identifier": true, "via": "email" }
            },
            "verification": { "via": "email" },
            "recovery": { "via": "email" }
          }
        },
        "phone": {
          "type": "string",
          "format": "tel",
          "pattern": "^\\+[1-9]\\d{1,14}$",
          "ory.sh/kratos": {
            "credentials": {
              "password": { "identifier": true },
              "code": { "identifier": true, "via": "sms" }
            },
            "verification": { "via": "sms" },
            "recovery": { "via": "sms" }
          }
        },
        "username": {
          "type": "string",
          "ory.sh/kratos": {
            "credentials": {
              "password": { "identifier": true }
            }
          }
        }
      },
      "oneOf": [
        { "required": ["email"] },
        { "required": ["phone"] }
      ]
    }
  }
}
```

---

## 前端服务层

### services/kratos.ts 新增方法

```typescript
// Registration Code 方法
export async function sendKratosRegistrationCode(flowId: string, identifier: string) {
  const response = await kratosApi.post(
    `/self-service/registration?flow=${flowId}`,
    {
      method: 'code',
      identifier,
    }
  );
  return response.data;
}

export async function submitRegistrationCode(
  flowId: string,
  identifier: string,
  code: string,
  traits?: any,
  password?: string
) {
  const response = await kratosApi.post(
    `/self-service/registration?flow=${flowId}`,
    {
      method: 'code',
      identifier,
      code,
      traits,
      password, // optional
    }
  );
  return response.data;
}

// Recovery Code 方法
export async function initRecoveryFlow() {
  const response = await kratosApi.get('/self-service/recovery/browser');
  return response.data;
}

export async function sendKratosRecoveryCode(flowId: string, identifier: string) {
  const response = await kratosApi.post(
    `/self-service/recovery?flow=${flowId}`,
    {
      method: 'code',
      identifier,
    }
  );
  return response.data;
}

export async function submitRecoveryCode(
  flowId: string,
  identifier: string,
  code: string
) {
  const response = await kratosApi.post(
    `/self-service/recovery?flow=${flowId}`,
    {
      method: 'code',
      identifier,
      code,
    }
  );
  return response.data;
}
```

---

## 用户场景示例

### 场景 1：新用户注册（邮箱）

```
1. 访问注册页面
2. 选择"邮箱验证"（默认）
3. 输入邮箱：user@example.com
4. 点击"发送验证码"
   → 收到邮件："您的验证码是 123456"
5. 输入验证码：123456
6. 输入用户名：johndoe（可选）
7. 留空密码（无密码用户）
8. 点击"注册"
   ✅ 注册成功，自动登录，跳转首页
```

### 场景 2：老用户登录（密码）

```
1. 访问登录页面
2. 选择"密码登录"（默认）
3. 输入标识：user@example.com（或手机号、用户名）
4. 输入密码：********
5. 点击"登录"
   ✅ 登录成功，跳转首页
```

### 场景 3：无密码用户登录（邮箱验证码）

```
1. 访问登录页面
2. 选择"邮箱验证码"
3. 输入邮箱：user@example.com
4. 点击"发送验证码"
   → 收到邮件："您的验证码是 654321"
5. 输入验证码：654321
6. 点击"登录"
   ✅ 登录成功，跳转首页
```

### 场景 4：无密码用户登录（手机验证码）

```
1. 访问登录页面
2. 选择"手机验证码"
3. 输入手机号：+8613800138000
4. 点击"发送验证码"
   → 收到短信："【H2OS】您的验证码是 456789"
5. 输入验证码：456789
6. 点击"登录"
   ✅ 登录成功，跳转首页
```

### 场景 5：忘记密码（邮箱找回）

```
1. 登录页面点击"忘记密码？"
2. 选择"邮箱找回"（默认）
3. 输入邮箱：user@example.com
4. 点击"发送验证码"
   → 收到邮件："您的验证码是 789012"
5. 输入验证码：789012
6. 输入新密码：newpassword123
7. 点击"重置密码"
   ✅ 密码重置成功，跳转登录页
```

---

## 架构优势

### 1. 完全基于 Kratos 原生能力

- ✅ 不需要自定义验证逻辑
- ✅ 所有 session 由 Kratos 管理
- ✅ 符合 Kratos 最佳实践

### 2. 灵活的认证方式

- ✅ 3 种登录方式随意切换
- ✅ 密码可选（无密码也能用）
- ✅ 邮箱/手机任选其一

### 3. 用户体验优秀

- ✅ 注册即登录（无需二次输入）
- ✅ 验证码登录（无需记密码）
- ✅ 找回密码便捷（验证码验证）

### 4. 安全性高

- ✅ Kratos 标准安全实践
- ✅ 验证码有效期管理
- ✅ CSRF 保护
- ✅ Session 安全

---

## 实施清单

### 后端

- [x] Identity Schema 支持 email/phone code 和 recovery
- [ ] Kratos 配置启用 code 方法和 recovery
- [x] One-Auth courier webhook（已实现）

### 前端

- [ ] LoginForm 三个 Tab（密码、手机、邮箱）
- [ ] RegisterForm 支持邮箱/手机验证二选一
- [ ] RecoveryForm 支持邮箱/手机找回
- [ ] services/kratos.ts 添加 registration/recovery code 方法

### 测试

- [ ] 密码登录测试
- [ ] 手机验证码登录测试
- [ ] 邮箱验证码登录测试
- [ ] 邮箱注册测试
- [ ] 手机注册测试
- [ ] 邮箱找回密码测试
- [ ] 手机找回密码测试

---

**文档版本**: v1.0
**创建日期**: 2025-11-05
**状态**: 设计中
