# Batch 3 Kickoff — P1 Admin API

**Schedule:** Day 2 下午 · 4h
**Milestone:** M1
**Mode:** Solo (Dev1)
**Difficulty:** Medium (本次最复杂的 batch)

## Pre-checks
- [ ] batch-2 全部 PASS (T1S.1/3 已 commit)
- [ ] 服务可启动 (`./bin/oneauth`)
- [ ] 至少一个 admin 账号可登录 (能拿到 `ory_kratos_session` cookie)
- [ ] curl 可达 admin API (`curl -b "ory_kratos_session=..." /admin/api/me` 返回 admin 信息)

## Tasks

| # | ID | Name | Mode | Est | 备注 |
|---|---|---|---|---|---|
| 1 | T1S.2 | Admin API Handlers | solo | 4h | 3 handler + 路由分发 + 失败回滚 + audit |

## 执行顺序

1. 加 `maskSecret` 工具函数
2. 加 3 个 handler (list / update / toggle)
3. 在 `registerAdminRoutes` 里挂路由 (注意 `/toggle` 子路径靠 strings.HasSuffix 分发)
4. 编译 + 手工 curl 冒烟

## Decision Points

- **失败回滚语义**: handler 内部 if render 失败,尝试把 DB 回滚到原值。这里用 best-effort (吞掉 rollback error),不强一致。spec 第 6 节有这个权衡。
- **空 secret 处理**:
  - update 模式 (`existing != nil`): 空 secret 表示"不动",保留 `existing.ClientSecretEncrypted`
  - insert 模式 (`existing == nil`): 空 secret 直接 400
- **GET 性能**: 每次 GET 都解密 3 行 secret (算 mask),3 行可忽略,无需 cache

## Smoke Test (batch gate)

```bash
# 1. 编译
go build ./...

# 2. 启动
./bin/oneauth &
sleep 3

# 3. 列表
COOKIE="ory_kratos_session=<your-value>"
curl -s -b "$COOKIE" http://localhost:8080/admin/api/providers | jq .
# 期望: { "providers": [{id:"github",...}, {id:"google",...}, {id:"wechat",...}] }
# 已配置的 provider 显示 client_secret_masked: "****xxxx"
# decryption_ok=true

# 4. 改 client_id
curl -s -X PUT -b "$COOKIE" -H "Content-Type: application/json" \
  -d '{"client_id":"new-google-cid","client_secret":""}' \
  http://localhost:8080/admin/api/providers/google
# 期望: {"ok":true}

# 5. 验证 yaml 自动 reload
cat kratos/kratos.local.yml | grep -A 1 "id: google" | head -5
# 期望: client_id: new-google-cid

# 6. Toggle
curl -s -X PATCH -b "$COOKIE" \
  http://localhost:8080/admin/api/providers/google/toggle
# 期望: {"ok":true,"enabled":false}

cat kratos/kratos.local.yml | grep "id: google"
# 期望: 空 (google 不在 providers 块)

# 7. Audit log 验证
curl -s -b "$COOKIE" "http://localhost:8080/admin/api/audit-logs?resource=oidc_provider" | jq .
# 期望: 至少 2 条 (provider.update + provider.toggle)

# 8. 杀进程
kill %1
```

1 个 commit:
- `feat(admin): add OIDC provider list / update / toggle handlers`

完成后改 task-status.md 把 T1S.2 标 done。

## Recovery 提示

如果改了 client_id 后 yaml 没更新,检查:
- handler 是否真的调了 `s.providerRenderer.Render(r.Context())`
- watcherx 是否在 Kratos logs 里报告 reload (无 reload 不代表 render 失败,可能是 Kratos 没 watch 到)
- `ls -la kratos/kratos.local.yml` 看 mtime 是否更新 (mtime 没变 = render 没写)
