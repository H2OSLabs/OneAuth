# One-Auth 快速开始指南

## 🚀 5分钟快速体验

### 步骤 1: 克隆并安装

```bash
# 克隆项目
git clone <repository-url>
cd one-auth

# 安装依赖
npm install
```

### 步骤 2: 启动 Kratos 服务

```bash
# 启动后端认证服务
npm run kratos:start
```

等待约 30 秒，直到看到所有服务启动完成。

### 步骤 3: 启动前端

```bash
# 启动开发服务器
npm run dev
```

### 步骤 4: 访问应用

打开浏览器访问: **http://localhost:5173**

### 步骤 5: 注册账号

1. 点击"注册"按钮
2. 输入邮箱、用户名和密码
3. 点击"注册"
4. 访问 http://localhost:4436 查看验证邮件（MailSlurper）
5. 复制验证码完成邮箱验证

恭喜！你已经成功运行 One-Auth 🎉

## 📋 可用的登录方式

### 1. 密码登录
- 输入邮箱/用户名和密码
- 立即登录

### 2. 邮箱验证码登录
- 输入邮箱地址
- 点击"发送验证码"
- 在 http://localhost:4436 查看验证码
- 输入验证码登录

### 3. 社交登录（需要配置）
- Google
- GitHub

## 🔧 配置说明

### 环境变量

项目使用 `.env.development` 文件配置，默认值：

```env
VITE_KRATOS_PUBLIC_URL=http://localhost:4433
VITE_KRATOS_ADMIN_URL=http://localhost:4434
VITE_APP_URL=http://localhost:5173
VITE_APP_NAME=One-Auth
```

### Kratos 配置

主要配置文件：`kratos/kratos.yml`

- **端口**: Public API (4433), Admin API (4434)
- **数据库**: PostgreSQL (自动创建)
- **邮件**: MailSlurper (开发环境)

## 🎯 核心功能

| 功能 | 状态 | 说明 |
|-----|------|------|
| 密码登录 | ✅ | 邮箱/用户名 + 密码 |
| 邮箱验证码登录 | ✅ | 发送验证码到邮箱 |
| 用户注册 | ✅ | 邮箱注册 + 邮箱验证 |
| 社交登录 | ✅ | Google/GitHub (需配置) |
| 账号恢复 | 🚧 | 密码重置 |
| 用户设置 | 🚧 | 修改资料/密码 |

## 📚 下一步

### 配置社交登录

1. 获取 OAuth 凭证（Google/GitHub）
2. 修改 `kratos/kratos.yml`:
   ```yaml
   selfservice:
     methods:
       oidc:
         config:
           providers:
             - id: google
               client_id: YOUR_CLIENT_ID
               client_secret: YOUR_CLIENT_SECRET
   ```
3. 重启 Kratos: `npm run kratos:stop && npm run kratos:start`

### 配置生产环境 SMTP

修改 `kratos/kratos.yml`:

```yaml
courier:
  smtp:
    connection_uri: smtps://user:password@smtp.gmail.com:587/
    from_address: noreply@yourdomain.com
    from_name: Your App Name
```

### 自定义用户字段

修改 `kratos/identity.schema.json` 添加新字段：

```json
{
  "traits": {
    "properties": {
      "company": {
        "type": "string",
        "title": "公司名称"
      }
    }
  }
}
```

## ❓ 常见问题

### Q: Kratos 启动失败怎么办？

```bash
# 检查 Docker 状态
docker ps

# 查看日志
docker logs kratos
docker logs kratos-postgres

# 重启服务
npm run kratos:stop
npm run kratos:start
```

### Q: 看不到验证邮件？

开发环境的邮件在 MailSlurper 中查看:
- 访问: http://localhost:4436
- 所有邮件都会在这里显示

### Q: CORS 错误怎么解决？

确保 `kratos/kratos.yml` 中包含前端地址:

```yaml
serve:
  public:
    cors:
      allowed_origins:
        - http://localhost:5173
```

### Q: 如何重置数据库？

```bash
# 停止服务
npm run kratos:stop

# 删除数据卷
docker volume rm one-auth_postgres-data

# 重新启动
npm run kratos:start
```

## 🔗 有用的链接

- [完整文档](README.md)
- [Kratos 方案设计](KRATOS_SOLUTION.md)
- [Ory Kratos 官方文档](https://www.ory.sh/docs/kratos/)

## 💡 提示

1. **MailSlurper** - 开发环境的邮件都在这里: http://localhost:4436
2. **Kratos Admin** - 管理 API 端口: http://localhost:4434
3. **日志查看** - `npm run kratos:logs` 查看实时日志

---

**🎉 现在你已经准备好开始开发了！**

如遇到问题，请查看 [README.md](README.md) 或提交 Issue。
