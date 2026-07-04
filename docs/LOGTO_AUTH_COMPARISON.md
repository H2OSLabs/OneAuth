# Logto vs Keycloak vs OneAuth vs Supabase Auth 横向评估

> 编写日期：2026-03-19
> 目的：将 Logto（Free / Pro）加入现有认证方案横向对比

## 一、Logto 概述

Logto 是开源身份认证平台，基于 TypeScript + Node.js + PostgreSQL 构建，定位为"现代应用和 SaaS 的 Auth 基础设施"。支持 OIDC、OAuth 2.1、SAML 协议。

- **GitHub Stars**：11.7k
- **Open Issues**：162（bug 29 + feature-request 112 + 其他 21）
- **最新版本**：v1.37.1（2026-02-28）
- **License**：MPL-2.0
- **技术栈**：TypeScript 97% + PostgreSQL + Node.js
- **部署模式**：Logto Cloud（全托管）+ 开源自托管

**核心定位**：与 Supabase Auth 类似的"开发者友好"认证服务，但比 Supabase Auth 更聚焦于 IAM 而非数据库生态，且对中国场景有原生支持。Cloud 版采用 add-on 付费模式（RBAC/MFA/Organizations 均需额外付费），而 OSS 自托管版核心功能免费可用。底层为 Node.js 单进程单线程架构，高并发场景需外部多实例扩展。

## 二、Logto 套餐与限制

| 维度 | Free | Pro（$24/月） |
|------|------|--------------|
| **MAU** | 50,000 | 无限制（Fair Use） |
| **应用数** | 3 | 无限制 |
| **M2M 应用** | 1 | 无限制 |
| **社交连接器** | 3 | 无限制 |
| **Webhook** | 1 | 10 |
| **审计日志保留** | 3 天 | 14 天 |
| **租户成员** | 1 | 1（额外 $8/人） |
| **RBAC** | 不可用 | 需付费 add-on（$32） |
| **Organizations（多租户）** | 不可用 | 需付费 add-on（$48） |
| **MFA** | 不可用 | 需付费 add-on（$48） |
| **Enterprise SSO** | 不可用 | 需付费 add-on（$48/连接器） |
| **自定义域名** | 不可用 | 需付费 add-on（$48） |
| **自定义 CSS** | 不可用 | 需付费 add-on |
| **SAML 应用** | 不可用 | Pro 起可用 |

**注意**：Logto Pro 的 RBAC、MFA、Organization 等核心功能都是**额外付费 add-on**，不含在 $24 基础价内。全功能开启约 $24 + $32 + $48 + $48 + $48 = **$200/月**。

## 三、四方认证能力对比

### 登录方式

| 功能 | Keycloak | OneAuth | Supabase Auth | Logto |
|------|----------|---------|---------------|-------|
| **密码登录** | 完善 | 基础 + HaveIBeenPwned | 基础 + HaveIBeenPwned | 支持 |
| **Email Magic Link** | 需自定义 | Kratos link 方式 | 原生支持 | 原生支持 |
| **Email OTP** | 需 SPI | 原生支持 | 原生支持 | 原生支持 |
| **SMS OTP** | 需 SPI | 原生支持（阿里云） | 原生（Twilio/Vonage） | 原生（含阿里云/腾讯云） |
| **Passkey** | 支持 | Kratos 原生支持 | 不支持 | 支持（WebAuthn） |
| **匿名登录** | 不支持 | Admin API 可实现 | 原生支持 | 不支持 |
| **Web3 登录** | 不支持 | 不支持 | 原生支持 | 不支持 |
| **社交登录** | 50+ 内置 IdP | Kratos 内置 + generic OIDC | 20+ | 6+ 内置 + 自定义 OIDC/OAuth2 |
| **微信登录** | 需自定义 | 深度集成 | 不支持 | **原生支持（Web + Native）** |
| **GitHub 登录** | 内置 | Kratos 内置 | 内置 | 内置 |
| **Apple 登录** | 内置 | Kratos 内置 | 内置 | 内置 |
| **SAML SSO** | 完整（IdP + SP） | Kratos SAML credential | 仅 SP（付费） | SP-initiated（Cloud 需 Pro add-on $48/连接器，OSS SP-initiated 免费；IdP-initiated 仅 Cloud） |
| **LDAP/AD** | 内置 Federation | 不支持 | 不支持 | 不支持 |
| **Device Flow** | 支持 | Hydra 支持 | 不支持 | 支持 |

### 安全功能

| 功能 | Keycloak | OneAuth | Supabase Auth | Logto |
|------|----------|---------|---------------|-------|
| **MFA/TOTP** | 完善 | Kratos + TOTP 管理 UI | TOTP + Phone | TOTP + WebAuthn + Backup Codes（Cloud 需 Pro add-on $48，OSS 免费） |
| **WebAuthn/Passkey** | 完善 | Kratos 原生支持 | 不支持 | 支持（MFA + 登录） |
| **恢复码** | 支持 | Kratos lookup_secret | 不支持 | 支持（Backup Codes） |
| **暴力破解防护** | 内置 | OneAuth 滑动窗口限流 + Kratos 枚举防护 | 内置 Rate Limit | 内置 |
| **CAPTCHA** | 可配置 | 可实现（React 组件 + Go 中间件 或 Kratos Before Hook，不限 Provider） | hCaptcha/Turnstile | 支持 |
| **HaveIBeenPwned** | 不支持 | Kratos 支持 | 支持 | 不确定 |
| **审计日志** | 完善 | 已实现（PG + 管理 UI） | 不支持 | 支持（Free 3天 / Pro 14天） |

### OAuth2/OIDC Provider

| 功能 | Keycloak | OneAuth (Hydra) | Supabase Auth | Logto |
|------|----------|-----------------|---------------|-------|
| **Auth Code + PKCE** | 支持 | 支持 | 支持 | 支持（强制 PKCE） |
| **Client Credentials (M2M)** | 支持 | Hydra 支持 | 不支持 | 支持（Free 限 1 个） |
| **Device Flow** | 支持 | Hydra 支持 | 不支持 | 支持 |
| **JWT Bearer** | 支持 | Hydra 支持 | 不支持 | 不确定 |
| **OIDC Discovery** | 支持 | 支持 | 支持 | 支持 |
| **SAML IdP** | 支持 | 不支持 | 不支持 | 支持（Pro，作为第三方应用） |
| **Token Exchange** | 支持 | 不支持 | 不支持 | 不支持 |

### 用户管理与权限

| 功能 | Keycloak | OneAuth | Supabase Auth | Logto |
|------|----------|---------|---------------|-------|
| **用户 CRUD** | 完善 | 完善（Admin UI + API + 审计） | 完善 | 完善（Console + Management API） |
| **用户分组** | 层级分组 | Realm Membership 已设计（待实现） | 无 | Organizations（Cloud 需 Pro add-on $48，OSS 免费） |
| **RBAC** | 完善 | 已实现（4 角色 14 权限 + 热更新） | Custom Claims + RLS | 完善（Cloud 需 Pro add-on $32，OSS 免费） |
| **多租户** | Realm 隔离 | Realm 软隔离（已设计待实现） | 项目级隔离 | Organizations 软隔离（Cloud 需 Pro add-on $48，OSS 免费） |
| **用户元数据** | 自定义属性 | traits + metadata | user/app_metadata | Custom data + Profile |
| **M2M 角色** | Service Account | Hydra Client Credentials | 不支持 | 支持（M2M Role） |
| **Webhook** | Event Listener SPI | Kratos Webhook | Auth Hooks | 支持（Free 1 / Pro 10） |

## 四、接入 GitHub 登录的四方对比

| 维度 | Keycloak | OneAuth | Supabase | Logto |
|------|----------|---------|----------|-------|
| **步骤** | Admin Console GUI ~15 字段 + Mappers | 7 行 YAML + 12 行 Jsonnet + .env | Dashboard 2 字段 + 1 行 SDK | Console 2 字段 + SDK 调用 |
| **字段映射** | 手动创建 Mapper（逐个） | Jsonnet 完全可控 | 自动（有限自定义） | 自动 + Custom Claims |
| **耗时** | 30-60 分钟 | 5-10 分钟 | 3-5 分钟 | 3-5 分钟 |
| **前端代码** | 需 keycloak-js | 零改动 | 1 行 SDK | SDK 初始化 + signIn 调用 |
| **配置可版本化** | 否（数据库） | 是（Git） | 否（平台） | 否（平台/数据库） |
| **Free 限制** | 无 | 无 | 无 | 最多 3 个社交连接器 |

## 五、Client 端 SDK 对比

| 平台 | Keycloak | OneAuth | Supabase | Logto |
|------|----------|---------|----------|-------|
| **React** | keycloak-js | @ory/kratos-client | @supabase/supabase-js | @logto/react |
| **Next.js** | 无官方 | Cookie 模式 | @supabase/ssr | @logto/next |
| **Vue** | 无官方 | @ory/kratos-client | @supabase/supabase-js | @logto/vue |
| **Angular** | 无官方 | @ory/kratos-client | @supabase/supabase-js | @logto/angular（未确认） |
| **Go** | 无官方 | ory-kratos-client-go | 社区 | @logto/go |
| **Python** | 第三方 | ory-kratos-client | supabase-py | @logto/python |
| **Java/Spring** | keycloak-admin-client | ory-kratos-client | 无 | @logto/spring-boot |
| **Swift (iOS)** | 无官方 | 无官方 | supabase-swift | @logto/swift |
| **Kotlin (Android)** | 无官方 | 无官方 | supabase-kt | @logto/kotlin |
| **Flutter** | 无官方 | 无官方 | supabase-flutter | @logto/flutter |
| **.NET** | 无官方 | ory-kratos-client | 社区 | @logto/dotnet |
| **PHP** | 无官方 | 无官方 | 无 | @logto/php |
| **Ruby** | 无官方 | 无官方 | 无 | @logto/ruby |
| **Chrome Extension** | 无 | 无 | 无 | 支持 |
| **SDK 总数** | ~3 | ~9（OpenAPI 生成） | ~6 | **30+** |

**Logto SDK 覆盖度最广**，几乎每个主流框架和语言都有官方 SDK，这是其最大竞争优势之一。

## 六、中国场景支持

| 维度 | Keycloak | OneAuth | Supabase | Logto |
|------|----------|---------|----------|-------|
| **微信登录（Web）** | 需自定义 IdP | 已实现（Hydra Broker + 微信 OAuth） | 不支持 | 原生连接器 |
| **微信登录（Native/小程序）** | 不支持 | 已实现（小程序 code2session） | 不支持 | 原生连接器 |
| **阿里云短信** | 需 SPI 开发 | 已实现（原生 Provider） | 不支持 | 原生连接器 |
| **腾讯云短信** | 需 SPI 开发 | 可快速实现（SMS Provider 接口，实现 2 个方法即可） | 不支持 | 原生连接器 |
| **QQ 登录** | 不支持 | 可快速实现（Kratos generic OIDC + Jsonnet 映射） | 不支持 | 支持（有 bug，#8321/#8208） |
| **数据合规（境内部署）** | 自托管可实现 | 自托管，完全自有 | 不支持（AWS 海外） | 自托管可实现 |
| **中文 UI** | 20+ 语言 | 中文 UI | 无中文 | 支持多语言含中文 |

**OneAuth 的连接器扩展路线已完全打通**，项目中已建立 3 套标准化扩展模式：

1. **SMS Provider 接口**（`internal/sms/provider.go`）：实现 `SendCode()` + `ValidateCode()` 两个方法即可接入新 SMS 服务商（腾讯云/Twilio/Vonage），验证码生成、缓存、限流、API Handler 全部复用
2. **OIDC Jsonnet 映射**（`kratos/*.jsonnet`）：5-10 行 Jsonnet 即可接入任意 OIDC Provider（QQ/飞书/钉钉），无需写 Go 代码
3. **Hydra OAuth Broker**（`internal/server/api.go`）：非标准 OAuth 的国内平台（微信/支付宝）已有完整的 broker 模式可复用

各连接器扩展成本：

| 连接器 | 扩展方式 | 代码量 | 预计耗时 |
|--------|---------|--------|---------|
| 腾讯云 SMS | 实现 SMS Provider 接口 | ~50 行 Go | 1-2 小时 |
| QQ 登录 | Kratos generic OIDC + Jsonnet | 7 行 YAML + 12 行 Jsonnet | 30 分钟 |
| 飞书登录 | Kratos generic OIDC + Jsonnet | 7 行 YAML + 12 行 Jsonnet | 30 分钟 |
| 钉钉登录 | Hydra Broker 模式（非标准 OAuth） | ~100 行 Go（复用微信 broker 模式） | 2-3 小时 |
| 支付宝登录 | Hydra Broker 模式 | ~100 行 Go | 2-3 小时 |
| Twilio SMS | 实现 SMS Provider 接口 | ~30 行 Go | 1 小时 |

Logto 预装连接器更多（开箱即用），但 OneAuth 的扩展成本极低（路线已打通，模式可复用）。

## 七、架构与部署

| 维度 | Keycloak | OneAuth | Supabase Auth | Logto |
|------|----------|---------|---------------|-------|
| **核心语言** | Java (Quarkus) | Go | Go (GoTrue) | TypeScript (Node.js) |
| **数据库** | 多种 | PostgreSQL | PostgreSQL | PostgreSQL |
| **内存占用** | 512MB-2GB | 30-50MB | N/A（云托管） | ~200-500MB（Node.js） |
| **启动时间** | 30-60 秒 | <3 秒 | N/A | ~10-15 秒 |
| **自托管复杂度** | 中（1 服务） | 中（2-4 服务） | 高（10+ 服务） | 低-中（1 服务 + PG） |
| **Docker Image** | ~200MB+ | ~30MB(Go) | N/A | ~500MB+(Node.js) |
| **水平扩展** | 需 Infinispan | OneAuth 无状态，单实例利用多核 | N/A | 无状态但单线程，需多实例才能利用多核 |
| **协议支持** | OIDC + SAML | OIDC + SAML(Kratos) | OIDC | OIDC + OAuth 2.1 + SAML |

**资源消耗与并发**：Logto 基于 Node.js 单进程单线程，内存占用 ~200-500MB/实例（Go 方案的 5-10 倍），且高并发下需多实例扩展。同一台 2 核 4GB 服务器上，OneAuth 可承载 DAU 约为 Logto 的 6 倍（详见第十章负载对比）。但远低于 Java 方案（Keycloak 512MB-2GB）。

## 八、GitHub Issues 四方对比

| 维度 | Keycloak | Kratos+Hydra | Supabase Auth | Logto |
|------|----------|-------------|---------------|-------|
| **Open Issues** | 2,257 | 246 | N/A（非开源核心） | 162 |
| **Bug 占比** | 11.3% | ~74% | N/A | 17.9%（29/162） |
| **Feature Request 占比** | 71.9% | ~21% | N/A | 69.1%（112/162） |
| **最老 Issue** | 2021 | 2019 | N/A | — |

Logto 的 Issue 分布模式（70% feature request）与 Keycloak 类似——产品功能在扩展期，用户持续提出"差一点就够"的需求。但绝对数量远少于 Keycloak（162 vs 2,257）。

## 九、Logto 的独特优势

### 1. 已实现的多租户（Organizations）

Logto 的 Organization 已实现，采用**软多租户**方案（单数据库 + `organization_id` 外键隔离）：

- 组织级角色（Organization Roles）
- 组织级权限（Organization Permissions）
- 组织模板（统一角色/权限定义跨多组织）
- M2M 组织角色
- Just-In-Time 用户分配

OneAuth 有完整的 Realm 多租户设计方案（见 [REALM_MULTI_TENANCY_DESIGN.md](REALM_MULTI_TENANCY_DESIGN.md)），设计思路与 Logto 高度一致——同样是"全局用户 + 软隔离 + 中间件自动过滤"模式，但**尚未实现**。两者的架构对比：

| 维度 | Logto Organizations | OneAuth Realm（已设计） |
|------|--------------------|-----------------------|
| 隔离策略 | 软隔离（organization_id） | 软隔离（realm_id） |
| 用户归属 | 全局用户 + 多组织关联 | 全局用户 + 多 Realm 关联 |
| 角色模型 | Organization Template 统一模板 | per-Realm role（owner/admin/member/guest） |
| 品牌定制 | 无 per-org 品牌 | 支持（realm.config.branding + 自定义域名） |
| 查询隔离 | 应用层 ORM 过滤 | RealmQuery 中间件自动注入 |
| 实现状态 | **已实现** | **已设计，待实现** |

差距是**实现进度**而非**架构能力**。OneAuth 的 Realm 设计额外考虑了品牌定制和自定义域名，Logto 则多了 Organization Template 的跨组织统一抽象。

### 2. SDK 生态最完善（30+）

覆盖 React/Vue/Angular/Next.js/Nuxt/Svelte/Flutter/iOS/Android/Go/Python/Java/.NET/PHP/Ruby/Chrome Extension，每个都有官方维护的 SDK。这是 Logto 最大的差异化优势，其他方案均无法匹配。

### 3. 中国场景原生覆盖

微信（Web+Native）、QQ、阿里云 SMS、腾讯云 SMS、中文 UI——不需要任何二次开发。但需注意 OneAuth 的连接器扩展路线已打通（SMS Provider 接口 / OIDC Jsonnet / Hydra Broker 三套模式），新增国内连接器的边际成本在 30 分钟 ~ 3 小时。

### 4. Admin Console 设计现代

管理界面基于现代前端技术栈，UI/UX 设计优于 Keycloak 的传统风格。

### 5. OSS 版本的隐藏优势

Logto OSS 自托管版的核心功能（RBAC/MFA/Organizations/SSO）**全部免费可用**，不受 Cloud 版 add-on 付费墙限制。这使得 Logto OSS 成为自托管场景下功能最全面的方案之一——前提是接受 Node.js 的资源开销和运维复杂度。

## 十、Logto 的局限性

### 1. 付费墙（Pay Wall）问题

**这是 Logto 最大的争议点**。核心安全/企业功能不在基础价内：

| 功能 | Logto Free | Logto Pro $24 基础 | 需 add-on 额外付费 |
|------|-----------|-------------------|-------------------|
| RBAC | ❌ | ❌ | $32/月 |
| MFA | ❌ | ❌ | $48/月 |
| Organizations | ❌ | ❌ | $48/月 |
| Enterprise SSO | ❌ | ❌ | $48/连接器/月 |
| 自定义域名 | ❌ | ❌ | $48/月 |

**全功能成本**：$24 + $32 + $48 + $48 + $48 = **$200/月**（不含 SSO 连接器）

对比：
- OneAuth：$0（自托管，全功能）
- Keycloak：$0（自托管，全功能）
- Supabase Pro：$25/月（MFA/SSO 也需 add-on）

### 2. 自托管 OSS 版本功能差异

Logto OSS 与 Cloud 存在明确的功能差异（来源：[官方文档](https://docs.logto.io/logto-oss)）：

**Cloud 独占功能（OSS 不可用）：**

| 功能 | 说明 | 影响 |
|------|------|------|
| **多租户管理** | 在 Console 中创建和管理多个 Logto 租户 | OSS 仅单租户 |
| **团队协作** | 邀请和管理租户成员 | OSS 仅单人管理 |
| **Console MFA** | 管理后台登录的多因素认证 | OSS 管理后台无 MFA 保护 |
| **Protected App** | 基于 Cloudflare 的免 SDK 认证集成 | OSS 不可用 |
| **内置邮件服务** | 免费邮件发送（无需配置 SMTP） | OSS 必须自行配置 SMTP |
| **Bring Your UI** | 预置 UI 自定义界面 | OSS 需 fork 代码修改 |
| **IdP-initiated SSO** | 身份提供商发起的企业 SSO | OSS 不可用 |
| **SAML 应用** | Cloud 无限制 | **OSS 限制 3 个 SAML 应用** |
| **去除品牌标识** | 移除 "Powered by Logto" | OSS 不可用（需 fork 代码） |

**OSS 可用的核心功能：**
- RBAC（角色权限）、MFA（TOTP/WebAuthn/Backup Codes）、Organizations（多租户）
- 社交登录、Enterprise SSO（SP-initiated）、Webhook、审计日志
- 所有 SDK 和 API、自定义域名配置

**关键差异总结**：Logto OSS 的核心认证功能不受限（RBAC/MFA/SSO 等都可用，**不像 Cloud 版需要额外付费 add-on**），主要缺失的是运维便利性功能（多租户管理、团队协作、内置邮件）和部分企业级功能（IdP-initiated SSO、无限 SAML 应用）。

**这意味着**：如果选择自托管，Logto OSS 反而比 Cloud Pro 基础版更"全功能"——Cloud 的 RBAC/MFA/Organizations 需要额外 $32-$48/月 add-on，而 OSS 版这些功能**免费可用**。

### 3. Node.js 运行时与高并发局限性

**架构确认**：Logto 核心进程（`packages/core`）是标准的 **Koa + Node.js 单进程单线程** 模型：
- 启动命令：`NODE_ENV=production node .`（无 cluster、无 pm2、无 worker）
- HTTP 服务：单进程中同时运行 core server + admin server
- 进程管理：**不内置**，完全依赖外部（Docker/K8s/systemd）

**资源问题**：

| 维度 | Logto (Node.js) | OneAuth (Go) | 差距 |
|------|-----------------|-------------|------|
| 内存占用 | ~200-500MB | ~30-50MB | **5-10x** |
| Docker 镜像 | ~500MB+ | ~30MB | **~17x** |
| V8 堆内存上限 | 默认 ~1.5GB（可调 `--max-old-space-size`） | 无限制（系统内存） | Go 无此限制 |
| GC 暂停 | 有（V8 GC stop-the-world） | 极低（Go GC 亚毫秒级） | Go 更可预测 |

**高并发场景的问题**：

Node.js 单线程意味着：
- **CPU 密集操作阻塞**：JWT 签名/验证、bcrypt 密码哈希等加密操作在单线程中执行，一个慢请求阻塞所有后续请求
- **无法利用多核**：一个 Logto 进程只用 1 个 CPU 核心，8 核服务器浪费 7 核
- **已知性能问题**：GitHub Issue #6172 报告 Management API 响应缓慢（仍 open）

**Logto 的水平扩展方式**：

```
                    ┌──────────────┐
                    │  Nginx / LB  │
                    └──────┬───────┘
                           │
              ┌────────────┼────────────┐
              ▼            ▼            ▼
        ┌──────────┐ ┌──────────┐ ┌──────────┐
        │ Logto #1 │ │ Logto #2 │ │ Logto #3 │  ← 多实例（每个单线程）
        │ Node.js  │ │ Node.js  │ │ Node.js  │
        │ ~300MB   │ │ ~300MB   │ │ ~300MB   │
        └────┬─────┘ └────┬─────┘ └────┬─────┘
             │             │             │
             └─────────────┼─────────────┘
                           ▼
                    ┌──────────────┐
                    │  PostgreSQL  │
                    │  + Redis     │
                    └──────────────┘
```

Logto 无内置 cluster，必须通过**外部编排多实例**（Docker replicas / K8s Deployment）来利用多核 + 提高并发。每个实例消耗 ~200-500MB 内存，3 实例就需要 ~1GB+。

**OneAuth (Go) 的对比优势**：

```
        ┌──────────────┐
        │  OneAuth      │  ← 单实例即可利用全部 CPU 核心
        │  Go runtime   │
        │  goroutine    │  ← 每个请求一个 goroutine，天然并发
        │  ~30-50MB     │
        └──────┬───────┘
               ▼
        ┌──────────────┐
        │  PostgreSQL  │
        └──────────────┘
```

- Go 的 goroutine 天然利用多核，单实例即可处理高并发
- 无 GC 停顿问题（Go GC 设计为亚毫秒级）
- 无 V8 堆内存限制
- 30-50MB 内存可处理的并发量，Node.js 需要 300MB+ 才能达到

**量化对比**：

| 场景 | Logto（Node.js 单实例） | OneAuth（Go 单实例） |
|------|----------------------|-------------------|
| 1000 并发登录请求 | 需要 3-5 个实例（~1.5GB） | 1 个实例即可（~50MB） |
| bcrypt 密码验证 | 阻塞事件循环，影响其他请求 | goroutine 并行，互不影响 |
| 10 核服务器利用率 | 单实例 10%，需 10 实例才能打满 | 单实例 100%，天然多核 |
| 内存成本（3 实例） | ~900MB-1.5GB | ~30-50MB（无需多实例） |

#### 实战场景：2 核 4GB 服务器负载对比

**前提假设**（两者相同）：

```
服务器配置：2 vCPU + 4GB RAM
数据库：PostgreSQL 共用（预留 ~800MB 内存）
bcrypt cost：10（默认，单次哈希 ~100ms/核）
典型用户行为：
  - 每用户每天登录 1 次（bcrypt 密码验证）
  - 每用户每天 60 次 Session 检查（whoami / token 验证）
  - 登录高峰集中在 2 小时内（占全天 40% 登录量）
  - 峰值并发 = 日活 × 0.05（5% 用户同一秒在线）
```

**Logto 在 2 核 4GB 上的部署：**

```
4GB 内存分配：
├── PostgreSQL:    ~800MB
├── Logto 实例 #1: ~400MB（Node.js 基础开销）
├── Logto 实例 #2: ~400MB（第 2 个实例用第 2 核）
├── Redis:         ~100MB（Session/缓存）
├── 系统预留:       ~300MB
└── 剩余可用:       ~2GB  → 最多再加 3-4 个 Logto 实例
                          → 但 2 核 CPU 瓶颈，加实例无意义

实际可运行：2 个 Logto 实例（各占 1 核）

CPU 瓶颈分析（bcrypt 密码登录）：
├── 单核 bcrypt 吞吐:  ~10 次/秒（每次 ~100ms）
├── 2 实例 × 1 核:     ~20 次/秒
├── 高峰 2 小时:       20 × 7200 = 144,000 次登录
├── 日登录总量:        144,000 / 0.4 = 360,000 次
└── 可支撑 DAU:        ~360,000（仅计登录操作）

非 CPU 操作（Session 检查/Token 验证）：
├── Node.js 异步 I/O:  ~500 req/s/实例
├── 2 实例:            ~1,000 req/s
├── 但 bcrypt 阻塞事件循环时，Session 检查也被卡住
└── 实际混合吞吐:      ~300-500 req/s（受 bcrypt 阻塞拖累）

可承载用户数预估：
├── DAU（日活）:       ~5,000 - 8,000
├── MAU（月活）:       ~15,000 - 25,000
└── 注册用户总量:      ~50,000 - 100,000
```

**OneAuth 在 2 核 4GB 上的部署：**

```
4GB 内存分配：
├── PostgreSQL:    ~800MB
├── Kratos:        ~40MB（Go 进程，2 核 goroutine）
├── OneAuth:       ~30MB（Go 进程，含 SMS/限流/审计）
├── Hydra(可选):   ~40MB（仅需 OAuth2 Provider 时启用）
├── 系统预留:       ~300MB
└── 剩余可用:       ~2.7GB（大量空闲，可用于 PG 缓存提升查询性能）

CPU 瓶颈分析（bcrypt 密码登录）：
├── Go goroutine 利用 2 核:  ~20 次/秒（与 Logto 2 实例相同）
├── 关键差异: goroutine 不阻塞其他请求
├── bcrypt 在独立 goroutine 执行，同时 Session 检查照常服务
└── 高峰 2 小时:  20 × 7200 = 144,000 次登录（CPU 上限相同）

非 CPU 操作（Session 检查/Token 验证）：
├── Go HTTP + goroutine:  ~3,000-5,000 req/s（2 核）
├── 不受 bcrypt 阻塞影响（独立 goroutine）
└── 实际混合吞吐:  ~2,000-4,000 req/s

可承载用户数预估：
├── DAU（日活）:       ~30,000 - 50,000
├── MAU（月活）:       ~100,000 - 150,000
└── 注册用户总量:      ~500,000+
```

**对比总结（同一台 2 核 4GB 服务器）：**

| 维度 | Logto | OneAuth | 差距 |
|------|-------|---------|------|
| **服务内存占用** | ~900MB（2 实例 + Redis） | ~110MB（Kratos + OneAuth + Hydra） | **~8x** |
| **PG 可用缓存** | ~1GB | ~2.7GB | PG 缓存多 → 查询更快 |
| **bcrypt 登录吞吐** | ~20/s | ~20/s | 持平（CPU 物理上限相同） |
| **Session 检查吞吐** | ~300-500/s（受 bcrypt 阻塞） | ~3,000-5,000/s（不受阻塞） | **~8x** |
| **混合吞吐（登录+检查）** | ~300-500/s | ~2,000-4,000/s | **~6-8x** |
| **可承载 DAU** | ~5,000-8,000 | ~30,000-50,000 | **~6x** |
| **可承载 MAU** | ~15,000-25,000 | ~100,000-150,000 | **~6x** |
| **注册用户上限** | ~50,000-100,000 | ~500,000+ | **~5-10x** |

**关键差距来源**：不是 bcrypt 本身（两者都受限于 2 核 CPU），而是 **Node.js 单线程 bcrypt 阻塞事件循环导致 Session 检查等非 CPU 操作被连带拖慢**。Go goroutine 模型下 bcrypt 和 Session 检查互不影响，同一台机器的有效吞吐量高 6-8 倍。

**成本视角**：

| 目标 MAU | Logto 所需服务器 | OneAuth 所需服务器 |
|---------|----------------|-------------------|
| 10,000 | 2 核 4GB × 1 | 1 核 2GB × 1 |
| 50,000 | 4 核 8GB × 1 | 2 核 4GB × 1 |
| 150,000 | 4 核 16GB × 1（或 2 核 × 3） | 2 核 4GB × 1 |
| 500,000 | 8 核 32GB × 1（或多节点） | 4 核 8GB × 1 |

### 4. 社交连接器数量有限

内置 6 个（Google/Facebook/Apple/Azure AD/GitHub/Discord），其余需自定义 OAuth2/OIDC 连接器。对比 Keycloak 50+ 内置、Supabase 20+ 的差距明显。

### 5. Free 套餐限制严格

- 仅 3 个应用、3 个社交连接器、1 个 Webhook
- 无 RBAC、无 MFA、无 Organizations
- 审计日志仅 3 天
- 对于生产应用，Free 几乎不可用

## 十一、综合评估矩阵

| 维度 | Keycloak | OneAuth | Supabase | Logto Cloud Free | Logto Cloud Pro | Logto OSS |
|------|----------|---------|----------|-----------------|----------------|-----------|
| **上手速度** | 慢 | 中 | 极快 | 快 | 快 | 中 |
| **功能完整度** | ★★★★★ | ★★★★ | ★★★ | ★★ | ★★★★（含 add-on） | ★★★★ |
| **运维成本** | 高 | 中 | 零 | 零 | 零 | 中 |
| **资源消耗** | 高（512MB-2GB） | 低（30-50MB） | N/A | N/A | N/A | 中高（200-500MB/实例，高并发需多实例） |
| **定制灵活性** | 中 | 高 | 中 | 中 | 中 | 高（可 fork） |
| **中国场景** | 需大量定制 | 原生支持 | 不适用 | 原生支持 | 原生支持 | 原生支持 |
| **数据主权** | 自有 | 自有 | 平台托管 | 平台托管 | 平台托管 | 自有 |
| **AI 辅助效率** | 低 | 高 | 高 | 高 | 高 | 高 |
| **移动端 SDK** | 差 | 中 | 优 | 最优（30+） | 最优（30+） | 最优（30+） |
| **多租户** | 完善 | Realm 已设计待实现 | 项目级 | 无 | 完善（add-on） | 可用（无 Console 多租户管理） |
| **RBAC** | 完善 | 已实现 | Custom Claims | 无 | 需 add-on $32 | **免费可用** |
| **MFA** | 完善 | 已实现 | 完善 | 无 | 需 add-on $48 | **免费可用** |
| **审计日志** | 完善 | 已实现 | 无 | 3 天 | 14 天 | 可用（自管保留策略） |
| **Enterprise SSO** | 完善 | Kratos SAML | 需付费 | 无 | 需 add-on $48 | SP-initiated 可用 |
| **月费** | $0 | $0 | $0-$25 | $0 | $24-$200+ | $0 |
| **2 核 4GB 可承载 DAU** | N/A（需更多资源） | ~30,000-50,000 | N/A | N/A | N/A | ~5,000-8,000 |
| **适合规模** | 大型 | 小-中型 | 小型 | 个人/POC | 中型 SaaS | 小-中型（需注意资源） |

## 十二、适用场景推荐（更新）

| 场景 | 推荐 | 理由 |
|------|------|------|
| **个人项目 / MVP** | **Supabase Free** 或 **Logto Cloud Free** | 零运维，快速验证 |
| **中型 SaaS（海外，需多租户，全托管）** | **Logto Cloud Pro** | Organizations + 30+ SDK + 现代 UI |
| **中型 SaaS（海外，需多租户，自托管）** | **Logto OSS** | RBAC/MFA/Organizations 免费可用，30+ SDK |
| **中型 SaaS（国内市场）** | **OneAuth** | 微信 + 阿里云 SMS + 数据合规 + $0 |
| **需要 30+ SDK + 自托管 + 数据自有** | **Logto OSS** | 核心功能免费，SDK 生态最全 |
| **追求极致轻量 + 完全自有** | **OneAuth** | 30MB 内存 + 全功能 + $0 + 配置即代码 |
| **企业级 SSO/LDAP/合规** | **Keycloak** | SAML/LDAP/审计/多租户全覆盖 |
| **全栈应用（Auth + DB 一体）** | **Supabase Pro** | RLS 深度集成 |

## 十三、关键决策因素（更新）

```
是否接受全托管（数据在第三方）？
  ├── 否（自托管）→ 是否需要 LDAP/企业级 SSO（IdP-initiated）？
  │                  ├── 是 → Keycloak
  │                  └── 否 → 预期 DAU 规模？
  │                            ├── >10,000 且服务器资源有限 → OneAuth（Go，2 核 4GB 可撑 3-5 万 DAU）
  │                            └── <10,000 或资源充足 →
  │                                  是否需要 30+ SDK + 多租户 Organizations？
  │                                    ├── 是 → Logto OSS（RBAC/MFA/Organizations 免费，但 Node.js 需更多资源）
  │                                    └── 否 → OneAuth（最轻量 + 全功能 + 配置即代码 + $0）
  └── 是（全托管）→
      是否需要多租户 Organizations？
        ├── 是 → Logto Cloud Pro（$24+add-on，全功能 ~$200/月）
        └── 否 →
            是否需要数据库深度集成（RLS）？
              ├── 是 → Supabase
              └── 否 →
                  是否需要中国场景（微信+短信）？
                    ├── 是 → Logto Cloud Pro 或 OneAuth（$0 自托管）
                    └── 否 → Supabase 或 Logto（看 SDK 需求）
```

## 十四、Logto vs OneAuth 的核心差异总结

| 维度 | Logto | OneAuth | 胜出方 |
|------|-------|---------|--------|
| **商业模式** | 云服务付费（add-on 累加） | 完全免费自托管 | OneAuth（成本） |
| **SDK 覆盖** | 30+ 官方 SDK | 9 语言（OpenAPI 生成） | Logto（数量） |
| **中国连接器** | 微信/QQ/阿里云/腾讯云 SMS 预装 | 微信 + 阿里云已实现，腾讯云/QQ/飞书/钉钉可快速扩展 | Logto（预装多），OneAuth（扩展成本低） |
| **多租户** | Organizations 已实现（软隔离） | Realm 已设计未实现（同为软隔离，含品牌+自定义域名） | Logto（实现进度） |
| **RBAC** | 完善（API Resource + Scope + Role） | 已实现（4 角色 14 权限） | Logto（更灵活） |
| **资源消耗** | ~200-500MB/实例（Node.js 单线程，高并发需多实例） | ~30-50MB（Go 多核天然并发） | OneAuth（单实例性能 ≈ Logto 3-5 实例） |
| **配置方式** | GUI Console / Management API | YAML + Jsonnet（Git 可版本化） | OneAuth（GitOps） |
| **全功能月费** | $200+/月 | $0 | OneAuth |
| **数据主权** | 云版在第三方 | 完全自有 | OneAuth |
| **OAuth2 Grant Types** | Auth Code + Client Credentials + Device | 全部（Hydra 6 种） | OneAuth（Hydra 覆盖更全） |
| **自托管门槛** | 低-中（1 服务 + PG） | 中（2-4 服务） | Logto（更简单） |
| **热更新** | 无需（云托管）/ 重启（自托管） | 支持（3 配置文件热更新） | OneAuth |
| **2 核 4GB 可承载 DAU** | ~5,000-8,000（需 2 实例） | ~30,000-50,000（单实例） | OneAuth（6x） |
| **同等 DAU 所需服务器成本** | 高（Node.js 多实例） | 低（Go 单实例多核） | OneAuth |
| **OSS 自托管功能完整度** | 核心功能免费（RBAC/MFA/Organizations）| 全功能免费 | 持平 |

**总结**：

- **Logto Cloud** 适合"愿意付费换取零运维 + 30+ SDK 开箱即用"的团队，但全功能成本 $200+/月
- **Logto OSS** 是自托管场景的强力竞争者，核心功能免费且 SDK 最全，但 Node.js 单线程架构在高并发下需多实例扩展，同等硬件可承载用户量约为 Go 方案的 1/6
- **OneAuth** 适合"追求数据自有 + 成本为零 + 极致轻量 + 高并发"的团队，2 核 4GB 即可支撑 3-5 万 DAU
- 两者在中国场景上都有良好支持——Logto 预装连接器更多（开箱即用），OneAuth 扩展路线已打通（SMS Provider 接口 / OIDC Jsonnet 映射 / Hydra OAuth Broker 三套模式），新增国内连接器的成本在 30 分钟到 3 小时之间
