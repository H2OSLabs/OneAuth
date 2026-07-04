# Backend 用户与 OneAuth 同步指南

**目的**: 将 Backend 数据库中的现有用户与 OneAuth (Kratos) 关联起来

---

## 📋 问题背景

Backend 服务器已经对接了 OneAuth，但数据库中的现有用户还没有与 OneAuth 关联。当这些用户尝试访问需要认证的 API 时，会因为缺少 Kratos 身份而报错。

### 错误示例

```
401 Unauthorized: User not found in Kratos
```

---

## 🚀 快速开始

### 1. 安装依赖

```bash
cd one-auth
npm install tsx pg @ory/kratos-client dotenv
```

### 2. 配置环境变量

创建 `.env` 文件：

```bash
# Backend PostgreSQL 数据库
BACKEND_DATABASE_URL=postgresql://postgres:postgres@localhost:5432/synnovator_dev

# Kratos Admin API
KRATOS_ADMIN_URL=http://localhost:4434

# 模拟运行（推荐先测试）
DRY_RUN=true
```

### 3. 模拟运行

```bash
DRY_RUN=true tsx scripts/migration/sync-backend-users-to-kratos.ts
```

### 4. 正式执行

```bash
tsx scripts/migration/sync-backend-users-to-kratos.ts
```

---

## 📊 脚本功能

### sync-backend-users-to-kratos.ts

**做什么**:
1. 从 Backend PostgreSQL 读取所有用户
2. 为每个用户在 Kratos 中创建 Identity
3. 将 Kratos ID 写回 Backend 的 `users.external_ids.kratos` 字段

**特性**:
- ✅ 自动规范化手机号 (+86...)
- ✅ 处理重复身份（email/phone去重）
- ✅ 支持模拟运行（DRY_RUN）
- ✅ 详细进度日志
- ✅ 统计报告

---

## 🔧 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `BACKEND_DATABASE_URL` | Backend 数据库连接字符串 | `postgresql://postgres:postgres@localhost:5432/synnovator_dev` |
| `KRATOS_ADMIN_URL` | Kratos Admin API URL | `http://localhost:4434` |
| `DRY_RUN` | 模拟运行（true/false） | 无 |

---

## 📝 输出示例

```
============================================================
Backend 用户与 OneAuth (Kratos) 同步脚本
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
  创建 Kratos 身份: username=user123, email=user@example.com, phone=+8613800138000
  [DRY RUN] 跳过实际创建
  ✅ 更新成功

[2] 处理用户: user456 (uuid-2)
  ✓ 已同步: Kratos ID = kratos-id-123

...

============================================================
同步完成！统计信息：
============================================================
总用户数:       127
已同步:         15 (之前已同步过)
新创建:         105 (本次新同步)
跳过:           5 (无 email/phone)
失败:           2
============================================================
```

---

## ⚠️ 注意事项

### 1. 数据安全

✅ **务必先备份数据库**

```bash
# 备份 Backend 数据库
pg_dump -U postgres synnovator_dev > backup_$(date +%Y%m%d).sql

# 备份 Kratos 数据库
pg_dump -U postgres kratos > backup_kratos_$(date +%Y%m%d).sql
```

### 2. 必需字段

每个用户**至少需要 email 或 phone** 才能创建 Kratos 身份。

没有 email/phone 的用户会被跳过。

### 3. 去重逻辑

- Kratos 通过 email/phone 自动去重
- 已同步的用户会被跳过（检查 `external_ids.kratos`）

### 4. 幂等性

脚本可以多次运行，不会创建重复数据。

---

## 🔍 故障排查

### 问题 1: 数据库连接失败

```bash
# 测试连接
psql "postgresql://postgres:postgres@localhost:5432/synnovator_dev"
```

### 问题 2: Kratos API 连接失败

```bash
# 测试 Kratos
curl http://localhost:4434/health/ready
```

### 问题 3: Email/Phone 冲突

脚本会自动查找现有身份并关联。

---

## 📈 验证结果

### 查看已同步用户

```sql
-- 检查已同步数量
SELECT COUNT(*) FROM users WHERE external_ids->>'kratos' IS NOT NULL;

-- 查看未同步用户
SELECT id, username, email, phone
FROM users
WHERE external_ids->>'kratos' IS NULL;

-- 查看同步详情
SELECT
  id,
  username,
  email,
  phone,
  external_ids->>'kratos' AS kratos_id
FROM users
WHERE external_ids->>'kratos' IS NOT NULL
LIMIT 10;
```

---

## 📚 相关文档

- [Backend User Schema](../../../synnovator-collection/backend/lib/synnovator/accounts/user.ex)
- [Kratos Admin API](https://www.ory.sh/docs/kratos/reference/api)

---

**维护者**: OneAuth Team @ H2OS Labs
**创建日期**: 2026-01-08
