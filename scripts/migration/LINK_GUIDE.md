# Backend 用户与 Kratos 关联指南

**适用场景**: 用户数据已从 Keycloak 迁移到 Kratos，但 Backend 数据库还未关联

---

## 📋 场景说明

### 您的情况

```
Keycloak  →  OneAuth (Kratos)  ✅ 已迁移
   ↓
Backend   →  OneAuth (Kratos)  ❌ 未关联
```

**问题**:
- Backend 数据库中只有 `external_ids.keycloak`
- Backend 数据库缺少 `external_ids.kratos`
- 无法将 Backend 用户与 Kratos 身份关联

**解决**:
- 在 Kratos 中**查找**已存在的 Identity（不创建新的）
- 将 Kratos ID 写回 Backend 数据库

---

## 🚀 快速使用

### 1. 安装依赖

```bash
npm install tsx pg @ory/kratos-client dotenv
```

### 2. 配置环境变量

```bash
export BACKEND_DATABASE_URL="postgresql://postgres:postgres@localhost:5432/synnovator_dev"
export KRATOS_ADMIN_URL="http://localhost:4434"
```

### 3. 模拟运行（推荐）

```bash
DRY_RUN=true tsx scripts/migration/link-backend-to-kratos.ts
```

### 4. 正式执行

```bash
tsx scripts/migration/link-backend-to-kratos.ts
```

---

## 🔍 查找逻辑

脚本会按以下优先级查找 Kratos Identity：

### 1. 通过 Keycloak ID（最准确）

```typescript
// 在 Kratos Identity 的 metadata_public 中查找
identity.metadata_public.keycloak_id === backend_user.external_ids.keycloak
```

### 2. 通过 Email

```typescript
// 使用 Kratos Admin API 查找
GET /admin/identities?credentials_identifier={email}
```

### 3. 通过 Phone

```typescript
// 使用 Kratos Admin API 查找
GET /admin/identities?credentials_identifier={phone}
```

---

## 📊 输出示例

```
============================================================
Backend 用户与 OneAuth (Kratos) 关联脚本
============================================================
Backend 数据库: postgresql://postgres:***@localhost:5432/synnovator_dev
Kratos Admin API: http://localhost:4434
模拟运行 (DRY_RUN): 是
============================================================

⚠️  注意: 当前为模拟运行模式，不会实际修改数据

📡 连接 Backend 数据库...
✅ 连接成功

📊 获取 Backend 用户列表...
✅ 找到 127 个用户

[1] 处理用户: user123 (uuid-1)
  Keycloak ID: keycloak-user-id-1
  Email: user@example.com
  Phone: +8613800138000
  🔍 通过 Keycloak ID 查找: keycloak-user-id-1
  ✅ 找到: Kratos ID = kratos-id-1
  💾 更新 Backend 用户 external_ids.kratos: kratos-id-1
  [DRY RUN] 跳过实际更新
  ✅ 更新成功

[2] 处理用户: user456 (uuid-2)
  Keycloak ID: 无
  Email: user2@example.com
  Phone: 无
  🔍 通过 Email 查找: user2@example.com
  ✅ 找到: Kratos ID = kratos-id-2
  💾 更新 Backend 用户 external_ids.kratos: kratos-id-2
  ✅ 更新成功

...

============================================================
关联完成！统计信息：
============================================================
总用户数:           127
已关联:             10  (之前已关联过)
通过 Keycloak ID:   95  (最准确的匹配)
通过 Email:         15  (email 匹配)
通过 Phone:         5   (phone 匹配)
未找到:             2   (在 Kratos 中没找到)
失败:               0
============================================================

✅ 本次成功关联: 115 个用户

⚠️  警告: 2 个用户在 Kratos 中未找到对应身份
   请检查这些用户是否已从 Keycloak 迁移到 Kratos
```

---

## ⚠️ 注意事项

### 1. 不会创建新身份

✅ 此脚本**只查找**，不创建

- 如果在 Kratos 中找不到对应身份，会跳过
- 不会创建重复的 Identity
- 适合已完成 Keycloak→Kratos 迁移的场景

### 2. 查找优先级

查找顺序：
1. **Keycloak ID**（最准确，推荐）
2. Email（次优）
3. Phone（备用）

### 3. 必须先迁移 Keycloak→Kratos

✅ 确保用户已从 Keycloak 迁移到 Kratos

```bash
# 检查 Kratos 中的用户数量
curl http://localhost:4434/admin/identities | jq 'length'
```

### 4. Metadata 要求

Kratos Identity 的 `metadata_public` 应包含 `keycloak_id`：

```json
{
  "id": "kratos-identity-id",
  "metadata_public": {
    "keycloak_id": "keycloak-user-id",  // ← 必需
    "migrated_at": "2026-01-01T00:00:00Z"
  }
}
```

如果您的 Kratos Identity 没有 `keycloak_id`，脚本会使用 email/phone 查找。

---

## 🔧 与其他脚本的区别

### sync-backend-users-to-kratos.ts（不适合您）

- ❌ **创建**新的 Kratos Identity
- ❌ 适合 Kratos 中没有用户数据的情况
- ❌ 会导致重复身份

### link-backend-to-kratos.ts（推荐）

- ✅ **查找**已存在的 Kratos Identity
- ✅ 适合已完成 Keycloak→Kratos 迁移
- ✅ 不会创建重复

---

## 📈 验证结果

### 检查关联情况

```sql
-- 查看已关联数量
SELECT COUNT(*) FROM users WHERE external_ids->>'kratos' IS NOT NULL;

-- 查看未关联用户
SELECT
  id,
  username,
  email,
  phone,
  external_ids->>'keycloak' AS keycloak_id,
  external_ids->>'kratos' AS kratos_id
FROM users
WHERE external_ids->>'kratos' IS NULL;

-- 查看关联详情
SELECT
  id,
  username,
  external_ids->>'keycloak' AS keycloak_id,
  external_ids->>'kratos' AS kratos_id
FROM users
WHERE external_ids->>'kratos' IS NOT NULL
LIMIT 10;
```

### 验证 Kratos 端

```bash
# 查看 Kratos Identity 的 metadata
curl http://localhost:4434/admin/identities/{identity_id} | jq '.metadata_public'
```

---

## 🐛 故障排查

### 问题 1: 未找到 Kratos Identity

```
❌ 失败: 无法在 Kratos 中找到对应的身份
```

**原因**:
- 该用户还未从 Keycloak 迁移到 Kratos
- Keycloak ID 不匹配
- Email/Phone 不匹配

**解决**:
1. 检查用户是否在 Kratos 中：
   ```bash
   curl "http://localhost:4434/admin/identities?credentials_identifier=user@example.com"
   ```

2. 检查 Kratos Identity 的 metadata：
   ```bash
   curl http://localhost:4434/admin/identities | jq '.[].metadata_public.keycloak_id'
   ```

### 问题 2: Metadata 中没有 keycloak_id

**症状**: 通过 Keycloak ID 无法找到

**解决**: 脚本会自动尝试使用 email/phone 查找

或者手动更新 Kratos Identity metadata：

```bash
# 更新 Kratos Identity
curl -X PATCH "http://localhost:4434/admin/identities/{id}" \
  -H "Content-Type: application/json" \
  -d '{
    "metadata_public": {
      "keycloak_id": "keycloak-user-id"
    }
  }'
```

---

## 📚 相关文档

- [Keycloak 迁移脚本](./migrate-keycloak-users.py)
- [Kratos Admin API](https://www.ory.sh/docs/kratos/reference/api)

---

**维护者**: OneAuth Team @ H2OS Labs
**创建日期**: 2026-01-08
