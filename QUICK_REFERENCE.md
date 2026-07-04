# One-Auth 快速参考

## 🚀 一键启动

### 开发模式
```bash
# 终端 1：启动后端
docker-compose up -d

# 终端 2：启动前端
cd web && npm run dev
```

### 生产模式
```bash
./scripts/build-all.sh
./bin/kratos-one-auth serve all --config kratos/kratos.yml
```

## 📁 核心文件

| 文件 | 说明 | 何时修改 |
|------|------|---------|
| `web/src/services/kratos.ts` | Kratos API 封装 | 添加新 API 时 |
| `web/src/hooks/useAuth.ts` | 认证状态管理 | 改变认证逻辑时 |
| `web/src/components/LoginForm/` | 登录表单 | 修改登录 UI 时 |
| `kratos/kratos.yml` | Kratos 主配置 | 改变认证流程时 |
| `kratos/identity.schema.json` | 用户数据模型 | 添加用户字段时 |
| `kratos-fork/main.go` | 主程序入口 | 扩展核心功能时 |
| `kratos-fork/sms/aliyun.go` | 阿里云短信 | 修改短信逻辑时 |

## 🔧 常用命令

### Docker 操作
```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f kratos

# 停止服务
docker-compose down

# 重启 Kratos
docker-compose restart kratos

# 清理并重启
docker-compose down -v && docker-compose up -d
```

### 前端操作
```bash
# 进入前端目录
cd web

# 安装依赖
npm install

# 开发模式
npm run dev

# 构建生产版本
npm run build

# 类型检查
npm run type-check

# Lint 检查
npm run lint
```

### 后端操作
```bash
# 进入后端目录
cd kratos-fork

# 下载依赖
go mod download

# 编译
go build -o ../bin/kratos-one-auth .

# 或使用 Make
make build-kratos

# 运行
../bin/kratos-one-auth serve all --config ../kratos/kratos.yml
```

### 构建操作
```bash
# 只构建前端
./scripts/build-web.sh

# 只构建后端
./scripts/build-kratos.sh

# 构建全部
./scripts/build-all.sh

# 使用 Make（在 kratos-fork/ 目录）
cd kratos-fork
make build-all
```

## 🌐 访问地址

### 开发模式
- 前端 UI: http://localhost:5173
- Kratos Public API: http://localhost:4433
- Kratos Admin API: http://localhost:4434
- MailSlurper (邮件): http://localhost:4436
- Redis: localhost:6379

### 生产模式
- 应用 (前端+后端): http://localhost:4433/app/
- Kratos API: http://localhost:4433/

## 🔑 API 端点

### 前端常用 API
```typescript
// 初始化登录流程
GET /self-service/login/browser

// 提交登录
POST /self-service/login?flow=<flow_id>

// 初始化注册流程
GET /self-service/registration/browser

// 提交注册
POST /self-service/registration?flow=<flow_id>

// 获取当前会话
GET /sessions/whoami

// 登出
GET /self-service/logout/browser
```

### Admin API
```bash
# 获取所有用户
curl http://localhost:4434/admin/identities

# 获取特定用户
curl http://localhost:4434/admin/identities/<id>

# 删除用户
curl -X DELETE http://localhost:4434/admin/identities/<id>
```

## 🐛 故障排查

### 问题 1: Kratos 启动失败
```bash
# 查看日志
docker-compose logs kratos

# 常见原因：
# - PostgreSQL 未就绪 → 等待 30 秒后重试
# - 配置文件错误 → 检查 kratos/kratos.yml
# - 端口被占用 → 修改 docker-compose.yml 端口
```

### 问题 2: 前端无法访问后端
```bash
# 检查 Kratos 是否运行
curl http://localhost:4433/health/ready

# 检查 CORS 配置
# 编辑 kratos/kratos.yml 的 serve.public.cors
```

### 问题 3: 邮件发送失败
```bash
# 开发环境：访问 MailSlurper
open http://localhost:4436

# 生产环境：检查 SMTP 配置
# 编辑 kratos/kratos.yml 的 courier.smtp
```

### 问题 4: Session 丢失
```typescript
// 确保前端请求包含凭证
axios.create({
  baseURL: 'http://localhost:4433',
  withCredentials: true,  // 必须设置
})
```

### 问题 5: 构建失败
```bash
# 清理缓存
cd web
rm -rf node_modules dist
npm install

cd ../kratos-fork
rm -rf embed/dist
go clean -cache

# 重新构建
cd ..
./scripts/build-all.sh
```

## 📝 配置模板

### 添加社交登录
```yaml
# kratos/kratos.yml
selfservice:
  methods:
    oidc:
      enabled: true
      config:
        providers:
          - id: google
            provider: google
            client_id: YOUR_CLIENT_ID
            client_secret: YOUR_SECRET
            mapper_url: file:///etc/config/kratos/oidc.google.jsonnet
            scope:
              - email
              - profile
```

### 添加用户字段
```json
// kratos/identity.schema.json
{
  "properties": {
    "traits": {
      "properties": {
        "phone": {
          "type": "string",
          "title": "手机号"
        }
      }
    }
  }
}
```

### 配置 SMTP
```yaml
# kratos/kratos.yml
courier:
  smtp:
    connection_uri: smtps://user:pass@smtp.example.com:465/
    from_address: noreply@example.com
    from_name: Your App
```

## 🔒 安全检查清单

- [ ] 更改 `kratos.yml` 中的 `secrets.cookie` 和 `secrets.cipher`
- [ ] 使用环境变量存储敏感信息
- [ ] 配置 HTTPS（生产环境）
- [ ] 启用 CORS 白名单
- [ ] 配置强密码策略
- [ ] 启用邮箱验证
- [ ] 设置 Session 过期时间
- [ ] 配置日志级别（生产环境不使用 debug）

## 📊 性能优化

### 前端优化
```typescript
// 路由懒加载
const Login = lazy(() => import('./pages/Login'))

// 组件懒加载
const UserProfile = lazy(() => import('./components/UserProfile'))

// 图片优化
<img loading="lazy" src="..." />
```

### 后端优化
```yaml
# kratos/kratos.yml
# 数据库连接池
dsn: postgres://user:pass@host/db?sslmode=disable&max_conns=20

# Session 存储优化
session:
  cookie:
    same_site: Lax
  lifespan: 24h
```

### Redis 优化
```bash
# 配置持久化
redis-cli CONFIG SET save "900 1 300 10 60 10000"

# 设置最大内存
redis-cli CONFIG SET maxmemory 256mb
redis-cli CONFIG SET maxmemory-policy allkeys-lru
```

## 📚 学习资源

### 官方文档
- [Ory Kratos 文档](https://www.ory.sh/docs/kratos/)
- [React 文档](https://react.dev/)
- [Vite 文档](https://vitejs.dev/)
- [Ant Design 文档](https://ant.design/)

### 项目文档
- [README.md](README.md) - 项目说明
- [KRATOS_SOLUTION.md](KRATOS_SOLUTION.md) - 方案设计 ⭐⭐⭐⭐⭐
- [KRATOS_FORK_PLAN.md](KRATOS_FORK_PLAN.md) - 实施计划
- [KRATOS_FORK_GUIDE.md](KRATOS_FORK_GUIDE.md) - 实施指南
- [VERIFICATION_CHECKLIST.md](VERIFICATION_CHECKLIST.md) - 验证清单

### 示例代码
```typescript
// 登录示例
const { flow } = useKratosFlow('login', initLoginFlow)
await submitLoginPassword(flow.id, email, password)

// 注册示例
const { flow } = useKratosFlow('registration', initRegistrationFlow)
await submitRegistration(flow.id, { email, password, username })

// 获取用户信息
const session = await whoami()
console.log(session.identity.traits)
```

## 🎯 快速定位

| 需求 | 文件位置 |
|------|---------|
| 修改登录页面 | `web/src/components/LoginForm/index.tsx` |
| 修改注册页面 | `web/src/components/RegisterForm/index.tsx` |
| 添加用户字段 | `kratos/identity.schema.json` |
| 配置认证流程 | `kratos/kratos.yml` |
| 添加 API 调用 | `web/src/services/kratos.ts` |
| 扩展短信功能 | `kratos-fork/sms/` |
| 修改路由 | `web/src/router.tsx` |
| 修改样式 | `web/src/index.css` |

---

**文档版本**: v1.0  
**最后更新**: 2025-11-04  
**维护者**: One-Auth Team
