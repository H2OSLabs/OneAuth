# OneAuth 自定义登录/注册页面设计方案

**版本**: v1.0.0
**创建日期**: 2026-01-07
**状态**: 设计中 (Design)

---

## 目录

- [概述](#概述)
- [需求分析](#需求分析)
- [URL 参数方案](#url-参数方案)
- [配置优先级](#配置优先级)
- [技术实现方案](#技术实现方案)
- [使用示例](#使用示例)
- [安全考虑](#安全考虑)
- [实施计划](#实施计划)

---

## 概述

OneAuth 当前提供了统一的登录和注册页面，但不同业务系统（如 Synnovator）可能有不同的认证需求。本方案设计了一套灵活的配置机制，允许外部系统通过 URL 参数定制登录和注册页面的显示内容。

### 设计目标

1. **灵活性**: 支持通过 URL 参数动态控制页面元素显示
2. **兼容性**: 保持现有功能完全向后兼容
3. **安全性**: 确保配置参数不影响安全性
4. **易用性**: 提供清晰的参数命名和文档
5. **可维护性**: 配置集中管理，易于扩展

---

## 需求分析

### 需求一：自定义登录页

**控制项**:
- ✅ 是否显示密码登录
- ✅ 是否显示手机验证码登录
- ✅ 是否显示邮箱验证码登录
- ✅ 是否显示社交登录（微信、Google 等）

**约束条件**:
- ⚠️ **至少启用一种登录方式**（密码/手机验证码/邮箱验证码）
- 社交登录可以独立启用/禁用

### 需求二：自定义注册页

**控制项**:
- ✅ 是否显示用户名字段
- ✅ 邮箱验证 or 手机验证（必选其一）
- ✅ 是否需要确认密码（默认需要）
- ✅ 是否显示姓名字段（姓、名）

**约束条件**:
- ⚠️ **至少启用一种验证方式**（邮箱或手机）
- 如果不需要确认密码，则自动填充确认密码字段

---

## URL 参数方案

### 参数命名规范

采用 **snake_case** 命名，使用布尔值和枚举值：

- 布尔参数: `true`/`false`/`1`/`0`
- 枚举参数: 逗号分隔的值列表

### 登录页参数

#### 基础参数（已支持）

| 参数名 | 类型 | 说明 | 默认值 | 示例 |
|--------|------|------|--------|------|
| `login_challenge` | string | Hydra OAuth2 登录挑战码 | - | `abc123xyz...` |
| `return_to` | string | 登录成功后跳转地址 | - | `http://localhost:3000/dashboard` |
| `mode` | enum | 显示模式 | `normal` | `popup` \| `normal` |

#### 新增：登录方式控制参数

| 参数名 | 类型 | 说明 | 默认值 | 示例 |
|--------|------|------|--------|------|
| `login_methods` | enum | 启用的登录方式（逗号分隔） | `password,phone,email` | `password,phone` |
| `enable_social` | boolean | 是否显示社交登录 | `true` | `true` \| `false` |
| `default_method` | enum | 默认选中的登录方式 | `password` | `password` \| `phone` \| `email` |

**`login_methods` 可选值**:
- `password` - 密码登录（用户名/邮箱/手机号 + 密码）
- `phone` - 手机验证码登录
- `email` - 邮箱验证码登录

**验证规则**:
```javascript
// 至少启用一种登录方式
if (!login_methods || login_methods.length === 0) {
  throw new Error('至少需要启用一种登录方式');
}

// 如果 default_method 不在 login_methods 中，自动选择第一个
if (!login_methods.includes(default_method)) {
  default_method = login_methods[0];
}
```

#### 完整 URL 示例

```
# 示例 1: 只显示手机验证码登录 + 社交登录
http://localhost:8081/login?login_methods=phone&enable_social=true&return_to=http://localhost:3000/dashboard

# 示例 2: 显示密码和邮箱验证码登录，默认选中邮箱
http://localhost:8081/login?login_methods=password,email&default_method=email&enable_social=false

# 示例 3: 只显示密码登录（最简化）
http://localhost:8081/login?login_methods=password&enable_social=false&return_to=http://localhost:5173/
```

---

### 注册页参数

#### 基础参数（已支持）

| 参数名 | 类型 | 说明 | 默认值 | 示例 |
|--------|------|------|--------|------|
| `flow` | string | Kratos 注册流程 ID | - | `abc-123-flow-id` |
| `return_to` | string | 注册成功后跳转地址 | - | `http://localhost:3000/welcome` |
| `email` | string | 预填充邮箱 | - | `user@example.com` |
| `phone` | string | 预填充手机号 | - | `+8613800138000` |
| `mode` | enum | 显示模式 | `normal` | `popup` \| `normal` |

#### 新增：注册字段控制参数

| 参数名 | 类型 | 说明 | 默认值 | 示例 |
|--------|------|------|--------|------|
| `require_username` | boolean | 是否显示用户名字段 | `false` | `true` \| `false` |
| `verify_method` | enum | 验证方式 | `email` | `email` \| `phone` \| `both` |
| `confirm_password` | boolean | 是否需要确认密码 | `true` | `true` \| `false` |
| `require_name` | boolean | 是否显示姓名字段（姓、名） | `false` | `true` \| `false` |

**`verify_method` 可选值**:
- `email` - 仅邮箱验证
- `phone` - 仅手机验证
- `both` - 邮箱和手机都支持（用户可选择）

**验证规则**:
```javascript
// verify_method 必须有值
if (!['email', 'phone', 'both'].includes(verify_method)) {
  verify_method = 'email'; // 默认邮箱
}

// 如果 confirm_password=false，自动填充确认密码字段
if (!confirm_password) {
  // 在提交时自动复制 password 到 password_confirm
  formData.password_confirm = formData.password;
}
```

#### 完整 URL 示例

```
# 示例 1: 简化注册（只需邮箱+密码，不需要确认密码）
http://localhost:8081/register?verify_method=email&confirm_password=false&return_to=http://localhost:3000/welcome

# 示例 2: 完整注册（用户名+邮箱/手机+确认密码+姓名）
http://localhost:8081/register?require_username=true&verify_method=both&confirm_password=true&require_name=true

# 示例 3: 仅手机号注册（无用户名，无确认密码）
http://localhost:8081/register?verify_method=phone&confirm_password=false&require_username=false

# 示例 4: 从登录页跳转过来（预填充邮箱）
http://localhost:8081/register?email=user@example.com&verify_method=email&confirm_password=false
```

---

## 配置优先级

为了支持不同级别的配置，我们设计了三层优先级：

```
URL 参数（最高）> Hydra Client 配置（中）> 系统默认配置（最低）
```

### 1. 系统默认配置

**位置**: `web/src/config/auth-config.ts`

```typescript
export const DEFAULT_AUTH_CONFIG = {
  login: {
    methods: ['password', 'phone', 'email'],
    enableSocial: true,
    defaultMethod: 'password',
  },
  register: {
    requireUsername: false,
    verifyMethod: 'email',
    confirmPassword: true,
    requireName: false,
  },
};
```

### 2. Hydra Client 配置（可选）

**位置**: Hydra Client Metadata

Hydra 客户端可以在 `metadata` 字段中存储 OneAuth UI 配置：

```json
{
  "client_id": "synnovator-web",
  "client_name": "Synnovator Web Application",
  "metadata": {
    "oneauth_ui_config": {
      "login": {
        "methods": ["phone"],
        "enableSocial": false,
        "defaultMethod": "phone"
      },
      "register": {
        "requireUsername": false,
        "verifyMethod": "phone",
        "confirmPassword": false,
        "requireName": false
      }
    }
  }
}
```

**获取方式**:
```javascript
// 1. 从 login_challenge 获取 Hydra Login Request
const loginRequest = await hydraAdmin.getLoginRequest(login_challenge);

// 2. 从 client metadata 读取配置
const clientConfig = loginRequest.client?.metadata?.oneauth_ui_config;
```

### 3. URL 参数（最高优先级）

URL 参数会覆盖所有其他配置：

```javascript
// 配置合并逻辑（优先级从高到低）
const finalConfig = {
  ...DEFAULT_AUTH_CONFIG,
  ...clientConfig,
  ...urlParamConfig,
};
```

---

## 技术实现方案

### 前端实现

#### 1. 配置解析 Hook

**文件**: `web/src/hooks/useAuthConfig.ts`

```typescript
import { useSearchParams } from 'react-router-dom';
import { useMemo } from 'react';

export interface LoginConfig {
  methods: ('password' | 'phone' | 'email')[];
  enableSocial: boolean;
  defaultMethod: 'password' | 'phone' | 'email';
}

export interface RegisterConfig {
  requireUsername: boolean;
  verifyMethod: 'email' | 'phone' | 'both';
  confirmPassword: boolean;
  requireName: boolean;
}

export interface AuthConfig {
  login: LoginConfig;
  register: RegisterConfig;
}

const DEFAULT_CONFIG: AuthConfig = {
  login: {
    methods: ['password', 'phone', 'email'],
    enableSocial: true,
    defaultMethod: 'password',
  },
  register: {
    requireUsername: false,
    verifyMethod: 'email',
    confirmPassword: true,
    requireName: false,
  },
};

/**
 * 解析 URL 参数中的认证配置
 */
export function useAuthConfig(page: 'login' | 'register'): AuthConfig {
  const [searchParams] = useSearchParams();

  const config = useMemo(() => {
    const urlConfig: Partial<AuthConfig> = {
      login: { ...DEFAULT_CONFIG.login },
      register: { ...DEFAULT_CONFIG.register },
    };

    // 登录页参数
    if (page === 'login') {
      const loginMethods = searchParams.get('login_methods');
      if (loginMethods) {
        urlConfig.login!.methods = loginMethods.split(',') as any;
      }

      const enableSocial = searchParams.get('enable_social');
      if (enableSocial !== null) {
        urlConfig.login!.enableSocial = enableSocial === 'true' || enableSocial === '1';
      }

      const defaultMethod = searchParams.get('default_method');
      if (defaultMethod) {
        urlConfig.login!.defaultMethod = defaultMethod as any;
      }
    }

    // 注册页参数
    if (page === 'register') {
      const requireUsername = searchParams.get('require_username');
      if (requireUsername !== null) {
        urlConfig.register!.requireUsername = requireUsername === 'true' || requireUsername === '1';
      }

      const verifyMethod = searchParams.get('verify_method');
      if (verifyMethod) {
        urlConfig.register!.verifyMethod = verifyMethod as any;
      }

      const confirmPassword = searchParams.get('confirm_password');
      if (confirmPassword !== null) {
        urlConfig.register!.confirmPassword = confirmPassword === 'true' || confirmPassword === '1';
      }

      const requireName = searchParams.get('require_name');
      if (requireName !== null) {
        urlConfig.register!.requireName = requireName === 'true' || requireName === '1';
      }
    }

    // 验证配置合法性
    return validateConfig(urlConfig as AuthConfig);
  }, [searchParams, page]);

  return config;
}

/**
 * 验证配置合法性
 */
function validateConfig(config: AuthConfig): AuthConfig {
  // 登录配置验证
  if (config.login.methods.length === 0) {
    console.warn('⚠️ 至少需要一种登录方式，回退到默认配置');
    config.login.methods = DEFAULT_CONFIG.login.methods;
  }

  if (!config.login.methods.includes(config.login.defaultMethod)) {
    console.warn(`⚠️ 默认登录方式 "${config.login.defaultMethod}" 未启用，自动选择第一个`);
    config.login.defaultMethod = config.login.methods[0];
  }

  // 注册配置验证
  if (!['email', 'phone', 'both'].includes(config.register.verifyMethod)) {
    console.warn('⚠️ 无效的验证方式，回退到邮箱验证');
    config.register.verifyMethod = 'email';
  }

  return config;
}
```

#### 2. 更新 LoginForm 组件

**文件**: `web/src/components/LoginForm/index.tsx`

```typescript
import { useAuthConfig } from '../../hooks/useAuthConfig';

export const LoginForm: React.FC = () => {
  // 获取配置
  const authConfig = useAuthConfig('login');
  const { methods, enableSocial, defaultMethod } = authConfig.login;

  // 设置默认 tab
  const [activeTab, setActiveTab] = useState(defaultMethod);

  // 渲染 Tabs
  const tabItems = useMemo(() => {
    const items = [];

    if (methods.includes('password')) {
      items.push({
        key: 'password',
        label: '密码登录',
        children: <PasswordLoginTab />,
      });
    }

    if (methods.includes('phone')) {
      items.push({
        key: 'phone',
        label: '手机验证码',
        children: <PhoneCodeLoginTab />,
      });
    }

    if (methods.includes('email')) {
      items.push({
        key: 'email',
        label: '邮箱验证码',
        children: <EmailCodeLoginTab />,
      });
    }

    return items;
  }, [methods]);

  return (
    <div>
      <Tabs
        activeKey={activeTab}
        onChange={setActiveTab}
        items={tabItems}
      />

      {/* 社交登录 */}
      {enableSocial && (
        <div className="mt-4">
          <Divider>或使用以下方式登录</Divider>
          <SocialLogin />
        </div>
      )}
    </div>
  );
};
```

#### 3. 更新 RegisterForm 组件

**文件**: `web/src/components/RegisterForm/index.tsx`

```typescript
import { useAuthConfig } from '../../hooks/useAuthConfig';

export const RegisterForm: React.FC = () => {
  const authConfig = useAuthConfig('register');
  const { requireUsername, verifyMethod, confirmPassword, requireName } = authConfig.register;

  const [form] = Form.useForm();

  // 表单提交处理
  const handleSubmit = async (values: any) => {
    // 如果不需要确认密码，自动填充
    if (!confirmPassword) {
      values.password_confirm = values.password;
    }

    // ... 其他提交逻辑
  };

  return (
    <Form form={form} onFinish={handleSubmit}>
      {/* 用户名（可选） */}
      {requireUsername && (
        <Form.Item
          name="username"
          label="用户名"
          rules={[{ required: true, message: '请输入用户名' }]}
        >
          <Input placeholder="请输入用户名" />
        </Form.Item>
      )}

      {/* 验证方式选择 */}
      {verifyMethod === 'both' ? (
        <Radio.Group onChange={(e) => setVerifyMethod(e.target.value)}>
          <Radio value="email">邮箱验证</Radio>
          <Radio value="phone">手机验证</Radio>
        </Radio.Group>
      ) : null}

      {/* 邮箱或手机字段 */}
      {(verifyMethod === 'email' || verifyMethod === 'both') && (
        <Form.Item
          name="email"
          label="邮箱"
          rules={[{ required: true, type: 'email' }]}
        >
          <Input placeholder="请输入邮箱" />
        </Form.Item>
      )}

      {(verifyMethod === 'phone' || verifyMethod === 'both') && (
        <Form.Item
          name="phone"
          label="手机号"
          rules={[{ required: true }]}
        >
          <Input placeholder="请输入手机号" />
        </Form.Item>
      )}

      {/* 密码 */}
      <Form.Item
        name="password"
        label="密码"
        rules={[{ required: true, min: 8 }]}
      >
        <Input.Password placeholder="至少8位字符" />
      </Form.Item>

      {/* 确认密码（可选） */}
      {confirmPassword && (
        <Form.Item
          name="password_confirm"
          label="确认密码"
          dependencies={['password']}
          rules={[
            { required: true },
            ({ getFieldValue }) => ({
              validator(_, value) {
                if (!value || getFieldValue('password') === value) {
                  return Promise.resolve();
                }
                return Promise.reject(new Error('两次密码不一致'));
              },
            }),
          ]}
        >
          <Input.Password placeholder="再次输入密码" />
        </Form.Item>
      )}

      {/* 姓名（可选） */}
      {requireName && (
        <>
          <Form.Item name={['name', 'first']} label="名">
            <Input placeholder="请输入名" />
          </Form.Item>
          <Form.Item name={['name', 'last']} label="姓">
            <Input placeholder="请输入姓" />
          </Form.Item>
        </>
      )}

      <Form.Item>
        <Button type="primary" htmlType="submit" block loading={submitting}>
          注册
        </Button>
      </Form.Item>
    </Form>
  );
};
```

---

## 使用示例

### Synnovator 集成示例

#### 场景 1: 简化登录（仅手机验证码）

**Synnovator 前端代码**:

```javascript
// src/services/auth.js
export function redirectToLogin() {
  const returnUrl = window.location.href;
  const oneAuthUrl = 'http://localhost:8081/login';

  const params = new URLSearchParams({
    login_methods: 'phone',           // 仅手机验证码
    enable_social: 'false',           // 不显示社交登录
    return_to: returnUrl,
  });

  window.location.href = `${oneAuthUrl}?${params}`;
}
```

#### 场景 2: 简化注册（邮箱+密码，无确认）

**Synnovator 前端代码**:

```javascript
// src/services/auth.js
export function redirectToRegister() {
  const returnUrl = window.location.href;
  const oneAuthUrl = 'http://localhost:8081/register';

  const params = new URLSearchParams({
    verify_method: 'email',           // 邮箱验证
    confirm_password: 'false',        // 不需要确认密码
    require_username: 'false',        // 不需要用户名
    require_name: 'false',            // 不需要姓名
    return_to: returnUrl,
  });

  window.location.href = `${oneAuthUrl}?${params}`;
}
```

#### 场景 3: 完整注册（企业用户）

**Synnovator 企业版代码**:

```javascript
// src/services/auth-enterprise.js
export function redirectToEnterpriseRegister() {
  const returnUrl = window.location.href;
  const oneAuthUrl = 'http://localhost:8081/register';

  const params = new URLSearchParams({
    require_username: 'true',         // 需要用户名
    verify_method: 'both',            // 邮箱和手机都支持
    confirm_password: 'true',         // 需要确认密码
    require_name: 'true',             // 需要姓名
    return_to: returnUrl,
  });

  window.location.href = `${oneAuthUrl}?${params}`;
}
```

---

## 安全考虑

### 1. 参数验证

- ✅ 所有布尔参数严格校验 `true`/`false`/`1`/`0`
- ✅ 枚举参数使用白名单验证
- ✅ 无效参数回退到默认值，记录警告日志

### 2. 必填约束

- ⚠️ 登录页至少启用一种登录方式
- ⚠️ 注册页必须有验证方式（邮箱或手机）
- ⚠️ 违反约束时显示友好错误提示

### 3. CSRF 保护

- ✅ 所有表单提交使用 Kratos CSRF Token
- ✅ URL 参数仅控制 UI 显示，不影响后端验证逻辑

### 4. XSS 防护

- ✅ 所有 URL 参数经过严格清理和转义
- ✅ 使用 React 的自动转义机制

---

## 实施计划

### Phase 1: 基础功能（预计 3-5 天）

- [ ] 创建 `useAuthConfig` Hook
- [ ] 更新 `LoginForm` 支持动态配置
- [ ] 更新 `RegisterForm` 支持动态配置
- [ ] 单元测试和集成测试

### Phase 2: 文档和示例（预计 1-2 天）

- [ ] 更新 API_DOCUMENTATION.md
- [ ] 创建 Synnovator 集成示例
- [ ] 编写开发者指南

### Phase 3: 高级功能（可选，预计 2-3 天）

- [ ] 支持 Hydra Client Metadata 配置
- [ ] 配置管理后台界面
- [ ] 配置导入/导出功能

---

## 兼容性保证

### 向后兼容

- ✅ 不提供任何 URL 参数时，保持当前默认行为
- ✅ 已有的 `return_to`、`login_challenge`、`mode` 参数继续有效
- ✅ 现有业务系统无需修改代码

### 渐进式迁移

业务系统可以逐步采用新参数：

```javascript
// 阶段 1: 继续使用默认配置（无变化）
window.location.href = 'http://localhost:8081/login?return_to=...';

// 阶段 2: 添加部分自定义参数
window.location.href = 'http://localhost:8081/login?login_methods=phone&return_to=...';

// 阶段 3: 完全自定义
window.location.href = 'http://localhost:8081/login?login_methods=phone&enable_social=false&return_to=...';
```

---

## 附录

### A. 完整参数对照表

| 参数名 | 页面 | 类型 | 默认值 | 说明 |
|--------|------|------|--------|------|
| `login_methods` | 登录 | string | `password,phone,email` | 启用的登录方式 |
| `enable_social` | 登录 | boolean | `true` | 是否显示社交登录 |
| `default_method` | 登录 | string | `password` | 默认选中的登录方式 |
| `require_username` | 注册 | boolean | `false` | 是否显示用户名字段 |
| `verify_method` | 注册 | enum | `email` | 验证方式（email/phone/both） |
| `confirm_password` | 注册 | boolean | `true` | 是否需要确认密码 |
| `require_name` | 注册 | boolean | `false` | 是否显示姓名字段 |

### B. 完整 URL 示例

```bash
# 登录页 - 最小化配置（仅密码登录）
http://localhost:8081/login?login_methods=password&enable_social=false

# 登录页 - 最大化配置（所有方式）
http://localhost:8081/login?login_methods=password,phone,email&enable_social=true&default_method=phone

# 注册页 - 最小化配置（仅邮箱+密码）
http://localhost:8081/register?verify_method=email&confirm_password=false

# 注册页 - 最大化配置（完整字段）
http://localhost:8081/register?require_username=true&verify_method=both&confirm_password=true&require_name=true

# 完整 OAuth2 流程
http://localhost:8081/login?login_challenge=abc123&login_methods=phone&enable_social=false&return_to=http://localhost:3000/callback
```

---

**维护团队**: OneAuth Team @ H2OS Labs
**文档版本**: v1.0.0
**最后更新**: 2026-01-07
