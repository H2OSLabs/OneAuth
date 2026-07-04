# Batch 0 Kickoff — P0 底层独立模块

**Schedule:** Day 1 上午 · 4h
**Milestone:** M1
**Mode:** Solo (Dev1)

## Pre-checks
- [ ] 本地 Postgres 5432 可达 (test DB `kratos`)
- [ ] Kratos / Hydra 容器运行中 (`docker compose ps`)
- [ ] go.mod / go.sum 干净 (`git status` 无未提交改动)
- [ ] `go build ./...` 当前能通过

## Tasks (按 order 顺序)

| # | ID | Name | Mode | Est | 备注 |
|---|---|---|---|---|---|
| 1 | T0S.1 | KEK 加密层 | solo | 1.5h | 6 个 TDD case,无外部依赖 |
| 2 | T0S.2 | 审计动作常量 | solo | 0.5h | 加 3 行 const 即可 |
| 3 | T0S.3 | oidc_providers 表 + Repo | solo | 2h | DB migration v2 + Repo 4 个测试 |

## 执行顺序

1. T0S.1 (KEK) — 完全独立,先做暖手
2. T0S.2 (audit consts) — 5 分钟,顺手做完
3. T0S.3 (DB+Repo) — 需要 Postgres,放到最后

## Decision Points

无 — 全是 Green。

## Smoke Test (batch gate)

```bash
# 1. crypto 测试
go test ./internal/oidc/crypto/... -v
# 期望: 6 cases PASS

# 2. audit 编译
go build ./internal/audit/...
# 期望: 无输出

# 3. providers Repo 测试
go test ./internal/oidc/providers/... -v
# 期望: 4 个 Repo* cases PASS (无 DB 时全 skip,可接受)

# 4. db migrations 不退化
go test ./internal/db/... -v
# 期望: 现有测试全 PASS

# 5. 整体编译
go build ./...
```

3 个 commit:
- `feat(oidc): add KEK crypto layer for provider secret encryption`
- `feat(audit): add provider.update / .toggle / .secret_set action constants`
- `feat(oidc): add oidc_providers table (migration v2) and repository`

完成后改 task-status.md 把 T0S.1/2/3 标 done。
