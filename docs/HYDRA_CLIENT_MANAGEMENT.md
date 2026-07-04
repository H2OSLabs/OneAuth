# Hydra OAuth2 客户端管理指南

## 概述

OneAuth 使用 Ory Hydra 作为 OAuth2 服务器。本文档说明如何管理和查看 Hydra OAuth2 客户端的配置信息。

## 客户端 ID 和 Secret 存储位置

### 1. 初始创建时的存储

当运行 `deploy.sh` 部署脚本时：

- **步骤 6** 会调用 `./scripts/init-hydra-clients.sh` 脚本
- 该脚本会创建 OAuth2 客户端并**自动将配置写入 `.env` 文件**
- 同时会创建 `.env.backup.YYYYMMDD_HHMMSS` 备份文件

**存储位置**:
```
deploy/prod/.env                           # 生产环境配置
deploy/test/.env                           # 测试环境配置
deploy/dev/.env                            # 开发环境配置
```

### 2. 存储在 Hydra 数据库中

所有客户端信息持久化存储在 Hydra 的 PostgreSQL 数据库中：

- **数据库**: Hydra DSN 指定的数据库
- **表**: `hydra_client` 表
- **敏感信息**: client_secret 经过加密存储

## 查看客户端配置

### 方法 1: 查看 .env 文件 (推荐)

**Windows PowerShell**:
```powershell
# 查看所有客户端配置
cd deploy/prod
cat .env | Select-String "CLIENT_ID|CLIENT_SECRET"

# 或使用 findstr
type .env | findstr /I "CLIENT_ID CLIENT_SECRET"
```

**Linux/macOS**:
```bash
cd deploy/prod
cat .env | grep -E '(CLIENT_ID|CLIENT_SECRET)'
```

**示例输出**:
```env
# OneAuth Web Application
ONEAUTH_WEB_CLIENT_ID=oneauth-web
# ONEAUTH_WEB_CLIENT_SECRET=<no-secret-using-pkce>
ONEAUTH_WEB_REDIRECT_URI=https://login.h2os.cloud/callback

# OneAuth WeChat Mini Program
ONEAUTH_MINI_CLIENT_ID=oneauth-mini
# ONEAUTH_MINI_CLIENT_SECRET=<no-secret-using-pkce>
ONEAUTH_MINI_REDIRECT_URI=oneauth://callback

# Synnovator Web Application
SYNNOVATOR_WEB_CLIENT_ID=synnovator-web
SYNNOVATOR_WEB_CLIENT_SECRET=xxxxxxxxxxxxxxxxxxxxxxxxx
SYNNOVATOR_WEB_REDIRECT_URI=https://synnovator.h2os.cloud/callback
```

### 方法 2: 使用导出脚本 (推荐)

我们提供了专门的脚本来导出和管理客户端配置。

#### Windows PowerShell:

```powershell
# 导出配置到文件
.\scripts\export-hydra-clients.ps1 -Environment prod

# 导出并同步到 .env 文件
.\scripts\export-hydra-clients.ps1 -Environment prod -SyncToEnv

# 测试环境
.\scripts\export-hydra-clients.ps1 -Environment test
```

#### Linux/macOS:

```bash
# 导出配置到文件
./scripts/export-hydra-clients.sh prod

# 测试环境
./scripts/export-hydra-clients.sh test
```

**输出文件**:
```
deploy/prod/hydra-clients-config.env       # 环境变量格式
deploy/prod/hydra-clients-config.json      # JSON 格式
```

### 方法 3: 直接查询 Hydra API

**列出所有客户端**:
```bash
cd deploy/prod
docker compose exec hydra hydra list clients --endpoint http://localhost:4445
```

**查看特定客户端详情**:
```bash
docker compose exec hydra hydra get client oneauth-web --endpoint http://localhost:4445
```

**JSON 格式输出**:
```bash
docker compose exec hydra hydra get client oneauth-web \
  --endpoint http://localhost:4445 \
  --format json
```

### 方法 4: 查询数据库 (高级)

```bash
# 连接到数据库
docker compose exec postgres psql -U oneauth -d oneauth

# 查询客户端列表
SELECT id, client_name FROM hydra_client;

# 查看特定客户端（不包含 secret，因为已加密）
SELECT * FROM hydra_client WHERE id = 'oneauth-web';
```

## 导出的配置格式

### 环境变量格式 (.env)

```env
# OneAuth Web Application
ONEAUTH_WEB_CLIENT_ID=oneauth-web
ONEAUTH_WEB_CLIENT_SECRET=<secret-or-pkce>
ONEAUTH_WEB_REDIRECT_URI=https://login.h2os.cloud/callback

# Synnovator Web Application
SYNNOVATOR_WEB_CLIENT_ID=synnovator-web
SYNNOVATOR_WEB_CLIENT_SECRET=xxxxxxxxxxxxx
SYNNOVATOR_WEB_REDIRECT_URI=https://synnovator.h2os.cloud/callback
```

### JSON 格式 (.json)

```json
{
  "environment": "prod",
  "generated_at": "2025-01-15T08:30:00Z",
  "clients": [
    {
      "client_id": "oneauth-web",
      "client_name": "OneAuth Web Application",
      "client_secret": null,
      "auth_method": "none (PKCE)",
      "redirect_uris": "https://login.h2os.cloud/callback",
      "grant_types": "authorization_code,refresh_token",
      "scope": "openid profile email offline"
    },
    {
      "client_id": "synnovator-web",
      "client_name": "Synnovator Web Application",
      "client_secret": "xxxxxxxxxxxxxx",
      "auth_method": "client_secret_basic",
      "redirect_uris": "https://synnovator.h2os.cloud/callback",
      "grant_types": "authorization_code,refresh_token",
      "scope": "openid profile email offline"
    }
  ]
}
```

## 配置多端应用

### 1. 自动方式 (推荐)

使用导出脚本将配置导出到文件，然后在各端应用中引用：

```bash
# 1. 导出配置
cd deploy/prod
.\scripts\export-hydra-clients.ps1 -Environment prod

# 2. 复制到各端应用
# Web 应用
cp hydra-clients-config.env ../../synnovator-collection/frontend/.env.hydra

# 小程序
cp hydra-clients-config.env ../../wechat-mini/.env.hydra

# 移动应用
cp hydra-clients-config.env ../../mobile-app/.env.hydra
```

### 2. 手动方式

从 `deploy/prod/.env` 或导出的配置文件中，复制相应的配置到各端应用的 `.env` 文件。

**Web 应用示例** (synnovator-collection/frontend/.env):
```env
# OAuth2 配置
VITE_OAUTH2_CLIENT_ID=synnovator-web
VITE_OAUTH2_CLIENT_SECRET=xxxxxxxxxxxxx
VITE_OAUTH2_REDIRECT_URI=https://synnovator.h2os.cloud/callback
VITE_OAUTH2_AUTHORIZE_URL=https://oauth.h2os.cloud/oauth2/auth
VITE_OAUTH2_TOKEN_URL=https://oauth.h2os.cloud/oauth2/token
```

**小程序示例** (.env):
```env
# OAuth2 配置
OAUTH2_CLIENT_ID=oneauth-mini
OAUTH2_REDIRECT_URI=oneauth://callback
OAUTH2_AUTHORIZE_URL=https://oauth.h2os.cloud/oauth2/auth
OAUTH2_TOKEN_URL=https://oauth.h2os.cloud/oauth2/token
```

## 自动更新配置

### 使用脚本自动同步

在 `deploy.sh` 中添加导出步骤，使每次部署时自动导出配置：

**修改 deploy/prod/deploy.sh**:
```bash
# 在步骤 6 之后添加
print_header "导出客户端配置"
if [ -f "./scripts/export-hydra-clients.sh" ]; then
    ./scripts/export-hydra-clients.sh prod
    print_success "客户端配置已导出"
fi
```

### 使用 Git Hooks

在项目根目录创建 `.git/hooks/post-merge`:
```bash
#!/bin/bash
# 自动导出配置
cd deploy/prod
./scripts/export-hydra-clients.sh prod
```

### 使用 CI/CD

在 CI/CD 流程中添加导出步骤：

```yaml
# .github/workflows/deploy.yml
- name: Export Hydra clients
  run: |
    cd deploy/prod
    ./scripts/export-hydra-clients.sh prod

- name: Upload configs
  uses: actions/upload-artifact@v3
  with:
    name: hydra-configs
    path: deploy/prod/hydra-clients-config.*
```

## 定期覆盖更新

如果希望每次部署都覆盖配置文件，可以修改导出脚本，取消交互式确认：

### 修改 export-hydra-clients.sh

**原代码** (第 295-317 行):
```bash
print_info "是否要将配置同步到 .env 文件？"
read -p "继续? (y/N): " -n 1 -r
echo

if [[ $REPLY =~ ^[Yy]$ ]]; then
    # 同步逻辑
fi
```

**修改为自动同步**:
```bash
# 自动同步到 .env 文件
if [ -f .env ]; then
    BACKUP_FILE=".env.backup.$TIMESTAMP"
    cp .env "$BACKUP_FILE"
    print_success ".env 已备份到: $BACKUP_FILE"
fi

# 同步逻辑...
```

### 或添加命令行参数

```bash
# 添加参数解析
AUTO_SYNC=false
while [[ $# -gt 0 ]]; do
    case $1 in
        --auto-sync)
            AUTO_SYNC=true
            shift
            ;;
    esac
done

# 在同步部分使用
if [ "$AUTO_SYNC" = true ]; then
    # 自动同步
fi
```

使用方式：
```bash
./scripts/export-hydra-clients.sh prod --auto-sync
```

## 客户端配置说明

### OneAuth Web (oneauth-web)
- **用途**: OneAuth 登录/注册 Web UI
- **认证方式**: PKCE (无 client_secret)
- **Redirect URI**: `https://login.h2os.cloud/callback`

### OneAuth Mini (oneauth-mini)
- **用途**: 微信小程序
- **认证方式**: PKCE (无 client_secret)
- **Redirect URI**: `oneauth://callback`

### Synnovator Web (synnovator-web)
- **用途**: Synnovator 主应用
- **认证方式**: Client Secret Basic
- **Redirect URI**: `https://synnovator.h2os.cloud/callback`

## 安全注意事项

1. **敏感信息保护**:
   - `.env` 文件包含敏感信息，不要提交到 Git
   - 确保 `.gitignore` 中包含 `.env` 和 `*.backup.*`

2. **Client Secret**:
   - 仅在服务端使用 client_secret
   - 前端应用（Web、小程序）使用 PKCE，不需要 secret

3. **配置备份**:
   - 每次运行导出脚本都会创建 `.env.backup.*` 备份
   - 定期清理旧的备份文件

4. **生产环境**:
   - 生产环境的 `.env` 文件应该通过安全渠道分发
   - 考虑使用密钥管理服务（如 AWS Secrets Manager、Azure Key Vault）

## 常见问题

### Q: 如何重新生成 client_secret?

A: 删除客户端并重新创建：
```bash
cd deploy/prod
./scripts/init-hydra-clients.sh prod --recreate
```

### Q: 客户端配置丢失了怎么办?

A: 从三个地方恢复：
1. 查找 `.env.backup.*` 备份文件
2. 从 Hydra 数据库导出（使用导出脚本）
3. 从 Git 历史恢复（如果之前提交过）

### Q: 如何为新应用添加客户端?

A: 修改 `scripts/init-hydra-clients.sh`，添加新的客户端配置：
```bash
CLIENTS['new-app']=$(cat <<EOF
{
  "client_id": "new-app",
  "client_name": "New Application",
  "grant_types": ["authorization_code", "refresh_token"],
  "response_types": ["code"],
  "redirect_uris": ["https://new-app.h2os.cloud/callback"],
  "scope": "openid profile email offline",
  "token_endpoint_auth_method": "none",
  "skip_consent": true
}
EOF
)
```

### Q: 多个环境如何管理配置?

A: 为每个环境单独运行导出脚本：
```bash
# 测试环境
./scripts/export-hydra-clients.sh test

# 生产环境
./scripts/export-hydra-clients.sh prod
```

## 相关文档

- [OAuth2 PKCE 实现](./OAUTH2_PKCE_IMPLEMENTATION.md)
- [部署指南](../README.md)
- [Ory Hydra 文档](https://www.ory.sh/hydra/docs/)
