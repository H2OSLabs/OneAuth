# 手机号统一处理规范

## 规则

所有手机号处理必须使用 libphonenumber 系列库，禁止手写正则或字符串拼接。

- 存储格式：**E.164**（如 `+8613800138000`）
- 验证：使用 `validatePhone` / `ValidatePhoneNumber`
- 格式化：输入后立即调用 `normalizePhone` / `NormalizePhoneNumber`
- 显示：用 `formatPhoneNational` 或 `formatPhoneInternational`
- 默认区域：`CN`（中国），可传参切换

## 前端（TypeScript）

库：`libphonenumber-js`

入口文件：`web/src/utils/validation.ts`

```typescript
import { normalizePhone, validatePhone, formatPhoneNational, formatPhoneInternational } from '@/utils/validation';

// 验证
validatePhone('13800138000')          // true
validatePhone('138001')               // false

// 格式化为 E.164（存储/提交用）
normalizePhone('13800138000')         // '+8613800138000'
normalizePhone('008613800138000')     // '+8613800138000'
normalizePhone('+1-650-253-0000')     // '+16502530000'

// 显示格式
formatPhoneNational('+8613800138000') // '138 0013 8000'
formatPhoneInternational('+8613800138000') // '+86 138 0013 8000'

// 表单验证规则（Ant Design）
<Form.Item name="phone" rules={[
  { required: true, message: '请输入手机号' },
  { validator: (_, value) =>
      !value || validatePhone(value) ? Promise.resolve() : Promise.reject('手机号格式不正确') },
]}>
  <Input placeholder="13800138000" />
</Form.Item>
```

## 后端（Go）

库：`github.com/nyaruka/phonenumbers`

入口文件：`internal/kratos/client.go`

```go
import "one-auth/internal/kratos"

// 验证
kratos.ValidatePhoneNumber("13800138000")           // true
kratos.ValidatePhoneNumberWithRegion("07911123456", "GB") // true

// 格式化为 E.164
kratos.NormalizePhoneNumber("13800138000")           // "+8613800138000"
kratos.NormalizePhoneNumberWithRegion("07911123456", "GB") // "+447911123456"

// 判断输入是否为手机号（排除邮箱等）
kratos.IsLikelyPhone("13800138000")                 // true
kratos.IsLikelyPhone("user@example.com")            // false
```

## 禁止的写法

```typescript
// ❌ 手写正则验证
{ pattern: /^\+?[1-9]\d{10,14}$/, message: '手机号格式不正确' }

// ❌ 手动拼接区号
if (phone.length === 11) phone = '+86' + phone;

// ❌ 手写 isPhone 判断
const isPhone = /^\+?[0-9]{7,15}$/.test(identifier);
```
