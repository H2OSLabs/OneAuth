# OneAuth 主题配置指南

本目录包含 OneAuth 的客户端主题 CSS 文件。每个客户端可以使用独立的主题文件来定制登录/注册页面的外观。

## 目录结构

```
config/themes/
├── README.md           # 本说明文档
├── base.css            # 基础变量定义（所有主题共享）
├── default.css         # 默认主题
├── synnovator.css      # Synnovator 客户端主题
└── [客户端名].css      # 其他客户端主题
```

## 快速开始

### 1. 创建新主题

复制 `default.css` 并重命名为你的客户端名称：

```bash
cp default.css my-client.css
```

### 2. 配置客户端使用该主题

编辑 `config/ui-config.json`，添加或修改客户端配置：

```json
{
  "my-client-web": {
    "theme": "my-client",
    "ui": {
      "title": "My Client",
      "logo_url": "https://example.com/logo.png",
      "theme_color": "#FF6B00"
    },
    "features": {
      "login_methods": ["password", "phone"],
      "enable_social": true,
      "default_method": "password"
    }
  }
}
```

### 3. 测试主题

访问登录页面并带上 `client_id` 参数：

```
https://your-domain.com/login?client_id=my-client-web
```

---

## CSS 变量参考

所有可配置的 CSS 变量定义在 `base.css` 中。以下是完整的变量列表：

### 颜色变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `--theme-primary` | `#1677ff` | 主色调，用于按钮、链接 |
| `--theme-primary-hover` | `#4096ff` | 主色悬停状态 |
| `--theme-primary-active` | `#0958d9` | 主色点击状态 |
| `--theme-primary-text` | `#ffffff` | 主色背景上的文字颜色 |
| `--theme-text-primary` | `#000000` | 主要文字颜色 |
| `--theme-text-secondary` | `#666666` | 次要文字颜色 |
| `--theme-text-tertiary` | `#999999` | 辅助文字颜色 |
| `--theme-text-disabled` | `#d9d9d9` | 禁用状态文字 |
| `--theme-text-placeholder` | `#bfbfbf` | 占位符文字 |
| `--theme-border` | `#d9d9d9` | 默认边框颜色 |
| `--theme-border-light` | `#f0f0f0` | 浅色边框 |
| `--theme-border-dark` | `#bfbfbf` | 深色边框 |
| `--theme-bg-primary` | `#ffffff` | 主要背景色 |
| `--theme-bg-secondary` | `#fafafa` | 次要背景色 |
| `--theme-bg-tertiary` | `#f5f5f5` | 页面背景色 |
| `--theme-bg-hover` | `#f5f5f5` | 悬停背景色 |
| `--theme-success` | `#52c41a` | 成功状态色 |
| `--theme-warning` | `#faad14` | 警告状态色 |
| `--theme-error` | `#ff4d4f` | 错误状态色 |
| `--theme-info` | `#1890ff` | 信息状态色 |

### 按钮变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `--theme-button-height` | `40px` | 按钮高度 |
| `--theme-button-height-sm` | `32px` | 小号按钮高度 |
| `--theme-button-height-lg` | `48px` | 大号按钮高度 |
| `--theme-button-radius` | `6px` | 按钮圆角 |
| `--theme-button-padding` | `0 16px` | 按钮内边距 |
| `--theme-button-font-size` | `14px` | 按钮字号 |
| `--theme-button-font-weight` | `500` | 按钮字重 |

### 输入框变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `--theme-input-height` | `40px` | 输入框高度 |
| `--theme-input-height-sm` | `32px` | 小号输入框高度 |
| `--theme-input-height-lg` | `48px` | 大号输入框高度 |
| `--theme-input-radius` | `6px` | 输入框圆角 |
| `--theme-input-padding` | `0 12px` | 输入框内边距 |
| `--theme-input-border-width` | `1px` | 输入框边框宽度 |
| `--theme-input-font-size` | `14px` | 输入框字号 |
| `--theme-input-bg` | `#ffffff` | 输入框背景色 |
| `--theme-input-bg-gradient` | `none` | 输入框渐变背景 |
| `--theme-input-focus-border` | `var(--theme-primary)` | 聚焦时边框颜色 |
| `--theme-input-focus-shadow` | `0 0 0 2px rgba(...)` | 聚焦时阴影 |

### 布局变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `--theme-content-width` | `400px` | 内容区最大宽度 |
| `--theme-content-padding` | `40px 24px` | 内容区内边距 |
| `--theme-card-padding` | `24px` | 卡片内边距 |
| `--theme-card-radius` | `8px` | 卡片圆角 |
| `--theme-layout-bg` | `#f5f5f5` | 页面背景色 |
| `--theme-layout-bg-gradient` | `none` | 页面渐变背景 |
| `--theme-layout-bg-image` | `none` | 页面背景图片 |

### 字体变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `--theme-font-family` | 系统字体栈 | 字体族 |
| `--theme-title-size` | `24px` | 标题字号 |
| `--theme-title-weight` | `600` | 标题字重 |
| `--theme-title-color` | `var(--theme-text-primary)` | 标题颜色 |
| `--theme-title-margin-bottom` | `24px` | 标题下边距 |
| `--theme-subtitle-size` | `14px` | 副标题字号 |
| `--theme-subtitle-color` | `var(--theme-text-secondary)` | 副标题颜色 |
| `--theme-body-size` | `14px` | 正文字号 |
| `--theme-body-line-height` | `1.5715` | 正文行高 |
| `--theme-small-size` | `12px` | 小字字号 |

### 效果变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `--theme-shadow-sm` | `0 2px 4px rgba(...)` | 小阴影 |
| `--theme-shadow-md` | `0 4px 12px rgba(...)` | 中等阴影 |
| `--theme-shadow-lg` | `0 8px 24px rgba(...)` | 大阴影 |
| `--theme-transition-fast` | `all 0.15s ease` | 快速过渡 |
| `--theme-transition-normal` | `all 0.2s ease` | 正常过渡 |
| `--theme-transition-slow` | `all 0.3s ease` | 慢速过渡 |
| `--theme-hover-transform` | `none` | 悬停变换效果 |
| `--theme-active-transform` | `none` | 点击变换效果 |

### 组件特定变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `--theme-social-btn-bg` | `rgba(0,0,0,0.04)` | 社交登录按钮背景 |
| `--theme-social-btn-hover-bg` | `rgba(0,0,0,0.08)` | 社交登录按钮悬停背景 |
| `--theme-social-btn-radius` | `var(--theme-button-radius)` | 社交登录按钮圆角 |
| `--theme-tabs-active-color` | `var(--theme-primary)` | Tab 激活颜色 |
| `--theme-tabs-indicator-color` | `var(--theme-primary)` | Tab 指示器颜色 |
| `--theme-tabs-indicator-height` | `2px` | Tab 指示器高度 |
| `--theme-link-color` | `var(--theme-primary)` | 链接颜色 |
| `--theme-link-hover-color` | `var(--theme-primary-hover)` | 链接悬停颜色 |
| `--theme-divider-color` | `var(--theme-border-light)` | 分割线颜色 |
| `--theme-divider-text-color` | `var(--theme-text-tertiary)` | 分割线文字颜色 |

---

## 主题示例

### 示例 1: 修改主色调

```css
:root {
  --theme-primary: #FF6B00;           /* 橙色主色 */
  --theme-primary-hover: #FF8533;
  --theme-primary-active: #E66000;
}
```

### 示例 2: 胶囊形输入框

```css
:root {
  --theme-input-radius: 148px;        /* 超大圆角 = 胶囊形 */
  --theme-button-radius: 24px;
  --theme-input-border-width: 2px;
}
```

### 示例 3: 渐变背景

```css
:root {
  --theme-layout-bg-gradient: linear-gradient(180deg, #E8F4FF 0%, #FFFFFF 100%);
}

.auth-layout {
  background: var(--theme-layout-bg-gradient);
}
```

### 示例 4: 自定义字体

```css
:root {
  --theme-font-family: 'PingFang SC', 'Microsoft YaHei', sans-serif;
  --theme-title-size: 32px;
  --theme-title-weight: 700;
}
```

### 示例 5: 悬停动画效果

```css
:root {
  --theme-hover-transform: translateY(-2px);
  --theme-shadow-md: 0 4px 12px rgba(255, 107, 0, 0.3);
}

.auth-layout .ant-btn-primary:hover {
  transform: var(--theme-hover-transform);
  box-shadow: var(--theme-shadow-md);
}
```

---

## CSS 选择器说明

主题 CSS 中使用的主要选择器：

| 选择器 | 说明 |
|--------|------|
| `.auth-layout` | 页面整体布局容器 |
| `.auth-content` | 内容区域容器 |
| `.auth-card` | 卡片容器 |
| `.auth-title` | 页面标题 |
| `.auth-subtitle` | 页面副标题 |
| `.auth-layout .ant-btn-primary` | 主按钮 |
| `.auth-layout .ant-btn-default` | 默认按钮 |
| `.auth-layout .ant-input` | 输入框 |
| `.auth-layout .ant-input-affix-wrapper` | 带前后缀的输入框 |
| `.auth-layout .ant-tabs-*` | Tab 组件 |
| `.auth-layout .social-login` | 社交登录区域 |
| `.auth-layout .links-container` | 底部链接区域 |
| `.close-button` | 弹窗关闭按钮 |

---

## 调试技巧

### 1. 浏览器开发者工具

在 Chrome/Firefox 开发者工具中：
1. 打开 Elements 面板
2. 选中要修改的元素
3. 在 Styles 面板中直接修改 CSS 变量值
4. 实时预览效果

### 2. 强制刷新 CSS

主题 CSS 缓存时间为 1 小时。如需强制刷新：
- 硬刷新: `Ctrl + Shift + R` (Windows) / `Cmd + Shift + R` (Mac)
- 或在 URL 后添加时间戳: `/api/public/themes/my-theme.css?t=123`

### 3. 查看加载的主题

在浏览器控制台查看：
```javascript
// 查看当前主题
document.body.getAttribute('data-theme')

// 查看加载的 CSS 文件
document.getElementById('oneauth-client-theme')?.href
```

---

## 常见问题

### Q: 主题没有生效？

1. 检查 `ui-config.json` 中的 `theme` 字段是否正确
2. 检查主题 CSS 文件是否存在于 `config/themes/` 目录
3. 检查浏览器网络面板，确认 CSS 文件加载成功
4. 清除浏览器缓存后重试

### Q: 如何覆盖 Ant Design 样式？

使用 `!important` 确保优先级：
```css
.auth-layout .ant-btn-primary {
  background: #FF6B00 !important;
}
```

### Q: 如何只针对特定客户端添加样式？

使用 `body[data-theme="xxx"]` 选择器：
```css
body[data-theme="synnovator"] .special-element {
  /* 只对 synnovator 主题生效 */
}
```

### Q: 主题文件太大怎么办？

1. 只覆盖需要修改的变量，其他使用默认值
2. 删除不需要的样式规则
3. 使用 CSS 压缩工具

---

## 文件说明

| 文件 | 说明 |
|------|------|
| `base.css` | 基础变量定义，会自动合并到所有主题中 |
| `default.css` | 默认主题，Ant Design 标准风格 |
| `synnovator.css` | Synnovator 主题，荧光绿弹窗风格 |

---

## 更新日志

### 2024-01-14
- 初始版本
- 支持基于 client_id 的主题加载
- 提供 base.css 基础变量
- 提供 default.css 和 synnovator.css 示例主题
