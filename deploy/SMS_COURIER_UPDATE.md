# SMS Courier 配置更新说明

## 更新日期
2025-12-10

## 更新内容

### 1. 添加 Courier 模板目录
为测试和生产环境添加了 Kratos courier 模板，用于智能选择 SMS 或 Email 通道：

```
deploy/test/config/kratos/courier-templates/
deploy/prod/config/kratos/courier-templates/
```

每个目录包含 4 种验证码类型的模板：
- `login_code/valid/` - 登录验证码
- `registration_code/valid/` - 注册验证码
- `recovery_code/valid/` - 恢复验证码
- `verification_code/valid/` - 验证验证码

每种类型包含：
- `sms.body.gotmpl` - SMS 正文模板（仅包含验证码）
- `email.*.gotmpl` - Email 模板（用于邮箱验证）

### 2. 更新配置文件

#### deploy/test/config/kratos/kratos.yml
```yaml
courier:
  channels:
    - id: sms
      type: http
      request_config:
        url: https://one-auth.agentour.cloud/api/kratos/courier
        body: file:///etc/config/kratos/sms-body.jsonnet
  template_override_path: /etc/config/kratos/courier-templates  # 新增
```

#### deploy/test/config/kratos/identity.schema.json
为 phone 字段添加了 `recovery` 配置：
```json
"phone": {
  "ory.sh/kratos": {
    "credentials": {
      "code": { "identifier": true, "via": "sms" }
    },
    "verification": { "via": "sms" },
    "recovery": { "via": "sms" }  // 新增
  }
}
```

#### deploy/test/config/kratos/sms-body.jsonnet
Jsonnet 模板用于将 Kratos 的嵌套数据结构转换为 OneAuth API 期望的扁平格式。

### 3. 更新打包脚本

`deploy/test/package.sh` 和 `deploy/prod/package.sh` 现在会：
- 自动打包 `config/` 目录（包含 courier-templates）
- 自动清理 `.bak` 备份文件

## Kratos 通道选择机制

当用户请求验证码时，Kratos 会：

1. **检查输入的标识符类型**
   - 如果是手机号（如 `+8613800138000`）→ 查找 SMS 模板
   - 如果是邮箱（如 `user@example.com`）→ 查找 Email 模板

2. **查找对应的模板文件**
   - SMS: `courier-templates/login_code/valid/sms.body.gotmpl`
   - Email: `courier-templates/login_code/valid/email.body.gotmpl`

3. **选择通道**
   - 如果找到 SMS 模板 → 使用 HTTP webhook（SMS 通道）
   - 如果只有 Email 模板 → 使用 SMTP 通道

4. **发送验证码**
   - SMS 通道：Kratos → HTTP POST → OneAuth → Aliyun SMS API
   - Email 通道：Kratos → SMTP → 用户邮箱

## 完整数据流程

```
用户输入手机号 +8613800138000
          ↓
Kratos 识别为 phone 字段 (via: "sms")
          ↓
Kratos 查找 login_code/valid/sms.body.gotmpl
          ↓
找到 SMS 模板 → 使用 SMS 通道
          ↓
Kratos 生成验证码 "123456"
          ↓
使用 sms.body.gotmpl 渲染：{{ .LoginCode }} → "123456"
          ↓
Kratos 调用 HTTP webhook (sms-body.jsonnet 转换数据格式)
          ↓
POST https://one-auth.agentour.cloud/api/kratos/courier
{
  "to": "+8613800138000",
  "template_type": "login_code",
  "code": "123456"
}
          ↓
OneAuth handleKratosCourier 函数处理
          ↓
调用 Aliyun SMS API 发送短信
          ↓
用户收到验证码短信
```

## 部署步骤

### 1. 打包部署文件

在本地执行：
```bash
cd deploy/test
./package.sh
```

生成的压缩包包含所有必要文件，包括：
- ✅ courier-templates 目录
- ✅ sms-body.jsonnet
- ✅ 更新的 kratos.yml
- ✅ 更新的 identity.schema.json

### 2. 上传到服务器

```bash
scp oneauth-test-deploy-*.tar.gz user@server:/opt/
```

### 3. 在服务器上部署

```bash
cd /opt
tar -xzf oneauth-test-deploy-*.tar.gz
cd deploy-test

# 配置环境变量
cp .env.template .env
vi .env

# 执行部署
./deploy.sh
```

### 4. 验证部署

部署脚本会自动重启 Kratos。验证配置是否正确：

```bash
# 检查 courier 模板目录是否挂载
docker exec oneauth-test-kratos ls -la /etc/config/kratos/courier-templates/login_code/valid/

# 应该看到：
# sms.body.gotmpl
# email.body.gotmpl
# email.subject.gotmpl
# ...
```

### 5. 测试 SMS 验证码

1. 访问登录页面
2. 输入手机号（必须带 + 和国家代码）：`+8613800138000`
3. 点击"获取验证码"
4. 检查 Kratos 日志：
   ```bash
   docker logs -f oneauth-test-kratos 2>&1 | grep -i "login code"
   ```
5. 检查 OneAuth 日志：
   ```bash
   docker logs -f oneauth-test 2>&1 | grep -i "courier"
   ```
   应该看到：`📬 Kratos courier: to=+86138..., template=login_code, code=123456`

6. 确认收到短信

## 常见问题排查

### 问题 1: Kratos 日志显示 "Sending out login email with code"

**原因**：Kratos 没有找到 SMS 模板，使用了 email 通道

**排查**：
```bash
# 检查模板目录是否存在
docker exec oneauth-test-kratos ls /etc/config/kratos/courier-templates/login_code/valid/sms.body.gotmpl

# 检查配置文件
docker exec oneauth-test-kratos cat /etc/config/kratos/kratos.yml | grep template_override_path
```

### 问题 2: OneAuth 没有收到请求

**原因**：Kratos 使用了 SMTP 通道而不是 HTTP webhook

**解决**：
1. 确保输入的是手机号格式（必须带 + 和国家代码）
2. 确保 identity.schema.json 中 phone 字段配置正确
3. 重启 Kratos：`docker compose restart kratos`

### 问题 3: 返回 400 错误

**原因**：数据格式不匹配或 Jsonnet 模板有问题

**排查**：
```bash
# 检查 Jsonnet 模板
docker exec oneauth-test-kratos cat /etc/config/kratos/sms-body.jsonnet

# 查看详细错误
docker logs oneauth-test 2>&1 | grep -A 5 "courier"
```

## 生产环境部署

生产环境配置相同，只需：
```bash
cd deploy/prod
./package.sh
# 上传并部署到生产服务器
```

配置差异：
- URL: `https://login.h2os.cloud/api/kratos/courier`
- API Key: 使用生产环境的安全密钥
- 所有其他配置相同

## 回滚方案

如果遇到问题需要回滚：

1. 恢复之前的配置文件
2. 移除 courier-templates 目录
3. 重启 Kratos：`docker compose restart kratos`

注意：回滚后 SMS 验证码功能将不可用，只能使用邮箱验证。

## 技术细节

### 为什么需要 courier-templates？

Kratos 使用模板文件的**存在与否**来决定使用哪个通道：
- 存在 `sms.body.gotmpl` → 使用 SMS 通道（HTTP webhook）
- 不存在 → 使用 Email 通道（SMTP）

### 为什么需要 Jsonnet？

Kratos 发送的数据是嵌套结构：
```json
{
  "recipient": "+86138...",
  "template_type": "login_code",
  "template_data": {
    "login_code": "123456"  // 嵌套！
  }
}
```

OneAuth API 期望扁平结构：
```json
{
  "to": "+86138...",
  "template_type": "login_code",
  "code": "123456"  // 扁平！
}
```

Jsonnet 模板智能提取 `template_data` 中的验证码并转换为扁平格式。

## 更新历史

- **2025-12-10**: 初始配置，添加 courier-templates 和 Jsonnet 模板支持
