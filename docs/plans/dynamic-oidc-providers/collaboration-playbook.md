# Collaboration Playbook — Dynamic OIDC Providers

> 单人开发场景,本 playbook 主要规范 commit 风格、batch 推进节奏、AI agent 委派模式。多人协作可参考但不适用。

## 团队结构

- **Dev1** (hjj.gemini): 全栈,负责所有 12 个 task
- 分支: `main` (单分支开发)
- 并行度: 1 (一次一个 task)

## 工作流

### 单层模型(单人)

```
batch 内: 顺序执行 task → commit per task → batch gate → 进下一 batch
milestone 收尾: 全量 verification checklist → 文档定稿
```

无 layer 2 / layer 3 同步,因为单人。

### 推进节奏

每个 batch 开始前:
1. 读 batch 对应的 [batch-N-kickoff.md](./batch-0-kickoff.md)
2. 检查 pre_check (上一 batch 的 gate 是否过)
3. 按 task order 顺序执行,**完成一个就 commit 一个**

每个 task 完成时:
1. 跑 verification 命令
2. PASS 才 commit
3. 更新 [task-status.md](./task-status.md) 把对应行的 Status 改成 `done`

### AI Agent 委派模式

prd2impl 默认每个 task 派一个 fresh subagent 执行(参考 `subagent-driven-development`),但本项目 12 个 task 都是 Green 且 plan 写得详细,**两种模式都可以**:

**模式 A:Subagent 驱动(推荐)** — `/start-task T0S.1` 派 subagent;Dev review;`/continue-task` 推进。
**模式 B:内联执行** — 在主对话里跑 `/start-task T0S.1`,直接看 tool calls,实时纠偏。

batch-0 / batch-1 (P0 底层) 因为有完整 TDD 测试代码可以无脑跑,适合模式 A。
batch-2 (T1S.1 装配) 涉及代码定位,适合模式 B 或派 explore agent 先侦查。
batch-4 (前端冒烟) 必须人在场看浏览器,不适合 subagent。

## Commit 规范

- 一个 task 一个 commit (除非 task 内多步且每步独立可 PASS,可拆 commit)
- Conventional Commits 风格,scope 用 `oidc` / `audit` / `server` / `web` / `docs`
- 例:`feat(oidc): add KEK crypto layer for provider secret encryption`

## Gate 协议

- batch gate 不过 → 不进下一 batch (强制阻塞)
- milestone gate 不过 → 全 batch done 也不算 milestone done
- 任何 verification 命令失败 → 当 task 标 `in_progress`,不标 `done`

## Yellow / Red Task SLA

本项目无 Yellow / Red task,SLA 不适用。

## 异常 / Handoff

单人开发无 handoff;但若 task 卡住超 1h:
1. 暂停,在 task-status.md 该行 Notes 里记 blocker
2. spawn `general-purpose` agent 调研根因
3. 解决后回来续上

## 文档同步

- 实现过程发现 spec 错漏 → 更新 [docs/superpowers/specs/2026-05-06-dynamic-oidc-providers-design.md](../../superpowers/specs/2026-05-06-dynamic-oidc-providers-design.md) 并在 commit message 里注明
- 实现过程发现 plan 步骤错 → 更新 [docs/superpowers/plans/2026-05-06-dynamic-oidc-providers.md](../../superpowers/plans/2026-05-06-dynamic-oidc-providers.md)
- task-hints / tasks / execution-plan 是 ingest/gen 自动产生,**不要手改** — 改 source MD 然后重跑 ingest
