# Prompt Templates — Dynamic OIDC Providers

> 给 `/start-task` / `/continue-task` 派 subagent 时复用的 prompt 模板。本项目 12 个 task 都是 Green,模板很简单。

## 标准 Task 开启 Prompt (Green)

```
你正在执行 T{ID} ({TASK_NAME})。

完整任务定义:
- spec: docs/superpowers/specs/2026-05-06-dynamic-oidc-providers-design.md
- plan 任务节: docs/superpowers/plans/2026-05-06-dynamic-oidc-providers.md (找到 "## Task {N}" 这一节)
- task hint: docs/plans/dynamic-oidc-providers/2026-05-07-task-hints.yaml (id={hint-id})

约束:
- 严格按 plan 任务节里的 step 顺序执行 (TDD: 写测试 → 跑确认失败 → 写实现 → 跑确认通过 → commit)
- 每个 step 完成后简要汇报 (PASS/FAIL),不要批量
- verification 不通过不要硬塞 commit

完成后:
- 跑 verification 命令并贴输出
- 改 docs/plans/dynamic-oidc-providers/task-status.md 把该 task 标 done
- 简单总结 (≤3 句话) 改了什么、commit hash
```

## Continue / 推进 Prompt

```
T{ID} 之前进行到 step {N},接着推进到 step {N+1}。
plan 在 docs/superpowers/plans/2026-05-06-dynamic-oidc-providers.md。
不要重复已完成的 step。
```

## Blocked Prompt (调研 blocker)

```
T{ID} 卡在 step {N}: {blocker 描述}。

不要尝试 fix,先做根因调研:
1. 读相关代码确认假设
2. 跑相关命令收集证据
3. 给出 2-3 个可能原因 + 推荐修复路径
4. 等我确认再动手

预算: 30 分钟,超时返回当前发现。
```

## Frontend Smoke Test Prompt (T2S.3)

```
T2S.3 浏览器冒烟。前端已起,需要你手工跑 6 项 checklist:

1. 访问 http://localhost:5173/admin/providers (确保已 admin 登录)
2. 看到 3 张 provider 卡片 (Google/GitHub/WeChat)
3. 点 Google 编辑,modal prefilled
4. 提交空 secret,看 secret mask 不变
5. 提交新 secret,看 mask 末 4 位变了
6. Switch toggle GitHub,看 Tag 颜色变化
7. F5 刷新,看上述变更持久化

额外: tail -f logs/kratos.log 看 reload 事件。

每项贴一句结果。任意一项失败,贴截图/日志。
```

## Milestone Smoke Test Prompt (M1 收尾)

```
M1 milestone 收尾 smoke test。读 docs/plans/dynamic-oidc-providers/2026-05-07-execution-plan.yaml
里 milestones[0].smoke_test 的 3 个 scenario,逐个跑,贴输出。

期望: 3 个 scenario 全过。任意一个失败,标 milestone NO-GO,列出失败 scenario + 错误。
```
