# 快速启动指南 - One-Auth

## 架构概览

```
┌─────────────┐
│   Nginx     │  :80 (HTTP 入口)
│   Gateway   │
└──────┬──────┘
       │
       ├──────────────┬──────────────┬───────────────┐
       │              │              │               │
       ▼              ▼              ▼               ▼
   ┌────────┐   ┌────────┐   ┌─────────────┐  ┌──────────┐
   │  Web   │   │  SMS   │   │   Kratos    │  │  Kratos  │
   │ :80    │   │  API   │   │ Self-Service│  │ Sessions │
   │        │   │ :8080  │   │   :4433     │  │  :4433   │
   └────────┘   └────────┘   └─────────────┘  └──────────┘
       │            │              │                │
       └────────────┴──────────────┴────────────────┘
                          │
                    ┌─────▼─────┐
                    │ One-Auth  │
                    │  Service  │
                    └───────────┘
```

## 前置要求

- Docker & Docker Compose
- Node.js 18+ (本地开发)
- Go 1.21+ (本地开发)
- 阿里云短信服务账号

## 快速启动

### 方式一：Docker Compose（推荐）

```bash
# 1. 克隆项目
git clone <repository-url>
cd one-auth

# 2. 配置环境变量
cp .env.example .env
# 编辑 .env 文件，填写阿里云短信配置

# 3. 启动所有服务
docker-compose up -d

# 4. 查看日志
docker-compose logs -f one-auth

# 5. 访问服务
# - Web UI: http://localhost
# - SMS API: http://localhost/api/sms/
# - Kratos API: http://localhost/self-service/
```

### 方式二：本地开发

```bash
# 1. 启动依赖服务（Kratos + PostgreSQL）
docker-compose up -d postgres kratos redis

# 2. 设置环境变量
export SMS_ACCESS_KEY_ID=your_key
export SMS_ACCESS_KEY_SECRET=your_secret
export KRATOS_PUBLIC_URL=http://localhost:4433
export KRATOS_ADMIN_URL=http://localhost:4434

# 3. 构建并运行
./scripts/build.sh   # Linux/Mac
# 或
.\scripts\build.ps1  # Windows

./bin/one-auth       # Linux/Mac
# 或
.\bin\one-auth.exe   # Windows

# 4. 访问服务
# - API: http://localhost:8080
# - Web: http://localhost (需要 root 权限) 或 http://localhost:8081
```

## 服务端点

### Nginx 网关（:80）

| 路径 | 目标服务 | 说明 |
|-----|---------|------|
| `/` | one-auth:80 | Web UI（React SPA） |
| `/api/sms/*` | one-auth:8080 | SMS 验证 API |
| `/self-service/*` | kratos:4433 | Kratos 自助服务 API |
| `/sessions/*` | kratos:4433 | Kratos 会话 API |
| `/health` | nginx | 健康检查 |

### One-Auth API（:8080）

| 方法 | 路径 | 说明 |
|-----|------|------|
| POST | `/api/sms/send` | 发送验证码 |
| POST | `/api/sms/verify` | 验证码登录（返回 Kratos 会话） |
| GET | `/health` | 健康检查 |

#### 示例请求

**发送验证码**
```bash
curl -X POST http://localhost/api/sms/send \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "purpose": "login"
  }'
```

**验证码登录**
```bash
curl -X POST http://localhost/api/sms/verify \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "13800138000",
    "code": "123456"
  }'
```

响应示例：
```json
{
  "session": {
    "id": "session-id",
    "identity": {
      "id": "identity-id",
      "traits": {
        "phone": "13800138000"
      }
    },
    "expires_at": "2024-01-02T00:00:00Z"
  }
}
```

## 环境变量

### One-Auth 必需变量

```bash
# SMS 配置
SMS_ACCESS_KEY_ID=<阿里云 AccessKey ID>
SMS_ACCESS_KEY_SECRET=<阿里云 AccessKey Secret>
SMS_SIGN_NAME=<短信签名>
SMS_TEMPLATE_CODE=<短信模板代码>

# Kratos 配置
KRATOS_PUBLIC_URL=http://kratos:4433
KRATOS_ADMIN_URL=http://kratos:4434
```

### 可选变量

```bash
# 服务地址
API_ADDR=:8080
WEB_ADDR=:80

# Redis（未来使用）
REDIS_URL=redis://redis:6379/0
```

## 验证部署

```bash
# 1. 检查所有容器状态
docker-compose ps

# 2. 测试健康检查
curl http://localhost/health
curl http://localhost/api/sms/health  # 通过 Nginx
curl http://localhost:8080/health     # 直接访问

# 3. 测试 SMS 发送
curl -X POST http://localhost/api/sms/send \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800138000","purpose":"login"}'

# 4. 访问 Web UI
open http://localhost  # Mac
start http://localhost # Windows
```

## 目录结构

```
one-auth/
├── cmd/one-auth/          # 应用入口
│   ├── main.go           # 主程序（双服务器启动）
│   └── embed/dist/       # 嵌入的前端文件
├── internal/             # 内部包（不可外部导入）
│   ├── config/          # 配置管理
│   ├── sms/             # SMS 服务
│   ├── kratos/          # Kratos 客户端
│   └── server/          # HTTP 服务器
├── configs/             # 配置文件
│   └── nginx.conf       # Nginx 配置
├── scripts/             # 构建脚本
│   ├── build.sh         # Linux/Mac 构建
│   └── build.ps1        # Windows 构建
├── web/                 # 前端源码
├── docker-compose.yml   # Docker 编排
├── Dockerfile           # One-Auth 镜像
└── .env.example         # 环境变量模板
```

## 故障排查

### 问题：SMS 发送失败

```bash
# 检查 one-auth 日志
docker-compose logs one-auth

# 验证环境变量
docker-compose exec one-auth env | grep SMS
```

### 问题：Kratos 连接失败

```bash
# 检查 Kratos 状态
docker-compose ps kratos

# 测试 Kratos Admin API
curl http://localhost:4434/health/ready
```

### 问题：前端无法加载

```bash
# 检查 embed 目录
ls -la cmd/one-auth/embed/dist/

# 重新构建镜像
docker-compose build --no-cache one-auth
docker-compose up -d one-auth
```

## 开发工作流

```bash
# 1. 修改前端代码
cd web
npm run dev  # 开发服务器 :5173

# 2. 修改后端代码
# 编辑 internal/ 下的文件

# 3. 本地测试
./scripts/build.sh
./bin/one-auth

# 4. 构建 Docker 镜像
docker-compose build one-auth

# 5. 重启服务
docker-compose up -d one-auth
```

## 生产部署

1. **配置 HTTPS**
   - 取消 `nginx.conf` 中的 HTTPS 配置注释
   - 挂载 SSL 证书到 nginx 容器

2. **环境变量**
   - 使用 Docker secrets 或 vault 管理敏感信息
   - 不要将 `.env` 文件提交到版本控制

3. **资源限制**
   ```yaml
   # docker-compose.yml
   one-auth:
     deploy:
       resources:
         limits:
           cpus: '1'
           memory: 512M
   ```

4. **监控**
   - 配置 Prometheus metrics
   - 设置告警规则

## 下一步

- [ ] 编写单元测试
- [ ] 编写集成测试
- [ ] 设置 CI/CD 流水线
- [ ] 配置日志聚合
- [ ] 添加 Metrics 监控
- [ ] 配置水平扩展

## 参考文档

- [IMPLEMENTATION_RECORD.md](IMPLEMENTATION_RECORD.md) - 完整实现记录
- [Ory Kratos 文档](https://www.ory.sh/docs/kratos)
- [阿里云短信 API](https://help.aliyun.com/document_detail/101346.html)
