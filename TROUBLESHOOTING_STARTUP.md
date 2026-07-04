# 启动失败排查指南

如果 `./scripts/start-local.sh` 在步骤 [3/5] 停止，请按以下步骤排查：

## 问题诊断

### 1. 运行诊断脚本

```bash
chmod +x scripts/diagnose.sh
./scripts/diagnose.sh
```

这会检查所有依赖和配置。

### 2. 单独测试 Kratos 迁移

```bash
chmod +x scripts/test-kratos-migrate.sh
./scripts/test-kratos-migrate.sh
```

这会显示详细的迁移过程和错误信息。

### 3. 手动测试迁移

```bash
# 设置环境变量
export DSN="postgres://kratos:secret@localhost:5432/kratos?sslmode=disable"

# 如果 Kratos 在 bin/ 目录
./bin/kratos migrate sql -e --yes --config kratos/kratos.yml

# 或使用系统安装的 Kratos
kratos migrate sql -e --yes --config kratos/kratos.yml
```

### 4. 检查常见问题

#### 问题 A: DSN 连接字符串错误

**症状**: `database connection failed`

**解决**:
```bash
# 测试数据库连接
psql -U kratos -d kratos -c "SELECT 1;"

# 如果密码不是 'secret'，修改 DSN
export DSN="postgres://kratos:YOUR_PASSWORD@localhost:5432/kratos?sslmode=disable"
```

#### 问题 B: Kratos 配置文件路径错误

**症状**: `config file not found`

**解决**:
```bash
# 检查配置文件是否存在
ls -la kratos/kratos.yml

# 检查当前目录
pwd  # 应该在项目根目录
```

#### 问题 C: Kratos 版本不兼容

**症状**: `unknown flag` 或 `command not found`

**解决**:
```bash
# 查看 Kratos 版本
./bin/kratos version

# 推荐版本: v1.0.0 或 v1.1.0
# 如果版本过旧，重新下载
```

#### 问题 D: 数据库表已存在

**症状**: `table already exists`

**解决**:
```bash
# 删除现有表（谨慎！会丢失数据）
psql -U kratos -d kratos << EOF
DROP SCHEMA public CASCADE;
CREATE SCHEMA public;
GRANT ALL ON SCHEMA public TO kratos;
GRANT ALL ON SCHEMA public TO public;
EOF

# 重新运行迁移
./bin/kratos migrate sql -e --yes --config kratos/kratos.yml
```

## 查看详细日志

更新后的脚本会创建日志文件：

```bash
# Kratos 日志
cat logs/kratos.log

# 最后 20 行
tail -n 20 logs/kratos.log

# 实时查看
tail -f logs/kratos.log
```

## 手动逐步启动

如果自动脚本失败，可以手动逐步启动：

### 步骤 1: 初始化数据库

```bash
export DSN="postgres://kratos:secret@localhost:5432/kratos?sslmode=disable"
./bin/kratos migrate sql -e --yes --config kratos/kratos.yml
```

### 步骤 2: 启动 Kratos

```bash
# 在一个终端
export DSN="postgres://kratos:secret@localhost:5432/kratos?sslmode=disable"
export LOG_LEVEL="debug"  # 使用 debug 查看详细日志
./bin/kratos serve all --config kratos/kratos.yml --dev
```

等待看到类似输出：
```
time=xxx level=info msg=Starting the admin httpd on: 0.0.0.0:4434
time=xxx level=info msg=Starting the public httpd on: 0.0.0.0:4433
```

### 步骤 3: 测试 Kratos

```bash
# 在另一个终端
curl http://localhost:4433/health/ready
curl http://localhost:4434/health/ready
```

应该返回 `{"status":"ok"}`

### 步骤 4: 启动 One-Auth

```bash
# 加载环境变量
export $(grep -v '^#' .env.local | xargs)

# 设置服务地址
export API_ADDR=":8080"
export WEB_ADDR=":8081"
export KRATOS_PUBLIC_URL="http://localhost:4433"
export KRATOS_ADMIN_URL="http://localhost:4434"

# 编译（如果需要）
go build -o bin/one-auth cmd/one-auth/main.go

# 运行
./bin/one-auth
```

## 常见错误信息

### `Error: context deadline exceeded`

**原因**: 数据库连接超时

**解决**:
1. 检查 PostgreSQL 是否运行
2. 检查防火墙设置
3. 检查 pg_hba.conf 配置

### `Error: pq: password authentication failed`

**原因**: 数据库密码错误

**解决**:
```bash
# 重置密码
psql -U postgres
ALTER USER kratos WITH PASSWORD 'secret';
\q
```

### `Error: bind: address already in use`

**原因**: 端口被占用

**解决**:
```bash
# 查找占用进程
lsof -i :4433
lsof -i :4434

# 杀死进程
kill -9 <PID>
```

## 获取帮助

如果以上方法都无法解决问题：

1. 运行诊断脚本保存输出：
   ```bash
   ./scripts/diagnose.sh > diagnose-output.txt
   ```

2. 收集日志：
   ```bash
   cat logs/kratos.log > kratos-log.txt
   ```

3. 提交 Issue 并附上：
   - `diagnose-output.txt`
   - `kratos-log.txt`
   - 错误信息截图
   - 操作系统版本

---

**提示**: 大多数启动问题都是由于数据库连接或 Kratos 配置引起的。运行诊断脚本通常能快速定位问题。
