# Batch 2 Kickoff — P1 装配 + 模板

**Schedule:** Day 2 上午 · 4h
**Milestone:** M1
**Mode:** Solo (Dev1)

## Pre-checks
- [ ] batch-1 全部 PASS (T0S.4/5 已 commit)
- [ ] 生成 KEK: `export ONEAUTH_PROVIDER_KEK=$(openssl rand -base64 32)` 并写入 `.env.local`
- [ ] 整体编译通过 `go build ./...`

## Tasks (按 order 顺序)

| # | ID | Name | Mode | Est | 备注 |
|---|---|---|---|---|---|
| 1 | T1S.1 | APIServer 装配 | solo | 2h | 需 grep 定位构造器,Config 加 KEK 校验 |
| 2 | T1S.3 | Kratos 模板文件 (3 env) | solo | 2h | 3 套 .tmpl,保留 providers: 行 |

## 执行顺序

1. **先 explore**: `grep "type APIServer" internal/server/*.go` 和 `grep "func New" internal/server/api.go`,确认构造器函数名和签名
2. T1S.1: Config 加字段 → APIServer 加字段 → 构造器内装配 → 验证 build
3. T1S.3: cp 3 套 yml → 替换 providers 列表 → 启动验证 diff

## Decision Points

- **T1S.1 风险点**: 如果 APIServer 不是单文件单构造器,需要找到对的初始化点。如果发现代码结构跟 plan 假设差异大,**暂停**,先 spawn explore agent 调研。
- **T1S.3 列对齐**: 现有 kratos.local.yml 里 `providers:` 在 8 空格缩进,placeholder 应该在 10 空格 (列表项位置)。验证 rendered 输出能被 Kratos 正常解析。

## Smoke Test (batch gate)

```bash
# 1. 整体编译
go build ./...

# 2. 启动服务 (背景)
./bin/oneauth &

# 3. diff 验证模板渲染语义等价
sleep 3
diff -u kratos/kratos.local.yml /tmp/kratos.rendered.yml
# 期望: providers 块语义等价 (id/provider/client_id/client_secret/mapper_url/scope 全部匹配)

# 4. 杀进程
kill %1
```

2 个 commit:
- `feat(server): wire oidc provider repo, KEK, renderer, and bootstrap seed`
- `feat(kratos): add provider-template files for local/test/prod environments`

完成后改 task-status.md 把 T1S.1/3 标 done。
