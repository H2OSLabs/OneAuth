# OneAuth 用户设置功能完整指南

**文档版本**: v1.0
**创建日期**: 2025-12-05
**维护团队**: OneAuth Team

---

## 目录

1. [功能概述](#功能概述)
2. [架构设计](#架构设计)
3. [前端实现](#前端实现)
4. [后端 API](#后端-api)
5. [数据流程](#数据流程)
6. [安全机制](#安全机制)
7. [使用示例](#使用示例)
8. [故障排查](#故障排查)
9. [最佳实践](#最佳实践)

---

## 功能概述

OneAuth 用户设置功能提供完整的账户管理能力，允许用户修改：

### 支持的功能

| 功能 | 说明 | 验证要求 |
|------|------|---------|
| **个人信息** | 用户名、显示名称、姓名 | 无需验证，立即生效 |
| **密码修改** | 更新登录密码 | 无需验证，立即生效 |
| **邮箱修改** | 更新邮箱地址 | 需要邮箱验证码验证 |
| **手机号修改** | 更新手机号码 | 需要短信验证码验证 |

### 技术栈

- **前端**: React + TypeScript + Ant Design
- **后端**: Ory Kratos Settings Flow + Verification Flow
- **认证**: Kratos Session Cookie
- **验证**: Email Code + SMS Code

---

## 架构设计

### 组件架构

```
┌────────────────────────────────────────────────────────┐
│              OneAuth Web 设置页面                       │
│                                                         │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │
│  │ Profile      │  │ Password     │  │ Email        │ │
│  │ EditForm     │  │ ChangeForm   │  │ ChangeForm   │ │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘ │
│         │                 │                 │          │
│  ┌──────────────────────────────────────────────────┐  │
│  │         PhoneChangeForm                          │  │
│  └──────┬───────────────────────────────────────────┘  │
│         │                                               │
└─────────┼───────────────────────────────────────────────┘
          │
          │  Kratos SDK (@ory/kratos-client)
          ▼
┌─────────────────────────────────────────────────────────┐
│              web/src/services/kratos.ts                 │
│                                                          │
│  ┌────────────────────┐  ┌─────────────────────────┐   │
│  │  Settings Flow     │  │  Verification Flow      │   │
│  ├────────────────────┤  ├─────────────────────────┤   │
│  │ updateProfile      │  │ sendEmailVerification   │   │
│  │ changePassword     │  │ verifyEmail             │   │
│  │ updateEmail        │  │ sendPhoneVerification   │   │
│  │ updatePhone        │  │ verifyPhone             │   │
│  └────────────────────┘  └─────────────────────────┘   │
└─────────┬───────────────────────────────────────────────┘
          │
          │  HTTP Requests
          ▼
┌─────────────────────────────────────────────────────────┐
│                    Ory Kratos                            │
│                                                          │
│  Settings Flow (method: profile, password)              │
│  Verification Flow (method: code)                       │
└─────────────────────────────────────────────────────────┘
```

### 数据流转

```
用户操作
   │
   ▼
Settings Page (React Component)
   │
   ├─> 初始化 Settings Flow
   │     │
   │     ▼
   │   Kratos: 创建 Flow，返回 Flow ID
   │
   ├─> 提交表单
   │     │
   │     ▼
   │   Kratos: 更新 traits 或 credentials
   │     │
   │     ▼
   │   返回成功/失败
   │
   └─> (可选) 发送验证码
         │
         ▼
       Kratos: 创建 Verification Flow
         │
         ▼
       发送 Email/SMS 验证码
         │
         ▼
       用户输入验证码
         │
         ▼
       Kratos: 标记为已验证
```

---

## 前端实现

### 目录结构

```
web/src/
├── pages/
│   └── Settings/
│       ├── index.tsx          # 设置主页面（Tabs 布局）
│       └── styles.css         # 页面样式
│
├── components/
│   ├── ProfileEditForm/
│   │   └── index.tsx          # 个人信息编辑表单
│   ├── PasswordChangeForm/
│   │   └── index.tsx          # 密码修改表单
│   ├── EmailChangeForm/
│   │   └── index.tsx          # 邮箱修改表单（两步）
│   └── PhoneChangeForm/
│       └── index.tsx          # 手机号修改表单（两步）
│
├── services/
│   └── kratos.ts              # Kratos API 封装
│
└── router.tsx                 # 路由配置
```

### 核心组件

#### 1. SettingsPage 主页面

```typescript
// web/src/pages/Settings/index.tsx

export default function SettingsPage() {
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const [flow, setFlow] = useState<SettingsFlow | null>(null);
  const [loading, setLoading] = useState(true);
  const [activeTab, setActiveTab] = useState(
    searchParams.get('tab') || 'profile'
  );

  useEffect(() => {
    const init = async () => {
      try {
        setLoading(true);
        const settingsFlow = await initSettingsFlow();
        setFlow(settingsFlow);
      } catch (error) {
        console.error('初始化设置流程失败:', error);
      } finally {
        setLoading(false);
      }
    };
    init();
  }, []);

  const handleFlowUpdate = async () => {
    const newFlow = await initSettingsFlow();
    setFlow(newFlow);
  };

  return (
    <div className="settings-page">
      <Card>
        <Tabs activeKey={activeTab} onChange={handleTabChange}>
          <TabPane tab="个人信息" key="profile">
            <ProfileEditForm flow={flow} onSuccess={handleFlowUpdate} />
          </TabPane>
          <TabPane tab="修改密码" key="password">
            <PasswordChangeForm flow={flow} onSuccess={handleFlowUpdate} />
          </TabPane>
          <TabPane tab="修改邮箱" key="email">
            <EmailChangeForm flow={flow} onSuccess={handleFlowUpdate} />
          </TabPane>
          <TabPane tab="修改手机" key="phone">
            <PhoneChangeForm flow={flow} onSuccess={handleFlowUpdate} />
          </TabPane>
        </Tabs>
      </Card>
    </div>
  );
}
```

**关键特性**:
- URL 参数控制活动标签页（`?tab=profile`）
- 初始化时获取 Settings Flow
- 成功后刷新 Flow 以获取最新数据

#### 2. ProfileEditForm 组件

```typescript
// web/src/components/ProfileEditForm/index.tsx

export const ProfileEditForm: React.FC<Props> = ({ flow, onSuccess }) => {
  const { identity } = useAuth();
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (identity?.traits) {
      form.setFieldsValue({
        username: identity.traits.username || '',
        display_name: identity.traits.display_name || '',
        firstName: identity.traits.name?.first || '',
        lastName: identity.traits.name?.last || '',
      });
    }
  }, [identity, form]);

  const handleSubmit = async (values: any) => {
    try {
      setLoading(true);
      const traits: any = {};

      if (values.username) traits.username = values.username;
      if (values.display_name) traits.display_name = values.display_name;
      if (values.firstName || values.lastName) {
        traits.name = {
          first: values.firstName || '',
          last: values.lastName || '',
        };
      }

      await updateProfileTraits(flow.id, traits);
      message.success('个人信息修改成功');
      onSuccess();
    } catch (error: any) {
      console.error('修改失败:', error);
      message.error('修改失败，请重试');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Form form={form} onFinish={handleSubmit}>
      <Form.Item
        label="用户名"
        name="username"
        rules={[
          { min: 3, max: 30, message: '用户名长度3-30位' },
          {
            pattern: /^[a-zA-Z0-9._-]+$/,
            message: '只能包含字母、数字、点、下划线、连字符'
          },
        ]}
      >
        <Input placeholder="username" />
      </Form.Item>

      <Form.Item
        label="显示名称"
        name="display_name"
        rules={[{ min: 1, max: 50, message: '显示名称长度1-50字符' }]}
      >
        <Input placeholder="显示名称（支持中文、Emoji）" />
      </Form.Item>

      {/* 姓名字段 */}

      <Button type="primary" htmlType="submit" loading={loading}>
        保存修改
      </Button>
    </Form>
  );
};
```

**验证规则**:
- `username`: 3-30字符，正则 `/^[a-zA-Z0-9._-]+$/`
- `display_name`: 1-50字符，任意字符
- 所有字段可选

#### 3. EmailChangeForm 组件（两步验证）

```typescript
// web/src/components/EmailChangeForm/index.tsx

export const EmailChangeForm: React.FC<Props> = ({ flow, onSuccess }) => {
  const { identity } = useAuth();
  const [form] = Form.useForm();
  const [currentStep, setCurrentStep] = useState(0);
  const [newEmail, setNewEmail] = useState('');
  const [verificationFlowId, setVerificationFlowId] = useState('');
  const [countdown, setCountdown] = useState(0);

  const handleUpdateEmail = async (values: any) => {
    try {
      // Step 1: 更新 traits.email
      await updateEmail(flow.id, values.email);
      setNewEmail(values.email);

      // Step 2: 发送验证码
      const verificationFlow = await sendEmailVerification(values.email);
      setVerificationFlowId(verificationFlow.id);

      message.success('验证码已发送到新邮箱');
      setCurrentStep(1);

      // 倒计时
      let count = 60;
      setCountdown(count);
      const timer = setInterval(() => {
        count--;
        setCountdown(count);
        if (count <= 0) clearInterval(timer);
      }, 1000);
    } catch (error) {
      message.error('修改失败，请重试');
    }
  };

  const handleVerifyCode = async (values: any) => {
    try {
      await verifyEmail(verificationFlowId, values.code);
      message.success('邮箱修改并验证成功');
      onSuccess();
      form.resetFields();
      setCurrentStep(0);
    } catch (error) {
      message.error('验证码错误或已过期');
    }
  };

  return (
    <div>
      <Steps current={currentStep}>
        <Steps.Step title="输入新邮箱" />
        <Steps.Step title="验证新邮箱" />
      </Steps>

      {currentStep === 0 && (
        <Form form={form} onFinish={handleUpdateEmail}>
          <Form.Item
            label="新邮箱地址"
            name="email"
            rules={[
              { required: true, message: '请输入新邮箱' },
              { type: 'email', message: '邮箱格式不正确' },
            ]}
          >
            <Input placeholder="newemail@example.com" />
          </Form.Item>
          <Button type="primary" htmlType="submit">
            下一步
          </Button>
        </Form>
      )}

      {currentStep === 1 && (
        <Form form={form} onFinish={handleVerifyCode}>
          <Alert
            message={`验证码已发送到 ${newEmail}`}
            type="success"
            showIcon
          />
          <Form.Item
            label="验证码"
            name="code"
            rules={[{ required: true, message: '请输入验证码' }]}
          >
            <Input placeholder="请输入6位验证码" />
          </Form.Item>
          <Button type="primary" htmlType="submit">
            完成验证
          </Button>
          {countdown > 0 && (
            <div>{countdown}秒后可重新发送</div>
          )}
        </Form>
      )}
    </div>
  );
};
```

**两步流程**:
1. **Step 0**: 输入新邮箱 → 更新 traits → 发送验证码
2. **Step 1**: 输入验证码 → 验证邮箱 → 添加到 verified_addresses

---

## 后端 API

### Kratos SDK 封装

所有 Settings API 都通过 `web/src/services/kratos.ts` 封装：

```typescript
// 导入 Kratos Client
import { kratosClient } from './kratos-sdk';
import type { SettingsFlow, VerificationFlow, UpdateSettingsFlowBody, UpdateVerificationFlowBody } from '@ory/kratos-client';

// 1. 初始化 Settings Flow
export async function initSettingsFlow(): Promise<SettingsFlow> {
  const response = await kratosClient.createBrowserSettingsFlow({
    withCredentials: true,
  });
  return response.data;
}

// 2. 更新个人信息
export async function updateProfileTraits(
  flowId: string,
  traits: {
    username?: string;
    display_name?: string;
    name?: { first: string; last: string };
    avatar?: string;
  }
): Promise<SettingsFlow> {
  const body: UpdateSettingsFlowBody = {
    method: 'profile',
    traits,
  } as any;

  const response = await kratosClient.updateSettingsFlow({
    flow: flowId,
    updateSettingsFlowBody: body,
  });
  return response.data;
}

// 3. 修改密码
export async function changePassword(
  flowId: string,
  password: string
): Promise<SettingsFlow> {
  const body: UpdateSettingsFlowBody = {
    method: 'password',
    password,
  } as any;

  const response = await kratosClient.updateSettingsFlow({
    flow: flowId,
    updateSettingsFlowBody: body,
  });
  return response.data;
}

// 4. 更新邮箱（Step 1）
export async function updateEmail(
  flowId: string,
  email: string
): Promise<SettingsFlow> {
  const body: UpdateSettingsFlowBody = {
    method: 'profile',
    traits: { email },
  } as any;

  const response = await kratosClient.updateSettingsFlow({
    flow: flowId,
    updateSettingsFlowBody: body,
  });
  return response.data;
}

// 5. 发送邮箱验证码（Step 2）
export async function sendEmailVerification(email: string): Promise<VerificationFlow> {
  const flow = await initVerificationFlow();

  const body: UpdateVerificationFlowBody = {
    method: 'code',
    email,
  } as any;

  const response = await kratosClient.updateVerificationFlow({
    flow: flow.id,
    updateVerificationFlowBody: body,
  });

  return response.data;
}

// 6. 验证邮箱（Step 3）
export async function verifyEmail(flowId: string, code: string): Promise<VerificationFlow> {
  const body: UpdateVerificationFlowBody = {
    method: 'code',
    code,
  } as any;

  const response = await kratosClient.updateVerificationFlow({
    flow: flowId,
    updateVerificationFlowBody: body,
  });

  return response.data;
}

// 7-9. 手机号相关 API（类似邮箱）
export async function updatePhone(flowId: string, phone: string): Promise<SettingsFlow> { ... }
export async function sendPhoneVerification(phone: string): Promise<VerificationFlow> { ... }
export async function verifyPhone(flowId: string, code: string): Promise<VerificationFlow> { ... }
```

### API 方法说明

| 方法 | Settings Flow Method | 说明 |
|------|---------------------|------|
| `updateProfileTraits()` | `profile` | 更新用户 traits（username, display_name, name） |
| `changePassword()` | `password` | 更新密码凭证 |
| `updateEmail()` | `profile` | 更新 traits.email |
| `updatePhone()` | `profile` | 更新 traits.phone |

| 方法 | Verification Flow Method | 说明 |
|------|-------------------------|------|
| `sendEmailVerification()` | `code` | 发送邮箱验证码 |
| `verifyEmail()` | `code` | 验证邮箱验证码 |
| `sendPhoneVerification()` | `code` | 发送短信验证码 |
| `verifyPhone()` | `code` | 验证短信验证码 |

---

## 数据流程

### 修改个人信息流程

```
用户输入
   │
   ▼
ProfileEditForm
   │
   ├─> initSettingsFlow()
   │     │
   │     └─> Kratos: GET /self-service/settings/browser
   │           │
   │           └─> 返回 Flow { id, ui: { nodes: [...] } }
   │
   ├─> updateProfileTraits(flow.id, traits)
   │     │
   │     └─> Kratos: POST /self-service/settings?flow={flow_id}
   │           Body: { method: 'profile', traits: { ... } }
   │           │
   │           └─> 更新 Identity.traits
   │                 │
   │                 └─> 返回 200 OK
   │
   └─> onSuccess() -> 刷新 Flow
```

### 修改邮箱流程（两步验证）

```
用户输入新邮箱
   │
   ▼
EmailChangeForm (Step 0)
   │
   ├─> updateEmail(flow.id, email)
   │     │
   │     └─> Kratos: POST /self-service/settings?flow={flow_id}
   │           Body: { method: 'profile', traits: { email } }
   │           │
   │           └─> Identity.traits.email = "newemail@example.com"
   │                 (未验证状态)
   │
   ├─> sendEmailVerification(email)
   │     │
   │     ├─> initVerificationFlow()
   │     │     └─> Kratos: GET /self-service/verification/browser
   │     │
   │     └─> updateVerificationFlow(flow.id, { method: 'code', email })
   │           │
   │           └─> Kratos 发送验证码邮件
   │                 │
   │                 └─> 返回 Verification Flow
   │
   └─> 进入 Step 1
         │
         ▼
       用户输入验证码
         │
         ▼
       EmailChangeForm (Step 1)
         │
         └─> verifyEmail(verificationFlowId, code)
               │
               └─> Kratos: POST /self-service/verification?flow={flow_id}
                     Body: { method: 'code', code: '123456' }
                     │
                     ├─> 验证码正确 ✓
                     │     │
                     │     └─> Identity.verified_addresses.push({
                     │           via: 'email',
                     │           value: 'newemail@example.com',
                     │           verified: true,
                     │           verified_at: 2025-12-05T...
                     │         })
                     │
                     └─> 返回 200 OK
```

---

## 安全机制

### 认证要求

所有 Settings API 都需要 Kratos Session Cookie 认证：

```typescript
// Kratos Client 配置
const kratosClient = new FrontendApi({
  basePath: 'http://localhost:4433',
  baseOptions: {
    withCredentials: true,  // 自动发送 Cookie
  },
});
```

**Cookie 特性**:
- `HttpOnly`: 防止 XSS 攻击
- `Secure`: 仅 HTTPS 传输（生产环境）
- `SameSite=Lax`: 防止 CSRF 攻击

### Flow 安全

每个操作都需要有效的 Flow ID：

1. **Flow 有效期**: 默认 1 小时
2. **Flow 单次使用**: 提交后失效，需重新初始化
3. **CSRF 保护**: Flow 包含 CSRF Token

### 验证码安全

**邮箱/手机验证码**:
- 6 位随机数字
- 有效期：10 分钟
- 最多尝试 5 次
- 速率限制：60 秒/次

---

## 使用示例

### 示例 1: 修改用户名

```typescript
// 1. 初始化 Settings Flow
const flow = await initSettingsFlow();

// 2. 提交新用户名
await updateProfileTraits(flow.id, {
  username: 'john.doe'
});

// 3. 刷新页面数据
const newFlow = await initSettingsFlow();
```

### 示例 2: 修改邮箱

```typescript
// Step 1: 更新邮箱
const flow = await initSettingsFlow();
await updateEmail(flow.id, 'newemail@example.com');

// Step 2: 发送验证码
const verificationFlow = await sendEmailVerification('newemail@example.com');

// Step 3: 用户输入验证码后验证
await verifyEmail(verificationFlow.id, '123456');
```

### 示例 3: 从个人中心跳转到设置页面

```typescript
// UserProfile 组件
<Button onClick={() => navigate('/settings?tab=email')}>
  修改邮箱
</Button>
```

---

## 故障排查

### 常见问题

#### 1. Flow 过期错误

**错误**:
```json
{
  "error": {
    "code": 410,
    "message": "flow expired"
  }
}
```

**解决方案**:
- 刷新页面，重新初始化 Flow
- 检查 Flow 有效期配置（`selfservice.flows.settings.lifespan`）

#### 2. 验证码错误

**错误**:
```json
{
  "error": {
    "message": "Invalid verification code"
  }
}
```

**解决方案**:
- 检查验证码是否正确
- 检查验证码是否过期（10分钟有效期）
- 重新发送验证码

#### 3. Session 过期

**错误**:
```json
{
  "error": {
    "code": 401,
    "message": "Unauthorized"
  }
}
```

**解决方案**:
- 用户重新登录
- 检查 Session 有效期配置

#### 4. 用户名已存在

**错误**:
```json
{
  "ui": {
    "messages": [
      {
        "text": "This username is already in use"
      }
    ]
  }
}
```

**解决方案**:
- 选择其他用户名
- 用户名必须全局唯一

---

## 最佳实践

### 1. 错误处理

```typescript
try {
  await updateProfileTraits(flow.id, traits);
  message.success('修改成功');
  onSuccess();
} catch (error: any) {
  console.error('修改失败:', error);

  // 提取 Kratos 错误消息
  const errors = extractErrors(error.response?.data);
  const msg = errors[0]?.text || '修改失败，请重试';

  setErrorMsg(msg);
  message.error(msg);
}
```

### 2. 加载状态管理

```typescript
const [loading, setLoading] = useState(false);

const handleSubmit = async (values: any) => {
  try {
    setLoading(true);
    await updateProfileTraits(flow.id, values);
  } finally {
    setLoading(false);  // 确保总是重置
  }
};
```

### 3. 表单验证

**前端验证**:
```typescript
<Form.Item
  name="username"
  rules={[
    { required: true, message: '请输入用户名' },
    { min: 3, max: 30, message: '用户名长度3-30位' },
    {
      pattern: /^[a-zA-Z0-9._-]+$/,
      message: '只能包含字母、数字、点、下划线、连字符'
    },
  ]}
>
  <Input />
</Form.Item>
```

**后端验证**:
- Kratos Schema 验证（`identity.schema.json`）
- 自动检查唯一性、格式等

### 4. 验证码倒计时

```typescript
const [countdown, setCountdown] = useState(0);

const startCountdown = () => {
  let count = 60;
  setCountdown(count);

  const timer = setInterval(() => {
    count--;
    setCountdown(count);
    if (count <= 0) {
      clearInterval(timer);
    }
  }, 1000);
};

// 清理定时器
useEffect(() => {
  return () => {
    if (timer) clearInterval(timer);
  };
}, []);
```

### 5. Flow 刷新

```typescript
const handleFlowUpdate = async () => {
  try {
    const newFlow = await initSettingsFlow();
    setFlow(newFlow);
  } catch (error) {
    console.error('刷新 Flow 失败:', error);
  }
};

// 每次成功操作后调用
const handleSubmit = async (values: any) => {
  await updateProfileTraits(flow.id, values);
  message.success('修改成功');
  handleFlowUpdate();  // 刷新 Flow
};
```

### 6. 路由参数控制

```typescript
// 支持 URL 参数切换标签
const [searchParams, setSearchParams] = useSearchParams();
const [activeTab, setActiveTab] = useState(
  searchParams.get('tab') || 'profile'
);

const handleTabChange = (key: string) => {
  setActiveTab(key);
  setSearchParams({ tab: key });
};

// 用户可以直接访问 /settings?tab=email
```

### 7. 手机号格式化

```typescript
import { normalizePhone } from '../../utils/validation';

const handleSubmit = async (values: any) => {
  const normalizedPhone = normalizePhone(values.phone);
  // normalizePhone 自动将 13800138000 转换为 +8613800138000

  await updatePhone(flow.id, normalizedPhone);
};
```

---

## 附录

### Identity Schema 配置

```json
{
  "$id": "https://h2os.cloud/schemas/identity.schema.json",
  "$schema": "http://json-schema.org/draft-07/schema#",
  "title": "Person",
  "type": "object",
  "properties": {
    "traits": {
      "type": "object",
      "properties": {
        "email": {
          "type": "string",
          "format": "email",
          "title": "邮箱",
          "ory.sh/kratos": {
            "credentials": {
              "password": { "identifier": true },
              "code": { "identifier": true }
            },
            "verification": { "via": "email" }
          }
        },
        "phone": {
          "type": "string",
          "title": "手机号",
          "pattern": "^\\+[1-9]\\d{1,14}$",
          "ory.sh/kratos": {
            "credentials": {
              "code": { "identifier": true }
            },
            "verification": { "via": "sms" }
          }
        },
        "username": {
          "type": "string",
          "title": "用户名",
          "minLength": 3,
          "maxLength": 30,
          "pattern": "^[a-zA-Z0-9._-]+$",
          "ory.sh/kratos": {
            "credentials": {
              "password": { "identifier": true }
            }
          }
        },
        "display_name": {
          "type": "string",
          "title": "显示名称",
          "minLength": 1,
          "maxLength": 50
        },
        "name": {
          "type": "object",
          "properties": {
            "first": { "type": "string", "title": "名" },
            "last": { "type": "string", "title": "姓" }
          }
        }
      }
    }
  }
}
```

### Kratos 配置片段

```yaml
selfservice:
  flows:
    settings:
      lifespan: 1h
      required_aal: aal1
      ui_url: http://localhost:8081/settings

    verification:
      lifespan: 10m
      ui_url: http://localhost:8081/verification
```

---

**文档维护**: OneAuth Team @ H2OS Labs
**技术支持**: [GitHub Issues](https://github.com/h2os/one-auth/issues)
**最后更新**: 2025-12-05
**版本**: v1.0
