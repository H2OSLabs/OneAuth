# Supabase Auth vs Keycloak vs OneAuth 横向评估

> 编写日期：2026-03-19
> 目的：评估 Supabase Auth（Free / Pro）加入现有 Keycloak 与 OneAuth 的对比体系

## 一、Supabase Auth 概述

Supabase Auth 基于 GoTrue（Go 编写的认证服务），是 Supabase BaaS 平台的认证模块。提供云托管和自托管两种模式。

**核心定位**：面向应用开发者的"开箱即用"认证服务，深度绑定 PostgreSQL + Row Level Security。

## 二、套餐与限制

| 维度 | Free | Pro（$25/月） |
|------|------|--------------|
| **MAU（月活用户）** | 50,000 | 100,000（超出 $0.00325/MAU） |
| **社交登录** | 全部 Provider 可用 | 全部 Provider 可用 |
| **SSO/SAML** | 不可用 | 需额外付费 add-on |
| **MFA（TOTP）** | 可用 | 可用 |
| **MFA（Phone）** | 可用（需自备 SMS Provider） | 可用 |
| **Phone Auth** | 可用（需自备 SMS Provider） | 可用 |
| **Session 管理** | 基础（无超时/单设备控制） | 高级（超时/单设备/Time-box） |
| **Auth Hooks** | 4 个（Before User Created / Custom Token / Send SMS / Send Email） | 同 Free |
| **MFA/Password Hooks** | 不可用 | 不可用（需 Teams/Enterprise） |
| **自定义 SMTP** | 可用 | 可用 |
| **自定义域名** | 不可用 | 可用 |
| **数据库** | 500MB | 8GB |
| **带宽** | 5GB | 250GB |
| **SLA** | 无 | 无（Teams 起才有） |

## 三、认证能力三方对比

### 登录方式

| 功能 | Keycloak | OneAuth (Kratos) | Supabase Auth |
|------|----------|-----------------|---------------|
| **密码登录** | 完善（复杂度策略、历史密码） | 基础（最少 8 位） | 基础 + HaveIBeenPwned 检查 |
| **Email Magic Link** | 需自定义 | Kratos link 方式支持 | 原生支持 |
| **Email OTP** | 需扩展 SPI | 原生支持（Kratos code 方式） | 原生支持 |
| **SMS OTP** | 需扩展 SPI | 原生支持（阿里云 SMS） | 原生支持（Twilio/MessageBird/Vonage） |
| **Passkey 无密码登录** | 支持 | Kratos 原生支持（UI 待完善） | 不支持 |
| **匿名登录** | 不支持 | 可通过 Admin API 创建无凭证 Identity 实现 | 原生支持（signInAnonymously） |
| **Web3 登录** | 不支持 | 不支持 | 原生支持（Solana/Ethereum） |
| **社交登录数量** | 50+ 内置 IdP | Kratos 内置 GitHub/Google/Apple 等 + 任意 generic OIDC | 20+ Provider |
| **GitHub 登录** | 内置 | Kratos 内置 provider + Jsonnet 映射 | 内置，Dashboard 一键开启 |
| **Google 登录** | 内置 | Kratos 内置 provider + Jsonnet 映射 | 内置 |
| **微信登录** | 需自定义 IdP | 深度集成（公众号+小程序，经 Hydra Broker） | 不支持 |
| **Apple 登录** | 内置 | Kratos 内置 provider | 内置 |
| **SAML SSO** | 完整（IdP + SP） | Kratos 支持 SAML credential 类型 | 仅 SP（需付费 add-on） |
| **LDAP/AD** | 内置 Federation | 不支持 | 不支持 |

### 安全功能

| 功能 | Keycloak | OneAuth | Supabase Auth |
|------|----------|---------|---------------|
| **MFA/TOTP** | 完善 | Kratos 原生支持 + OneAuth 已实现 TOTP 管理 UI（设置/启用/禁用） | 完善（TOTP + Phone） |
| **WebAuthn/Passkey** | 完善 | Kratos 原生支持 Passkey 登录 + WebAuthn 二因子 | 不支持 |
| **恢复码 (Lookup Secret)** | 支持 | Kratos 原生支持 lookup_secret | 不支持 |
| **暴力破解防护** | 内置 | Kratos account_enumeration_prevention + OneAuth 滑动窗口限流（6 条规则） | 内置（Rate Limit） |
| **账号锁定** | 内置 | OneAuth 限流中间件（IP 级），无用户级锁定 | 无显式锁定，有频率限制 |
| **CAPTCHA** | 可配置 | 可实现（React 组件 + Go 中间件 或 Kratos Before Hook，支持任意 Provider 含国内极验/腾讯验证码） | 支持（hCaptcha/Turnstile） |
| **Refresh Token 轮换** | 支持 | Hydra 支持 refresh_token grant | 支持（单次使用 + 重用检测） |
| **Password 泄露检测** | 不支持 | Kratos 支持 HaveIBeenPwned 检查 | 支持（HaveIBeenPwned） |

### 会话与 Token

| 功能 | Keycloak | OneAuth | Supabase Auth |
|------|----------|---------|---------------|
| **Token 格式** | JWT（access_token + refresh_token） | Kratos Session（Cookie/Token） | JWT（access_token + refresh_token） |
| **Session 存储** | Infinispan 缓存 + 数据库 | Kratos 数据库 | PostgreSQL auth.sessions |
| **Session 超时** | 可配置 | Kratos 可配置（lifespan / earliest_possible_extend） | Pro 起可配（Time-box / Inactivity） |
| **单设备登录** | 可配置 | 可通过 login hook revoke_active_sessions 实现 | Pro 起可配 |
| **JWT 自定义 Claims** | Protocol Mapper SPI | Hydra Webhook + Token Hook | Auth Hook（Custom Access Token） |
| **Token 过期时间** | 可配置（默认 5 分钟） | Kratos Session lifespan 可配 / Hydra TTL 可配 | 可配置（默认 1 小时） |

### 用户管理与权限

| 功能 | Keycloak | OneAuth | Supabase Auth |
|------|----------|---------|---------------|
| **用户 CRUD** | 完善 | 完善（Admin UI + Kratos Admin API 代理 + 审计日志） | 完善（Dashboard + API + SQL） |
| **用户分组 Group** | 层级分组 | 无（可通过 metadata 扩展） | 无（需自建表） |
| **角色管理** | Realm + Client Roles | 4 角色 + 14 权限（roles.json，支持热更新） | 无内置（通过 Custom Claims + RLS） |
| **RBAC** | 完善 | 已实现（角色注册表 + 权限检查中间件 + 通配符 + 热更新） | 通过 RLS + Custom Claims 实现 |
| **用户元数据** | 自定义属性 | Kratos traits + metadata_public + metadata_admin | user_metadata + app_metadata |
| **用户邀请** | 不支持 | 可通过 Admin API 创建 Identity + 发送 Recovery Link 实现 | 支持（inviteUserByEmail） |
| **用户导入** | JSON 导入 | keycloak-migrate 工具 + Kratos Admin API 批量导入 | CSV 或 SQL |
| **多租户** | Realm 隔离 | Realm 软隔离方案已设计（待实现，见 REALM_MULTI_TENANCY_DESIGN.md） | 项目级隔离（每项目独立） |

### OAuth2/OIDC Provider 能力

| 功能 | Keycloak | OneAuth (Hydra) | Supabase Auth |
|------|----------|-----------------|---------------|
| **作为 OAuth2 Provider** | 完整 | 通过 Hydra 完整支持 | 支持（admin.oauth API，较新） |
| **Authorization Code + PKCE** | 支持 | Hydra 支持（生产环境强制 PKCE） | 支持 |
| **Client Credentials** | 支持 | Hydra 支持 | 不支持（无 M2M） |
| **Device Authorization** | 支持 | Hydra 支持 Device Code Flow | 不支持 |
| **JWT Bearer Grant** | 支持 | Hydra 支持 jwt-bearer | 不支持 |
| **Implicit** | 支持（已不推荐） | Hydra 支持（已不推荐） | 不支持 |
| **Token Exchange** | 支持 | Hydra 不支持（#1218） | 不支持 |
| **OIDC Discovery** | 支持 | Hydra 支持 | 支持 |
| **Dynamic Client Registration** | 支持 | Hydra 可开启 | 不支持 |
| **pairwise Subject ID** | 支持 | Hydra 支持 | 不支持 |

## 四、接入 GitHub 登录的三方对比

### Keycloak

```
1. Admin Console → Identity Providers → Add GitHub    （GUI 操作）
2. 填写 Client ID / Secret / Scope                    （~15 个表单字段）
3. 创建 3-5 个 Identity Provider Mappers              （逐个 GUI 创建）
4. 配置 First Broker Login Flow                       （GUI 操作）
5. 前端配置 keycloak-js 或重定向

耗时：30-60 分钟 | 配置存储：数据库 | 可 Git 版本化：否
```

### OneAuth (Kratos)

```
1. 写 oidc.github.jsonnet（12 行 Jsonnet）
2. kratos.yml 追加 provider（7 行 YAML）
3. .env 设置 Client ID/Secret（2 行）
4. docker-compose restart kratos
5. 前端自动渲染 GitHub 按钮（零改动）

耗时：5-10 分钟 | 配置存储：文件 | 可 Git 版本化：是
```

### Supabase Auth

```
1. Dashboard → Authentication → Providers → GitHub → Enable（GUI 开关）
2. 填写 Client ID / Secret（2 个字段）
3. Save
4. 前端调用 supabase.auth.signInWithOAuth({ provider: 'github' })

耗时：3-5 分钟 | 配置存储：Supabase 云平台 | 可 Git 版本化：否（但有 Management API）
```

**对比**：

| 维度 | Keycloak | OneAuth | Supabase |
|------|----------|---------|----------|
| **步骤数** | 5 步 + 多个子步骤 | 4 步 | 4 步 |
| **字段映射** | 手动创建 Mapper（逐个） | Jsonnet 文件（一次性） | 自动（无需配置） |
| **前端代码** | 需 keycloak-js 适配 | 零改动 | 1 行 SDK 调用 |
| **耗时** | 30-60 分钟 | 5-10 分钟 | 3-5 分钟 |
| **AI 可辅助** | 低（GUI 操作） | 高（YAML/Jsonnet） | 中（GUI + 1 行代码） |
| **自定义映射** | Mapper 完全可控 | Jsonnet 完全可控 | 有限（仅 raw_user_meta_data） |

Supabase 最简单但映射灵活性最低；OneAuth 稍复杂但映射完全可控且可版本化。

## 五、Client 端 SDK 对比

| 维度 | Keycloak | OneAuth | Supabase |
|------|----------|---------|----------|
| **JavaScript/TS** | keycloak-js（专有 API） | @ory/kratos-client（OpenAPI） | @supabase/supabase-js（专有 API） |
| **Go** | 无官方 | ory-kratos-client-go | supabase-go（社区） |
| **Python** | 第三方 python-keycloak | ory-kratos-client | supabase-py（官方） |
| **Swift (iOS)** | 无官方 | 无官方 | supabase-swift（官方） |
| **Kotlin (Android)** | 无官方 | 无官方 | supabase-kt（官方） |
| **Dart (Flutter)** | 无官方 | 无官方 | supabase-flutter（官方） |
| **Rust** | 无官方 | ory-kratos-client | 社区 |
| **.NET** | 无官方 | ory-kratos-client | supabase-csharp（社区） |
| **移动端体验** | 需嵌入 WebView 或系统浏览器 | Native Flow API | 原生 SDK（最佳） |
| **SSR 支持** | 需额外配置 | Cookie 模式天然支持 | @supabase/ssr 包 |
| **无浏览器 (CLI/IoT)** | ROPC（已废弃）或 Device Flow | Kratos Native Flow API + Hydra Device Code Flow | startAutoRefresh（非浏览器） |

**Supabase SDK 的优势**：移动端覆盖最全（iOS/Android/Flutter 均有官方 SDK），开发体验最流畅。

**OneAuth 的优势**：OpenAPI 自动生成覆盖 9 种语言，API 一致性最好；Native Flow 对无浏览器场景支持最好。

**Keycloak 的劣势**：官方适配器大面积废弃，移动端无官方 SDK。

## 六、架构与部署差异

| 维度 | Keycloak | OneAuth | Supabase Auth（云） | Supabase Auth（自托管） |
|------|----------|---------|-------------------|---------------------|
| **运行模式** | 自托管 | 自托管 | 全托管 SaaS | 自托管 |
| **核心语言** | Java (Quarkus) | Go + React | Go (GoTrue) | Go (GoTrue) |
| **数据库** | 多种（推荐 PostgreSQL） | PostgreSQL | PostgreSQL（内置） | PostgreSQL |
| **内存占用** | 512MB-2GB | 30-50MB（Kratos） + 按需启用 Hydra | N/A（云托管） | ~50-100MB |
| **服务数量** | 1（Keycloak） | 2-4（OneAuth + Kratos + [可选]Hydra + PG） | 1（GoTrue，平台托管其余） | 10+（完整 Supabase 栈） |
| **扩展方式** | Java SPI 插件 | Go 代码 + 配置热更新（无需重启） + Webhook | Auth Hooks（PG Function / HTTP） | 同云版 |
| **数据所有权** | 完全自有 | 完全自有 | Supabase 托管 | 完全自有 |
| **运维成本** | 中-高 | 中 | 零（云托管） | 高（完整栈） |

### 自托管 Supabase 的现实

Supabase 自托管需要部署完整栈（10+ 服务）：

```
PostgreSQL + GoTrue (Auth) + PostgREST (API) + Realtime + Storage
+ Kong (Gateway) + Studio (Dashboard) + Meta + Edge Functions + ...
```

如果只需要 Auth 功能，自托管 Supabase 的性价比远低于直接用 Kratos——因为你被迫部署了大量不需要的服务。而单独部署 GoTrue 虽然理论可行，但脱离 Supabase 生态后缺少 Dashboard 管理界面和 SDK 集成。

## 七、Supabase Auth 的独特优势

### 1. 与数据库深度集成（RLS）

这是 Supabase Auth 最大的差异化优势——认证与数据库授权在同一层融合：

```sql
-- 用户只能读取自己的数据 — Auth + 数据库融合
CREATE POLICY "Users can view own data" ON profiles
  FOR SELECT USING (auth.uid() = user_id);

-- 基于角色的访问控制 — 通过 JWT Custom Claims
CREATE POLICY "Admins can manage" ON profiles
  FOR ALL USING (
    (auth.jwt()->>'role')::text = 'admin'
  );
```

Keycloak 和 OneAuth 的认证与数据库授权是分离的——认证服务返回用户身份，应用层自行实现数据库级别的权限控制。

### 2. 匿名登录 → 正式用户的平滑升级

```typescript
// Supabase — 原生 1 行 API
const { data } = await supabase.auth.signInAnonymously();

// 用户决定注册时，直接升级（保留数据）
const { data } = await supabase.auth.updateUser({
  email: 'user@example.com',
  password: 'xxx',
});
```

OneAuth 可通过 Kratos Admin API 实现等价功能（创建无凭证 Identity → 创建 Session → 后续绑定凭证），但没有 Supabase 这样的一行 SDK 调用，需要应用层封装。Keycloak 不支持。

### 3. Auth Hooks 作为 PostgreSQL Function

```sql
-- 在数据库中直接写 Auth Hook — 无需额外服务
CREATE FUNCTION custom_access_token_hook(event jsonb)
RETURNS jsonb LANGUAGE plpgsql AS $$
DECLARE
  claims jsonb;
  user_role text;
BEGIN
  SELECT role INTO user_role FROM user_roles WHERE user_id = (event->>'user_id')::uuid;
  claims := event->'claims';
  claims := jsonb_set(claims, '{user_role}', to_jsonb(user_role));
  event := jsonb_set(event, '{claims}', claims);
  RETURN event;
END;
$$;
```

无需额外的认证扩展服务，直接在数据库中自定义 Token 内容。

## 八、Supabase Auth 的局限性

### 1. 厂商锁定风险

| 风险维度 | 评估 |
|---------|------|
| **数据迁移** | 用户数据在 auth.users 表，可导出但 schema 不标准 |
| **SDK 锁定** | @supabase/supabase-js 是专有 API，换平台需重写 |
| **RLS 锁定** | RLS 策略使用 auth.uid() / auth.jwt() 等 Supabase 特有函数 |
| **自托管可行性** | 理论可行但需部署完整栈，单独抽取 GoTrue 成本高 |
| **数据主权** | 云版数据在 Supabase 服务器（AWS），敏感场景有合规风险 |

### 2. 企业级功能缺失（Supabase 对比 OneAuth）

| 功能 | Supabase Auth | OneAuth (Kratos+Hydra) |
|------|--------------|----------------------|
| LDAP/AD | 不支持 | 不支持 |
| 用户分组 Group | 不支持 | 不支持（可 metadata 扩展） |
| 内置 RBAC | 需 Custom Claims + RLS | **已实现**：4 角色 + 14 权限 + 热更新 |
| 审计日志 | 不支持 | **已实现**：异步写入 PG + 11 种 action + 过滤查询 + 管理 UI |
| 限流防护 | 内置 Rate Limit | **已实现**：滑动窗口限流 + 6 条默认规则 + 热更新 |
| MFA 管理 UI | Dashboard 可管理 | **已实现**：TOTP 设置/启用/禁用 + QR 码 + AAL 检测 |
| Client Credentials (M2M) | **不支持** | **Hydra 支持** |
| Device Authorization (IoT/CLI) | **不支持** | **Hydra 支持** |
| JWT Bearer Grant | **不支持** | **Hydra 支持** |
| SSO/SAML | 需额外付费 | **Kratos 支持 SAML credential** |
| Passkey/WebAuthn | **不支持** | **Kratos 原生支持** |
| HaveIBeenPwned 密码检查 | 支持 | **Kratos 支持** |
| 配置热更新 | N/A（云托管） | **已实现**：roles.json / ratelimit.json / ui-config.json 热更新 |

Hydra 在 OAuth2 Grant Types 覆盖面上显著优于 Supabase Auth；OneAuth 在审计日志、RBAC、限流等运维能力上已补齐。

### 3. 中国场景支持

| 场景 | Supabase | OneAuth |
|------|----------|---------|
| **微信登录** | 不支持 | 已实现（Web + 小程序） |
| **阿里云短信** | 不支持（仅 Twilio/MessageBird/Vonage） | 已实现 |
| **腾讯云短信** | 不支持 | 可快速实现（SMS Provider 接口，~50 行 Go） |
| **QQ/飞书/钉钉** | 不支持 | 可快速实现（OIDC Jsonnet 或 Hydra Broker） |
| **中国大陆部署** | 云版延迟高（AWS 海外） | 自托管，无延迟 |
| **数据合规** | 数据出境风险 | 数据完全自有 |

### 4. Free 套餐的隐性限制

- Session 管理高级功能（超时/单设备）仅 Pro 起
- 自定义域名仅 Pro 起
- MFA/Password 验证 Hook 需 Teams/Enterprise
- 项目 7 天不活跃会被暂停（Free）
- 数据库仅 500MB（含 auth 数据）

## 九、综合评估矩阵

| 维度 | Keycloak | OneAuth | Supabase Free | Supabase Pro |
|------|----------|---------|--------------|-------------|
| **上手速度** | 慢（1-2 天） | 中（半天） | 极快（分钟级） | 极快 |
| **功能完整度** | ★★★★★ | ★★★★ | ★★★ | ★★★☆ |
| **运维成本** | 高 | 中 | 零 | 零 |
| **资源消耗** | 高（512MB-2GB） | 低（30-50MB） | N/A | N/A |
| **定制灵活性** | 中（SPI 框架约束） | 高（Go 直接编码 + 配置热更新） | 中（Hooks + RLS） | 中 |
| **中国场景** | 需大量定制 | 原生支持 | 不适用 | 不适用 |
| **数据主权** | 完全自有 | 完全自有 | 平台托管 | 平台托管 |
| **AI 辅助效率** | 低 | 高 | 高 | 高 |
| **移动端 SDK** | 差 | 中 | 优（iOS/Android/Flutter） | 优 |
| **数据库集成** | 分离 | 分离（审计日志已入 PG） | 深度融合（RLS） | 深度融合 |
| **企业级能力** | 完善 | 中高（SAML + 全 Grant Types + RBAC + 审计 + 限流） | 基础 | 基础 |
| **月费** | 0（自托管） | 0（自托管） | 0 | $25 |
| **适合团队规模** | 大型 | 小-中型 | 小型/个人 | 小-中型 |

## 十、适用场景推荐

| 场景 | 推荐方案 | 理由 |
|------|---------|------|
| **个人项目 / MVP 快速验证** | **Supabase Free** | 零运维，分钟级上手，50K MAU 足够 |
| **小团队 SaaS（海外市场）** | **Supabase Pro** | SDK 生态好，RLS 减少后端代码，移动端覆盖全 |
| **小团队 SaaS（国内市场）** | **OneAuth** | 微信登录 + 阿里云短信 + 数据合规 |
| **需要自有用户体系的中型产品** | **OneAuth** | 数据自有 + 定制灵活 + 资源消耗低 |
| **企业级 SSO/LDAP/合规** | **Keycloak** | SAML/LDAP/审计/多租户 全面覆盖 |
| **微服务细粒度权限** | **Keycloak** 或 OneAuth + 外部授权 | Hydra Client Credentials + 外部授权服务 |
| **全栈应用（前后端 + 数据库一体）** | **Supabase Pro** | Auth + DB + Storage + Realtime 一站式 |

## 十一、关键决策因素

```
是否需要微信登录或中国大陆部署？
  ├── 是 → OneAuth（Supabase/Keycloak 均不原生支持）
  └── 否 →
      是否需要 LDAP/SAML/企业级 SSO？
        ├── 是 → Keycloak
        └── 否 →
            是否接受数据托管在第三方平台？
              ├── 是 → Supabase（上手最快，SDK 最好）
              └── 否 →
                  是否追求最低运维成本？
                    ├── 是 → OneAuth（自托管中最轻量）
                    └── 否 → 根据团队技术栈选择
```
