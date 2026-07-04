# One-Auth 快速开始

## 📋 前置条件

### 开发环境
- Node.js 18+ 和 npm
- Go 1.21+
- Git

### 生产部署（可选）
- Docker & Docker Compose
- 阿里云短信服务账号

## 🚀 快速启动

### 1. 克隆项目

```bash
git clone <repository-url>
cd one-auth
```

### 2. 配置环境变量

创建 `.env` 文件：

```bash
cp .env.example .env
```

**最小配置**（本地开发）:
```bash
# 前端配置
VITE_KRATOS_PUBLIC_URL=http://localhost:4433

# 服务器配置
SERVER_ADDR=:4433

# 阿里云短信配置（必需，用于手机验证码）
ALIYUN_ACCESS_KEY_ID=your-access-key-id
ALIYUN_ACCESS_KEY_SECRET=your-access-key-secret
ALIYUN_SMS_SIGN_NAME=Your Sign Name
ALIYUN_SMS_TEMPLATE_CODE=SMS_123456789
```

> 💡 **提示**: 如果没有阿里云账号，可以暂时只测试密码登录和邮箱验证码功能。

### 3. 选择运行模式

#### 方式 A: 开发模式（推荐用于开发）

前后端分离，支持热重载：

```bash
# 终端 1: 启动后端服务
cd kratos-fork
go run .

# 终端 2: 启动前端开发服务器
cd web
npm install
npm run dev
```

访问: http://localhost:5173

#### 方式 B: 生产模式（单一二进制）

构建并运行单一可执行文件：

```bash
# 完整构建
cd kratos-fork
make build-all

# 运行
../bin/kratos-one-auth.exe  # Windows
# 或
../bin/kratos-one-auth       # Linux/Mac
```

访问: http://localhost:4433

## 🧪 测试 SMS 功能

### 1. 启动服务

```bash
cd kratos-fork
go run .
```

### 2. 运行测试程序

```bash
cd test
go run sms_test.go
```

测试程序会:
- 检查服务健康状态
- 发送测试验证码
- 提示输入收到的验证码
- 验证验证码是否正确

### 3. 手动测试

**发送验证码**:
```bash
curl -X POST http://localhost:4433/api/sms/send \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "+8613800138000",
    "purpose": "login"
  }'
```

**验证验证码**:
```bash
curl -X POST http://localhost:4433/api/sms/verify \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "+8613800138000",
    "code": "123456",
    "purpose": "login"
  }'
```

## 📦 生产部署

### Docker 部署

1. **构建镜像**:
```bash
docker build -t h2oslabs/one-auth:latest -f Dockerfile.kratos .
```

2. **运行容器**:
```bash
docker run -p 4433:4433 \
  -e ALIYUN_ACCESS_KEY_ID=your-key \
  -e ALIYUN_ACCESS_KEY_SECRET=your-secret \
  -e ALIYUN_SMS_SIGN_NAME="Your Sign" \
  -e ALIYUN_SMS_TEMPLATE_CODE=SMS_123456 \
  h2oslabs/one-auth:latest
```

3. **访问**:
```
http://localhost:4433
```

### 使用 Docker Compose (推荐)

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## 🎯 功能演示

### 登录

1. 访问 http://localhost:5173/login（开发）或 http://localhost:4433/login（生产）
2. 选择登录方式:
   - **密码登录**: 输入邮箱/用户名和密码
   - **邮箱验证码**: 输入邮箱，点击"发送验证码"，输入收到的验证码
   - **手机验证码**: 输入手机号，点击"发送验证码"，输入收到的短信验证码
3. 点击"登录"

### 注册

1. 访问 http://localhost:5173/register（开发）或 http://localhost:4433/register（生产）
2. 输入用户名和密码
3. 选择验证方式:
   - **邮箱验证**: 输入邮箱地址，注册后查收验证邮件
   - **手机验证**: 输入手机号，发送并验证短信验证码，立即注册成功
4. 可选填写姓名
5. 点击"注册"

## 🛠️ 常见问题

### Q: 无法发送短信验证码

**A**: 请检查:
1. 阿里云 AccessKey 是否正确
2. 阿里云短信服务是否已开通
3. 短信签名和模板是否已审核通过
4. 手机号格式是否正确（国际格式，如 +8613800138000）

### Q: 验证码总是显示"已过期"

**A**: 验证码默认5分钟过期，请在5分钟内使用。可以通过环境变量 `SMS_CODE_EXPIRATION` 调整过期时间（单位：秒）。

### Q: 频繁发送验证码被限制

**A**: 默认每小时限制10次。可以通过环境变量 `SMS_RATE_LIMIT_PER_HOUR` 调整限制次数。

### Q: 前端访问后端 API 出现跨域错误

**A**:
- 开发模式：Vite 已配置代理，无需担心
- 生产模式：后端已启用 CORS，支持所有来源

### Q: Go 编译失败

**A**: 请确保:
```bash
cd kratos-fork
go mod tidy
go mod download
```

### Q: 前端构建失败

**A**: 请确保:
```bash
cd web
rm -rf node_modules package-lock.json
npm install
npm run build
```

## 📚 下一步

- 查看 [实施状态报告](IMPLEMENTATION_STATUS.md) 了解项目详情
- 查看 [项目结构](PROJECT_STRUCTURE.md) 了解代码组织
- 查看 [API 参考](API_REFERENCE.md) 了解 API 使用

## 🆘 获取帮助

- 查看文档: [docs/](archived/docs/)
- 提交 Issue: GitHub Issues
- 查看日志: 运行时日志在终端输出

---

**祝你使用愉快！** 🎉
