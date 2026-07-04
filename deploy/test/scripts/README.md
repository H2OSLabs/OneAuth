# OneAuth 测试环境脚本工具

本目录包含用于 OneAuth 测试环境部署和维护的辅助脚本。

## 脚本列表

### 1. init-databases.sh
**用途**: PostgreSQL 多数据库初始化

**执行时机**: 由 PostgreSQL 容器在首次启动时自动执行

**功能**:
- 读取环境变量 `POSTGRES_MULTIPLE_DATABASES`
- 自动创建多个数据库（kratos, hydra, oneauth）
- 授予必要的权限

**配置**:
```bash
# docker-compose.yml
environment:
  POSTGRES_MULTIPLE_DATABASES: kratos,hydra,oneauth
```

**注意**: 此脚本只在数据卷首次创建时执行。如果数据卷已存在，脚本不会运行。

---

### 2. setup-hydra-client.sh
**用途**: 自动在 Hydra 中注册 OneAuth 管理客户端

**执行时机**: 手动执行，或由 `init.sh` 调用

**功能**:
- 检查 Hydra 服务状态
- 创建 OAuth2 客户端（client_credentials grant）
- 自动生成 client_secret
- 更新 .env 文件中的 `HYDRA_ADMIN_CLIENT_ID` 和 `HYDRA_ADMIN_CLIENT_SECRET`
- 验证客户端创建成功

**使用方法**:
```bash
cd deploy/test
chmod +x scripts/setup-hydra-client.sh
./scripts/setup-hydra-client.sh
```

**前置条件**:
- PostgreSQL 已启动
- Hydra 已启动且健康
- Hydra 数据库迁移已完成

**输出**:
- 更新后的 .env 文件
- .env 备份文件（.env.backup.YYYYMMDD_HHMMSS）

**客户端配置**:
```yaml
Client ID:     oneauth-admin
Grant Types:   client_credentials
Scope:         hydra.admin
Auth Method:   client_secret_post
```

**示例输出**:
```
✓ Hydra 客户端配置完成！

客户端信息:
  Client ID:     oneauth-admin
  Client Secret: 1a2b3c4d... (已保存到 .env)
  Scope:         hydra.admin

配置文件:
  .env           已更新
  备份:          .env.backup.20251204_150000
```

---

## 主目录脚本

以下脚本位于 `deploy/test/` 目录：

### 3. init.sh
**用途**: 一键初始化整个测试环境

**执行时机**: 首次部署时手动执行

**功能**:
1. 检查并创建 .env 文件
2. 验证必要的配置项（SMS 配置等）
3. 启动 PostgreSQL
4. 验证数据库创建
5. 运行 Kratos 和 Hydra 数据库迁移
6. 启动 Kratos 和 Hydra 服务
7. 配置 Hydra OAuth2 客户端
8. 启动 OneAuth 服务
9. 验证部署

**使用方法**:
```bash
cd deploy/test
chmod +x init.sh
./init.sh
```

**交互式选项**:
- 是否创建 .env 文件
- 是否编辑 .env 文件
- 是否修复数据库
- 是否配置 Hydra 客户端

**适用场景**:
- ✅ 首次部署
- ✅ 完全重建环境
- ❌ 日常重启（使用 `docker compose restart`）

---

### 4. create-missing-databases.sh
**用途**: 手动创建缺失的数据库（不删除现有数据）

**执行时机**: 当数据库初始化脚本未执行时手动运行

**功能**:
- 检查当前存在的数据库
- 只创建缺失的数据库（kratos, hydra, oneauth）
- 运行数据库迁移
- 重启服务

**使用方法**:
```bash
cd deploy/test
chmod +x create-missing-databases.sh
./create-missing-databases.sh
```

**适用场景**:
- 数据卷已存在，但数据库未创建
- 只有部分数据库存在（如只有 oneauth）

---

### 5. fix-database-init.sh
**用途**: 完全重建数据库（会删除所有数据）

**执行时机**: 需要完全重建数据库时

**功能**:
- 停止所有容器
- 删除 PostgreSQL 数据卷
- 创建 .env 文件（如果不存在）
- 重新启动并初始化数据库
- 运行迁移
- 启动所有服务

**使用方法**:
```bash
cd deploy/test
chmod +x fix-database-init.sh
./fix-database-init.sh
```

**⚠️ 警告**: 此脚本会删除所有数据库数据！

---

### 6. diagnose.sh
**用途**: 全面诊断测试环境

**功能**:
- 检查配置文件
- 检查容器状态
- 验证 PostgreSQL 连接和数据库
- 检查 Kratos/Hydra 迁移状态
- 测试服务健康状态
- 提供修复建议

**使用方法**:
```bash
cd deploy/test
chmod +x diagnose.sh
./diagnose.sh
```

**适用场景**:
- 故障排查
- 定期健康检查
- 部署后验证

---

### 7. verify-oneauth-config.sh
**用途**: 验证 OneAuth 服务配置

**功能**:
- 检查 OneAuth 容器状态
- 验证容器内所有环境变量
- 检查必需配置（SMS、WeChat 等）
- 分析 OneAuth 日志
- 测试健康端点

**使用方法**:
```bash
cd deploy/test
chmod +x verify-oneauth-config.sh
./verify-oneauth-config.sh
```

**适用场景**:
- OneAuth 启动失败
- 配置验证失败
- 环境变量未正确加载

---

## 使用场景

### 场景 1: 首次部署

```bash
cd deploy/test

# 方法 1: 使用一键初始化脚本（推荐）
chmod +x init.sh
./init.sh

# 方法 2: 手动步骤
cp .env.template .env
vim .env  # 编辑配置

docker compose up -d postgres
sleep 20
docker compose up kratos-migrate hydra-migrate
docker compose up -d kratos hydra

chmod +x scripts/setup-hydra-client.sh
./scripts/setup-hydra-client.sh

docker compose up -d oneauth
./diagnose.sh
```

### 场景 2: 数据库问题修复

```bash
cd deploy/test

# 如果只有部分数据库缺失（保留现有数据）
chmod +x create-missing-databases.sh
./create-missing-databases.sh

# 或完全重建（删除所有数据）
chmod +x fix-database-init.sh
./fix-database-init.sh
```

### 场景 3: OneAuth 配置问题

```bash
cd deploy/test

# 重新配置 Hydra 客户端
chmod +x scripts/setup-hydra-client.sh
./scripts/setup-hydra-client.sh

# 重启 OneAuth
docker compose restart oneauth

# 验证配置
chmod +x verify-oneauth-config.sh
./verify-oneauth-config.sh
```

### 场景 4: 故障排查

```bash
cd deploy/test

# 运行诊断
chmod +x diagnose.sh
./diagnose.sh

# 验证 OneAuth 配置
chmod +x verify-oneauth-config.sh
./verify-oneauth-config.sh

# 查看日志
docker compose logs oneauth | tail -50
docker compose logs kratos | tail -50
docker compose logs hydra | tail -50
```

## 脚本依赖关系

```
init.sh
  ├── create-missing-databases.sh (可选)
  ├── scripts/setup-hydra-client.sh
  └── verify-oneauth-config.sh

fix-database-init.sh
  ├── create-missing-databases.sh
  └── verify-oneauth-config.sh (隐式)

create-missing-databases.sh
  └── (独立，无依赖)

scripts/setup-hydra-client.sh
  └── (独立，需要 Hydra 运行)

diagnose.sh
  └── (独立，无依赖)

verify-oneauth-config.sh
  └── (独立，需要 OneAuth 运行)
```

## 脚本权限

所有脚本需要执行权限：

```bash
# 批量授权
chmod +x deploy/test/*.sh
chmod +x deploy/test/scripts/*.sh

# 或单独授权
chmod +x deploy/test/init.sh
chmod +x deploy/test/scripts/setup-hydra-client.sh
# ...
```

## 环境要求

### 必需工具
- `docker` - Docker 容器运行时
- `docker compose` - Docker Compose V2
- `bash` - Bash shell (4.0+)
- `grep`, `sed`, `awk` - 文本处理工具

### 可选工具
- `jq` - JSON 处理（部分脚本使用）
- `curl` - HTTP 测试
- `wget` - 健康检查

## 故障排查

### 问题 1: 脚本执行权限被拒绝

```bash
# 错误
bash: ./init.sh: Permission denied

# 解决
chmod +x init.sh
./init.sh
```

### 问题 2: docker compose 命令未找到

```bash
# 错误
docker-compose: command not found

# 解决 - 检查是否安装 Docker Compose V2
docker compose version

# 或使用 V1 语法
docker-compose up -d
```

### 问题 3: setup-hydra-client.sh 无法解析 client_secret

**原因**: Hydra CLI 输出格式变化

**解决**: 查看完整输出，手动提取 client_secret 并添加到 .env

```bash
# 手动创建客户端
docker compose exec hydra hydra create client \
  --endpoint http://localhost:4445 \
  --id oneauth-admin \
  --name "OneAuth Admin" \
  --grant-type client_credentials \
  --scope hydra.admin \
  --token-endpoint-auth-method client_secret_post

# 从输出中复制 client_secret
# 添加到 .env
echo "HYDRA_ADMIN_CLIENT_SECRET=<client-secret>" >> .env
```

## 最佳实践

1. **首次部署**: 使用 `init.sh` 一键初始化
2. **数据库问题**: 优先使用 `create-missing-databases.sh`（保留数据）
3. **配置变更**: 修改 .env 后，重启对应服务
4. **定期检查**: 使用 `diagnose.sh` 定期健康检查
5. **备份**: 所有脚本在修改 .env 前都会自动备份

## 相关文档

- [DEPLOYMENT_GUIDE.md](../DEPLOYMENT_GUIDE.md) - 完整部署指南
- [DATABASE_INIT_FIX.md](../DATABASE_INIT_FIX.md) - 数据库问题修复
- [ONEAUTH_CONFIG_SYNC.md](../ONEAUTH_CONFIG_SYNC.md) - OneAuth 配置说明
- [QUICK_START.md](../QUICK_START.md) - 快速启动指南
