# Keycloak vs OneAuth 对比分析报告

> 编写日期：2026-03-20
> 版本：v1.0

## 一、架构对比

| 维度 | Keycloak | OneAuth |
|------|----------|---------|
| **核心语言** | Java (Quarkus) | Go + React |
| **架构模式** | 单体应用，内置全部功能 | 组合架构：Ory Kratos(身份) + Ory Hydra(OAuth2) + OneAuth(胶水层) |
| **数据库** | 内置 JPA/Hibernate，支持多种 DB | PostgreSQL（Kratos/Hydra 各自管理，OneAuth 无状态） |
| **部署复杂度** | 1 个服务 + 1 个数据库 | 至少 4 个服务（OneAuth + Kratos + Hydra + PostgreSQL） |
| **二进制大小** | ~200MB+ (JVM) | ~30MB（Go 单二进制，内嵌前端） |
| **内存占用** | 512MB-2GB（JVM 堆） | ~50-100MB（Go 运行时） |
| **启动时间** | 30-60 秒 | <3 秒 |
| **水平扩展** | 需要 Infinispan 集群缓存 | OneAuth 无状态可直接扩展，但 SMS 验证码缓存在内存中（未接 Redis） |

**结论**：OneAuth 运行时资源占用远小于 Keycloak，但部署运维复杂度更高（3 个独立服务协调）。

## 二、认证能力对比

| 功能 | Keycloak | OneAuth | 差距 |
|------|----------|---------|------|
| **密码登录** | 完善（含复杂度策略、历史密码检查） | 基础（最少 8 位） + Kratos HaveIBeenPwned 检查 | 中等 |
| **SMS 验证码登录** | 需扩展/SPI | 原生支持（阿里云 SMS） | OneAuth 优 |
| **Email 验证码登录** | 需扩展 | 原生支持（Kratos code 方法） | OneAuth 优 |
| **微信登录** | 需自定义 IdP | 深度集成（公众号 + 小程序） | OneAuth 优 |
| **Google/GitHub SSO** | 开箱即用（50+ 内置 IdP） | Kratos 内置 GitHub/Google/Apple + 任意 generic OIDC | Keycloak 更多 |
| **SAML 2.0** | 完整支持（IdP + SP） | Kratos 支持 SAML credential 类型 | Keycloak 更完整 |
| **LDAP/AD 集成** | 内置 Federation | 不支持 | 缺失 |
| **Kerberos/SPNEGO** | 支持 | 不支持 | 缺失 |
| **TOTP/MFA** | 完善（含恢复码、强制策略） | Kratos 原生支持 + OneAuth 已实现 TOTP 管理 UI（设置/启用/禁用/QR码） | 基本持平 |
| **WebAuthn/FIDO2** | 完善 | Kratos 原生支持 Passkey + WebAuthn 二因子（UI 待完善） | 中等 |
| **密码找回** | Email | Email + SMS | OneAuth 优 |
| **账号锁定** | 内置（失败次数+时间策略） | OneAuth 滑动窗口限流（IP 级），无用户级锁定 | 中等 |
| **暴力破解防护** | 内置 | OneAuth 限流中间件（6 条规则 + 热更新） + Kratos 枚举防护 | 基本持平 |

## 三、OAuth2/OIDC 能力对比

| 功能 | Keycloak | OneAuth (Hydra) | 差距 |
|------|----------|-----------------|------|
| **Authorization Code** | 支持 | 支持 | 持平 |
| **Authorization Code + PKCE** | 支持 | 公共客户端强制 | 持平 |
| **Client Credentials** | 支持 | 支持 | 持平 |
| **Refresh Token** | 支持 | 支持 | 持平 |
| **Implicit** | 支持 (已不推荐) | 支持 | 持平 |
| **Device Authorization** | 支持 | Hydra 支持 | 持平 |
| **Token Exchange (RFC 8693)** | 支持 | 不支持 | 缺失 |
| **OIDC Discovery** | 支持 | 支持 | 持平 |
| **JWKS** | 支持 | 支持 | 持平 |
| **UserInfo Endpoint** | 支持 | 支持 | 持平 |
| **Token Introspection** | 支持 | 支持 (`/oauth/token/verify`) | 持平 |
| **Token Revocation** | 支持 | 支持 | 持平 |
| **动态客户端注册** | 支持 | 已禁用（可开启） | 中等 |
| **PAR (Pushed Authorization)** | 支持 | 不支持 | 中等 |
| **CIBA** | 支持 | 不支持 | 中等 |
| **pairwise Subject ID** | 支持 | 支持 | 持平 |

## 四、用户与权限管理

| 功能 | Keycloak | OneAuth | 差距 |
|------|----------|---------|------|
| **用户 CRUD** | 完善 | 基础（代理 Kratos API） | 中等 |
| **用户搜索/过滤** | 多字段搜索 | credentials_identifier 搜索 | Keycloak 更强 |
| **用户分组 (Groups)** | 层级分组 | 无（可通过 metadata 扩展） | 缺失 |
| **角色管理 (Roles)** | Realm Roles + Client Roles | 4 角色 + 14 权限（roles.json，热更新） | 中等 |
| **RBAC** | 完善的角色权限体系 | 已实现（角色注册表 + 权限中间件 + 通配符） | 中等 |
| **细粒度权限 (Authorization Services)** | 基于资源/策略/权限 | 无 | 缺失 |
| **用户属性 (Attributes)** | 自定义属性 | traits + metadata | 持平 |
| **Consent 历史** | 可查看/撤销 | 无持久化 | 缺失 |
| **用户 Session 管理** | 查看/撤销所有设备 | 列出/撤销 | 基本持平 |
| **Impersonation** | 管理员模拟用户 | 无 | 中等 |

## 五、多租户能力

| 功能 | Keycloak | OneAuth | 差距 |
|------|----------|---------|------|
| **Realm 隔离** | 完全隔离的 Realm | Realm 软隔离方案已设计（全局用户 + realm_id 过滤 + 中间件自动注入，待实现） | 已设计 |
| **每 Realm 独立配置** | 独立 IdP/主题/策略 | 无 | 缺失 |
| **Realm 级别管理员** | 支持 | 无 | 缺失 |
| **Organization 支持** | 支持 (v26+) | 无 | 缺失 |

## 六、后台管理 (Admin Console)

| 功能 | Keycloak | OneAuth | 差距 |
|------|----------|---------|------|
| **Dashboard 统计** | 详细面板 | 基础（用户数+客户端数） | 中等 |
| **用户管理界面** | 完善（搜索/属性/角色/组/会话/Consent） | 基础（列表/详情/启停/删除） | 中等 |
| **Client 管理** | 完善（含 Service Account、Mappers） | 基础 CRUD | 中等 |
| **Scope 管理** | Client Scopes + Scope Mapping | name + description 注册表 | 中等 |
| **Realm 设置** | 30+ 配置页面 | 配置文件 + 热更新（无需重启） | 中等 |
| **认证流编辑器** | 可视化拖拽 | 需改 Kratos YAML | 缺失 |
| **事件/审计日志** | 完善（Login/Admin Events） | 已实现（异步写入 PG + 11 种 action + 过滤查询 UI） | 中等 |
| **Identity Provider 管理** | UI 可配 | 需改配置文件 | 缺失 |
| **主题管理** | FreeMarker 模板系统 | 基础（per-client CSS + UI config） | 中等 |
| **国际化** | 20+ 语言 | 中英混合，无 i18n | 缺失 |
| **导入/导出** | JSON 导入/导出 | keycloak-migrate CLI 工具 | 有迁移工具 |

## 七、扩展性对比

| 维度 | Keycloak | OneAuth |
|------|----------|---------|
| **扩展机制** | SPI（Service Provider Interface），Java 插件 | 改 Go 源码 + Kratos/Hydra 配置 |
| **自定义认证流** | SPI Authenticator | 需修改 Kratos YAML |
| **自定义 Protocol Mapper** | SPI ProtocolMapper | 需修改 JSONNET 映射 |
| **自定义 Event Listener** | SPI EventListener | 审计日志系统（11 种 action，异步写入 PG） |
| **REST API 扩展** | SPI + REST Resource Provider | 直接改 Go 代码 |
| **主题自定义** | FreeMarker 模板 | React 组件 + CSS + per-client UI config（热更新） |
| **Webhook** | 通过 Event Listener SPI 实现 | Kratos Webhook + Hydra Token Hook |
| **配置热更新** | 部分支持（需 Admin API） | 支持（roles.json / ratelimit.json / ui-config.json 文件监听） |
| **学习曲线** | 高（Java + SPI 体系） | 中（Go + React，但要理解 Kratos/Hydra） |

## 八、安全合规

| 功能 | Keycloak | OneAuth | 差距 |
|------|----------|---------|------|
| **审计日志持久化** | 支持 | 已实现（PG 存储 + 过滤查询 + 管理 UI） | 基本持平 |
| **GDPR 合规工具** | 支持 (账号自助删除、数据导出) | 无 | 缺失 |
| **CORS 配置** | per-client | 全局 + per-service | 持平 |
| **CAPTCHA** | 可配置 | 可实现（前端 React 组件 + 后端 Go 中间件 或 Kratos Before Hook，支持 hCaptcha/Turnstile/极验/腾讯验证码等任意 Provider） | 持平 |
| **CSP Headers** | 支持 | 无 | 中等 |
| **Rate Limiting** | 内置 | 已实现（滑动窗口限流，6 条规则，热更新） | 基本持平 |
| **IP 白名单** | 支持 | 无 | 缺失 |

## 九、研发效率对比

| 维度 | Keycloak | OneAuth |
|------|----------|---------|
| **新功能开发速度** | 慢（Java + SPI 学习成本高） | 快（Go 代码直接改，前端 React 灵活） |
| **调试难度** | 高（庞大 Java 代码库，远程调试） | 低（Go 编译快，日志直观） |
| **CI/CD** | 需 Maven 构建 + Docker | Go build + npm build，<2 分钟 |
| **版本升级** | 中等（Breaking changes 多） | 取决于 Kratos/Hydra 升级兼容性 |
| **社区/文档** | 丰富（Red Hat 支持） | Ory 社区中等 + OneAuth 自维护 |
| **定制自由度** | 受 SPI 框架约束 | 完全自由（自有代码） |
| **中国特色需求** | 需大量定制（短信、微信） | 原生支持 |

## 十、总结

### OneAuth 核心优势

1. **轻量高效** — Go 单二进制，资源占用低，启动快
2. **中国场景原生支持** — 短信验证码、微信登录开箱即用
3. **研发迭代快** — 代码量小（~3000 行 Go + ~2000 行 React），全栈可控
4. **灵活定制** — 不受框架 SPI 约束，需求驱动开发

### OneAuth 核心短板

1. **部分企业级功能待实现** — 多租户 Realm 已设计待实现、无 LDAP
2. **Admin Console 功能覆盖** — 相比 Keycloak 30+ 管理页面，OneAuth 覆盖核心场景但不追求全面
3. **用户级账号锁定** — 有 IP 级限流但无用户级失败计数锁定
4. **运维复杂度** — 2-4 个服务协调运维（配置已支持热更新，无需重启）

### 适用场景判断

| 场景 | 推荐 |
|------|------|
| 内部业务系统，需要短信/微信登录 | **OneAuth** |
| 需要 SAML/LDAP 联合的企业级 SSO | **Keycloak** |
| 需要多租户 SaaS 平台 | **Keycloak** |
| 团队 <5 人，追求轻量灵活 | **OneAuth** |
| 合规要求高（SOC2/GDPR） | **Keycloak** |
| 需要微服务细粒度权限控制 | **Keycloak**（或 OneAuth + 外部授权服务） |
