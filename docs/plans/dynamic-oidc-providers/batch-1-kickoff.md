# Batch 1 Kickoff — P0 渲染 + Seed

**Schedule:** Day 1 下午 · 3h
**Milestone:** M1
**Mode:** Solo (Dev1)

## Pre-checks
- [ ] batch-0 全部 PASS (T0S.1/2/3 已 commit)
- [ ] `go test ./internal/oidc/crypto/... -v` 通过
- [ ] `go test ./internal/oidc/providers/... -v` 通过 (或 skip)

## Tasks (按 order 顺序)

| # | ID | Name | Mode | Est | 备注 |
|---|---|---|---|---|---|
| 1 | T0S.4 | Kratos 配置渲染器 | solo | 2h | 3 个 TDD case + yaml.v3 提升 direct dep |
| 2 | T0S.5 | Bootstrap Seeder | solo | 1h | 4 个 TDD case,3 级源优先链 |

## 执行顺序

1. T0S.4 (Renderer) — 依赖 KEK + Repo 接口,先做
2. T0S.5 (Seeder) — 同样依赖 KEK + Repo,与 T0S.4 互不依赖,但顺序做减少切换

## Decision Points

- 在 T0S.4 step 1 跑 `go get gopkg.in/yaml.v3` 后,确认 go.mod 把它从 indirect 提升到 direct
- atomicWrite 的 Windows 分支(先删后改)接受短暂不存在窗口 — 仅本地 dev 可见,prod Linux 容器不受影响

## Smoke Test (batch gate)

```bash
# 1. renderer 测试
go test ./internal/oidc/renderer/... -v
# 期望: 3 cases PASS

# 2. seed 测试
go test ./internal/oidc/providers/... -run Seed -v
# 期望: 4 cases PASS

# 3. 整体编译
go build ./...
```

2 个 commit:
- `feat(oidc): add Kratos config renderer with atomic write`
- `feat(oidc): add bootstrap seeder with YAML/env/legacy source priority`

完成后改 task-status.md 把 T0S.4/5 标 done。
