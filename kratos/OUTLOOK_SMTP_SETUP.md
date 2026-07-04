# Outlook SMTP 配置指南

## 配置步骤

### 1. 修改 `kratos/kratos.local.yml`

已修改 `courier.smtp.connection_uri`，请替换以下占位符：

```yaml
courier:
  smtp:
    connection_uri: smtp://your-email@outlook.com:your-password@smtp.office365.com:587/
    from_address: your-email@outlook.com
    from_name: H2OS Labs
```

### 2. 获取 Outlook 应用专用密码（推荐）

如果您的 Outlook 账户启用了**两步验证（2FA）**，需要生成应用专用密码：

1. 访问 Microsoft 账户安全页面：https://account.microsoft.com/security
2. 点击"高级安全选项"
3. 在"应用密码"部分，点击"创建新的应用密码"
4. 输入名称（如 "Kratos SMTP"）
5. 复制生成的密码（16位，无空格）
6. 在 `connection_uri` 中使用此密码替换 `your-password`

### 3. Outlook SMTP 服务器信息

- **服务器地址**: `smtp.office365.com`
- **端口**: `587`（推荐，支持 STARTTLS）
- **加密方式**: STARTTLS
- **认证**: 必须

### 4. 连接字符串格式

```
smtp://username:password@smtp.office365.com:587/
```

**示例**（使用应用专用密码）：
```
smtp://h2oslabs@outlook.com:abcd1234efgh5678@smtp.office365.com:587/
```

### 5. 常见问题

#### 问题 1: 认证失败 (535 Authentication failed)

**原因**：
- 密码错误
- 账户启用了两步验证但使用普通密码
- 账户被 Microsoft 安全策略限制

**解决方案**：
- 使用应用专用密码替代账户密码
- 确保账户可以发送邮件（登录 Outlook 网页版测试）

#### 问题 2: TLS/SSL 连接错误

**解决方案**：
- 确保使用端口 587（不是 465）
- Kratos 默认会使用 STARTTLS，无需额外配置

#### 问题 3: 连接超时

**原因**：
- 防火墙阻止出站连接
- 网络限制

**解决方案**：
```powershell
# 测试 SMTP 连接
Test-NetConnection -ComputerName smtp.office365.com -Port 587
```

### 6. 测试配置

修改配置后，重启 Kratos 并测试邮件发送：

```powershell
# 停止 Kratos
Stop-Process -Name kratos -Force -ErrorAction SilentlyContinue

# 启动 Kratos
cd D:\Work\h2os.cloud\one-auth
.\bin\kratos.exe serve all --config kratos\kratos.local.yml --dev --watch-courier
```

然后触发邮件验证流程（注册或密码恢复）。

### 7. 查看日志

Kratos 日志会显示邮件发送状态：

- ✅ 成功: `"Successfully sent email"`
- ❌ 失败: 会显示具体错误（认证失败、连接超时等）

### 8. 安全提示

⚠️ **不要将真实密码提交到 Git**

建议使用环境变量：

```yaml
courier:
  smtp:
    connection_uri: ${SMTP_CONNECTION_URI}
    from_address: ${SMTP_FROM_ADDRESS}
```

然后在启动前设置：

```powershell
$env:SMTP_CONNECTION_URI="smtp://your-email@outlook.com:app-password@smtp.office365.com:587/"
$env:SMTP_FROM_ADDRESS="your-email@outlook.com"
```

### 9. 备份恢复

如需恢复到 MailSlurper 测试环境：

```powershell
# 恢复备份
Copy-Item "kratos\kratos.local.yml.bak" "kratos\kratos.local.yml" -Force
```

或手动修改回：

```yaml
courier:
  smtp:
    connection_uri: smtp://test:test@localhost:1025/?disable_starttls=true
    from_address: h2oslabs@outlook.com
```

## 当前配置文件位置

- **活动配置**: `D:\Work\h2os.cloud\one-auth\kratos\kratos.local.yml`
- **备份配置**: `D:\Work\h2os.cloud\one-auth\kratos\kratos.local.yml.bak`
