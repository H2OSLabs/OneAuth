# Kratos 配置文件说明

本项目包含两个 Kratos 配置文件，用于不同的部署环境。

## 配置文件对比

| 配置文件 | 用途 | 路径格式 | DSN | UI URL |
|---------|------|---------|-----|--------|
| `kratos.yml` | Docker 部署 | `/etc/config/kratos/` | `postgres://kratos:secret@postgres:5432/kratos` | `http://localhost:5173` |
| `kratos.local.yml` | 本地开发 | `./kratos/` | `postgres://postgres:postgres@localhost:5432/kratos` | `http://localhost:8081` |

## 主要区别

### 1. 文件路径

**kratos.yml** (Docker):
```yaml
identity:
  schemas:
    - id: default
      url: file:///etc/config/kratos/identity.schema.json
```

**kratos.local.yml** (本地):
```yaml
identity:
  schemas:
    - id: default
      url: file://./kratos/identity.schema.json
```

### 2. 数据库连接

**kratos.yml** (Docker):
```yaml
dsn: postgres://kratos:secret@postgres:5432/kratos?sslmode=disable
```
- 服务名: `postgres` (Docker Compose 服务名)
- 用户: `kratos` / 密码: `secret`

**kratos.local.yml** (本地):
```yaml
dsn: postgres://postgres:postgres@localhost:5432/kratos?sslmode=disable
```
- 主机: `localhost`
- 用户: `postgres` / 密码: `postgres`

### 3. UI URLs

**kratos.yml** (Docker):
```yaml
selfservice:
  default_browser_return_url: http://localhost:5173/
```
- 使用 Vite 开发服务器端口

**kratos.local.yml** (本地):
```yaml
selfservice:
  default_browser_return_url: http://localhost:8081/
```
- 使用 One-Auth Web 服务器端口

### 4. CORS 配置

**kratos.local.yml** 额外允许:
```yaml
allowed_origins:
  - http://localhost:8081  # One-Auth Web 服务器
```

### 5. Admin Base URL

**kratos.yml** (Docker):
```yaml
serve:
  admin:
    base_url: http://kratos:4434/
```
- 使用 Docker 服务名

**kratos.local.yml** (本地):
```yaml
serve:
  admin:
    base_url: http://localhost:4434/
```
- 使用 localhost

## 使用方式

### 本地开发

```bash
# Windows PowerShell
.\scripts\start-local.ps1

# Git Bash
./scripts/start-local.sh
```

自动使用 `kratos.local.yml`

### Docker 部署

```bash
docker-compose up -d
```

自动使用 `kratos.yml` (通过 volume 挂载到 `/etc/config/kratos/`)

## 注意事项

1. **不要修改 kratos.yml** - 它用于 Docker 部署，路径已配置为容器内路径
2. **本地开发修改 kratos.local.yml** - 使用相对路径和 localhost
3. **社交登录配置** - mapper_url 在两个文件中路径不同
4. **数据库用户** - 本地开发使用 postgres 超级用户，Docker 使用专用 kratos 用户

## 文件清单

```
kratos/
├── kratos.yml              # Docker 部署配置
├── kratos.local.yml        # 本地开发配置
├── identity.schema.json    # 用户数据模型
├── oidc.google.jsonnet     # Google 登录映射
└── oidc.github.jsonnet     # GitHub 登录映射
```
