# Keycloak to Kratos 用户迁移工具

将 Keycloak 用户数据迁移到 Ory Kratos 的命令行工具。

## 功能特性

| 特性 | 导出 (export) | 导入 (import) |
|------|:-------------:|:-------------:|
| 分页处理 | ✅ 每批 100 条 | ✅ 流式读取 |
| 断点续传 | ✅ | ✅ |
| 进度显示 | ✅ | ✅ |
| 幂等性 | ❌ 需手动清理 | ✅ 自动跳过已存在 |
| 并发处理 | - | ✅ 可配置 workers |
| 错误隔离 | ✅ 单条失败不中断 | ✅ 记录到错误文件 |
| Token 自动刷新 | ✅ | - |

## 安装

### 下载预编译版本

```bash
# Windows
dist/keycloak-migrate-windows-amd64.exe

# Linux
dist/keycloak-migrate-linux-amd64
```

### 从源码构建

```bash
cd cmd/keycloak-migrate

# 构建当前平台
make build

# 构建 Windows + Linux
make build-windows build-linux

# 构建所有平台 (Windows/Linux/macOS)
make build-all

# 查看所有构建选项
make help
```

构建产物位于 `dist/` 目录：
- `keycloak-migrate-windows-amd64.exe`
- `keycloak-migrate-linux-amd64`
- `keycloak-migrate-linux-arm64`
- `keycloak-migrate-darwin-amd64`
- `keycloak-migrate-darwin-arm64`

## 环境变量配置

支持从 `.env` 文件加载配置（优先查找可执行文件同目录，其次当前工作目录）。

```bash
# 复制模板并编辑
cp .env.example .env
vim .env
```

**支持的环境变量：**

| 环境变量 | 对应参数 | 说明 |
|----------|----------|------|
| `KEYCLOAK_URL` | `--keycloak-url` | Keycloak 服务器地址 |
| `KEYCLOAK_REALM` | `--realm` | Realm 名称 |
| `KEYCLOAK_CLIENT_ID` | `--client-id` | Admin Client ID |
| `KEYCLOAK_CLIENT_SECRET` | `--client-secret` | Admin Client Secret |
| `KEYCLOAK_TOKEN` | `--token` | Admin Token（优先级高于 client credentials） |
| `EXPORT_OUTPUT` | `--output` | 导出文件路径 |
| `EXPORT_BATCH_SIZE` | `--batch-size` | 每批获取数量 |
| `KRATOS_ADMIN_URL` | `--kratos-admin` | Kratos Admin API 地址 |
| `IMPORT_INPUT` | `--input` | 导入文件路径 |
| `IMPORT_WORKERS` | `--workers` | 并发 worker 数量 |

**优先级：** 命令行参数 > 环境变量 > 默认值

**示例 .env 文件：**

```bash
KEYCLOAK_URL=https://auth.h2os.cloud
KEYCLOAK_REALM=agentour
KEYCLOAK_CLIENT_ID=syntrust-admin
KEYCLOAK_CLIENT_SECRET=your-secret
KRATOS_ADMIN_URL=http://localhost:4434
```

配置 `.env` 后，命令可以简化为：

```bash
# 导出（无需指定 Keycloak 参数）
./keycloak-migrate export

# 导入（无需指定 Kratos 地址）
./keycloak-migrate import --input users.jsonl --dry-run=false
```

## 使用方法

### 1. 导出用户 (export)

从 Keycloak 分页导出用户到 JSONL 文件。

```bash
keycloak-migrate export [options]
```

**参数说明：**

| 参数 | 必填 | 默认值 | 说明 |
|------|:----:|--------|------|
| `--keycloak-url` | ✅ | - | Keycloak 基础 URL |
| `--realm` | ✅ | - | Realm 名称 |
| `--client-id` | ⚠️ | - | Admin Client ID（与 token 二选一） |
| `--client-secret` | ⚠️ | - | Admin Client Secret |
| `--token` | ⚠️ | - | 直接提供 Admin Token |
| `--output` | ❌ | `keycloak-{realm}-users.jsonl` | 输出文件路径 |
| `--batch-size` | ❌ | `100` | 每批获取的用户数量 |
| `--resume` | ❌ | `true` | 是否从断点续传 |

**示例：**

```bash
# 使用 client credentials 导出
keycloak-migrate export \
  --keycloak-url https://auth.h2os.cloud \
  --realm agentour \
  --client-id syntrust-admin \
  --client-secret "$KEYCLOAK_CLIENT_SECRET" \
  --output users.jsonl

# 使用已有 token 导出
keycloak-migrate export \
  --keycloak-url https://auth.h2os.cloud \
  --realm agentour \
  --token "eyJhbGciOiJSUzI1NiIs..." \
  --output users.jsonl

# 从断点续传（中断后继续）
keycloak-migrate export \
  --keycloak-url https://auth.h2os.cloud \
  --realm agentour \
  --client-id syntrust-admin \
  --client-secret xxx \
  --resume=true
```

**输出格式 (JSONL)：**

每行一个用户的 JSON 对象：

```json
{"id":"abc123","username":"user1","email":"user1@example.com","emailVerified":true,"enabled":true,"attributes":{"phone_number":["+8613800138000"]}}
{"id":"def456","username":"user2","email":"user2@example.com","emailVerified":false,"enabled":true,"attributes":{"wxUnionid":["wx_union_id_xxx"]}}
```

**断点续传文件：**

- `{output}.offset` - 记录已导出的 offset，完成后自动删除

---

### 2. 导入用户 (import)

从 JSONL 文件导入用户到 Kratos。

```bash
keycloak-migrate import [options]
```

**参数说明：**

| 参数 | 必填 | 默认值 | 说明 |
|------|:----:|--------|------|
| `--input` | ✅ | - | JSONL 输入文件路径 |
| `--kratos-admin` | ❌ | `http://localhost:4434` | Kratos Admin API URL |
| `--workers` | ❌ | `5` | 并发 worker 数量 |
| `--dry-run` | ❌ | `true` | 试运行模式（不实际创建） |
| `--skip-existing` | ❌ | `true` | 跳过已存在的用户（幂等） |
| `--error-file` | ❌ | `{input}.errors.jsonl` | 错误记录文件 |
| `--progress-file` | ❌ | `{input}.progress` | 进度文件 |
| `--resume` | ❌ | `true` | 从断点续传 |

**示例：**

```bash
# 试运行（检查数据但不创建用户）
keycloak-migrate import \
  --input users.jsonl \
  --kratos-admin http://localhost:4434 \
  --dry-run=true

# 正式导入（5 个并发）
keycloak-migrate import \
  --input users.jsonl \
  --kratos-admin http://localhost:4434 \
  --workers 5 \
  --dry-run=false

# 断点续传（中断后继续）
keycloak-migrate import \
  --input users.jsonl \
  --kratos-admin http://localhost:4434 \
  --resume=true \
  --dry-run=false

# 强制重新导入所有用户（不跳过已存在）
keycloak-migrate import \
  --input users.jsonl \
  --kratos-admin http://localhost:4434 \
  --skip-existing=false \
  --dry-run=false
```

**幂等性说明：**

导入默认开启 `--skip-existing=true`，通过以下方式保证幂等：

1. **导入前检查**：通过 phone 和 email 查询用户是否已存在
2. **冲突处理**：创建时遇到 `conflict` 错误自动跳过（不报错）

重复运行导入命令是安全的，已存在的用户会被跳过。

**错误处理：**

- 失败的用户记录到 `{input}.errors.jsonl`
- 可以单独处理错误文件中的用户

---

## 完整迁移流程

### 步骤 1：准备 Keycloak Admin Client

在 Keycloak 中创建一个具有 `realm-management` 角色的 Service Account Client：

1. 创建 Client，启用 `Service accounts roles`
2. 分配角色：`realm-management` → `view-users`

### 步骤 2：导出用户

```bash
# 导出 agentour realm 的所有用户
./keycloak-migrate export \
  --keycloak-url https://auth.h2os.cloud \
  --realm agentour \
  --client-id syntrust-admin \
  --client-secret xxx \
  --output agentour-users.jsonl
```

输出示例：
```
✅ 已通过 client credentials 获取 token
📊 Realm [agentour] 共有 15234 个用户
🚀 开始导出用户 (batch_size=100)...
📦 进度: 100/15234 (0.7%) | 速度: 45.2/s | 预计剩余: 5m34s
📦 进度: 200/15234 (1.3%) | 速度: 48.1/s | 预计剩余: 5m12s
...
✅ 导出完成!
   📁 输出文件: agentour-users.jsonl
   👥 导出用户: 15234
   ⏱️  耗时: 5m28s
```

### 步骤 3：试运行导入

```bash
# 先试运行，检查数据是否正常
./keycloak-migrate import \
  --input agentour-users.jsonl \
  --kratos-admin http://kratos-admin:4434 \
  --dry-run=true
```

### 步骤 4：正式导入

```bash
# 正式导入
./keycloak-migrate import \
  --input agentour-users.jsonl \
  --kratos-admin http://kratos-admin:4434 \
  --workers 10 \
  --dry-run=false
```

输出示例：
```
📊 输入文件共 15234 行
🚀 开始导入...
📦 进度: 1000/15234 (6.6%) | ✅ 980 | ⏭️ 15 | ❌ 5 | 速度: 42.3/s | ETA: 5m36s
...
===================================================
📊 导入完成统计
===================================================
   ✅ 成功: 15100
   ⏭️  跳过: 120 (已存在或禁用)
   ❌ 失败: 14
   📊 总计: 15234
   ⏱️  耗时: 6m12s
   🚀 速度: 40.9 用户/秒

⚠️  有 14 个用户导入失败，详见: agentour-users.jsonl.errors.jsonl
```

### 步骤 5：处理失败用户

查看失败原因：
```bash
cat agentour-users.jsonl.errors.jsonl | jq .
```

---

## 字段映射

| Keycloak 字段 | Kratos traits 字段 | 说明 |
|---------------|-------------------|------|
| `attributes.phone_number[0]` | `phone` | 手机号（E.164 格式） |
| `attributes.phoneNumber[0]` | `phone` | 手机号（备选属性名） |
| `attributes.phone[0]` | `phone` | 手机号（备选属性名） |
| `email` | `email` | 邮箱 |
| `attributes.wxUnionid[0]` | `wechat.sub` | 微信 UnionID |
| `firstName` | `name.first` | 名 |
| `lastName` | `name.last` | 姓 |

**注意：**
- `username` 不会迁移（很多旧账号的 username 是合成值，不符合新 schema 的长度限制）
- 禁用的用户 (`enabled=false`) 会被跳过
- 至少需要 phone、email、wechat 其中一个标识符

---

## 常见问题

### Q: 导出中断了怎么办？

直接重新运行命令，会自动从断点续传：
```bash
./keycloak-migrate export --keycloak-url ... --realm ... --resume=true
```

### Q: 导入中断了怎么办？

同样支持断点续传：
```bash
./keycloak-migrate import --input users.jsonl --resume=true --dry-run=false
```

### Q: 如何重新导出（覆盖旧文件）？

删除 offset 文件后重新导出：
```bash
rm users.jsonl.offset
./keycloak-migrate export ...
```

或者指定新的输出文件：
```bash
./keycloak-migrate export --output users-new.jsonl ...
```

### Q: 如何跳过某些用户？

编辑 JSONL 文件，删除对应行，或者设置 `enabled: false`。

### Q: Token 过期怎么办？

如果使用 `--client-id` 和 `--client-secret`，工具会自动刷新 Token。
如果使用 `--token`，需要手动获取新 Token 后重新运行。

### Q: 导入速度太慢？

增加 workers 数量：
```bash
./keycloak-migrate import --workers 20 ...
```

建议根据 Kratos 服务器性能调整，一般 5-20 个 workers 比较合适。

---

## 文件说明

| 文件 | 说明 |
|------|------|
| `*.jsonl` | 用户数据文件（每行一个 JSON） |
| `*.jsonl.offset` | 导出断点文件（完成后删除） |
| `*.jsonl.progress` | 导入进度文件（完成后删除） |
| `*.jsonl.errors.jsonl` | 导入失败记录 |
