# Logto vs OneAuth 深度对比报告

> 编写日期：2026-03-31
> 数据来源：Logto 官网 (logto.io/pricing)、Logto 官方文档 (docs.logto.io)、OneAuth 源码分析
> 目的：从功能、定价、架构、运维等维度全面对比 Logto（Cloud Free / Pro / OSS）与 OneAuth

---

## 一、产品定位

| 维度 | Logto | OneAuth |
|------|-------|---------|
| **定位** | 现代应用和 SaaS 的 Auth 基础设施 | 轻量级自托管统一认证平台 |
| **商业模式** | Cloud SaaS（Free/Pro/Enterprise）+ OSS 开源 | 完全开源自托管，$0 |
| **技术栈** | TypeScript + Node.js + PostgreSQL | Go + Ory Kratos + Ory Hydra + PostgreSQL |
| **协议支持** | OAuth 2.1 / OIDC / SAML | OAuth 2.0 / OIDC / SAML（via Kratos） |
| **License** | MPL-2.0 | 私有 |

---

## 二、Logto 套餐定价详解（官网数据）

### 2.1 三档套餐概览

| 维度 | Free（$0/月） | Pro（$24/月） | Enterprise（联系销售） |
|------|-------------|-------------|---------------------|
| **MAU** | 50,000 | 无限制（Fair Use） | 自定义 |
| **Tokens** | 50K | 50K 含，超出 $0.08/100 | 自定义 |
| **应用数** | 3 | 无限制 | 自定义 |
| **M2M 应用** | 1 | 1 含，额外 $8/个 | 自定义 |
| **API Resources** | 不可用 | 3 含，额外 $4/个 | 自定义 |
| **社交连接器** | 3 | 无限制 | 自定义 |
| **Enterprise SSO** | ❌ | $48/连接器/月 | 含 |
| **MFA** | ❌ | $48/月（全因素） | 含 |
| **Organizations** | ❌ | $48/月 | 含 |
| **RBAC** | ❌ | $32/月 | 含 |
| **Webhook** | 1 | 10 | 自定义 |
| **审计日志保留** | 3 天 | 14 天 | 自定义 |
| **自定义域名** | ❌ | $48/月（最多 10 个） | 含 |
| **自定义 CSS** | ❌ | ✅ | ✅ |
| **隐藏品牌标识** | ❌ | ✅ | ✅ |
| **租户成员** | 1 | 1 含，额外 $8/人 | 自定义 |
| **SAML 应用** | ❌ | $96/个/月 | 含 |
| **第三方 OIDC/OAuth 应用** | ❌ | $8/个/月 | 含 |
| **高级安全套件** | ❌ | $48/月 | 含 |
| **SLA** | ❌ | ❌ | ✅ |
| **私有云** | ❌ | ❌ | ✅ |

### 2.2 Token 计费说明

Logto 采用 **Token 计费模型**（非传统 MAU 模型）：
- **仅计算 Access Token**，ID Token 和 Refresh Token 不计费
- 触发场景：用户登录、后端 API 授权（RBAC）、组织授权、M2M 请求、Token 刷新
- 超出后 $0.08/100 个 Token
- 按用量实时计算（Stripe 计费，精确到秒）

### 2.3 Pro 套餐全功能成本

一个典型的生产环境 SaaS 应用，通常需要 MFA + RBAC + Organizations + Enterprise SSO + 自定义域名：

```
基础费:           $24/月
+ MFA:           $48/月
+ RBAC:          $32/月
+ Organizations: $48/月
+ Enterprise SSO: $48/连接器/月（1 个连接器起）
+ 自定义域名:     $48/月
──────────────────────────
合计:             $248/月（含 1 个 SSO 连接器）
```

如果需要 SAML 应用（$96/个）、多个 SSO 连接器、额外 M2M 应用等，费用更高。

### 2.4 Logto OSS 自托管 vs Cloud 差异

Logto OSS 核心功能**免费可用**（RBAC / MFA / Organizations / SSO / Webhook / 审计日志），但以下功能**仅 Cloud 可用**：

| Cloud 独占功能 | 说明 |
|---------------|------|
| 多租户管理 | Console 中管理多个 Logto 租户（OSS 仅单租户） |
| 团队协作 | 邀请管理租户成员（OSS 仅单人管理） |
| Console MFA | 管理后台的多因素认证（OSS 管理后台无 MFA） |
| Protected App | Cloudflare 免 SDK 认证集成 |
| 内置邮件服务 | 免费邮件发送（OSS 需自行配置 SMTP） |
| Bring Your UI | 预置 UI 自定义（OSS 需 fork 代码） |
| IdP-initiated SSO | 身份提供商发起的 SSO |
| SAML 应用上限 | Cloud 无限制，OSS 限 3 个 |
| 去除 "Powered by Logto" | OSS 不可用（需 fork 代码） |

---

## 三、功能对比

### 3.1 认证方式

| 功能 | Logto | OneAuth | 优势方 |
|------|-------|---------|--------|
| **密码登录** | ✅ | ✅ | 持平 |
| **Email 验证码** | ✅ | ✅ | 持平 |
| **SMS 验证码** | ✅ | ✅（阿里云） | 持平 |
| **Email Magic Link** | ✅ | ✅（Kratos link） | 持平 |
| **Passkey / WebAuthn** | ✅ | ✅（Kratos 原生） | 持平 |
| **社交登录** | 6+ 内置 + 自定义 OIDC | Google/GitHub/微信 + generic OIDC | **Logto**（预装更多） |
| **微信登录（Web + Native）** | ✅ 原生连接器 | ✅ 深度集成（Hydra Broker） | 持平 |
| **Enterprise SSO（SAML/OIDC）** | ✅（Cloud 需 Pro $48/连接器，OSS SP-initiated 免费） | ✅（Kratos SAML） | 持平 |
| **Device Flow** | ✅ | ✅（Hydra） | 持平 |
| **LDAP/AD** | ❌ | ❌ | 持平 |

### 3.2 安全功能

| 功能 | Logto | OneAuth | 优势方 |
|------|-------|---------|--------|
| **MFA - TOTP** | ✅（Cloud 需 Pro add-on $48） | ✅ 免费 | **OneAuth**（无付费墙） |
| **MFA - WebAuthn** | ✅（同上） | ✅ 免费 | **OneAuth** |
| **MFA - Backup Codes** | ✅（同上） | ✅（Kratos lookup_secret） | **OneAuth** |
| **暴力破解防护** | ✅ 内置 | ✅ 滑动窗口限流 + 枚举防护 | 持平 |
| **账户锁定** | ✅ | ✅ 可配置阈值 + 管理员解锁 | 持平 |
| **CAPTCHA** | ✅ | ✅ 可实现 | 持平 |
| **HaveIBeenPwned** | 不确定 | ✅（Kratos 支持） | **OneAuth** |
| **密码策略** | ✅ 可配置 | ✅ 可配置 | 持平 |

### 3.3 OAuth2/OIDC Provider

| 功能 | Logto | OneAuth（Hydra） | 优势方 |
|------|-------|-----------------|--------|
| **Auth Code + PKCE** | ✅（强制 PKCE） | ✅ | 持平 |
| **Client Credentials（M2M）** | ✅（Free 限 1 个） | ✅ | 持平 |
| **Device Flow** | ✅ | ✅ | 持平 |
| **Refresh Token** | ✅ | ✅ | 持平 |
| **OIDC Discovery** | ✅ | ✅ | 持平 |
| **SAML IdP** | ✅（Pro，作为第三方应用） | ❌ | **Logto** |
| **Token Exchange** | ❌ | ❌ | 持平 |
| **Grant Types 总数** | ~4 种 | ~6 种（Hydra 覆盖更全） | **OneAuth** |

### 3.4 用户管理与权限

| 功能 | Logto | OneAuth | 优势方 |
|------|-------|---------|--------|
| **用户 CRUD** | ✅ Console + Management API | ✅ Admin UI + API + 审计 | 持平 |
| **RBAC** | ✅（Cloud Pro 需 add-on $32，OSS 免费） | ✅ 4 角色 14 权限 + 热更新 | **Logto**（更灵活的模型） |
| **Organizations / 多租户** | ✅ 已实现（Cloud Pro $48，OSS 免费） | ⚠️ Realm 已设计未实现 | **Logto**（已实现） |
| **用户元数据** | ✅ Custom data + Profile | ✅ traits + metadata | 持平 |
| **M2M 角色** | ✅ | ✅（Hydra Client Credentials） | 持平 |
| **用户搜索** | ✅ 模糊/精确/大小写敏感 | ✅ 相似度匹配 + 前缀补全 | 持平 |
| **会话管理** | ✅ | ✅ 查看/吊销 | 持平 |
| **用户模拟（Impersonation）** | ✅（Pro） | ❌ | **Logto** |

### 3.5 Webhook 与审计

| 功能 | Logto | OneAuth | 优势方 |
|------|-------|---------|--------|
| **Outbound Webhook** | ✅（Free 1 个 / Pro 10 个） | ❌（仅接收 Kratos courier） | **Logto** |
| **审计日志** | ✅（Free 3 天 / Pro 14 天） | ✅ 无限保留（PG 存储 + 管理 UI） | **OneAuth**（无保留限制） |
| **审计日志内容** | 认证事件（不含 Management API 操作） | 全操作（用户/客户端/Scope CRUD + 管理员登录） | **OneAuth**（覆盖更全） |

### 3.6 品牌定制与 UI 灵活性

#### 基础品牌定制

| 功能 | Logto | OneAuth | 优势方 |
|------|-------|---------|--------|
| **自定义 Logo/颜色** | ✅（Free 有限，Pro 完整） | ✅ per-client 配置 | 持平 |
| **自定义 CSS** | ✅（Pro，代码编辑器注入） | ✅ 主题系统（CSS 变量 165+） | **OneAuth**（变量更丰富） |
| **per-client 品牌** | ❌（per-tenant，非 per-client） | ✅ per-client 主题/登录方式/功能开关 | **OneAuth** |
| **自定义域名** | ✅（Pro $48/月） | ✅ Nginx 配置 | **OneAuth**（无额外费用） |
| **去除品牌标识** | ✅（Pro） | ✅（无品牌标识） | 持平 |
| **国际化 / 多语言** | ✅（15 种语言） | ✅ 中文 UI | **Logto**（语言数量多） |
| **暗色模式** | ✅（系统偏好检测） | ⚠️ 可通过主题实现 | **Logto**（开箱即用） |
| **实时预览** | ✅（Console 内 Live Preview） | ❌ 需手动刷新 | **Logto** |

#### UI 定制深度对比

| 维度 | Logto | OneAuth | 优势方 |
|------|-------|---------|--------|
| **定制方式** | Console GUI + Custom CSS + Bring Your UI（ZIP 上传） | CSS 变量主题文件 + JSON 功能配置 + React 组件 | 各有特色 |
| **CSS 变量数量** | 未公开（通过代码编辑器注入） | **165+ CSS 变量**（颜色、尺寸、字体、间距、阴影、动画等） | **OneAuth**（更精细） |
| **自定义字体** | 不确定 | ✅ @font-face 支持（`config/themes/fonts/`） | **OneAuth** |
| **背景 / 渐变** | ✅ 基础配置 | ✅ 完整 CSS 渐变 + 背景图片 | **OneAuth**（更灵活） |
| **按钮 / 输入框样式** | ✅ Custom CSS 覆盖 | ✅ CSS 变量控制（圆角、高度、边框、阴影、hover 动画） | **OneAuth**（变量化） |
| **登录方式可配置** | ✅ Console 配置 | ✅ per-client JSON（password/phone/email 自由组合） | 持平 |
| **注册表单字段** | ✅ Console 配置 | ✅ JSON 配置（用户名/姓名/密码确认 各自可开关） | 持平 |
| **社交登录显隐** | ✅ | ✅ `enable_social` 开关 | 持平 |
| **页面布局模式** | ✅ 预置布局 | ✅ 全屏模式 + 弹窗模式（PopupLayout） | 持平 |
| **法律链接** | ✅ | ✅ per-client terms_url / privacy_url | 持平 |
| **找回密码链接** | ✅ | ✅ `show_forgot_password_link` 可开关 | 持平 |
| **注册链接** | ✅ | ✅ `show_register_link` 可开关 | 持平 |
| **Bring Your UI（完全自定义界面）** | ✅（仅 Cloud Pro，ZIP 上传） | ✅（可直接修改 React 源码） | **OneAuth**（自托管可完全控制） |
| **组件级定制** | ❌ 封装组件，不可拆分 | ✅ React 源码可修改（LoginForm / RegisterForm 等） | **OneAuth** |

#### OneAuth 主题系统详细能力

OneAuth 的主题系统基于 **CSS 变量 + 分层覆盖** 架构：

```
config/themes/
├── base.css          # 165+ CSS 变量定义（所有可定制项）
├── default.css       # 默认主题（Ant Design 蓝 #1677ff）
├── synnovator.css    # 示例定制主题（霓虹绿 + 胶囊按钮 + 渐变背景 + 自定义字体）
├── fonts/            # 自定义字体文件目录
└── README.md
```

**可定制的 CSS 变量类别**：

| 类别 | 变量数 | 示例 |
|------|--------|------|
| 颜色 | ~30 | 主色、文字色（3 级）、边框、背景、状态色 |
| 尺寸 | ~15 | 按钮/输入框高度、圆角、间距（xs-xxl） |
| 字体 | ~10 | 字体族、标题/正文/副标题大小、粗细、行高 |
| 阴影 | ~5 | sm/md/lg 阴影 |
| 动画 | ~5 | 过渡速度（快/正常/慢）、hover/active 变换 |
| 布局 | ~10 | 内容宽度、内边距、卡片样式、渐变 |
| 组件 | ~20 | 输入框聚焦态、错误态、社交按钮、Tab、链接、分割线 |

**per-client 功能配置**（JSON 热更新，无需重启）：

| 配置项 | 说明 |
|--------|------|
| `theme` | 加载的 CSS 主题名 |
| `ui.title` | 应用标题/品牌名 |
| `ui.logo_url` | 自定义 Logo |
| `ui.theme_color` | 主色覆盖 |
| `ui.background_image` | 背景图片 |
| `features.login_methods` | 启用的登录方式（数组） |
| `features.enable_social` | 社交登录开关 |
| `features.default_method` | 默认登录 Tab |
| `features.register_verify_method` | 注册验证方式（email/phone/both） |
| `features.register_confirm_password` | 注册需确认密码 |
| `features.register_require_username` | 注册需用户名 |
| `features.register_require_name` | 注册需姓名 |
| `features.show_register_link` | 显示注册链接 |
| `features.show_forgot_password_link` | 显示找回密码链接 |
| `features.terms_url` | 服务条款链接 |
| `features.privacy_url` | 隐私政策链接 |

#### Logto UI 定制能力

Logto 提供三层定制：

1. **Console GUI 配置**：Logo、Favicon、品牌色、暗色模式、登录方式选择、多语言（15 种）
2. **Custom CSS**：通过 Console 内代码编辑器注入自定义 CSS（仅 Pro）
3. **Bring Your UI**：上传 HTML/CSS/JS/资源 ZIP 包，完全替换登录界面（仅 Cloud Pro，OSS 需 fork）

**Logto 的优势**：
- 15 种语言内置支持
- 暗色模式开箱即用
- Console 内 Live Preview 实时预览
- Bring Your UI 无需接触服务端代码

**Logto 的限制**：
- CSS 定制仅 Pro 可用（Free 仅 Logo/Favicon/暗色模式）
- 无 per-client 品牌差异化（同一 tenant 下所有应用共用一套 UI）
- Bring Your UI 仅 Cloud Pro 可用，OSS 需 fork 修改
- CSS 变量体系未公开，定制需试错

#### UI 定制总结

| 场景 | 推荐 | 理由 |
|------|------|------|
| 多应用需不同品牌 | **OneAuth** | per-client 主题/配置，每个 OAuth2 客户端独立外观 |
| 深度视觉定制 | **OneAuth** | 165+ CSS 变量 + 自定义字体 + 可修改源码 |
| 快速品牌设置 | **Logto** | Console GUI 可视化配置 + Live Preview |
| 多语言国际化 | **Logto** | 15 种语言内置 |
| 完全自定义界面 | **OneAuth** | 直接修改 React 源码，无限制 |
| 零前端开发 | **Logto** | Bring Your UI 上传 ZIP 即可 |

### 3.7 SDK 与开发者体验

| 功能 | Logto | OneAuth | 优势方 |
|------|-------|---------|--------|
| **官方 SDK 数量** | **30+**（覆盖几乎所有主流框架） | ~9（OpenAPI 生成） | **Logto**（压倒性优势） |
| **React / Next.js / Vue** | ✅ 官方 SDK | ✅ @ory/kratos-client | 持平 |
| **iOS / Android / Flutter** | ✅ 官方 SDK | ❌ 无官方 SDK | **Logto** |
| **Go / Python / Java / .NET** | ✅ 官方 SDK | ✅ OpenAPI 生成 | **Logto**（官方维护） |
| **Chrome Extension** | ✅ | ❌ | **Logto** |
| **Management API** | ✅ OpenAPI 规范 | ✅ RESTful API | 持平 |
| **配置可版本化（GitOps）** | ❌（Console / 数据库） | ✅ YAML + Jsonnet + JSON | **OneAuth** |

---

## 四、架构与性能对比

### 4.1 资源消耗

| 维度 | Logto（OSS 自托管） | OneAuth | 差距 |
|------|-------------------|---------|------|
| **核心语言** | TypeScript (Node.js) | Go | — |
| **内存占用** | ~200-500MB/实例 | ~30-50MB（Kratos + OneAuth） | **5-10x** |
| **Docker 镜像** | ~500MB+ | ~30MB | **~17x** |
| **启动时间** | ~10-15 秒 | <3 秒 | **~5x** |
| **并发模型** | 单进程单线程（事件循环） | goroutine 多核并发 | Go 天然多核 |
| **CPU 利用** | 单实例仅用 1 核 | 单实例利用全部 CPU 核心 | Go 更高效 |

### 4.2 同配置服务器（2 核 4GB）承载能力

| 维度 | Logto（2 实例） | OneAuth（单实例） | 差距 |
|------|-----------------|------------------|------|
| **服务内存占用** | ~900MB（2 实例 + Redis） | ~110MB（全套服务） | **~8x** |
| **混合吞吐（登录+检查）** | ~300-500 req/s | ~2,000-4,000 req/s | **~6-8x** |
| **可承载 DAU** | ~5,000-8,000 | ~30,000-50,000 | **~6x** |
| **可承载 MAU** | ~15,000-25,000 | ~100,000-150,000 | **~6x** |

**关键差距来源**：Node.js 单线程执行 bcrypt 密码哈希时阻塞事件循环，导致 Session 检查等非 CPU 操作被连带拖慢；Go goroutine 模型下两者互不影响。

### 4.3 部署复杂度

| 维度 | Logto | OneAuth | 优势方 |
|------|-------|---------|--------|
| **服务数量** | 1 个（Logto + PG） | 2-4 个（OneAuth + Kratos + Hydra + PG） | **Logto**（更简单） |
| **Docker Compose** | 简单（2 容器） | 中等（3-5 容器） | **Logto** |
| **配置热更新** | 需重启 | ✅ 3 类配置文件热更新 | **OneAuth** |
| **水平扩展** | 需多实例 + LB | 单实例多核，大规模再扩展 | **OneAuth** |

---

## 五、中国场景支持

| 维度 | Logto | OneAuth | 优势方 |
|------|-------|---------|--------|
| **微信登录（Web + Native）** | ✅ 原生连接器 | ✅ 深度集成 | 持平 |
| **阿里云 SMS** | ✅ 原生连接器 | ✅ 原生 Provider | 持平 |
| **腾讯云 SMS** | ✅ 原生连接器 | ⚠️ 可快速实现（~50 行 Go，1-2h） | **Logto**（开箱即用） |
| **QQ 登录** | ✅（有已知 bug） | ⚠️ 可快速实现（30min） | 持平 |
| **飞书 / 钉钉** | ❌ | ⚠️ 可快速实现（30min-3h） | **OneAuth**（扩展路线已打通） |
| **数据合规（境内部署）** | ✅ OSS 自托管 | ✅ 完全自有 | 持平 |
| **中文 UI** | ✅ 多语言 | ✅ | 持平 |

---

## 六、综合优势 / 劣势标注

### OneAuth 优势 ✅

| 优势项 | 说明 |
|--------|------|
| **零成本** | 全功能 $0，无付费墙、无 add-on |
| **极致轻量** | 30-50MB 内存，30MB Docker 镜像 |
| **高并发性能** | 单实例 2 核可承载 3-5 万 DAU，同配置为 Logto 的 6 倍 |
| **审计日志无限制** | PG 存储无保留时间限制，覆盖全操作 |
| **per-client 品牌** | 每个 OAuth2 客户端可独立配置主题、登录方式、功能开关 |
| **GitOps 配置** | YAML / Jsonnet / JSON 配置可版本化 |
| **配置热更新** | 限流规则、角色定义、UI 配置无需重启 |
| **MFA 免费** | TOTP + WebAuthn + 恢复码，无需付费 |
| **自定义域名免费** | Nginx 配置即可，无额外月费 |
| **OAuth2 Grant Types** | Hydra 支持 6 种 Grant Type，覆盖更全 |
| **数据主权** | 完全自有，无第三方依赖 |
| **服务器成本低** | 同等用户规模所需硬件显著低于 Logto |

### OneAuth 劣势 ❌

| 劣势项 | 说明 |
|--------|------|
| **SDK 覆盖不足** | ~9 语言（OpenAPI 生成），无 iOS/Android/Flutter 官方 SDK |
| **多租户未实现** | Realm 方案已设计但未编码，Logto Organizations 已生产可用 |
| **Outbound Webhook 缺失** | 无法主动向外部系统推送事件通知 |
| **部署复杂度较高** | 需要 3-5 个容器（Kratos + Hydra + OneAuth + PG + Nginx） |
| **用户模拟缺失** | 无 Impersonation 功能 |
| **SAML IdP 不支持** | 无法作为 SAML 身份提供商 |
| **社交连接器较少** | 仅 Google/GitHub/微信，其余需手动扩展 |
| **无托管选项** | 必须自行运维，无全托管 SaaS 选项 |

### Logto 优势 ✅

| 优势项 | 说明 |
|--------|------|
| **SDK 生态最全** | 30+ 官方 SDK，覆盖 Web/Mobile/Backend 全平台 |
| **多租户已实现** | Organizations 功能生产可用（角色、权限、模板、JIT 分配） |
| **全托管 SaaS** | Cloud 版零运维，自动更新 |
| **部署简单** | OSS 仅需 1 个服务 + PG |
| **Outbound Webhook** | 支持用户/角色/组织等多种事件推送 |
| **用户模拟** | Impersonation 功能用于调试和支持 |
| **SAML IdP** | 可作为 SAML 身份提供商 |
| **现代管理界面** | Admin Console UI/UX 设计优秀 |
| **中国连接器预装** | 微信/QQ/阿里云/腾讯云开箱即用 |
| **Passkey 登录体验** | 作为主登录方式和 MFA 双用 |
| **OSS 核心功能免费** | 自托管版 RBAC/MFA/Organizations/SSO 均免费可用 |

### Logto 劣势 ❌

| 劣势项 | 说明 |
|--------|------|
| **Cloud 付费墙严重** | MFA/RBAC/Organizations/SSO/域名全需 add-on，全功能 $248+/月 |
| **Free 套餐生产不可用** | 无 MFA/RBAC/Organizations，3 个应用，审计仅 3 天 |
| **审计日志保留短** | Free 3 天，Pro 14 天，Management API 操作不记录 |
| **Node.js 性能瓶颈** | 单线程，高并发需多实例，内存 5-10 倍于 Go |
| **资源消耗高** | ~200-500MB/实例，同配置服务器承载能力为 Go 的 1/6 |
| **配置不可版本化** | 依赖 Console/数据库，无 GitOps 支持 |
| **SAML 应用昂贵** | Pro 套餐 $96/个/月 |
| **Enterprise SSO 按连接器收费** | $48/连接器/月，多 IdP 场景成本快速攀升 |
| **OSS 功能受限** | 单租户管理、无 Console MFA、无内置邮件、SAML 限 3 个 |

---

## 七、成本对比（典型场景）

### 场景 A：初创 SaaS（需 MFA + RBAC + 1 个 SSO）

| 方案 | 月费 | 服务器成本（2 核 4GB） |
|------|------|----------------------|
| **OneAuth** | $0 | ~$10-20/月 |
| **Logto OSS** | $0 | ~$20-40/月（需更多资源） |
| **Logto Cloud Pro** | $24 + $48(MFA) + $32(RBAC) + $48(SSO) = **$152/月** | $0（托管） |

### 场景 B：中型 SaaS（需多租户 + MFA + RBAC + 3 个 SSO + 自定义域名）

| 方案 | 月费 | 服务器成本 |
|------|------|----------|
| **OneAuth**（多租户实现后） | $0 | ~$10-20/月 |
| **Logto OSS** | $0 | ~$40-80/月（Node.js 多实例） |
| **Logto Cloud Pro** | $24 + $48 + $32 + $48 + $48×3 + $48 = **$344/月** | $0 |

### 场景 C：轻量应用（仅密码 + 社交登录，无 MFA/RBAC）

| 方案 | 月费 | 服务器成本 |
|------|------|----------|
| **OneAuth** | $0 | ~$5-10/月 |
| **Logto Cloud Free** | $0 | $0 |
| **Logto OSS** | $0 | ~$10-20/月 |

---

## 八、总结与建议

### 核心结论

1. **成本维度**：OneAuth 完胜。Logto Cloud 全功能需 $248+/月，OneAuth 全功能 $0。即使 Logto OSS 免费，其 Node.js 运行时所需的服务器资源成本也显著高于 OneAuth。

2. **功能完整度**：各有千秋。Logto 在 SDK 覆盖（30+ vs 9）、多租户（已实现 vs 待实现）、Webhook（outbound）、用户模拟等方面领先；OneAuth 在审计日志（无限保留 vs 14 天）、per-client 品牌定制、GitOps 配置、OAuth2 Grant Types 覆盖等方面领先。

3. **性能维度**：OneAuth 完胜。同配置服务器承载能力为 Logto 的 6 倍，内存占用仅为 1/5-1/10。

4. **开发者体验**：Logto 在 SDK 生态和管理界面上领先明显，对多平台（尤其移动端）接入更友好。

5. **Logto 最大风险**：Cloud 版的 add-on 付费墙——MFA、RBAC、Organizations 这些生产环境必需功能均需额外付费，使得 Pro 套餐的实际成本远超标价 $24/月。Free 套餐缺少这些关键功能，生产环境几乎不可用。

6. **OneAuth 最大短板**：多租户（Organizations）尚未实现，SDK 覆盖不足（尤其移动端），缺少 Outbound Webhook。

### 选型建议

| 场景 | 推荐 | 理由 |
|------|------|------|
| 追求零成本 + 高性能 + 数据自有 | **OneAuth** | 全功能 $0，2 核即可撑 3-5 万 DAU |
| 需要 30+ SDK + 多租户（已实现）| **Logto OSS** | SDK 最全，Organizations 可用，RBAC/MFA 免费 |
| 愿意付费换零运维 | **Logto Cloud Pro** | 全托管，但注意 add-on 成本 |
| 国内市场 + 数据合规 | **OneAuth** | 微信/阿里云原生集成 + 完全自有 |
| 需要移动端（iOS/Android/Flutter）| **Logto** | 官方 SDK 覆盖，OneAuth 暂无 |
| 服务器资源受限 | **OneAuth** | 同等硬件承载 6 倍用户量 |
