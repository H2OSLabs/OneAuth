# Keycloak 迁移工具使用指南

本目录包含从 Keycloak 迁移到 Kratos+Hydra 的工具和脚本。

## 📁 文件说明

- `migrate-keycloak-users.py` - 用户数据迁移脚本（Python）
- `migrate-keycloak-clients.sh` - OAuth2 客户端迁移脚本（Bash）
- `verify-migration.sh` - 迁移验证脚本（Bash）

## 🚀 快速开始

### 前置条件

```bash
# 安装 Python 依赖
pip install psycopg2-binary

# 确保有 jq 命令（用于 JSON 处理）
# macOS: brew install jq
# Ubuntu: apt-get install jq
# Windows: choco install jq
```

### 1. 导出 Keycloak 数据

#### 方法 A: 使用 Keycloak CLI

```bash
# 导出用户
/opt/keycloak/bin/kc.sh export \
  --realm your-realm \
  --dir /tmp/keycloak-export \
  --users realm_file
```

#### 方法 B: 使用 Admin REST API

```bash
# 获取 Admin Token
ADMIN_TOKEN=$(curl -X POST "http://localhost:8080/realms/master/protocol/openid-connect/token" \
  -d "client_id=admin-cli" \
  -d "username=admin" \
  -d "password=admin" \
  -d "grant_type=password" | jq -r '.access_token')

# 导出用户
curl -X GET "http://localhost:8080/admin/realms/your-realm/users?max=10000" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  > users.json

# 导出客户端
curl -X GET "http://localhost:8080/admin/realms/your-realm/clients" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  > clients.json
```

### 2. 迁移用户数据

#### 测试运行（Dry Run）

```bash
python migrate-keycloak-users.py \
  --keycloak-export users.json \
  --kratos-dsn "postgres://kratos:secret@localhost:5432/kratos" \
  --dry-run \
  --verbose
```

#### 正式迁移

```bash
python migrate-keycloak-users.py \
  --keycloak-export users.json \
  --kratos-dsn "postgres://kratos:secret@localhost:5432/kratos"
```

#### 使用环境变量

```bash
export KRATOS_DSN="postgres://kratos:secret@localhost:5432/kratos"
python migrate-keycloak-users.py --keycloak-export users.json
```

### 3. 迁移 OAuth2 客户端

#### 测试运行

```bash
DRY_RUN=true ./migrate-keycloak-clients.sh clients.json
```

#### 正式迁移

```bash
export HYDRA_ADMIN_URL="http://localhost:4445"
./migrate-keycloak-clients.sh clients.json
```

### 4. 验证迁移结果

```bash
export KRATOS_DSN="postgres://kratos:secret@localhost:5432/kratos"
export HYDRA_ADMIN_URL="http://localhost:4445"
export KEYCLOAK_EXPORT="users.json"

./verify-migration.sh
```

## 📋 详细使用说明

### migrate-keycloak-users.py

**参数：**

- `--keycloak-export` (必需): Keycloak 用户导出 JSON 文件路径
- `--kratos-dsn` (必需): Kratos PostgreSQL 连接字符串
- `--dry-run` (可选): 模拟运行，不实际写入数据库
- `--verbose` (可选): 显示详细日志

**示例：**

```bash
# 基本用法
python migrate-keycloak-users.py \
  --keycloak-export /path/to/users.json \
  --kratos-dsn "postgres://user:pass@host:5432/kratos"

# 详细日志模式
python migrate-keycloak-users.py \
  --keycloak-export users.json \
  --kratos-dsn $KRATOS_DSN \
  --verbose

# 测试运行（不修改数据库）
python migrate-keycloak-users.py \
  --keycloak-export users.json \
  --kratos-dsn $KRATOS_DSN \
  --dry-run
```

**字段映射：**

| Keycloak | Kratos Trait |
|----------|--------------|
| `email` | `traits.email` |
| `username` | `traits.username` |
| `firstName` | `traits.name.first` |
| `lastName` | `traits.name.last` |
| `attributes.phone` | `traits.phone` |
| 其他 attributes | `metadata_public.custom_attributes` |

### migrate-keycloak-clients.sh

**环境变量：**

- `HYDRA_ADMIN_URL`: Hydra Admin API 地址（默认: `http://localhost:4445`）
- `DRY_RUN`: 设置为 `true` 启用测试模式

**示例：**

```bash
# 基本用法
./migrate-keycloak-clients.sh clients.json

# 指定 Hydra URL
HYDRA_ADMIN_URL="https://hydra.example.com" ./migrate-keycloak-clients.sh clients.json

# 测试运行
DRY_RUN=true ./migrate-keycloak-clients.sh clients.json
```

**客户端映射：**

| Keycloak | Hydra |
|----------|-------|
| `clientId` | `client_id` |
| `name` | `client_name` |
| `secret` | `client_secret` |
| `redirectUris` | `redirect_uris` |
| `webOrigins` | `metadata.web_origins` |

### verify-migration.sh

**环境变量：**

- `KRATOS_DSN`: Kratos 数据库连接字符串
- `HYDRA_ADMIN_URL`: Hydra Admin API 地址
- `KEYCLOAK_EXPORT`: Keycloak 导出文件路径（用于对比数量）

**检查项：**

1. ✅ 用户数量对比
2. ✅ 邮箱唯一性
3. ✅ 用户名唯一性
4. ✅ 必填字段完整性
5. ✅ 迁移标记
6. ✅ 用户状态分布
7. ✅ 凭证统计
8. ✅ Hydra 客户端数量

**示例输出：**

```
🔍 Keycloak to Kratos Migration Verification
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

1️⃣  Checking user counts...
   Keycloak users: 1000
   Kratos identities: 1000
   ✅ User counts match!

2️⃣  Checking email uniqueness...
   ✅ No duplicate emails

...

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
📊 Verification Summary
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
✅ Migration verification passed!
```

## 🔧 故障排除

### 问题：连接数据库失败

```
psycopg2.OperationalError: could not connect to server
```

**解决方案：**
- 检查数据库是否运行：`docker ps | grep postgres`
- 验证连接字符串格式：`postgres://user:password@host:port/database`
- 检查防火墙和网络配置

### 问题：用户已存在

```
User already exists: user@example.com
```

**说明：** 这是正常行为，脚本会跳过已存在的用户。如需重新迁移，先清空 Kratos 数据库。

### 问题：Hydra API 返回 404

```
❌ Failed to migrate client: my-app (HTTP 404)
```

**解决方案：**
- 检查 Hydra Admin API 是否可访问：`curl http://localhost:4445/health/ready`
- 验证 `HYDRA_ADMIN_URL` 环境变量

### 问题：密码验证失败

迁移后的用户无法使用原密码登录。

**原因：** Keycloak 和 Kratos 使用不同的密码哈希算法（PBKDF2 vs Argon2id）。

**解决方案：**
1. **推荐：** 要求用户重置密码
2. 使用"首次登录重哈希"策略（需要保留 Keycloak 验证）

## 📊 迁移清单

### 准备阶段
- [ ] 备份 Keycloak 数据库
- [ ] 部署 Kratos+Hydra 测试环境
- [ ] 导出 Keycloak 用户数据
- [ ] 导出 Keycloak 客户端配置
- [ ] 测试迁移脚本（--dry-run）

### 执行阶段
- [ ] 迁移用户数据到 Kratos
- [ ] 验证用户数据完整性
- [ ] 迁移 OAuth2 客户端到 Hydra
- [ ] 验证客户端配置
- [ ] 配置社交登录
- [ ] 测试关键业务流程

### 切换阶段
- [ ] 更新应用配置（OAuth2 端点）
- [ ] 切换 DNS/负载均衡
- [ ] 监控错误率和性能
- [ ] 通知用户重置密码

### 清理阶段
- [ ] 保留 Keycloak 只读运行 1-3 个月
- [ ] 归档 Keycloak 数据
- [ ] 停止 Keycloak 服务
- [ ] 更新文档

## 🔗 相关文档

- [Keycloak 迁移完整方案](../docs/KEYCLOAK_MIGRATION.md)
- [Kratos 配置文档](../docs/KRATOS_CONFIG.md)
- [Hydra 集成文档](../docs/HYDRA_INTEGRATION.md)

## 💡 最佳实践

1. **始终先在测试环境验证**
2. **使用 --dry-run 模式测试脚本**
3. **迁移前做好数据备份**
4. **分批迁移用户（渐进式）**
5. **保留 Keycloak 作为备份一段时间**
6. **监控迁移过程中的错误日志**
7. **准备回滚方案**

## ⚠️ 注意事项

- **密码无法直接迁移**：建议要求用户重置密码
- **会话不迁移**：用户需要重新登录
- **权限系统**：Keycloak 的 RBAC 需要在应用层重新实现
- **自定义扩展**：Keycloak SPI 需要重新开发

## 📞 支持

如遇到问题，请：
1. 查看详细日志（使用 --verbose）
2. 检查数据库连接和权限
3. 参考完整迁移文档
4. 提交 Issue 到 GitHub
