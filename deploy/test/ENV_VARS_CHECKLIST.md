# 测试环境环境变量检查清单

## 修复摘要

已修复 `docker-compose.yml` 中缺失的环境变量传递：

### ✅ 已添加
- `KRATOS_COURIER_API_KEY` - Kratos courier内部鉴权密钥

## 环境变量对照表

### OneAuth 服务环境变量

| 环境变量 | .env.template | docker-compose.yml | 状态 | 说明 |
|---------|--------------|-------------------|------|------|
| **Kratos 配置** |
| KRATOS_PUBLIC_URL | ✅ (Line 45) | ✅ Hardcoded | ✅ | 容器内使用容器名 `http://kratos:4433` |
| KRATOS_ADMIN_URL | ✅ (Line 46) | ✅ Hardcoded | ✅ | 容器内使用容器名 `http://kratos:4434` |
| KRATOS_COURIER_API_KEY | ✅ (Line 83) | ✅ (Line 164) | ✅ 已修复 | **本次添加** |
| **Hydra 配置** |
| HYDRA_PUBLIC_URL | ✅ (Line 49) | ✅ Hardcoded | ✅ | 容器内使用容器名 `http://hydra:4444` |
| HYDRA_ADMIN_URL | ✅ (Line 50) | ✅ Hardcoded | ✅ | 容器内使用容器名 `http://hydra:4445` |
| HYDRA_ADMIN_TOKEN | ✅ (Line 59) | ✅ (Line 169) | ✅ | 可选 |
| HYDRA_ADMIN_CLIENT_ID | ✅ (Line 60) | ✅ (Line 170) | ✅ | 默认: oneauth-admin |
| HYDRA_ADMIN_CLIENT_SECRET | ✅ (Line 61) | ✅ (Line 171) | ✅ | 默认: please-change-in-production |
| HYDRA_ADMIN_SCOPE | ✅ (Line 62) | ✅ (Line 172) | ✅ | 默认: hydra.admin |
| **WeChat 配置** |
| WECHAT_APP_ID | ✅ (Line 65) | ✅ (Line 175) | ✅ | 网站登录 |
| WECHAT_APP_SECRET | ✅ (Line 66) | ✅ (Line 176) | ✅ | 网站登录 |
| WECHAT_REDIRECT_URL | ✅ (Line 67) | ✅ (Line 177) | ✅ | 回调URL |
| WECHAT_MINI_APP_ID | ✅ (Line 70) | ✅ (Line 180) | ✅ | 小程序 |
| WECHAT_MINI_APP_SECRET | ✅ (Line 71) | ✅ (Line 181) | ✅ | 小程序 |
| **Native OAuth** |
| NATIVE_OAUTH_CLIENT_ID | ✅ (Line 74) | ✅ (Line 184) | ✅ | 默认: oneauth-wechat-mini |
| NATIVE_OAUTH_REDIRECT_URI | ✅ (Line 75) | ✅ (Line 185) | ✅ | 回调URI |
| NATIVE_OAUTH_SCOPE | ✅ (Line 76) | ✅ (Line 186) | ✅ | 默认: openid profile offline |
| NATIVE_OAUTH_REMEMBER_FOR | ✅ (Line 77) | ✅ (Line 187) | ✅ | 默认: 3600 |
| **其他** |
| TOKEN_INTROSPECTION_ENABLED | ✅ (Line 80) | ✅ (Line 190) | ✅ | 默认: true |
| API_PROXY_URL | ✅ (Line 86) | ✅ (Line 193) | ✅ | Web代理配置 |
| KRATOS_PROXY_URL | ✅ (Line 87) | ✅ (Line 194) | ✅ | Web代理配置 |
| **SMS 配置 (必需)** |
| SMS_PROVIDER | ✅ (Line 93) | ✅ (Line 197) | ✅ | 默认: aliyun |
| SMS_ACCESS_KEY_ID | ✅ (Line 94) | ✅ (Line 198) | ✅ | 阿里云AK |
| SMS_ACCESS_KEY_SECRET | ✅ (Line 95) | ✅ (Line 199) | ✅ | 阿里云SK |
| SMS_SIGN_NAME | ✅ (Line 96) | ✅ (Line 200) | ✅ | 短信签名 |
| SMS_TEMPLATE_CODE | ✅ (Line 97) | ✅ (Line 201) | ✅ | 短信模板 |
| SMS_CODE_LENGTH | ✅ (Line 100) | ✅ (Line 202) | ✅ | 默认: 6 |
| SMS_CODE_EXPIRATION | ✅ (Line 101) | ✅ (Line 203) | ✅ | 默认: 300 |
| SMS_RATE_LIMIT_PER_HOUR | ✅ (Line 102) | ✅ (Line 204) | ✅ | 默认: 10 |
| ALIYUN_SMS_ENDPOINT | ✅ (Line 105) | ✅ (Line 205) | ✅ | 默认: dysmsapi.aliyuncs.com |
| **通用** |
| PUBLIC_URL | ❌ | ✅ Hardcoded | ✅ | Hardcoded: https://one-auth.agentour.cloud |
| LOG_LEVEL | ✅ (Line 110) | ✅ (Line 211) | ✅ | 默认: info |
| ENV | ❌ | ✅ Hardcoded | ✅ | Hardcoded: test |
| DATABASE_URL | ❌ | ✅ Generated | ✅ | 从 POSTGRES_* 变量生成 |

## 部署前检查清单

### 1. 创建 .env 文件
```bash
cd /path/to/deploy/test

# 如果 .env 不存在，从模板复制
if [ ! -f .env ]; then
  cp .env.template .env
  echo "✅ Created .env from template"
else
  echo "✅ .env already exists"
fi
```

### 2. 验证必需的环境变量

```bash
# 检查 KRATOS_COURIER_API_KEY
grep "^KRATOS_COURIER_API_KEY=" .env
# 期望输出: KRATOS_COURIER_API_KEY=internal-kratos-courier-key-please-change

# 检查 SMS 配置 (必需)
grep "^SMS_" .env
# 应该看到:
# SMS_PROVIDER=aliyun
# SMS_ACCESS_KEY_ID=...
# SMS_ACCESS_KEY_SECRET=...
# SMS_SIGN_NAME=...
# SMS_TEMPLATE_CODE=...
```

### 3. 验证 .env 文件完整性

```bash
# 检查所有必需的变量
cat > /tmp/check_env.sh << 'EOF'
#!/bin/bash
REQUIRED_VARS=(
  "KRATOS_COURIER_API_KEY"
  "SMS_PROVIDER"
  "SMS_ACCESS_KEY_ID"
  "SMS_ACCESS_KEY_SECRET"
  "SMS_SIGN_NAME"
  "SMS_TEMPLATE_CODE"
  "WECHAT_APP_ID"
  "WECHAT_APP_SECRET"
  "WECHAT_MINI_APP_ID"
  "WECHAT_MINI_APP_SECRET"
)

source .env 2>/dev/null

echo "检查必需的环境变量:"
for var in "${REQUIRED_VARS[@]}"; do
  if [ -z "${!var}" ]; then
    echo "❌ $var - 未设置或为空"
  else
    echo "✅ $var - 已设置"
  fi
done
EOF

chmod +x /tmp/check_env.sh
/tmp/check_env.sh
```

### 4. 重启服务应用配置

```bash
# 重启 OneAuth 和 Kratos 容器
docker-compose up -d --force-recreate oneauth kratos

# 等待服务启动
sleep 10

# 检查容器状态
docker-compose ps
```

### 5. 验证环境变量传递

```bash
# 检查 OneAuth 容器中的环境变量
docker exec oneauth-test env | grep -E "KRATOS_COURIER_API_KEY|SMS_"

# 应该看到:
# KRATOS_COURIER_API_KEY=internal-kratos-courier-key-please-change
# SMS_PROVIDER=aliyun
# SMS_ACCESS_KEY_ID=...
# SMS_ACCESS_KEY_SECRET=...
# SMS_SIGN_NAME=...
# SMS_TEMPLATE_CODE=...
```

### 6. 检查服务日志

```bash
# 检查 OneAuth SMS 初始化
docker logs oneauth-test 2>&1 | grep -A 3 "Kratos Courier"

# 期望输出:
# 📱 Kratos Courier integration:
#    POST /api/kratos/courier (Kratos → OneAuth → Aliyun SMS)
#    ✅ SMS 验证码登录完全由 Kratos 原生 code 方法处理

# 如果看到这个，说明 SMS 配置有问题:
# ⚠️  SMS provider not configured
```

## 常见问题

### Q: 为什么 docker-compose.yml 中某些URL是 hardcoded 的？
**A**: 容器间通信使用Docker内部网络，必须使用容器名（如 `http://kratos:4433`），不能使用外部域名。.env.template 中的 URL 配置是供外部访问使用的。

### Q: KRATOS_COURIER_API_KEY 没有设置会怎样？
**A**:
- OneAuth 会使用 fallback 值 `internal-kratos-courier-key`（见 `internal/server/api.go:188`）
- Kratos 配置文件发送的是 `internal-kratos-courier-key-please-change`
- 两者不匹配，导致 401 Unauthorized 错误
- Kratos 会 fallback 到 SMTP 发送，不会调用 SMS

### Q: 如何确认 API Key 匹配？
**A**:
1. 检查 OneAuth 环境变量: `docker exec oneauth-test env | grep KRATOS_COURIER_API_KEY`
2. 检查 Kratos 配置: `docker exec oneauth-test-kratos cat /etc/config/kratos/kratos.yml | grep X-API-Key`
3. 两者必须完全一致

### Q: SMS 配置错误会有什么现象？
**A**:
- OneAuth 启动日志显示: `⚠️  SMS provider not configured`
- Kratos Courier 请求会返回错误: `SMS provider not configured`
- 用户无法收到验证码短信

## 配置文件修改总结

### 修改的文件
1. ✅ `deploy/test/docker-compose.yml` - 添加 `KRATOS_COURIER_API_KEY` 环境变量

### 需要确认的文件
1. ⚠️ `deploy/test/.env` - 确保从 `.env.template` 正确创建，包含所有必需配置

### 无需修改的文件
1. ✅ `deploy/test/config/kratos/kratos.yml` - API Key 配置已正确 (`internal-kratos-courier-key-please-change`)
2. ✅ `deploy/test/config/kratos/sms-body.jsonnet` - 模板转换逻辑正确
3. ✅ `internal/server/api.go` - OneAuth courier handler 逻辑正确
