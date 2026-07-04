# Hydra Admin Token Automation

OneAuth 现在支持两种方式调用 Hydra Admin API：

1. **静态 Token**：设置 `HYDRA_ADMIN_TOKEN`，OneAuth 始终发送该 Bearer Token。
2. **自动刷新**：提供 `HYDRA_ADMIN_CLIENT_ID/HYDRA_ADMIN_CLIENT_SECRET`，OneAuth 会以 client_credentials 获取 token、在即将过期时自动刷新。

本脚本适用于静态 Token 模式——在 CI 或运维环境中主动获取 token 并写入 `.env.*`，随后重启 OneAuth。若倾向于自动刷新，只需在 `.env` 中填入客户端凭据，即可无需脚本。

## 前置条件

1. 已注册 Hydra Admin Client（一次性操作）：
   ```bash
   hydra clients create \
     --endpoint $HYDRA_ADMIN_URL \
     --id oneauth-admin \
     --secret <HYDRA_ADMIN_CLIENT_SECRET> \
     --grant-types client_credentials \
     --response-types token \
     --scope hydra.admin
   ```
2. 将以下变量配置到运行脚本的终端 / CI：
   - `HYDRA_PUBLIC_URL`（例如 `https://hydra.internal:4444`）
   - `HYDRA_ADMIN_CLIENT_ID`（上一步创建的 `oneauth-admin`）
   - `HYDRA_ADMIN_CLIENT_SECRET`

## 使用方式

### PowerShell（Windows/PowerShell 7）
```powershell
pwsh ./scripts/update-hydra-admin-token.ps1 `
    -HydraPublicUrl $env:HYDRA_PUBLIC_URL `
    -ClientId $env:HYDRA_ADMIN_CLIENT_ID `
    -ClientSecret $env:HYDRA_ADMIN_CLIENT_SECRET `
    -EnvFile ".env.production"
```

### Bash（Linux/macOS）
```bash
HYDRA_PUBLIC_URL=https://hydra.example.com \
HYDRA_ADMIN_CLIENT_ID=oneauth-admin \
HYDRA_ADMIN_CLIENT_SECRET=xxx \
./scripts/update-hydra-admin-token.sh --env-file .env.production
```

脚本会更新 `.env.*` 中的 `HYDRA_ADMIN_TOKEN=...`，随后 **重启 OneAuth** 使新 token 生效。如果要无停机刷新，可以把 token 写入 Secret Manager，由 OneAuth 动态读取，此脚本亦可改造成写入 Secrets。

## 集成建议

- CI/CD 部署前运行脚本，确保 token 始终最新。
- 结合计划任务定期刷新（token TTL 默认为 1h，可根据 `expires_in` 决定频率）。
- 一旦旋转 client secret，只需更新环境变量并重跑脚本即可。***
