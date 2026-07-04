# Batch 4 Kickoff — P2 前端全量

**Schedule:** Day 3 上午 · 4h
**Milestone:** M1
**Mode:** Solo (Dev1)

## Pre-checks
- [ ] batch-3 全部 PASS (T1S.2 已 commit)
- [ ] 后端 `/admin/api/providers` 已可正常返回
- [ ] `cd web && npm install` 已完成
- [ ] `npm run dev` 可启动 (默认 5173)

## Tasks (按 order 顺序)

| # | ID | Name | Mode | Est | 备注 |
|---|---|---|---|---|---|
| 1 | T2S.1 | 前端 Service 模块 | solo | 0.5h | 类型 + 3 个函数 |
| 2 | T2S.2 | Providers 管理页 + Edit Modal | solo | 2.5h | 3 状态 (configured/未配置/损坏) |
| 3 | T2S.3 | 路由 + 侧边栏 + 浏览器冒烟 | solo | 1h | 6 项 checklist |

## 执行顺序

严格串行: T2S.1 → T2S.2 → T2S.3。每个 task 写完 `tsc --noEmit` 验证类型,通过才 commit。

## Decision Points

- **EditModal 状态切换**: insert / edit 两模式靠 `provider.configured` 区分;rules 列表是动态的(insert 时 secret 必填)
- **Decryption-failed UI**: 红色 banner + 只能编辑 secret 字段(client_id 锁定),保存后调用 `updateProvider`(PUT)就能恢复

## Smoke Test (batch gate)

```bash
# 1. TS 类型检查
cd web && npx tsc --noEmit
# 期望: 无错误

# 2. 启动前端
npm run dev &
sleep 3

# 3. 浏览器手动 6 项 checklist (按顺序逐项验证)
```

浏览器 checklist (在 http://localhost:5173/admin/providers,确保已登录 admin):

1. ✅ 看到 3 张卡片 (Google / GitHub / WeChat)
2. ✅ 点 Google "编辑" 按钮 → modal 打开,client_id prefilled,secret 框空
3. ✅ 提交时只填新 client_id(secret 留空)→ 卡片 client_id 更新,secret mask 末 4 位**不变**
4. ✅ 再编辑,提交新 secret → mask 末 4 位**变化**
5. ✅ 切换 GitHub Switch → Tag 颜色 (绿色已启用 ↔ 橙色已停用) 切换
6. ✅ F5 刷新 → 上述变更全部持久化

额外验证:
```bash
# Kratos auto-reload 验证 (在另一终端)
tail -f logs/kratos*.log 2>/dev/null || docker logs -f kratos
# 期望: 在浏览器操作时看到 "config reloaded" 类日志
```

3 个 commit:
- `feat(web): add OIDC provider service functions`
- `feat(web): add Providers admin page with edit modal`
- `feat(web): add /admin/providers route and sidebar entry`

完成后改 task-status.md 把 T2S.1/2/3 标 done。

## Recovery 提示

- 卡片不显示: F12 看 Network,`/admin/api/providers` 是不是 401 (cookie 过期) / 500 (后端报错)
- mask 不变: 检查 EditModal 提交是否真的把 secret 字段送出去 (空字符串而不是 undefined)
- Switch 不响应: 检查 `toggleProvider` 调用的 URL 是 `/admin/api/providers/:id/toggle`(注意 trailing path)
