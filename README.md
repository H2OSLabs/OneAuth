# One-Auth 统一登录系统

基于 React 和 Ory Kratos 的云原生身份认证解决方案，提供完全自定义的登录界面和用户体验。

## 🎯 核心特性

- ✅ **完全自定义UI** - 所有认证流程都在 one-auth 完成，无需跳转到第三方页面
- ✅ **基于 Ory Kratos** - 轻量级、云原生的身份管理系统（Identity Management）
- ✅ **Session Cookie 认证** - 无需手动管理 JWT Token，Cookie 自动随请求发送
- ✅ **多种认证方式** - 支持密码、手机验证码、邮箱验证码登录
- ✅ **社交登录** - 作为 OAuth2/OIDC Consumer，接入 Google、GitHub 等提供者
- ✅ **用户生命周期** - 完整的注册、登录、验证、恢复、设置流程
- ✅ **多因素认证** - 支持 TOTP、WebAuthn 等双因素认证（AAL2）
- ✅ **账号管理** - 密码重置、个人信息修改、会话管理

## ⚠️ 重要说明

**One-Auth (Kratos) 不是 OAuth2/OIDC Provider**

- ❌ One-Auth 本身**不能**作为其他应用的 OAuth2/OIDC 授权服务器
- ✅ One-Auth **可以**接入外部 OAuth2/OIDC 提供者（如 Google、GitHub）
- ✅ 认证方式：**Session Cookie**（非 OAuth2 Token）
- ✅ 集成方式：共享 Cookie 域名或通过 Kratos Admin API 验证会话

**如需 OAuth2/OIDC Provider 功能**，请参考 [HYDRA_INTEGRATION.md](HYDRA_INTEGRATION.md) 了解如何集成 Ory Hydra。

## 🚀 快速开始

### 前置要求

- Docker & Docker Compose
- Go 1.21+ (本地开发)
- Node.js 18+ (本地开发)
- 阿里云短信服务账号

### 方式 1: Docker Compose 部署（推荐）

```bash
# 1. 配置环境变量
cp .env.example .env
# 编辑 .env 文件，填写阿里云短信配置

# 2. 启动所有服务
docker-compose up -d

# 3. 查看日志
docker-compose logs -f one-auth

# 4. 访问服务
# Web UI: http://localhost
# SMS API: http://localhost/api/sms/
```

### 方式 2: 本地开发（Docker）

```bash
# 1. 启动依赖服务（Kratos + PostgreSQL + Redis）
docker-compose up -d postgres kratos redis

# 2. 配置环境变量
export SMS_ACCESS_KEY_ID=your_key
export SMS_ACCESS_KEY_SECRET=your_secret
export KRATOS_PUBLIC_URL=http://localhost:4433
export KRATOS_ADMIN_URL=http://localhost:4434

# 3. 构建并运行
.\scripts\build.ps1  # Windows
./bin/one-auth.exe   # 启动服务

# 4. 访问服务
# API: http://localhost:8080
# Web: http://localhost:8081
```

### 方式 3: 本地开发（无 Docker）

适合没有 Docker 的开发环境。

**前置要求**:
- PostgreSQL 14+
- Ory Kratos 可执行文件 ([下载地址](https://github.com/ory/kratos/releases))

**快速启动**:
```powershell
# Windows (PowerShell)
.\scripts\start-local.ps1

# Linux/macOS (Bash)
./scripts/start-local.sh
```

详细说明请参考 [LOCAL_TESTING.md](LOCAL_TESTING.md)  
完整部署指南请参考 [DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md)

## 📋 技术栈

### 后端
- **语言**: Go 1.21+
- **认证**: Ory Kratos v1.0 (Admin API)
- **短信**: 阿里云短信 SDK v3.0.6
- **数据库**: PostgreSQL 14
- **缓存**: 内存缓存 (未来支持 Redis)
- **服务器**: 双 HTTP 服务器 (API + Web)

### 前端
- **框架**: React 19+ + TypeScript
- **构建**: Vite
- **路由**: React Router v7
- **UI**: Ant Design 5
- **样式**: TailwindCSS
- **状态**: Zustand

### 基础设施
- **网关**: Nginx
- **容器**: Docker & Docker Compose
- **构建**: Multi-stage Dockerfile

## 🏗️ 项目结构

```
one-auth/
├── cmd/one-auth/                # 应用入口
│   ├── main.go                 # 主程序（双服务器启动）
│   └── embed/dist/             # 嵌入的前端文件（构建生成）
├── internal/                    # 内部包（Go internal 约束）
│   ├── config/                 # 配置管理
│   │   └── config.go          # 环境变量加载和验证
│   ├── sms/                    # SMS 服务
│   │   ├── provider.go        # 短信提供商接口
│   │   ├── aliyun.go          # 阿里云短信实现
│   │   ├── sender.go          # 验证码生成、缓存、限流
│   │   └── handler.go         # HTTP 处理器
│   ├── kratos/                 # Kratos 客户端
│   │   ├── types.go           # 类型定义
│   │   └── client.go          # Admin API 客户端
│   └── server/                 # HTTP 服务器
│       ├── api.go             # API 服务器 (:8080)
│       └── web.go             # Web 服务器 (:80)
├── web/                         # 前端源码
│   ├── src/
│   │   ├── components/         # 组件
│   │   ├── pages/              # 页面
│   │   ├── services/           # API 服务
│   │   ├── hooks/              # 自定义 Hooks
│   │   ├── store/              # 状态管理
│   │   └── utils/              # 工具函数
│   ├── package.json
│   └── vite.config.ts
├── configs/                     # 配置文件
│   └── nginx.conf              # Nginx 网关配置
├── kratos/                      # Kratos 配置
│   ├── kratos.yml              # Kratos 主配置
│   └── identity.schema.json    # 用户数据模型
├── scripts/                     # 构建脚本
│   ├── build.sh                # Linux/Mac 构建
│   └── build.ps1               # Windows 构建
├── bin/                         # 编译输出（自动生成）
│   └── one-auth.exe            # Windows 可执行文件
├── archived/                    # 归档文件
│   ├── old-architecture/       # 旧架构文件
│   │   ├── docs/              # 旧文档
│   │   ├── scripts/           # 旧脚本
│   │   └── kratos-fork/       # Kratos Fork 代码
│   └── old-keycloak/          # Keycloak 相关文件
├── docker-compose.yml           # Docker 编排
├── Dockerfile                   # One-Auth 镜像
├── go.mod                       # Go 模块
├── .env.example                 # 环境变量模板
├── DEPLOYMENT_GUIDE.md          # 部署指南
├── IMPLEMENTATION_RECORD.md     # 实现记录
└── README.md                    # 本文档
```

## 🔐 认证功能

### Session Cookie 认证机制

One-Auth 使用 Ory Kratos 的 Session Cookie 认证：

- **自动管理**：Cookie 随请求自动发送，无需手动添加 Token
- **安全性**：HttpOnly、SameSite、Secure 标志保护
- **会话管理**：支持会话过期、刷新、撤销
- **AAL 等级**：支持单因素 (AAL1) 和双因素 (AAL2) 认证

### 多种认证方式

#### 1. 密码登录
- 用户名/邮箱/手机号 + 密码
- 密码强度校验（最少8位，包含大小写字母和数字）
- 支持记住登录状态

#### 2. 短信验证登录

完整的短信验证流程：

1. **发送验证码** (`POST /api/sms/send`)
   - 输入手机号码
   - 发送 6 位数验证码到手机
   - 验证码有效期 5 分钟
   - 限流：每小时最多 10 次

2. **验证码登录** (`POST /api/sms/verify`)
   - 输入手机号和验证码
   - 自动创建或查找 Kratos 身份
   - 返回 Kratos 会话
   - 会话有效期 24 小时

#### 3. 邮箱验证码登录
- Kratos Code 方法
- 发送验证码到邮箱
- 无密码快速登录

#### 4. 社交登录（OIDC）
- 支持 Google、GitHub 等 OAuth2/OIDC 提供者
- 作为 OIDC Consumer 接入
- 自动创建或关联账号

### 用户生命周期管理

#### 注册流程
- 邮箱注册（带邮箱验证）
- 手机号注册（带 SMS 验证）
- 支持从 SMS 登录跳转到注册

#### 账号恢复
- 邮箱验证码找回密码
- 手机验证码找回密码

#### 账号设置
- 修改密码
- 绑定/更换邮箱
- 绑定/更换手机号
- 启用双因素认证 (TOTP)

### 集成方式

#### 方式 1: 共享 Cookie（同域名）
适用于同一主域名下的多个应用：
```
应用 A: app1.yourdomain.com
应用 B: app2.yourdomain.com
One-Auth: auth.yourdomain.com

Cookie Domain: .yourdomain.com
```

#### 方式 2: Kratos Admin API
其他应用通过 Admin API 验证会话：
```bash
GET /admin/sessions/whoami
Cookie: ory_kratos_session=...
```

#### 方式 3: Kratos + Hydra（OAuth2 Provider）
需要标准 OAuth2/OIDC 集成时，参考 [HYDRA_INTEGRATION.md](HYDRA_INTEGRATION.md)

### 部署特性

- **单一二进制**: 前端资源嵌入到 Go 可执行文件
- **无状态设计**: 支持水平扩展
- **健康检查**: 提供 `/health` 端点
- **CORS 支持**: 跨域资源共享配置

## 🔧 开发指南

### 本地开发环境

**前端开发**
```bash
cd web
npm install
npm run dev  # 启动 Vite 开发服务器 (http://localhost:5173)
```

**后端开发**
```bash
# 修改代码后重新构建
.\scripts\build.ps1  # Windows
./scripts/build.sh   # Linux/Mac

# 运行
./bin/one-auth.exe
```

### 添加新的短信提供商

在 `internal/sms/` 目录中：

1. 实现 `Provider` 接口：
   ```go
   type TencentSMS struct {
       // 配置字段
   }
   
   func (t *TencentSMS) SendCode(phone, code string) error {
       // 实现发送逻辑
   }
   
   func (t *TencentSMS) ValidateConfig() error {
       // 验证配置
   }
   ```

2. 在 `sender.go` 中注册：
   ```go
   provider = &TencentSMS{
       // 初始化配置
   }
   ```

### 修改验证码逻辑

编辑 `internal/sms/sender.go`：

```go
// 修改验证码长度
codeLength := 6  // 改为 4 或 8

// 修改过期时间
CodeExpiration = 10 * time.Minute  // 改为 10 分钟

// 修改限流策略
RateLimit = 5  // 每小时 5 次
```

### 扩展 Kratos 集成

在 `internal/kratos/client.go` 中添加新方法：

```go
func (c *Client) DeleteIdentity(id string) error {
    // 删除用户
}

func (c *Client) UpdateIdentity(id string, traits map[string]interface{}) error {
    // 更新用户信息
}
```

## 📦 部署

完整的部署指南请参考 [DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md)

### Docker Compose 快速部署

```bash
# 1. 配置环境变量
cp .env.example .env
# 编辑 .env 填写短信配置

# 2. 启动所有服务
docker-compose up -d

# 3. 访问
# http://localhost - Web UI
# http://localhost/api/sms/ - SMS API
```

### 本地开发部署

```bash
# 1. 启动依赖服务
docker-compose up -d postgres kratos redis

# 2. 构建
.\scripts\build.ps1  # Windows
./scripts/build.sh   # Linux/Mac

# 3. 运行
./bin/one-auth.exe
```

### API 端点

| 方法 | 路径 | 说明 |
|-----|------|------|
| POST | `/api/sms/send` | 发送短信验证码 |
| POST | `/api/sms/verify` | 验证码登录 |
| GET | `/health` | 健康检查 |

## 🔍 常见问题

### 1. SMS 发送失败

```bash
# 检查日志
docker-compose logs one-auth

# 验证环境变量
docker-compose exec one-auth env | grep SMS
```

### 2. Kratos 连接失败

```bash
# 检查 Kratos 状态
docker-compose ps kratos

# 测试 Kratos Admin API
curl http://localhost:4434/health/ready
```

### 3. 前端无法加载

检查 embed 目录是否包含构建产物：
```bash
ls cmd/one-auth/embed/dist/
```

### 4. 编译失败

确保使用正确的 Go 版本（1.21+）：
```bash
go version
go mod tidy
```

## 📚 文档

### 核心文档
- **[DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md)** - 完整部署指南 ⭐⭐⭐⭐⭐
- **[HYDRA_INTEGRATION.md](HYDRA_INTEGRATION.md)** - Ory Hydra 集成指南（OAuth2/OIDC Provider）⭐⭐⭐⭐⭐
- **[LOCAL_TESTING.md](LOCAL_TESTING.md)** - 本地测试指南（无 Docker）
- **[IMPLEMENTATION_RECORD.md](IMPLEMENTATION_RECORD.md)** - 实现记录
- **[QUICK_REFERENCE.md](QUICK_REFERENCE.md)** - 快速参考

### 归档文档

旧架构（Kratos Fork 方案）的文档已归档到 `archived/old-architecture/docs/`

### 外部资源

- [Ory Kratos 文档](https://www.ory.sh/docs/kratos) - 身份管理系统
- [Ory Hydra 文档](https://www.ory.sh/hydra/docs/) - OAuth2/OIDC 授权服务器
- [阿里云短信 API](https://help.aliyun.com/document_detail/101346.html)
- [Go 文档](https://go.dev/doc/)
- [React 文档](https://react.dev/)

## 架构演进

### v3.0 (当前版本) - 独立服务架构

```
┌─────────┐
│  Nginx  │  统一网关
└────┬────┘
     │
     ├──────────┬────────────┬──────────┐
     ▼          ▼            ▼          ▼
 ┌──────┐  ┌───────┐  ┌────────┐  ┌────────┐
 │ Web  │  │ SMS   │  │ Kratos │  │ Kratos │
 │ :80  │  │ API   │  │ Self   │  │ Session│
 └──────┘  │ :8080 │  │ Service│  └────────┘
           └───────┘  └────────┘
           
           One-Auth Service
```

**优势**:
- ✅ 不修改 Kratos 源码
- ✅ 使用官方 Kratos 镜像
- ✅ 独立部署和扩展
- ✅ Go internal 包强制 API 边界

### v2.0 (已废弃) - Kratos Fork

Fork Ory Kratos 源码，添加 SMS 扩展

**问题**:
- ❌ 维护困难（需要跟进上游更新）
- ❌ 耦合度高
- ❌ 部署复杂

### v1.0 (已归档) - Keycloak

基于 Keycloak 的传统方案

**问题**:
- ❌ 资源占用大 (1-2GB)
- ❌ UI 定制困难
- ❌ 无邮箱验证码支持

## 开发进度

### ✅ 已完成

**核心架构**
- [x] Go internal 包结构设计
- [x] 双服务器架构（API + Web）
- [x] Kratos Admin API 集成
- [x] SMS 服务实现
- [x] 前端资源嵌入

**部署配置**
- [x] Docker Compose 配置
- [x] Nginx 网关配置
- [x] Dockerfile 多阶段构建
- [x] 构建脚本（Windows + Linux）

**文档**
- [x] DEPLOYMENT_GUIDE.md
- [x] IMPLEMENTATION_RECORD.md
- [x] API 文档
- [x] 归档旧架构文档

### 🚧 待完成

- [ ] 单元测试
- [ ] 集成测试
- [ ] 前端 SMS 登录 UI
- [ ] CI/CD 流水线

## 📝 更新日志

### v3.0.0 (2025-11-04) - 独立服务架构

- 🚀 **重大重构**：从 Kratos Fork 改为独立服务架构
- ✨ Go internal 包结构（cmd/ + internal/）
- ✨ 双服务器设计（API :8080 + Web :80）
- ✨ Nginx 网关统一路由
- ✨ 阿里云短信集成（内存缓存 + 限流）
- ✨ Kratos Admin API 客户端
- 📦 单一二进制部署（嵌入前端）
- 🏗️ Docker 多阶段构建
- 📚 完整部署文档和实现记录
- 🗂️ 归档旧架构文件

### v2.0.0 (2025-11) - Kratos Fork (已废弃)

- Fork Ory Kratos 添加 SMS 扩展
- 问题：维护困难，耦合度高
- 已归档到 `archived/old-architecture/`

### v1.0.0 (2025-01) - Keycloak (已归档)

- 基于 Keycloak 的初始版本
- 问题：资源占用大，UI 定制困难
- 已归档到 `archived/old-keycloak/`

## 📄 许可证

MIT License

## 👥 作者

One-Auth Team @ H2OS Labs

## 🙏 致谢

- [Ory Kratos](https://www.ory.sh/kratos/) - 轻量级身份认证系统
- [Ant Design](https://ant.design/) - 企业级 UI 组件库
- [React](https://react.dev/) - 用户界面库
