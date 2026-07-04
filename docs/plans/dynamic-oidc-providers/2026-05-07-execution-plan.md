# Execution Plan — Dynamic OIDC Providers (M1)

> **Generated:** 2026-05-07 by `/plan-schedule`
> **Team:** 1 dev (Dev1, fullstack) · parallel_capacity 1
> **Duration:** ~2.5 days (18h work + 20% buffer @ 6h/day)
> **Critical path:** 8 tasks deep · zero slack

## 摘要

| Batch | Phase | Day | Hours | Tasks |
|---|---|---|---|---|
| batch-0 | P0 底层独立模块 | Day 1 上午 | 4h | T0S.1, T0S.2, T0S.3 |
| batch-1 | P0 渲染 + Seed | Day 1 下午 | 3h | T0S.4, T0S.5 |
| batch-2 | P1 装配 + 模板 | Day 2 上午 | 4h | T1S.1, T1S.3 |
| batch-3 | P1 Admin API | Day 2 下午 | 4h | T1S.2 |
| batch-4 | P2 前端全量 | Day 3 上午 | 4h | T2S.1, T2S.2, T2S.3 |
| batch-5 | P3 文档 | Day 3 下午 | 1h | T3S.1 |

**总工时:** 20h(含 buffer)· 6 batches

## Gantt

```mermaid
gantt
    title Dynamic OIDC Providers — M1
    dateFormat YYYY-MM-DD
    axisFormat %m-%d

    section P0 底层
    T0S.1 KEK 加密       :a1, 2026-05-07, 1d
    T0S.2 审计常量       :a2, 2026-05-07, 1d
    T0S.3 DB+Repo        :a3, 2026-05-07, 1d
    T0S.4 Renderer       :a4, after a1 a3, 1d
    T0S.5 Seed           :a5, after a1 a3, 1d

    section P1 装配
    T1S.1 装配           :b1, after a4 a5, 1d
    T1S.3 模板           :b2, after a4, 1d
    T1S.2 Admin API      :b3, after b1, 1d

    section P2 前端
    T2S.1 Service        :c1, after b3, 1d
    T2S.2 Page           :c2, after c1, 1d
    T2S.3 Routing        :c3, after c2, 1d

    section P3 文档
    T3S.1 Docs           :d1, after c3, 1d

    section M1 Gate
    Smoke Test           :crit, milestone, after d1, 0d
```

## 关键路径

```
T0S.1 (KEK) → T0S.4 (Renderer) → T1S.1 (装配) → T1S.2 (Admin API)
  → T2S.1 (Service) → T2S.2 (Page) → T2S.3 (Routing) → T3S.1 (Docs)
```

**8 task 深 · 零 slack** — 任何一个 task 延期都直接推后 milestone。

## Risks

| ID | 严重度 | 描述 | 缓解 |
|---|---|---|---|
| R1 | medium | T1S.1 需要 grep 定位 APIServer 构造器,代码差异大可能翻倍 | 执行前 explore agent 先验证 |
| R2 | low | 前端无测试框架,T2S.2/T2S.3 只能手工冒烟 | 严格 6 项 checklist;后续加 vitest |
| R3 | medium | Bootstrap seed 在 prod 依赖 Kratos env var,需运维配合 | T3S.1 文档说清 A/B 升级路径 |

## Milestone Gate (M1)

完成所有 batch 后必须满足:
- [ ] 12 task 全部 status=done
- [ ] `go test ./...` 全部 PASS
- [ ] `cd web && npm run build` 通过
- [ ] [Final Verification Checklist](../../superpowers/plans/2026-05-06-dynamic-oidc-providers.md#final-verification-checklist) 全过
- [ ] 审计日志可查 (`/admin/audit-logs` 过滤 `resource=oidc_provider`)
- [ ] 解密失败容错路径手工验证通过

详细 smoke test 见 `2026-05-07-execution-plan.yaml > milestones[0].smoke_test`。
