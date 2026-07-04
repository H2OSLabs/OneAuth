# Batch 5 Kickoff — P3 文档收尾

**Schedule:** Day 3 下午 · 1h
**Milestone:** M1
**Mode:** Solo (Dev1)

## Pre-checks
- [ ] batch-4 全部 PASS (T2S.1/2/3 已 commit)
- [ ] 浏览器冒烟 6 项全过
- [ ] Kratos auto-reload 验证通过

## Tasks

| # | ID | Name | Mode | Est | 备注 |
|---|---|---|---|---|---|
| 1 | T3S.1 | 运维文档 + .env.local 示例 | solo | 1h | 1 篇 markdown + .env 增补 |

## 执行顺序

1. 改 `.env.local`: 加 OIDC 动态配置区段
2. 写 `docs/DYNAMIC_OIDC_PROVIDERS.md`: 一次性设置 / 首次启动 / 日常用法 / 失败模式表 / 限制

## Decision Points

- **prod 升级路径**: 文档要明确两条:
  - A: 设 `ONEAUTH_SEED_*` env vars 让 bootstrap 自动 seed
  - B: 不设 seed,首次启动后立即上 admin UI 手工填三个 provider
- **KEK 安全提示**: 必须在文档第一段警告"KEK 必须与 DB 备份分离存储"

## Smoke Test (batch gate)

文档审阅,无运行时测试。检查:

- [ ] `.env.local` 增补的部分缩进/注释风格与既有一致
- [ ] `docs/DYNAMIC_OIDC_PROVIDERS.md` 涵盖:
  - [ ] KEK 生成命令
  - [ ] 模板路径 env vars
  - [ ] 3 级 seed 优先链
  - [ ] 5 种失败模式 + 修复方法
  - [ ] 4 条已知限制 (无 KEK 轮换 / 不能加新 provider 类型 / 不能改 mapper / yaml 是生成产物)

1 个 commit:
- `docs: add dynamic OIDC providers operator guide and env example`

完成后改 task-status.md 把 T3S.1 标 done,**所有 task 全部 done → 进 milestone gate**。

## 下一步

跑 `/smoke-test M1` 触发 milestone gate 验证(skill-10),按 execution-plan.yaml 里 milestones[0].smoke_test 的 3 个 scenario 验证全过,M1 才算正式完成。
