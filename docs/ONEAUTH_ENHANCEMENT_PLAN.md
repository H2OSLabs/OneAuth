# OneAuth 能力补齐详细方案

> 编写日期：2026-03-20
> 版本：v1.1
> 前置文档：[Keycloak vs OneAuth 对比分析](./KEYCLOAK_VS_ONEAUTH_COMPARISON.md)

---

## 目录

- [〇、Ory 生态组件评估](#〇ory-生态组件评估)
- [一、RBAC 角色权限体系](#一rbac-角色权限体系)
- [二、审计日志系统](#二审计日志系统)
- [三、MFA/2FA 管理界面](#三mfa2fa-管理界面)
- [四、Rate Limiting 限流中间件](#四rate-limiting-限流中间件)
- [五、配置热更新](#五配置热更新)
- [六、实施路线图](#六实施路线图)
- [七、技术选型汇总](#七技术选型汇总)
- [八、预期成果](#八预期成果)

---

## 〇、Ory 生态组件评估

OneAuth 当前使用 Ory Kratos + Hydra 作为底层引擎。在设计增强方案前，有必要评估 Ory 生态中其他组件是否可直接采用，避免重复造轮子。

### 0.1 Ory 生态全景

| 组件 | 用途 | OneAuth 现状 | 版本 |
|------|------|:------------:|------|
| **Kratos** | 身份管理（注册/登录/恢复/MFA） | ✅ 已用 | v25.4.0 |
| **Hydra** | OAuth2/OIDC 授权服务器 | ✅ 已用 | v25.4.0 |
| **Oathkeeper** | Zero Trust API 网关 / 反向代理 | ❌ 未用 | v25.4.0 |
| **Keto** | 细粒度权限引擎（Google Zanzibar 实现） | ❌ 未用 | v25.4.0 |
| **Polis** | 企业 SSO 桥接（SAML/SCIM） | ❌ 未用 | 需企业许可证 |

> 自 2025 年 10 月起，Ory 所有组件统一版本号（v25.x.x），确保跨组件兼容。

### 0.2 Ory Keto — 细粒度权限引擎

#### 0.2.1 核心能力

Keto 是 Google Zanzibar 的首个开源实现，提供基于**关系元组**的权限模型：

```
namespace:object#relation@subject

示例：
  Organization:h2os#member@User:alice       — alice 是 h2os 组织的成员
  Client:my-app#admin@User:bob              — bob 是 my-app 客户端的管理员
  Document:readme#viewer@Organization:h2os#member  — h2os 所有成员可查看 readme
```

使用 OPL（Ory Permission Language）定义权限模型：

```typescript
class User implements Namespace {}

class Organization implements Namespace {
  related: {
    owners: User[]
    admins: User[]
    members: User[]
  }
  permits = {
    manage: (ctx: Context): boolean =>
      this.related.owners.includes(ctx.subject) ||
      this.related.admins.includes(ctx.subject),
    view: (ctx: Context): boolean =>
      this.permits.manage(ctx) ||
      this.related.members.includes(ctx.subject),
  }
}
```

**API**：REST + gRPC 双协议
- **Write API** — 创建/删除关系元组
- **Read API** — 列出关系元组
- **Check API** — 权限检查（"alice 能否 manage organization h2os？"）
- **Expand API** — 可视化权限树（调试用）

**部署要求**：需要独立数据库（PostgreSQL / MySQL / CockroachDB）

#### 0.2.2 与增强方案 Phase 3（RBAC）的适配分析

| 维度 | 自研方案（roles.json + middleware） | 引入 Keto |
|------|-------------------------------------|-----------|
| **部署成本** | 零新增服务，无外部依赖 | +1 服务 + 1 数据库（或复用 PG） + 迁移脚本 |
| **权限粒度** | 角色级：4 角色 × 17 权限 | 资源级：可精确到「张三是 Client-A 的管理员」 |
| **权限模型** | 静态 JSON 文件，修改需重载 | 动态关系元组，API 实时增删查 |
| **适用规模** | <10 管理员，<100 权限条目 | 万级以上权限关系，多级组织层次 |
| **学习成本** | 低（JSON + Go 代码） | 中高（Zanzibar 概念 + OPL 语法） |
| **与 Oathkeeper 联动** | 不联动 | Oathkeeper 内置 `keto_engine_acp_ory` 授权器 |
| **查询性能** | O(1) 内存查找 | 网络调用（~1-5ms per check） |

**结论**：

> **当前阶段不引入 Keto，自研 RBAC 方案更合适。**
>
> 理由：OneAuth 管理员人数 <10，权限需求为「按功能模块划分」（用户管理/客户端管理/审计查看），不需要资源级细粒度控制。引入 Keto 会增加部署复杂度和学习成本，投入产出比低。
>
> **但 Phase 3 需预留扩展点**：将权限检查抽象为 `PermissionChecker` 接口，当前实现走本地 JSON，未来可替换为 Keto 客户端调用，实现无缝切换。

**未来引入 Keto 的触发条件**：
- 需要「资源级权限」（如多租户场景：租户 A 管理员只能管自己的用户）
- 需要「权限继承」（如组织层级：部门负责人自动获得子部门的管理权限）
- 管理员数量 >50 或权限关系 >1000 条

### 0.3 Ory Oathkeeper — Zero Trust API 网关

#### 0.3.1 核心能力

Oathkeeper 是身份感知的反向代理，每个请求经过 4 阶段管道：

```
请求 → Match（路由匹配）
     → Authenticate（认证：验证 session/token）
     → Authorize（授权：检查权限）
     → Mutate（变换：注入 header/JWT 到上游）
     → 转发到上游服务
```

**两种运行模式**：
1. **反向代理模式** — 直接拦截请求
2. **Decision API 模式** — 供 Nginx/Kong/Envoy 调用 `/decisions` 端点做判断

**8 种内置认证器**：

| 认证器 | 说明 | 对接 |
|--------|------|------|
| `cookie_session` | 验证 Session Cookie | → Kratos `/sessions/whoami` |
| `bearer_token` | 验证 Bearer Token | → Hydra Token Introspection |
| `oauth2_introspection` | OAuth2 Token 内省 | → Hydra Admin API |
| `jwt` | 本地 JWT 验证（JWKS） | → Hydra JWKS 端点 |
| `oauth2_client_credentials` | 客户端凭证验证 | → Hydra Token 端点 |
| `anonymous` | 匿名放行 | — |
| `noop` | 跳过认证 | — |
| `unauthorized` | 拒绝所有 | — |

**5 种授权器**：`allow` / `deny` / `keto_engine_acp_ory`（对接 Keto）/ `remote` / `remote_json`

**关键特性**：
- 无数据库，纯配置驱动（YAML/JSON），极轻量
- 可将用户身份信息（ID/Email/Roles）注入到 `X-User-*` Header 中转发给上游

#### 0.3.2 与 OneAuth 现有架构的适配分析

**OneAuth 当前架构**（OneAuth 自身充当 API 网关）：
```
Client → Nginx → OneAuth(Web:80) ──┬── OneAuth(API:8080) ──→ 业务逻辑
                                   ├── /api/kratos/*  → Kratos
                                   ├── /api/oauth2/*  → Hydra
                                   ├── /self-service/* → Kratos
                                   ├── /.well-known/* → Hydra
                                   └── /admin/api/*   → adminAuthMiddleware → 业务逻辑
```

**如果引入 Oathkeeper**：
```
Client → Nginx → Oathkeeper ──┬── /self-service/* → Kratos（noop 认证）
                               ├── /.well-known/* → Hydra（noop 认证）
                               ├── /api/*        → OneAuth（cookie_session 认证，注入 X-User-ID）
                               ├── /admin/api/*  → OneAuth（cookie_session 认证，注入 X-User-ID + X-User-Roles）
                               └── /oauth2/*     → Hydra（noop 认证）
```

**收益与代价**：

| 维度 | 引入 Oathkeeper | 保持现状 |
|------|----------------|----------|
| **代理代码** | 消除 OneAuth 中 ~200 行反向代理代码 | 保持，逻辑清晰可控 |
| **认证统一** | 声明式配置，路由级认证一目了然 | 代码中分散的认证逻辑 |
| **部署成本** | +1 服务（无数据库，~10MB 内存） | 无新增 |
| **自定义逻辑兼容性** | ⚠️ 微信登录流、SMS 验证码、Consent 处理等**无法用 Oathkeeper 表达**，仍需 OneAuth 处理 | 全部在 OneAuth 中，改动自由 |
| **Rate Limiting** | ❌ **不支持**，仍需自研 | 自研中间件统一处理 |
| **调试复杂度** | 多一层代理，排查链路变长 | 单体，日志集中 |

**结论**：

> **当前阶段不引入 Oathkeeper。**
>
> 理由：OneAuth 的代理层与业务逻辑紧耦合——微信登录回调、SMS courier webhook、Hydra consent 处理、native OAuth helper 等都是深度自定义的 HTTP Handler，无法用 Oathkeeper 的声明式规则替代。引入 Oathkeeper 后，这些逻辑仍需留在 OneAuth 中，导致「认证在 Oathkeeper 做一半，OneAuth 做一半」的割裂状态。
>
> 此外，Oathkeeper 不支持 Rate Limiting，Phase 2 的限流中间件仍需自研。综合来看，引入 Oathkeeper 的收益不足以抵消新增服务的运维成本。

**未来引入 Oathkeeper 的触发条件**：
- OneAuth 后面出现多个独立微服务（文件服务、消息服务等），需要统一认证网关
- 需要在 Nginx/Envoy/Kong 层面做身份感知路由
- 采用 BeyondCorp / Zero Trust 架构

### 0.4 Ory Polis — 企业 SSO 桥接

#### 0.4.1 核心能力

- 将企业 SAML 2.0 IdP（如 Azure AD、Okta、OneLogin）桥接为标准 OIDC 流程
- SCIM 2.0 目录同步：自动从企业 AD/LDAP 同步用户和组到 Kratos
- 基于邮箱域名的自动路由（`@company.com` 自动走企业 SSO）
- 需要 **Ory Enterprise License**（非开源）

#### 0.4.2 适用性评估

| 维度 | 评估 |
|------|------|
| **当前需求** | 无（未有企业客户提出 SAML/AD 对接需求） |
| **许可证** | 需企业许可证，有额外成本 |
| **替代方案** | 如需 SAML，可用开源 `crewjam/saml` Go 库自行实现（复杂度高） |

**结论**：

> **列入远期规划，当有明确的企业 SSO 对接需求时再评估。**
>
> Polis 是最省力的 SAML/SCIM 方案（避免自己解析 SAML XML），但企业许可证有成本，需结合商业价值判断。

### 0.5 评估总结与决策矩阵

| Ory 组件 | 引入时机 | 替代哪个 Phase | 决策理由 |
|----------|:--------:|:--------------:|----------|
| **Keto** | ❌ 当前不引入 | Phase 3（RBAC） | 权限规模小，自研更轻量；预留接口未来切换 |
| **Oathkeeper** | ❌ 当前不引入 | 部分简化代理层 | 自定义业务逻辑多，不支持限流，拆分增加复杂度 |
| **Polis** | ❌ 远期规划 | 未来 SAML/SCIM | 需企业许可证，当前无需求 |

### 0.6 架构设计原则：为 Ory 生态预留扩展点

虽然当前不引入新的 Ory 组件，但方案设计中应遵循以下原则，确保未来可平滑切换：

#### 原则一：权限检查抽象化（为 Keto 预留）

Phase 3 的 RBAC 实现中，权限检查封装为接口：

```go
// internal/rbac/checker.go

// PermissionChecker 权限检查抽象接口
type PermissionChecker interface {
    // Check 检查指定主体是否拥有指定权限
    // subject: Kratos Identity ID
    // permission: 权限标识，如 "user:read"
    // resource: 可选的资源 ID（当前实现忽略，Keto 实现使用）
    Check(ctx context.Context, subject string, permission string, resource string) (bool, error)

    // ListPermissions 列出指定主体的所有权限
    ListPermissions(ctx context.Context, subject string) ([]string, error)
}

// LocalChecker 基于本地 JSON 文件的实现（当前使用）
type LocalChecker struct {
    registry *RoleRegistry
}

// 未来可添加：
// KetoChecker 基于 Ory Keto 的实现
// type KetoChecker struct { client keto.Client }
```

切换时只需：
1. 实现 `KetoChecker`（调用 Keto Check API）
2. 在依赖注入处替换实现
3. 迁移现有 roles.json 中的角色关系到 Keto 关系元组

#### 原则二：认证中间件可插拔（为 Oathkeeper 预留）

Phase 3 的 `adminAuthMiddleware` 同时支持两种身份来源：

```go
// 方式 1（当前）：自行验证 Kratos Session Cookie
// 方式 2（未来 Oathkeeper）：信任 X-User-ID / X-User-Roles Header

func adminAuthMiddleware(checker PermissionChecker) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            var identity *Identity

            // 优先从 Oathkeeper 注入的 Header 获取（未来模式）
            if userID := r.Header.Get("X-User-ID"); userID != "" && isTrustedProxy(r) {
                identity = buildIdentityFromHeaders(r)
            } else {
                // 回退到自行验证 Kratos Session（当前模式）
                identity = validateKratosSession(r)
            }

            // ... 权限检查 ...
        })
    }
}
```

引入 Oathkeeper 后，OneAuth 无需改代码，只需配置 `isTrustedProxy` 信任 Oathkeeper 的 IP。

#### 原则三：服务间通信标准化（为微服务拆分预留）

所有内部 HTTP 调用统一使用以下 Header 传递身份信息：

| Header | 说明 | 来源 |
|--------|------|------|
| `X-User-ID` | Kratos Identity UUID | OneAuth / Oathkeeper |
| `X-User-Email` | 用户邮箱 | OneAuth / Oathkeeper |
| `X-User-Roles` | 角色列表（逗号分隔） | OneAuth / Oathkeeper |

当前 OneAuth 是单体，这些 Header 在 context 中传递。未来拆分微服务时，这些 Header 由 Oathkeeper 统一注入，各微服务无需各自对接 Kratos。

### 0.7 Ory 生态演进路线

```
当前（2026 Q1）                    中期（需求驱动）                    远期（规模驱动）
┌──────────────┐              ┌──────────────────┐              ┌──────────────────┐
│ Kratos       │              │ Kratos           │              │ Kratos           │
│ Hydra        │              │ Hydra            │              │ Hydra            │
│ OneAuth      │──────────→   │ OneAuth          │──────────→   │ Oathkeeper       │
│ (自研 RBAC)  │              │ (自研 RBAC)      │              │ Keto             │
│ (自研限流)   │              │ (自研限流)       │              │ OneAuth (瘦身)   │
│              │              │ + Polis (如需SSO)│              │ + Polis          │
└──────────────┘              └──────────────────┘              └──────────────────┘

触发条件：                     触发条件：                         触发条件：
- 5 Phase 补齐                - 企业客户需 SAML/AD              - 管理员 >50 人
- 管理员 <10                  - 需要 SCIM 目录同步              - 权限关系 >1000
- 单体架构                    - 仍为单体/少量服务               - 多微服务需统一网关
```

---

## 一、RBAC 角色权限体系

### 1.1 现状问题

当前仅有 `is_superadmin` 一个布尔标志存储在 Kratos Identity 的 `metadata_admin` 中，所有管理员权限完全相同，存在以下问题：

- 无法区分不同管理员的职责范围（用户管理 vs 客户端管理）
- 无法实现只读审计员角色
- 无法满足「职责分离」合规要求
- 管理员 Session 泄露 = 全部管理权限泄露

### 1.2 实现方案

#### 1.2.1 存储层设计

利用 Kratos Identity 的 `metadata_admin` 字段（仅 Admin API 可读写，用户不可见），无需引入新数据库：

```json
{
  "is_superadmin": true,
  "roles": ["super_admin"]
}
```

普通管理员示例：

```json
{
  "is_superadmin": false,
  "roles": ["user_admin", "auditor"]
}
```

#### 1.2.2 角色与权限映射

预定义角色存储在 `config/roles.json`：

```json
{
  "roles": {
    "super_admin": {
      "name": "超级管理员",
      "description": "拥有全部权限，可管理其他管理员的角色",
      "permissions": ["*"]
    },
    "user_admin": {
      "name": "用户管理员",
      "description": "管理用户的创建、编辑、启停和删除",
      "permissions": [
        "user:read",
        "user:write",
        "user:delete",
        "session:read",
        "session:revoke"
      ]
    },
    "client_admin": {
      "name": "客户端管理员",
      "description": "管理 OAuth2 客户端和 Scope 配置",
      "permissions": [
        "client:read",
        "client:write",
        "client:delete",
        "scope:read",
        "scope:write"
      ]
    },
    "auditor": {
      "name": "审计员",
      "description": "只读查看用户、客户端、Scope 和审计日志",
      "permissions": [
        "user:read",
        "client:read",
        "scope:read",
        "audit:read"
      ]
    }
  }
}
```

#### 1.2.3 权限清单

| 权限标识 | 说明 | 关联 API |
|----------|------|----------|
| `user:read` | 查看用户列表和详情 | `GET /admin/api/identities*` |
| `user:write` | 创建和编辑用户 | `PUT /admin/api/identities/{id}` |
| `user:delete` | 删除用户 | `DELETE /admin/api/identities/{id}` |
| `user:block` | 启停用户 | `PATCH /admin/api/identities/{id}/state` |
| `session:read` | 查看用户会话 | `GET /admin/api/identities/{id}/sessions` |
| `session:revoke` | 撤销用户会话 | `DELETE /admin/api/sessions/{id}` |
| `client:read` | 查看 OAuth2 客户端 | `GET /admin/api/clients*` |
| `client:write` | 创建和编辑客户端 | `POST/PUT /admin/api/clients*` |
| `client:delete` | 删除客户端 | `DELETE /admin/api/clients/{id}` |
| `scope:read` | 查看 Scope 列表 | `GET /admin/api/scopes` |
| `scope:write` | 创建和编辑 Scope | `POST/PUT /admin/api/scopes*` |
| `scope:delete` | 删除 Scope | `DELETE /admin/api/scopes/{name}` |
| `role:read` | 查看角色定义 | `GET /admin/api/roles` |
| `role:assign` | 分配/撤销角色 | `PUT /admin/api/identities/{id}/roles` |
| `audit:read` | 查看审计日志 | `GET /admin/api/audit-logs*` |
| `config:read` | 查看系统配置 | `GET /admin/api/config/*` |
| `config:write` | 修改系统配置 | `PUT /admin/api/config/*` |
| `stats:read` | 查看统计数据 | `GET /admin/api/stats` |

#### 1.2.4 后端代码结构

```
internal/
  rbac/
    checker.go      — 权限检查抽象接口（为未来 Ory Keto 预留，参见「〇、Ory 生态组件评估」）
                       type PermissionChecker interface {
                           Check(ctx, subject, permission, resource string) (bool, error)
                           ListPermissions(ctx, subject string) ([]string, error)
                       }

    local_checker.go — 基于本地 JSON 的 PermissionChecker 实现（当前使用）
                       type LocalChecker struct { registry *RoleRegistry }
                       // 未来可添加 KetoChecker 实现，调用 Keto Check API

    roles.go        — 角色定义加载（从 config/roles.json）
                       func LoadRoles(path string) (*RoleRegistry, error)
                       func (r *RoleRegistry) GetPermissions(roles []string) []string

    middleware.go   — 权限检查中间件
                       func RequirePermission(checker PermissionChecker, perm string) func(http.Handler) http.Handler
                       // 从请求 context 中取出 identity → 调用 checker.Check() → 通过/拒绝

    check.go        — 权限判断工具函数
                       func HasPermission(permissions []string, required string) bool
                       // 支持通配符 "*" 匹配
```

> **设计说明**：权限检查通过 `PermissionChecker` 接口抽象，当前使用 `LocalChecker`（读取 roles.json），未来如需升级到 Ory Keto，只需实现 `KetoChecker` 并替换注入，无需改动中间件和路由代码。详见「〇、Ory 生态组件评估 - 0.6 原则一」。

#### 1.2.5 中间件改造

**现有** `adminAuthMiddleware`：
```go
// 当前逻辑：检查 is_superadmin == true，否则 403
```

**改造后**：
```go
// 1. adminAuthMiddleware: 验证 session 有效 + 用户有任意管理员角色 → 将 identity 存入 context
// 2. RequirePermission("user:write"): 从 context 取 identity → 检查是否有指定权限
```

路由注册示例：
```go
// 现有
admin.Get("/identities", s.handleListIdentities)

// 改造后
admin.With(RequirePermission(registry, "user:read")).Get("/identities", s.handleListIdentities)
admin.With(RequirePermission(registry, "user:delete")).Delete("/identities/{id}", s.handleDeleteIdentity)
```

#### 1.2.6 新增 Admin API

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| `GET` | `/admin/api/roles` | `role:read` | 列出所有角色定义及其权限 |
| `GET` | `/admin/api/identities/{id}/roles` | `role:read` | 获取指定用户的角色 |
| `PUT` | `/admin/api/identities/{id}/roles` | `role:assign` | 设置指定用户的角色列表 |

#### 1.2.7 前端改造

1. **侧边栏动态渲染**：`/admin/api/me` 返回当前管理员的权限列表，前端据此显示/隐藏菜单项
2. **新增「角色管理」页面**（super_admin 专用）：查看角色定义、为用户分配角色
3. **用户详情页**：增加「角色」tab，可查看/编辑用户角色（需 `role:assign` 权限）
4. **按钮级权限控制**：删除按钮、编辑按钮根据权限显示/禁用

### 1.3 带来的价值

| 价值维度 | 具体说明 |
|----------|----------|
| **最小权限原则** | 不同岗位分配不同管理权限，降低误操作风险。例如运营人员只能查看用户，不能删除 |
| **审计合规** | 满足 ISO 27001 / 等保二级 / 三级中「职责分离」和「最小授权」条款 |
| **组织扩展** | 团队扩大后可安全委托管理权限，不必人人 superadmin |
| **安全纵深** | 即使管理员 Session 泄露，攻击面受限于该角色权限，而非全部 |
| **可追溯性** | 结合审计日志，可精确追踪「谁用什么角色做了什么操作」 |

---

## 二、审计日志系统

### 2.1 现状问题

所有操作仅输出 stdout 日志，随容器重启丢失，无法：

- 事后追溯「谁在什么时候做了什么」
- 满足合规审计要求
- 排查安全事件（如用户被异常删除、Client Secret 被修改）
- 生成合规报告

### 2.2 实现方案

#### 2.2.1 存储选型

| 方案 | 优点 | 缺点 |
|------|------|------|
| **A. JSON 文件 + 轮转** | 零依赖，部署不变 | 不可查询，大量日志磁盘压力 |
| **B. 复用 PostgreSQL** | 可查询、可聚合、已有基础设施 | OneAuth 需要直连数据库 |
| **C. SQLite 嵌入** | 零外部依赖，可查询 | 并发写入性能有限 |

**推荐方案 B**：引入 OneAuth 自有数据库连接（复用现有 PostgreSQL 实例，新建 `oneauth` 库）。

理由：
- PostgreSQL 已部署（Kratos/Hydra 在用），无新增运维成本
- 支持复杂查询（按时间范围、操作者、操作类型过滤）
- 支持数据导出
- 为后续功能（如 RBAC 持久化、Webhook 配置）奠定数据库基础

#### 2.2.2 数据模型

```sql
-- 审计日志表
CREATE TABLE audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    timestamp   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    actor_id    UUID,                  -- 操作者 Kratos Identity ID
    actor_email VARCHAR(255),          -- 冗余存储操作者邮箱，方便查询展示
    action      VARCHAR(50) NOT NULL,  -- 操作类型，如 user.create, client.delete
    resource    VARCHAR(50) NOT NULL,  -- 资源类型: user, client, scope, role, config
    resource_id VARCHAR(255),          -- 被操作资源的 ID
    detail      JSONB,                 -- 变更详情（before/after diff 或附加信息）
    ip_address  INET,                  -- 操作来源 IP
    user_agent  TEXT                   -- 浏览器 User-Agent
);

-- 索引
CREATE INDEX idx_audit_timestamp ON audit_logs(timestamp DESC);
CREATE INDEX idx_audit_actor ON audit_logs(actor_id);
CREATE INDEX idx_audit_action ON audit_logs(action);
CREATE INDEX idx_audit_resource ON audit_logs(resource, resource_id);
```

环境变量：
```env
ONEAUTH_DSN=postgres://postgres:postgres@postgres:5432/oneauth?sslmode=disable
```

#### 2.2.3 审计事件清单

| 分类 | 事件标识 | 触发时机 |
|------|----------|----------|
| **用户管理** | `user.create` | 管理员创建用户 |
| | `user.update` | 管理员编辑用户信息 |
| | `user.delete` | 管理员删除用户 |
| | `user.block` | 管理员停用用户 |
| | `user.unblock` | 管理员启用用户 |
| **客户端管理** | `client.create` | 创建 OAuth2 客户端 |
| | `client.update` | 编辑客户端配置 |
| | `client.delete` | 删除客户端 |
| **Scope 管理** | `scope.create` | 创建新 Scope |
| | `scope.update` | 编辑 Scope 描述 |
| | `scope.delete` | 删除 Scope |
| **角色管理** | `role.assign` | 为用户分配角色 |
| | `role.revoke` | 撤销用户角色 |
| **会话管理** | `session.revoke` | 管理员撤销用户会话 |
| **认证事件** | `auth.login_success` | 用户登录成功（通过 Kratos webhook 捕获） |
| | `auth.login_failure` | 用户登录失败 |
| | `auth.logout` | 用户登出 |
| | `auth.password_reset` | 用户重置密码 |
| **配置管理** | `config.update` | 管理员修改系统配置 |
| **管理员事件** | `admin.login` | 管理员进入后台 |

#### 2.2.4 后端代码结构

```
internal/
  db/
    postgres.go     — 数据库连接池（使用 pgx/v5）
                       func NewPool(dsn string) (*pgxpool.Pool, error)
    migrate.go      — 自动建表迁移（嵌入 SQL 文件）
                       func RunMigrations(pool *pgxpool.Pool) error

  audit/
    logger.go       — 审计日志记录器
                       type AuditLogger struct { pool *pgxpool.Pool; ch chan AuditEntry }
                       func (l *AuditLogger) Log(ctx context.Context, entry AuditEntry)
                       // 异步写入：entry 发送到 buffered channel，后台 goroutine 批量插入
                       // buffer size: 100，flush interval: 1 秒
    models.go       — 数据模型定义
                       type AuditEntry struct {
                           ActorID    string
                           ActorEmail string
                           Action     string
                           Resource   string
                           ResourceID string
                           Detail     map[string]interface{}
                           IPAddress  string
                           UserAgent  string
                       }
    query.go        — 查询方法
                       func (l *AuditLogger) Query(filter AuditFilter) ([]AuditLog, int, error)
                       func (l *AuditLogger) Export(filter AuditFilter, format string) (io.Reader, error)
    middleware.go   — HTTP 中间件，自动记录 Admin API 调用
                       func AuditMiddleware(logger *AuditLogger) func(http.Handler) http.Handler
                       // 从 context 提取 actor 信息，在 response 完成后异步记录
```

#### 2.2.5 Admin API

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| `GET` | `/admin/api/audit-logs` | `audit:read` | 分页查询审计日志 |
| `GET` | `/admin/api/audit-logs/export` | `audit:read` | CSV 格式导出 |

查询参数：
```
?page=1&per_page=20           — 分页
&start_date=2026-03-01        — 开始时间
&end_date=2026-03-20          — 结束时间
&actor_id=uuid                — 操作者筛选
&action=user.delete           — 操作类型筛选
&resource=client              — 资源类型筛选
&resource_id=xxx              — 资源 ID 筛选
```

#### 2.2.6 前端页面

新增「审计日志」Admin 页面：

- **筛选区域**：时间范围选择器、操作类型下拉、操作者搜索、资源类型下拉
- **日志表格**：时间、操作者、操作、资源、IP 地址
- **详情抽屉**：点击行展开，展示 JSONB 变更详情（before/after diff）
- **导出按钮**：CSV 格式下载

#### 2.2.7 数据保留策略

- 默认保留 180 天
- 通过环境变量 `AUDIT_RETENTION_DAYS` 配置
- 后台定时任务每天清理过期记录
- 导出功能允许归档前手动备份

### 2.3 带来的价值

| 价值维度 | 具体说明 |
|----------|----------|
| **安全事件追溯** | 用户被异常删除、Client Secret 被修改，可精确定位操作者、时间和来源 IP |
| **合规硬性要求** | 等保二级/三级要求操作审计留存不少于 180 天；ISO 27001 要求完整的活动日志 |
| **威胁检测基础** | 短时间大量用户删除、异常 IP 登录等模式可触发告警（后续可接告警系统） |
| **运维排错** | "这个 Client 谁改的？什么时候改的？改了什么？" 一查即知 |
| **责任明确** | 多管理员协作时，每个操作都有明确归属，消除扯皮 |
| **数据库基础** | 为 OneAuth 引入自有数据库连接，为后续功能（Webhook 配置、Consent 历史等）奠定基础 |

---

## 三、MFA/2FA 管理界面

### 3.1 现状问题

Kratos v25.4.0 已在配置中启用了 TOTP 和 WebAuthn 方法，但 OneAuth 前端：

- UserProfile 页面仅有一个「Coming Soon」按钮
- 无 TOTP 设置/绑定/管理 UI
- 无恢复码展示
- 登录流程无 TOTP 二次验证步骤
- 管理员无法查看用户 MFA 状态或为用户重置 MFA

### 3.2 实现方案

#### 3.2.1 技术基础

利用 Kratos 原生 Settings Flow 的 TOTP 方法，OneAuth 只需实现 UI 层：

```
Kratos Settings Flow (method: totp)
├── 未绑定 → 返回 totp_qr (base64 QR code) + totp_secret_key
├── 用户提交 6 位验证码 → Kratos 验证并绑定
├── 绑定成功 → 返回 Recovery Codes（一组一次性恢复码）
└── 已绑定 → 提交验证码可解绑
```

#### 3.2.2 用户侧 — TOTP 设置流程

**启用 TOTP**：
```
1. 用户在 Settings/Security 页面点击「启用 TOTP」
2. 前端发起 Kratos Settings Flow → 获取 flow_id
3. 前端提交 flow (method: totp) → Kratos 返回 QR code
4. 页面展示二维码 + 手动输入密钥（备用）
5. 用户用 Google Authenticator / Microsoft Authenticator 扫码
6. 用户输入 6 位验证码 → 前端提交到 Kratos 验证
7. 验证通过 → Kratos 返回 Recovery Codes
8. 页面展示恢复码列表，提供「复制全部」和「下载 TXT」按钮
9. 用户确认已保存恢复码 → 流程完成
```

**禁用 TOTP**：
```
1. 用户在 Settings/Security 页面点击「禁用 TOTP」
2. 弹出确认对话框，要求输入当前 TOTP 验证码
3. 前端提交 Settings Flow (method: totp, totp_unlink: true)
4. Kratos 验证并解绑 → 完成
```

#### 3.2.3 前端组件

```
web/src/components/Security/
  MFAStatus.tsx        — MFA 状态总览卡片
                          - 显示 TOTP 启用/未启用状态
                          - 启用/禁用操作入口

  TOTPSetup.tsx        — TOTP 绑定向导（Step 组件）
                          Step 1: 展示二维码 + 手动密钥
                          Step 2: 验证码输入 + 确认绑定
                          Step 3: 展示恢复码

  TOTPManage.tsx       — TOTP 管理面板（已绑定状态）
                          - 显示绑定时间
                          - 「重新生成恢复码」按钮
                          - 「禁用 TOTP」按钮

  RecoveryCodes.tsx    — 恢复码展示组件
                          - 码列表（等宽字体）
                          - 「复制全部」按钮
                          - 「下载为 TXT」按钮
                          - 警告提示：恢复码仅展示一次

  TOTPVerify.tsx       — 登录时 TOTP 验证页面
                          - 6 位数字输入框（自动聚焦、自动提交）
                          - 「使用恢复码」链接
                          - 「记住此设备 30 天」复选框（可选）
```

#### 3.2.4 登录流程改造

```
现有登录流程:
  密码/验证码验证 → 登录成功 → 跳转目标页

改造后:
  密码/验证码验证 → 检查 AAL 要求
    ├── 无 TOTP → 登录成功 → 跳转目标页
    └── 有 TOTP → 跳转 /login/totp 页面
                    ├── 输入 TOTP 验证码 → 验证通过 → 登录成功
                    └── 使用恢复码 → 验证通过 → 登录成功 + 提示重新绑定
```

Kratos 会在 Login Flow 返回中包含 `requested_aal: aal2`，前端据此判断是否需要 TOTP 验证。

#### 3.2.5 管理员侧功能

| 功能 | 实现方式 |
|------|----------|
| 查看用户 MFA 状态 | 用户详情页显示 TOTP 绑定状态（通过 Kratos Admin API 读取 credential types） |
| 重置用户 MFA | 调用 Kratos Admin API 删除该用户的 TOTP credential |
| 强制管理员 MFA | 配置项 `ADMIN_REQUIRE_MFA=true`，管理员中间件检查 AAL 级别 |

#### 3.2.6 配置项

```env
# MFA 相关配置
ADMIN_REQUIRE_MFA=false          # 是否强制管理员启用 MFA
MFA_REMEMBER_DEVICE_DAYS=30      # 「记住此设备」天数，0 表示禁用
```

### 3.3 带来的价值

| 价值维度 | 具体说明 |
|----------|----------|
| **账号安全显著提升** | 密码泄露不再等于账号失控，攻击者还需要物理设备 |
| **管理员保护** | 强制管理员 MFA 后，特权账号的安全性大幅提高 |
| **合规要求** | 等保三级明确要求「采用两种或两种以上组合的鉴别技术」 |
| **零成本运营** | TOTP 不依赖 SMS 短信，无额外运营费用 |
| **行业标准** | Google、GitHub、AWS 等均已默认要求/推荐 MFA |
| **利用现有能力** | Kratos 已具备完整 TOTP 后端能力，仅需补齐 UI |

---

## 四、Rate Limiting 限流中间件

### 4.1 现状问题

仅 SMS 发送有简单限流（每小时 N 次/手机号），其他所有端点均无保护：

- 登录接口可被暴力枚举密码
- 注册接口可被批量注册垃圾账号
- Admin API 可被恶意脚本高频调用
- Token Verify 接口可被 DoS 影响依赖服务

### 4.2 实现方案

#### 4.2.1 限流算法

采用**滑动窗口计数器**算法：

- 精度：1 秒粒度
- 窗口：按配置的时间窗口滑动
- 存储：`sync.Map`（单实例部署，内存足够）
- GC：后台 goroutine 定期清理过期条目（每分钟一次）

#### 4.2.2 限流规则配置

存储在 `config/ratelimit.json`（支持热更新）：

```json
{
  "enabled": true,
  "rules": [
    {
      "name": "login",
      "pattern": "/self-service/login",
      "method": "POST",
      "key": "ip",
      "limit": 20,
      "window": "1m",
      "description": "防暴力破解：每 IP 每分钟最多 20 次登录尝试"
    },
    {
      "name": "registration",
      "pattern": "/self-service/registration",
      "method": "POST",
      "key": "ip",
      "limit": 5,
      "window": "1m",
      "description": "防批量注册：每 IP 每分钟最多 5 次注册"
    },
    {
      "name": "sms_recovery",
      "pattern": "/api/recovery/phone/*",
      "method": "POST",
      "key": "ip+phone",
      "limit": 5,
      "window": "1h",
      "description": "防 SMS 轰炸：每 IP+手机号 每小时最多 5 次"
    },
    {
      "name": "token",
      "pattern": "/oauth2/token",
      "method": "POST",
      "key": "client_id",
      "limit": 60,
      "window": "1m",
      "description": "防 Token 滥用：每客户端每分钟最多 60 次"
    },
    {
      "name": "admin_api",
      "pattern": "/admin/api/*",
      "method": "*",
      "key": "session",
      "limit": 120,
      "window": "1m",
      "description": "防 Admin API 滥用：每会话每分钟最多 120 次"
    },
    {
      "name": "token_verify",
      "pattern": "/oauth/token/verify",
      "method": "*",
      "key": "ip",
      "limit": 200,
      "window": "1m",
      "description": "防验证接口过载：每 IP 每分钟最多 200 次"
    },
    {
      "name": "global",
      "pattern": "/*",
      "method": "*",
      "key": "ip",
      "limit": 600,
      "window": "1m",
      "description": "全局兜底保护：每 IP 每分钟最多 600 次"
    }
  ]
}
```

#### 4.2.3 Key 提取函数

| Key 类型 | 提取方式 |
|----------|----------|
| `ip` | `X-Forwarded-For` 首个 IP 或 `RemoteAddr` |
| `session` | Kratos Session ID（从 cookie 或 header） |
| `client_id` | OAuth2 请求中的 `client_id` 参数 |
| `phone` | 请求体中的 phone 字段 |
| `ip+phone` | IP 和 phone 组合键 |

#### 4.2.4 后端代码结构

```
internal/
  ratelimit/
    limiter.go      — 滑动窗口限流器核心实现
                       type SlidingWindowLimiter struct {
                           windows sync.Map  // key → []timestamp
                       }
                       func (l *SlidingWindowLimiter) Allow(key string, limit int, window time.Duration) bool

    middleware.go   — HTTP 中间件
                       func RateLimitMiddleware(config *Config) func(http.Handler) http.Handler
                       // 匹配请求路径 → 找到对应规则 → 提取 key → 检查限流
                       // 超限返回 429 + Retry-After header + JSON error body

    config.go       — 规则配置加载
                       type Config struct { Enabled bool; Rules []Rule }
                       func LoadConfig(path string) (*Config, error)

    keys.go         — Key 提取函数
                       func ExtractIP(r *http.Request) string
                       func ExtractClientID(r *http.Request) string
                       // ...
```

#### 4.2.5 响应格式

超限时返回：
```http
HTTP/1.1 429 Too Many Requests
Retry-After: 30
Content-Type: application/json

{
  "error": "rate_limit_exceeded",
  "message": "请求过于频繁，请稍后再试",
  "retry_after": 30
}
```

#### 4.2.6 账号锁定机制

与限流联动，利用 Kratos `metadata_admin` 实现：

```json
// Identity metadata_admin 中新增字段
{
  "login_failures": 3,
  "locked_until": "2026-03-20T10:30:00Z"
}
```

**锁定规则**：
- 同一账号连续 5 次登录失败 → 锁定 15 分钟
- 锁定期间该账号所有登录尝试直接拒绝（无论密码对错）
- 锁定到期自动解除
- 管理员可手动解锁（通过 Admin API 清除 metadata）

**配置项**：
```env
ACCOUNT_LOCKOUT_THRESHOLD=5       # 失败次数阈值
ACCOUNT_LOCKOUT_DURATION=15m      # 锁定时长
```

#### 4.2.7 监控指标

限流中间件输出结构化日志：
```json
{
  "level": "warn",
  "msg": "rate_limit_triggered",
  "rule": "login",
  "key": "192.168.1.100",
  "current": 21,
  "limit": 20,
  "window": "1m"
}
```

### 4.3 带来的价值

| 价值维度 | 具体说明 |
|----------|----------|
| **暴力破解防护** | 密码猜测攻击成本从「无限制」提升到「每分钟 20 次」，大幅降低成功概率 |
| **SMS 轰炸防护** | 防止验证码接口被恶意调用，避免短信费用损失和用户骚扰 |
| **服务稳定性** | 防止单一来源请求打满后端，保护 Kratos/Hydra 不被过载 |
| **账号安全** | 自动锁定异常登录账号，即使密码已泄露也有缓冲时间 |
| **可观测性** | 限流触发日志为安全监控提供信号（可接入告警系统） |
| **灵活调整** | JSON 配置 + 热更新，发现攻击时可立即调整规则 |

---

## 五、配置热更新

### 5.1 现状问题

当前所有配置变更（UI 主题、限流规则、角色定义等）都需要：

1. SSH 登录服务器 / 修改配置文件
2. 重启 OneAuth 容器
3. 期间服务短暂不可用

对于 Kratos/Hydra 的配置（如新增社交登录、修改 Token TTL），还需要重启对应服务，影响更大。

### 5.2 实现方案

#### 5.2.1 配置分层

| 配置类型 | 存储位置 | 是否可热更新 | 说明 |
|----------|----------|:------------:|------|
| UI Config（主题/Logo/功能开关） | `config/ui-config.json` | ✅ | 已有，改为 watch 模式 |
| Scope 定义 | `config/scopes.json` | ✅ | 已实现 API 修改即生效 |
| 角色定义 | `config/roles.json` | ✅ | 新增 |
| 限流规则 | `config/ratelimit.json` | ✅ | 新增 |
| 数据库连接 / SMS 密钥 | ENV | ❌ | 安全敏感，需重启 |
| 服务端口 / 地址 | ENV | ❌ | 基础设施级，需重启 |
| Kratos 核心配置 | kratos.yml | ❌ | 第三方服务限制 |
| Hydra 核心配置 | hydra.yml | ❌ | 第三方服务限制 |

#### 5.2.2 文件监听机制

使用 `fsnotify` 库监听 `config/` 目录：

```
internal/
  config/
    watcher.go      — 文件变更监听
                       type ConfigWatcher struct {
                           watcher  *fsnotify.Watcher
                           handlers map[string]func()  // filename → reload handler
                       }
                       func (w *ConfigWatcher) Watch(dir string) error
                       func (w *ConfigWatcher) OnChange(filename string, handler func())

    hot_config.go   — 可热更新配置管理
                       type HotConfig struct {
                           uiConfig    atomic.Value  // *UIConfig
                           roles       atomic.Value  // *RoleRegistry
                           rateLimit   atomic.Value  // *RateLimitConfig
                       }
                       func (c *HotConfig) GetUIConfig() *UIConfig
                       func (c *HotConfig) GetRoles() *RoleRegistry
                       func (c *HotConfig) GetRateLimit() *RateLimitConfig
                       // 使用 atomic.Value 实现无锁读取，写入时原子替换
```

**更新流程**：
```
文件变更事件 → fsnotify 触发
    → 读取新文件内容
    → JSON 解析 + 校验（格式错误则跳过并记录错误日志）
    → atomic.Value.Store(newConfig)
    → 记录审计日志（config.update）
    → 输出 info 日志："config reloaded: ratelimit.json"
```

#### 5.2.3 Admin API（配置管理）

| 方法 | 路径 | 权限 | 说明 |
|------|------|------|------|
| `GET` | `/admin/api/config/ui` | `config:read` | 获取当前 UI 配置 |
| `PUT` | `/admin/api/config/ui` | `config:write` | 修改 UI 配置 |
| `GET` | `/admin/api/config/ratelimit` | `config:read` | 获取限流规则 |
| `PUT` | `/admin/api/config/ratelimit` | `config:write` | 修改限流规则 |

API 修改流程：
```
收到 PUT 请求 → 校验 JSON 格式
    → 写入临时文件
    → 原子 rename 替换原文件
    → fsnotify 触发 → 自动热更新
    → 返回 200 + 新配置
```

#### 5.2.4 前端页面

Admin 新增「系统设置」页面（需 `config:read` / `config:write` 权限）：

**Tab 1：UI 配置**
- 主题选择（下拉框，列出 config/themes/ 中的可用主题）
- Logo URL 输入
- 主题色选择（颜色选择器）
- 背景图 URL
- 功能开关（注册链接、忘记密码链接、社交登录等）
- 实时预览区域

**Tab 2：限流规则**
- 规则列表（表格形式）
- 每条规则可编辑：限制次数、时间窗口
- 全局开关（启用/禁用限流）
- 保存后立即生效

**Tab 3：角色管理**（复用 RBAC 角色页面）

### 5.3 带来的价值

| 价值维度 | 具体说明 |
|----------|----------|
| **零停机运维** | UI 配置、限流规则、角色定义修改不再需要重启服务 |
| **降低运维门槛** | 管理员在 Web UI 操作，无需 SSH 登录服务器 |
| **快速响应** | 发现攻击时可立即在管理后台调整限流规则，无需等待部署流程 |
| **配置可追溯** | 所有配置变更记入审计日志，可追踪谁在何时改了什么 |
| **安全性** | 配置文件校验 + 原子写入，避免配置损坏导致服务异常 |

---

## 六、实施路线图

按依赖关系和价值优先级排序，分 5 个阶段实施：

```
Phase 1: 数据库基础 + 审计日志 ────────────── 预计 1~2 周
│
├── 1.1 引入 PostgreSQL 直连（新建 oneauth 库）
│   ├── 添加 pgx/v5 依赖
│   ├── 实现连接池管理 (internal/db/postgres.go)
│   ├── 实现自动迁移 (internal/db/migrate.go)
│   └── docker-compose.yml 新增 oneauth 数据库初始化
│
├── 1.2 审计日志核心
│   ├── 数据模型定义 (internal/audit/models.go)
│   ├── 异步写入实现 (internal/audit/logger.go)
│   ├── 查询/导出实现 (internal/audit/query.go)
│   └── Admin API 中间件 (internal/audit/middleware.go)
│
├── 1.3 审计日志 API + 前端
│   ├── GET /admin/api/audit-logs 端点
│   ├── GET /admin/api/audit-logs/export 端点
│   └── Admin 审计日志页面（筛选+表格+详情+导出）
│
└── 1.4 现有 Admin API 接入审计
    └── 用户/客户端/Scope 操作全部记录审计日志
```

```
Phase 2: 安全加固（Rate Limiting）────────── 预计 1~2 周
│
├── 2.1 限流核心实现
│   ├── 滑动窗口算法 (internal/ratelimit/limiter.go)
│   ├── Key 提取函数 (internal/ratelimit/keys.go)
│   ├── 配置加载 (internal/ratelimit/config.go)
│   └── HTTP 中间件 (internal/ratelimit/middleware.go)
│
├── 2.2 限流规则配置
│   ├── config/ratelimit.json 默认规则
│   └── 中间件注册到 API Server
│
├── 2.3 账号锁定机制
│   ├── 登录失败计数（metadata_admin）
│   ├── 锁定检查中间件
│   └── 管理员手动解锁 API
│
└── 2.4 限流管理（依赖 Phase 5 配置热更新）
    └── 可先跳过前端，Phase 5 统一实现
```

```
Phase 3: RBAC 角色权限 ────────────────────── 预计 1~2 周
│
├── 3.1 PermissionChecker 接口定义（为 Ory Keto 预留扩展点）
│   ├── checker.go — PermissionChecker 接口
│   ├── local_checker.go — 基于本地 JSON 的实现
│   └── ⚠️ 设计要点：中间件只依赖接口，不依赖具体实现
│
├── 3.2 角色定义系统
│   ├── config/roles.json 角色配置文件
│   ├── 角色加载器 (internal/rbac/roles.go)
│   └── 权限判断函数 (internal/rbac/check.go)
│
├── 3.3 权限中间件
│   ├── RequirePermission 中间件 (internal/rbac/middleware.go)
│   ├── adminAuthMiddleware 改造（支持双模式：自验 Session / 信任 Oathkeeper Header）
│   └── 所有 Admin 路由绑定权限
│
├── 3.4 角色管理 API
│   ├── GET /admin/api/roles
│   ├── GET /admin/api/identities/{id}/roles
│   ├── PUT /admin/api/identities/{id}/roles
│   └── 角色变更记录审计日志
│
└── 3.5 前端改造
    ├── /admin/api/me 返回权限列表
    ├── 侧边栏权限动态渲染
    ├── 角色管理页面
    └── 用户详情页角色编辑
```

```
Phase 4: MFA 管理界面 ─────────────────────── 预计 1 周
│
├── 4.1 用户侧 TOTP UI
│   ├── MFAStatus 状态卡片组件
│   ├── TOTPSetup 绑定向导组件
│   ├── TOTPManage 管理面板组件
│   ├── RecoveryCodes 恢复码组件
│   └── 集成到 Settings/Security 页面
│
├── 4.2 登录流程 TOTP 验证
│   ├── TOTPVerify 验证页面
│   ├── Login Flow AAL 检测逻辑
│   └── 恢复码验证路径
│
└── 4.3 管理员侧 MFA 管理
    ├── 用户详情页 MFA 状态展示
    ├── 管理员重置用户 MFA API
    └── 强制管理员 MFA 配置项
```

```
Phase 5: 配置热更新 ───────────────────────── 预计 1 周
│
├── 5.1 文件监听机制
│   ├── fsnotify 集成 (internal/config/watcher.go)
│   ├── HotConfig 原子配置管理 (internal/config/hot_config.go)
│   └── 启动时注册所有可热更新配置文件
│
├── 5.2 配置管理 API
│   ├── GET/PUT /admin/api/config/ui
│   ├── GET/PUT /admin/api/config/ratelimit
│   └── 配置变更记录审计日志
│
└── 5.3 系统设置前端页面
    ├── UI 配置编辑（主题/Logo/功能开关）
    ├── 限流规则编辑
    └── 实时预览 + 保存即生效
```

### 阶段依赖关系

```
Phase 1 (审计日志)
    ↓ [提供数据库基础 + 审计记录能力]
Phase 2 (Rate Limiting) ←── 可与 Phase 3 并行
    ↓
Phase 3 (RBAC) ←── 可与 Phase 2 并行，但审计日志需先就位
    ↓
Phase 4 (MFA UI) ←── 独立，仅依赖 Phase 1 的审计记录
    ↓
Phase 5 (配置热更新) ←── 依赖 Phase 2/3 的配置文件已就位
```

---

## 七、技术选型汇总

| 组件 | 选型 | 版本 | 理由 |
|------|------|------|------|
| **数据库驱动** | `pgx/v5` | v5.x | Go 生态最高性能 PG 驱动，原生支持 JSONB |
| **数据库迁移** | `golang-migrate` | v4.x | 轻量，支持嵌入 SQL 文件（embed.FS） |
| **文件监听** | `fsnotify` | v1.x | Go 标准生态，跨平台（Linux/macOS/Windows） |
| **限流算法** | 滑动窗口 + `sync.Map` | - | 无外部依赖，单实例部署足够 |
| **TOTP** | Kratos 原生 Settings Flow | - | 无需额外库，利用现有 Kratos 能力 |
| **前端组件** | Ant Design 5 | 5.22.x | 保持与现有前端一致 |
| **前端状态** | Zustand | 5.x | 保持与现有前端一致 |

### 关于 Ory 生态组件的选型说明

| 组件 | 当前决策 | 预留方式 | 未来切换成本 |
|------|----------|----------|:------------:|
| **Keto**（权限引擎） | 不引入，自研 LocalChecker | `PermissionChecker` 接口抽象 | 低（实现新接口 + 迁移数据） |
| **Oathkeeper**（API 网关） | 不引入，保持 OneAuth 代理 | `X-User-*` Header 标准 + 双模式中间件 | 低（配置 Access Rules + 信任代理 IP） |
| **Polis**（企业 SSO） | 不引入，无当前需求 | — | 中（需企业许可证 + SAML IdP 对接） |

详细评估分析见本文档「〇、Ory 生态组件评估」章节。

### 新增 Go 依赖

```go
// go.mod 新增
require (
    github.com/jackc/pgx/v5 v5.x.x
    github.com/golang-migrate/migrate/v4 v4.x.x
    github.com/fsnotify/fsnotify v1.x.x
)
```

### 新增环境变量

```env
# Phase 1: 数据库
ONEAUTH_DSN=postgres://postgres:postgres@postgres:5432/oneauth?sslmode=disable

# Phase 2: Rate Limiting
ACCOUNT_LOCKOUT_THRESHOLD=5
ACCOUNT_LOCKOUT_DURATION=15m

# Phase 4: MFA
ADMIN_REQUIRE_MFA=false

# Phase 1: 审计
AUDIT_RETENTION_DAYS=180
```

---

## 八、预期成果

### 8.1 能力评级变化

补齐后 OneAuth 与 Keycloak 的差距显著缩小：

| 能力 | 补齐前 | 补齐后 | 说明 |
|------|:------:|:------:|------|
| 角色权限 | 🔴 | 🟢 | 4 级角色 + 17 项细粒度权限 |
| 审计日志 | 🔴 | 🟢 | 全操作审计 + 查询导出 + 180 天保留 |
| MFA 管理 | 🔴 | 🟢 | TOTP 全流程 + 恢复码 + 管理员管理 |
| 暴力破解防护 | 🔴 | 🟢 | 7 条限流规则 + 账号锁定 |
| 配置管理 | 🔴 | 🟡 | 部分热更新 + Web UI 管理 |
| **整体企业就绪度** | **~35%** | **~70%** | |

### 8.2 剩余差距与 Ory 生态解决路径

补齐以上 5 项后，与 Keycloak 的剩余差距及对应的 Ory 生态解决方案：

| 能力 | 优先级 | 复杂度 | Ory 生态方案 | 自研方案 |
|------|:------:|:------:|:------------:|:--------:|
| SAML 2.0 | 低 | 高 | **Polis**（SAML→OIDC 桥接，需企业许可证） | `crewjam/saml` Go 库（复杂度高） |
| LDAP/AD 目录同步 | 低 | 中 | **Polis SCIM 2.0**（自动同步用户/组） | 定时脚本同步（维护成本高） |
| 资源级细粒度权限 | 中 | 高 | **Keto**（Zanzibar 模型，已预留接口） | 扩展 roles.json 或自建关系表 |
| 统一 API 网关认证 | 中 | 中 | **Oathkeeper**（声明式认证+Header 注入，已预留） | 保持 OneAuth 代理层 |
| 多租户/Realm | 低 | 极高 | **Keto 命名空间** + Kratos 多实例 | 极高复杂度，不推荐自研 |
| 国际化 (i18n) | 中 | 中 | — | react-intl / i18next |
| 用户分组 | 中 | 中 | **Keto 关系元组**（Group#member@User） | Kratos metadata 或自建表 |
| Webhook/事件系统 | 中 | 中 | — | 自研（PG LISTEN/NOTIFY 或消息队列） |
| WebAuthn UI | 低 | 中 | Kratos 原生支持（补前端） | — |

**关键演进路径**：

- **需要企业 SSO** → 引入 Polis（最省力的 SAML/SCIM 方案）
- **权限规模超 1000 条** → 引入 Keto（替换 LocalChecker → KetoChecker，接口已预留）
- **微服务 >3 个** → 引入 Oathkeeper（统一认证网关，Header 注入已预留）
- **多租户需求** → Keto 命名空间隔离 + Oathkeeper 路由 + Kratos 多实例（架构级变更）

这些能力可根据实际业务需求按需补齐。当前 5 个 Phase 已覆盖最高优先级的安全和管理需求，且通过接口抽象和 Header 标准化为 Ory 生态的渐进式引入铺好了路。
