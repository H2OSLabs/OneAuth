# One-Auth 架构 V2.0 - Kratos 原生集成

## 架构概述

**设计原则：完全使用 Kratos 原生能力，最小化自定义逻辑**

```
┌─────────────┐
│   Browser   │
│   (React)   │
└──────┬──────┘
       │
       │ 1. /self-service/login?aal=aal1
       ↓
┌──────────────────────┐
│   Kratos Public API  │  :4433
│   (Identity & Auth)  │
└──────┬───────────────┘
       │
       │ 2. Courier: Send SMS code
       ↓
┌──────────────────────┐
│   one-auth Backend   │  :8085
│   /api/kratos/courier│
└──────┬───────────────┘
       │
       │ 3. Send SMS via Aliyun
       ↓
┌──────────────────────┐
│   Aliyun SMS API     │
│   (Third-party)      │
└──────────────────────┘
```

## 核心流程

### 1. SMS 验证码登录（新架构）

```typescript
// 前端完整流程
async function smsLogin(phone: string) {
  // Step 1: 初始化 Kratos login flow
  const flow = await initCodeLogin('/');
  
  // Step 2: 请求发送验证码
  // Kratos → one-auth courier → Aliyun SMS
  await sendKratosLoginCode(flow.id, phone);
  
  // Step 3: 用户输入验证码
  const code = getUserInput();
  
  // Step 4: 提交验证码
  // Kratos 验证成功后自动创建 session
  await submitLoginCode(flow.id, phone, code);
  
  // ✅ 登录成功，session cookie 已设置
  navigate('/');
}
```

**关键点：**
- ✅ 验证码由 Kratos 生成和验证
- ✅ Session 由 Kratos 管理
- ✅ one-auth 只负责 SMS 发送渠道

### 2. Kratos Courier Webhook

**端点：** `POST /api/kratos/courier`

**认证：** `X-API-Key: internal-kratos-courier-key`

**请求示例：**
```json
{
  "to": "+8613814953179",
  "template_type": "login_code",
  "template_data": {
    "code": "123456"
  }
}
```

**实现逻辑：**
```go
func (s *APIServer) handleKratosCourier(w http.ResponseWriter, r *http.Request) {
  // 1. 验证 API Key
  // 2. 解析请求（手机号、验证码）
  // 3. 调用 Aliyun SMS API 发送
  // 4. 返回成功/失败状态
}
```

## 组件职责划分

### Kratos（核心身份服务）
- ✅ 生成验证码
- ✅ 验证验证码
- ✅ 管理 session/identity
- ✅ 提供标准 OAuth2/OIDC 端点（配合 Hydra）

### one-auth Backend（轻量包装层）
- ✅ 接收 Kratos courier 请求
- ✅ 调用 Aliyun SMS API
- ✅ 托管前端静态资源
- ✅ 反向代理 Kratos API

### 前端（React SPA）
- ✅ 使用 Kratos 原生 API
- ✅ 处理 UI 交互和错误展示
- ✅ 管理页面路由

## 配置文件

### kratos.yml
```yaml
selfservice:
  methods:
    code:
      enabled: true
      config:
        lifespan: 15m

courier:
  smtp:
    connection_uri: smtps://...
  sms:
    enabled: true
    request_config:
      url: http://localhost:8085/api/kratos/courier
      method: POST
      headers:
        X-API-Key: internal-kratos-courier-key
```

### identity.schema.json
```json
{
  "phone": {
    "ory.sh/kratos": {
      "credentials": {
        "code": {
          "identifier": true,
          "via": "sms"
        }
      }
    }
  }
}
```

## 数据流

### 登录流程时序图

```
Frontend          Kratos           one-auth        Aliyun SMS
   |                |                  |                |
   |--initCodeLogin->|                 |                |
   |<---flow_id------|                 |                |
   |                |                  |                |
   |sendKratosCode->|                  |                |
   |                |--courier req---->|                |
   |                |                  |--send SMS----->|
   |                |<----success------|<---delivered---|
   |<---code sent---|                  |                |
   |                |                  |                |
   [用户输入验证码]  |                  |                |
   |                |                  |                |
   |submitLoginCode->|                  |                |
   |                [验证 code]        |                |
   |<---session-----|                  |                |
   [登录成功 ✅]     |                  |                |
```

## 已移除的组件

### ❌ 废弃的端点
- `/api/sms/send` - 由 Kratos courier 替代
- `/api/sms/verify` - 由 Kratos code 验证替代

### ❌ 废弃的逻辑
- 自定义验证码生成
- 自定义验证码缓存
- 手动查找用户逻辑
- user_exists 判断逻辑

## 优势

### 🎯 架构清晰
- Kratos 专注身份管理
- one-auth 专注 SMS 渠道
- 职责明确，易于维护

### 🔒 安全性
- 验证码由 Kratos 生成，不经过 one-auth 存储
- Session 管理标准化
- 符合 Kratos 最佳实践

### 📈 可扩展性
- 轻松添加其他登录方法（email code, WebAuthn）
- 可替换 SMS 供应商（只需修改 courier webhook）
- 支持国际化（Kratos 原生支持）

### 🔧 易于调试
- Kratos 日志完整记录流程
- Courier webhook 可单独测试
- 减少自定义代码，减少 bug

## 升级指南

### 旧架构 → 新架构

**前端变更：**
```diff
- import { sendSMSCode, verifySMSCode } from '../../services/kratos';
+ import { initCodeLogin, sendKratosLoginCode, submitLoginCode } from '../../services/kratos';

- const result = await verifySMSCode(phone, code);
- if (result.user_exists) { /* 手动处理 */ }
+ await submitLoginCode(flowId, phone, code);
+ // Kratos 自动创建 session ✅
```

**后端变更：**
```diff
- mux.HandleFunc("/api/sms/send", ...)
- mux.HandleFunc("/api/sms/verify", ...)
+ mux.HandleFunc("/api/kratos/courier", apiServer.handleKratosCourier)
```

**配置变更：**
```diff
# kratos.yml
courier:
+ sms:
+   enabled: true
+   request_config:
+     url: http://localhost:8085/api/kratos/courier
```

## 测试清单

- [ ] 手机号 code 登录（新用户 → 自动注册）
- [ ] 手机号 code 登录（已有用户 → 直接登录）
- [ ] 验证码过期处理
- [ ] 验证码错误处理
- [ ] SMS 发送失败重试
- [ ] Session 持久化验证

## 下一步计划

1. ✅ 完成 Kratos courier 集成
2. ✅ 前端重构使用原生 code 方法
3. ⏳ 测试完整流程
4. 📝 添加监控和日志
5. 🔧 配置生产环境参数

---

**最后更新：** 2025-11-05
**架构版本：** V2.0 (Kratos Native)
