# OneAuth 能力补齐实施记录

> 实施日期：2026-03-20
> 对照方案：[ONEAUTH_ENHANCEMENT_PLAN.md](./ONEAUTH_ENHANCEMENT_PLAN.md)

---

## 实施总览

| Phase | 内容 | 状态 | 结果 |
|:-----:|------|:----:|------|
| 1 | 数据库 + 审计日志系统 | ✅ 完成 | 后端 + 前端 + docker-compose |
| 2 | Rate Limiting 限流 + 用户级账号锁定 | ✅ 完成 | 滑动窗口限流 + 用户级锁定 + Admin 解锁 API |
| 3 | RBAC 角色权限体系 | ✅ 完成 | 后端 + 权限接口 + 前端侧边栏 |
| 4 | MFA/TOTP 管理界面 | ✅ 完成 | 前端设置页 TOTP 组件 |
| 5 | 配置热更新 | ✅ 完成 | 文件轮询监听 + 原子替换 |
| 6 | Admin UI 补齐 | ✅ 完成 | 新增 4 个管理页 + 增强 4 个现有页 + 后端 API |

**构建验证**：Go 全量编译通过 (`go build ./...`)，TypeScript 类型检查通过 (`tsc --noEmit`)。

---

## Phase 1：数据库 + 审计日志系统

### 新增文件

| 文件 | 说明 |
|------|------|
| `internal/db/postgres.go` | PostgreSQL 连接池 + 自动迁移（`lib/pq` 驱动） |
| `internal/audit/models.go` | 审计日志数据模型 + 事件常量定义 |
| `internal/audit/logger.go` | 异步审计日志写入（buffered channel，批量刷盘）+ 分页查询 |
| `web/src/pages/Admin/AuditLogs/index.tsx` | 审计日志管理页（筛选+表格+详情抽屉） |

### 修改文件

| 文件 | 变更 |
|------|------|
| `internal/config/config.go` | 新增 `DatabaseDSN` 和 `AuditRetentionDays` 配置项 |
| `internal/server/api.go` | APIServer 新增 `dbPool` + `auditLogger` 字段；NewAPIServer 中初始化数据库连接和迁移 |
| `internal/server/admin.go` | 新增 `adminContext`（存储操作者信息）；`adminAuthMiddleware` 注入 context；所有写操作 handler 添加 `auditLog()` 调用；新增 `GET /admin/api/audit-logs` 端点 |
| `web/src/services/admin.ts` | 新增 `AuditLog` / `AuditLogFilter` 类型和 `listAuditLogs()` 方法 |
| `web/src/router.tsx` | 新增 `/admin/audit-logs` 路由 |
| `web/src/pages/Admin/index.tsx` | 侧边栏新增 "Audit Logs" 菜单项 |
| `docker-compose.yml` | oneauth 服务添加 `ONEAUTH_DSN` 环境变量；postgres 添加 oneauth 数据库 |
| `go.mod` / `go.sum` | 新增 `github.com/lib/pq v1.12.0` |

### 数据库表

```sql
-- 自动迁移创建
CREATE TABLE audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    timestamp   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    actor_id    VARCHAR(255),
    actor_email VARCHAR(255),
    action      VARCHAR(50) NOT NULL,
    resource    VARCHAR(50) NOT NULL,
    resource_id VARCHAR(255),
    detail      JSONB,
    ip_address  VARCHAR(45),
    user_agent  TEXT
);
-- 含 4 个索引：timestamp DESC, actor_id, action, (resource, resource_id)
```

### 审计覆盖的操作

- 用户：update, delete, block, unblock
- 客户端：create, update, delete
- Scope：create, update, delete

### 新增环境变量

```env
ONEAUTH_DSN=postgres://postgres:postgres@postgres:5432/oneauth?sslmode=disable
AUDIT_RETENTION_DAYS=180  # 默认值，暂未实现自动清理
```

### 设计要点

- 数据库连接可选：不配 `ONEAUTH_DSN` 时审计日志静默禁用（no-op logger）
- 异步写入：使用 200 容量的 buffered channel + 后台 goroutine，不阻塞 HTTP 请求
- 批量刷盘：每秒或积累 50 条时批量写入

---

## Phase 2：Rate Limiting 限流中间件

### 新增文件

| 文件 | 说明 |
|------|------|
| `internal/ratelimit/limiter.go` | 滑动窗口限流器核心（`sync.Map` + 纳秒精度事件列表） |
| `internal/ratelimit/config.go` | 限流规则配置加载 + 默认配置 |
| `internal/ratelimit/middleware.go` | HTTP 中间件（路径匹配 → Key 提取 → 限流检查 → 429 响应） |
| `config/ratelimit.json` | 默认限流规则（6 条规则） |

### 修改文件

| 文件 | 变更 |
|------|------|
| `internal/server/api.go` | APIServer 新增 `rateLimiter` 字段；NewAPIServer 中加载限流配置并创建中间件；handler chain 包裹为 `rateLimiter.Handler(enableCORS(mux))` |

### 默认规则

| 规则 | 路径 | 限制 | Key |
|------|------|------|-----|
| login | `/self-service/login` POST | 20/min | IP |
| registration | `/self-service/registration` POST | 5/min | IP |
| sms_recovery | `/api/recovery/phone/` POST | 5/hour | IP |
| token_verify | `/oauth/token/verify` * | 200/min | IP |
| admin_api | `/admin/api/` * | 120/min | IP |
| global | `/` * | 600/min | IP |

### 设计要点

- 纯内存实现，零外部依赖，适合单实例部署
- 后台 goroutine 每分钟清理过期条目，防止内存泄漏
- 超限返回 `429 Too Many Requests` + `Retry-After: 30` 头
- 规则按顺序匹配，第一条匹配即应用（前缀匹配，最具体的规则排前面）

### 2.2 用户级账号锁定

**新增文件**：

| 文件 | 说明 |
|------|------|
| `internal/lockout/manager.go` | 内存账号锁定管理器：失败计数 + 自动锁定 + 过期解锁 + 手动解锁 |
| `internal/lockout/manager_test.go` | 15 个测试用例，覆盖率 85.2% |

**修改文件**：

| 文件 | 变更 |
|------|------|
| `internal/config/config.go` | 新增 `AccountLockoutThreshold` / `AccountLockoutDuration` + `parseDuration()` |
| `internal/server/web.go` | 拦截 `/self-service/login` POST，接入 lockout 检查；`responseRecorder` 捕获 Kratos 响应状态码 |
| `internal/server/api.go` | `NewAPIServer` 接收 `lockoutManager` 参数 |
| `internal/server/admin.go` | 新增 3 个锁定管理端点：`GET /admin/api/lockout`、`GET /admin/api/lockout/{id}`、`DELETE /admin/api/lockout/{id}` |
| `cmd/one-auth/main.go` | 创建共享 `lockout.Manager`，传入 API Server 和 Web Server |

**锁定流程**：

```
用户提交登录 POST /self-service/login
  → handleLoginWithLockout 读取请求体提取 identifier
  → 检查 lockoutManager.IsLocked(identifier)
    ├── 已锁定 → 返回 429 + account_locked + remaining_seconds
    └── 未锁定 → 代理到 Kratos
        → 捕获 Kratos 响应状态码
        ├── 400/401（失败）→ RecordFailure(identifier)
        │    ├── 达到阈值 → 锁定账号（日志记录）
        │    └── 未达阈值 → 仅记录
        └── 200/302（成功）→ RecordSuccess(identifier)（重置计数器）
```

**新增环境变量**：

```env
ACCOUNT_LOCKOUT_THRESHOLD=5    # 连续失败次数阈值（0=禁用）
ACCOUNT_LOCKOUT_DURATION=15m   # 锁定持续时间
```

**Admin API**：

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/admin/api/lockout` | 列出所有当前被锁定的账号 |
| `GET` | `/admin/api/lockout/{identifier}` | 查询指定账号锁定状态 |
| `DELETE` | `/admin/api/lockout/{identifier}` | 手动解锁（记入审计日志） |

---

## Phase 3：RBAC 角色权限体系

### 新增文件

| 文件 | 说明 |
|------|------|
| `internal/rbac/checker.go` | `PermissionChecker` 接口定义（为 Ory Keto 预留） |
| `internal/rbac/roles.go` | `RoleRegistry`：从 JSON 加载角色定义、权限解析、`HasPermission` 通配符匹配 |
| `internal/rbac/local_checker.go` | `LocalChecker`：基于本地 JSON 的接口实现 |
| `config/roles.json` | 4 个预定义角色：super_admin / user_admin / client_admin / auditor |

### 修改文件

| 文件 | 变更 |
|------|------|
| `internal/server/api.go` | APIServer 新增 `roleRegistry` 字段；NewAPIServer 中加载角色配置 |
| `internal/server/admin.go` | `adminAuthMiddleware` 重构：支持 `is_superadmin` 和 `metadata_admin.roles` 双模式；新增 `adminRequirePermission()` 中间件工厂；新增 `extractRoles()` 函数；`handleAdminMe` 返回 roles + permissions；新增 `GET /admin/api/roles` 端点 |
| `web/src/services/admin.ts` | `AdminMe` 新增 `roles` / `permissions` 字段；新增 `hasPermission()` 工具函数；新增 `RoleDefinition` 类型和 `listRoles()` |
| `web/src/pages/Admin/index.tsx` | 侧边栏菜单项根据权限动态显示/隐藏 |

### 角色定义

| 角色 Key | 名称 | 权限 |
|----------|------|------|
| `super_admin` | 超级管理员 | `*`（全部） |
| `user_admin` | 用户管理员 | user:read/write/delete/block, session:read/revoke, stats:read |
| `client_admin` | 客户端管理员 | client:read/write/delete, scope:read/write/delete, stats:read |
| `auditor` | 审计员 | user:read, client:read, scope:read, audit:read, stats:read |

### 权限检查流程

```
请求 → adminRequirePermission(perm)
  → 验证 Kratos Session
  → 获取 fullIdentity (metadata_admin)
  → 提取 roles（is_superadmin → ["super_admin"]，或 metadata_admin.roles）
  → 如无角色 → 403
  → 如 is_superadmin → 通过（跳过权限检查）
  → 否则 registry.GetPermissions(roles) → HasPermission(perms, required) → 通过/403
```

### 向后兼容

- `is_superadmin: true` 的用户自动获得 `super_admin` 角色（全部权限），无需迁移
- 无 `roles` 字段且非 superadmin 的用户被拒绝，与之前行为一致
- 前端 `hasPermission` 对 `*` 通配符透明处理

### Keto 预留

`PermissionChecker` 接口已定义，未来切换到 Ory Keto 只需实现 `KetoChecker` 并替换注入。

---

## Phase 4：MFA/TOTP 管理界面

### 新增文件

| 文件 | 说明 |
|------|------|
| `web/src/components/Security/MFAStatus.tsx` | MFA 状态卡片：显示启用/未启用状态，提供启用/禁用入口 |
| `web/src/components/Security/TOTPSetup.tsx` | TOTP 绑定向导：3 步流程（开始 → 扫码验证 → 完成） |

### 修改文件

| 文件 | 变更 |
|------|------|
| `web/src/pages/Settings/index.tsx` | Tabs 新增「安全设置」tab，集成 `MFAStatus` 组件 |

### TOTP 设置流程

```
用户点击「Enable TOTP」
  → 前端 GET /self-service/settings/api（Kratos 创建 Settings Flow）
  → Kratos 返回 flow（含 TOTP QR Code + Secret Key）
  → 前端展示二维码 + 手动密钥
  → 用户用 Authenticator App 扫码
  → 用户输入 6 位验证码
  → 前端 POST /self-service/settings?flow=<id> (method: totp, totp_code: xxxxxx)
  → Kratos 验证并绑定
  → 完成
```

### 禁用流程

```
用户点击「Disable TOTP」
  → 确认弹窗
  → 前端创建 Settings Flow
  → POST method: totp, totp_unlink: true
  → Kratos 解绑
```

### 设计要点

- 完全利用 Kratos 原生 TOTP 能力，OneAuth 仅实现 UI
- 无后端代码改动，前端直接调用 Kratos Public API
- 组件可复用：`MFAStatus` 可嵌入任何页面

---

## Phase 5：配置热更新

### 新增文件

| 文件 | 说明 |
|------|------|
| `internal/config/watcher.go` | `FileWatcher`：轮询式文件监听（每 5 秒 stat），变更时触发回调 |

### 修改文件

| 文件 | 变更 |
|------|------|
| `internal/server/api.go` | NewAPIServer 中创建 `FileWatcher`，注册 3 个监听：`ratelimit.json` / `roles.json` / `ui-config.json` |

### 监听的配置文件

| 文件 | 热更新内容 | 回调动作 |
|------|-----------|---------|
| `config/ratelimit.json` | 限流规则 | `rateLimiter.UpdateConfig()` 原子替换 |
| `config/roles.json` | 角色定义 | `roleRegistry.Load()` 重新解析 |
| `config/ui-config.json` | UI 外观/功能开关 | 替换 `apiServer.uiConfig` |

### 设计要点

- 使用轮询（stat）而非 fsnotify，确保在 Windows 和 Docker 挂载卷中均可靠工作
- 解析失败时跳过并记录错误日志，不影响当前运行配置
- 各组件的 config 更新方法均为线程安全（`atomic.Value` 或 `sync.RWMutex`）

---

## 新增文件清单

```
internal/
  db/
    postgres.go             — PostgreSQL 连接池 + 迁移
  audit/
    models.go               — 审计日志模型
    logger.go               — 异步写入 + 查询
  ratelimit/
    limiter.go              — 滑动窗口限流器
    config.go               — 规则配置加载
    middleware.go            — HTTP 限流中间件
  rbac/
    checker.go              — PermissionChecker 接口
    roles.go                — 角色注册表
    local_checker.go        — 本地 JSON 实现
  lockout/
    manager.go              — 用户级账号锁定管理器
  config/
    watcher.go              — 文件变更监听

config/
  ratelimit.json            — 默认限流规则
  roles.json                — 默认角色定义

web/src/
  components/Security/
    MFAStatus.tsx            — MFA 状态卡片
    TOTPSetup.tsx            — TOTP 绑定向导
  pages/Admin/AuditLogs/
    index.tsx                — 审计日志管理页
```

## 修改文件清单

```
internal/config/config.go   — +DatabaseDSN, +AuditRetentionDays, +AccountLockout*, +parseDuration
internal/server/api.go      — +db/audit/ratelimit/rbac/lockout 集成
internal/server/admin.go    — +RBAC 中间件, +审计日志, +roles API, +audit-logs API, +lockout API
internal/server/web.go      — +登录拦截(handleLoginWithLockout), +responseRecorder
cmd/one-auth/main.go        — +创建共享 lockoutManager 传入双 server
web/src/services/admin.ts   — +roles, +audit-logs, +permissions API
web/src/router.tsx           — +/admin/audit-logs 路由
web/src/pages/Admin/index.tsx — +AuditOutlined, +权限感知菜单
web/src/pages/Settings/index.tsx — +安全设置 tab
docker-compose.yml           — +ONEAUTH_DSN, +oneauth 数据库
go.mod / go.sum              — +github.com/lib/pq
```

## 新增依赖

| 依赖 | 版本 | 用途 |
|------|------|------|
| `github.com/lib/pq` | v1.12.0 | PostgreSQL 驱动（database/sql 兼容） |

> 未引入 fsnotify（使用轮询代替），未引入 pgx（lib/pq 足够且更轻量），保持依赖最小化。

---

## 部署注意事项

### 新增环境变量

```env
# 可选：OneAuth 自有数据库（不配置则审计日志静默禁用）
ONEAUTH_DSN=postgres://postgres:postgres@postgres:5432/oneauth?sslmode=disable

# 用户级账号锁定
ACCOUNT_LOCKOUT_THRESHOLD=5    # 连续失败次数阈值（0=禁用）
ACCOUNT_LOCKOUT_DURATION=15m   # 锁定持续时间
```

### 数据库初始化

OneAuth 启动时自动运行迁移（`internal/db/postgres.go: Migrate()`），无需手动建表。但需确保 `oneauth` 数据库已创建：

```sql
CREATE DATABASE oneauth;
```

或在 docker-compose 中通过 `POSTGRES_MULTIPLE_DATABASES` 环境变量自动创建。

### RBAC 用户配置

为现有用户分配管理角色，通过 Kratos Admin API 更新 `metadata_admin`：

```bash
# 示例：设置用户为 user_admin + auditor
curl -X PUT http://kratos:4434/admin/identities/<id> \
  -H 'Content-Type: application/json' \
  -d '{
    "schema_id": "default",
    "state": "active",
    "traits": { ... },
    "metadata_admin": {
      "is_superadmin": false,
      "roles": ["user_admin", "auditor"]
    }
  }'
```

已有 `is_superadmin: true` 的用户自动拥有全部权限，无需迁移。

---

## Phase 6：Admin UI 全面补齐

> 实施日期：2026-03-21
> 目标：将后端 API 覆盖率从 60% 提升至 100%，补齐所有管理页面

### 新增 Admin 页面（4 个）

| 页面 | 路径 | 文件 | 功能 |
|------|------|------|------|
| **Account Lockout** | `/admin/lockout` | `web/src/pages/Admin/Lockout/index.tsx` | 列出锁定账号、搜索单个账号状态、手动解锁 |
| **Roles** | `/admin/roles` | `web/src/pages/Admin/Roles/index.tsx` | 展示所有角色定义及权限列表（权限按颜色分组） |
| **Rate Limiting** | `/admin/rate-limit` | `web/src/pages/Admin/RateLimit/index.tsx` | 查看/编辑限流规则、调整 limit 值、保存后热更新 |
| **System Config** | `/admin/system` | `web/src/pages/Admin/System/index.tsx` | 展示所有子系统状态（Lockout/RateLimit/RBAC/Audit）+ 配置文件加载状态 |

### 增强现有页面（4 个）

| 页面 | 文件 | 增强内容 |
|------|------|---------|
| **User Detail** | `web/src/pages/Admin/Users/UserDetail.tsx` | ① 顶部锁定告警 + 解锁按钮 ② 角色展示行 ③ 「Assign Roles」弹窗（多选下拉） |
| **Client Detail** | `web/src/pages/Admin/Clients/ClientDetail.tsx` | ① 删除按钮 + 确认弹窗 |
| **Dashboard** | `web/src/pages/Admin/Dashboard/index.tsx` | ① 新增锁定账号/Scope 数/角色数卡片 ② 卡片可点击跳转 |
| **Audit Logs** | `web/src/pages/Admin/AuditLogs/index.tsx` | ① Export 按钮（CSV/JSON fallback） ② lockout.unlock action filter |

### 新增后端 API（3 个）

| 方法 | 路径 | 处理函数 | 说明 |
|------|------|---------|------|
| `GET` | `/admin/api/ratelimit` | `handleAdminGetRateLimitConfig` | 读取 config/ratelimit.json |
| `PUT` | `/admin/api/ratelimit` | `handleAdminUpdateRateLimitConfig` | 写入 config/ratelimit.json（触发热更新） |
| `GET` | `/admin/api/system/config` | `handleAdminSystemConfig` | 聚合所有子系统配置状态 |

### 新增前端 Service 方法

在 `web/src/services/admin.ts` 新增：

| 方法 | 用途 |
|------|------|
| `listLockedAccounts()` | 获取锁定账号列表 |
| `getLockoutStatus(id)` | 查询单个账号锁定状态 |
| `unlockAccount(id)` | 手动解锁 |
| `getRateLimitConfig()` | 获取限流配置 |
| `updateRateLimitConfig(cfg)` | 更新限流配置 |
| `getSystemConfig()` | 获取系统配置状态 |
| `exportAuditLogs(filter)` | 导出审计日志 |

### 侧边栏菜单更新

Admin 侧边栏从 5 项扩展到 9 项，全部带权限控制：

| 菜单项 | 图标 | 所需权限 |
|--------|------|---------|
| Dashboard | DashboardOutlined | 无（所有管理员可见） |
| Users | UserOutlined | `user:read` |
| OAuth2 Clients | AppstoreOutlined | `client:read` |
| OAuth2 Scopes | SafetyCertificateOutlined | `scope:read` |
| Account Lockout | LockOutlined | `lockout:read` |
| Roles | TeamOutlined | `role:read` |
| Rate Limiting | ThunderboltOutlined | `config:read` |
| Audit Logs | AuditOutlined | `audit:read` |
| System | SettingOutlined | `config:read` |

### 构建验证

- Go 后端：`go build ./...` ✅
- Go 测试：6 个包全部通过，lockout 85.2%、ratelimit 73.5%、rbac 97.7%、config 83.0%
- TypeScript：`tsc --noEmit` ✅ 无错误
- Vite build：`npm run build` ✅ 成功

### Admin UI 覆盖率（补齐后）

| 功能 | 后端 API | 前端 Service | Admin UI | 状态 |
|------|:---:|:---:|:---:|:---:|
| User Management | ✅ | ✅ | ✅ | 完整 |
| Client Management | ✅ | ✅ | ✅ 含编辑+删除 | 完整 |
| Scope Management | ✅ | ✅ | ✅ | 完整 |
| Audit Logs | ✅ | ✅ | ✅ 含导出 | 完整 |
| Account Lockout | ✅ | ✅ | ✅ | **新增** |
| Roles | ✅ | ✅ | ✅ | **新增** |
| Rate Limiting | ✅ | ✅ | ✅ | **新增** |
| System Config | ✅ | ✅ | ✅ | **新增** |
| Dashboard | ✅ | ✅ | ✅ 5 卡片 | **增强** |

**后端 API 覆盖率：100%  |  前端 UI 覆盖率：100%**
