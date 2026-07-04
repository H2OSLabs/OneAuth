# Keycloak 26.2.2 → OneAuth (Kratos + Hydra v25.4.0) 迁移方案

## 1. 目标与范围

- **来源系统**: Keycloak 26.2.2
- **目标系统**: OneAuth
  - 身份管理: Ory Kratos v25.4.0
  - 授权服务: Ory Hydra v25.4.0
- **迁移范围（按 Realm）**:
  - 指定 Realm 下的用户账号（含邮箱、手机号、用户名）
  - 用户状态（启用/禁用）
  - 基本属性（昵称、姓名等）
  - 凭证迁移策略：
    - 密码：**不直接迁移散列**，采用“首次登录重置密码/验证码登录”方案
    - 二因素及其他敏感信息：不迁移
  - 客户端与角色：
    - 用 Hydra OAuth2 客户端替代 Keycloak Client
    - 角色/权限由业务系统自身维护，不从 Keycloak 直接搬迁

不在本次迁移范围内：
- Keycloak 的会话、Token 历史
- Keycloak 内部事件日志
- Keycloak 复杂联邦映射规则

---

## 2. 总体迁移思路

### 2.1 流程概览

1. **导出 Keycloak Realm 数据**（JSON / Admin API）。
2. **编写迁移工具**：解析 Keycloak 用户，映射为 Kratos Identity Schema 结构。
3. **批量创建 Kratos Identity**（使用 Kratos Admin API）。
4. **配置 Hydra 客户端**，确保业务系统通过 Hydra + OneAuth 完成 OAuth2 登录。
5. **切流方案**：
   - 用户下次登录时，通过短信验证码/邮箱验证码或重置密码完成首次登录；
   - 之后完全使用 OneAuth（Kratos + Hydra）。

### 2.2 密码与登录策略

为避免直接迁移密码散列、以及不同密码算法/策略带来的兼容问题，推荐：

- **密码策略**：
  - 不复制 Keycloak 的密码散列。
  - Kratos 中导入的 Identity **不带 password credential**，或者保留但不对外暴露。
- **登录路径**：
  - Web 端/移动端引导用户使用：
    - 手机验证码登录；或
    - 邮箱验证码登录；
  - 登录成功后，鼓励用户在“设置/安全中心”中设置新的密码。

这样可以保证：
- 不需要处理不同加盐/算法的密码迁移问题；
- 用一次“强制安全升级”的方式提高整体密码安全水平。

---

## 3. 数据模型映射

### 3.1 Keycloak 用户结构（简化）

典型的 Keycloak 用户（Admin REST `GET /admin/realms/{realm}/users`）包含：

- `id`: 用户 ID
- `username`
- `email`, `emailVerified`
- `enabled`
- `firstName`, `lastName`
- `attributes`: 自定义属性（如 `phone_number`、`display_name` 等）
- `realmRoles`, `clientRoles`

### 3.2 Kratos Identity Schema（当前项目）

结合 `kratos/identity.schema.json` 与 test 配置中的 base64 schema，关键 traits 如：

- `traits.email`: 作为密码登录和 code 登录 identifier，via email
- `traits.phone`: 作为 code 登录 identifier，via SMS
- `traits.username`: 可选用户名
- 可能存在的 `traits.name` / `traits.display_name` 等

示例（简化）：

```json
{
  "schema_id": "default",
  "traits": {
    "email": "user@example.com",
    "phone": "+8613800138000",
    "username": "user123",
    "name": {
      "first": "First",
      "last": "Last"
    }
  }
}
```

### 3.3 映射规则

| Keycloak 字段                | Kratos traits 字段            | 说明 |
|-----------------------------|-------------------------------|------|
| `username`                  | `traits.username`             | 若无则可用 email/phone 代替 |
| `email`                     | `traits.email`                | 需符合 email 格式 |
| `emailVerified`             | `verifiable_addresses`        | Kratos 内部根据 schema + `verification.via` 处理 |
| `attributes.phone` / `phone_number` | `traits.phone`         | 需转为 E.164（如 `+86138...`） |
| `firstName` + `lastName`    | `traits.name.first/last`      | 若 schema 已定义 |
| `enabled`                   | Kratos identity `state`/自定义 flag | 可选，通常映射为 active/disabled or trait |
| `id` (Keycloak UID)         | 自定义 `metadata_public` 或外部映射表 | 用于后续对齐审计 |

---

## 4. 实际迁移步骤

### 4.1 步骤一：导出 Keycloak Realm 用户

使用 Keycloak Admin CLI 或 REST API，从指定 Realm 导出用户列表：

```bash
# 示例：通过 Admin REST 导出用户（需要 admin token）
REALM="your-realm"
KEYCLOAK_BASE="https://keycloak.example.com"
TOKEN="<admin-access-token>"

curl -sS \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  "$KEYCLOAK_BASE/admin/realms/$REALM/users?max=50000" \
  > keycloak-$REALM-users.json
```

如需导出自定义属性（如手机号），请确认这些属性在 `attributes` 中存在，例如 `attributes.phone_number[0]`。

### 4.2 步骤二：编写迁移工具（Go 示例）

在 `cmd` 或 `internal/tools` 下可新增一个小工具，例如 `cmd/keycloak-migrate`：

主要功能：

1. 读取 `keycloak-<realm>-users.json`；
2. 按上述映射规则构造 Kratos identity payload；
3. 调用 Kratos Admin API `POST /admin/identities` 批量创建；
4. 记录迁移映射关系（Keycloak ID → Kratos Identity ID）。

伪代码结构示例：

```go
// 伪代码示例，仅为结构说明

type KeycloakUser struct {
    ID         string                 `json:"id"`
    Username   string                 `json:"username"`
    Email      string                 `json:"email"`
    EmailVerified bool                `json:"emailVerified"`
    Enabled    bool                   `json:"enabled"`
    FirstName  string                 `json:"firstName"`
    LastName   string                 `json:"lastName"`
    Attributes map[string][]string    `json:"attributes"`
}

type KratosIdentity struct {
    SchemaID string                 `json:"schema_id"`
    Traits   map[string]any         `json:"traits"`
    // 可选: MetadataPublic map[string]any `json:"metadata_public"`
}

func migrateUser(u KeycloakUser) (*KratosIdentity, error) {
    traits := map[string]any{}

    if u.Email != "" {
        traits["email"] = u.Email
    }

    // phone 可能在 attributes.phone 或 phone_number 中
    if phones, ok := u.Attributes["phone_number"]; ok && len(phones) > 0 {
        traits["phone"] = normalizeE164(phones[0])
    }

    if u.Username != "" {
        traits["username"] = u.Username
    } else if u.Email != "" {
        traits["username"] = u.Email
    }

    name := map[string]string{}
    if u.FirstName != "" {
        name["first"] = u.FirstName
    }
    if u.LastName != "" {
        name["last"] = u.LastName
    }
    if len(name) > 0 {
        traits["name"] = name
    }

    id := &KratosIdentity{
        SchemaID: "default",
        Traits:   traits,
    }

    return id, nil
}

func createKratosIdentity(baseURL string, id *KratosIdentity) (string, error) {
    // 调用 Kratos Admin API: POST /admin/identities
}
```

> 备注：如果项目已经有 `internal/kratos/client.go` 等封装，可以在现有 client 基础上增加 `CreateIdentity` 方法，避免重复造轮子。

### 4.3 步骤三：调用 Kratos Admin API 创建 Identity

Kratos Admin API 示例（HTTP）：

```bash
KRATOS_ADMIN="http://localhost:4434"  # 或 test/prod 环境的 admin URL

curl -X POST "$KRATOS_ADMIN/admin/identities" \
  -H "Content-Type: application/json" \
  -d '{
    "schema_id": "default",
    "traits": {
      "email": "user@example.com",
      "phone": "+8613800138000",
      "username": "user123"
    }
  }'
```

批量迁移时需要：

- 控制 QPS，避免打爆 Kratos；
- 对失败用户记录日志或输出到 CSV，方便重试；
- 先在测试环境完整跑通一遍，再迁到正式环境。

### 4.4 步骤四：Hydra 客户端与 OneAuth 登录

这部分与现有 OneAuth / Synnovator OAuth2 集成方案一致：

- 为业务系统在 Hydra 中创建对应 OAuth2 客户端；
- 前端统一跳转 OneAuth 登录页；
- 登录成功后通过 Hydra 将 Kratos Session 转换为 OAuth2 Token，业务后端用 Bearer Token + introspect 验证。

无需从 Keycloak 迁移 client 配置，而是根据现有 OneAuth/Hydra 规范重新创建。

---

## 5. 切换与回滚策略

### 5.1 切换步骤（测试环境 → 生产）

1. 在测试环境完成一次完整迁移演练：
   - 从 Keycloak test realm 导出用户；
   - 导入 Kratos test 实例；
   - 前端/后端切换到 OneAuth 登录；
   - 验证手机/邮箱验证码登录 + 首次密码设置流程。
2. 通过后：在生产环境执行：
   - 冻结 Keycloak 相关修改窗口（例如只读，避免期间新增用户丢失）；
   - 导出生产 Realm 用户 JSON；
   - 在 Kratos 生产实例中执行迁移工具；
   - 配置并确认 Hydra 客户端与 OneAuth 域名；
   - 将前端登录入口切换到 OneAuth 登录页。

### 5.2 回滚策略

- 迁移过程中 **不会删除 Keycloak 数据**，只是在 Kratos 中创建新 identity；
- 切换后如发现严重问题，可临时将前端/后端登录入口切回 Keycloak；
- Keycloak 与 OneAuth 并行期：
  - 建议限制 Keycloak 上的新注册，避免长期双写；
  - 观察期结束后再正式下线 Keycloak Realm。

---

## 6. 与现有迁移方案的差异与改进

项目中已有部分 Keycloak → OneAuth 迁移思路，但主要问题有：

- 依赖旧版本 Ory（早期 Kratos/Hydra API）；
- 尝试迁移密码散列或使用 Admin API 直接创建会话，跟 v25.4.0 行为不完全兼容；
- 未充分利用当前 OneAuth 已提供的“手机验证码/邮箱验证码登录 + 设置密码”流程。

本方案的改进：

1. **完全基于 v25.4.0 Admin API**：仅创建 Identity，不依赖已废弃的 Admin 会话接口。
2. **密码不迁移**：简化实现，避免密码算法兼容与安全风险。
3. **登录体验对齐现有 OneAuth**：
   - 用户用原手机号/邮箱登录；
   - 若账号不存在，前端自动跳转到注册页（已在 `LoginForm` 中实现账号不存在分支）；
   - 已迁移用户可以直接收码登录并设置新密码。
4. **代码层可复用性高**：迁移工具以 Go 实现，调用现有 `internal/kratos` client，未来可复用到其他 Realm/系统的迁移。

---

## 7. 后续工作与建议

1. **实现与落地迁移工具**：
   - 建议在 `cmd/keycloak-migrate/` 下创建独立 CLI；
   - 支持参数：`--realm`, `--input`, `--kratos-admin-url`, `--dry-run` 等。
2. **补充监控与审计**：
   - 记录 Keycloak ID → Kratos ID 对照表；
   - 统计迁移成功/失败数量与原因。
3. **用户沟通与文案**：
   - 在登录页增加“系统升级提示”：
     - 提醒用户使用短信/邮箱验证码完成首次登录；
     - 完成后建议设置登录密码。
4. **逐步下线 Keycloak**：
   - 观察期内保留只读访问；
   - 确认所有关键集成已迁移后，关闭对应 Realm。

---

**文档状态**: 草案（基于 Kratos/Hydra v25.4.0 与当前 OneAuth 架构）

**建议**: 在完成实际迁移工具开发和一次完整演练后，更新本文件为“最终版”，补充具体命令示例与实际问题记录。
