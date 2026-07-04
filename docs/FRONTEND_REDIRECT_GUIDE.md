# 前端重定向功能指南 (Frontend Redirect Guide)

本文档介绍了如何在 OneAuth 统一登录系统中实现“登录/注册后自动跳转回原页面”的功能。

## 功能概述

当用户在前端应用中触发登录或注册操作时，你可以通过 URL 参数 `return_to` 指定用户完成认证后应跳转回的页面地址。

支持的页面：
- **登录页**: `/login`
- **注册页**: `/register`

## 使用方法

只需在访问 OneAuth 页面时，在 URL 中添加 `return_to` 查询参数即可。

**参数说明**:
- 键名: `return_to`
- 值: 完整的目前页面 URL (建议进行 URL 编码)

### URL 格式示例

```
http://localhost:8081/login?return_to=http://localhost:5173/dashboard
```

## 代码示例

### 1. 重定向到登录页

在你的前端应用中，当检测到用户未登录时，使用以下代码跳转：

```javascript
// 获取当前页面 URL 作为返回地址
const currentUrl = window.location.href;

// 构造 OneAuth 登录地址 (假设 OneAuth 运行在 localhost:8081)
const oneAuthUrl = 'http://localhost:8081/login';

// 跳转并携带 return_to 参数
// 注意：建议使用 encodeURIComponent 处理 URL，防止特殊字符引起解析错误
window.location.href = `${oneAuthUrl}?return_to=${encodeURIComponent(currentUrl)}`;
```

### 2. 在 React Router 中使用

如果你在应用内部有类似“去登录”的按钮：

```tsx
const handleLoginClick = () => {
  const returnTo = window.location.href;
  window.location.href = `http://localhost:8081/login?return_to=${encodeURIComponent(returnTo)}`;
};
```

## 交互流程

1. **用户点击登录**: 前端构造带 `return_to` 的 URL 并跳转到 OneAuth。
2. **用户操作**: 用户在 OneAuth 完成登录或注册。
    - 注意：如果用户在登录页点击“注册账号”，`return_to` 参数会自动传递给注册页，注册成功后依然能跳转回来。
3. **自动跳转**: 认证成功后，OneAuth 会自动将浏览器重定向回 `return_to` 指定的地址。

## 注意事项

1. **参数编码**: 始终建议对 `return_to` 的值进行 `encodeURIComponent` 编码，特别是当返回地址中包含查询参数时（例如 `?page=1&sort=desc`）。
2. **跨域支持**: `return_to` 支持跨域跳转（例如从 `localhost:8081` 跳转回 `localhost:5173`）。
3. **安全性**: 请确保 `return_to` 的地址是可信的，虽然 OneAuth 后端会有白名单校验（视配置而定），但前端也应确保不传递恶意链接。
